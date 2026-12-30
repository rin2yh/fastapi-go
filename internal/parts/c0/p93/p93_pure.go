//go:build !arm64 && !amd64

package p93

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p92"
	"unsafe"
)

func Fn641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 83250
	b6 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	aB = r + 5792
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
	aD = r + 24710
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, r+98279, b)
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
	Fn393(m, aI+83231, 1180, aI+1936)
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
	Fn393(m, bG+83231, ag, bG+1936)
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
	bP = Fn529(m, l3, l1+l2<<2, b+64, U, b+80, l2, Q, bO+83250, U)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 83250
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 98896
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, B+98279, b+32)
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
	aB = r + 6863
	goto P
Q:
	aC = 1
	goto R
S:
	aD = r + 98896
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
	Fn393(m, bE+83231, j, bE+1936)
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
	Fn393(m, a5+83231, 1192, a5+1936)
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
func Fn698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, ab, bK, N, O, ac, P, ad, Q, bL, bM, ae, bN, af, bO int32
	var ag, R, bP, B, bQ, bR, bS, C, ah, ai, D, aj, S, T, ak, bT int32
	var al, bU, bV, bW, k, bX, am, an, ao, bY, bZ, b0, E, ap, aq, ar int32
	var o, b1, j, b2, b3, as, b4, b5, at, b6, b7, p, au, av, aw, ax int32
	var ay, b8, U, b9, q, az, aA, ca, cb, cc, aB, h, r, cd, ce, V int32
	var W, aC, aD, aE, aF, s, l, aG, aH, aI, cf, cg, t, aJ, aK, aL int32
	var aM, aN, aO, aP, ch, ci, F, aQ, aR, aS, aT, aU, c, cj, aV, ck int32
	var aW, cl, cm, f, cn, co, cp, cq, aX, aY, aZ, a0, G, a1, cr, cs int32
	var i, a2, a3, ct, cu, cv, cw, a4, a5, cx, X, cy, u, a6, a7, cz int32
	var cA, cB, a8, n, a9, cC, cD, g, ba, bb, bc, bd, cE, cF, be, bf int32
	var bg, cG, Y, H, bh, bi, bj, bk, bl, cH, cI, bm, cJ, cK, v, bn int32
	var bo, bp, bq, br, cL, cM, bs, cN, cO, w, bt, bu, bv, bw, x, y int32
	var bx, by, I, J, bz, bA, bB, bC, z, bD, Z, aa, d, bE, e, K int32
	var bF, bG, L, bH, bI, A int32
	var cP int64
	_, _, _ = bS, bX, b0
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	cP = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	if l3 == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto f
	}
	if N == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 90568
	bX = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	am = k + 5792
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 1 {
		goto O
	}
	an = 2
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if l2 < 1 {
		goto Q
	}
	ao = k + 24710
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, k+98279, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	ar = m.G1
	Fn393(m, ar+90549, 1882, ar+1936)
	a = m.M
	A = 0
e:
	m.G0 = b + 80
	return A
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		A = e
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		A = e
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		A = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	A = e
	goto e
a:
	bE = m.G1
	Fn393(m, bE+90549, d, bE+1936)
	a = m.M
	e = 0
	goto b
i:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = Z
	goto a
c:
	bD = m.G1
	Fn393(m, bD+90549, z, bD+1936)
	a = m.M
	e = 0
	goto b
p:
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	z = bC
	goto c
q:
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		z = J
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		z = J
		goto c
	}
	bB = I
	bC = J
	goto p
r:
	cj = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[2])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aW == 0 {
		goto S
	}
	cl = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, aV)
	a = m.M
	f = cl
T:
	if f != 0 {
		goto U
	}
	d = 1938
	goto a
j:
	b1 = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == b1 {
		c = j
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+87)))
	if b3&1 != 0 {
		goto V
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	at = 1933
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	p = Fn404(m, b7, b+68, -2147483647)
	a = m.M
	if p == as {
		d = at
		goto a
	}
	au = 0
	Fn406(m, p, au, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		d = at
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	ax = 1933
	if aw != 0 {
		d = ax
		goto a
	}
	Z = ax
	aa = p
	goto i
m:
	switch l2 + -1 {
	case 0:
		S = 0
		goto s
	case 1:
		goto W
	default:
		goto L
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
n:
	Q = 0
	bL = m.G1
	bM = Fn529(m, l3, l1+l2<<2, b+64, Q, b+56, l2, N, bL+90568, Q)
	a = m.M
	if bM < Q {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae != 0 {
		R = ae
		goto X
	}
	bN = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < af {
		goto Y
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = af + 1
Y:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	R = ag
X:
	if l2 != 0 {
		o = R
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bP != 0 {
		o = R
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 90568
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 98896
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, B+98279, b+32)
	a = m.M
	goto f
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	goto n
K:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ac + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto o
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	if S != 0 {
		o = S
		goto j
	}
	bT = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < al {
		goto ac
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = al + 1
ac:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = bW
	goto r
W:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	S = D
	goto s
M:
	am = k + 6863
	goto N
O:
	an = 1
	goto P
Q:
	ao = k + 98896
	goto R
V:
	ay = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[11])))
	U = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[16])))
	b9 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b8, U, b9)
	a = m.M
	if q == 0 {
		goto ae
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		h = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
	h = q
t:
	r = m.Env.PyNumber_Negative(m, o)
	a = m.M
	if r != 0 {
		goto af
	}
	I = h
	J = 1934
	goto q
ae:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto u
	}
	ca = m.G11
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aA, cb)
	a = m.M
	if cc != 0 {
		goto ag
	}
	d = 1934
	goto a
u:
	aB = Fn415(m, U)
	a = m.M
	if aB != 0 {
		h = aB
		goto t
	}
	d = 1934
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
af:
	cd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ce = m.G43
	if cd == ce {
		goto ah
	}
	s = h
	l = 0
	aG = b + 64 | 4
	aH = -2147483645
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	aI = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	t = Fn404(m, s, aG, aH)
	a = m.M
	if l == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if t != 0 {
		goto aj
	}
	d = 1934
	goto a
ah:
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aD + 1
al:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	s = V
	l = W
	aG = b + 64
	aH = 4
	goto ai
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aP + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	F = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483646), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if F != 0 {
		goto an
	}
	aS = m.G1
	Fn393(m, aS+90549, 1935, aS+1936)
	a = m.M
an:
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		e = F
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		e = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e = F
	goto b
S:
	cm = m.Env.PyObject_GetAttr(m, c, aV)
	a = m.M
	f = cm
	goto T
U:
	cn = m.G31
	if f == cn {
		goto z
	}
	co = m.G30
	if f == co {
		goto z
	}
	cp = m.G5
	if f != cp {
		goto ao
	}
z:
	cq = m.G31
	aY = base.B2i32(f == cq)
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY == 0 {
		goto aq
	}
	if 1073741823 < G {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
ar:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, cs, b+64, int32(-2147483647), a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if i != 0 {
		goto as
	}
	d = 1939
	goto a
l:
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		z = y
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		z = y
		goto c
	}
	bB = x
	bC = y
	goto p
ao:
	aX = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto ap
	}
	x = f
	y = 1938
	goto l
C:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if bi == 0 {
		goto at
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	bm = 1940
	cJ = m.G25
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	v = Fn404(m, cK, b+68, -2147483647)
	a = m.M
	if v == bl {
		d = bm
		goto a
	}
	bn = 0
	Fn406(m, v, bn, bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		d = bm
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	bq = 1940
	if bp == 0 {
		Z = bq
		aa = v
		goto i
	}
	d = bq
	goto a
aq:
	if 1073741823 < G {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
au:
	a5 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[11])))
	X = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[12])))
	cy = *(*int32)(unsafe.Add(a, uint32(X)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cx, X, cy)
	a = m.M
	if u == 0 {
		goto av
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		n = u
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a6 + 1
	n = u
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	a9 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, cD, b+64, int32(-2147483645), int32(0))
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	if g != 0 {
		goto aw
	}
	d = 1943
	goto a
as:
	ct = m.G31
	if i == ct {
		goto H
	}
	cu = m.G30
	if i == cu {
		goto H
	}
	cv = m.G5
	if i != cv {
		goto ax
	}
H:
	cw = m.G31
	bi = base.B2i32(i == cw)
	goto C
ax:
	a4 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= a4 {
		bi = a4
		goto C
	}
	x = i
	y = 1939
	goto l
I:
	I = c
	J = 1943
	goto q
av:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto ay
	}
	cz = m.G11
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, a7, cA)
	a = m.M
	if cB == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	a8 = Fn415(m, X)
	a = m.M
	if a8 == 0 {
		goto I
	}
	n = a8
	goto E
