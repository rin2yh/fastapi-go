//go:build !arm64 && !amd64

package p88

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p87"
	"unsafe"
)

func Fn638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, bN, b, ah, Q, R, ai, S, aj, T, ak, U, bO, bP, al, bQ int32
	var am, bR, an, V, ao, bS, ap, bT, aq, W, bU, B, bV, bW, bX, C int32
	var ar, as, D, at, au, E, av, X, Y, Z, aw, bY, ax, bZ, ay, aa int32
	var b0, az, b1, aA, l, q, b2, c, b3, b4, b5, r, b6, aB, aC, aD int32
	var b7, b8, b9, F, aE, aF, G, aG, aH, aI, aJ, aK, aL, aM, ca, cb int32
	var aN, aO, aP, cc, aQ, cd, aR, ce, cf, f, cg, ch, ci, cj, aS, aT int32
	var aU, aV, aW, aX, ck, n, aY, cl, cm, e, aZ, a0, a1, a2, a3, cn int32
	var co, cp, cq, a4, a5, a6, a7, a8, d, cr, a9, cs, ba, ct, cu, g int32
	var cv, cw, cx, cy, bb, bc, bd, be, s, bf, ab, cz, o, bg, cA, cB int32
	var t, bh, bi, bj, bk, bl, bm, cC, p, bn, cD, cE, u, bo, bp, bq int32
	var br, bs, bt, bu, bv, h, bw, bx, by, bz, v, w, x, bA, bB, H int32
	var I, J, bC, bD, ac, ad, ae, i, j, bE, af, cF, K, L, y, bF int32
	var ag, bG, k, N, bH, bI, O, bJ, bK, P, bL, bM, z int32
	var cG, cH int64
	_, _, _ = bX, b6, b9
	A = 0
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ah = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	if l3 == A {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto g
	}
	if Q == 0 {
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
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 106132
	b6 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	aB = r + 6360
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 1 {
		goto Q
	}
	aC = 3
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	if l2 < 1 {
		goto S
	}
	aD = r + 30796
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, r+124823, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	aI = m.G1
	Fn389(m, aI+106113, 1180, aI+2451)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		z = k
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		z = k
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		z = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = k
	goto e
r:
	k = 0
	goto b
l:
	bG = m.G1
	Fn389(m, bG+106113, ag, bG+2451)
	a = m.M
	goto r
s:
	if aK != 0 {
		goto U
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
V:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, cb, b+64, int32(-2147483647), aM)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if aN != 0 {
		k = aN
		goto b
	}
	ag = 1188
	goto l
W:
	aJ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= aJ {
		aK = aJ
		goto s
	}
	ag = 1187
	goto l
f:
	b2 = m.G31
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == b2 {
		goto u
	}
	b3 = m.G30
	if l == b3 {
		goto u
	}
	b4 = m.G5
	if l != b4 {
		goto W
	}
u:
	b5 = m.G31
	aK = base.B2i32(l == b5)
	goto s
n:
	switch l2 + -1 {
	case 0:
		X = 0
		Y = A
		goto v
	case 1:
		au = A
		goto w
	case 2:
		goto X
	default:
		goto N
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
o:
	U = 0
	bO = m.G1
	bP = Fn526(m, l3, l1+l2<<2, b+64, U, b+80, l2, Q, bO+106132, U)
	a = m.M
	if bP < U {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al != 0 {
		V = al
		goto Y
	}
	bQ = m.G31
	am = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < am {
		goto Z
	}
	bR = m.G31
	*(*int32)(unsafe.Add(a, uint32(bR))) = am + 1
Z:
	an = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	V = an
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao != 0 {
		W = ao
		goto aa
	}
	bS = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ap {
		goto ab
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ap + 1
ab:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	W = aq
aa:
	if l2 != 0 {
		l = V
		q = W
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bU != 0 {
		l = V
		q = W
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 106132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 125401
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, B+124823, b+32)
	a = m.M
	goto g
p:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	goto o
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	goto p
M:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	goto q
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	if X != 0 {
		aa = X
		goto ag
	}
	bY = m.G31
	ax = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ax {
		goto ah
	}
	bZ = m.G31
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ax + 1
ah:
	ay = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	aa = ay
ag:
	if Y != 0 {
		l = aa
		q = Y
		goto f
	}
	b0 = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < az {
		goto ai
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = az + 1
ai:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	l = aa
	q = aA
	goto f
w:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	X = E
	Y = au
	goto v
X:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = at + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	au = D
	goto w
O:
	aB = r + 7330
	goto P
Q:
	aC = 1
	goto R
S:
	aD = r + 125401
	goto T
U:
	cc = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[2])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aR == 0 {
		goto al
	}
	ce = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	f = ce
am:
	if f != 0 {
		goto an
	}
	ag = 1190
	goto l
al:
	cf = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	f = cf
	goto am
an:
	cg = m.G31
	if f == cg {
		goto x
	}
	ch = m.G30
	if f == ch {
		goto x
	}
	ci = m.G5
	if f != ci {
		goto ao
	}
x:
	cj = m.G31
	aU = base.B2i32(f == cj)
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if aU != 0 {
		goto aq
	}
	d = 0
ar:
	cr = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[5])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if ba == 0 {
		goto as
	}
	ct = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	g = ct
at:
	if g != 0 {
		goto au
	}
	i = d
	j = 1195
a:
	bE = m.G1
	Fn389(m, bE+106113, j, bE+2451)
	a = m.M
	if i == 0 {
		goto r
	}
	af = i
av:
	cF = *(*int32)(unsafe.Add(a, uint32(af)))
	K = af
	L = cF
	y = 0
z:
	if 1073741823 < L {
		k = y
		goto b
	}
	bF = L + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		k = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	k = y
	goto b
m:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	i = ac
	j = ae
	goto a
A:
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		i = H
		j = J
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		i = H
		j = J
		goto a
	}
	ac = H
	ad = I
	ae = J
	goto m
ao:
	aS = 0
	aT = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aS <= aT {
		aU = aT
		goto ap
	}
	H = aS
	I = f
	J = 1190
	goto A
B:
	if w == 0 {
		i = v
		j = x
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		i = v
		j = x
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB == 0 {
		ac = v
		ad = w
		ae = x
		goto m
	}
	i = v
	j = x
	goto a
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ck = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[3])))
	if n == 0 {
		a3 = c
		goto ax
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aY + 1
ay:
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[4])))
	e = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483647), n)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if e != 0 {
		goto az
	}
	a3 = 0
ax:
	v = 0
	w = a3
	x = 1191
	goto B
az:
	cn = m.G31
	if e == cn {
		goto E
	}
	co = m.G30
	if e == co {
		goto E
	}
	cp = m.G5
	if e != cp {
		goto aA
	}
E:
	cq = m.G31
	a6 = base.B2i32(e == cq)
aB:
	if a6 == 0 {
		d = e
		goto ar
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a7 <= 1073741823 {
		goto aC
	}
	k = e
	goto b
aA:
	a4 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if -1 < a4 {
		a6 = a4
		goto aB
	}
	a5 = m.G1
	Fn389(m, a5+106113, 1192, a5+2451)
	a = m.M
	af = e
	goto av
aC:
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	K = e
	L = a8
	y = e
	goto z
as:
	cu = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	g = cu
	goto at
au:
	cv = m.G31
	if g == cv {
		goto F
	}
	cw = m.G30
	if g == cw {
		goto F
	}
	cx = m.G5
	if g != cx {
		goto aD
	}
F:
	cy = m.G31
	bc = base.B2i32(g == cy)
aE:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if bc == 0 {
		goto aF
	}
	if 1073741823 < s {
		ab = s
		goto aG
	}
	bf = s + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	ab = bf
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cz = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[3])))
	if o == 0 {
		goto aH
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bg + 1
aI:
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[7])))
	t = m.Env.PyObject_VectorcallMethod(m, cB, b+64, int32(-2147483647), o)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	if t != 0 {
		goto aJ
	}
	i = d
	j = 1196
	goto a
aD:
	bb = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bb {
		bc = bb
		goto aE
	}
	H = d
	I = g
	J = 1195
	goto A
aH:
	if ab <= 1073741823 {
		goto aK
	}
	i = d
	j = 1196
	goto a
c:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		k = h
		goto b
	}
	bx = bw + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	K = h
	L = bx
	y = h
	goto z
J:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = bv
	goto c
aF:
	if 1073741823 < s {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cC = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[3])))
	if p == 0 {
		bs = c
		goto aM
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bn + 1
aN:
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[8])))
	u = m.Env.PyObject_VectorcallMethod(m, cE, b+64, int32(-2147483647), p)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	if u != 0 {
		goto aO
	}
	bs = 0
aM:
	v = d
	w = bs
	x = 1198
	goto B
aJ:
	if d == 0 {
		h = t
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		h = t
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm == 0 {
		bv = t
		goto J
	}
	h = t
	goto c
aO:
	if d == 0 {
		h = u
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		h = u
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		h = u
		goto c
	}
	bv = u
	goto J
aK:
	by = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	bz = 1196
	if by != 0 {
		i = d
		j = bz
		goto a
	}
	ac = d
	ad = c
	ae = bz
	goto m
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bI, b, bJ, U, V, ag, W, bK, bL, y, N, bM, bN, bO, O int32
	var ah, c, ai, bP, X, bQ, D, aj, P, bR, bS, bT, ak, al, am, bU int32
	var bV, bW, an, ao, g, bX, ap, bY, aq, bZ, b0, l, Y, Z, b1, ar int32
	var b2, as, b3, b4, d, b5, at, b6, au, b7, b8, e, aa, b9, av, ca int32
	var aw, cb, cc, f, ax, cd, ay, ce, az, cf, cg, h, aA, ch, aB, ci int32
	var aC, cj, ck, i, cl, aD, cm, aE, cn, co, j, Q, aF, R, cp, cq int32
	var w, aG, ab, aH, aI, aJ, cr, aK, cs, aL, ct, cu, k, aM, aN, cv int32
	var cw, A, aO, ac, aP, aQ, aR, cx, aS, cy, aT, cz, cA, B, cB, cC int32
	var ad, ae, aU, aV, aW, aX, aY, E, C, aZ, n, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, F, S, G, H, I, J, K, bm, o, p, q, r, s, t, u int32
	var v, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, z, bF, x, T, bG, bH, L int32
	var cD int64
	_, _ = bO, bT
	af = 0
	bI = m.G0
	b = bI - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	bJ = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == af {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto b
	}
	if U == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 724
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 125401
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, P+124823, b)
	a = m.M
b:
	ao = m.G1
	Fn389(m, ao+640, 4096, ao+2451)
	a = m.M
	L = 0
e:
	m.G0 = b + 112
	return L
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		L = x
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bG {
		L = x
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bH
	if bH != 0 {
		L = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	L = x
	goto e
a:
	bF = m.G1
	Fn389(m, bF+640, z, bF+2451)
	a = m.M
	x = 0
	goto c
g:
	bX = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[12])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aq == 0 {
		goto K
	}
	bZ = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	l = bZ
L:
	Y = 4098
	Z = 0
	if l == Z {
		goto u
	}
	b1 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[13])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if as == 0 {
		goto M
	}
	b3 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	d = b3
N:
	if d == 0 {
		goto u
	}
	b5 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[14])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if au == 0 {
		goto O
	}
	b7 = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	e = b7
P:
	if e != 0 {
		goto Q
	}
	aa = 0
	G = Y
	H = d
	I = aa
	J = aa
	K = aa
f:
	bm = 0
	o = Z
	p = bm
	q = G
	r = H
	s = I
	t = J
	u = K
	v = bm
d:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto v
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if l == 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if r == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if s == 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if t == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	if v == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	if o == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if p == 0 {
		z = q
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		z = q
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		z = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	z = q
	goto a
R:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto w
	}
	bU = m.G11
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, am, bV)
	a = m.M
	if bW != 0 {
		goto S
	}
	z = 4098
	goto a
T:
	if y == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
o:
	ai = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[10])))
	X = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[11])))
	bQ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, bP, X, bQ)
	a = m.M
	if D == 0 {
		goto R
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		g = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
	g = D
	goto g
s:
	if l2 != 1 {
		goto J
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	c = O
	goto o
t:
	W = 0
	bK = m.G1
	bL = Fn526(m, l3, l1+l2<<2, b+64, W, b+60, l2, U, bK+724, W)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bL < W {
		goto T
	}
	if l2 != 0 {
		c = y
		goto o
	}
	if y != 0 {
		c = y
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 125401
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, N+124823, b+32)
	a = m.M
	goto b
I:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto t
w:
	an = Fn411(m, X)
	a = m.M
	if an != 0 {
		g = an
		goto g
	}
	z = 4098
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
K:
	b0 = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	l = b0
	goto L
u:
	S = 0
	G = Y
	H = S
	I = S
	J = S
	K = S
	goto f
M:
	b4 = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	d = b4
	goto N
O:
	b8 = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	e = b8
	goto P
Q:
	b9 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[15])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aw == 0 {
		goto W
	}
	cb = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	f = cb
X:
	if f != 0 {
		goto Y
	}
	ax = 0
	G = Y
	H = d
	I = e
	J = ax
	K = ax
	goto f
W:
	cc = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	f = cc
	goto X
Y:
	cd = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[16])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if az == 0 {
		goto Z
	}
	cf = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	h = cf
aa:
	aA = 4099
	if h != 0 {
		goto ab
	}
	G = aA
	H = d
	I = e
	J = f
	K = 0
	goto f
Z:
	cg = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	h = cg
	goto aa
ab:
	ch = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[17])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aC == 0 {
		goto ac
	}
	cj = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, aB)
	a = m.M
	i = cj
ad:
	if i == 0 {
		G = aA
		H = d
		I = e
		J = f
		K = h
		goto f
	}
	cl = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[18])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aE == 0 {
		goto ae
	}
	cn = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	j = cn
af:
	Q = 4100
	if j != 0 {
		goto ag
	}
	o = Z
	p = 0
	q = Q
	r = d
	s = e
	t = f
	u = h
	v = i
	goto d
ac:
	ck = m.Env.PyObject_GetAttr(m, c, aB)
	a = m.M
	i = ck
	goto ad
ae:
	co = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	j = co
	goto af
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aF + 1
ah:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	w = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483647), R)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto p
	}
	ab = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		aI = ab
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH
ai:
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if w == 0 {
		o = 0
		p = R
		q = Q
		r = d
		s = e
		t = f
		u = h
		v = i
		goto d
	}
	cr = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[20])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aL == 0 {
		goto aj
	}
	ct = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	k = ct
ak:
	if k == 0 {
		o = w
		p = R
		q = Q
		r = d
		s = e
		t = f
		u = h
		v = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aM + 1
al:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	A = m.Env.PyObject_VectorcallMethod(m, cw, b+64, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto q
	}
	ac = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		aQ = ac
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP
am:
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if A != 0 {
		goto an
	}
	o = w
	p = 0
	q = Q
	r = d
	s = e
	t = f
	u = h
	v = i
	goto d
aj:
	cu = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	k = cu
	goto ak
an:
	cx = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[21])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aT == 0 {
		goto ao
	}
	cz = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	B = cz
ap:
	if B != 0 {
		goto aq
	}
	o = w
	p = A
	q = 4101
	r = d
	s = e
	t = f
	u = h
	v = i
	goto d
ao:
	cA = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	B = cA
	goto ap
aq:
	cB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cC = m.G43
	if cB == cC {
		goto ar
	}
	aY = b + 64 | 4
	E = g
	C = 0
	aZ = -2147483639
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	n = Fn400(m, E, aY, aZ)
	a = m.M
	if C == 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto r
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if n != 0 {
		goto at
	}
	z = 4098
	goto a
ar:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aU + 1
au:
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aV {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV + 1
av:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto H
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	aY = b + 64
	E = ad
	C = ae
	aZ = 10
	goto as
at:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= F {
		x = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
	if F == 1073741823 {
		x = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	if F != 0 {
		x = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	x = n
	goto c
}
func Fn902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, bL, b, ah, K, L, ai, N, aj, O, ak, P, bM, bN, al, bO int32
	var am, bP, an, Q, ao, bQ, ap, bR, aq, R, bS, y, bT, bU, bV, z int32
	var ar, as, A, at, au, B, av, S, T, U, aw, bW, ax, bX, ay, V int32
	var bY, az, bZ, aA, i, j, aB, d, b0, W, b1, q, aC, l, b2, aD int32
	var aE, aF, b3, b4, b5, C, aG, aH, D, aI, aJ, aK, aL, b6, b7, b8 int32
	var aM, k, aN, E, aO, aP, b9, ca, aQ, cb, X, cc, r, aR, aS, cd int32
	var ce, cf, aT, cg, ch, ci, cj, aU, aV, aW, aX, aY, ck, cl, cm, cn int32
	var co, cp, cq, aZ, cr, Y, cs, s, a0, a1, ct, cu, cv, a2, a3, e int32
	var cw, a4, cx, a5, cy, cz, g, F, a6, cA, cB, Z, aa, a7, a8, a9 int32
	var ba, bb, n, t, bc, bd, be, bf, bg, bh, bi, bj, bk, cC, ab, cD int32
	var bl, cE, cF, cG, cH, o, ac, cI, cJ, u, bm, bn, bo, bp, bq, br int32
	var cK, G, bs, ad, ae, h, cL, cM, af, ag, bt, bu, bv, bw, bx, v int32
	var p, by, bz, bA, bB, bC, bD, c, bE, f, H, bF, bG, I, bH, bI int32
	var J, bJ, bK, w int32
	var cN, cO int64
	_, _, _ = bV, b2, b5
	x = 0
	bL = m.G0
	b = bL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ah = m.G1
	cN = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	if l3 == x {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto f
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
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 40652
	b2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto N
	}
	aD = l + 6360
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 1 {
		goto P
	}
	aE = 3
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	if l2 < 1 {
		goto R
	}
	aF = l + 30796
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, l+124823, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aK = m.G1
	Fn389(m, aK+40641, 6096, aK+2451)
	a = m.M
	w = 0
d:
	m.G0 = b + 96
	return w
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		w = f
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		w = f
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	if bK != 0 {
		w = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	w = f
	goto d
a:
	bE = m.G1
	Fn389(m, bE+40641, c, bE+2451)
	a = m.M
	f = 0
	goto b
k:
	aN = m.Env.PyObject_IsInstance(m, d, k)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if aN == -1 {
		goto T
	}
	if 1073741823 < E {
		goto u
	}
	aO = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if aN == 0 {
		goto U
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
	f = d
	goto b
V:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto v
	}
	b6 = m.G11
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aL, b7)
	a = m.M
	if b8 != 0 {
		goto W
	}
	c = 6104
	goto a
e:
	aB = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[10])))
	W = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[24])))
	b1 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b0, W, b1)
	a = m.M
	if q == 0 {
		goto V
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		k = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + 1
	k = q
	goto k
q:
	switch l2 + -1 {
	case 0:
		S = x
		T = 0
		goto w
	case 1:
		au = x
		goto x
	case 2:
		goto X
	default:
		goto M
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
r:
	P = 0
	bM = m.G1
	bN = Fn526(m, l3, l1+l2<<2, b+64, P, b+80, l2, K, bM+40652, P)
	a = m.M
	if bN < P {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al != 0 {
		Q = al
		goto Y
	}
	bO = m.G30
	am = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < am {
		goto Z
	}
	bP = m.G30
	*(*int32)(unsafe.Add(a, uint32(bP))) = am + 1
Z:
	an = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	Q = an
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao != 0 {
		R = ao
		goto aa
	}
	bQ = m.G30
	ap = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ap {
		goto ab
	}
	bR = m.G30
	*(*int32)(unsafe.Add(a, uint32(bR))) = ap + 1
ab:
	aq = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	R = aq
aa:
	if l2 != 0 {
		i = R
		j = Q
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bS != 0 {
		i = R
		j = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 40652
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 125401
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, y+124823, b+32)
	a = m.M
	goto f
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	goto r
t:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	goto s
L:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto t
w:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aw + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	if T != 0 {
		V = T
		goto ag
	}
	bW = m.G30
	ax = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ax {
		goto ah
	}
	bX = m.G30
	*(*int32)(unsafe.Add(a, uint32(bX))) = ax + 1
ah:
	ay = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	V = ay
ag:
	if S != 0 {
		i = S
		j = V
		goto e
	}
	bY = m.G30
	az = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < az {
		goto ai
	}
	bZ = m.G30
	*(*int32)(unsafe.Add(a, uint32(bZ))) = az + 1
ai:
	aA = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	i = aA
	j = V
	goto e
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	S = au
	T = B
	goto w
X:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = at + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	au = A
	goto x
N:
	aD = l + 7330
	goto O
P:
	aE = 1
	goto Q
R:
	aF = l + 125401
	goto S
v:
	aM = Fn411(m, W)
	a = m.M
	if aM != 0 {
		k = aM
		goto k
	}
	c = 6104
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
l:
	cL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cM = m.G43
	if cL == cM {
		goto al
	}
	bx = b + 68
	v = h
	p = 0
	by = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bz = Fn400(m, v, bx, by)
	a = m.M
	if p == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto y
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if bz != 0 {
		f = bz
		goto b
	}
	c = 6107
	goto a
n:
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	c = ad
	goto a
z:
	if aX == 0 {
		goto an
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ck = m.G35
	if aY == ck {
		goto A
	}
	cl = m.G35
	cm = m.Env.PyType_IsSubtype(m, aY, cl)
	a = m.M
	if cm != 0 {
		goto A
	}
an:
	cn = m.G31
	if j == cn {
		goto B
	}
	co = m.G30
	if j == co {
		goto B
	}
	cp = m.G5
	if j != cp {
		goto ao
	}
B:
	cq = m.G31
	bk = base.B2i32(j == cq)
ap:
	if bk == 0 {
		goto aq
	}
	cC = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[26])))
	cD = m.G5
	if ab == cD {
		goto ar
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bl)+84))
	cF = m.G17
	if bl == cF {
		goto C
	}
	if cE&268435456 == 0 {
		goto C
	}