aw:
	cE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cF = m.G36
	if cE != cF {
		goto az
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if be <= 1073741823 {
		goto aA
	}
	e = g
	goto b
J:
	if 1073741823 < Y {
		e = H
		goto b
	}
	bh = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		e = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = H
	goto b
az:
	bg = m.Env.PyNumber_Long(m, g)
	a = m.M
	if bg != 0 {
		goto aB
	}
	x = g
	y = 1943
	goto l
aA:
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	Y = bf
	H = g
	goto J
aB:
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = cG
	H = bg
	goto J
at:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cM
	bs = 1942
	cN = m.G44
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	w = Fn404(m, cO, b+68, -2147483647)
	a = m.M
	if w == br {
		d = bs
		goto a
	}
	bt = 0
	Fn406(m, w, bt, bt)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		d = bs
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	bw = 1942
	if bv == 0 {
		Z = bw
		aa = w
		goto i
	}
	d = bw
	goto a
}
func Fn813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cD = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[22])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 736
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 98896
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, P+98279, b)
	a = m.M
b:
	ao = m.G1
	Fn393(m, ao+682, 4096, ao+1936)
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
	Fn393(m, bF+682, z, bF+1936)
	a = m.M
	x = 0
	goto c
g:
	bX = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[24])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[25])))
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
	at = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[26])))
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
	bP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[11])))
	X = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[23])))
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
	bL = Fn529(m, l3, l1+l2<<2, b+64, W, b+60, l2, U, bK+736, W)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 736
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 98896
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, N+98279, b+32)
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
	an = Fn415(m, X)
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
	av = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[27])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[28])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[29])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[30])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[31])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[32])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[31])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[33])))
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
	n = Fn404(m, E, aY, aZ)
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
func Fn905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cN = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 34387
	b2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto N
	}
	aD = l + 5792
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
	aF = l + 24710
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, l+98279, b)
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
	Fn393(m, aK+34376, 6096, aK+1936)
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
	Fn393(m, bE+34376, c, bE+1936)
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
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[11])))
	W = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[36])))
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
	bN = Fn529(m, l3, l1+l2<<2, b+64, P, b+80, l2, K, bM+34387, P)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 34387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 98896
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, y+98279, b+32)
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
	aD = l + 6863
	goto O
P:
	aE = 1
	goto Q
R:
	aF = l + 98896
	goto S
v:
	aM = Fn415(m, W)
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
	bz = Fn404(m, v, bx, by)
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
	ab = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[38])))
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
	u = Fn404(m, cJ, b+68, -2147483647)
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
	Fn406(m, u, bo, bo)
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
	cb = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[11])))
	X = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[36])))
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
	aT = Fn415(m, X)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[39])))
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
	bd = Fn404(m, t, bb, bc)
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
	cr = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[11])))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[36])))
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
	a2 = Fn415(m, Y)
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
	G = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[37])))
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
	cx = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[42])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 59059
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	bL = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto P
	}
	ak = n + 5792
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
	bO = m.Env.PyErr_Format(m, bN, n+98279, b)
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
	Fn1375(m, ay+59034, 244, ay+2201)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[44])))
	d = Fn1360(m, b1)
	a = m.M
	if d == 0 {
		goto V
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[45])))
	g = Fn1360(m, b3)
	a = m.M
	if g != 0 {
		goto W
	}
	q = c
	r = 246
e:
	bh = m.G1
	Fn1375(m, bh+59034, r, bh+2201)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an + 59059
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bT
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, an+90986, b+48)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u + 59059
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u + 24710
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, u+98279, b+64)
	a = m.M
	goto b
v:
	if uint32(l2+-5) < 4294967294 {
		goto O
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 59059
	bH = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, U+90986, b+32)
	a = m.M
	goto b
w:
	R = 0
	bC = m.G1
	bD = Fn1500(m, l3, l1+l2<<2, b+128, R, b+96, l2, L, bC+59059, R)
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
	ak = n + 6863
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
	Fn1375(m, bg+59034, C, bg+2201)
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
	Fn1375(m, bb+59034, 245, bb+2201)
	a = m.M
	D = c
	E = 0
	goto Z
W:
	aA = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[46])))
	W = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[47])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[48])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[50])))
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
	X = Fn1378(m, W)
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
	Z = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[51])))
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aL {
		aM = Z
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aL + 1
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[51])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[52])))
	ck = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[53])))
	cl = m.Env.PyDict_SetItem(m, f, cj, ck)
	a = m.M
	if cl < 0 {
		h = aR
		goto a
	}
	cm = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[54])))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cn)+64))
	if aU == 0 {
		goto ar
	}
	aa = 253
	co = m.G1
	cp = m.Env.Py_EnterRecursiveCall(m, co+15237)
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
	m.Env.PyErr_SetString(m, ct, cr+46857)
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
	j = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[55])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[56])))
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
func Fn1795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, d, b, az, aA, z, aB, aC, aD, f, K, aE, aF, aG, o, aH int32
	var aI, L, N, A, p, O, aJ, P, q, B, Q, R, aK, g, C, e int32
	var aL, S, aM, D, T, E, U, V, F, G, W, h, H, X, Y, aN int32
	var aO, aP, Z, aa, i, ab, r, ac, ad, ae, c, af, aQ, aR, aS, ag int32
	var aT, ah, aU, ai, aj, aV, aW, aX, aY, j, ak, al, s, am, an, ao int32
	var t, ap, aq, k, ar, as, at, au, av, l, n, u, aw, v, w, x int32
	var I, aZ, ax, y, J int32
	_, _, _ = aG, aS, aX
	ay = m.G0
	d = ay - 48
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch az {
	case 0:
		goto q
	case 1:
		goto r
	default:
		J = 0
	}
i:
	m.G0 = d + 48
	return J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1650(m, l0)
	a = m.M
	J = y
	goto i
c:
	Fn1613(m, w)
	a = m.M
	Fn1613(m, v)
	a = m.M
	Fn1613(m, x)
	a = m.M
	I = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aZ == I {
		y = I
		goto b
	}
	ax = m.G1
	Fn1800(m)
	a = m.M
	Fn1639(m, ax+29334, 213, ax+787)
	a = m.M
	y = I
	goto b
d:
	aw = 0
	v = u
	w = aw
	x = aw
	goto c
a:
	v = l
	w = n
	x = 0
	goto c
e:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		y = at
		goto b
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	y = av
	goto b
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = h
	goto e
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	if r == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if c != 0 {
		goto t
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af + 46911
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, af+63452, d+16)
	a = m.M
	l = 0
	n = i
	goto a
l:
	X = m.T0[H].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if X != 0 {
		Z = W
		aa = X
		i = h
		ab = H
		goto k
	}
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		k = h
		goto e
	}
	aN = m.G22
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = Fn1661(m, Y, aO)
	a = m.M
	if aP != 0 {
		goto s
	}
	l = 0
	n = h
	goto a
g:
	aL = m.G20
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C != aL {
		goto u
	}
	if S <= g {
		k = e
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aM+g<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if T < 1073741824 {
		V = T
		F = D
		goto m
	}
	G = D
n:
	Z = g + 1
	aa = G
	i = e
	ab = 0
	goto k
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	if l2 == B {
		l = B
		n = q
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if R != 0 {
		W = Q
		h = q
		H = R
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = Q
	C = aK
	e = q
	goto g
q:
	aA = m.G5
	if l2 == aA {
		goto v
	}
	z = 0
	if l2 == z {
		u = z
		goto d
	}
	aB = m.G1
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+30419)
	a = m.M
	u = z
	goto d
v:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = K + 91938
		aE = m.G27
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, K+11032, d)
		a = m.M
		u = 0
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = m.G20
	if o == aH {
		goto w
	}
	aI = m.G21
	if o != aI {
		goto x
	}
w:
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		g = L
		C = o
		e = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	g = L
	C = o
	e = f
	goto g
x:
	A = 0
	p = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if p == A {
		u = A
		goto d
	}
	O = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	if P == O {
		v = A
		w = p
		x = O
		goto c
	}
	W = -1
	h = p
	H = P
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
	G = F
	goto n
u:
	if S <= g {
		k = e
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		G = E
		goto n
	}
	V = U
	F = E
	goto m
t:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		ah = ae
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = aT
y:
	aU = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if ai == 0 {
		aj = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = aj + 15865
		aV = m.G15
		aW = *(*int32)(unsafe.Add(a, uint32(aV)))
		aX = m.Env.PyErr_Format(m, aW, aj+63452, d+32)
		a = m.M
		l = c
		n = i
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = Fn1789(m, ai, aY, c)
	a = m.M
	if j == 0 {
		l = c
		n = i
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	s = 0
	am = Fn1784(m, j, s, s)
	a = m.M
	if am == s {
		v = s
		w = i
		x = j
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = am
	goto i
}
func Fn2320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cX = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[57])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 61545
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B + 98896
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, B+98279, c)
	a = m.M
b:
	bI = m.G1
	Fn1958(m, bI+61154, 338, bI+1003)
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
	Fn1958(m, bC+61154, f, bC+1003)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[58])))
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
	bM = Fn2256(m, l3, l1+l2<<2, c+56, Q, c+52, l2, O, bL+61545, Q)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z + 61545
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z + 98896
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, z+98279, c+32)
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
	am = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[58])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[59])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[60])))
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
	cc = Fn2008(m, az, cb)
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
	aF = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[61])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[61])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[62])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[61])))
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
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[63])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[61])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[64])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[65])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[66])))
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
func Fn2377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	cA = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[69])))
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
	bL = Fn2256(m, l3, l1+l2<<2, b+64, 0, b+96, ap, R, bK+32389, aq)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 32389
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 24710
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+98279, b+32)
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
	Fn1958(m, bG+32355, 780, bG+1003)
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
	Fn1958(m, bl+32355, w, bl+1003)
	a = m.M
	p = 0
	goto b
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b3 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[70])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 32389
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 24710
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, C+98279, b)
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
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	B = 797
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	u = Fn1968(m, bZ, b+68, -2147483647, ac)
	a = m.M
	if u == ac {
		w = B
		goto c
	}
	ad = 0
	Fn2007(m, u, ad, ad, ad)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[72])))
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
	Fn1958(m, bk+32355, j, bk+1003)
	a = m.M
	p = 0
	goto b
aj:
	ag = Fn2378(m, t, aC, 0)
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
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[73])))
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
	ce = m.Env.Py_EnterRecursiveCall(m, cd+15237)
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
	m.Env.PyErr_SetString(m, ci, cg+46857)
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
	aY = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[74])))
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
	Fn1958(m, bc+32355, v, bc+1003)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[74])))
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
	cv = Fn2336(m, q)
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
func Fn3239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	cS = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[76])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 81865
	bW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	ak = p + 5792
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
	am = p + 24710
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, p+98279, b)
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
	Fn3033(m, ap+80896, 229, ap+1449)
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
	Fn3033(m, bA+80896, e, bA+1449)
	a = m.M
	u = 0
	z = f
	goto g
q:
	cb = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[77])))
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
	az = Fn3032(m, w, aw, ax)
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
	bU = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[81])))
	P = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[85])))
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
	bK = Fn3205(m, l3, l1+l2<<2, b+56, b+72, l2, I, bJ+81865)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 98896
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+98279, b+32)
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
	ak = p + 6863
	goto I
J:
	al = 1
	goto K
L:
	am = p + 98896
	goto M
s:
	b4 = m.G5
	ar = Fn3040(m, P)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[78])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[78])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[79])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[79])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[80])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[80])))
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
	cD = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[81])))
	S = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[82])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[83])))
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
	o = Fn3032(m, y, bf, bg)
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
	a7 = Fn3040(m, S)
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
	bm = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[84])))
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
func Fn3246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	c9 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[87])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 2706
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 24710
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, Q+98279, b)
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
	Fn3033(m, b4+2682, 333, b4+1449)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 2706
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 24710
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, ah+98279, b+32)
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
	as = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[88])))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		z = as
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[88])))
	z = cn
R:
	co = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[84])))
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
	Fn3033(m, bL+2682, I, bL+1449)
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
	cf = Fn3205(m, l3, aH, b+56, b+72, l2, P, ce+2706)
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
	ca = Fn3205(m, l3, aH, b+56, b+72, l2, P, b9+2706)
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
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[89])))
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
	s = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[90])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[91])))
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
	cB = Fn3067(m, a7, cA)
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
	cL = Fn3248(m, cK)
	a = m.M
	aE = cL
	goto J
al:
	cI = m.G35
	if bc != cI {
		goto B
	}
	cJ = Fn3247(m, c, o)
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
func Fn3310(m *base.Module, l0 int32) int32 {
	a := m.M
	var bD, b, bE, ac, bF, bG, bH, ad, ae, C, J, af, ag, ah, ai, aj int32
	var ak, K, bI, bJ, bK, bL, L, al, N, am, bM, an, O, bN, ao, bO int32
	var ap, aq, ar, as, P, at, au, Q, D, R, S, av, bP, aw, ax, E int32
	var bQ, F, bR, ay, az, aA, aB, T, aC, U, bS, bT, bU, aD, bV, aE int32
	var A, aF, aG, aH, aI, bW, bX, aJ, bY, bZ, b0, b1, V, b2, b3, b4 int32
	var b5, W, b6, b7, aK, b8, b9, f, X, ca, aL, cb, s, cc, t, cd int32
	var ce, u, aM, cf, cg, ch, aN, aO, Y, ci, cj, aP, ck, j, aQ, cl int32
	var aR, v, aS, cm, cn, co, aT, aU, aV, aW, B, cp, cq, g, cr, aX int32
	var cs, aY, ct, cu, w, G, aZ, x, a0, a1, a2, a3, cv, cw, cx, a4 int32
	var a5, a6, cy, cz, e, cA, cB, cC, a7, cD, cE, cF, cG, a8, Z, a9 int32
	var H, cH, cI, cJ, cK, i, cL, cM, cN, cO, ba, cP, cQ, bb, bc, bd int32
	var be, bf, bg, cR, cS, k, cT, bh, bi, cU, cV, cW, bj, bk, bl, bm int32
	var y, bn, bo, cX, cY, cZ, bp, bq, br, l, n, o, z, p, q, r int32
	var bs, bt, bu, bv, bw, bx, h, c, d, c0, by, c1, c2, aa, bz, I int32
	var c3, bA, bB, c4, c5, c6, c7, c8, c9, bC, ab int32
	var da int64
	_, _, _ = bM, cL, cT
	bD = m.G0
	b = bD - 256
	m.G0 = b
	bE = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[92])))
	if ac == 0 {
		goto t
	}
	if ac != l0 {
		goto u
	}
	ab = 0
h:
	m.G0 = b + 256
	return ab
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ad {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad + 1
v:
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[92]))) = l0
	C = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[93]))) = C
	J = 0
	if C != 0 {
		goto w
	}
	c = J
	d = 1
a:
	c0 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[92])))
	if by == 0 {
		goto x
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[93])))
	if c^1|base.B2i32(c2 == 0) != 0 {
		I = by
		goto y
	}
	aa = m.G1
	Fn3321(m, aa+20472, d, aa+1304)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[92])))
	if bz == 0 {
		goto c
	}
	I = bz
y:
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[92]))) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bB
	if bB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
c:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[92])))
	if c9 != 0 {
		goto z
	}
	bC = -1
A:
	ab = bC
	goto h
u:
	bF = m.G1
	bG = m.G6
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+94873)
	a = m.M
	ab = -1
	goto h
w:
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = af + 1
B:
	ag = m.G1
	ah = m.Env.PyImport_AddModuleRef(m, ag+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[94]))) = ah
	if ah == 0 {
		c = J
		d = 1
		goto a
	}
	ai = m.G1
	aj = m.Env.PyImport_AddModuleRef(m, ai+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[95]))) = aj
	if aj == 0 {
		c = J
		d = 1
		goto a
	}
	ak = 0
	K = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[92])))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[94])))
	bK = m.Env.PyObject_SetAttrString(m, bI, K+83040, bJ)
	a = m.M
	if !(ak <= bK) {
		c = ak
		d = 1
		goto a
	}
	bL = m.G7
	L = *(*int32)(unsafe.Add(a, uint32(bL)))
	if L&-65536 == 51314688 {
		goto C
	}
	al = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(L) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(L)>>(uint(al)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N + 20477
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N + 50801
	am = b + 48
	bM = m.Env.PyOS_snprintf(m, am, int32(200), N+74492, b+al)
	a = m.M
	an = 1
	O = 0
	bN = m.Env.PyErr_WarnEx(m, O, am, an)
	a = m.M
	if bN < O {
		c = O
		d = an
		goto a
	}
C:
	ao = 0
	bO = m.G1
	ap = m.Env.PyTuple_New(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[96]))) = ap
	if ap == 0 {
		c = ao
		d = 1
		goto a
	}
	aq = 0
	ar = m.G1
	as = m.Env.PyBytes_FromStringAndSize(m, ar+98896, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[97]))) = as
	if as == 0 {
		c = aq
		d = 1
		goto a
	}
	P = 0
	at = m.G1
	au = m.Env.PyUnicode_FromStringAndSize(m, at+98896, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[98]))) = au
	if au == P {
		c = P
		d = 1
		goto a
	}
	Q = 0
	D = Q
	R = Q
	S = Q