ar:
	cG = m.Env.PyNumber_Remainder(m, ab, d)
	a = m.M
	o = cG
as:
	ac = 6112
	if o == 0 {
		c = ac
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	u = Fn400(m, cJ, b+68, -2147483647)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if u == 0 {
		c = ac
		goto a
	}
	bo = 0
	Fn402(m, u, bo, bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		c = ac
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	br = 6112
	if bq == 0 {
		ad = br
		ae = u
		goto n
	}
	c = br
	goto a
T:
	if E <= 1073741823 {
		goto at
	}
	c = 6104
	goto a
U:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+87)))
	if ca&1 == 0 {
		goto au
	}
	aQ = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[10])))
	X = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[24])))
	cc = *(*int32)(unsafe.Add(a, uint32(X)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cb, X, cc)
	a = m.M
	if r == 0 {
		goto av
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		h = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aR + 1
	h = r
	goto l
au:
	cg = m.G31
	if i == cg {
		goto E
	}
	ch = m.G30
	if i == ch {
		goto E
	}
	ci = m.G5
	if i != ci {
		goto aw
	}
E:
	cj = m.G31
	aX = base.B2i32(i == cj)
	goto z
av:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto F
	}
	cd = m.G11
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aS, ce)
	a = m.M
	if cf != 0 {
		goto ax
	}
	c = 6107
	goto a
F:
	aT = Fn411(m, X)
	a = m.M
	if aT != 0 {
		h = aT
		goto l
	}
	c = 6107
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aw:
	aU = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aU {
		aX = aU
		goto z
	}
	c = 6108
	goto a
at:
	aV = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	aW = 6104
	if aV == 0 {
		ad = aW
		ae = k
		goto n
	}
	c = aW
	goto a
o:
	cw = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[27])))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a5 == 0 {
		goto ay
	}
	cy = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, e, a4)
	a = m.M
	g = cy
az:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto aA
	}
	if 1073741823 < F {
		goto G
	}
	a6 = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	cA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cB = m.G43
	if cA == cB {
		goto aB
	}
	bb = b + 68
	n = 0
	t = g
	bc = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bd = Fn400(m, t, bb, bc)
	a = m.M
	if n == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if bd != 0 {
		f = bd
		goto b
	}
	c = 6109
	goto a
ao:
	a3 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= a3 {
		bk = a3
		goto ap
	}
	c = 6111
	goto a
A:
	aZ = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[10])))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[24])))
	cs = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cr, Y, cs)
	a = m.M
	if s == 0 {
		goto aD
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		e = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a0 + 1
	e = s
	goto o
aD:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto I
	}
	ct = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, a1, cu)
	a = m.M
	if cv != 0 {
		goto aE
	}
	c = 6109
	goto a
I:
	a2 = Fn411(m, Y)
	a = m.M
	if a2 != 0 {
		e = a2
		goto o
	}
	c = 6109
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ay:
	cz = m.Env.PyObject_GetAttr(m, e, a4)
	a = m.M
	g = cz
	goto az
aA:
	if F <= 1073741823 {
		goto aF
	}
	c = 6109
	goto a
aB:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a7 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a7 + 1
aG:
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a8 + 1
aH:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bb = b + 64
	n = aa
	t = Z
	bc = 2
	goto aC
aF:
	bi = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	bj = 6109
	if bi != 0 {
		c = bj
		goto a
	}
	ad = bj
	ae = e
	goto n
aq:
	cK = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[25])))
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		f = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
	f = G
	goto b
C:
	cH = m.Env.PyUnicode_Format(m, ab, d)
	a = m.M
	o = cH
	goto as
al:
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bt {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt + 1
aI:
	bu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bu {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bu + 1
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	bx = b + 64
	v = af
	p = ag
	by = 2
	goto am
}
func Fn1535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bA, b, K, L, bB, N, ae, O, af, P, ag, Q, ah, R, bC int32
	var bD, ai, t, aj, c, bE, S, bF, T, bG, U, bH, bI, bJ, bK, n int32
	var bL, ak, al, bM, bN, bO, V, u, bP, bQ, bR, am, an, bS, bT, bU int32
	var bV, bW, v, ao, ap, w, aq, ar, x, as, at, y, au, av, z, aw int32
	var ax, ay, az, bX, bY, bZ, b0, b1, d, b2, b3, g, aA, b4, W, b5 int32
	var o, aB, aC, aD, b6, b7, b8, X, b9, Y, p, aE, aF, aG, ca, cb int32
	var A, aH, aI, aJ, aK, cc, Z, aL, cd, ce, aM, aN, aO, i, cf, aP int32
	var cg, aQ, ch, ci, e, aR, f, aS, cj, ck, cl, cm, aT, cn, aU, aa int32
	var co, cp, aV, cq, cr, cs, ct, aW, B, aX, aY, aZ, a0, a1, a2, a3 int32
	var cu, j, a4, cv, cw, a5, a6, a7, a8, a9, ba, bb, h, bc, bd, k int32
	var C, be, bf, bg, q, r, bh, bi, ab, ac, bj, bk, bl, bm, D, E int32
	var bn, bo, l, F, bp, bq, G, br, bs, H, bt, bu, I, bv, bw, J int32
	var bx, by, s int32
	var bz, cx, cy, cz int64
	_, _, _, _, _ = bK, bL, bO, bR, bW
	ad = 0
	bA = m.G0
	b = bA - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	K = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cz
	if l3 == ad {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 71756
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	bL = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto P
	}
	ak = n + 6360
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 3 {
		goto R
	}
	al = 4
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, n+124823, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	ay = m.G1
	Fn1374(m, ay+71731, 244, ay+2848)
	a = m.M
	s = 0
d:
	m.G0 = b + 160
	return s
T:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
U:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[32])))
	d = Fn1359(m, b1)
	a = m.M
	if d == 0 {
		goto V
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[33])))
	g = Fn1359(m, b3)
	a = m.M
	if g != 0 {
		goto W
	}
	q = c
	r = 246
e:
	bh = m.G1
	Fn1374(m, bh+71731, r, bh+2848)
	a = m.M
	bi = q
X:
	ab = bi
	ac = 0
Y:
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
	if g == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if ab == 0 {
		l = ac
		goto m
	}
	D = ab
	E = ac
Z:
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		l = E
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		l = E
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	l = E
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto o
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto p
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		s = l
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		s = l
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by != 0 {
		s = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	s = l
	goto d
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am != 0 {
		goto T
	}
	an = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an + 71756
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bT
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, an+115467, b+48)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u + 71756
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u + 30796
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, u+124823, b+64)
	a = m.M
	goto b
v:
	if uint32(l2+-5) < 4294967294 {
		goto O
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 71756
	bH = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, U+115467, b+32)
	a = m.M
	goto b
w:
	R = 0
	bC = m.G1
	bD = Fn1500(m, l3, l1+l2<<2, b+128, R, b+96, l2, L, bC+71756, R)
	a = m.M
	if bD < R {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai != 0 {
		c = ai
		goto aa
	}
	t = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	c = t
aa:
	if 3 <= uint32(l2) {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bE != 0 {
		goto ac
	}
	V = l2
	goto r
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto w
y:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto x
z:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto y
N:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto z
ac:
	S = l2 + 1
	if S == 3 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bF == 0 {
		V = S
		goto r
	}
	T = l2 + 2
	if T == 3 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+96+T<<2)))
	if bG != 0 {
		goto f
	}
	V = T
	goto r
P:
	ak = n + 7330
	goto Q
R:
	al = 3
	goto S
g:
	if k == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	bg = m.G1
	Fn1374(m, bg+71731, C, bg+2848)
	a = m.M
	bi = i
	goto X
a:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		k = f
		C = h
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		k = f
		C = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = f
	C = h
	goto g
V:
	bb = m.G1
	Fn1374(m, bb+71731, 245, bb+2848)
	a = m.M
	D = c
	E = 0
	goto Z
W:
	aA = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[34])))
	W = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[35])))
	b5 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, b4, W, b5)
	a = m.M
	if o == 0 {
		goto ah
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if aB < 1073741824 {
		goto ai
	}
	if c == o {
		goto t
	}
	i = c
u:
	cf = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[36])))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aQ == 0 {
		goto aj
	}
	ch = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, g, aP)
	a = m.M
	e = ch
ak:
	if e != 0 {
		goto al
	}
	q = i
	r = 253
	goto e
t:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
am:
	aG = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	A = m.Env.PyObject_VectorcallMethod(m, cb, b+128, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if A != 0 {
		goto an
	}
	q = c
	r = 249
	goto e
C:
	if 1073741823 < Y {
		goto D
	}
	aE = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	if c == p {
		goto t
	}
	i = c
	goto u
ah:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto E
	}
	b6 = m.G11
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aD, b7)
	a = m.M
	if b8 != 0 {
		goto ao
	}
	q = c
	r = 248
	goto e
ai:
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	Y = aC
	p = o
	goto C
E:
	X = Fn1377(m, W)
	a = m.M
	if X != 0 {
		goto ap
	}
	q = c
	r = 248
	goto e
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ap:
	b9 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = b9
	p = X
	goto C
D:
	if c != p {
		i = c
		goto u
	}
	goto t
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto F
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	cc = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[39])))
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aL {
		aM = Z
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aL + 1
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[39])))
	aM = ce
aq:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto G
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	i = aM
	goto u
aj:
	ci = m.Env.PyObject_GetAttr(m, g, aP)
	a = m.M
	e = ci
	goto ak
al:
	aR = 257
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		h = aR
		goto a
	}
	aS = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[40])))
	ck = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[41])))
	cl = m.Env.PyDict_SetItem(m, f, cj, ck)
	a = m.M
	if cl < 0 {
		h = aR
		goto a
	}
	cm = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[42])))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cn)+64))
	if aU == 0 {
		goto ar
	}
	aa = 253
	co = m.G1
	cp = m.Env.Py_EnterRecursiveCall(m, co+19531)
	a = m.M
	if cp != 0 {
		h = aa
		goto a
	}
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, e, aT, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aV != 0 {
		B = aV
		goto H
	}
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq != 0 {
		h = aa
		goto a
	}
	cr = m.G1
	cs = m.G12
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.Env.PyErr_SetString(m, ct, cr+56327)
	a = m.M
	h = aa
	goto a
H:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto J
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto K
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	cu = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[43])))
	if j == 0 {
		ba = d
		goto at
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a4 + 1
au:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[44])))
	a5 = m.Env.PyObject_VectorcallMethod(m, cw, b+128, int32(-2147483646), j)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto M
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	if a5 != 0 {
		ab = i
		ac = a5
		goto Y
	}
	ba = 0
at:
	k = ba
	C = 259
	goto g
ar:
	aW = m.Env.PyObject_Call(m, e, aT, f)
	a = m.M
	if aW != 0 {
		B = aW
		goto H
	}
	h = 253
	goto a
}
func Fn1901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[45])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G25
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 62585
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn1916(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G29
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn1905(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[45])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 12016
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 62613
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G29
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G22
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G14
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G14
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G14
	c = base.B2i32(d == av)
	goto a
s:
	ad = 12048
	goto t
}
func Fn1916(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[45])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[46])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn1901(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn1901(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[47])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn1883(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn4374(m *base.Module) int32 {
	a := m.M
	var aw, b, K, c, d, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, L int32
	var e, aH, aI, aJ, aK, aL, aM, aN, aO, N, g, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, O, q, aX, aY, aZ, a0, a1, P, r, a2, a3, a4, a5 int32
	var a6, Q, k, a7, a8, a9, ba, bb, bc, R, h, bd, be, bf, bg, bh int32
	var bi, bj, S, l, bk, bl, bm, bn, bo, bp, T, s, bq, br, bs, bt int32
	var bu, U, n, bv, bw, bx, by, bz, bA, V, t, bB, bC, bD, bE, bF int32
	var W, u, bG, bH, bI, bJ, bK, X, v, bL, bM, bN, bO, bP, Y, o int32
	var bQ, bR, bS, bT, bU, bV, Z, w, bW, bX, bY, bZ, b0, aa, i, b1 int32
	var b2, b3, b4, b5, b6, ab, p, b7, b8, b9, ca, cb, cc, ac, j, cd int32
	var ce, cf, cg, ch, ci, cj, ad, ae, G, ck, cl, cm, cn, af, ag, H int32
	var co, cp, cq, cr, ah, f, cs, ct, cu, cv, cw, cx, cy, cz, cA, ai int32
	var x, cB, cC, cD, cE, cF, aj, y, cG, cH, cI, cJ, cK, ak, z, cL int32
	var cM, cN, cO, cP, al, A, cQ, cR, cS, cT, cU, am, B, cV, cW, cX int32
	var cY, cZ, an, C, c0, c1, c2, c3, c4, ao, D, c5, c6, c7, c8, c9 int32
	var ap, E, da, db, dc, dd, de, aq, ar, as, I, at, J, au, av, F int32
	var df, dg int64
	aw = m.G0
	b = aw - 160
	m.G0 = b
	K = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		F = K
		goto b
	}
	d = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	L = Fn4396(m, b+124, b+128, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = L
	if L == 0 {
		goto a
	}
	e = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	df = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = df
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	N = Fn4396(m, b+120, b+128, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64]))) = N
	if N == 0 {
		goto a
	}
	g = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	O = Fn4396(m, b+116, b+128, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72]))) = O
	if O == 0 {
		goto a
	}
	q = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[55])))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[74])))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[75])))
	P = Fn4396(m, b+112, b+128, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[76]))) = P
	if P == 0 {
		goto a
	}
	r = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[78])))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[79])))
	Q = Fn4396(m, b+108, b+128, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[80]))) = Q
	if Q == 0 {
		goto a
	}
	k = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	R = Fn4396(m, b+104, b+128, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85]))) = R
	if R == 0 {
		goto a
	}
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	S = Fn4396(m, b+100, b+128, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90]))) = S
	if S == 0 {
		goto a
	}
	l = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	T = Fn4396(m, b+96, b+128, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94]))) = T
	if T == 0 {
		goto a
	}
	s = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[55])))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
	bu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[96])))
	U = Fn4396(m, b+92, b+128, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97]))) = U
	if U == 0 {
		goto a
	}
	n = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	V = Fn4396(m, b+88, b+128, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100]))) = V
	if V == 0 {
		goto a
	}
	t = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[55])))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[103])))
	W = Fn4396(m, b+84, b+128, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104]))) = W
	if W == 0 {
		goto a
	}
	u = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[55])))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[106])))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[107])))
	X = Fn4396(m, b+80, b+128, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[108]))) = X
	if X == 0 {
		goto a
	}
	v = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[55])))
	bO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[110])))
	Y = Fn4396(m, b+76, b+128, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[111]))) = Y
	if Y == 0 {
		goto a
	}
	o = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	bU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	Z = Fn4396(m, b+72, b+128, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114]))) = Z
	if Z == 0 {
		goto a
	}
	w = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[55])))
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[116])))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	aa = Fn4396(m, b+68, b+128, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[118]))) = aa
	if aa == 0 {
		goto a
	}
	i = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b1
	dg = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dg
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	ab = Fn4396(m, b+64, b+128, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124]))) = ab
	if ab == 0 {
		goto a
	}
	p = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[127])))
	ac = Fn4396(m, b+60, b+128, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128]))) = ac
	if ac == 0 {
		goto a
	}
	j = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	ad = Fn4396(m, b+56, b+128, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132]))) = ad
	if ad == 0 {
		goto a
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ae
	G = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[55])))
	cm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[134])))
	cn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[135])))
	af = Fn4396(m, b+52, b+128, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[136]))) = af
	if af == ae {
		goto a
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	H = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[55])))
	cq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[138])))
	cr = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[139])))
	ah = Fn4396(m, b+48, b+128, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[140]))) = ah
	if ah == ag {
		goto a
	}
	f = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	ai = Fn4396(m, b+44, b+128, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147]))) = ai
	if ai == 0 {
		goto a
	}
	x = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[92])))
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[149])))
	aj = Fn4396(m, b+40, b+128, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[150]))) = aj
	if aj == 0 {
		goto a
	}
	y = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[55])))
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[141])))
	cK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[152])))
	ak = Fn4396(m, b+36, b+128, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[153]))) = ak
	if ak == 0 {
		goto a
	}
	z = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[55])))
	cO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[155])))
	cP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[156])))
	al = Fn4396(m, b+32, b+128, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[157]))) = al
	if al == 0 {
		goto a
	}
	A = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[55])))
	cT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[142])))
	cU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[159])))
	am = Fn4396(m, b+28, b+128, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[160]))) = am
	if am == 0 {
		goto a
	}
	B = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[55])))
	cY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[162])))
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[163])))
	an = Fn4396(m, b+24, b+128, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[164]))) = an
	if an == 0 {
		goto a
	}
	C = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[55])))
	c3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[166])))
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[167])))
	ao = Fn4396(m, b+20, b+128, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[168]))) = ao
	if ao == 0 {
		goto a
	}
	D = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[170])))
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[171])))
	ap = Fn4396(m, b+16, b+128, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[172]))) = ap
	if ap == 0 {
		goto a
	}
	E = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = da
	db = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[55])))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[174])))
	de = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[175])))
	aq = Fn4396(m, b+12, b+128, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[176]))) = aq
	if aq == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		F = 0
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	I = 0
	if as == I {
		av = I
		goto c
	}
	F = I
b:
	m.G0 = b + 160
	return F
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	F = av
	goto b
a:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		F = K
		goto b
	}
	J = -1
	au = at + J
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		F = J
		goto b
	}
	av = J
	goto c
}
func Fn4893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, bg, b, d, C, D, T, E, U, F, V, G, W, H, X, I int32
	var Y, J, Z, K, aa, bh, bi, bj, bk, ab, bl, bm, bn, bo, ac, bp int32
	var bq, br, bs, ad, bt, bu, bv, bw, ae, bx, by, bz, bA, af, bB, bC int32
	var bD, bE, ag, bF, bG, bH, bI, ah, bJ, bK, bL, bM, ai, bN, bO, bP int32
	var f, bQ, bR, bS, g, aj, ak, L, al, N, am, O, an, P, ao, Q int32
	var ap, R, aq, h, ar, as, S, at, bT, au, bU, av, bV, bW, bX, bY int32
	var aw, bZ, b0, b1, b2, ax, b3, b4, b5, b6, ay, b7, b8, b9, ca, az int32
	var cb, cc, cd, ce, aA, cf, cg, ch, ci, aB, cj, ck, cl, cm, aC, cn int32
	var co, cp, aD, cq, i, aE, aF, j, aG, aH, k, aI, aJ, l, aK, aL int32
	var n, aM, aN, o, aO, aP, p, aQ, aR, q, aS, aT, cr, r, aU, cs int32
	var aV, ct, cu, c, cv, aW, aX, aY, cw, cx, cy, s, aZ, a0, t, a1 int32
	var a2, u, a3, a4, v, a5, a6, w, a7, a8, x, a9, ba, y, bb, bc int32
	var z, bd, be, bf, e int32
	var A, cz, cA, cB, cC, cD int64
	_, _, _ = bS, cv, cy
	B = 0
	bg = m.G0
	b = bg - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	d = m.G1
	cz = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == B {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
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
		goto B
	case 7:
		goto C
	case 8:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 104311
	cv = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	aW = c + 6360
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	if l2 < 1 {
		goto O
	}
	aX = 8
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	if l2 < 1 {
		goto Q
	}
	aY = c + 30796
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	cw = m.G10
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, c+124823, b)
	a = m.M
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if t == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if u == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		goto h
	}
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if y == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if z == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	bf = m.G1
	Fn4633(m, bf+103871, 48, bf+2676)
	a = m.M
	e = 0
b:
	m.G0 = b + 160
	return e