D:
	av = m.G1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(av+311712+D))))
	aw = bP & 63
	ax = 0
	E = m.Env.PyUnicode_DecodeUTF8(m, av+311872+R, aw, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	if E == ax {
		F = E
		goto i
	}
	if uint32(S) < 5 {
		F = E
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	F = bQ
i:
	if F != 0 {
		goto E
	}
	c = 0
	d = 1
	goto a
F:
	aA = m.G1
	aB = m.Env.PyBytes_FromStringAndSize(m, aA+311872+ay, int32(73))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[99]))) = aB
	T = 0
	aC = 1
	if aB == T {
		c = T
		d = aC
		goto a
	}
	U = 92
G:
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS+799604+U)))
	bU = m.Env.PyObject_Hash(m, bT)
	a = m.M
	if bU == -1 {
		c = T
		d = aC
		goto a
	}
	aD = U + 4
	if aD != 248 {
		U = aD
		goto G
	}
	bV = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	aE = 1
	A = m.Env.PyTuple_Pack(m, aE, b)
	a = m.M
	if A == 0 {
		goto H
	}
	aF = m.G1
	aG = Fn3311(m, 0, aF+665472, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[100]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		aJ = aG
		goto I
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[100])))
	aJ = bX
I:
	if aJ != 0 {
		goto K
	}
H:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY != 0 {
		h = aE
		goto b
	}
K:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ != 0 {
		goto d
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[101])))
	if b1 == 0 {
		goto L
	}
	V = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[92])))
	b3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[102])))
	b4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[103])))
	b5 = m.Env.PyObject_SetAttr(m, b2, b3, b4)
	a = m.M
	if b5 < 0 {
		goto d
	}
L:
	W = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if W == 0 {
		goto d
	}
	b6 = m.G1
	b7 = m.Env.PyDict_GetItemString(m, W, b6+20477)
	a = m.M
	if b7 != 0 {
		goto M
	}
	aK = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[92])))
	b9 = m.Env.PyDict_SetItemString(m, W, aK+20477, b8)
	a = m.M
	if b9 < 0 {
		goto d
	}
M:
	f = m.G1
	X = m.G9
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104]))) = X
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))) = X
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106]))) = X
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107]))) = f + 799844
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108]))) = f + 799828
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109]))) = f + 799820
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	da = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = da
	aL = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112]))) = aL
	if aL == 0 {
		goto d
	}
	cb = Fn3312(m)
	a = m.M
	if cb < 0 {
		goto d
	}
	s = 1
	cc = Fn3313(m)
	a = m.M
	if 0 <= cc {
		goto N
	}
	c = s
	d = 1
	goto a
E:
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(bR+799604+D+92))) = F
	ay = R + aw
	az = S + 1
	if az != 38 {
		D = D + 4
		R = ay
		S = az
		goto D
	}
	goto F
b:
	c = 1
	d = h
	goto a
d:
	h = 1
	goto b
N:
	t = 0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[113])))
	u = Fn3314(m, ce, t, t, t, t)
	a = m.M
	if u == 0 {
		c = s
		d = 3
		goto a
	}
	aM = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[93])))
	cg = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[113])))
	ch = m.Env.PyDict_SetItem(m, cf, cg, u)
	a = m.M
	if 0 <= ch {
		goto O
	}
	l = u
	n = 3
	o = t
e:
	z = l
	p = n
	q = o
	r = 0
f:
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if q == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto g
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	if r == 0 {
		c = s
		d = p
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		c = s
		d = p
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx != 0 {
		c = s
		d = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = s
	d = p
	goto a
O:
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	Y = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[115])))
	aP = 1
	ck = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[116])))
	j = Fn3314(m, cj, b+48, aP, ck, aP)
	a = m.M
	if j == 0 {
		h = 4
		goto b
	}
	aQ = 4
	cl = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[114])))
	v = Fn3315(m, j, aR)
	a = m.M
	if v == 0 {
		l = j
		n = aQ
		o = t
		goto e
	}
	aS = 0
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[93])))
	co = m.Env.PyDict_SetItem(m, cn, aR, v)
	a = m.M
	if !(aS <= co) {
		z = j
		p = aQ
		q = v
		r = aS
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	B = 6
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[113])))
	g = Fn3316(m, cq)
	a = m.M
	if g == 0 {
		h = B
		goto b
	}
	cr = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[117])))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aY == 0 {
		goto P
	}
	ct = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, g, aX)
	a = m.M
	w = ct
Q:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if w == 0 {
		goto R
	}
	if 1073741823 < G {
		goto n
	}
	aZ = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	x = Fn3317(m, w, b+52, -2147483648)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	if x == 0 {
		h = B
		goto b
	}
	a2 = 0
	a3 = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[93])))
	cw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[118])))
	cx = m.Env.PyDict_SetItem(m, cv, cw, x)
	a = m.M
	if a2 <= cx {
		goto S
	}
	l = x
	n = 6
	o = a2
	goto e
P:
	cu = m.Env.PyObject_GetAttr(m, g, aX)
	a = m.M
	w = cu
	goto Q
R:
	if 1073741823 < G {
		h = B
		goto b
	}
	br = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		h = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = B
	goto b
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	a6 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[119])))
	cz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[120])))
	e = Fn3318(m, cy, cz)
	a = m.M
	if e == 0 {
		h = 9
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = m.G9
	cC = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[121])))
	if cA != cB {
		goto T
	}
	cD = m.G5
	cE = m.Env.PyDict_SetItem(m, e, a7, cD)
	a = m.M
	a8 = cE
U:
	Z = 0
	if Z <= a8 {
		goto V
	}
	l = e
	n = 10
	o = Z
	goto e
T:
	cF = m.G5
	cG = m.Env.PyObject_SetItem(m, e, a7, cF)
	a = m.M
	a8 = cG
	goto U
V:
	a9 = 12
	H = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[122])))
	cI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[120])))
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[93])))
	cK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[123])))
	i = Fn3319(m, cH, cI, cJ, cK)
	a = m.M
	if i == 0 {
		l = e
		n = a9
		o = Z
		goto e
	}
	cL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cN = m.G9
	cO = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[124])))
	if cM != cN {
		goto W
	}
	cP = m.Env.PyDict_SetItem(m, e, ba, i)
	a = m.M
	bb = cP
X:
	bc = 0
	if bb < bc {
		z = e
		p = a9
		q = bc
		r = i
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto q
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bf = 9
	bg = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[119])))
	cS = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[96])))
	k = Fn3320(m, cR, cS, e)
	a = m.M
	if k != 0 {
		goto Y
	}
	l = e
	n = bf
	o = 0
	goto e
W:
	cQ = m.Env.PyObject_SetItem(m, e, ba, i)
	a = m.M
	bb = cQ
	goto X
Y:
	cT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	bh = 0
	bi = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[93])))
	cV = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[119])))
	cW = m.Env.PyDict_SetItem(m, cU, cV, k)
	a = m.M
	if cW < bh {
		z = e
		p = bf
		q = bh
		r = k
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto s
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto d
	}
	bn = 0
	bo = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[93])))
	cY = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[125])))
	cZ = m.Env.PyDict_SetItem(m, cX, cY, y)
	a = m.M
	if !(bn <= cZ) {
		l = y
		n = 1
		o = bn
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bp {
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bq
	if bq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
x:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 != 0 {
		goto c
	}
	c5 = m.G1
	c6 = m.G3
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	m.Env.PyErr_SetString(m, c7, c5+20472)
	a = m.M
	goto c
z:
	bC = 0
	goto A
}
func Fn4053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cL = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[126])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 61545
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + 98896
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, y+98279, c)
	a = m.M
b:
	bs = m.G1
	Fn3792(m, bs+60922, 867, bs+969)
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
	Fn3792(m, bp+60922, e, bp+969)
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
	S = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[127])))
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
	by = Fn3958(m, l3, l1+l2<<2, c+64, c+60, l2, F, bx+61545)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w + 61545
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w + 98896
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, w+98279, c+32)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[127])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[128])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[129])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[130])))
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
	au = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[131])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[132])))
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
	o = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[133])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[132])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[128])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[129])))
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
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[134])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[135])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[136])))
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
func Fn4470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cL = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[138])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24710
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, u+98279, b)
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
	Fn4344(m, bx+81011, 21, bx+1095)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24710
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, z+98279, b+32)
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
	m.Env.PyErr_SetString(m, bN, bL+46286)
	a = m.M
b:
	bh = m.G1
	Fn4344(m, bh+81011, 22, bh+1095)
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
	bF = Fn4471(m, l3, X, b+64, K, b+80, l2, t, bE+81865, K)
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
	bA = Fn4471(m, l3, X, b+64, G, b+80, l2, t, bz+81865, G)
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
	Fn4344(m, bk+81011, e, bk+1095)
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
	v = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[139])))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[140])))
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
	h = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[141])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[142])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[143])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[144])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[145])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[146])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[147])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[148])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[149])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[150])))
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
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[151])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[152])))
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
func Fn4477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cK = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[153])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K + 85637
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K + 98896
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, K+98279, c+16)
	a = m.M
c:
	br = m.G1
	Fn4344(m, br+85122, 30, br+1095)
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
	Fn4344(m, af+85122, 31, af+1095)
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
	ab = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[154])))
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
	bv = Fn4471(m, l3, l1+l2<<2, c+72, W, c+68, l2, U, bu+85637, W)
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
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I + 85637
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = I + 98896
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, I+98279, c+48)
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
	ag = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[155])))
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
	Fn4344(m, bm+85122, G, bm+1095)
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
	Fn4344(m, bg+85122, s, bg+1095)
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
	ak = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[144])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[144])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[145])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[159])))
	bW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bX = m.G17
	if bW == bX {
		w = N
		goto r
	}
	ar = Fn4478(m, N, bV)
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
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[160])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[145])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[146])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[159])))
	cd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ce = m.G17
	if cd == ce {
		y = P
		goto w
	}
	aH = Fn4478(m, P, cc)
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
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[161])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[146])))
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
	r = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[156])))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a6 + 1
ao:
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[157])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[159])))
	cu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cv = m.G17
	if cu == cv {
		A = R
		goto B
	}
	aX = Fn4478(m, R, ct)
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
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[162])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[158])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 24846
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cG
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, bd+24481, c)
	a = m.M
	e = b
	f = F
	g = 38
	goto a
}
func Fn4947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cX = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[163])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 5663
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 98896
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, K+98279, b)
	a = m.M
b:
	b0 = m.G1
	Fn4709(m, b0+5628, 611, b0+1425)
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
	Fn4709(m, bV+5628, t, bV+1425)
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
	aq = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[164])))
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
	b4 = Fn4877(m, l3, l1+l2<<2, b+64, Y, b+60, l2, W, b3+5663, Y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 5663
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 98896
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, I+98279, b+32)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[165])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[164])))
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
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[166])))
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
	co = Fn4744(m, aF, cn)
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
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[167])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[168])))
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[169])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[170])))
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
	bb = Fn4712(m, ag)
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
	bg = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[171])))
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
	T = Fn4697(m, G, bn, bm, bo)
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
	by = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[172])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[173])))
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
func Fn5690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, X, bI, G, H, Y, I, Z, J, bJ, bK, aa, bL, ab, bM int32
	var ac, K, bN, v, bO, bP, bQ, w, ad, ae, x, af, L, N, ag, bR int32
	var ah, bS, ai, y, bT, aj, c, bU, ak, bV, bW, k, bX, al, am, an int32
	var bY, bZ, b0, z, ao, ap, aq, b1, b2, ar, O, b3, as, b4, at, b5 int32
	var b6, e, au, b7, b8, b9, ca, av, aw, ax, ay, cb, az, cc, aA, cd int32
	var ce, g, aB, cf, aC, cg, aD, ch, ci, l, cj, ck, A, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, cl, aM, cm, aN, cn, co, i, aO, aP, aQ, cp int32
	var cq, B, aR, P, aS, aT, aU, aV, aW, cr, aX, cs, aY, ct, cu, f int32
	var aZ, cv, a0, cw, a1, cx, cy, n, cz, cA, C, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, cB, ba, cC, bb, cD, cE, h, bc, cF, bd, cG, be, cH int32
	var cI, o, cJ, cK, D, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, p, E, bt, Q, R, S, T, bu, U, bv, V, W, bw int32
	var q, r, bx, by, bz, bA, d, bB, bC, s, t, bD, bE, j, F, bF int32
	var bG, u int32
	var cL int64
	_, _, _ = bQ, bX, b0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	X = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	cL = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	if l3 == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto f
	}
	if G == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 60806
	bX = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	al = k + 5792
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	if l2 < 1 {
		goto M
	}
	am = 2
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	if l2 < 1 {
		goto O
	}
	an = k + 24710
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, k+98279, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aq = m.G1
	Fn5456(m, aq+60712, 829, aq+939)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
n:
	O = 0
	if O <= ar {
		goto Q
	}
	d = 830
a:
	bB = m.G1
	Fn5456(m, bB+60712, d, bB+939)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bC == 0 {
		j = O
		goto h
	}
	s = bC
	t = O
o:
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		j = t
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		j = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = t
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		u = j
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bF {
		u = j
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bG
	if bG != 0 {
		u = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	u = j
	goto c
R:
	b1 = m.G31
	b2 = m.Env.PyObject_SetAttr(m, c, aj, b1)
	a = m.M
	ar = b2
	goto n
d:
	bT = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[176])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bU)+76))
	if ak == 0 {
		goto R
	}
	bV = m.G31
	bW = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, bV)
	a = m.M
	ar = bW
	goto n
k:
	switch l2 + -1 {
	case 0:
		L = 0
		goto p
	case 1:
		goto S
	default:
		goto J
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
l:
	J = 0
	bJ = m.G1
	bK = Fn5575(m, l3, l1+l2<<2, b+64, J, b+56, l2, G, bJ+60806, J)
	a = m.M
	if bK < J {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aa != 0 {
		K = aa
		goto T
	}
	bL = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ab {
		goto U
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = ab + 1
U:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	K = ac
T:
	if l2 != 0 {
		y = K
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bN != 0 {
		y = K
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 60806
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, v+98279, b+32)
	a = m.M
	goto f
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	goto l
I:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto m
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	if L != 0 {
		y = L
		goto d
	}
	bR = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ah {
		goto Y
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = ah + 1
Y:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	y = ai
	goto d
S:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	L = x
	goto p
K:
	al = k + 6863
	goto L
M:
	am = 1
	goto N
O:
	an = k + 98896
	goto P
Q:
	b3 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[177])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if at == 0 {
		goto aa
	}
	b5 = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	e = b5
ab:
	au = 831
	if e == 0 {
		d = au
		goto a
	}
	b7 = m.G31
	if e == b7 {
		goto q
	}
	b8 = m.G30
	if e == b8 {
		goto q
	}
	b9 = m.G5
	if e != b9 {
		goto ac
	}
q:
	ca = m.G31
	aw = base.B2i32(e == ca)
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if aw == 0 {
		goto e
	}
	cb = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[178])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aA == 0 {
		goto ae
	}
	cd = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	g = cd
af:
	if g != 0 {
		goto ag
	}
	d = 832
	goto a
aa:
	b6 = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	e = b6
	goto ab
s:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	d = bA
	goto a
i:
	if q == 0 {
		d = r
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		d = r
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		d = r
		goto a
	}
	bz = q
	bA = r
	goto s
t:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		q = V
		r = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	q = V
	r = W
	goto i
u:
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		q = S
		r = T
		goto i
	}
	U = R
	bv = bu
	V = S
	W = T
	goto t
v:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		d = E
		goto a
	}
	Q = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	if Q != 0 {
		U = p
		bv = Q
		V = 0
		W = E
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	R = p
	S = 0
	T = E
	goto u
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		d = au
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	bs = 831
	if br != 0 {
		d = bs
		goto a
	}
	bz = e
	bA = bs
	goto s
ac:
	av = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if av < 0 {
		goto ah
	}
	aw = av
	goto ad
e:
	cl = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[177])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aN == 0 {
		goto ai
	}
	cn = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, aM)
	a = m.M
	i = cn
aj:
	aO = 833
	if i == 0 {
		d = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
ak:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	B = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483647), aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto j
	}
	P = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		aT = P
		goto al
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS
al:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if B == 0 {
		d = aO
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	cr = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[178])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aY == 0 {
		goto am
	}
	ct = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	f = ct
an:
	if f != 0 {
		goto ao
	}
	d = 834
	goto a
ae:
	ce = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	g = ce
	goto af
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
ap:
	cf = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[180])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aD == 0 {
		goto aq
	}
	ch = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	l = ch
ar:
	if l != 0 {
		goto as
	}
	p = g
	E = 832
	goto v