c:
	cp = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aD {
		goto S
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aD + 1
S:
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if i == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if j == 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	k = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if k == 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if l == 0 {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto p
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if n == 0 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	o = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if o == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	p = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if p == 0 {
		goto s
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto s
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if q == 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto t
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	cr = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if r == 0 {
		e = cr
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	cs = m.G5
	if 1073741823 < aU {
		e = cs
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	ct = m.G5
	if aV != 0 {
		e = ct
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	cu = m.G5
	e = cu
	goto b
u:
	switch l2 + -1 {
	case 0:
		as = B
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto T
	default:
		goto L
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if g == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
v:
	bh = m.G1
	bi = Fn4894(m, l3, l1+l2<<2, b+64, b+112, l2, C, bh+104311)
	a = m.M
	if bi < 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bj != 0 {
		goto U
	}
	bk = m.G61
	ab = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ab {
		goto V
	}
	bl = m.G61
	*(*int32)(unsafe.Add(a, uint32(bl))) = ab + 1
V:
	bm = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
U:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bn != 0 {
		goto W
	}
	bo = m.G61
	ac = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ac {
		goto X
	}
	bp = m.G61
	*(*int32)(unsafe.Add(a, uint32(bp))) = ac + 1
X:
	bq = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
W:
	br = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if br != 0 {
		goto Y
	}
	bs = m.G61
	ad = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ad {
		goto Z
	}
	bt = m.G61
	*(*int32)(unsafe.Add(a, uint32(bt))) = ad + 1
Z:
	bu = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bu
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bv != 0 {
		goto aa
	}
	bw = m.G61
	ae = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ae {
		goto ab
	}
	bx = m.G61
	*(*int32)(unsafe.Add(a, uint32(bx))) = ae + 1
ab:
	by = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
aa:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bz != 0 {
		goto ac
	}
	bA = m.G61
	af = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < af {
		goto ad
	}
	bB = m.G61
	*(*int32)(unsafe.Add(a, uint32(bB))) = af + 1
ad:
	bC = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bC
ac:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bD != 0 {
		goto ae
	}
	bE = m.G61
	ag = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ag {
		goto af
	}
	bF = m.G61
	*(*int32)(unsafe.Add(a, uint32(bF))) = ag + 1
af:
	bG = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bG
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bH != 0 {
		goto ag
	}
	bI = m.G61
	ah = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ah {
		goto ah
	}
	bJ = m.G61
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ah + 1
ah:
	bK = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bK
ag:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bL != 0 {
		goto ai
	}
	bM = m.G61
	ai = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ai {
		goto aj
	}
	bN = m.G61
	*(*int32)(unsafe.Add(a, uint32(bN))) = ai + 1
aj:
	bO = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bO
ai:
	if l2 != 0 {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bP != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125401
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, f+124823, b+32)
	a = m.M
	goto d
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	goto v
x:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	goto w
y:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	goto x
z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	goto y
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	goto z
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	goto A
C:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	goto B
K:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	goto C
D:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		au = as
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
	bT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	au = bT
as:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	if au != 0 {
		goto at
	}
	bU = m.G61
	av = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < av {
		goto au
	}
	bV = m.G61
	*(*int32)(unsafe.Add(a, uint32(bV))) = av + 1
au:
	bW = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
at:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bX != 0 {
		goto av
	}
	bY = m.G61
	aw = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aw {
		goto aw
	}
	bZ = m.G61
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aw + 1
aw:
	b0 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b0
av:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b1 != 0 {
		goto ax
	}
	b2 = m.G61
	ax = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ax {
		goto ay
	}
	b3 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b3))) = ax + 1
ay:
	b4 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b4
ax:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b5 != 0 {
		goto az
	}
	b6 = m.G61
	ay = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ay {
		goto aA
	}
	b7 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b7))) = ay + 1
aA:
	b8 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b8
az:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b9 != 0 {
		goto aB
	}
	ca = m.G61
	az = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < az {
		goto aC
	}
	cb = m.G61
	*(*int32)(unsafe.Add(a, uint32(cb))) = az + 1
aC:
	cc = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
aB:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cd != 0 {
		goto aD
	}
	ce = m.G61
	aA = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aA {
		goto aE
	}
	cf = m.G61
	*(*int32)(unsafe.Add(a, uint32(cf))) = aA + 1
aE:
	cg = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cg
aD:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ch != 0 {
		goto aF
	}
	ci = m.G61
	aB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aB {
		goto aG
	}
	cj = m.G61
	*(*int32)(unsafe.Add(a, uint32(cj))) = aB + 1
aG:
	ck = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ck
aF:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cl != 0 {
		goto c
	}
	cm = m.G61
	aC = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aC {
		goto aH
	}
	cn = m.G61
	*(*int32)(unsafe.Add(a, uint32(cn))) = aC + 1
aH:
	co = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = co
	goto c
E:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	as = h
	goto D
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	goto E
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	goto F
H:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	goto G
I:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	goto H
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	goto I
T:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	goto J
M:
	aW = c + 7330
	goto N
O:
	aX = 1
	goto P
Q:
	aY = c + 125401
	goto R
}
func Fn6419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, ah, bD, T, U, ai, V, aj, W, bE, bF, ak, bG, al, bH int32
	var am, X, bI, I, bJ, bK, bL, J, an, ao, K, ap, Y, Z, aq, bM int32
	var ar, bN, bO, A, bP, as, at, au, bQ, bR, bS, L, av, aw, ax, k int32
	var bT, bU, bV, ay, az, aa, N, B, bW, ab, r, bX, aA, ac, aB, ad int32
	var aC, bY, s, t, u, bZ, aD, b0, aE, b1, b2, f, b3, aF, b4, aG int32
	var b5, b6, l, aH, aI, b7, b8, C, b9, ca, cb, cc, D, cd, ce, aJ int32
	var aK, cf, cg, ch, ci, cj, v, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, ck, aX, cl, cm, cn, co, cp, O, aY, aZ, a0, cq, a1 int32
	var cr, cs, d, ct, cu, cv, cw, a2, cx, cy, a3, a4, i, E, ae, c int32
	var h, a5, a6, F, e, a7, cz, cA, cB, cC, a8, a9, cD, af, ba, cE int32
	var cF, g, bb, bc, bd, cG, cH, cI, be, cJ, bf, cK, ag, cL, bg, cM int32
	var bh, bi, bj, bk, cN, cO, P, bl, bm, Q, G, bn, bo, bp, bq, n int32
	var o, p, q, br, w, x, y, z, bs, bt, bu, bv, bw, bx, j, R int32
	var by, bz, S, bA, bB, H int32
	var cP int64
	_, _, _ = bL, bP, bS
	bC = m.G0
	b = bC - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ah = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	cP = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cP
	if l3 == 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto h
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
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 80271
	bP = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	as = A + 6360
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 1 {
		goto M
	}
	at = 2
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	if l2 < 1 {
		goto O
	}
	au = A + 30796
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, A+124823, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	ax = m.G1
	Fn6307(m, ax+80254, 28, ax+1716)
	a = m.M
	H = 0
e:
	m.G0 = b + 96
	return H
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < by {
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bz
	if bz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		H = j
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bA {
		H = j
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bB
	if bB != 0 {
		H = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	H = j
	goto e
f:
	if y == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if x == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if z == 0 {
		j = w
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		j = w
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		j = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = w
	goto b
a:
	br = m.G1
	Fn6307(m, br+80254, q, br+1716)
	a = m.M
	w = 0
	x = n
	y = o
	z = p
	goto f
w:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ab = bW
Q:
	r = *(*int32)(unsafe.Add(a, uint32(ab)))
	if r == 0 {
		goto R
	}
	bX = m.G5
	if r != bX {
		goto S
	}
R:
	aA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if aA != 0 {
		ab = aA
		goto Q
	}
	ac = 0
	s = ac
	t = ac
	u = ac
T:
	bZ = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[184])))
	b0 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aE == 0 {
		goto U
	}
	b1 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, N, aD)
	a = m.M
	f = b1
V:
	if f != 0 {
		goto W
	}
	aT = 33
X:
	aU = 0
	aV = aT
Y:
	Fn6285(m, aU)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if aW == 0 {
		aX = 0
		goto Z
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = ck
Z:
	cl = m.G54
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.G4
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = Fn6344(m, aX, co, cm)
	a = m.M
	if cp == 0 {
		goto aa
	}
	O = *(*int32)(unsafe.Add(a, uint32(B)+88))
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = aY
	if O == aY {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	cq = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < a1 {
		goto ab
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = a1 + 1
ab:
	Fn6421(m, B, t, s, u)
	a = m.M
	cs = m.G5
	d = cs
g:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[185])))
	cv = m.Env.PyObject_GetOptionalAttr(m, N, cu, b+72)
	a = m.M
	if cv != 0 {
		goto ac
	}
	cw = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < a2 {
		goto ad
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = a2 + 1
ad:
	cy = m.G5
	i = cy
ae:
	E = 39
	ae = 0
	c = m.Env.PyList_New(m, ae)
	a = m.M
	if c == ae {
		n = d
		o = f
		p = i
		q = E
		goto a
	}
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h == 0 {
		Q = ae
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a5 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a6 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = i
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	if F == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a7 + 1
ah:
	cz = m.G31
	if e == cz {
		goto x
	}
	cA = m.G30
	if e == cA {
		goto x
	}
	cB = m.G5
	if e != cB {
		goto ai
	}
x:
	cC = m.G31
	a9 = base.B2i32(e == cC)
aj:
	if a9 == 0 {
		goto y
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cD <= af {
		goto ak
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ba + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af + 1
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cE+af<<2))) = e
y:
	g = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bb + 1
am:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	cG = m.G31
	if g == cG {
		goto p
	}
	cH = m.G30
	if g == cH {
		goto p
	}
	cI = m.G5
	if g == cI {
		goto p
	}
	be = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= be {
		bf = be
		goto A
	}
an:
	Q = g
n:
	Fn6285(m, Q)
	a = m.M
	G = h
ao:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto B
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if G == 0 {
		n = d
		o = f
		p = i
		q = E
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		n = d
		o = f
		p = i
		q = E
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bq
	if bq != 0 {
		n = d
		o = f
		p = i
		q = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = d
	o = f
	p = i
	q = E
	goto a
q:
	bT = m.G5
	if k == bT {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bV = m.G17
	if bU != bV {
		goto ap
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		j = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ay + 1
	j = k
	goto b
t:
	switch l2 + -1 {
	case 0:
		Y = 0
		goto C
	case 1:
		goto aq
	default:
		goto J
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
u:
	W = 0
	bE = m.G1
	bF = Fn6420(m, l3, l1+l2<<2, b+72, W, b+88, l2, T, bE+80271, W)
	a = m.M
	if bF < W {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ak != 0 {
		X = ak
		goto ar
	}
	bG = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < al {
		goto as
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = al + 1
as:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	X = am
ar:
	if l2 != 0 {
		k = X
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bI != 0 {
		k = X
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 80271
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 125401
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, I+124823, b+48)
	a = m.M
	goto h
v:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aj {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aj + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	goto u
I:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ai {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ai + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	goto v
C:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aq {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	if Y != 0 {
		k = Y
		goto q
	}
	bM = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ar {
		goto aw
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = ar + 1
aw:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	goto w
aq:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	Y = K
	goto C
K:
	as = A + 7330
	goto L
M:
	at = 1
	goto N
O:
	au = A + 125401
	goto P
ap:
	az = m.Env.PyObject_Str(m, k)
	a = m.M
	if az != 0 {
		j = az
		goto b
	}
	aa = 0
	n = aa
	o = aa
	p = aa
	q = 30
	goto a
S:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aB + 1
ay:
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
az:
	bY = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	s = r
	t = ad
	u = bY
	goto T
U:
	b2 = m.Env.PyObject_GetAttr(m, N, aD)
	a = m.M
	f = b2
	goto V
aa:
	Fn6421(m, B, t, s, u)
	a = m.M
	a4 = 0
	n = a4
	o = f
	p = a4
	q = aV
	goto a
W:
	b3 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[186])))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aG == 0 {
		goto aA
	}
	b5 = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, f, aF)
	a = m.M
	l = b5
aB:
	aH = 34
	if l == 0 {
		aT = aH
		goto X
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b7 = m.G9
	b8 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[187])))
	if aI == b7 {
		goto aC
	}
	b9 = m.G28
	if aI != b9 {
		goto aD
	}
aC:
	ca = m.Env.PyDict_GetItemRef(m, l, C, b+72)
	a = m.M
	if ca != 0 {
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+87)))
	if cc&4 == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = m.Env.PyTuple_Pack(m, int32(1), b+32)
	a = m.M
	if D == 0 {
		goto c
	}
	cd = m.G54
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	m.Env.PyErr_SetObject(m, ce, D)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	v = cf
D:
	if v == 0 {
		aU = l
		aV = aH
		goto Y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto E
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if t == 0 {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if u == 0 {
		d = v
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		d = v
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		d = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = v
	goto g
aA:
	b6 = m.Env.PyObject_GetAttr(m, f, aF)
	a = m.M
	l = b6
	goto aB
aD:
	cj = m.Env.PyObject_GetItem(m, l, C)
	a = m.M
	v = cj
	goto D
c:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+72))
	v = ci
	goto D
aE:
	cg = m.G54
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.Env.PyErr_SetObject(m, ch, C)
	a = m.M
	goto c
ac:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 != 0 {
		i = a3
		goto ae
	}
	n = d
	o = f
	p = 0
	q = 38
	goto a
ai:
	a8 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a8 < 0 {
		Q = e
		goto n
	}
	a9 = a8
	goto aj
ak:
	cF = m.Env.PyList_Append(m, c, e)
	a = m.M
	if cF != 0 {
		Q = e
		goto n
	}
	goto y
A:
	if bf == 0 {
		goto F
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag < cK {
		goto aF
	}
	cL = m.Env.PyList_Append(m, c, g)
	a = m.M
	if cL != 0 {
		goto an
	}
F:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[188])))
	P = m.Env.PyUnicode_Join(m, cO, c)
	a = m.M
	if P != 0 {
		goto aG
	}
	G = 0
	goto ao
p:
	cJ = m.G31
	bf = base.B2i32(g == cJ)
	goto A
aF:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bg + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag + 1
	cM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cM+ag<<2))) = g
	goto F
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		w = P
		x = d
		y = f
		z = i
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		w = P
		x = d
		y = f
		z = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = P
	x = d
	y = f
	z = i
	goto f
}
func Fn6799(m *base.Module) int32 {
	a := m.M
	var ar, b, J, c, k, as, at, au, av, aw, ax, ay, K, t, az, aA int32
	var aB, aC, aD, L, u, aE, aF, aG, aH, aI, N, d, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, G, aT, aU, aV, aW, O, l, aX, aY, aZ int32
	var a0, a1, a2, a3, P, o, a4, a5, a6, a7, a8, a9, Q, e, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, R, n, bm, bn, bo, bp int32
	var bq, br, bs, S, v, bt, bu, bv, bw, bx, T, w, by, bz, bA, bB int32
	var bC, U, x, bD, bE, bF, bG, bH, V, f, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, W, y, bS, bT, bU, bV, bW, X, z, bX, bY, bZ int32
	var b0, b1, Y, p, b2, b3, b4, b5, b6, b7, Z, i, b8, b9, ca, cb int32
	var cc, cd, ce, cf, aa, g, cg, ch, ci, cj, ck, cl, cm, cn, co, ab int32
	var q, cp, cq, cr, cs, ct, cu, ac, r, cv, cw, cx, cy, cz, cA, ad int32
	var s, cB, cC, cD, cE, cF, cG, ae, A, cH, cI, cJ, cK, cL, af, B int32
	var cM, cN, cO, cP, cQ, ag, C, cR, cS, cT, cU, cV, ah, j, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, ai, D, c4, c5, c6, c7, c8, aj, E, c9 int32
	var da, db, dc, dd, ak, h, de, df, dg, dh, di, dj, dk, dl, dm, al int32
	var am, an, H, ao, I, ap, aq, F int32
	ar = m.G0
	b = ar - 176
	m.G0 = b
	J = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		F = J
		goto b
	}
	k = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[193])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[195])))
	K = Fn6821(m, b+108, b+112, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[196]))) = K
	if K == 0 {
		goto a
	}
	t = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[193])))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[199])))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[200])))
	L = Fn6821(m, b+104, b+112, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[201]))) = L
	if L == 0 {
		goto a
	}
	u = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[193])))
	aH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[199])))
	aI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[204])))
	N = Fn6821(m, b+100, b+112, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[205]))) = N
	if N == 0 {
		goto a
	}
	d = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aS
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	O = Fn6821(m, b+96, b+112, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215]))) = O
	if O == 0 {
		goto a
	}
	l = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[193])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[220])))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[221])))
	P = Fn6821(m, b+92, b+112, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[222]))) = P
	if P == 0 {
		goto a
	}
	o = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[220])))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[224])))
	Q = Fn6821(m, b+88, b+112, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[225]))) = Q
	if Q == 0 {
		goto a
	}
	e = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	R = Fn6821(m, b+84, b+112, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232]))) = R
	if R == 0 {
		goto a
	}
	n = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[193])))
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[236])))
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[237])))
	S = Fn6821(m, b+80, b+112, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[238]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[193])))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[240])))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[241])))
	T = Fn6821(m, b+76, b+112, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[242]))) = T
	if T == 0 {
		goto a
	}
	w = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[193])))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[244])))
	bC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[245])))
	U = Fn6821(m, b+72, b+112, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[246]))) = U
	if U == 0 {
		goto a
	}
	x = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[193])))
	bG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[248])))
	bH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[249])))
	V = Fn6821(m, b+68, b+112, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[250]))) = V
	if V == 0 {
		goto a
	}
	f = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236])))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[257])))
	W = Fn6821(m, b+64, b+112, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[258]))) = W
	if W == 0 {
		goto a
	}
	y = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[193])))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[240])))
	bW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[260])))
	X = Fn6821(m, b+60, b+112, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[261]))) = X
	if X == 0 {
		goto a
	}
	z = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[193])))
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[244])))
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[263])))
	Y = Fn6821(m, b+56, b+112, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[264]))) = Y
	if Y == 0 {
		goto a
	}
	p = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[248])))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[266])))
	Z = Fn6821(m, b+52, b+112, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[267]))) = Z
	if Z == 0 {
		goto a
	}
	i = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[193])))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[270])))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
	aa = Fn6821(m, b+48, b+112, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272]))) = aa
	if aa == 0 {
		goto a
	}
	g = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193])))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236])))
	co = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[274])))
	ab = Fn6821(m, b+44, b+112, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[275]))) = ab
	if ab == 0 {
		goto a
	}
	q = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[193])))
	ct = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[194])))
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[277])))
	ac = Fn6821(m, b+40, b+112, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[278]))) = ac
	if ac == 0 {
		goto a
	}
	r = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[193])))
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[194])))
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[277])))
	ad = Fn6821(m, b+36, b+112, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[280]))) = ad
	if ad == 0 {
		goto a
	}
	s = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[193])))
	cF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
	cG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[283])))
	ae = Fn6821(m, b+32, b+112, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[284]))) = ae
	if ae == 0 {
		goto a
	}
	A = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[193])))
	cK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[208])))
	cL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[286])))
	af = Fn6821(m, b+28, b+112, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[287]))) = af
	if af == 0 {
		goto a
	}
	B = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[193])))
	cP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[208])))
	cQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[289])))
	ag = Fn6821(m, b+24, b+112, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[290]))) = ag
	if ag == 0 {
		goto a
	}
	C = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[193])))
	cU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[208])))
	cV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[292])))
	ah = Fn6821(m, b+20, b+112, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[293]))) = ah
	if ah == 0 {
		goto a
	}
	j = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[295])))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	ai = Fn6821(m, b+16, b+112, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[297]))) = ai
	if ai == 0 {
		goto a
	}
	D = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[193])))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[295])))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[286])))
	aj = Fn6821(m, b+12, b+112, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[299]))) = aj
	if aj == 0 {
		goto a
	}
	E = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = da
	db = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[193])))
	dc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[295])))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[301])))
	ak = Fn6821(m, b+8, b+112, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[302]))) = ak
	if ak == 0 {
		goto a
	}
	h = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = de
	df = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	dl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[295])))
	dm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[304])))
	al = Fn6821(m, b+4, b+112, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305]))) = al
	if al == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		F = 0
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	H = 0
	if an == H {
		aq = H
		goto c
	}
	F = H
b:
	m.G0 = b + 176
	return F
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	F = aq
	goto b
a:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		F = J
		goto b
	}
	I = -1
	ap = ao + I
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		F = I
		goto b
	}
	aq = I
	goto c
}
func Fn9556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bJ, c, bK, O, P, ac, Q, bL, bM, s, z, bN, bO, bP, A int32
	var ad, b, bQ, ae, bR, af, bS, B, bT, bU, bV, ag, ah, bW, g, bX int32
	var ai, aj, ak, al, bY, am, bZ, an, b0, b1, b2, b3, ao, R, ap, b4 int32
	var b5, aq, ar, as, C, b6, at, S, h, D, n, d, b7, b8, au, b9 int32
	var T, av, U, aw, V, ax, W, ay, az, ca, cb, cc, aA, aB, cd, aC int32
	var ce, aD, cf, cg, ch, ci, aE, cj, aF, ck, aG, cl, cm, x, aH, aI int32
	var cn, co, aJ, cp, aK, cq, cr, i, aL, aM, aN, cs, ct, l, aO, X int32
	var aP, aQ, aR, cu, cv, cw, cx, aS, aT, aU, aV, cy, aW, cz, aX, cA int32
	var cB, j, aY, aZ, a0, cC, cD, E, a1, Y, a2, a3, a4, a5, a6, cE int32
	var a7, cF, a8, cG, cH, cI, cJ, a9, cK, ba, cL, bb, cM, cN, t, bc int32
	var bd, be, bf, bg, cO, cP, F, bh, bi, bj, bk, bl, bm, bn, G, u int32
	var bo, bp, cQ, bq, cR, br, cS, cT, k, bs, bt, cU, cV, H, bu, Z int32
	var bv, bw, bx, by, bz, o, p, q, bA, bB, e, f, bC, I, J, cW int32
	var aa, K, L, bD, v, w, bE, bF, r, N, bG, bH, bI, y int32
	var cX int64
	_, _ = bP, bV
	ab = 0
	bJ = m.G0
	c = bJ - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ab
	bK = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cX
	if l3 == ab {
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
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 74971
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B + 125401
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, B+124823, c)
	a = m.M
b:
	bI = m.G1
	Fn9193(m, bI+74550, 338, bI+967)
	a = m.M
	y = 0
d:
	m.G0 = c + 64
	return y
q:
	if g != 0 {
		goto F
	}
	e = 0
	f = 339