aq:
	ci = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	l = ci
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	A = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if A == 0 {
		d = 832
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
ai:
	co = m.Env.PyObject_GetAttr(m, c, aM)
	a = m.M
	i = co
	goto aj
am:
	cu = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	f = cu
	goto an
ao:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ + 1
at:
	cv = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[180])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if a1 == 0 {
		goto au
	}
	cx = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, a0)
	a = m.M
	n = cx
av:
	if n != 0 {
		goto aw
	}
	R = f
	S = f
	T = 834
	goto u
au:
	cy = m.Env.PyObject_GetAttr(m, c, a0)
	a = m.M
	n = cy
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	C = m.Env.PyObject_VectorcallMethod(m, cA, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto C
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if C == 0 {
		d = 834
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	cB = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[178])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if bb == 0 {
		goto ax
	}
	cD = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	h = cD
ay:
	if h != 0 {
		goto az
	}
	d = 835
	goto a
ax:
	cE = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	h = cE
	goto ay
az:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bc + 1
aA:
	cF = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[183])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if be == 0 {
		goto aB
	}
	cH = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	o = cH
aC:
	if o != 0 {
		goto aD
	}
	p = h
	E = 835
	goto v
aB:
	cI = m.Env.PyObject_GetAttr(m, c, bd)
	a = m.M
	o = cI
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	D = m.Env.PyObject_VectorcallMethod(m, cK, b+64, int32(-2147483645), int32(0))
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if D == 0 {
		d = 835
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		s = c
		t = bn
		goto o
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	s = c
	t = bp
	goto o
}
func Fn6038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c5 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[186])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 36412
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 24710
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, K+98279, b)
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
	Fn5999(m, bU+36403, 40, bU+864)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 36412
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 24710
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, V+98279, b+32)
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
	aj = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[187])))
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
	Fn5992(m, C)
	a = m.M
	Fn5992(m, E)
	a = m.M
	Fn5992(m, D)
	a = m.M
	bB = m.G1
	Fn5999(m, bB+36403, F, bB+864)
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
	b2 = Fn6039(m, l3, aB, b+64, b+80, l2, J, b1+36412)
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
	bX = Fn6039(m, l3, aB, b+64, b+80, l2, J, bW+36412)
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
	cd = Fn6040(m, aj, A)
	a = m.M
	e = cd
	goto q
ai:
	q = Fn6041(m, e, k)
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
	ak = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[188])))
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
	cl = Fn6040(m, ak, L)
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
	al = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[189])))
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
	ct = Fn6040(m, al, z)
	a = m.M
	l = ct
	goto w
ao:
	c = Fn6041(m, q, l)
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
	f = Fn6042(m, A, c)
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
	g = Fn6042(m, z, c)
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
	an = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[190])))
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
	cB = Fn6040(m, an, f)
	a = m.M
	d = cB
	goto B
as:
	cE = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[191])))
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
	cJ = Fn6040(m, ao, g)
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
	o = Fn6042(m, d, n)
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
	h = Fn6042(m, A, c)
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
	aq = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[192])))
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
	cR = Fn6040(m, aq, h)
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
	j = Fn6042(m, z, c)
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
	B = Fn6041(m, i, p)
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
	ar = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[193])))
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
	cZ = Fn6040(m, ar, j)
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
func Fn6155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	cT = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[196])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	bU = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto H
	}
	ah = o + 5792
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
	bX = m.Env.PyErr_Format(m, bW, o+98279, b)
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
	Fn6097(m, bJ+80501, 39, bJ+1329)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, C+98279, b+32)
	a = m.M
	goto g
b:
	bY = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[198])))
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
	Fn6097(m, bo+80501, f, bo+1329)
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
	bO = Fn6144(m, l3, l1+l2<<2, b+64, h, b+96, l2, J, bN+81865, 1)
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
	s = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[197])))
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
	u = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[197])))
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
	ah = o + 6863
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
	ap = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[199])))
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
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[200])))
	au = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[201])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[202])))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[203])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[204])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[205])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[204])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[205])))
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
	be = cu + 63402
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
	aU = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[197])))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cB)+64))
	if aV == 0 {
		goto aA
	}
	cC = m.G1
	cD = m.Env.Py_EnterRecursiveCall(m, cC+15237)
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
	w = Fn6100(m, cz, b+68, -2147483647)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[206])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[207])))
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
	be = cE + 46857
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
func Fn6400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	ci = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[209])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 47046
	b6 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto S
	}
	ax = k + 5792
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
	az = k + 24710
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, k+98279, b)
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
	Fn6214(m, aC+47021, 309, aC+2050)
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
	Fn6345(m, s, b+88, b+92, b+96)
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
	Fn6214(m, bL+47021, h, bL+2050)
	a = m.M
	p = 0
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	Fn6345(m, l, b+108, b+104, b+100)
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
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[211])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[210])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[211])))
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
	bT = Fn6335(m, l3, l1+l2<<2, b+64, b+80, l2, S, bS+47046, ah)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 47046
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 98896
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, w+98279, b+32)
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
	ax = k + 6863
	goto T
U:
	ay = 1
	goto V
W:
	az = k + 98896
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
func Fn8907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, bJ, b, f, aj, ak, k, al, am, an, V, W, ao, X, ap, Y int32
	var aq, ar, as, bK, bL, at, au, Z, aa, bM, ab, ac, t, u, bN, bO int32
	var bP, bQ, av, ad, aw, ae, ax, af, ay, E, bR, bS, bT, c, az, F int32
	var v, aA, bU, bV, e, aB, aC, bW, z, bX, bY, ag, bZ, b0, b1, aD int32
	var i, aE, b2, b3, b4, b5, b6, ah, aF, aG, aH, b7, A, aI, aJ, aK int32
	var b8, b9, G, ca, cb, B, aL, aM, aN, cc, cd, d, aO, aP, aQ, aR int32
	var ce, cf, H, aS, aT, aU, aV, l, aW, aX, g, aY, aZ, h, cg, a0 int32
	var ai, ch, ci, a1, cj, ck, cl, cm, a2, I, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, j, n, o, p, bc, bd, J, K, L, be, bf, C, N int32
	var bg, bh, bi, bj, w, x, bk, bl, y, bm, r, O, bn, bo, P, bp int32
	var bq, Q, br, bs, bt, bu, bv, bw, bx, D, R, cn, co, cp, S, by int32
	var bz, T, bA, bB, U, bC, bD, bE, bF, bG, bH, bI, s int32
	var cq, cr int64
	_, _ = bT, cp
	q = 0
	bJ = m.G0
	b = bJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == q {
		s = q
		goto b
	}
	aj = 3
	if aj < l2 {
		goto L
	}
	ak = aj
M:
	k = m.Env.PyTuple_FromArray(m, l1+12, ak+-3)
	a = m.M
	if k != 0 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		s = q
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am == 0 {
		bx = q
		goto r
	}
	s = q
b:
	m.G0 = b + 96
	return s
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if T == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= bE {
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto t
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bI = m.G1
	Fn8843(m, bI+10391, 31, bI+1735)
	a = m.M
	s = q
	goto b
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if S == 0 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < by {
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bz
	if bz != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 10466
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 24710
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, R+98279, b+32)
	a = m.M
	goto n
O:
	D = t + 2
	goto d
P:
	D = t + 3
	goto d
Q:
	D = l2 + aa
	goto d
r:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = bx
	goto b
N:
	an = m.G1
	cq = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == 0 {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto n
	}
	if V == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
T:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
S:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
R:
	ar = 3
	if l2 < ar {
		goto X
	}
	as = ar
Y:
	bK = m.G1
	bL = Fn8889(m, l3, l1+l2<<2, b+64, f, b+80, as, V, bK+10466, 1)
	a = m.M
	if bL < 0 {
		goto n
	}
	if 2 < l2 {
		goto f
	}
	at = 3
	au = l2 & at
	if au == at {
		ac = l2
		goto Z
	}
	Z = b + 80 + l2<<2
	aa = 0
aa:
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bM == 0 {
		goto Q
	}
	ab = aa + 1
	if au^ab != 3 {
		Z = Z + 4
		aa = ab
		goto aa
	}
	ac = l2 + ab
Z:
	if uint32(l2) < 3 {
		goto f
	}
	t = ac
	u = b + 80 + ac<<2
ab:
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if bN == 0 {
		D = t
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bO != 0 {
		goto ac
	}
	D = t + 1
	goto d
L:
	ak = l2
	goto M
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
ad:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bV, b+64, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if e != 0 {
		goto ae
	}
	y = 32
e:
	bm = m.G1
	Fn8843(m, bm+10391, y, bm+1735)
	a = m.M
	r = 0
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bq
	if bq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		s = r
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		s = r
		goto b
	}
	bx = r
	goto r
u:
	if l2 < 3 {
		goto af
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aw {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aw + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ay + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	goto f
X:
	as = l2
	goto Y
ac:
	bP = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bP == 0 {
		goto O
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bQ == 0 {
		goto P
	}
	av = t + 4
	if av != 3 {
		t = av
		u = u + 16
		goto ab
	}
	goto f
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 10466
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 24710
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, E+98279, b)
	a = m.M
	goto c
ae:
	bW = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[215])))
	bX = m.G5
	if z != bX {
		goto aj
	}
	bY = m.G5
	if e != bY {
		goto h
	}
	A = 1
i:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if A == 0 {
		goto ak
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b9
	G = 35
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	B = Fn8842(m, cb, b+68, -2147483647)
	a = m.M
	if B == aK {
		y = G
		goto e
	}
	Fn8899(m, B, 0)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		y = G
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		y = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	y = G
	goto e
j:
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		r = w
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl != 0 {
		r = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = w
	goto g
y:
	bj = m.G1
	Fn8843(m, bj+10391, bi, bj+1735)
	a = m.M
	w = 0
	x = d
	goto j
k:
	bg = m.G1
	Fn8843(m, bg+10391, N, bg+1735)
	a = m.M
	bh = 0
	if C != 0 {
		w = bh
		x = C
		goto j
	}
	r = bh
	goto g
z:
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		C = K
		N = L
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		C = K
		N = L
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = K
	N = L
	goto k
a:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if n == 0 {
		C = o
		N = p
		goto k
	}
	J = n
	K = o
	L = p
	goto z
al:
	b7 = m.Env.PyUnicode_Equal(m, e, z)
	a = m.M
	A = base.B2i32(b7 != 0)
	goto i
h:
	aD = 32
	i = m.Env.PyObject_RichCompare(m, e, z, int32(2))
	a = m.M
	if i != 0 {
		goto am
	}
	aE = 0
	j = e
	n = aE
	o = aE
	p = aD
	goto a
aj:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bZ = m.G35
	if ag == bZ {
		goto h
	}
	b0 = m.G36
	if ag != b0 {
		goto an
	}
	if e != z {
		goto h
	}
	A = 1
	goto i
an:
	b1 = m.G17
	if ag != b1 {
		goto h
	}
	if e != z {
		goto al
	}
	A = 1
	goto i
am:
	b2 = m.G31
	if i == b2 {
		goto B
	}
	b3 = m.G30
	if i == b3 {
		goto B
	}
	b4 = m.G5
	if i != b4 {
		goto ao
	}
B:
	b5 = m.G31
	ah = base.B2i32(i == b5)
ap:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto C
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	aH = 0
	if aH <= ah {
		A = ah
		goto i
	}
	j = e
	n = 0
	o = aH
	p = aD
	goto a
ao:
	b6 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ah = b6
	goto ap
ak:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aN + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	d = m.Env.PyObject_VectorcallMethod(m, cd, b+64, int32(-2147483645), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	if d == 0 {
		y = 36
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
ar:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483647), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if H == 0 {
		bi = 37
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		bi = 38
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
as:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aX + 1
at:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = F
	g = m.Env.PyNumber_Add(m, l, k)
	a = m.M
	if g == 0 {
		j = l
		n = 0
		o = d
		p = 38
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	h = m.Env.PyDict_Copy(m, f)
	a = m.M
	if h == 0 {
		J = g
		K = d
		L = 38
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cg)+64))
	if a0 == 0 {
		goto au
	}
	ai = 38
	ch = m.G1
	ci = m.Env.Py_EnterRecursiveCall(m, ch+15237)
	a = m.M
	if ci != 0 {
		j = h
		n = g
		o = d
		p = ai
		goto a
	}
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, d, g, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		I = a1
		goto H
	}
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj != 0 {
		j = h
		n = g
		o = d
		p = ai
		goto a
	}
	ck = m.G1
	cl = m.G12
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	m.Env.PyErr_SetString(m, cm, ck+46857)
	a = m.M
	j = h
	n = g
	o = d
	p = ai
	goto a
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
K:
	a9 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
		w = a9
		x = d
		goto j
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba + 1
	w = bb
	x = d
	goto j
au:
	a2 = m.Env.PyObject_Call(m, d, g, h)
	a = m.M
	if a2 != 0 {
		I = a2
		goto H
	}
	j = h
	n = g
	o = d
	p = 38
	goto a
}
func Fn9872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, bN, b, bO, af, ag, av, ah, bP, bQ, l, J, bR, bS, bT, K int32
	var aw, k, bU, bV, ax, ay, L, bW, bX, bY, az, aA, ai, bZ, N, aj int32
	var h, aB, b0, b1, aC, f, aD, ak, aE, aF, aG, aH, aI, aJ, b2, b3 int32
	var aK, b4, b5, b6, b7, b8, E, b9, ca, cb, cc, al, aL, aM, aN, cd int32
	var ce, cf, c, aO, e, aP, d, aQ, aR, aS, aT, cg, ch, aU, ci, cj int32
	var aV, ck, cl, cm, cn, co, r, cp, am, cq, aW, cr, an, cs, ct, cu int32
	var cv, cw, cx, cy, cz, F, cA, aX, aY, cB, cC, cD, aZ, cE, a0, i int32
	var a1, cF, a2, cG, cH, cI, cJ, O, cK, a3, cL, cM, cN, s, cO, ao int32
	var cP, a4, cQ, ap, cR, cS, cT, cU, cV, cW, cX, cY, G, cZ, a5, a6 int32
	var c0, c1, c2, a7, c3, a8, g, a9, c4, ba, c5, c6, c7, c8, c9, t int32
	var da, aq, db, bb, dc, ar, dd, de, df, dg, dh, di, dj, dk, H, dl int32
	var bc, bd, dm, dn, do, be, dp, bf, j, bg, dq, bh, dr, ds, dt, du int32
	var P, bi, bj, bk, as, bl, dv, dw, dx, dy, bm, bn, bo, bp, bq, br int32
	var u, dz, dA, dB, dC, bs, Q, R, S, at, T, U, V, W, X, Y int32
	var bt, bu, bv, bw, bx, by, bz, bA, v, w, x, y, z, Z, aa, ab int32
	var ac, ad, bB, bC, n, o, p, q, bD, A, B, C, D, bE, bF, bG int32
	var bH, bI, bJ, ae, bK, bL, bM, I int32
	var dD int64
	_, _, _, _, _, _, _, _, _ = bT, bY, b7, cc, cf, cJ, c8, du, dy
	au = 0
	bN = m.G0
	b = bN - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = au
	bO = m.G1
	dD = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dD
	if l3 == au {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto b
	}
	if af == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L + 44607
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L + 98896
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, L+98279, b+112)
	a = m.M
b:
	bM = m.G1
	Fn9771(m, bM+44593, 29, bM+2156)
	a = m.M
	I = 0
f:
	m.G0 = b + 176
	return I