a:
	bC = m.G1
	Fn9193(m, bC+74550, f, bC+967)
	a = m.M
	I = e
	J = 0
r:
	if g == 0 {
		v = I
		w = J
		goto h
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = cW
	K = I
	L = J
G:
	if 1073741823 < aa {
		v = K
		w = L
		goto h
	}
	bD = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		v = K
		w = L
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	v = K
	w = L
h:
	if v == 0 {
		r = w
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bE {
		r = w
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bF
	if bF != 0 {
		r = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = w
e:
	N = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if N == 0 {
		y = r
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		y = r
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	y = r
	goto d
H:
	bW = m.Env.PyObject_GetAttr(m, b, ae)
	a = m.M
	g = bW
	goto q
I:
	if s == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
i:
	bQ = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[307])))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if af == 0 {
		goto H
	}
	bS = m.T0[af].(func(*base.Module, int32, int32) int32)(m, b, ae)
	a = m.M
	g = bS
	goto q
o:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	b = A
	goto i
p:
	Q = 0
	bL = m.G1
	bM = Fn9492(m, l3, l1+l2<<2, c+56, Q, c+52, l2, O, bL+74971, Q)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bM < Q {
		goto I
	}
	if l2 != 0 {
		b = s
		goto i
	}
	if s != 0 {
		b = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z + 74971
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z + 125401
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, z+124823, c+32)
	a = m.M
	goto b
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	goto p
F:
	bX = m.G5
	if g != bX {
		goto L
	}
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		r = ai
		goto e
	}
	ak = m.G5
	al = aj + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	aa = al
	K = 0
	L = ak
	goto G
L:
	bY = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[307])))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bZ)+76))
	if an == 0 {
		goto M
	}
	b0 = m.G5
	b1 = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, b, am, b0)
	a = m.M
	ao = b1
N:
	R = 0
	if R <= ao {
		goto O
	}
	e = R
	f = 342
	goto a
M:
	b2 = m.G5
	b3 = m.Env.PyObject_SetAttr(m, b, am, b2)
	a = m.M
	ao = b3
	goto N
O:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b4 = m.G20
	if ap == b4 {
		goto P
	}
	b5 = m.G21
	if ap != b5 {
		goto Q
	}
P:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		S = aq
		h = g
		D = aq
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
	as = 0
	S = as
	h = g
	D = as
s:
	n = S
	d = 0
j:
	if D != 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b8 = m.G20
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b7 != b8 {
		goto S
	}
	if au <= n {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b9+n<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if av < 1073741824 {
		V = T
		ax = av
		goto t
	}
	W = T
u:
	G = n + 1
	u = W
T:
	if d == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	cQ = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[308])))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if br == 0 {
		goto U
	}
	cS = m.T0[br].(func(*base.Module, int32, int32) int32)(m, b, bq)
	a = m.M
	k = cS
V:
	bs = 345
	if k != 0 {
		goto W
	}
	o = u
	p = h
	q = bs
c:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		e = o
		f = q
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		e = o
		f = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = o
	f = q
	goto a
Q:
	C = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if C == 0 {
		e = R
		f = 344
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	at = *(*int32)(unsafe.Add(a, uint32(b6)+112))
	if at != 0 {
		S = -1
		h = C
		D = at
		goto s
	}
	o = 0
	p = C
	q = 344
	goto c
f:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	cd = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[309])))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ce)+76))
	if aD == 0 {
		goto X
	}
	cf = m.G30
	cg = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, b, aC, cf)
	a = m.M
	aE = cg
Y:
	if 0 <= aE {
		goto Z
	}
	e = d
	f = 347
	goto a
R:
	ay = m.T0[D].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ay != 0 {
		G = n
		u = ay
		goto T
	}
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto f
	}
	ca = m.G22
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = Fn9243(m, az, cb)
	a = m.M
	if cc != 0 {
		goto aa
	}
	o = d
	p = h
	q = 344
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
	W = V
	goto u
S:
	if au <= n {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(h+16+n<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aw {
		W = U
		goto u
	}
	V = U
	ax = aw
	goto t
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
X:
	ch = m.G30
	ci = m.Env.PyObject_SetAttr(m, b, aC, ch)
	a = m.M
	aE = ci
	goto Y
Z:
	cj = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[310])))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aG == 0 {
		goto ab
	}
	cl = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, b, aF)
	a = m.M
	x = cl
ac:
	if x != 0 {
		goto ad
	}
	e = d
	f = 349
	goto a
ab:
	cm = m.Env.PyObject_GetAttr(m, b, aF)
	a = m.M
	x = cm
	goto ac
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	cn = m.G5
	if x == cn {
		goto x
	}
	co = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[310])))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aK == 0 {
		goto ae
	}
	cq = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, b, aJ)
	a = m.M
	i = cq
af:
	aL = 350
	if i == 0 {
		e = d
		f = aL
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
ag:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aN
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	l = m.Env.PyObject_VectorcallMethod(m, ct, c+56, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto l
	}
	X = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		aQ = X
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP
ah:
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if l == 0 {
		e = d
		f = aL
		goto a
	}
	cu = m.G31
	if l == cu {
		goto y
	}
	cv = m.G30
	if l == cv {
		goto y
	}
	cw = m.G5
	if l != cw {
		goto ai
	}
y:
	cx = m.G31
	aT = base.B2i32(l == cx)
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if aT != 0 {
		goto x
	}
	cy = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[310])))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aX == 0 {
		goto ak
	}
	cA = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, b, aW)
	a = m.M
	j = cA
al:
	aY = 351
	if j == 0 {
		e = d
		f = aY
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ + 1
am:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a0
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	E = m.Env.PyObject_VectorcallMethod(m, cD, c+56, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto m
	}
	Y = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		a3 = Y
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2
an:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if E == 0 {
		e = d
		f = aY
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	cE = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[310])))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cF)+76))
	if a8 == 0 {
		goto ao
	}
	cG = m.G5
	cH = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, b, a7, cG)
	a = m.M
	a9 = cH
ap:
	if !(0 <= a9) {
		e = d
		f = 352
		goto a
	}
x:
	cK = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[313])))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bb == 0 {
		goto aq
	}
	cM = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, b, ba)
	a = m.M
	t = cM
ar:
	if t != 0 {
		goto as
	}
	e = d
	f = 354
	goto a
ae:
	cr = m.Env.PyObject_GetAttr(m, b, aJ)
	a = m.M
	i = cr
	goto af
ai:
	aS = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= aS {
		aT = aS
		goto aj
	}
	o = d
	p = l
	q = 350
	goto c
ak:
	cB = m.Env.PyObject_GetAttr(m, b, aW)
	a = m.M
	j = cB
	goto al
ao:
	cI = m.G5
	cJ = m.Env.PyObject_SetAttr(m, b, a7, cI)
	a = m.M
	a9 = cJ
	goto ap
aq:
	cN = m.Env.PyObject_GetAttr(m, b, ba)
	a = m.M
	t = cN
	goto ar
as:
	bc = m.Env.PyObject_Size(m, t)
	a = m.M
	if bc == -1 {
		o = d
		p = t
		q = 354
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if bc != 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bf {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bf + 1
at:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bg
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	F = m.Env.PyObject_VectorcallMethod(m, cP, c+56, int32(-2147483647), bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
C:
	if F != 0 {
		goto au
	}
	e = d
	f = 355
	goto a
g:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		I = d
		J = bl
		goto r
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	I = d
	J = bn
	goto r
au:
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto g
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto g
U:
	cT = m.Env.PyObject_GetAttr(m, b, bq)
	a = m.M
	k = cT
	goto V
W:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bt + 1
av:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	H = m.Env.PyObject_VectorcallMethod(m, cV, c+56, int32(-2147483646), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto n
	}
	Z = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		bw = Z
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto n
	}
	bw = bv
aw:
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if H == 0 {
		o = u
		p = h
		q = bs
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		n = G
		d = u
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		n = G
		d = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	n = G
	d = u
	goto j
}
func Fn9613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bI, b, aj, ak, l, Q, bJ, R, S, al, T, am, U, an, ao int32
	var ap, bK, aq, bL, ar, bM, as, bN, at, z, au, av, V, W, bO, X int32
	var Y, r, s, bP, bQ, bR, bS, aw, Z, ax, aa, ay, ab, az, bT, aA int32
	var bU, aB, A, bV, aC, ac, bW, bX, B, bY, bZ, u, ad, aD, aE, C int32
	var b0, b1, b2, ae, k, b3, aF, b4, aG, b5, b6, h, aH, af, b7, b8 int32
	var t, aI, aJ, n, ag, aK, aL, o, aM, f, aN, aO, g, b9, ca, cb int32
	var cc, aP, cd, ce, aQ, cf, cg, ch, ci, aR, c, aS, aT, aU, aV, aW int32
	var aX, cj, aY, ck, aZ, cl, cm, i, cn, co, cp, cq, a0, a1, a2, a3 int32
	var cr, a4, cs, a5, ct, cu, q, cv, a6, a7, a8, a9, D, E, ba, bb int32
	var v, bc, cw, ah, F, bd, d, e, j, be, bf, bg, bh, bi, bj, bk int32
	var w, bl, p, G, bm, bn, H, bo, bp, I, bq, br, J, bs, bt, bu int32
	var bv, x, K, cx, cy, cz, L, bw, bx, N, by, bz, O, bA, bB, P int32
	var bC, bD, bE, bF, bG, y int32
	var bH, cA, cB int64
	_, _ = b2, cz
	ai = 0
	bI = m.G0
	b = bI - 112
	m.G0 = b
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	aj = 3
	if aj < l2 {
		goto G
	}
	ak = aj
H:
	l = m.Env.PyTuple_FromArray(m, l1+12, ak+-3)
	a = m.M
	if l == 0 {
		y = ai
		goto d
	}
	Q = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	cA = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	if l3 == 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto t
	}
	if R == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
K:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
I:
	ao = 3
	if l2 < ao {
		goto O
	}
	ap = ao
P:
	bK = m.G1
	aq = 0
	bL = Fn9492(m, l3, l1+l2<<2, b+64, 0, b+96, ap, R, bK+38076, aq)
	a = m.M
	if bL < aq {
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar != 0 {
		z = ar
		goto Q
	}
	bM = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < as {
		goto R
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = as + 1
R:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	z = at
Q:
	if 2 < l2 {
		A = z
		goto e
	}
	au = 3
	av = l2 & au
	if av == au {
		Y = l2
		goto S
	}
	V = b + 96 + l2<<2
	W = 0
T:
	bO = *(*int32)(unsafe.Add(a, uint32(V)))
	if bO == 0 {
		goto U
	}
	X = W + 1
	if av^X != 3 {
		V = V + 4
		W = X
		goto T
	}
	Y = l2 + X
S:
	if uint32(l2) < 3 {
		A = z
		goto e
	}
	r = Y
	s = b + 96 + Y<<2
V:
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if bP == 0 {
		x = r
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bQ != 0 {
		goto W
	}
	x = r + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 38076
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 30796
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+124823, b+32)
	a = m.M
t:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bA {
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bB
	if bB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		goto l
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= bE {
		goto u
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	bG = m.G1
	Fn9193(m, bG+38042, 780, bG+967)
	a = m.M
	y = ai
d:
	m.G0 = b + 112
	return y
G:
	ak = l2
	goto H
X:
	x = r + 2
	goto f
Y:
	x = r + 3
	goto f
U:
	x = l2 + W
	goto f
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= bu {
		y = p
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		y = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	y = p
	goto d
c:
	bl = m.G1
	Fn9193(m, bl+38042, w, bl+967)
	a = m.M
	p = 0
	goto b
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b3 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[319])))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aG == 0 {
		goto aa
	}
	b5 = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, k, aF)
	a = m.M
	h = b5
ab:
	if h != 0 {
		goto ac
	}
	w = 798
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 38076
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30796
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, C+124823, b)
	a = m.M
	goto g
e:
	bV = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bV != aC {
		goto Z
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	B = 797
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	u = Fn9203(m, bZ, b+68, -2147483647, ac)
	a = m.M
	if u == ac {
		w = B
		goto c
	}
	ad = 0
	Fn9242(m, u, ad, ad, ad)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		w = B
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		w = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	w = B
	goto c
s:
	if l2 < 3 {
		goto ad
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	bT = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aA {
		goto ah
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = aA + 1
ah:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	A = aB
	goto e
O:
	ap = l2
	goto P
W:
	bR = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bR == 0 {
		goto X
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bS == 0 {
		goto Y
	}
	aw = r + 4
	if aw != 3 {
		r = aw
		s = s + 16
		goto V
	}
	A = z
	goto e
aa:
	b6 = m.Env.PyObject_GetAttr(m, k, aF)
	a = m.M
	h = b6
	goto ab
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aH + 1
ai:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	t = m.Env.PyObject_VectorcallMethod(m, b8, b+64, int32(-2147483647), af)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	n = 798
	if t != 0 {
		goto aj
	}
	d = 0
	e = af
	j = n
a:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if d == 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto q
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto r
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bk = m.G1
	Fn9193(m, bk+38042, j, bk+967)
	a = m.M
	p = 0
	goto b
aj:
	ag = Fn9614(m, t, aC, 0)
	a = m.M
	if ag == 0 {
		d = t
		e = 0
		j = n
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		d = 0
		e = ag
		j = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ag
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ae
	f = m.Env.PyNumber_Add(m, o, l)
	a = m.M
	if f == 0 {
		d = o
		e = 0
		j = n
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		d = 0
		e = f
		j = 799
		goto a
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[322])))
	cb = m.Env.PyDict_SetItem(m, g, ca, A)
	a = m.M
	if !(0 <= cb) {
		d = g
		e = f
		j = 799
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cc)+64))
	if aP == 0 {
		goto al
	}
	cd = m.G1
	ce = m.Env.Py_EnterRecursiveCall(m, cd+19531)
	a = m.M
	if ce != 0 {
		d = g
		e = f
		j = n
		goto a
	}
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, h, f, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aQ != 0 {
		c = aQ
		goto z
	}
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf != 0 {
		d = g
		e = f
		j = n
		goto a
	}
	cg = m.G1
	ch = m.G12
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.Env.PyErr_SetString(m, ci, cg+56327)
	a = m.M
	d = g
	e = f
	j = n
	goto a
z:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	cj = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[323])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aZ == 0 {
		goto am
	}
	cl = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	i = cl
an:
	if i != 0 {
		goto ao
	}
	v = 800
h:
	bc = m.G1
	Fn9193(m, bc+38042, v, bc+967)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = cw
	F = 0
ap:
	if 1073741823 < ah {
		p = F
		goto b
	}
	bd = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		p = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = F
	goto b
al:
	aR = m.Env.PyObject_Call(m, h, f, g)
	a = m.M
	if aR == 0 {
		d = g
		e = f
		j = n
		goto a
	}
	c = aR
	goto z
am:
	cm = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	i = cm
	goto an
ao:
	cn = m.G31
	if i == cn {
		goto D
	}
	co = m.G30
	if i == co {
		goto D
	}
	cp = m.G5
	if i != cp {
		goto aq
	}
D:
	cq = m.G31
	a1 = base.B2i32(i == cq)
ar:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if a1 == 0 {
		goto i
	}
	cr = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[323])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a5 == 0 {
		goto as
	}
	ct = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	q = ct
at:
	if q != 0 {
		goto au
	}
	v = 801
	goto h
F:
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		v = E
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		v = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = E
	goto h
aq:
	a0 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= a0 {
		a1 = a0
		goto ar
	}
	D = i
	E = 800
	goto F
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a8 <= 1073741823 {
		goto av
	}
	p = c
	goto b
as:
	cu = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	q = cu
	goto at
au:
	cv = Fn9572(m, q)
	a = m.M
	if !(0 <= cv) {
		D = q
		E = 801
		goto F
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto i
av:
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	ah = a9
	F = c
	goto ap
}
func Fn10477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, V, bI, I, J, W, K, X, bJ, bK, Y, bL, Z, bM, aa int32
	var L, bN, B, bO, bP, bQ, C, ab, ac, D, ad, N, O, ae, bR, af int32
	var bS, ag, n, d, ah, bT, ai, bU, P, bV, v, aj, p, bW, ak, al int32
	var am, bX, bY, bZ, E, an, ao, ap, aq, b0, b1, b2, b3, b4, ar, h int32
	var b5, b6, Q, R, as, at, au, av, w, q, aw, ax, ay, az, aA, aB int32
	var aC, aD, b7, b8, aE, b9, aF, ca, c, cb, aG, cc, aH, cd, ce, aI int32
	var cf, aJ, cg, aK, ch, ci, j, cj, aL, ck, aM, cl, cm, aN, aO, aP int32
	var cn, aQ, co, aR, cp, cq, k, cr, aS, cs, aT, ct, cu, aU, aV, aW int32
	var cv, aX, cw, aY, cx, cy, l, cz, aZ, cA, a0, cB, cC, a1, a2, a3 int32
	var a4, cD, S, cE, x, a5, a6, cF, cG, cH, a7, g, cI, a8, cJ, a9 int32
	var cK, cL, i, F, ba, cM, cN, T, U, bb, bc, bd, be, bf, y, r int32
	var bg, bh, o, bi, bj, bk, bl, cO, bm, cP, bn, cQ, cR, bo, bp, bq int32
	var br, bs, bt, bu, bv, s, t, bw, bx, by, bz, e, f, bA, u, z int32
	var bB, bC, G, bD, bE, H, bF, bG, A int32
	var cS int64
	_, _, _ = bQ, bW, bZ
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	cS = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	if l3 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 104311
	bW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	ak = p + 6360
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 1 {
		goto J
	}
	al = 2
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	if l2 < 1 {
		goto L
	}
	am = p + 30796
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, p+124823, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	ap = m.G1
	Fn10270(m, ap+102710, 229, ap+1767)
	a = m.M
	A = 0
c:
	m.G0 = b + 80
	return A
g:
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto p
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bE
	if bE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		A = u
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		A = u
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		A = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	A = u
	goto c
a:
	bA = m.G1
	Fn10270(m, bA+102710, e, bA+1767)
	a = m.M
	u = 0
	z = f
	goto g
q:
	cb = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[326])))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cc)+76))
	if aH == 0 {
		goto N
	}
	cd = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, d, aG, c)
	a = m.M
	aI = cd
O:
	if 0 <= aI {
		goto P
	}
	e = 233
	f = c
	goto a
i:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b6 = m.G43
	if b5 == b6 {
		goto Q
	}
	w = h
	q = 0
	aw = b + 60
	ax = -2147483648
R:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	az = Fn10269(m, w, aw, ax)
	a = m.M
	if q == ay {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	b7 = m.G5
	if az != 0 {
		goto S
	}
	e = 231
	f = b7
	goto a
T:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto s
	}
	b0 = m.G11
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.G5
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aq, b1)
	a = m.M
	if b3 != 0 {
		goto U
	}
	e = 231
	f = b2
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
V:
	bT = m.G5
	if n != bT {
		c = n
		goto q
	}
	ai = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[330])))
	P = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[334])))
	bV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bU, P, bV)
	a = m.M
	if v == 0 {
		goto T
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		h = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aj + 1
	h = v
	goto i
m:
	switch l2 + -1 {
	case 0:
		N = 0
		goto t
	case 1:
		goto W
	default:
		goto G
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
n:
	bJ = m.G1
	bK = Fn10443(m, l3, l1+l2<<2, b+56, b+72, l2, I, bJ+104311)
	a = m.M
	if bK < 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y != 0 {
		L = Y
		goto X
	}
	bL = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Z {
		goto Y
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = Z + 1
Y:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	L = aa
X:
	if l2 != 0 {
		n = L
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bN != 0 {
		n = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 125401
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+124823, b+32)
	a = m.M
	goto e
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	goto n
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto o
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	if N != 0 {
		n = N
		goto d
	}
	bR = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < af {
		goto ac
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = af + 1
ac:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	n = ag
	goto d
W:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	N = D
	goto t
H:
	ak = p + 7330
	goto I
J:
	al = 1
	goto K
L:
	am = p + 125401
	goto M
s:
	b4 = m.G5
	ar = Fn10277(m, P)
	a = m.M
	if ar != 0 {
		h = ar
		goto i
	}
	e = 231
	f = b4
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
Q:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
ae:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
af:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	w = Q
	q = R
	aw = b + 56
	ax = 1
	goto R
S:
	b8 = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aE {
		goto v
	}
	b9 = m.G5
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = aF
	if aF != 0 {
		goto v
	}
	ca = m.G5
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
v:
	c = az
	goto q
N:
	ce = m.Env.PyObject_SetAttr(m, d, aG, c)
	a = m.M
	aI = ce
	goto O
P:
	cf = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[327])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aK == 0 {
		goto ag
	}
	ch = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	j = ch
ah:
	if j != 0 {
		goto ai
	}
	e = 235
	f = c
	goto a
ag:
	ci = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	j = ci
	goto ah
ai:
	cj = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[327])))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ck)+76))
	if aM == 0 {
		goto aj
	}
	cl = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, d, aL, j)
	a = m.M
	aN = cl
ak:
	if 0 <= aN {
		goto al
	}
	s = 235
	t = j
k:
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		e = s
		f = c
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		e = s
		f = c
		goto a
	}
	by = s
	bz = t
am:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	e = by
	f = c
	goto a
aj:
	cm = m.Env.PyObject_SetAttr(m, d, aL, j)
	a = m.M
	aN = cm
	goto ak
al:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	cn = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[328])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aR == 0 {
		goto an
	}
	cp = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	k = cp
ao:
	if k != 0 {
		goto ap
	}
	e = 236
	f = c
	goto a
an:
	cq = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	k = cq
	goto ao
ap:
	cr = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[328])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if aT == 0 {
		goto aq
	}
	ct = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, d, aS, k)
	a = m.M
	aU = ct
ar:
	if 0 <= aU {
		goto as
	}
	s = 236
	t = k
	goto k
aq:
	cu = m.Env.PyObject_SetAttr(m, d, aS, k)
	a = m.M
	aU = cu
	goto ar
as:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	cv = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[329])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aY == 0 {
		goto at
	}
	cx = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	l = cx
au:
	if l != 0 {
		goto av
	}
	e = 237
	f = c
	goto a
at:
	cy = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	l = cy
	goto au
av:
	cz = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[329])))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if a0 == 0 {
		goto aw
	}
	cB = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, d, aZ, l)
	a = m.M
	a1 = cB
ax:
	if 0 <= a1 {
		goto ay
	}
	s = 237
	t = l
	goto k
aw:
	cC = m.Env.PyObject_SetAttr(m, d, aZ, l)
	a = m.M
	a1 = cC
	goto ax
ay:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	a4 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[330])))
	S = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[331])))
	cE = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cD, S, cE)
	a = m.M
	if x == 0 {
		goto az
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		g = x
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a5 + 1
	g = x
z:
	cI = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[332])))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if a9 == 0 {
		goto aA
	}
	cK = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, g, a8)
	a = m.M
	i = cK
aB:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto aC
	}
	if 1073741823 < F {
		goto A
	}
	ba = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	cM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cN = m.G43
	if cM == cN {
		goto aD
	}
	bf = b + 60
	y = i
	r = 0
	bg = -2147483648
aE:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	o = Fn10269(m, y, bf, bg)
	a = m.M
	if r == bh {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	if o != 0 {
		goto aF
	}
	e = 239
	f = c
	goto a
az:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto C
	}
	cF = m.G11
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, a6, cG)
	a = m.M
	if cH != 0 {
		goto aG
	}
	e = 239
	f = c
	goto a
C:
	a7 = Fn10277(m, S)
	a = m.M
	if a7 != 0 {
		g = a7
		goto z
	}
	e = 239
	f = c
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aA:
	cL = m.Env.PyObject_GetAttr(m, g, a8)
	a = m.M
	i = cL
	goto aB
aC:
	if F <= 1073741823 {
		goto aH
	}
	e = 239
	f = c
	goto a
aD:
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bb {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bb + 1
aI:
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bc + 1
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto D
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bf = b + 56
	y = T
	r = U
	bg = 1
	goto aE
aF:
	cO = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[333])))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cP)+76))
	if bn == 0 {
		goto aK
	}
	cQ = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, d, bm, o)
	a = m.M
	bo = cQ
aL:
	if 0 <= bo {
		goto aM
	}
	s = 239
	t = o
	goto k
aK:
	cR = m.Env.PyObject_SetAttr(m, d, bm, o)
	a = m.M
	bo = cR
	goto aL
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto E
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		u = br
		z = c
		goto g
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	u = bt
	z = c
	goto g
aH:
	bu = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	bv = 239
	if bu != 0 {
		e = bv
		f = c
		goto a
	}
	by = bv
	bz = g
	goto am
}
func Fn10484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b7, b, aG, b8, P, aH, ak, aI, al, aJ, b9, ca, am, aK, an, aL int32
	var Q, cb, cc, cd, ce, cf, aM, ao, ap, aN, cg, aO, aP, aq, q, r int32
	var ch, ci, cj, ck, aQ, cl, o, ar, as, aR, cm, cn, z, co, aS, cp int32
	var aT, cq, cr, f, A, aU, cs, ct, aV, aW, aX, aY, aZ, R, cu, a0 int32
	var cv, at, S, T, U, a1, V, e, B, W, c, X, h, p, cw, cx int32
	var a2, cy, au, a3, av, a4, a5, aw, ax, a6, a7, cz, cA, cB, a8, a9 int32
	var d, C, ba, bb, cC, bc, cD, D, ay, bd, az, be, bf, bg, bh, Y int32
	var cE, cF, bi, aA, aB, aC, cG, cH, aD, bj, E, bk, Z, cI, cJ, cK int32
	var cL, aE, bl, bm, bn, cM, cN, g, bo, bp, cO, cP, cQ, cR, bq, br int32
	var bs, bt, bu, cS, cT, s, aF, bv, bw, bx, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, by, bz, c2, t, u, bA, bB, bC, c3, c4, c5, aa, bD, bE int32
	var bF, bG, ab, F, ac, ad, ae, bH, bI, i, j, k, l, bJ, bK, G int32
	var H, I, J, K, bL, bM, bN, bO, v, bP, bQ, bR, w, n, x, y int32
	var bS, bT, bU, bV, af, bW, bX, ag, bY, bZ, L, ah, c6, c7, c8, ai int32
	var b0, b1, aj, b2, b3, b4, N, O int32
	var c9, da, db, b5, b6 int64
	var dc float64
	_, _ = cd, c8
	b7 = m.G0
	b = b7 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aG = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	c9 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c9
	if l3 == 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto e
	}
	if P == 0 {
		goto u
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto v
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 3539
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 30796
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, Q+124823, b)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b2 {
		goto l
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b3
	if b3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	b4 = m.G1
	Fn10270(m, b4+3515, 333, b4+1767)
	a = m.M
	N = b
	O = 0
g:
	m.G0 = N + 80
	return O
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b0 {
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b1
	if b1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 3539
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 30796
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, ah+124823, b+32)
	a = m.M
	goto e
P:
	L = q + 2
	goto a
Q:
	L = q + 3
	goto a
h:
	cl = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	as = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[337])))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		z = as
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[337])))
	z = cn
R:
	co = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[333])))
	cp = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aT == 0 {
		goto S
	}
	cq = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, ar, aS)
	a = m.M
	f = cq
T:
	A = 0
	if f != 0 {
		goto U
	}
	G = 0
	H = b
	I = 335
	J = z
	K = A
i:
	bL = m.G1
	Fn10270(m, bL+3515, I, bL+1767)
	a = m.M
	w = G
	n = H
	x = J
	y = K
w:
	if x == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if w == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bU {
		goto n
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bV
	if bV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if af == 0 {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if ag == 0 {
		N = n
		O = y
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bY {
		N = n
		O = y
		goto g
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bZ
	if bZ != 0 {
		N = n
		O = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	N = n
	O = y
	goto g
x:
	aM = (2 - l2) & 3
	if aM == 0 {
		aq = l2
		goto V
	}
	ao = l2
	ap = b + 72 + l2<<2
	aN = aM
W:
	cg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cg == 0 {
		L = ao
		goto a
	}
	aO = ao + 1
	aP = aN + -1
	if aP != 0 {
		ao = aO
		ap = ap + 4
		aN = aP
		goto W
	}
	aq = aO
V:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = aq
	r = b + 72 + aq<<2
X:
	ch = *(*int32)(unsafe.Add(a, uint32(r)))
	if ch == 0 {
		L = q
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ci != 0 {
		goto Y
	}
	L = q + 1
	goto a
M:
	ce = m.G1
	cf = Fn10443(m, l3, aH, b+56, b+72, l2, P, ce+3539)
	a = m.M
	if cf < 0 {
		goto e
	}
	goto x
u:
	if l2 != 2 {
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aK {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aK + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	goto h
v:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aJ + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	b9 = m.G1
	ca = Fn10443(m, l3, aH, b+56, b+72, l2, P, b9+3539)
	a = m.M
	if ca < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
N:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	goto v
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cj == 0 {
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if ck == 0 {
		goto Q
	}
	aQ = q + 4
	if aQ != 2 {
		q = aQ
		r = r + 16
		goto X
	}
	goto h
S:
	cr = m.Env.PyObject_GetAttr(m, ar, aS)
	a = m.M
	f = cr
	goto T
b:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		w = v
		n = b
		x = c
		y = bP
		goto w
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	w = v
	n = b
	x = c
	y = bR
	goto w
y:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	v = bO
	goto b
j:
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if bM <= 1073741823 {
		goto ad
	}
	v = d
	goto b
U:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = m.G20
	if aU == cs {
		goto ae
	}
	ct = m.G21
	if aU != ct {
		goto af
	}
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if aV <= 1073741823 {
		goto ag
	}
	V = 0
	e = f
	B = 0
p:
	W = 0
	c = z
	X = V
q:
	h = W
	p = X
ah:
	if B != 0 {
		goto ai
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = m.G20
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cw != cx {
		goto aj
	}
	if a2 <= p {
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(cy+p<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if a3 < 1073741824 {
		a5 = a3
		aw = au
		goto z
	}
	ax = au
A:
	d = ax
	C = p + 1
ak:
	if h == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	cC = m.G5
	if c == cC {
		goto B
	}
	if c == o {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cD = m.G36
	if bc != cD {
		goto al
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if D != ay {
		goto am
	}
	Y = int32(uint32(D) >> 3)
an:
	switch Y {
	case 0:
		goto j
	case 1:
		goto ao
	default:
	}
	bi = Y << 2
	aA = c + 8 + bi
	aB = Y
	aC = o + 8 + bi
ap:
	cG = *(*int32)(unsafe.Add(a, uint32(aA)))
	cH = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = cG - cH
	if uint32(aB) < 2 {
		E = aD
		goto C
	}
	bj = -4
	if aD == 0 {
		aA = aA + bj
		aB = aB + -1
		aC = aC + bj
		goto ap
	}
	E = aD
C:
	if E == 0 {
		goto j
	}
	if D&2 != 0 {
		goto aq
	}
	bk = E
ar:
	Z = bk
s:
	bl = int32(uint32(Z^-1) >> 31)
as:
	if bl != 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
at:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	g = m.Env.PyObject_VectorcallMethod(m, cN, b+56, int32(-2147483647), bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if g != 0 {
		goto au
	}
	i = d
	j = 339
	k = c
	l = e
c:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		G = i
		H = b
		I = j
		J = k
		K = A
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		G = i
		H = b
		I = j
		J = k
		K = A
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	G = i
	H = b
	I = j
	J = k
	K = A
	goto i
t:
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		goto E
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bI
	if bI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	if ae == 0 {
		G = ab
		H = b
		I = ac
		J = ad
		K = A
		goto i
	}
	i = ab
	j = ac
	k = ad
	l = ae
	goto c
F:
	if 1073741823 < at {
		V = S
		e = T
		B = U
		goto p
	}
	a1 = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		V = S
		e = T
		B = U
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	V = S
	e = T
	B = U
	goto p
af:
	aY = 335
	aZ = 0
	R = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if R != 0 {
		goto av
	}
	ab = aZ
	F = f
	ac = aY
	ad = z
	ae = 0
	goto t
ag:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	aX = 0
	at = aW
	S = aX
	T = f
	U = aX
	goto F
av:
	cu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cu)+112))
	if a0 == 0 {
		ab = aZ
		F = f
		ac = aY
		ad = z
		ae = R
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	at = cv
	S = -1
	T = R
	U = a0
	goto F
aw:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = m.G36
	cT = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[339])))
	if bu != cS {
		goto ax
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF&1 == 0 {
		goto ay
	}
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bv {
		u = s
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bv + 1
	u = s
G:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + 1
az:
	c3 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c3
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aa = m.Env.PyObject_VectorcallMethod(m, c5, b+56, int32(-2147483646), int32(0))
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if aa != 0 {
		goto aA
	}
	i = d
	j = 341
	k = u
	l = e
	goto c
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		v = h
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 == 0 {
		bO = h
		goto y
	}
	v = h
	goto b
ai:
	a6 = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if a6 != 0 {
		d = a6
		C = p
		goto ak
	}
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto k
	}
	cz = m.G22
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = Fn10304(m, a7, cA)
	a = m.M
	if cB != 0 {
		goto aB
	}
	i = h
	j = 335
	k = c
	l = e
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5 + 1
	ax = aw
	goto A
aj:
	if a2 <= p {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+16+p<<2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a4 {
		ax = av
		goto A
	}
	a5 = a4
	aw = av
	goto z
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
J:
	if 0 <= aE {
		bl = aE
		goto as
	}
	i = d
	j = 336
	k = c
	l = e
	goto c
B:
	cK = m.Env.PyObject_RichCompare(m, c, o, int32(5))
	a = m.M
	cL = Fn10486(m, cK)
	a = m.M
	aE = cL
	goto J
al:
	cI = m.G35
	if bc != cI {
		goto B
	}
	cJ = Fn10485(m, c, o)
	a = m.M
	aE = cJ
	goto J
am:
	bd = 3
	az = D & bd
	be = ay & bd
	if !(uint32(az) <= uint32(be)) {
		Z = -1
		goto s
	}
	if !(uint32(be) <= uint32(az)) {
		Z = 1
		goto s
	}
	bf = 3
	bg = int32(uint32(D) >> (uint(bf) % 32))
	bh = (bg - int32(uint32(ay)>>(uint(bf)%32))) * (1 - az)
	if bh != 0 {
		Z = bh
		goto s
	}
	Y = bg
	goto an
ao:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	E = cE - cF
	goto C
aq:
	bk = 0 - E
	goto ar
au:
	cO = m.G31
	if g == cO {
		goto K
	}
	cP = m.G30
	if g == cP {
		goto K
	}
	cQ = m.G5
	if g != cQ {
		goto aC
	}
K:
	cR = m.G31
	br = base.B2i32(g == cR)
aD:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if br != 0 {
		h = d
		p = C
		goto ah
	}
	goto aw
aC:
	bq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aD
	}
	ab = d
	F = g
	ac = 339
	ad = c
	ae = e
	goto t
d:
	if t != 0 {
		u = t
		goto G
	}
	i = d
	j = 340
	k = c
	l = e
	goto c
aE:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bw != 0 {
		goto aF
	}
	bz = by
aG:
	c2 = m.Env.PyLong_FromLong(m, bz+1)
	a = m.M
	t = c2
	goto d
ax:
	cZ = m.G35
	if bu != cZ {
		goto aH
	}
	dc = *(*float64)(unsafe.Add(a, uint32(c)+8))
	c0 = m.Env.PyFloat_FromDouble(m, base.F64_add(dc, float64(1)))
	a = m.M
	t = c0
	goto d
ay:
	bw = aF & 2
	bx = int32(uint32(aF) >> 3)
	if bx == 1 {
		goto aE
	}
	if bx != 2 {
		goto aI
	}
	da = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	db = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	b5 = da<<30 | db
	if bw != 0 {
		goto aJ
	}
	b6 = b5
aK:
	cU = m.Env.PyLong_FromLongLong(m, b6+1)
	a = m.M
	t = cU
	goto d
aI:
	cV = m.G36
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+48))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	t = cY
	goto d
aJ:
	b6 = 0 - b5
	goto aK
aH:
	c1 = m.Env.PyNumber_InPlaceAdd(m, c, s)
	a = m.M
	t = c1
	goto d
aF:
	bz = 0 - by
	goto aG
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bF {
		W = d
		c = u
		X = C
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bG
	if bG != 0 {
		W = d
		c = u
		X = C
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	W = d
	c = u
	X = C
	goto q
ad:
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		v = d
		goto b
	}
	bO = d
	goto y
}
func Fn11294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, bv, c, bw, F, G, Q, bx, by, l, w, bz, bA, bB, x, R int32
	var b, bC, S, bD, T, bE, y, bF, bG, bH, U, V, bI, h, bJ, bK int32
	var bL, bM, W, X, Y, Z, aa, ab, ac, ad, bN, ae, bO, af, bP, bQ int32
	var bR, bS, ag, bT, ah, bU, ai, bV, bW, d, H, aj, bX, ak, bY, al int32
	var bZ, b0, n, b1, b2, z, am, an, ao, ap, aq, ar, as, at, b3, au int32
	var b4, av, b5, b6, i, b7, b8, b9, ca, aw, ax, ay, I, az, aA, aB int32
	var cb, aC, cc, aD, cd, ce, f, aE, cf, cg, o, J, aF, aG, aH, ch int32
	var ci, cj, ck, cl, cm, cn, co, aI, aJ, cp, p, j, aK, aL, cq, aM int32
	var cr, aN, cs, ct, aO, aP, aQ, cu, aR, cv, aS, cw, cx, g, aT, cy int32
	var aU, cz, aV, cA, cB, q, cC, cD, A, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, cE, a5, cF, a6, cG, cH, r, cI, cJ, cK, B, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, K, L, bg, N, bh, O, bi, t, s, u int32
	var bj, bk, C, D, bl, bm, bn, bo, e, bp, k, E, bq, br, bs, v int32
	var cL, cM, cN, bt, bu int64
	var cO float64
	_, _ = bB, bH
	P = 0
	bv = m.G0
	c = bv - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = P
	bw = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cL
	if l3 == P {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 74971
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + 125401
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, y+124823, c)
	a = m.M
b:
	bs = m.G1
	Fn11032(m, bs+74318, 867, bs+933)
	a = m.M
	v = 0
d:
	m.G0 = c + 80
	return v
k:
	if h != 0 {
		goto K
	}
	e = 868
a:
	bp = m.G1
	Fn11032(m, bp+74318, e, bp+933)
	a = m.M
	k = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if E == 0 {
		v = k
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bq {
		v = k
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = br
	if br != 0 {
		v = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = k
	goto d
L:
	bI = m.Env.PyObject_GetAttr(m, b, S)
	a = m.M
	h = bI
	goto k
M:
	if l == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	bC = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[342])))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if T == 0 {
		goto L
	}
	bE = m.T0[T].(func(*base.Module, int32, int32) int32)(m, b, S)
	a = m.M
	h = bE
	goto k
i:
	if l2 != 1 {
		goto J
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = x
	b = x
	goto h
j:
	bx = m.G1
	by = Fn11199(m, l3, l1+l2<<2, c+64, c+60, l2, F, bx+74971)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if by < 0 {
		goto M
	}
	if l2 != 0 {
		b = l
		goto h
	}
	if l != 0 {
		b = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w + 74971
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w + 125401
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, w+124823, c+32)
	a = m.M
	goto b
I:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	goto j
K:
	bJ = m.G31
	if h == bJ {
		goto l
	}
	bK = m.G30
	if h == bK {
		goto l
	}
	bL = m.G5
	if h != bL {
		goto P
	}
l:
	bM = m.G31
	Y = base.B2i32(h == bM)
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if Y == 0 {
		goto R
	}
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		k = ab
		goto e
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	k = ad
	goto e
n:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	e = bo
	goto a
o:
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		e = D
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		e = D
		goto a
	}
	bn = C
	bo = D
	goto n
f:
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if t == 0 {
		e = u
		goto a
	}
	C = t
	D = u
	goto o
P:
	W = 0
	X = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if W <= X {
		Y = X
		goto Q
	}
	t = W
	s = h
	u = 868
	goto f
R:
	bN = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[342])))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if af == 0 {
		goto S
	}
	bP = m.G31
	bQ = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, b, ae, bP)
	a = m.M
	ag = bQ
T:
	if 0 <= ag {
		goto U
	}
	e = 870
	goto a
S:
	bR = m.G31
	bS = m.Env.PyObject_SetAttr(m, b, ae, bR)
	a = m.M
	ag = bS
	goto T
U:
	bT = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[343])))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if ai == 0 {
		goto V
	}
	bV = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, b, ah)
	a = m.M
	d = bV
W:
	H = 871
	if d == 0 {
		e = H
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
X:
	bX = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[344])))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if al == 0 {
		goto Y
	}
	bZ = m.T0[al].(func(*base.Module, int32, int32) int32)(m, b, ak)
	a = m.M
	n = bZ
Z:
	if n == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	z = m.Env.PyObject_VectorcallMethod(m, b2, c+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if z == 0 {
		e = H
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	b3 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[346])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if av == 0 {
		goto ab
	}
	b5 = m.T0[av].(func(*base.Module, int32, int32) int32)(m, b, au)
	a = m.M
	i = b5
ac:
	if i != 0 {
		goto ad
	}
	e = 872
	goto a
V:
	bW = m.Env.PyObject_GetAttr(m, b, ah)
	a = m.M
	d = bW
	goto W
Y:
	b0 = m.Env.PyObject_GetAttr(m, b, ak)
	a = m.M
	n = b0
	goto Z
u:
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		e = O
		goto a
	}
	bn = N
	bo = O
	goto n
v:
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		e = L
		goto a
	}
	N = K
	bh = bg
	O = L
	goto u
w:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if az != 0 {
		goto g
	}
	cb = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[347])))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aD == 0 {
		goto ae
	}
	cd = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, b, aC)
	a = m.M
	f = cd
af:
	if f != 0 {
		goto ag
	}
	e = 873
	goto a
aa:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		e = H
		goto a
	}
	I = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		N = d
		bh = I
		O = 871
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = d
	L = 871
	goto v
ab:
	b6 = m.Env.PyObject_GetAttr(m, b, au)
	a = m.M
	i = b6
	goto ac
ad:
	b7 = m.G31
	if i == b7 {
		goto y
	}
	b8 = m.G30
	if i == b8 {
		goto y
	}
	b9 = m.G5
	if i != b9 {
		goto ah
	}
y:
	ca = m.G31
	az = base.B2i32(i == ca)
	goto w
ah:
	aw = 0
	ax = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aw <= ax {
		az = ax
		goto w
	}
	t = aw
	s = i
	u = 872
	goto f
g:
	bd = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
		k = bd
		goto e
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = be + 1
	k = bf
	goto e