h:
	if B == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	if A == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	if D == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ae == 0 {
		I = C
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bK {
		I = C
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bL
	if bL != 0 {
		I = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = C
	goto f
a:
	bD = m.G1
	Fn9771(m, bD+44593, p, bD+2156)
	a = m.M
	A = n
	B = o
	C = 0
	D = q
	goto h
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = m.G21
	if aJ == b2 {
		goto G
	}
	b3 = m.G5
	if f == b3 {
		goto s
	}
	aK = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK + 66188
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, aK+24481, b+96)
	a = m.M
H:
	Q = 0
	R = f
	S = 34
l:
	at = 0
	T = at
	U = Q
	V = R
	W = S
	X = at
	Y = at
I:
	bt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bt {
		v = T
		w = U
		x = W
		y = X
		z = Y
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bu
	if bu != 0 {
		v = T
		w = U
		x = W
		y = X
		z = Y
		goto g
	}
	bv = T
	bw = U
	bx = V
	by = W
	bz = X
	bA = Y
J:
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	v = bv
	w = bw
	x = by
	y = bz
	z = bA
g:
	if z == 0 {
		n = v
		o = w
		p = x
		q = y
		goto a
	}
	Z = v
	aa = w
	ab = x
	ac = y
	ad = z
K:
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bB {
		n = Z
		o = aa
		p = ab
		q = ac
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bC
	if bC != 0 {
		n = Z
		o = aa
		p = ab
		q = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	n = Z
	o = aa
	p = ab
	q = ac
	goto a
t:
	aI = 0
	n = aI
	o = aI
	p = 34
	q = aH
	goto a
m:
	aB = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	aC = 0
	f = m.Env.PyObject_VectorcallMethod(m, b1, b+168, int32(-2147483646), aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto n
	}
	ak = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		aF = ak
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE
L:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if f != 0 {
		goto F
	}
	aH = aC
	goto t
u:
	if 1073741823 < aj {
		h = N
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
	h = N
	goto m
M:
	ai = m.Env.PyObject_Str(m, k)
	a = m.M
	if ai != 0 {
		goto N
	}
	aH = 0
	goto t
O:
	if l == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	bU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bV = m.G17
	if bU != bV {
		goto M
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		h = k
		goto m
	}
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	N = k
	aj = ay
	goto u
q:
	if l2 != 1 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aw {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aw + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = K
	k = K
	goto o
r:
	ah = 0
	bP = m.G1
	bQ = Fn9873(m, l3, l1+l2<<2, b+168, ah, b+164, l2, af, bP+44607, ah)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bQ < ah {
		goto O
	}
	if l2 != 0 {
		k = l
		goto o
	}
	if l != 0 {
		k = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J + 44607
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J + 98896
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, J+98279, b+144)
	a = m.M
	goto b
D:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < av {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = av + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ag
	goto r
N:
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	N = ai
	aj = bZ
	goto u
v:
	bs = 0
	v = bo
	w = bs
	x = 34
	y = bs
	z = d
	goto g
R:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = g
	A = e
	B = c
	C = P
	D = d
	goto h
s:
	dz = m.G1
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	m.Env.PyErr_SetString(m, dB, dz+67271)
	a = m.M
	dC = m.G5
	Q = 0
	R = dC
	S = 34
	goto l
S:
	c = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
T:
	e = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aP + 1
U:
	d = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
V:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G17
	if aT == cg {
		goto W
	}
	ch = m.G5
	if c != ch {
		as = aT
		goto p
	}
W:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G17
	if aU == ci {
		goto X
	}
	cj = m.G5
	if e != cj {
		as = aU
		goto p
	}
X:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ck = m.G17
	if aV == ck {
		goto Y
	}
	cl = m.G5
	if d != cl {
		as = aV
		goto p
	}
Y:
	cm = m.G5
	if e == cm {
		goto Z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cn != 0 {
		goto aa
	}
Z:
	co = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[222])))
	if r == 0 {
		goto x
	}
	cp = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[223])))
	if am == 4 {
		goto ab
	}
	switch am + -128 {
	case 0:
		goto ac
	case 1:
		goto x
	case 2:
		goto ad
	default:
	}
	switch am + -1 {
	case 0:
		goto ae
	default:
	case 2:
		goto af
	}
x:
	cz = m.G0
	F = cz - 16
	m.G0 = F
	cA = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[224])))
	if aX != 0 {
		aZ = aX
		goto ag
	}
	aY = 0
	cB = Fn9880(m)
	a = m.M
	if cB < aY {
		a0 = aY
		goto ah
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[224])))
	aZ = cD
ag:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	cE = Fn9763(m, aZ, F+12, -2147483647)
	a = m.M
	a0 = cE
ah:
	m.G0 = F + 16
	i = a0
c:
	if i != 0 {
		goto ai
	}
	n = e
	o = c
	p = 36
	q = d
	goto a
aj:
	al = 0
	aL = 34
	if E < al {
		Q = al
		R = f
		S = aL
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	aM = m.G1
	if E == 1 {
		goto ak
	}
	aN = 24710
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM + aN
	cd = m.G25
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, aM+49421, b+80)
	a = m.M
	Q = al
	R = f
	S = aL
	goto l
G:
	b8 = m.G5
	if f == b8 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E == 3 {
		goto S
	}
	if E < 4 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	b9 = m.G1
	ca = m.G25
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, b9+98363, b+64)
	a = m.M
	goto H
ak:
	aN = 98896
	goto al
p:
	bl = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dv
	dw = m.G10
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, bl+24481, b+48)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bo = 0
	if c == bo {
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto v
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	br = 34
	u = 0
	if bq != 0 {
		v = u
		w = u
		x = br
		y = u
		z = d
		goto g
	}
	bv = u
	bw = u
	bx = c
	by = br
	bz = u
	bA = d
	goto J
z:
	T = e
	U = c
	V = bi
	W = bj
	X = d
	Y = bk
	goto I
aa:
	cN = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[222])))
	if s == 0 {
		goto A
	}
	cO = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[223])))
	if ao == 4 {
		goto am
	}
	switch ao + -128 {
	case 0:
		goto an
	case 1:
		goto A
	case 2:
		goto ao
	default:
	}
	switch ao + -1 {
	case 0:
		goto ap
	default:
	case 2:
		goto aq
	}
A:
	cY = m.G0
	G = cY - 16
	m.G0 = G
	cZ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[224])))
	if a5 != 0 {
		a7 = a5
		goto ar
	}
	a6 = 0
	c0 = Fn9880(m)
	a = m.M
	if c0 < a6 {
		a8 = a6
		goto as
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[224])))
	a7 = c2
ar:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	c3 = Fn9763(m, a7, G+12, -2147483647)
	a = m.M
	a8 = c3
as:
	m.G0 = G + 16
	g = a8
d:
	if g != 0 {
		goto at
	}
	n = e
	o = c
	p = 37
	q = d
	goto a
ae:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[225])))
	cy = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	i = cy
	goto c
af:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[225])))
	cv = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, cu, 0)
	a = m.M
	i = cv
	goto c
ad:
	an = 0
	cs = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, an, an, an)
	a = m.M
	i = cs
	goto c
ac:
	aW = 0
	cr = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, aW)
	a = m.M
	i = cr
	goto c
ab:
	cq = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	i = cq
	goto c
ai:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cF = m.G17
	if a1 == cF {
		goto au
	}
	a2 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, a2+24481, b)
	a = m.M
av:
	bi = i
	bj = 36
	bk = 0
	goto z
aw:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = i
	cK = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < a3 {
		goto ax
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = a3 + 1
ax:
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = cM
	A = e
	B = c
	C = O
	D = d
	goto h
au:
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if O != 0 {
		goto aw
	}
	goto av
ap:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[225])))
	cX = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, cW)
	a = m.M
	g = cX
	goto d
aq:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[225])))
	cU = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, c, cT, 0)
	a = m.M
	g = cU
	goto d
ao:
	ap = 0
	cR = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, ap, ap, ap)
	a = m.M
	g = cR
	goto d
an:
	a4 = 0
	cQ = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, a4)
	a = m.M
	g = cQ
	goto d
am:
	cP = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	g = cP
	goto d
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c4 = m.G17
	if a9 == c4 {
		goto ay
	}
	ba = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ba + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c5
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, ba+24481, b+32)
	a = m.M
az:
	Z = e
	aa = c
	ab = 37
	ac = d
	ad = g
	goto K
aA:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dq = m.G17
	if bg == dq {
		goto aB
	}
	bh = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dr
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, bh+24481, b+16)
	a = m.M
B:
	bi = j
	bj = 37
	bk = g
	goto z
ay:
	c9 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[222])))
	if t == 0 {
		goto C
	}
	da = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[223])))
	if aq == 4 {
		goto aC
	}
	switch aq + -128 {
	case 0:
		goto aD
	case 1:
		goto C
	case 2:
		goto aE
	default:
	}
	switch aq + -1 {
	case 0:
		goto aF
	default:
	case 2:
		goto aG
	}
C:
	dk = m.G0
	H = dk - 16
	m.G0 = H
	dl = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[224])))
	if bc != 0 {
		be = bc
		goto aH
	}
	bd = 0
	dm = Fn9880(m)
	a = m.M
	if dm < bd {
		bf = bd
		goto aI
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[224])))
	be = do
aH:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	dp = Fn9763(m, be, H+12, -2147483647)
	a = m.M
	bf = dp
aI:
	m.G0 = H + 16
	j = bf
e:
	if j != 0 {
		goto aA
	}
	goto az
aF:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[225])))
	dj = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, di)
	a = m.M
	j = dj
	goto e
aG:
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[225])))
	dg = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, d, df, 0)
	a = m.M
	j = dg
	goto e
aE:
	ar = 0
	dd = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, ar, ar, ar)
	a = m.M
	j = dd
	goto e
aD:
	bb = 0
	dc = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, d, bb, bb)
	a = m.M
	j = dc
	goto e
aC:
	db = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, 0)
	a = m.M
	j = db
	goto e
aB:
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P != 0 {
		goto R
	}
	goto B
	goto B
}