ae:
	ce = m.Env.PyObject_GetAttr(m, b, aC)
	a = m.M
	f = ce
	goto af
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = m.G36
	cg = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[348])))
	if aE != cf {
		goto ai
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if J&1 == 0 {
		goto aj
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		j = o
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aF + 1
	j = o
z:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	cq = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[347])))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cr)+76))
	if aN == 0 {
		goto ak
	}
	cs = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, b, aM, j)
	a = m.M
	aO = cs
al:
	if 0 <= aO {
		goto am
	}
	K = j
	L = 873
	goto v
c:
	if p != 0 {
		j = p
		goto z
	}
	t = 0
	s = f
	u = 873
	goto f
an:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aG != 0 {
		goto ao
	}
	aJ = aI
ap:
	cp = m.Env.PyLong_FromLong(m, aJ+1)
	a = m.M
	p = cp
	goto c
ai:
	cm = m.G35
	if aE != cm {
		goto aq
	}
	cO = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cn = m.Env.PyFloat_FromDouble(m, base.F64_add(cO, float64(1)))
	a = m.M
	p = cn
	goto c
aj:
	aG = J & 2
	aH = int32(uint32(J) >> 3)
	if aH == 1 {
		goto an
	}
	if aH != 2 {
		goto ar
	}
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	bt = cM<<30 | cN
	if aG != 0 {
		goto as
	}
	bu = bt
at:
	ch = m.Env.PyLong_FromLongLong(m, bu+1)
	a = m.M
	p = ch
	goto c
ar:
	ci = m.G36
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+48))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, f, o)
	a = m.M
	p = cl
	goto c
as:
	bu = 0 - bt
	goto at
aq:
	co = m.Env.PyNumber_InPlaceAdd(m, f, o)
	a = m.M
	p = co
	goto c
ao:
	aJ = 0 - aI
	goto ap
ak:
	ct = m.Env.PyObject_SetAttr(m, b, aM, j)
	a = m.M
	aO = ct
	goto al
am:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	cu = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[343])))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aS == 0 {
		goto au
	}
	cw = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, b, aR)
	a = m.M
	g = cw
av:
	if g != 0 {
		goto aw
	}
	e = 874
	goto a
au:
	cx = m.Env.PyObject_GetAttr(m, b, aR)
	a = m.M
	g = cx
	goto av
aw:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aT + 1
ax:
	cy = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[344])))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aV == 0 {
		goto ay
	}
	cA = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, b, aU)
	a = m.M
	q = cA
az:
	if q != 0 {
		goto aA
	}
	t = g
	s = g
	u = 874
	goto f
ay:
	cB = m.Env.PyObject_GetAttr(m, b, aU)
	a = m.M
	q = cB
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = q
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	A = m.Env.PyObject_VectorcallMethod(m, cD, c+64, int32(-2147483646), int32(0))
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if A == 0 {
		e = 874
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a4 + 1
aB:
	cE = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[350])))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a6 == 0 {
		goto aC
	}
	cG = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, b, a5)
	a = m.M
	r = cG
aD:
	if r != 0 {
		goto aE
	}
	C = b
	D = 875
	goto o
aC:
	cH = m.Env.PyObject_GetAttr(m, b, a5)
	a = m.M
	r = cH
	goto aD
aE:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = r
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	B = m.Env.PyObject_VectorcallMethod(m, cK, c+64, int32(-2147483645), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if B == 0 {
		e = 875
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto g
}
func Fn11712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, by, b, W, t, X, D, Y, E, Z, F, aa, G, bz, bA, H int32
	var ab, I, ac, J, ad, u, bB, bC, bD, K, bE, bF, ae, af, L, N int32
	var bG, O, P, l, n, bH, bI, bJ, bK, ag, q, o, c, g, bL, bM int32
	var bN, ah, ai, aj, v, Q, bO, bP, bQ, ak, al, bR, bS, d, am, an int32
	var ao, bT, h, ap, bU, bV, w, aq, ar, as, at, au, av, aw, ax, bW int32
	var ay, bX, az, bY, bZ, aA, aB, b0, aC, b1, aD, b2, b3, b4, b5, aE int32
	var R, b6, aF, b7, aG, b8, b9, ca, cb, aH, cc, aI, cd, aJ, ce, cf int32
	var cg, ch, aK, ci, aL, cj, aM, ck, cl, cm, cn, aN, co, aO, cp, aP int32
	var cq, cr, cs, ct, aQ, i, cu, aR, cv, aS, cw, cx, aT, aU, aV, cy int32
	var aW, cz, aX, cA, cB, f, aY, aZ, a0, cC, cD, j, a1, S, a2, a3 int32
	var a4, cE, a5, cF, a6, cG, cH, a7, a8, a9, ba, bb, bc, bd, T, be int32
	var bf, bg, bh, U, x, y, bi, bj, e, bk, p, bl, bm, k, bn, bo int32
	var bp, bq, r, z, cI, cJ, cK, A, br, bs, B, bt, bu, C, bv, bw int32
	var bx, s int32
	var cL, cM int64
	_, _ = bD, cK
	V = 0
	by = m.G0
	b = by - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	W = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cM
	if l3 == V {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto n
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30796
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, u+124823, b)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	bx = m.G1
	Fn11585(m, bx+102960, 21, bx+1119)
	a = m.M
	s = 0
f:
	m.G0 = b + 96
	return s
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < br {
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bs
	if bs != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30796
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, z+124823, b+32)
	a = m.M
	goto d
D:
	r = n + 2
	goto c
E:
	r = n + 3
	goto c
F:
	r = l2 + N
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto G
	}
	bL = m.G1
	bM = m.G6
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+55529)
	a = m.M
b:
	bh = m.G1
	Fn11585(m, bh+102960, 22, bh+1119)
	a = m.M
	U = 0
	if c == U {
		k = U
		goto j
	}
	p = U
k:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		k = p
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		k = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = p
j:
	if o == 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if q == 0 {
		s = k
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		s = k
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		s = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = k
	goto f
q:
	ae = 3
	af = l2 & ae
	if af == ae {
		P = l2
		goto H
	}
	L = b + 80 + l2<<2
	N = 0
I:
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if bG == 0 {
		goto F
	}
	O = N + 1
	if af^O != 3 {
		L = L + 4
		N = O
		goto I
	}
	P = l2 + O
H:
	if uint32(l2) < 3 {
		goto g
	}
	l = b + 80 + P<<2
	n = P
J:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if bH == 0 {
		r = n
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bI != 0 {
		goto K
	}
	r = n + 1
	goto c
A:
	K = 0
	bE = m.G1
	bF = Fn11713(m, l3, X, b+64, K, b+80, l2, t, bE+104311, K)
	a = m.M
	if bF < K {
		goto d
	}
	goto q
n:
	if l2 != 3 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto g
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	G = 0
	bz = m.G1
	bA = Fn11713(m, l3, X, b+64, G, b+80, l2, t, bz+104311, G)
	a = m.M
	if bA < G {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto q
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto o
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto p
K:
	bJ = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bJ == 0 {
		goto D
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bK == 0 {
		goto E
	}
	ag = n + 4
	if ag != 3 {
		l = l + 16
		n = ag
		goto J
	}
	goto g
a:
	bk = m.G1
	Fn11585(m, bk+102960, e, bk+1119)
	a = m.M
	p = aB
	goto k
r:
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		e = y
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		e = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = y
	goto a
G:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ai = b + 68
	aj = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[354])))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[355])))
	if Q != bO {
		goto S
	}
	ak = 24
T:
	al = *(*int32)(unsafe.Add(a, uint32(v+ak)))
	if al == 0 {
		goto s
	}
	bR = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, ai, -2147483646, 0)
	a = m.M
	d = bR
U:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if d == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bT = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[356])))
	if h == 0 {
		goto W
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 1
X:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[357])))
	w = m.Env.PyObject_VectorcallMethod(m, bV, b+64, int32(-2147483647), h)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if w == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	bW = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[358])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bX)+76))
	if az == 0 {
		goto Y
	}
	bY = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, o)
	a = m.M
	aA = bY
Z:
	aB = 0
	if aB <= aA {
		goto aa
	}
	e = 23
	goto a
s:
	bS = m.Env.PyObject_VectorcallDict(m, v, ai, int32(-2147483646), int32(0))
	a = m.M
	d = bS
	goto U
S:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+85)))
	if bP&8 == 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	ak = bQ
	goto T
W:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto b
	}
	T = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		bf = T
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto b
	}
	bf = be
ab:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
Y:
	bZ = m.Env.PyObject_SetAttr(m, c, ay, o)
	a = m.M
	aA = bZ
	goto Z
aa:
	b0 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[359])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b1)+76))
	if aD == 0 {
		goto ac
	}
	b2 = m.G5
	b3 = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aC, b2)
	a = m.M
	aE = b3
ad:
	R = 24
	if aE < 0 {
		e = R
		goto a
	}
	b6 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[360])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(b7)+76))
	if aG == 0 {
		goto ae
	}
	b8 = m.G5
	b9 = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, aF, b8)
	a = m.M
	aH = b9
af:
	if aH < 0 {
		e = R
		goto a
	}
	cc = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[361])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if aJ == 0 {
		goto ag
	}
	ce = m.G5
	cf = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aI, ce)
	a = m.M
	aK = cf
ah:
	if aK < 0 {
		e = R
		goto a
	}
	ci = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[362])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aM == 0 {
		goto ai
	}
	ck = m.G5
	cl = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, aL, ck)
	a = m.M
	aN = cl
aj:
	if 0 <= aN {
		goto ak
	}
	e = 25
	goto a
ac:
	b4 = m.G5
	b5 = m.Env.PyObject_SetAttr(m, c, aC, b4)
	a = m.M
	aE = b5
	goto ad
ae:
	ca = m.G5
	cb = m.Env.PyObject_SetAttr(m, c, aF, ca)
	a = m.M
	aH = cb
	goto af
ag:
	cg = m.G5
	ch = m.Env.PyObject_SetAttr(m, c, aI, cg)
	a = m.M
	aK = ch
	goto ah
ai:
	cm = m.G5
	cn = m.Env.PyObject_SetAttr(m, c, aL, cm)
	a = m.M
	aN = cn
	goto aj
ak:
	co = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[363])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cp)+76))
	if aP == 0 {
		goto al
	}
	cq = m.G30
	cr = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, cq)
	a = m.M
	aQ = cr
am:
	if 0 <= aQ {
		goto an
	}
	e = 26
	goto a
al:
	cs = m.G30
	ct = m.Env.PyObject_SetAttr(m, c, aO, cs)
	a = m.M
	aQ = ct
	goto am
an:
	i = m.Env.PyList_New(m, int32(0))
	a = m.M
	if i == 0 {
		e = 27
		goto a
	}
	cu = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[364])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if aS == 0 {
		goto ao
	}
	cw = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, c, aR, i)
	a = m.M
	aT = cw
ap:
	if 0 <= aT {
		goto aq
	}
	x = i
	y = 27
	goto r
ao:
	cx = m.Env.PyObject_SetAttr(m, c, aR, i)
	a = m.M
	aT = cx
	goto ap
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	cy = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[365])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aX == 0 {
		goto ar
	}
	cA = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	f = cA
as:
	aY = 28
	if f == 0 {
		e = aY
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ + 1
at:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	j = m.Env.PyObject_VectorcallMethod(m, cD, b+64, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto m
	}
	S = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		a3 = S
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2
au:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if j == 0 {
		e = aY
		goto a
	}
	cE = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[367])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cF)+76))
	if a6 == 0 {
		goto av
	}
	cG = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, j)
	a = m.M
	a7 = cG
aw:
	if 0 <= a7 {
		goto ax
	}
	x = j
	y = 28
	goto r
ar:
	cB = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	f = cB
	goto as
av:
	cH = m.Env.PyObject_SetAttr(m, c, a5, j)
	a = m.M
	a7 = cH
	goto aw
ax:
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
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		p = ba
		goto k
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	p = bc
	goto k
}
func Fn11719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bs, c, bt, U, V, Z, W, bu, bv, q, I, bw, bx, by, J int32
	var aa, d, bz, ab, bA, ac, bB, K, bC, bD, bE, ad, ae, bF, h, af int32
	var bG, ag, bH, ah, bI, bJ, L, ai, aj, b, bK, bL, ak, bM, al, bN int32
	var bO, v, am, an, bP, bQ, ao, bR, ap, bS, bT, l, bU, aq, N, bV int32
	var bW, bX, ar, w, as, at, bY, bZ, i, au, av, aw, O, ax, b0, b1 int32
	var ay, az, b2, aA, b3, aB, b4, b5, x, aC, aD, b6, b7, aE, b8, aF int32
	var b9, ca, n, cb, aG, P, cc, cd, ce, aH, y, aI, aJ, cf, cg, j int32
	var aK, aL, aM, Q, aN, ch, ci, aO, aP, cj, aQ, ck, aR, cl, cm, z int32
	var aS, aT, cn, co, aU, cp, aV, cq, cr, o, cs, aW, R, ct, cu, cv int32
	var aX, A, aY, aZ, cw, cx, k, a0, a1, a2, S, a3, cy, cz, a4, a5 int32
	var cA, r, a6, cB, cC, E, cD, cE, F, a7, a8, a9, ba, bb, cF, bc int32
	var bd, cG, cH, cI, cJ, e, f, g, be, bf, s, bg, t, u, bh, bi int32
	var bj, bk, bl, B, G, bm, X, C, D, bn, bo, p, T, bp, bq, br int32
	var H int32
	var cK int64
	_, _, _ = by, bE, cJ
	Y = 0
	bs = m.G0
	c = bs - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Y
	bt = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cK
	if l3 == Y {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto c
	}
	if U == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K + 108023
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K + 125401
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, K+124823, c+16)
	a = m.M
c:
	br = m.G1
	Fn11585(m, br+107504, 30, br+1119)
	a = m.M
	H = 0
e:
	m.G0 = c + 80
	return H
o:
	if h != 0 {
		goto J
	}
	af = m.G1
	Fn11585(m, af+107504, 31, af+1119)
	a = m.M
	p = 0
f:
	T = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if T == 0 {
		H = p
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		H = p
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bq
	if bq != 0 {
		H = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	H = p
	goto e
K:
	bF = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	h = bF
	goto o
L:
	if q == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
k:
	bz = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[369])))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ac == 0 {
		goto K
	}
	bB = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	h = bB
	goto o
m:
	if l2 != 1 {
		goto I
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = J
	d = J
	goto k
n:
	W = 0
	bu = m.G1
	bv = Fn11713(m, l3, l1+l2<<2, c+72, W, c+68, l2, U, bu+108023, W)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bv < W {
		goto L
	}
	if l2 != 0 {
		d = q
		goto k
	}
	if q != 0 {
		d = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I + 108023
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = I + 125401
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, I+124823, c+48)
	a = m.M
	goto c
H:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = V
	goto n
J:
	bG = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[370])))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ah == 0 {
		goto O
	}
	bI = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, h, ag)
	a = m.M
	L = bI
P:
	if L != 0 {
		goto Q
	}
	e = 0
	f = h
	g = 31
a:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		B = e
		G = g
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		B = e
		G = g
		goto g
	}
	bj = e
	bk = f
	bl = g
R:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	B = bj
	G = bl
g:
	bm = m.G1
	Fn11585(m, bm+107504, G, bm+1119)
	a = m.M
	X = 0
	if B == X {
		p = X
		goto f
	}
	C = X
	D = B
l:
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		p = C
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		p = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	p = C
	goto f
O:
	bJ = m.Env.PyObject_GetAttr(m, h, ag)
	a = m.M
	L = bJ
	goto P
d:
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bh {
		B = b
		G = u
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bi
	if bi != 0 {
		B = b
		G = u
		goto g
	}
	bj = b
	bk = t
	bl = u
	goto R
b:
	bg = m.G1
	Fn11585(m, bg+107504, s, bg+1119)
	a = m.M
	C = 0
	D = b
	goto l
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	b = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b == 0 {
		t = L
		u = 31
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bK))) = L
	bL = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[359])))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if al == 0 {
		goto S
	}
	bN = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, ak)
	a = m.M
	v = bN
T:
	if v != 0 {
		goto U
	}
	s = 32
	goto b
S:
	bO = m.Env.PyObject_GetAttr(m, d, ak)
	a = m.M
	v = bO
	goto T
U:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	bP = m.G5
	if v == bP {
		goto h
	}
	bQ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[359])))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ap == 0 {
		goto V
	}
	bS = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	l = bS
W:
	if l != 0 {
		goto X
	}
	s = 33
	goto b
h:
	b2 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[360])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aB == 0 {
		goto Y
	}
	b4 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	x = b4
Z:
	if x != 0 {
		goto aa
	}
	s = 34
	goto b
V:
	bT = m.Env.PyObject_GetAttr(m, d, ao)
	a = m.M
	l = bT
	goto W
X:
	bU = m.G1
	aq = 33
	N = m.Env.PyObject_Repr(m, l)
	a = m.M
	if N == 0 {
		e = b
		f = l
		g = aq
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[374])))
	bW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bX = m.G17
	if bW == bX {
		w = N
		goto r
	}
	ar = Fn11720(m, N, bV)
	a = m.M
	if ar != 0 {
		w = ar
		goto r
	}
	e = b
	f = l
	g = aq
	goto a
r:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[375])))
	i = m.Env.PyUnicode_Concat(m, bZ, w)
	a = m.M
	if i == 0 {
		t = w
		u = 33
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw <= O {
		goto u
	}
	if O <= aw>>1 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ax + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b0+O<<2))) = i
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto h
u:
	b1 = m.Env.PyList_Append(m, b, i)
	a = m.M
	if b1 != -1 {
		goto ac
	}
	e = b
	f = i
	g = 33
	goto a
Y:
	b5 = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	x = b5
	goto Z
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	b6 = m.G5
	if x == b6 {
		goto i
	}
	b7 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[360])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aF == 0 {
		goto ad
	}
	b9 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	n = b9
ae:
	if n != 0 {
		goto af
	}
	s = 35
	goto b
i:
	cj = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[361])))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aR == 0 {
		goto ag
	}
	cl = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, d, aQ)
	a = m.M
	z = cl
ah:
	if z != 0 {
		goto ai
	}
	s = 36
	goto b
ad:
	ca = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	n = ca
	goto ae
af:
	cb = m.G1
	aG = 35
	P = m.Env.PyObject_Repr(m, n)
	a = m.M
	if P == 0 {
		e = b
		f = n
		g = aG
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[374])))
	cd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ce = m.G17
	if cd == ce {
		y = P
		goto w
	}
	aH = Fn11720(m, P, cc)
	a = m.M
	if aH != 0 {
		y = aH
		goto w
	}
	e = b
	f = n
	g = aG
	goto a
w:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[376])))
	j = m.Env.PyUnicode_Concat(m, cg, y)
	a = m.M
	if j == 0 {
		t = y
		u = 35
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aM <= Q {
		goto z
	}
	if Q <= aM>>1 {
		goto z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aN + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q + 1
	ch = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ch+Q<<2))) = j
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto i
z:
	ci = m.Env.PyList_Append(m, b, j)
	a = m.M
	if ci != -1 {
		goto ak
	}
	e = b
	f = j
	g = 35
	goto a
ag:
	cm = m.Env.PyObject_GetAttr(m, d, aQ)
	a = m.M
	z = cm
	goto ah
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	cn = m.G5
	if z == cn {
		goto j
	}
	co = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[361])))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aV == 0 {
		goto al
	}
	cq = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, aU)
	a = m.M
	o = cq
am:
	if o != 0 {
		goto an
	}
	s = 37
	goto b
j:
	cA = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[371])))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a6 + 1
ao:
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[372])))
	E = m.Env.PyUnicode_Join(m, cC, b)
	a = m.M
	if E != 0 {
		goto ap
	}
	t = r
	u = 38
	goto d
al:
	cr = m.Env.PyObject_GetAttr(m, d, aU)
	a = m.M
	o = cr
	goto am
an:
	cs = m.G1
	aW = 37
	R = m.Env.PyObject_Repr(m, o)
	a = m.M
	if R == 0 {
		e = b
		f = o
		g = aW
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[374])))
	cu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cv = m.G17
	if cu == cv {
		A = R
		goto B
	}
	aX = Fn11720(m, R, ct)
	a = m.M
	if aX != 0 {
		A = aX
		goto B
	}
	e = b
	f = o
	g = aW
	goto a
B:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[377])))
	k = m.Env.PyUnicode_Concat(m, cx, A)
	a = m.M
	if k == 0 {
		t = A
		u = 37
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a2 <= S {
		goto E
	}
	if S <= a2>>1 {
		goto E
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a3 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S + 1
	cy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cy+S<<2))) = k
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto j
E:
	cz = m.Env.PyList_Append(m, b, k)
	a = m.M
	if cz != -1 {
		goto ar
	}
	e = b
	f = k
	g = 37
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = E
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = r
	F = m.Env.PyObject_VectorcallMethod(m, cE, c+72, int32(-2147483646), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if F == 0 {
		s = 38
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cF = m.G17
	if bb == cF {
		C = F
		D = b
		goto l
	}
	bc = m.G5
	if F == bc {
		C = bc
		D = b
		goto l
	}
	bd = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 30862
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cG
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, bd+30561, c)
	a = m.M
	e = b
	f = F
	g = 38
	goto a
}
func Fn12191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b1, b, b2, W, X, ao, Y, b3, b4, u, I, b5, b6, b7, J int32
	var ap, e, b8, aq, b9, ar, ca, K, cb, cc, cd, as, at, ce, f, au int32
	var cf, cg, av, aw, ax, v, ch, ay, ci, Z, L, N, O, az, P, c int32
	var E, g, k, cj, ck, aA, cl, aa, aB, ab, aC, aD, ac, ad, aE, aF int32
	var cm, cn, co, aG, aH, cp, aI, cq, aJ, cr, cs, h, aK, aL, aM, ct int32
	var cu, Q, aN, ae, aO, aP, aQ, aR, aS, aT, aU, aV, d, R, aW, aX int32
	var aY, cv, aZ, cw, a0, cx, cy, w, a1, cz, cA, S, a2, a3, a4, a5 int32
	var af, a6, a7, a8, cB, ag, cC, F, a9, ba, cD, cE, cF, bb, l, cG int32
	var bc, cH, bd, cI, cJ, j, ah, be, bf, cK, bg, cL, bh, cM, cN, x int32
	var cO, cP, ai, aj, bi, bj, bk, bl, G, y, bm, bn, bo, T, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, cQ, by, cR, bz, cS, cT, i, bA, bB int32
	var cU, cV, cW, U, bC, ak, bD, bE, bF, bG, bH, al, am, bI, bJ, z int32
	var A, B, bK, bL, bM, bN, bO, n, o, p, r, q, bP, bQ, bR, bS int32
	var bT, bU, s, t, bV, C, D, bW, bX, V, bY, bZ, b0, H int32
	var cX int64
	_, _ = b7, cd
	an = 0
	b1 = m.G0
	b = b1 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	b2 = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cX
	if l3 == an {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto b
	}
	if W == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 6192
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 125401
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, K+124823, b)
	a = m.M
b:
	b0 = m.G1
	Fn11952(m, b0+6157, 611, b0+1743)
	a = m.M
	H = 0
e:
	m.G0 = b + 80
	return H
r:
	if f != 0 {
		goto O
	}
	s = 0
	t = 612
a:
	bV = m.G1
	Fn11952(m, bV+6157, t, bV+1743)
	a = m.M
	C = s
	D = 0
s:
	if C == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		H = D
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		H = D
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		H = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	H = D
	goto e
P:
	ce = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	f = ce
	goto r
Q:
	if u == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
h:
	b8 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[379])))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if ar == 0 {
		goto P
	}
	ca = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	f = ca
	goto r
p:
	if l2 != 1 {
		goto N
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	e = J
	goto h
q:
	Y = 0
	b3 = m.G1
	b4 = Fn12121(m, l3, l1+l2<<2, b+64, Y, b+60, l2, W, b3+6192, Y)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b4 < Y {
		goto Q
	}
	if l2 != 0 {
		e = u
		goto h
	}
	if u != 0 {
		e = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 6192
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 125401
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, I+124823, b+32)
	a = m.M
	goto b
M:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ao + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto q
O:
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = m.G20
	if au == cf {
		goto T
	}
	cg = m.G21
	if au != cg {
		goto U
	}
T:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av <= 1073741823 {
		goto V
	}
	P = 0
	c = f
	E = 0
i:
	g = 0
	k = P
j:
	if E != 0 {
		goto W
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G20
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cj != ck {
		goto X
	}
	if aA <= k {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(cl+k<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aB < 1073741824 {
		aD = aB
		ac = aa
		goto t
	}
	ad = aa
u:
	d = ad
	R = k + 1
Y:
	if g == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aY + 1
Z:
	cv = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[380])))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if a0 == 0 {
		goto aa
	}
	cx = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, e, aZ)
	a = m.M
	w = cx
ab:
	a1 = 613
	if w != 0 {
		goto ac
	}
	n = d
	o = d
	p = a1
	r = c
	q = 0
c:
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bP {
		goto v
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	if bQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if n == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto l
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if q == 0 {
		s = o
		t = p
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bT {
		s = o
		t = p
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bU
	if bU != 0 {
		s = o
		t = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = o
	t = p
	goto a
w:
	n = 0
	o = d
	p = bO
	r = c
	q = af
	goto c
x:
	bO = 614
	goto w
y:
	bN = 0
	n = bN
	o = bK
	p = bL
	r = bM
	q = bN
	goto c
d:
	if B == 0 {
		s = z
		t = A
		goto a
	}
	bK = z
	bL = A
	bM = B
	goto y
z:
	al = 612
	am = 0
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		z = am
		A = al
		B = v
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		z = am
		A = al
		B = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	z = am
	A = al
	B = v
	goto d
A:
	if 1073741823 < Z {
		P = L
		c = N
		E = O
		goto i
	}
	az = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		P = L
		c = N
		E = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	P = L
	c = N
	E = O
	goto i
U:
	v = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if v == 0 {
		goto z
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ch)+112))
	if ay == 0 {
		goto z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = ci
	L = -1
	N = v
	O = ay
	goto A
V:
	aw = av + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	ax = 0
	Z = aw
	L = ax
	N = f
	O = ax
	goto A
f:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	cp = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[379])))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aJ == 0 {
		goto ad
	}
	cr = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, e, aI)
	a = m.M
	h = cr
ae:
	aK = 616
	if h == 0 {
		s = g
		t = aK
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aL + 1
af:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	Q = m.Env.PyObject_VectorcallMethod(m, cu, b+64, int32(-2147483647), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto m
	}
	ae = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		aP = ae
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO
ag:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if Q == 0 {
		s = g
		t = aK
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		C = g
		D = aT
		goto s
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	C = g
	D = aV
	goto s
W:
	aE = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aE != 0 {
		d = aE
		R = k
		goto Y
	}
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto f
	}
	cm = m.G22
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = Fn11987(m, aF, cn)
	a = m.M
	if co != 0 {
		goto ah
	}
	bK = g
	bL = 612
	bM = c
	goto y
t:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
	ad = ac
	goto u
X:
	if aA <= k {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aC {
		ad = ab
		goto u
	}
	aD = aC
	ac = ab
	goto t
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
ad:
	cs = m.Env.PyObject_GetAttr(m, e, aI)
	a = m.M
	h = cs
	goto ae
aa:
	cy = m.Env.PyObject_GetAttr(m, e, aZ)
	a = m.M
	w = cy
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	S = m.Env.PyObject_VectorcallMethod(m, cA, b+64, int32(-2147483646), int32(0))
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	af = 0
	if S == af {
		bO = a1
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	a8 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[383])))
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[384])))
	cC = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cB, ag, cC)
	a = m.M
	if F == 0 {
		goto ai
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		l = F
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a9 + 1
	l = F
G:
	cG = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[385])))
	cH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if bd == 0 {
		goto aj
	}
	cI = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, l, bc)
	a = m.M
	j = cI
ak:
	ah = 614
	if j != 0 {
		goto al
	}
	n = l
	o = d
	p = ah
	r = c
	q = af
	goto c
ai:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto am
	}
	cD = m.G11
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, ba, cE)
	a = m.M
	if cF == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	bb = Fn11955(m, ag)
	a = m.M
	if bb == 0 {
		goto x
	}
	l = bb
	goto G
aj:
	cJ = m.Env.PyObject_GetAttr(m, l, bc)
	a = m.M
	j = cJ
	goto ak
al:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	cK = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[386])))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bh == 0 {
		goto an
	}
	cM = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, e, bg)
	a = m.M
	x = cM
ao:
	if x != 0 {
		goto ap
	}
	n = 0
	o = d
	p = ah
	r = c
	q = j
	goto c
an:
	cN = m.Env.PyObject_GetAttr(m, e, bg)
	a = m.M
	x = cN
	goto ao
ap:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = m.G43
	if cO == cP {
		goto aq
	}
	G = j
	y = 0
	bm = -2147483646
	bn = b + 68
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	bo = 0
	T = Fn11940(m, G, bn, bm, bo)
	a = m.M
	if y == bo {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < br {
		goto I
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bs
	if bs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	if T != 0 {
		goto as
	}
	bv = 0
	n = bv
	o = d
	p = ah
	r = c
	q = bv
	goto c
aq:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bi {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bi + 1
at:
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
au:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	G = ai
	y = aj
	bm = 3
	bn = b + 64
	goto ar
as:
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	cQ = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[387])))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bz == 0 {
		goto av
	}
	cS = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, e, by)
	a = m.M
	i = cS
aw:
	bA = 615
	if i != 0 {
		goto ax
	}
	z = d
	A = bA
	B = c
	goto d
av:
	cT = m.Env.PyObject_GetAttr(m, e, by)
	a = m.M
	i = cT
	goto aw
ax:
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bB + 1
ay:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	U = m.Env.PyObject_VectorcallMethod(m, cW, b+64, int32(-2147483646), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto o
	}
	ak = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		bE = ak
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto o
	}
	bE = bD
az:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if U == 0 {
		z = d
		A = bA
		B = c
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bG {
		g = d
		k = R
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bH
	if bH != 0 {
		g = d
		k = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	g = d
	k = R
	goto j
}
func Fn12940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, bT, b, ak, al, h, am, O, P, an, Q, ao, R, ap, aq, ar int32
	var bU, as, bV, at, au, S, T, bW, U, V, q, r, bX, bY, bZ, b0 int32
	var av, W, aw, X, ax, Y, ay, B, b1, b2, b3, az, b4, aA, Z, b5 int32
	var aa, b6, v, aB, aC, b7, b8, b9, aD, e, ca, aE, cb, aF, cc, cd int32
	var f, aG, aH, aI, ce, cf, ab, ac, aJ, aK, aL, aM, w, s, aN, aO int32
	var ad, c, aP, aQ, aR, aS, aT, cg, ae, ch, x, aU, aV, ci, cj, ck int32
	var aW, d, cl, aX, cm, aY, cn, co, g, C, aZ, cp, cq, af, ag, a0 int32
	var a1, a2, a3, y, t, a4, a5, a6, i, a7, a8, a9, ba, bb, cr, bc int32
	var cs, bd, ct, cu, u, cv, cw, D, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, E, ah, ai, bv, bw, bx, aj int32
	var j, k, l, by, bz, n, o, bA, bB, p, F, bC, bD, G, bE, bF int32
	var H, bG, bH, bI, bJ, z, I, cx, cy, cz, J, bK, bL, K, bM, bN int32
	var L, bO, bP, bQ, bR, bS, A int32
	var cA, cB int64
	_, _ = b3, cz
	N = 0
	bT = m.G0
	b = bT - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ak = 3
	if ak < l2 {
		goto H
	}
	al = ak
I:
	h = m.Env.PyTuple_FromArray(m, l1+12, al+-3)
	a = m.M
	if h == 0 {
		A = N
		goto a
	}
	am = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto r
	}
	if O == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
K:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
J:
	aq = 3
	if l2 < aq {
		goto P
	}
	ar = aq
Q:
	bU = m.G1
	as = 0
	bV = Fn12822(m, l3, l1+l2<<2, b+80, 0, b+64, ar, O, bU+40556, as)
	a = m.M
	if bV < as {
		goto r
	}
	if 2 < l2 {
		goto b
	}
	at = 3
	au = l2 & at
	if au == at {
		V = l2
		goto R
	}
	S = b + 64 + l2<<2
	T = 0
S:
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if bW == 0 {
		goto T
	}
	U = T + 1
	if au^U != 3 {
		S = S + 4
		T = U
		goto S
	}
	V = l2 + U
R:
	if uint32(l2) < 3 {
		goto b
	}
	q = V
	r = b + 64 + V<<2
U:
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if bX == 0 {
		z = q
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bY != 0 {
		goto V
	}
	z = q + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 40556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 30796
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, I+124823, b+32)
	a = m.M
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bS = m.G1
	Fn12702(m, bS+40457, 883, bS+903)
	a = m.M
	A = N
a:
	m.G0 = b + 112
	return A
H:
	al = l2
	goto I
W:
	z = q + 2
	goto c
X:
	z = q + 3
	goto c
T:
	z = l2 + T
	goto c
b:
	az = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b5 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[391])))
	aa = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[392])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b5, aa, b6)
	a = m.M
	if v == 0 {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		e = v
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
	e = v
t:
	ca = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[393])))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aF == 0 {
		goto Z
	}
	cc = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, e, aE)
	a = m.M
	f = cc
aa:
	if f != 0 {
		goto ab
	}
	aG = 0
	bu = 884
	E = e
	ah = aG
	ai = aG
ac:
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		goto u
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	bx = m.G1
	Fn12702(m, bx+40457, bu, bx+903)
	a = m.M
	aj = 0
	if ah == aj {
		n = aj
		o = ai
		goto i
	}
	j = ah
	k = aj
	l = ai
e:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		n = k
		o = l
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		n = k
		o = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = k
	o = l
i:
	if o == 0 {
		p = n
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		p = n
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		p = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = n
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto k
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bI {
		A = p
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		A = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	A = p
	goto a
q:
	if l2 < 3 {
		goto ad
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	goto b
P:
	ar = l2
	goto Q
V:
	bZ = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bZ == 0 {
		goto W
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b0 == 0 {
		goto X
	}
	av = q + 4
	if av != 3 {
		q = av
		r = r + 16
		goto U
	}
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 40556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 30796
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, B+124823, b)
	a = m.M
	goto d
v:
	bt = m.G1
	Fn12702(m, bt+40457, br, bt+903)
	a = m.M
	j = c
	k = 0
	l = bs
	goto e
m:
	br = 885
	bs = 0
	goto v
n:
	bq = m.G1
	Fn12702(m, bq+40457, 884, bq+903)
	a = m.M
	p = 0
	goto f
Y:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto ah
	}
	b7 = m.G11
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aC, b8)
	a = m.M
	if b9 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aD = Fn12705(m, aa)
	a = m.M
	if aD == 0 {
		goto n
	}
	e = aD
	goto t
Z:
	cd = m.Env.PyObject_GetAttr(m, e, aE)
	a = m.M
	f = cd
	goto aa
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = m.G43
	if ce == cf {
		goto ai
	}
	w = f
	s = 0
	aN = b + 84
	aO = -2147483648
aj:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	c = Fn12691(m, w, aN, aO, ad)
	a = m.M
	if s == ad {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if c == 0 {
		goto n
	}
	aT = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[391])))
	ae = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[394])))
	ch = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ae, ch)
	a = m.M
	if x == 0 {
		goto ak
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		d = x
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aU + 1
	d = x
y:
	cl = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[395])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aY == 0 {
		goto al
	}
	cn = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, d, aX)
	a = m.M
	g = cn
am:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto an
	}
	if 1073741823 < C {
		goto z
	}
	aZ = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G43
	if cp == cq {
		goto ao
	}
	y = g
	t = 0
	a4 = b + 84
	a5 = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	a6 = 0
	i = Fn12691(m, y, a4, a5, a6)
	a = m.M
	if t == a6 {
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if i == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aq:
	cr = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[396])))
	cs = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if bd == 0 {
		goto ar
	}
	ct = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, Z, bc)
	a = m.M
	u = ct
as:
	if u != 0 {
		goto at
	}
	bu = 886
	E = c
	ah = c
	ai = i
	goto ac
ai:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aJ + 1
au:
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aK {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK + 1
av:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	w = ab
	s = ac
	aN = b + 80
	aO = 1
	goto aj
ak:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto aw
	}
	ci = m.G11
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aV, cj)
	a = m.M
	if ck == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aW = Fn12705(m, ae)
	a = m.M
	if aW == 0 {
		goto m
	}
	d = aW
	goto y
al:
	co = m.Env.PyObject_GetAttr(m, d, aX)
	a = m.M
	g = co
	goto am
an:
	if 1073741823 < C {
		goto C
	}
	bn = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bo = m.G1
	Fn12702(m, bo+40457, 885, bo+903)
	a = m.M
	bp = 0
	j = c
	k = bp
	l = bp
	goto e
ao:
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a0 + 1
ax:
	a1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a1 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a1 + 1
ay:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	y = af
	t = ag
	a4 = b + 80
	a5 = 2
	goto ap
ar:
	cu = m.Env.PyObject_GetAttr(m, Z, bc)
	a = m.M
	u = cu
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	D = m.Env.PyObject_VectorcallMethod(m, cw, b+80, int32(-2147483641), int32(0))
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if D == 0 {
		br = 886
		bs = i
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	bk = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bl {
		j = c
		k = bk
		l = i
		goto e
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl + 1
	j = c
	k = bm
	l = i
	goto e
}
func Fn13285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, bV, b, aA, J, aB, Z, aC, aa, aD, ab, aE, bW, bX, ac, aF int32
	var ad, aG, ae, aH, K, bY, bZ, b0, b1, b2, aI, aJ, af, ag, b3, ah int32
	var ai, x, y, b4, b5, b6, b7, aK, b8, aj, b9, z, L, A, ca, cb int32
	var cc, cd, ce, cf, e, aL, aM, cg, ak, ch, ci, cj, ck, cl, cm, cn int32
	var k, aN, aO, q, aP, aQ, aR, aS, co, al, cp, cq, cr, cs, ct, cu int32
	var cv, l, am, c, aT, aU, aV, aW, aX, aY, f, aZ, cw, an, cx, cy int32
	var cz, cA, cB, cC, cD, d, a0, a1, a2, a3, g, a4, cE, ao, cF, cG int32
	var cH, cI, cJ, cK, cL, n, a5, a6, o, ap, a7, a8, a9, ba, N, h int32
	var cM, aq, cN, cO, cP, cQ, cR, cS, cT, i, bb, bc, j, bd, cU, ar int32
	var cV, cW, cX, cY, cZ, c0, c1, p, be, bf, bg, bh, B, bi, bj, bk int32
	var bl, bm, G, bn, bo, bp, bq, br, bs, bt, bu, bv, as, at, au, bw int32
	var bx, by, bz, av, aw, ax, ay, bA, C, D, E, r, s, t, F, bB int32
	var O, P, Q, R, bC, bD, u, v, w, bE, bF, bG, bH, S, bI, bJ int32
	var T, bK, bL, U, bM, bN, H, V, c2, c3, c4, W, bO, bP, X, bQ int32
	var bR, Y, bS, bT, bU, I int32
	var c5, c6 int64
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk float64
	_, _ = b0, c4
	az = 0
	bV = m.G0
	b = bV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aA = m.G1
	c5 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	if l3 == az {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto n
	}
	aB = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 42587
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 30796
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, K+124823, b)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bQ {
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bR
	if bR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	bU = m.G1
	Fn13246(m, bU+42578, 40, bU+828)
	a = m.M
	I = 0
e:
	m.G0 = b + 96
	return I
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bO {
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bP
	if bP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 42587
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 30796
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, V+124823, b+32)
	a = m.M
	goto c
P:
	H = y + 2
	goto a
Q:
	H = y + 3
	goto a
R:
	H = l2 + ag
	goto a
f:
	b8 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[400])))
	b9 = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aj == b9 {
		goto S
	}
	ca = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cb = m.G35
	if ca != cb {
		goto T
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(A)+8))
	c8 = *(*float64)(unsafe.Add(a, uint32(aj)+8))
	cc = m.Env.PyFloat_FromDouble(m, base.F64_mul(c7, c8))
	a = m.M
	e = cc
q:
	aL = 0
	if e != 0 {
		goto U
	}
	aM = 0
	aN = aM
	aO = aM
V:
	bx = aN
	by = 0
	bz = aO
W:
	av = bx
	aw = 0
	ax = by
	ay = bz
r:
	bA = 0
	C = av
	D = aw
	E = ax
	r = bA
	s = bA
	t = ay
	F = 41
b:
	Fn13239(m, C)
	a = m.M
	Fn13239(m, E)
	a = m.M
	Fn13239(m, D)
	a = m.M
	bB = m.G1
	Fn13246(m, bB+42578, F, bB+828)
	a = m.M
	if r == 0 {
		u = s
		v = t
		w = aL
		goto i
	}
	O = r
	P = s
	Q = t
	R = aL
X:
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		u = P
		v = Q
		w = R
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		u = P
		v = Q
		w = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	u = P
	v = Q
	w = R
i:
	if u == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	if v == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if S == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if T == 0 {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		I = w
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bM {
		I = w
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bN
	if bN != 0 {
		I = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	I = w
	goto e
s:
	aI = 3
	aJ = l2 & aI
	if aJ == aI {
		ai = l2
		goto Y
	}
	af = b + 80 + l2<<2
	ag = 0
Z:
	b3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b3 == 0 {
		goto R
	}
	ah = ag + 1
	if aJ^ah != 3 {
		af = af + 4
		ag = ah
		goto Z
	}
	ai = l2 + ah
Y:
	if uint32(l2) < 3 {
		goto f
	}
	x = b + 80 + ai<<2
	y = ai
aa:
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if b4 == 0 {
		H = y
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if b5 != 0 {
		goto ab
	}
	H = y + 1
	goto a
M:
	b1 = m.G1
	b2 = Fn13286(m, l3, aB, b+64, b+80, l2, J, b1+42587)
	a = m.M
	if b2 < 0 {
		goto c
	}
	goto s
n:
	if l2 != 3 {
		goto O
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	goto f
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	bW = m.G1
	bX = Fn13286(m, l3, aB, b+64, b+80, l2, J, bW+42587)
	a = m.M
	if bX < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
p:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	goto o
N:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	goto p
ab:
	b6 = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if b6 == 0 {
		goto P
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if b7 == 0 {
		goto Q
	}
	aK = y + 4
	if aK != 3 {
		x = x + 16
		y = aK
		goto aa
	}
	goto f
S:
	ce = m.G5
	cf = m.Env.PyNumber_Multiply(m, ce, A)
	a = m.M
	e = cf
	goto q
T:
	cd = Fn13287(m, aj, A)
	a = m.M
	e = cd
	goto q
ai:
	q = Fn13288(m, e, k)
	a = m.M
	if q != 0 {
		goto aj
	}
	bx = e
	by = k
	bz = 0
	goto W
U:
	cg = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[401])))
	ch = m.G5
	if ak == ch {
		goto ak
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cj = m.G35
	if ci != cj {
		goto al
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(L)+8))
	da = *(*float64)(unsafe.Add(a, uint32(ak)+8))
	ck = m.Env.PyFloat_FromDouble(m, base.F64_mul(c9, da))
	a = m.M
	k = ck
t:
	if k != 0 {
		goto ai
	}
	aN = e
	aO = 0
	goto V
ak:
	cm = m.G5
	cn = m.Env.PyNumber_Multiply(m, cm, L)
	a = m.M
	k = cn
	goto t
al:
	cl = Fn13287(m, ak, L)
	a = m.M
	k = cl
	goto t
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	co = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[402])))
	cp = m.G5
	if al == cp {
		goto am
	}
	cq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cr = m.G35
	if cq != cr {
		goto an
	}
	db = *(*float64)(unsafe.Add(a, uint32(z)+8))
	dc = *(*float64)(unsafe.Add(a, uint32(al)+8))
	cs = m.Env.PyFloat_FromDouble(m, base.F64_mul(db, dc))
	a = m.M
	l = cs
w:
	if l != 0 {
		goto ao
	}
	am = 0
	av = am
	aw = q
	ax = am
	ay = am
	goto r
am:
	cu = m.G5
	cv = m.Env.PyNumber_Multiply(m, cu, z)
	a = m.M
	l = cv
	goto w
an:
	ct = Fn13287(m, al, z)
	a = m.M
	l = ct
	goto w
ao:
	c = Fn13288(m, q, l)
	a = m.M
	if c == 0 {
		aT = 0
		av = aT
		aw = q
		ax = l
		ay = aT
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	aY = 42
	f = Fn13289(m, A, c)
	a = m.M
	if f != 0 {
		goto ap
	}
	aZ = 0
	a0 = aZ
	a1 = aZ
aq:
	as = a0
	at = 0
	au = a1
z:
	bw = 0
	C = as
	D = bw
	E = at
	r = c
	s = bw
	t = au
	F = aY
	goto b
ar:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	g = Fn13289(m, z, c)
	a = m.M
	if g != 0 {
		goto as
	}
	a4 = 0
	as = a4
	at = d
	au = a4
	goto z
ap:
	cw = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[403])))
	cx = m.G5
	if an == cx {
		goto at
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cz = m.G35
	if cy != cz {
		goto au
	}
	dd = *(*float64)(unsafe.Add(a, uint32(f)+8))
	de = *(*float64)(unsafe.Add(a, uint32(an)+8))
	cA = m.Env.PyFloat_FromDouble(m, base.F64_mul(dd, de))
	a = m.M
	d = cA
B:
	if d != 0 {
		goto ar
	}
	a0 = f
	a1 = 0
	goto aq
at:
	cC = m.G5
	cD = m.Env.PyNumber_Multiply(m, cC, f)
	a = m.M
	d = cD
	goto B
au:
	cB = Fn13287(m, an, f)
	a = m.M
	d = cB
	goto B
as:
	cE = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[404])))
	cF = m.G5
	if ao == cF {
		goto av
	}
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cH = m.G35
	if cG != cH {
		goto aw
	}
	df = *(*float64)(unsafe.Add(a, uint32(g)+8))
	dg = *(*float64)(unsafe.Add(a, uint32(ao)+8))
	cI = m.Env.PyFloat_FromDouble(m, base.F64_mul(df, dg))
	a = m.M
	n = cI
C:
	if n != 0 {
		goto ax
	}
	as = g
	at = d
	au = 0
	goto z
av:
	cK = m.G5
	cL = m.Env.PyNumber_Multiply(m, cK, g)
	a = m.M
	n = cL
	goto C
aw:
	cJ = Fn13287(m, ao, g)
	a = m.M
	n = cJ
	goto C
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	o = Fn13289(m, d, n)
	a = m.M
	if o == 0 {
		ap = 0
		C = ap
		D = n
		E = d
		r = c
		s = ap
		t = ap
		F = aY
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	N = 43
	h = Fn13289(m, A, c)
	a = m.M
	if h != 0 {
		goto ay
	}
	bn = 0
	bo = N
az:
	bp = 0
	bq = bn
	br = bo
aA:
	bs = 0
	C = bp
	D = bs
	E = bs
	r = c
	s = o
	t = bq
	F = br
	goto b
aB:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bt + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = c
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bu + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = o
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bv {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bv + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = B
	O = c
	P = o
	Q = B
	R = G
	goto X
ay:
	cM = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[405])))
	cN = m.G5
	if aq == cN {
		goto aF
	}
	cO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cP = m.G35
	if cO != cP {
		goto aG
	}
	dh = *(*float64)(unsafe.Add(a, uint32(h)+8))
	di = *(*float64)(unsafe.Add(a, uint32(aq)+8))
	cQ = m.Env.PyFloat_FromDouble(m, base.F64_mul(dh, di))
	a = m.M
	i = cQ
G:
	if i != 0 {
		goto aH
	}
	bp = h
	bq = 0
	br = N
	goto aA
aF:
	cS = m.G5
	cT = m.Env.PyNumber_Multiply(m, cS, h)
	a = m.M
	i = cT
	goto G
aG:
	cR = Fn13287(m, aq, h)
	a = m.M
	i = cR
	goto G
aH:
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	j = Fn13289(m, z, c)
	a = m.M
	if j != 0 {
		goto aI
	}
	bd = 0
	be = bd
	bf = bd
aJ:
	C = be
	D = i
	E = 0
	r = c
	s = o
	t = bf
	F = N
	goto b
aK:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	B = Fn13288(m, i, p)
	a = m.M
	if B != 0 {
		goto aL
	}
	bi = 0
	C = bi
	D = i
	E = p
	r = c
	s = o
	t = bi
	F = N
	goto b
aI:
	cU = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[406])))
	cV = m.G5
	if ar == cV {
		goto aM
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cX = m.G35
	if cW != cX {
		goto aN
	}
	dj = *(*float64)(unsafe.Add(a, uint32(j)+8))
	dk = *(*float64)(unsafe.Add(a, uint32(ar)+8))
	cY = m.Env.PyFloat_FromDouble(m, base.F64_mul(dj, dk))
	a = m.M
	p = cY
J:
	if p != 0 {
		goto aK
	}
	be = j
	bf = 0
	goto aJ
aM:
	c0 = m.G5
	c1 = m.Env.PyNumber_Multiply(m, c0, j)
	a = m.M
	p = c1
	goto J
aN:
	cZ = Fn13287(m, ar, j)
	a = m.M
	p = cZ
	goto J
aL:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	G = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if G != 0 {
		goto aB
	}
	bn = B
	bo = 44
	goto az
}
func Fn13402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, bL, b, h, I, bM, J, K, W, L, X, N, Y, O, Z, bN int32
	var bO, aa, bP, s, ab, n, bQ, P, bR, Q, bS, t, ac, R, S, ad int32
	var T, ae, U, af, bT, u, ag, o, bU, ah, ai, bV, bW, bX, j, bY int32
	var aj, ak, al, c, bZ, am, b0, b1, an, ao, b2, ap, b3, aq, b4, b5 int32
	var b6, b7, ar, as, at, au, b8, av, b9, ca, aw, ax, ay, az, cb, aA int32
	var cc, cd, aB, ce, aC, cf, aD, cg, ch, aE, ci, aF, cj, aG, ck, cl int32
	var aH, cm, aI, cn, aJ, co, cp, g, p, cq, aK, cr, aL, cs, ct, d int32
	var aM, cu, aN, cv, cw, cx, cy, v, aO, aP, aQ, cz, w, aR, aS, aT int32
	var e, cA, aU, cB, aV, cC, cD, aW, cE, aX, cF, cG, aY, k, aZ, a0 int32
	var a1, a2, cH, a3, cI, a4, cJ, cK, a5, a6, a7, cL, a8, cM, a9, cN int32
	var cO, ba, bb, bc, bd, be, bf, bg, bh, cP, l, i, bi, bj, bk, bl int32
	var x, bm, bn, f, bo, q, y, bp, bq, z, br, bs, A, bt, bu, B int32
	var bv, bw, bx, by, V, C, cQ, cR, cS, D, bz, bA, E, bB, bC, F int32
	var bD, bE, G, bF, bG, bH, bI, bJ, r int32
	var bK, cT, cU int64
	_, _, _ = bU, bX, cS
	H = 0
	bL = m.G0
	b = bL - 112
	m.G0 = b
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == H {
		r = H
		goto e
	}
	I = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	cT = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cU
	if l3 == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto g
	}
	if J == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30796
	bU = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto H
	}
	ah = o + 6360
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 3 {
		goto J
	}
	ai = 4
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, o+124823, b)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bH {
		goto v
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	bJ = m.G1
	Fn13344(m, bJ+102310, 39, bJ+1379)
	a = m.M
	r = H
e:
	m.G0 = b + 112
	return r
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if D == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30796
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, C+124823, b+32)
	a = m.M
	goto g
b:
	bY = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[411])))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bZ)+76))
	if am == 0 {
		goto L
	}
	b0 = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, al)
	a = m.M
	an = b0
M:
	ao = 0
	if ao <= an {
		goto N
	}
	f = 40
a:
	bo = m.G1
	Fn13344(m, bo+102310, f, bo+1379)
	a = m.M
	q = ao
w:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bx {
		r = q
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		r = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = q
	goto e
q:
	switch l2 + -3 {
	case 0:
		R = 0
		goto x
	case 1:
		goto O
	default:
		goto G
	}
r:
	bN = m.G1
	bO = Fn13391(m, l3, l1+l2<<2, b+64, h, b+96, l2, J, bN+104311, 1)
	a = m.M
	if bO < 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa != 0 {
		n = aa
		goto P
	}
	bP = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[410])))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	n = s
P:
	if 2 < uint32(l2) {
		j = n
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bQ != 0 {
		goto R
	}
	V = l2
	goto k
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	goto r
t:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	goto s
u:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	goto t
F:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < W {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = W + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	goto u
R:
	P = l2 + 1
	if P == 3 {
		j = n
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if bR == 0 {
		V = P
		goto k
	}
	Q = l2 + 2
	if Q == 3 {
		j = n
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+96+Q<<2)))
	if bS == 0 {
		V = Q
		goto k
	}
	j = n
	goto b
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ae {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ae + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if R != 0 {
		j = R
		goto b
	}
	bT = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[410])))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	j = u
	goto b
O:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	R = t
	goto x
H:
	ah = o + 7330
	goto I
J:
	ai = 3
	goto K
L:
	b1 = m.Env.PyObject_SetAttr(m, c, aj, al)
	a = m.M
	an = b1
	goto M
N:
	b2 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[412])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b3)+76))
	if aq == 0 {
		goto ab
	}
	b4 = m.G30
	b5 = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, b4)
	a = m.M
	ar = b5
ac:
	if 0 <= ar {
		goto ad
	}
	f = 41
	goto a
ab:
	b6 = m.G30
	b7 = m.Env.PyObject_SetAttr(m, c, ap, b6)
	a = m.M
	ar = b7
	goto ac
ad:
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[413])))
	au = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[414])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b8)+76))
	if av == 0 {
		goto ae
	}
	b9 = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, at)
	a = m.M
	aw = b9
af:
	if 0 <= aw {
		goto ag
	}
	f = 42
	goto a
ae:
	ca = m.Env.PyObject_SetAttr(m, c, au, at)
	a = m.M
	aw = ca
	goto af
ag:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[415])))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[416])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cb)+76))
	if aA == 0 {
		goto ah
	}
	cc = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, ay)
	a = m.M
	aB = cc
ai:
	if 0 <= aB {
		goto aj
	}
	f = 45
	goto a
ah:
	cd = m.Env.PyObject_SetAttr(m, c, az, ay)
	a = m.M
	aB = cd
	goto ai
aj:
	ce = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[417])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aD == 0 {
		goto ak
	}
	cg = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aC, ak)
	a = m.M
	aE = cg
al:
	if 0 <= aE {
		goto am
	}
	f = 51
	goto a
ak:
	ch = m.Env.PyObject_SetAttr(m, c, aC, ak)
	a = m.M
	aE = ch
	goto al
am:
	ci = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[418])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aG == 0 {
		goto an
	}
	ck = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, aF, h)
	a = m.M
	aH = ck
ao:
	if 0 <= aH {
		goto ap
	}
	f = 52
	goto a
an:
	cl = m.Env.PyObject_SetAttr(m, c, aF, h)
	a = m.M
	aH = cl
	goto ao
ap:
	cm = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[417])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aJ == 0 {
		goto aq
	}
	co = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	g = co
ar:
	p = 53
	if g == 0 {
		f = p
		goto a
	}
	cq = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[418])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aL == 0 {
		goto as
	}
	cs = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	d = cs
at:
	if d != 0 {
		goto au
	}
	aM = 0
	l = aM
	i = aM
c:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if i == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if l == 0 {
		f = p
		goto a
	}
	x = l
av:
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		f = p
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		f = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = p
	goto a
aq:
	cp = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	g = cp
	goto ar
as:
	ct = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	d = ct
	goto at
au:
	cu = m.G1
	aN = m.G5
	cv = m.G10
	if d != aN {
		goto aw
	}
	be = cu + 77715
	bf = aN
	bg = 0
	bh = cv
ax:
	cP = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, cP, be)
	a = m.M
	l = bf
	i = bg
	goto c
aw:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = m.G9
	if cw != cx {
		goto ay
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if cy != 1 {
		goto az
	}
	e = d
d:
	cA = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[410])))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cB)+64))
	if aV == 0 {
		goto aA
	}
	cC = m.G1
	cD = m.Env.Py_EnterRecursiveCall(m, cC+19531)
	a = m.M
	if cD == 0 {
		goto aB
	}
	l = 0
	i = e
	goto c
z:
	l = d
	i = 0
	goto c
A:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = aT
	goto d
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	cz = m.G9
	w = Fn13347(m, cz, b+68, -2147483647)
	a = m.M
	if w == aQ {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		e = w
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		e = w
		goto d
	}
	aT = w
	goto A
az:
	v = m.Env.PyDict_Copy(m, d)
	a = m.M
	if v == 0 {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		e = v
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP == 0 {
		aT = v
		goto A
	}
	e = v
	goto d
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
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
	cH = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[419])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if a4 == 0 {
		goto aC
	}
	cJ = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, c, a3, k)
	a = m.M
	a5 = cJ
aD:
	if a5 < 0 {
		x = k
		goto av
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cL = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[420])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cM)+76))
	if a9 == 0 {
		goto aE
	}
	cN = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, c, a8, j)
	a = m.M
	ba = cN
aF:
	if 0 <= ba {
		goto aG
	}
	f = 57
	goto a
aA:
	aY = m.Env.PyObject_Call(m, g, aU, e)
	a = m.M
	if aY != 0 {
		k = aY
		goto B
	}
	l = 0
	i = e
	goto c
aB:
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, g, aU, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aW != 0 {
		k = aW
		goto B
	}
	cE = m.G1
	aX = 0
	cF = m.G12
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG != 0 {
		l = aX
		i = e
		goto c
	}
	be = cE + 56327
	bf = aX
	bg = e
	bh = cF
	goto ax
aC:
	cK = m.Env.PyObject_SetAttr(m, c, a3, k)
	a = m.M
	a5 = cK
	goto aD
aE:
	cO = m.Env.PyObject_SetAttr(m, c, a8, j)
	a = m.M
	ba = cO
	goto aF
aG:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		q = bb
		goto w
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	q = bd
	goto w
}
func Fn13648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, b, ae, bR, S, T, af, U, ag, bS, ah, bT, ai, bU, aj, bV int32
	var ak, V, bW, w, bX, bY, bZ, x, al, am, y, an, W, X, ao, b0 int32
	var ap, b1, aq, i, c, j, z, b2, b3, q, ar, as, at, au, b4, b5 int32
	var A, av, aw, k, b6, ax, ay, az, b7, b8, b9, B, aA, aB, aC, l int32
	var aD, f, Y, ca, aE, aF, Z, aG, r, aH, aa, aI, aJ, aK, aL, aM int32
	var d, e, C, aN, aO, cb, cc, D, aP, aQ, aR, aS, aT, E, aU, aV int32
	var aW, aX, aY, aZ, n, F, G, cd, ce, H, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, I, a9, ba, bb, bc, bd, be, J, bf, bg, K, bh, bi int32
	var bj, L, bk, bl, bm, bn, bo, h, s, bp, g, ab, cf, bq, br, ac int32
	var bs, t, bt, ad, bu, u, v, bv, bw, bx, by, N, bz, bA, bB, bC int32
	var bD, bE, o, O, P, cg, ch, Q, bF, bG, bH, bI, bJ, bK, bL, p int32
	var bM, bN, bO, bP, R int32
	var ci int64
	_, _, _, _, _ = bZ, b6, b9, ce, ch
	bQ = m.G0
	b = bQ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	ci = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	if l3 == 0 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto f
	}
	if S == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 56731
	b6 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto S
	}
	ax = k + 6360
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	if l2 < 1 {
		goto U
	}
	ay = 2
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	if l2 < 1 {
		goto W
	}
	az = k + 30796
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, k+124823, b)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aC = m.G1
	Fn13461(m, aC+56706, 309, aC+2597)
	a = m.M
	R = 0
h:
	m.G0 = b + 112
	return R
c:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto C
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		R = p
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		R = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	R = p
	goto h
a:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(s)+92))
	g = *(*int32)(unsafe.Add(a, uint32(bp)))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(bp))) = ab
	if g == ab {
		goto Y
	}
	cf = m.G5
	if g != cf {
		goto Z
	}
Y:
	if g == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	bu = 0
	u = bu
	v = bu
	bv = ab
aa:
	Fn13593(m, s, b+88, b+92, b+96)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto D
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	by = *(*int32)(unsafe.Add(a, uint32(s)+92))
	N = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bv
	if N == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto j
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	if v == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bE
	if bE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if P == 0 {
		goto E
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if cg == o {
		goto E
	}
	ch = m.Env.PyException_SetTraceback(m, P, o)
	a = m.M
E:
	Q = *(*int32)(unsafe.Add(a, uint32(s)+88))
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = P
	if Q == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bF {
		goto m
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG
	if bG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	if O == 0 {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bL = m.G1
	Fn13461(m, bL+56706, h, bL+2597)
	a = m.M
	p = 0
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	Fn13593(m, l, b+108, b+104, b+100)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ab:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, cc, b+64, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto G
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if D == 0 {
		goto ac
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto H
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = C
	if E == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto r
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto I
	}
	cd = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if cd == n {
		goto I
	}
	ce = m.Env.PyException_SetTraceback(m, G, n)
	a = m.M
I:
	H = *(*int32)(unsafe.Add(a, uint32(l)+88))
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = G
	if H == 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	if F == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	a4 = 312
	if n == 0 {
		h = a4
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		h = a4
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	a7 = 312
	if a6 != 0 {
		h = a7
		goto a
	}
	bn = n
	bo = a7
ad:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	h = bo
	goto a
d:
	aM = 0
	d = aM
	e = aM
	C = Y
	goto F
ae:
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto J
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		p = q
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		p = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = q
	goto c
af:
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l)+92))
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = Y
	if f == Y {
		goto ag
	}
	ca = m.G5
	if f != ca {
		goto ah
	}
ag:
	if f == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	if z == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 2
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, b3, b+64, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto L
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if q == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
ai:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.Env.PyObject_VectorcallMethod(m, b5, b+64, int32(-2147483647), au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto M
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if A != 0 {
		goto ae
	}
	h = 314
	goto a
z:
	switch l2 + -1 {
	case 0:
		W = 0
		goto N
	case 1:
		goto aj
	default:
		goto R
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	if am != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
A:
	bS = m.G1
	ah = 0
	bT = Fn13583(m, l3, l1+l2<<2, b+64, b+80, l2, S, bS+56731, ah)
	a = m.M
	if bT < ah {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai != 0 {
		V = ai
		goto ak
	}
	bU = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aj {
		goto al
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aj + 1
al:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	V = ak
ak:
	if l2 != 0 {
		i = V
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bW != 0 {
		i = V
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 56731
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 125401
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, w+124823, b+32)
	a = m.M
	goto f
B:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ag {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ag + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	goto A
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < af {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = af + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto B
N:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ao {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ao + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	if W != 0 {
		i = W
		goto e
	}
	b0 = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ap {
		goto ap
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = ap + 1
ap:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	i = aq
	goto e
aj:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = an + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	W = y
	goto N
S:
	ax = k + 7330
	goto T
U:
	ay = 1
	goto V
W:
	az = k + 125401
	goto X
ah:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
ar:
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if r != 0 {
		goto as
	}
	aa = 0
O:
	d = aa
	e = Z
	C = f
	goto F
as:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		aa = r
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
	aa = r
	goto O
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	I = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = C
	if I == 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto x
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		goto y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto y
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	bj = 314
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		h = bj
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		h = bj
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	bm = 314
	if bl != 0 {
		h = bm
		goto a
	}
	bn = L
	bo = bm
	goto ad
Z:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bs {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bs + 1
at:
	t = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if t != 0 {
		goto au
	}
	ad = 0
P:
	u = ad
	v = ac
	bv = g
	goto aa
au:
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		ad = t
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bt + 1
	ad = t
	goto P
}
