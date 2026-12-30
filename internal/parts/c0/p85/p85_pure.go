//go:build !arm64 && !amd64

package p85

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p84"
	"unsafe"
)

func Fn636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 104170
	b6 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	aB = r + 6181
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
	aD = r + 30144
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, r+122397, b)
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
	Fn388(m, aI+104151, 1180, aI+2351)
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
	Fn388(m, bG+104151, ag, bG+2351)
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
	bP = Fn524(m, l3, l1+l2<<2, b+64, U, b+80, l2, Q, bO+104170, U)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 104170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 122975
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, B+122397, b+32)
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
	aB = r + 7131
	goto P
Q:
	aC = 1
	goto R
S:
	aD = r + 122975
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
	Fn388(m, bE+104151, j, bE+2351)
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
	Fn388(m, a5+104151, 1192, a5+2351)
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
func Fn693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 113176
	bX = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	am = k + 6181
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
	ao = k + 30144
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, k+122397, b)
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
	Fn388(m, ar+113157, 1882, ar+2351)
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
	Fn388(m, bE+113157, d, bE+2351)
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
	Fn388(m, bD+113157, z, bD+2351)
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
	p = Fn399(m, b7, b+68, -2147483647)
	a = m.M
	if p == as {
		d = at
		goto a
	}
	au = 0
	Fn401(m, p, au, au)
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
	bM = Fn524(m, l3, l1+l2<<2, b+64, Q, b+56, l2, N, bL+113176, Q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 113176
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 122975
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, B+122397, b+32)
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
	am = k + 7131
	goto N
O:
	an = 1
	goto P
Q:
	ao = k + 122975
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
	aB = Fn410(m, U)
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
	t = Fn399(m, s, aG, aH)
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
	Fn388(m, aS+113157, 1935, aS+2351)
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
	v = Fn399(m, cK, b+68, -2147483647)
	a = m.M
	if v == bl {
		d = bm
		goto a
	}
	bn = 0
	Fn401(m, v, bn, bn)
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
	a8 = Fn410(m, X)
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
	w = Fn399(m, cO, b+68, -2147483647)
	a = m.M
	if w == br {
		d = bs
		goto a
	}
	bt = 0
	Fn401(m, w, bt, bt)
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
func Fn900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 39822
	b2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto N
	}
	aD = l + 6181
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
	aF = l + 30144
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, l+122397, b)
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
	Fn388(m, aK+39811, 6096, aK+2351)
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
	Fn388(m, bE+39811, c, bE+2351)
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
	bN = Fn524(m, l3, l1+l2<<2, b+64, P, b+80, l2, K, bM+39822, P)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 39822
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 122975
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, y+122397, b+32)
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
	aD = l + 7131
	goto O
P:
	aE = 1
	goto Q
R:
	aF = l + 122975
	goto S
v:
	aM = Fn410(m, W)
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
	bz = Fn399(m, v, bx, by)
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
	u = Fn399(m, cJ, b+68, -2147483647)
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
	Fn401(m, u, bo, bo)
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
	aT = Fn410(m, X)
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
	bd = Fn399(m, t, bb, bc)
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
	a2 = Fn410(m, Y)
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
func Fn1494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, b, p, bB, N, O, V, P, W, Q, bC, bD, X, bE, Y, bF int32
	var Z, q, aa, bG, ab, bH, ac, r, ad, bI, ae, bJ, af, s, ag, bK int32
	var ah, bL, ai, t, bM, R, bN, S, aj, T, ak, bO, u, bP, al, bQ int32
	var bR, bS, am, bT, bU, bV, an, bW, ao, ap, bX, v, bY, bZ, b0, h int32
	var i, j, k, w, b1, b2, b3, e, x, b4, b5, b6, aq, f, b7, b8 int32
	var l, y, ar, b9, ca, n, as, at, au, av, aw, c, cb, ax, cc, ay int32
	var cd, ce, az, cf, aA, cg, aB, ch, ci, aC, cj, aD, ck, aE, cl, cm int32
	var aF, cn, aG, co, aH, cp, cq, aI, cr, aJ, cs, aK, ct, cu, aL, cv int32
	var aM, cw, aN, cx, cy, cz, cA, aO, cB, aP, cC, aQ, cD, cE, cF, cG int32
	var aR, cH, aS, cI, aT, cJ, cK, cL, cM, aU, cN, aV, cO, aW, cP, cQ int32
	var cR, cS, aX, cT, aY, cU, aZ, cV, cW, cX, cY, a0, cZ, a1, c0, a2 int32
	var c1, c2, c3, c4, a3, a4, a5, a6, a7, a8, d, a9, g, z, ba, bb int32
	var A, bc, bd, B, be, bf, C, bg, bh, D, bi, bj, E, bk, bl, bm int32
	var F, c5, c6, c7, G, bn, bo, H, bp, bq, I, br, bs, J, bt, bu int32
	var K, bv, bw, L, bx, by, bz, o int32
	var U, c8, c9, da int64
	_, _ = b0, c7
	bA = m.G0
	b = bA - 128
	m.G0 = b
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	p = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	c8 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = da
	if l3 == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30144
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, v+122397, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bq
	if bq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	bz = m.G1
	Fn1370(m, bz+101547, 69, bz+2711)
	a = m.M
	o = 0
c:
	m.G0 = b + 128
	return o
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 30144
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, F+122397, b+32)
	a = m.M
	goto e
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+87)))
	if b2&16 != 0 {
		goto A
	}
	b3 = m.G1
	e = 79
	x = m.Env.PyObject_Repr(m, w)
	a = m.M
	if x == 0 {
		d = e
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[43])))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b6 = m.G17
	if b5 == b6 {
		f = x
		goto B
	}
	aq = Fn1496(m, x, b4)
	a = m.M
	if aq == 0 {
		d = e
		goto a
	}
	f = aq
B:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[44])))
	l = m.Env.PyUnicode_Concat(m, b8, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto C
	}
	if 1073741823 < y {
		goto t
	}
	ar = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	n = Fn1362(m, ca, b+68, -2147483647)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if n == 0 {
		d = e
		goto a
	}
	au = 0
	Fn1403(m, n, au, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		d = e
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw == 0 {
		a8 = n
		goto v
	}
	d = e
a:
	a9 = m.G1
	Fn1370(m, a9+101547, d, a9+2711)
	a = m.M
	g = 0
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		o = g
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		o = g
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = g
	goto c
p:
	if l2 != 2 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	bO = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(bO)))
	if u < 1073741824 {
		goto F
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
x:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	bS = m.G31
	am = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < am {
		goto G
	}
	bT = m.G31
	*(*int32)(unsafe.Add(a, uint32(bT))) = am + 1
G:
	bU = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU
	bV = m.G30
	an = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < an {
		goto H
	}
	bW = m.G30
	*(*int32)(unsafe.Add(a, uint32(bW))) = an + 1
H:
	ao = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	ap = m.G5
	bX = m.G31
	h = ap
	i = bX
	j = ap
	k = ao
	goto d
q:
	Q = 0
	bC = m.G1
	bD = Fn1495(m, l3, l1+l2<<2, b+64, Q, b+96, l2, N, bC+102489, Q)
	a = m.M
	if bD < Q {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X != 0 {
		q = X
		goto I
	}
	bE = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Y {
		goto J
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = Y + 1
J:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	q = Z
I:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa != 0 {
		r = aa
		goto K
	}
	bG = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ab {
		goto L
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ab + 1
L:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	r = ac
K:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ad != 0 {
		s = ad
		goto M
	}
	bI = m.G31
	ae = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ae {
		goto N
	}
	bJ = m.G31
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ae + 1
N:
	af = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	s = af
M:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag != 0 {
		t = ag
		goto O
	}
	bK = m.G30
	ah = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ah {
		goto P
	}
	bL = m.G30
	*(*int32)(unsafe.Add(a, uint32(bL))) = ah + 1
P:
	ai = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	t = ai
O:
	if 1 < uint32(l2) {
		h = r
		i = s
		j = q
		k = t
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bM == 0 {
		bm = l2
		goto s
	}
	R = l2 + 1
	if R == 2 {
		h = r
		i = s
		j = q
		k = t
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bN == 0 {
		bm = R
		goto s
	}
	h = r
	i = s
	j = q
	k = t
	goto d
r:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	goto q
y:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	goto r
F:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	if u == 1073741823 {
		goto x
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = u + 2
	goto x
v:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	d = e
	goto a
C:
	if 1073741823 < y {
		d = e
		goto a
	}
	a7 = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		d = e
		goto a
	}
	a8 = f
	goto v
A:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cb = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[32])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cc)+76))
	if ay == 0 {
		goto S
	}
	cd = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, w)
	a = m.M
	az = cd
T:
	if 0 <= az {
		goto U
	}
	d = 81
	goto a
S:
	ce = m.Env.PyObject_SetAttr(m, c, ax, w)
	a = m.M
	az = ce
	goto T
U:
	cf = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[33])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if aB == 0 {
		goto V
	}
	ch = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, i)
	a = m.M
	aC = ch
W:
	if 0 <= aC {
		goto X
	}
	d = 82
	goto a
V:
	ci = m.Env.PyObject_SetAttr(m, c, aA, i)
	a = m.M
	aC = ci
	goto W
X:
	cj = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[34])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ck)+76))
	if aE == 0 {
		goto Y
	}
	cl = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, k)
	a = m.M
	aF = cl
Z:
	if 0 <= aF {
		goto aa
	}
	d = 83
	goto a
Y:
	cm = m.Env.PyObject_SetAttr(m, c, aD, k)
	a = m.M
	aF = cm
	goto Z
aa:
	cn = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[35])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(co)+76))
	if aH == 0 {
		goto ab
	}
	cp = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, j)
	a = m.M
	aI = cp
ac:
	if 0 <= aI {
		goto ad
	}
	d = 84
	goto a
ab:
	cq = m.Env.PyObject_SetAttr(m, c, aG, j)
	a = m.M
	aI = cq
	goto ac
ad:
	cr = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[36])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if aK == 0 {
		goto ae
	}
	ct = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, h)
	a = m.M
	aL = ct
af:
	if 0 <= aL {
		goto ag
	}
	d = 85
	goto a
ae:
	cu = m.Env.PyObject_SetAttr(m, c, aJ, h)
	a = m.M
	aL = cu
	goto af
ag:
	cv = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[37])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if aN == 0 {
		goto ah
	}
	cx = m.G5
	cy = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, c, aM, cx)
	a = m.M
	aO = cy
ai:
	if 0 <= aO {
		goto aj
	}
	d = 88
	goto a
ah:
	cz = m.G5
	cA = m.Env.PyObject_SetAttr(m, c, aM, cz)
	a = m.M
	aO = cA
	goto ai
aj:
	cB = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[38])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cC)+76))
	if aQ == 0 {
		goto ak
	}
	cD = m.G5
	cE = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, c, aP, cD)
	a = m.M
	aR = cE
al:
	if 0 <= aR {
		goto am
	}
	d = 92
	goto a
ak:
	cF = m.G5
	cG = m.Env.PyObject_SetAttr(m, c, aP, cF)
	a = m.M
	aR = cG
	goto al
am:
	cH = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[39])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if aT == 0 {
		goto an
	}
	cJ = m.G5
	cK = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, cJ)
	a = m.M
	aU = cK
ao:
	if 0 <= aU {
		goto ap
	}
	d = 93
	goto a
an:
	cL = m.G5
	cM = m.Env.PyObject_SetAttr(m, c, aS, cL)
	a = m.M
	aU = cM
	goto ao
ap:
	cN = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[40])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cO)+76))
	if aW == 0 {
		goto aq
	}
	cP = m.G5
	cQ = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV, cP)
	a = m.M
	aX = cQ
ar:
	if 0 <= aX {
		goto as
	}
	d = 96
	goto a
aq:
	cR = m.G5
	cS = m.Env.PyObject_SetAttr(m, c, aV, cR)
	a = m.M
	aX = cS
	goto ar
as:
	cT = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[41])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cU)+76))
	if aZ == 0 {
		goto at
	}
	cV = m.G5
	cW = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aY, cV)
	a = m.M
	a0 = cW
au:
	if 0 <= a0 {
		goto av
	}
	d = 97
	goto a
at:
	cX = m.G5
	cY = m.Env.PyObject_SetAttr(m, c, aY, cX)
	a = m.M
	a0 = cY
	goto au
av:
	cZ = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[42])))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(c0)+76))
	if a2 == 0 {
		goto aw
	}
	c1 = m.G5
	c2 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, a1, c1)
	a = m.M
	a3 = c2
ax:
	if 0 <= a3 {
		goto ay
	}
	d = 98
	goto a
aw:
	c3 = m.G5
	c4 = m.Env.PyObject_SetAttr(m, c, a1, c3)
	a = m.M
	a3 = c4
	goto ax
ay:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		g = a4
		goto w
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	g = a6
	goto w
}
func Fn3054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aG, cH, b, c, cI, cJ, aH, cK, cL, cM, aI, cN, al, cO, Q, aJ int32
	var aK, cP, cQ, cR, aL, am, an, ao, aM, aN, d, cS, aO, ap, cT, aP int32
	var cU, cV, l, cW, aQ, cX, aR, cY, cZ, w, aS, aT, aU, aV, c0, c1 int32
	var aq, ar, aW, aX, aY, aZ, G, x, a0, a1, c2, c3, y, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, as, bc, bd, be, at, c4, au, bf, c5 int32
	var c6, z, bg, c7, av, c8, R, bh, bi, c9, da, db, bj, n, dc, bk int32
	var dd, bl, de, df, e, bm, bn, bo, bp, dg, bq, aw, dh, br, di, dj int32
	var A, bs, dk, dl, ax, ay, bt, bu, bv, bw, bx, B, H, by, dm, dn int32
	var do, C, bz, S, bA, bB, bC, bD, bE, bF, bG, bH, az, bI, bJ, bK int32
	var bL, T, U, V, W, X, Y, Z, bM, bN, bO, bP, bQ, ab, bR, bS int32
	var dp, aA, o, f, ac, ad, dq, bT, aB, dr, bU, ds, dt, D, du, dv int32
	var aC, aD, bV, bW, bX, bY, I, bZ, E, b0, dw, F, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, aa, cd, ce, cf, cg, ch, J, K int32
	var L, N, O, P, aE, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, ae int32
	var cs, ct, p, q, r, s, t, u, af, ag, ah, ai, aj, ak, cu, cv int32
	var cw, aF, g, h, i, j, k, cx, cy, cz, cA, cB, cC, cD, cE, v int32
	var dx, cF, dy, cG int32
	aG = 0
	cH = m.G0
	b = cH - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cI {
	case 0:
		goto L
	case 1:
		goto M
	default:
		cG = aG
	}
N:
	m.G0 = b + 32
	return cG
o:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cG = dy
	goto N
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto o
a:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dx == 0 {
		goto d
	}
	Fn2880(m, 0)
	a = m.M
	cF = m.G1
	Fn2373(m, cF+67671, v, cF+2228)
	a = m.M
	goto d
b:
	if h == 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cx {
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if g == 0 {
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto f
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if k == 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cB {
		goto g
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cC
	if cC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if j == 0 {
		v = i
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		v = i
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		v = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = i
	goto a
p:
	aF = 0
	g = aF
	h = z
	i = cw
	j = aF
	k = aF
	goto b
q:
	cw = 895
	goto p
r:
	cu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cu {
		g = af
		h = ag
		i = ah
		j = aj
		k = ak
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cv
	if cv != 0 {
		g = af
		h = ag
		i = ah
		j = aj
		k = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	g = af
	h = ag
	i = ah
	j = aj
	k = ak
	goto b
c:
	if s == 0 {
		g = p
		h = q
		i = r
		j = t
		k = u
		goto b
	}
	af = p
	ag = q
	ah = r
	ai = s
	aj = t
	ak = u
	goto r
O:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b2
	if ae == 0 {
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cs {
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ct
	if ct != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto d
s:
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	p = cl
	q = cm
	r = cn
	s = co
	t = cq
	u = cr
	goto c
h:
	aE = 0
	if O == aE {
		p = J
		q = K
		r = L
		s = N
		t = P
		u = aE
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		p = J
		q = K
		r = L
		s = N
		t = P
		u = aE
		goto c
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	ck = 0
	if cj != 0 {
		p = J
		q = K
		r = L
		s = N
		t = P
		u = ck
		goto c
	}
	cl = J
	cm = K
	cn = L
	co = N
	cp = O
	cq = P
	cr = ck
	goto s
i:
	dq = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[51])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bU == 0 {
		goto P
	}
	ds = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, aB, bT)
	a = m.M
	D = ds
Q:
	if D != 0 {
		goto R
	}
	J = o
	K = f
	L = 898
	N = ac
	O = ad
	P = 0
	goto h
j:
	cS = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[47])))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if aP == 0 {
		goto S
	}
	cU = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, ap, aO)
	a = m.M
	l = cU
T:
	if l != 0 {
		goto U
	}
	aS = 0
V:
	aT = 0
	af = aT
	ag = aS
	ah = 893
	ai = d
	aj = aT
	ak = 0
	goto r
M:
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aM
	if l2 != 0 {
		goto W
	}
	J = 0
	K = ao
	L = 895
	N = am
	O = an
	P = aM
	goto h
L:
	cJ = m.G5
	if l2 == cJ {
		goto X
	}
	aH = 892
	if l2 == 0 {
		v = aH
		goto a
	}
	cK = m.G1
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.Env.PyErr_SetString(m, cM, cK+77816)
	a = m.M
	v = aH
	goto a
X:
	aI = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[45])))
	al = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[46])))
	cO = *(*int32)(unsafe.Add(a, uint32(al)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, cN, al, cO)
	a = m.M
	if Q == 0 {
		goto Y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aJ {
		d = Q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ + 1
	d = Q
	goto j
Y:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto t
	}
	cP = m.G11
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, aK, cQ)
	a = m.M
	if cR != 0 {
		goto Z
	}
	v = 893
	goto a
t:
	aL = Fn2376(m, al)
	a = m.M
	if aL != 0 {
		d = aL
		goto j
	}
	v = 893
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
W:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aN {
		o = l2
		f = ao
		ac = am
		ad = an
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aN + 1
	o = l2
	f = ao
	ac = am
	ad = an
	goto i
S:
	cV = m.Env.PyObject_GetAttr(m, ap, aO)
	a = m.M
	l = cV
	goto T
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = m.G43
	if c0 == c1 {
		goto ab
	}
	G = d
	x = 0
	a0 = -2147483647
	a1 = b + 4
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c2
	c3 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[49])))
	if y == 0 {
		bc = w
		bd = G
		be = x
		goto ad
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a2 + 1
ae:
	a3 = m.Env.PyObject_Vectorcall(m, G, a1, a0, y)
	a = m.M
	if x == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto v
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto w
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	if a3 != 0 {
		goto af
	}
	as = 0
	bc = as
	bd = as
	be = as
ad:
	at = 0
	T = bc
	U = at
	V = 893
	W = bd
	X = be
	Y = at
	Z = at
ag:
	if X == 0 {
		p = T
		q = U
		r = V
		s = W
		t = Y
		u = Z
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		p = T
		q = U
		r = V
		s = W
		t = Y
		u = Z
		goto c
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bN
	if bN == 0 {
		cl = T
		cm = U
		cn = V
		co = W
		cp = X
		cq = Y
		cr = Z
		goto s
	}
	p = T
	q = U
	r = V
	s = W
	t = Y
	u = Z
	goto c
U:
	cW = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[48])))
	cX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if aR == 0 {
		goto ah
	}
	cY = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, l, aQ)
	a = m.M
	w = cY
ai:
	if w != 0 {
		goto aa
	}
	aS = l
	goto V
ah:
	cZ = m.Env.PyObject_GetAttr(m, l, aQ)
	a = m.M
	w = cZ
	goto ai
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aW + 1
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aX + 1
ak:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	G = aq
	x = ar
	a0 = 2
	a1 = b
	goto ac
al:
	bO = Fn2879(m, l0, S, b+28)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		goto z
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	if bO == 1 {
		goto am
	}
	if bO == 0 {
		goto an
	}
	cw = bm
	goto p
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bf {
		z = au
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bf + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	z = c6
ao:
	bg = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[45])))
	av = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[50])))
	c8 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, c7, av, c8)
	a = m.M
	if R == 0 {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		n = R
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bh + 1
	n = R
A:
	dc = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[52])))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bl == 0 {
		goto aq
	}
	de = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, n, bk)
	a = m.M
	e = de
ar:
	bm = 895
	if e != 0 {
		goto as
	}
	bn = 0
	g = bn
	h = z
	i = bm
	j = bn
	k = n
	goto b
ap:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto at
	}
	c9 = m.G11
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bi, da)
	a = m.M
	if db == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bj = Fn2376(m, av)
	a = m.M
	if bj == 0 {
		goto q
	}
	n = bj
	goto A
aq:
	df = m.Env.PyObject_GetAttr(m, n, bk)
	a = m.M
	e = df
	goto ar
as:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto B
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	dg = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[51])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if br == 0 {
		goto au
	}
	di = m.T0[br].(func(*base.Module, int32, int32) int32)(m, aw, bq)
	a = m.M
	A = di
av:
	if A != 0 {
		goto aw
	}
	bs = 0
	g = bs
	h = z
	i = 896
	j = e
	k = bs
	goto b
au:
	dj = m.Env.PyObject_GetAttr(m, aw, bq)
	a = m.M
	A = dj
	goto av
aw:
	dk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dl = m.G43
	if dk == dl {
		goto ax
	}
	bx = b | 4
	B = 0
	H = e
	by = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	dm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dn = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm
	do = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[53])))
	if C == 0 {
		bI = B
		bJ = H
		bK = A
		goto az
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bz + 1
aA:
	S = m.Env.PyObject_Vectorcall(m, H, bx, by, C)
	a = m.M
	if B == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto C
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		goto D
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bF
	if bF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto E
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	if S != 0 {
		goto al
	}
	az = 0
	bI = az
	bJ = az
	bK = az
az:
	bL = 0
	T = bL
	U = z
	V = 895
	W = bL
	X = bI
	Y = bJ
	Z = bK
	goto ag
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bt {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bt + 1
aB:
	bu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bu {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bu + 1
aC:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto F
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	bx = b
	B = ay
	H = ax
	by = 2
	goto ay
an:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	o = dp
	f = z
	ac = aA
	ad = aA
	goto i
am:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto o
P:
	dt = m.Env.PyObject_GetAttr(m, aB, bT)
	a = m.M
	D = dt
	goto Q
R:
	du = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dv = m.G43
	if du == dv {
		goto aD
	}
	I = f
	bZ = -2147483647
	E = ac
	b0 = b + 4
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	dw = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[54])))
	if F == 0 {
		cd = o
		ce = I
		cf = E
		cg = ad
		ch = D
		goto aF
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b1 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = b1 + 1
aG:
	b2 = m.Env.PyObject_Vectorcall(m, I, b0, bZ, F)
	a = m.M
	if E == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto G
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b7 {
		goto H
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b8
	if b8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b9 {
		goto I
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ca
	if ca != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	cb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cb {
		goto J
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cc
	if cc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	if b2 != 0 {
		goto O
	}
	aa = 0
	cd = aa
	ce = aa
	cf = aa
	cg = aa
	ch = aa
aF:
	J = cd
	K = ce
	L = 894
	N = cf
	O = cg
	P = ch
	goto h
aD:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bV {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bV + 1
aH:
	bW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bW {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bW + 1
aI:
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		goto K
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	I = aC
	bZ = 2
	E = aD
	b0 = b
	goto aE
}
func Fn3241(m *base.Module) int32 {
	a := m.M
	var e, f, i, u, K, o, p, b, v, w, x, y, q, L, r, g int32
	var z, d, s, A, t, B, j, C, k, l, n, D, E, c, F, G int32
	var h, N, H, I, J int32
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		return -1
	}
	f = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b != 0 {
		goto e
	}
	h = 0
b:
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[62]))) = h
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if h != 0 {
		goto f
	}
	J = -1
g:
	return J
e:
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	x = m.Env.PyDict_SetDefault(m, e, b, b)
	a = m.M
	if x != 0 {
		goto j
	}
	c = 0
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		h = c
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = c
	goto b
j:
	y = 0
	if i == y {
		d = y
		goto c
	}
	q = 0
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	r = L<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, q, r)
	a = m.M
	if g == q {
		c = q
		goto a
	}
	z = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if z != 0 {
		goto k
	}
	l = g
	n = 0
l:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		c = n
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = n
	goto a
c:
	s = 0
	A = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[60])))
	if d != 0 {
		goto m
	}
	B = t
n:
	j = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[61])))
	if i != 0 {
		goto o
	}
	C = t
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, int32(1), s, s, int32(2), s, int32(131), B, j, j, x, j, j, K, u, u, int32(7), C, t)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		c = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if r == 0 {
		d = g
		goto c
	}
	base.MemoryFill(m, z, int32(0), r)
	d = g
	goto c
m:
	B = d
	goto n
o:
	C = i
	goto p
f:
	J = 0
	goto g
}
func Fn3653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bx, b, f, L, N, ab, O, ac, by, bz, bA, bB, ad, bC, bD int32
	var bE, bF, ae, bG, bH, bI, bJ, af, bK, bL, bM, bN, ag, bO, bP, bQ int32
	var bR, ah, bS, bT, bU, bV, ai, bW, bX, aj, bY, i, ak, j, bZ, P int32
	var b0, Q, al, R, am, b1, b2, an, b3, b4, b5, b6, ao, b7, b8, b9 int32
	var ca, ap, cb, cc, cd, ce, aq, cf, cg, ch, ci, ar, cj, ck, cl, cm int32
	var as, cn, co, at, cp, k, au, l, cq, cr, cs, e, av, n, S, T int32
	var U, V, W, X, Y, Z, aw, ct, ax, ay, o, cu, cv, az, aA, aB int32
	var aC, c, aD, aE, aF, aG, aH, aI, aJ, aK, aL, cw, p, cx, cy, aM int32
	var cz, q, aN, aO, g, aP, aQ, aR, aS, aT, aU, d, r, aV, aW, s int32
	var aX, aY, t, aZ, a0, u, a1, a2, v, a3, a4, w, a5, a6, x, a7 int32
	var a8, y, a9, ba, z, bb, bc, bd, A, cA, cB, cC, B, be, bf, C int32
	var bg, bh, D, bi, bj, E, bk, bl, F, bm, bn, G, bo, bp, H, bq int32
	var br, I, bs, bt, J, bu, bv, bw, h int32
	var K, cD, cE, cF, cG, cH int64
	_, _, _ = cs, cu, cC
	aa = 0
	bx = m.G0
	b = bx - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	f = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	if l3 == aa {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30144
	cq = m.G10
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, l+122397, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if D == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if E == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if F == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if G == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if I == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto l
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if J == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto m
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	bw = m.G1
	Fn3437(m, bw+44436, 145, bw+976)
	a = m.M
	h = 0
c:
	m.G0 = b + 160
	return h
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30144
	cA = m.G10
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, A+122397, b+32)
	a = m.M
	goto e
a:
	av = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[69])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+140))
	T = *(*int32)(unsafe.Add(a, uint32(b)+136))
	U = *(*int32)(unsafe.Add(a, uint32(b)+132))
	V = *(*int32)(unsafe.Add(a, uint32(b)+128))
	W = *(*int32)(unsafe.Add(a, uint32(b)+124))
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[70])))
	if aw < 1 {
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ct != 176 {
		goto A
	}
	ax = m.G1
	ay = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[70]))) = ay
	o = *(*int32)(unsafe.Add(a, uint32(ax+914116+ay<<2)+2060))
	base.MemoryFill(m, o, int32(0), int32(176))
	cu = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
E:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Z
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = X
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = W
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aG {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aG + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = V
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = U
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aI {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aI + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = T
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aJ + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = S
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aK {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aK + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aL + 1
N:
	cw = m.G2
	p = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[71])))
	cy = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[72])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	cz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	q = Fn3643(m, cx, cw+2100, cy, c, aM, aM, cz)
	a = m.M
	if q == 0 {
		g = c
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		d = q
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO == 0 {
		aT = q
		aU = c
		goto B
	}
	d = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto p
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if t == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	u = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if u == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto s
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 0 {
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto t
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == 0 {
		goto u
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto u
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if y == 0 {
		goto v
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto v
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if z == 0 {
		h = d
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		h = d
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = d
	goto c
w:
	if l2 != 2 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b1 != 0 {
		goto Q
	}
	b2 = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < an {
		goto R
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = an + 1
R:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b5 != 0 {
		goto S
	}
	b6 = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ao {
		goto T
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ao + 1
T:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b8
S:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b9 != 0 {
		goto U
	}
	ca = m.G30
	ap = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ap {
		goto V
	}
	cb = m.G30
	*(*int32)(unsafe.Add(a, uint32(cb))) = ap + 1
V:
	cc = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cc
U:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cd != 0 {
		goto W
	}
	ce = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aq {
		goto X
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aq + 1
X:
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cg
W:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ch != 0 {
		goto Y
	}
	ci = m.G31
	ar = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ar {
		goto Z
	}
	cj = m.G31
	*(*int32)(unsafe.Add(a, uint32(cj))) = ar + 1
Z:
	ck = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ck
Y:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cl != 0 {
		goto aa
	}
	cm = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < as {
		goto ab
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = as + 1
ab:
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = co
aa:
	at = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if at != 0 {
		e = at
		goto a
	}
	cp = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[68])))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	e = k
	goto a
x:
	by = m.G1
	bz = Fn3632(m, l3, l1+l2<<2, b+64, b+112, l2, L, by+44503)
	a = m.M
	if bz < 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bA != 0 {
		goto ad
	}
	bB = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ad {
		goto ae
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ad + 1
ae:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bD
ad:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bE != 0 {
		goto af
	}
	bF = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ae {
		goto ag
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = ae + 1
ag:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
af:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bI != 0 {
		goto ah
	}
	bJ = m.G30
	af = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < af {
		goto ai
	}
	bK = m.G30
	*(*int32)(unsafe.Add(a, uint32(bK))) = af + 1
ai:
	bL = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bM != 0 {
		goto aj
	}
	bN = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ag {
		goto ak
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = ag + 1
ak:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
aj:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bQ != 0 {
		goto al
	}
	bR = m.G31
	ah = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ah {
		goto am
	}
	bS = m.G31
	*(*int32)(unsafe.Add(a, uint32(bS))) = ah + 1
am:
	bT = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bT
al:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bU != 0 {
		goto an
	}
	bV = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ai {
		goto ao
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = ai + 1
ao:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bX
an:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aj != 0 {
		j = aj
		goto ap
	}
	bY = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[68])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	j = i
ap:
	if 1 < uint32(l2) {
		e = j
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bZ == 0 {
		bd = l2
		goto z
	}
	P = l2 + 1
	if P == 2 {
		e = j
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b+112+P<<2)))
	if b0 == 0 {
		bd = P
		goto z
	}
	e = j
	goto a
y:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ac + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	goto x
C:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	goto y
B:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	d = aT
	goto d
n:
	aP = m.G1
	Fn3437(m, aP+44436, 145, aP+976)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		d = 0
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	aS = 0
	if aR != 0 {
		d = aS
		goto d
	}
	aT = aS
	aU = g
	goto B
A:
	cv = *(*int32)(unsafe.Add(a, uint32(n)+152))
	az = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if az != 0 {
		c = az
		goto E
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		g = aA
		goto n
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	g = aC
	goto n
}
func Fn4666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cz = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 102489
	cv = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	aW = c + 6181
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
	aY = c + 30144
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	cw = m.G10
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, c+122397, b)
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
	Fn4407(m, bf+102088, 48, bf+2539)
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
	bi = Fn4667(m, l3, l1+l2<<2, b+64, b+112, l2, C, bh+102489)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, f+122397, b+32)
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
	aW = c + 7131
	goto N
O:
	aX = 1
	goto P
Q:
	aY = c + 122975
	goto R
}
func Fn6564(m *base.Module) int32 {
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
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	K = Fn6586(m, b+108, b+112, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87]))) = K
	if K == 0 {
		goto a
	}
	t = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[84])))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[90])))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[91])))
	L = Fn6586(m, b+104, b+112, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[92]))) = L
	if L == 0 {
		goto a
	}
	u = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[84])))
	aH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[90])))
	aI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[95])))
	N = Fn6586(m, b+100, b+112, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[96]))) = N
	if N == 0 {
		goto a
	}
	d = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aS
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	O = Fn6586(m, b+96, b+112, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106]))) = O
	if O == 0 {
		goto a
	}
	l = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112])))
	P = Fn6586(m, b+92, b+112, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113]))) = P
	if P == 0 {
		goto a
	}
	o = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[84])))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111])))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	Q = Fn6586(m, b+88, b+112, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116]))) = Q
	if Q == 0 {
		goto a
	}
	e = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	R = Fn6586(m, b+84, b+112, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123]))) = R
	if R == 0 {
		goto a
	}
	n = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	S = Fn6586(m, b+80, b+112, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[84])))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[131])))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[132])))
	T = Fn6586(m, b+76, b+112, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[133]))) = T
	if T == 0 {
		goto a
	}
	w = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[84])))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[135])))
	bC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	U = Fn6586(m, b+72, b+112, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[137]))) = U
	if U == 0 {
		goto a
	}
	x = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[84])))
	bG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[139])))
	bH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[140])))
	V = Fn6586(m, b+68, b+112, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[141]))) = V
	if V == 0 {
		goto a
	}
	f = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	W = Fn6586(m, b+64, b+112, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149]))) = W
	if W == 0 {
		goto a
	}
	y = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[131])))
	bW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[151])))
	X = Fn6586(m, b+60, b+112, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[152]))) = X
	if X == 0 {
		goto a
	}
	z = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[135])))
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	Y = Fn6586(m, b+56, b+112, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[155]))) = Y
	if Y == 0 {
		goto a
	}
	p = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[84])))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	Z = Fn6586(m, b+52, b+112, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[158]))) = Z
	if Z == 0 {
		goto a
	}
	i = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	aa = Fn6586(m, b+48, b+112, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[163]))) = aa
	if aa == 0 {
		goto a
	}
	g = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	co = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	ab = Fn6586(m, b+44, b+112, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166]))) = ab
	if ab == 0 {
		goto a
	}
	q = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[84])))
	ct = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85])))
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[168])))
	ac = Fn6586(m, b+40, b+112, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[169]))) = ac
	if ac == 0 {
		goto a
	}
	r = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[84])))
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[168])))
	ad = Fn6586(m, b+36, b+112, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[171]))) = ad
	if ad == 0 {
		goto a
	}
	s = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[84])))
	cF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	cG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	ae = Fn6586(m, b+32, b+112, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175]))) = ae
	if ae == 0 {
		goto a
	}
	A = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	cK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[99])))
	cL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[177])))
	af = Fn6586(m, b+28, b+112, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[178]))) = af
	if af == 0 {
		goto a
	}
	B = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[84])))
	cP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	cQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[180])))
	ag = Fn6586(m, b+24, b+112, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[181]))) = ag
	if ag == 0 {
		goto a
	}
	C = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[84])))
	cU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[99])))
	cV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[183])))
	ah = Fn6586(m, b+20, b+112, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[184]))) = ah
	if ah == 0 {
		goto a
	}
	j = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	ai = Fn6586(m, b+16, b+112, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188]))) = ai
	if ai == 0 {
		goto a
	}
	D = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[84])))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[186])))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[177])))
	aj = Fn6586(m, b+12, b+112, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[190]))) = aj
	if aj == 0 {
		goto a
	}
	E = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = da
	db = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[84])))
	dc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[186])))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[192])))
	ak = Fn6586(m, b+8, b+112, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[193]))) = ak
	if ak == 0 {
		goto a
	}
	h = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = de
	df = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	dl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	dm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	al = Fn6586(m, b+4, b+112, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196]))) = al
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
func Fn7345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, af, bN, F, ag, T, ah, U, ai, bO, bP, V, aj, W, ak int32
	var G, bQ, bR, bS, bT, bU, al, X, Y, am, bV, an, ao, Z, r, s int32
	var bW, bX, bY, bZ, ap, b0, aq, e, d, b1, ar, b2, b3, t, as, at int32
	var au, b4, b5, H, b6, b7, x, av, aw, ax, b8, ay, b9, az, ca, cb int32
	var f, cc, cd, ce, cf, aA, aB, aC, aD, aE, aF, cg, ch, I, ci, cj int32
	var y, aG, aH, aI, ck, aJ, cl, aK, cm, cn, h, aL, co, aa, cp, z int32
	var aM, aN, cq, cr, cs, aO, g, ct, aP, cu, aQ, cv, cw, u, aR, aS int32
	var aT, aU, aV, aW, v, cx, ab, j, cy, aX, ac, aY, ad, aZ, cz, k int32
	var l, n, cA, a0, cB, a1, cC, cD, o, cE, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, cF, cG, cH, J, ba, bb, bc, cI, bd, cJ, be, cK, cL, i int32
	var cM, bf, cN, bg, cO, cP, p, bh, cQ, bi, bj, bk, bl, cR, bm, cS int32
	var bn, cT, cU, cV, cW, bo, bp, bq, br, bs, bt, bu, w, A, K, L int32
	var bv, bw, bx, by, N, O, bz, bA, c, bB, ae, bC, B, C, bD, bE int32
	var q, P, bF, bG, D, Q, cX, cY, cZ, R, bH, bI, S, bJ, bK, bL int32
	var E int32
	var c0 int64
	_, _ = bS, cZ
	bM = m.G0
	b = bM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	af = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	c0 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c0
	if l3 == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto o
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto p
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 14509
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 30144
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, G+122397, b)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	bL = m.G1
	Fn7208(m, bL+14487, 202, bL+2326)
	a = m.M
	E = 0
f:
	m.G0 = b + 80
	return E
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bI
	if bI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 14509
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 30144
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, Q+122397, b+32)
	a = m.M
	goto d
J:
	D = r + 2
	goto c
K:
	D = r + 3
	goto c
g:
	b0 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[199])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if ar == 0 {
		goto L
	}
	b2 = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d, aq)
	a = m.M
	t = b2
M:
	if t != 0 {
		goto N
	}
	c = 211
a:
	bB = m.G1
	Fn7208(m, bB+14487, c, bB+2326)
	a = m.M
	ae = 0
	bC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bC == ae {
		q = ae
		goto i
	}
	B = bC
	C = ae
q:
	bD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bD {
		q = C
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bE
	if bE != 0 {
		q = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	q = C
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		E = q
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		E = q
		goto f
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		E = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	E = q
	goto f
r:
	al = (2 - l2) & 3
	if al == 0 {
		Z = l2
		goto O
	}
	X = l2
	Y = b + 72 + l2<<2
	am = al
P:
	bV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bV == 0 {
		D = X
		goto c
	}
	an = X + 1
	ao = am + -1
	if ao != 0 {
		X = an
		Y = Y + 4
		am = ao
		goto P
	}
	Z = an
O:
	if uint32(l2+1) < 3 {
		goto g
	}
	r = Z
	s = b + 72 + Z<<2
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if bW == 0 {
		D = r
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bX != 0 {
		goto R
	}
	D = r + 1
	goto c
G:
	bT = m.G1
	bU = Fn7328(m, l3, ag, b+56, b+72, l2, F, bT+14509)
	a = m.M
	if bU < 0 {
		goto d
	}
	goto r
o:
	if l2 != 2 {
		goto I
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aj + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto g
p:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	bO = m.G1
	bP = Fn7328(m, l3, ag, b+56, b+72, l2, F, bO+14509)
	a = m.M
	if bP < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto p
R:
	bY = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bY == 0 {
		goto J
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bZ == 0 {
		goto K
	}
	ap = r + 4
	if ap != 2 {
		r = ap
		s = s + 16
		goto Q
	}
	goto g
L:
	b3 = m.Env.PyObject_GetAttr(m, d, aq)
	a = m.M
	t = b3
	goto M
N:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if t == e {
		goto W
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b5
	H = 212
	b6 = m.G25
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	x = Fn7199(m, b7, b+60, -2147483647)
	a = m.M
	if x == au {
		c = H
		goto a
	}
	av = 0
	Fn7242(m, x, av, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		c = H
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		c = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = H
	goto a
W:
	b8 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[201])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if az == 0 {
		goto X
	}
	ca = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	f = ca
Y:
	if f != 0 {
		goto Z
	}
	c = 214
	goto a
X:
	cb = m.Env.PyObject_GetAttr(m, d, ay)
	a = m.M
	f = cb
	goto Y
Z:
	cc = m.G31
	if f == cc {
		goto t
	}
	cd = m.G30
	if f == cd {
		goto t
	}
	ce = m.G5
	if f != ce {
		goto aa
	}
t:
	cf = m.G31
	aC = base.B2i32(f == cf)
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if aC == 0 {
		goto ac
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
	I = 215
	ci = m.G25
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	y = Fn7199(m, cj, b+60, -2147483647)
	a = m.M
	if y == aF {
		c = I
		goto a
	}
	aG = 0
	Fn7242(m, y, aG, aG)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		c = I
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = I
	goto a
v:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		c = N
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		c = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = N
	goto a
j:
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bv {
		goto w
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	if w == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if L == 0 {
		c = K
		goto a
	}
	N = K
	O = L
	goto v
x:
	w = 0
	A = bs
	K = bt
	L = bu
	goto j
aa:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aA <= aB {
		aC = aB
		goto ab
	}
	bs = f
	bt = 214
	bu = aA
	goto x
ac:
	ck = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[203])))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aK == 0 {
		goto ad
	}
	cm = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, d, aJ)
	a = m.M
	h = cm
ae:
	if h != 0 {
		goto af
	}
	c = 217
	goto a
ad:
	cn = m.Env.PyObject_GetAttr(m, d, aJ)
	a = m.M
	h = cn
	goto ae
af:
	aL = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[204])))
	aa = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[205])))
	cp = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, co, aa, cp)
	a = m.M
	if z == 0 {
		goto ag
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		g = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aM + 1
	g = z
y:
	ct = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[206])))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aQ == 0 {
		goto ah
	}
	cv = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, g, aP)
	a = m.M
	u = cv
ai:
	if u != 0 {
		goto aj
	}
	w = g
	A = h
	K = 217
	L = 0
	goto j
z:
	bs = h
	bt = 217
	bu = 0
	goto x
ag:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ak
	}
	cq = m.G11
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aN, cr)
	a = m.M
	if cs == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aO = Fn7211(m, aa)
	a = m.M
	if aO == 0 {
		goto z
	}
	g = aO
	goto y
ah:
	cw = m.Env.PyObject_GetAttr(m, g, aP)
	a = m.M
	u = cw
	goto ai
aj:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if h != u {
		goto al
	}
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ab = cx
am:
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	if j == 0 {
		goto an
	}
	cy = m.G5
	if j != cy {
		goto ao
	}
an:
	aX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if aX != 0 {
		ab = aX
		goto am
	}
	ac = 0
	k = ac
	l = ac
	n = ac
ap:
	cA = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[207])))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a1 == 0 {
		goto aq
	}
	cC = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, e, a0)
	a = m.M
	o = cC
ar:
	if o == 0 {
		goto D
	}
	cE = m.Env.PyObject_DelItem(m, o, e)
	a = m.M
	if cE < 0 {
		goto D
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	if l == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if n == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b:
	cR = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[201])))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cS)+76))
	if bn == 0 {
		goto as
	}
	cT = m.G31
	cU = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, d, bm, cT)
	a = m.M
	bo = cU
at:
	if 0 <= bo {
		goto au
	}
	c = 225
	goto a
al:
	cI = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[203])))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if be == 0 {
		goto av
	}
	cK = m.T0[be].(func(*base.Module, int32, int32) int32)(m, d, bd)
	a = m.M
	i = cK
aw:
	if i != 0 {
		goto ax
	}
	c = 223
	goto a
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aY + 1
ay:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aZ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ + 1
az:
	cz = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	k = j
	l = ad
	n = cz
	goto ap
aq:
	cD = m.Env.PyObject_GetAttr(m, e, a0)
	a = m.M
	o = cD
	goto ar
D:
	Fn7185(m, o)
	a = m.M
	cF = m.G54
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = Fn7337(m, v, cG)
	a = m.M
	if cH == 0 {
		goto aA
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)+88))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = ba
	if J == ba {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	Fn7338(m, v, l, k, n)
	a = m.M
	goto b
aA:
	Fn7338(m, v, l, k, n)
	a = m.M
	c = 219
	goto a
av:
	cL = m.Env.PyObject_GetAttr(m, d, bd)
	a = m.M
	i = cL
	goto aw
ax:
	cM = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[207])))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bg == 0 {
		goto aB
	}
	cO = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, e, bf)
	a = m.M
	p = cO
aC:
	if p != 0 {
		goto aD
	}
	N = 223
	O = i
	goto v
aB:
	cP = m.Env.PyObject_GetAttr(m, e, bf)
	a = m.M
	p = cP
	goto aC
aD:
	bh = 0
	cQ = m.Env.PyObject_SetItem(m, p, e, i)
	a = m.M
	if !(bh <= cQ) {
		w = bh
		A = p
		K = 223
		L = i
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
as:
	cV = m.G31
	cW = m.Env.PyObject_SetAttr(m, d, bm, cV)
	a = m.M
	bo = cW
	goto at
au:
	bp = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		B = e
		C = bp
		goto q
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = bq + 1
	B = e
	C = br
	goto q
}
func Fn9309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cX = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[208])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 73654
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B + 122975
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, B+122397, c)
	a = m.M
b:
	bI = m.G1
	Fn8947(m, bI+73233, 338, bI+918)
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
	Fn8947(m, bC+73233, f, bC+918)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[209])))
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
	bM = Fn9245(m, l3, l1+l2<<2, c+56, Q, c+52, l2, O, bL+73654, Q)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z + 73654
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = z + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z + 122975
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, z+122397, c+32)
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
	am = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[209])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[210])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[211])))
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
	cc = Fn8997(m, az, cb)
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
	aF = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[212])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[212])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[213])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[212])))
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
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[214])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[212])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[215])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[216])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[217])))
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
func Fn9366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	cA = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[220])))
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
	bL = Fn9245(m, l3, l1+l2<<2, b+64, 0, b+96, ap, R, bK+37267, aq)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 37267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 30144
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+122397, b+32)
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
	Fn8947(m, bG+37233, 780, bG+918)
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
	Fn8947(m, bl+37233, w, bl+918)
	a = m.M
	p = 0
	goto b
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b3 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[221])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 37267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30144
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, C+122397, b)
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
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	B = 797
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	u = Fn8957(m, bZ, b+68, -2147483647, ac)
	a = m.M
	if u == ac {
		w = B
		goto c
	}
	ad = 0
	Fn8996(m, u, ad, ad, ad)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[223])))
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
	Fn8947(m, bk+37233, j, bk+918)
	a = m.M
	p = 0
	goto b
aj:
	ag = Fn9367(m, t, aC, 0)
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
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[224])))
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
	ce = m.Env.Py_EnterRecursiveCall(m, cd+19140)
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
	m.Env.PyErr_SetString(m, ci, cg+55227)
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
	aY = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[225])))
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
	Fn8947(m, bc+37233, v, bc+918)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[225])))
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
	cv = Fn9325(m, q)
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
func Fn10601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, T, bD, y, U, J, V, K, W, bE, bF, L, X, N, Y int32
	var z, bG, bH, bI, bJ, bK, Z, O, P, aa, bL, ab, ac, Q, j, k int32
	var bM, bN, bO, bP, ad, bQ, ae, bR, c, bS, af, bT, bU, f, bV, bW int32
	var bX, bY, ag, ah, ai, aj, ak, bZ, b0, q, al, am, an, ao, ap, aq int32
	var b1, b2, h, ar, as, b3, b4, b5, b6, at, au, av, aw, ax, b7, b8 int32
	var r, ay, az, aA, aB, aC, b9, ca, A, aD, aE, aF, aG, cb, aH, cc int32
	var aI, cd, ce, e, aJ, aK, cf, cg, l, R, aL, aM, aN, ch, ci, cj int32
	var ck, cl, cm, cn, co, aO, aP, cp, n, i, aQ, aR, cq, aS, cr, aT int32
	var cs, ct, aU, B, aV, cu, aW, cv, aX, cw, cx, g, aY, aZ, a0, cy int32
	var cz, C, a1, S, a2, a3, a4, a5, a6, a7, cA, a8, cB, a9, cC, cD int32
	var o, cE, cF, D, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, s, t, bo, bp, u, v, d, bq, p, E, br, bs, F, bt int32
	var bu, w, G, cG, cH, cI, H, bv, bw, I, bx, by, bz, x int32
	var cJ, cK, cL, bA, bB int64
	var cM float64
	_, _ = bI, cI
	bC = m.G0
	b = bC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	cJ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	if l3 == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto m
	}
	U = l1 + l2<<2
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
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 12211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30144
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, z+122397, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		goto i
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	if by != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bz = m.G1
	Fn10459(m, bz+12190, 156, bz+1733)
	a = m.M
	x = 0
g:
	m.G0 = b + 80
	return x
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 12211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30144
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, G+122397, b+32)
	a = m.M
	goto e
H:
	w = j + 2
	goto b
I:
	w = j + 3
	goto b
h:
	bQ = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[228])))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if af == 0 {
		goto J
	}
	bT = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	f = bT
K:
	if f != 0 {
		goto L
	}
	d = 163
a:
	bq = m.G1
	Fn10459(m, bq+12190, d, bq+1733)
	a = m.M
	p = 0
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		x = p
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		x = p
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		x = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = p
	goto g
p:
	Z = (2 - l2) & 3
	if Z == 0 {
		Q = l2
		goto M
	}
	O = l2
	P = b + 72 + l2<<2
	aa = Z
N:
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if bL == 0 {
		w = O
		goto b
	}
	ab = O + 1
	ac = aa + -1
	if ac != 0 {
		O = ab
		P = P + 4
		aa = ac
		goto N
	}
	Q = ab
M:
	if uint32(l2+1) < 3 {
		goto h
	}
	j = Q
	k = b + 72 + Q<<2
O:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if bM == 0 {
		w = j
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bN != 0 {
		goto P
	}
	w = j + 1
	goto b
E:
	bJ = m.G1
	bK = Fn10565(m, l3, U, b+56, b+72, l2, y, bJ+12211)
	a = m.M
	if bK < 0 {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto h
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	bE = m.G1
	bF = Fn10565(m, l3, U, b+56, b+72, l2, y, bE+12211)
	a = m.M
	if bF < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto n
P:
	bO = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bO == 0 {
		goto H
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bP == 0 {
		goto I
	}
	ad = j + 4
	if ad != 2 {
		j = ad
		k = k + 16
		goto O
	}
	goto h
J:
	bU = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	f = bU
	goto K
L:
	bV = m.G31
	if f == bV {
		goto q
	}
	bW = m.G30
	if f == bW {
		goto q
	}
	bX = m.G5
	if f != bX {
		goto U
	}
q:
	bY = m.G31
	ah = base.B2i32(f == bY)
V:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if ah == 0 {
		goto W
	}
	ak = 164
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[229])))
	q = Fn10453(m, b0)
	a = m.M
	if q == 0 {
		d = ak
		goto a
	}
	al = 0
	Fn10491(m, q, al, al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		d = ak
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	ao = 164
	if an == 0 {
		u = ao
		v = q
		goto c
	}
	d = ao
	goto a
c:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = u
	goto a
k:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		d = s
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		d = s
		goto a
	}
	u = s
	v = t
	goto c
U:
	ag = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ag {
		ah = ag
		goto V
	}
	s = 163
	t = f
	goto k
W:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
X:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, b2, b+56, int32(-2147483647), aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		d = 165
		goto a
	}
	b3 = m.G31
	if h == b3 {
		goto t
	}
	b4 = m.G30
	if h == b4 {
		goto t
	}
	b5 = m.G5
	if h != b5 {
		goto Y
	}
t:
	b6 = m.G31
	au = base.B2i32(h == b6)
Z:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if au == 0 {
		goto aa
	}
	ax = 166
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[231])))
	r = Fn10453(m, b8)
	a = m.M
	if r == 0 {
		d = ax
		goto a
	}
	ay = 0
	Fn10491(m, r, ay, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		d = ax
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	aB = 166
	if aA == 0 {
		u = aB
		v = r
		goto c
	}
	d = aB
	goto a
Y:
	at = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= at {
		au = at
		goto Z
	}
	s = 165
	t = h
	goto k
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bR
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	A = m.Env.PyObject_VectorcallMethod(m, ca, b+56, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if A == 0 {
		d = 167
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	cb = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[233])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aI == 0 {
		goto ac
	}
	cd = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	e = cd
ad:
	aJ = 168
	if e == 0 {
		d = aJ
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cf = m.G36
	cg = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[234])))
	if aK != cf {
		goto ae
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if R&1 == 0 {
		goto af
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		i = l
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aL + 1
	i = l
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	cq = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[233])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cr)+76))
	if aT == 0 {
		goto ag
	}
	cs = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, i)
	a = m.M
	aU = cs
ah:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if aU < 0 {
		goto ai
	}
	if 1073741823 < B {
		goto z
	}
	aV = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	cu = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[235])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aX == 0 {
		goto aj
	}
	cw = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	g = cw
ak:
	aY = 169
	if g == 0 {
		d = aY
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ + 1
al:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	C = m.Env.PyObject_VectorcallMethod(m, cz, b+56, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto l
	}
	S = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		a3 = S
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2
am:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if C == 0 {
		d = aY
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
an:
	cA = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[237])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a9 == 0 {
		goto ao
	}
	cC = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	o = cC
ap:
	if o == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	D = m.Env.PyObject_VectorcallMethod(m, cF, b+56, int32(-2147483646), int32(0))
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if D != 0 {
		goto ar
	}
	d = 170
	goto a
ac:
	ce = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	e = ce
	goto ad
d:
	if n != 0 {
		i = n
		goto x
	}
	s = 168
	t = e
	goto k
as:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aM != 0 {
		goto at
	}
	aP = aO
au:
	cp = m.Env.PyLong_FromLong(m, aP+1)
	a = m.M
	n = cp
	goto d
ae:
	cm = m.G35
	if aK != cm {
		goto av
	}
	cM = *(*float64)(unsafe.Add(a, uint32(e)+8))
	cn = m.Env.PyFloat_FromDouble(m, base.F64_add(cM, float64(1)))
	a = m.M
	n = cn
	goto d
af:
	aM = R & 2
	aN = int32(uint32(R) >> 3)
	if aN == 1 {
		goto as
	}
	if aN != 2 {
		goto aw
	}
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	bA = cK<<30 | cL
	if aM != 0 {
		goto ax
	}
	bB = bA
ay:
	ch = m.Env.PyLong_FromLongLong(m, bB+1)
	a = m.M
	n = ch
	goto d
aw:
	ci = m.G36
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+48))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, e, l)
	a = m.M
	n = cl
	goto d
ax:
	bB = 0 - bA
	goto ay
av:
	co = m.Env.PyNumber_InPlaceAdd(m, e, l)
	a = m.M
	n = co
	goto d
at:
	aP = 0 - aO
	goto au
ag:
	ct = m.Env.PyObject_SetAttr(m, c, aS, i)
	a = m.M
	aU = ct
	goto ah
aq:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl <= 1073741823 {
		goto az
	}
	d = 170
	goto a
ai:
	if 1073741823 < B {
		d = aJ
		goto a
	}
	bj = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	bk = 168
	if bj == 0 {
		u = bk
		v = i
		goto c
	}
	d = bk
	goto a
aj:
	cx = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	g = cx
	goto ak
ao:
	cD = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	o = cD
	goto ap
ar:
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		p = bg
		goto o
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	p = bi
	goto o
az:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	bn = 170
	if bm != 0 {
		d = bn
		goto a
	}
	u = bn
	v = c
	goto c
}
func Fn11459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cL = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[240])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30144
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, u+122397, b)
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
	Fn11333(m, bx+101177, 21, bx+1070)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30144
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, z+122397, b+32)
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
	m.Env.PyErr_SetString(m, bN, bL+54429)
	a = m.M
b:
	bh = m.G1
	Fn11333(m, bh+101177, 22, bh+1070)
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
	bF = Fn11460(m, l3, X, b+64, K, b+80, l2, t, bE+102489, K)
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
	bA = Fn11460(m, l3, X, b+64, G, b+80, l2, t, bz+102489, G)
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
	Fn11333(m, bk+101177, e, bk+1070)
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
	v = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[241])))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[242])))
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
	h = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[243])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[244])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[245])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[246])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[247])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[248])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[249])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[250])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[251])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[252])))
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
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[253])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[254])))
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
func Fn11503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, ca, b, e, cb, cc, an, cd, ce, cf, ao, cg, T, ch, s, ap int32
	var aq, ci, cj, ck, ar, as, i, cl, at, cm, au, cn, co, j, av, aw int32
	var ax, cp, cq, U, V, ay, az, aA, aB, t, p, aC, aD, W, aE, aF int32
	var aG, aH, aI, u, cr, cs, ct, cu, aJ, cv, aK, X, cw, aL, cx, cy int32
	var f, Y, aM, g, aN, cz, cA, cB, cC, aO, cD, cE, cF, cG, aP, cH int32
	var cI, cJ, cK, Z, aa, cL, cM, cN, cO, cP, cQ, aQ, aR, cR, cS, ab int32
	var ac, aS, aT, aU, aV, q, v, aW, aX, cT, cU, w, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, cV, c, a7, cW, cX, a8, a9, G, ba, cY, bb int32
	var ad, bc, bd, x, cZ, c0, c1, c2, be, bf, c3, c4, c5, H, bg, ae int32
	var bh, af, bi, bj, y, z, bk, bl, h, bm, bn, c6, ag, l, A, bo int32
	var c7, c8, bp, bq, br, bs, bt, B, C, bu, c9, ah, da, D, bv, bw int32
	var db, dc, dd, bx, k, de, df, ai, aj, by, bz, bA, bB, r, E, bC int32
	var bD, dg, bE, bF, bG, bH, bI, bJ, I, bK, bL, bM, bN, bO, dh, bP int32
	var bQ, di, dj, dk, bR, bS, bT, ak, bU, bV, al, bW, bX, bY, bZ, J int32
	var K, F, L, N, b0, b1, O, P, Q, R, b2, b3, n, S, o, b4 int32
	var b5, b6, b7, d, dl, b8, dm, b9 int32
	var dn int64
	_, _, _ = c2, c5, dk
	am = 0
	ca = m.G0
	b = ca - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cb {
	case 0:
		goto N
	case 1:
		goto O
	default:
		b9 = am
	}
P:
	m.G0 = b + 80
	return b9
o:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b9 = dm
	goto P
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11344(m, l0)
	a = m.M
	goto o
a:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dl == 0 {
		goto b
	}
	b8 = m.G1
	Fn11484(m)
	a = m.M
	Fn11333(m, b8+54295, d, b8+1070)
	a = m.M
	goto b
c:
	if o == 0 {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b4 {
		goto f
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b5
	if b5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b6 {
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	d = S
	goto a
p:
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b2 {
		n = O
		S = Q
		o = R
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b3
	if b3 != 0 {
		n = O
		S = Q
		o = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	n = O
	S = Q
	o = R
	goto c
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	if K == 0 {
		n = J
		S = L
		o = N
		goto c
	}
	O = J
	P = K
	Q = L
	R = N
	goto p
r:
	J = bW
	K = 0
	F = bX
	L = bY
	N = bZ
	goto h
i:
	bW = g
	bX = f
	bY = aM
	bZ = al
	goto r
d:
	ak = 211
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		d = ak
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		d = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = ak
	goto a
s:
	bT = 0
	bW = bT
	bX = bR
	bY = bS
	bZ = bT
	goto r
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = m.G21
	if a7 == cW {
		goto Q
	}
	cX = m.G20
	if a7 != cX {
		goto R
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 != 2 {
		x = a8
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		bb = a9
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ba + 1
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = cY
S:
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bc <= 1073741823 {
		af = ad
		bi = bc
		bj = G
		goto u
	}
	y = ad
	z = G
v:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		B = y
		C = z
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl == 0 {
		br = c
		bs = y
		bt = z
		goto w
	}
	B = y
	C = z
e:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = C
	bu = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[255])))
	ah = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[262])))
	da = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ah, da)
	a = m.M
	if D == 0 {
		goto T
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		k = D
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bv + 1
	k = D
x:
	de = *(*int32)(unsafe.Add(a, uint32(k)+4))
	df = m.G43
	if de == df {
		goto U
	}
	r = 0
	E = k
	bC = -2147483645
	bD = b + 48 | 4
V:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	dg = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dg
	dn = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_rotl(dn, int64(32))
	bE = 0
	bF = Fn11330(m, E, bD, bC, bE)
	a = m.M
	if r == bE {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bI {
		goto y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ
	if bJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	if bF != 0 {
		goto W
	}
	d = 215
	goto a
l:
	cl = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[257])))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if au == 0 {
		goto X
	}
	cn = m.T0[au].(func(*base.Module, int32, int32) int32)(m, i, at)
	a = m.M
	j = cn
Y:
	if j != 0 {
		goto Z
	}
	av = 0
	O = av
	P = i
	Q = 208
	R = av
	goto p
O:
	if l2 != 0 {
		goto aa
	}
	d = 211
	goto a
N:
	cc = m.G5
	if l2 == cc {
		goto ab
	}
	an = 206
	if l2 == 0 {
		d = an
		goto a
	}
	cd = m.G1
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	m.Env.PyErr_SetString(m, cf, cd+77816)
	a = m.M
	d = an
	goto a
ab:
	ao = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[255])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[256])))
	ch = *(*int32)(unsafe.Add(a, uint32(T)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cg, T, ch)
	a = m.M
	if s == 0 {
		goto ac
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		i = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
	i = s
	goto l
ac:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto z
	}
	ci = m.G11
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aq, cj)
	a = m.M
	if ck != 0 {
		goto ad
	}
	d = 208
	goto a
z:
	ar = Fn11336(m, T)
	a = m.M
	if ar != 0 {
		i = ar
		goto l
	}
	d = 208
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
aa:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < as {
		c = l2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = as + 1
	c = l2
	goto j
X:
	co = m.Env.PyObject_GetAttr(m, i, at)
	a = m.M
	j = co
	goto Y
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	cp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cq = m.G43
	if cp == cq {
		goto ae
	}
	t = j
	p = 0
	aC = -2147483648
	aD = b + 52
af:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	aE = Fn11330(m, t, aD, aC, W)
	a = m.M
	if p == W {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if aE != 0 {
		goto ag
	}
	d = 208
	goto a
ae:
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
ah:
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
ai:
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto C
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	t = U
	p = V
	aC = 1
	aD = b + 48
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aE
	u = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[258])))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[259])))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[255])))
	cu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[260])))
	aJ = Fn11327(m, u+840952, 0, cr, e, cs, ct, cu)
	a = m.M
	if aJ == 0 {
		d = 209
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aJ
	cv = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[261])))
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aL == 0 {
		goto aj
	}
	cx = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, X, aK)
	a = m.M
	f = cx
ak:
	Y = 211
	if f == 0 {
		d = Y
		goto a
	}
	aM = 213
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		bR = f
		bS = aM
		goto s
	}
	aN = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[246])))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cC = m.Env.PyDict_SetItem(m, g, cA, cB)
	a = m.M
	if cC < aN {
		al = aN
		goto i
	}
	aO = 0
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[247])))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cG = m.Env.PyDict_SetItem(m, g, cE, cF)
	a = m.M
	if cG < aO {
		al = aO
		goto i
	}
	aP = 0
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[248])))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cK = m.Env.PyDict_SetItem(m, g, cI, cJ)
	a = m.M
	if cK < aP {
		al = aP
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	cM = m.G28
	if aa == cM {
		goto D
	}
	if cL&536870912 != 0 {
		goto D
	}
	cN = m.G28
	cO = m.Env.PyType_IsSubtype(m, aa, cN)
	a = m.M
	if cO == 0 {
		goto al
	}
D:
	cP = Fn11504(m, g, Z)
	a = m.M
	aQ = cP
am:
	aR = 0
	if aR <= aQ {
		goto an
	}
	J = aR
	K = g
	F = f
	L = 214
	N = 0
	goto h
aj:
	cy = m.Env.PyObject_GetAttr(m, X, aK)
	a = m.M
	f = cy
	goto ak
al:
	cQ = Fn11505(m, g, Z)
	a = m.M
	aQ = cQ
	goto am
an:
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cS = m.G43
	if cR == cS {
		goto ao
	}
	q = 0
	v = f
	aW = b + 52
	aX = -2147483646
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	cT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cU
	w = m.Env.PyObject_VectorcallDict(m, v, aW, aX, g)
	a = m.M
	if q == 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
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
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if w == 0 {
		d = Y
		goto a
	}
	a4 = Fn11483(m, l0, w, b+76)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	if a4 == 1 {
		goto aq
	}
	if a4 != 0 {
		d = Y
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	c = cV
	goto j
ao:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aS + 1
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aT + 1
as:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	q = ac
	v = ab
	aW = b + 48
	aX = 3
	goto ap
aq:
	Fn11354(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto o
I:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto J
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	dh = Fn11501(m)
	a = m.M
	if dh != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	bP = m.G1
	if l != 0 {
		goto au
	}
	bQ = 30144
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP + bQ
	di = m.G25
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, bP+59132, b+32)
	a = m.M
at:
	if l != 0 {
		bR = l
		bS = 211
		goto s
	}
	d = 211
	goto a
w:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	B = bs
	C = bt
	goto e
R:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(c6)+112))
	l = m.T0[ag].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if l != 0 {
		goto aw
	}
	bM = 0
	goto I
u:
	*(*int32)(unsafe.Add(a, uint32(af))) = bi + 1
	y = af
	z = bj
	goto v
ax:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bg + 1
ay:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= bh {
		y = ae
		z = H
		goto v
	}
	af = ae
	bi = bh
	bj = H
	goto u
t:
	if x < 3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cZ = m.G1
	c0 = m.G25
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, cZ+122481, b)
	a = m.M
	goto d
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd == 2 {
		goto ax
	}
	x = bd
	goto t
az:
	if x < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	be = m.G1
	if x == 1 {
		goto aA
	}
	bf = 30144
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be + bf
	c3 = m.G25
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, be+59132, b+16)
	a = m.M
	goto d
aA:
	bf = 122975
	goto aB
aw:
	A = m.T0[ag].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if A == 0 {
		bM = 1
		goto I
	}
	bo = 0
	c7 = m.T0[ag].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c8 = Fn11500(m, c7, 2)
	a = m.M
	if !(bo <= c8) {
		J = bo
		K = A
		F = l
		L = 211
		N = h
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		B = A
		C = l
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		B = A
		C = l
		goto e
	}
	br = h
	bs = A
	bt = l
	goto w
T:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto L
	}
	db = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bw, dc)
	a = m.M
	if dd != 0 {
		goto aC
	}
	d = 215
	goto a
L:
	bx = Fn11336(m, ah)
	a = m.M
	if bx != 0 {
		k = bx
		goto x
	}
	d = 215
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
U:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
aD:
	bz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bz {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bz + 1
aE:
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	r = aj
	E = ai
	bC = 4
	bD = b + 48
	goto V
W:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bF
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
au:
	bQ = 122975
	goto av
}
func Fn11936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cX = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[263])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 6013
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 122975
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, K+122397, b)
	a = m.M
b:
	b0 = m.G1
	Fn11698(m, b0+5978, 611, b0+1643)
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
	Fn11698(m, bV+5978, t, bV+1643)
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
	aq = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[264])))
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
	b4 = Fn11866(m, l3, l1+l2<<2, b+64, Y, b+60, l2, W, b3+6013, Y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 6013
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 122975
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, I+122397, b+32)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[265])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[264])))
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
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[266])))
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
	co = Fn11733(m, aF, cn)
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
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[267])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[268])))
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[269])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[270])))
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
	bb = Fn11701(m, ag)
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
	bg = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[271])))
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
	T = Fn11686(m, G, bn, bm, bo)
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
	by = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[272])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[273])))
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
func Fn11959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, ak, bN, C, al, P, am, Q, an, R, bO, bP, S, ao, T int32
	var ap, D, bQ, bR, bS, U, bT, bU, aq, V, W, ar, bV, as, at, X int32
	var o, p, bW, bX, bY, bZ, au, av, E, Y, Z, aw, b0, ax, ay, q int32
	var b1, b2, az, aA, aB, aC, aD, c, aE, aF, aG, b3, aa, b4, t, aH int32
	var aI, b5, b6, b7, aJ, h, b8, aK, b9, aL, ca, cb, j, F, aM, cc int32
	var cd, ab, ac, aN, aO, aP, aQ, r, aR, u, aS, ce, aT, f, aU, aV int32
	var aW, aX, cf, cg, ch, ci, aY, aZ, a0, a1, ad, cj, ck, G, cl, cm int32
	var v, ae, a2, a3, a4, cn, af, co, w, a5, a6, cp, cq, cr, a7, a8 int32
	var a9, ba, bb, bc, i, cs, bd, ct, be, cu, cv, g, H, bf, bg, bh int32
	var cw, cx, bi, bj, ag, bk, bl, bm, x, cy, cz, cA, cB, y, s, bn int32
	var cC, cD, I, bo, bp, bq, br, ah, bs, cE, bt, bu, ai, aj, l, bv int32
	var bw, z, bx, by, d, e, bz, n, k, bA, bB, J, bC, bD, K, bE int32
	var bF, A, L, cF, cG, cH, N, bG, bH, O, bI, bJ, bK, B int32
	var cI, bL int64
	_, _, _ = bS, b1, cH
	bM = m.G0
	b = bM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ak = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	cI = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cI
	if l3 == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto p
	}
	al = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto q
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 81844
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 30144
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, D+122397, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bK = m.G1
	Fn11698(m, bK+81830, 1019, bK+1643)
	a = m.M
	B = 0
f:
	m.G0 = b + 80
	return B
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 81844
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 30144
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, L+122397, b+32)
	a = m.M
	goto d
I:
	A = o + 2
	goto c
J:
	A = o + 3
	goto c
g:
	av = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[276])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[277])))
	if aw < 1 {
		goto r
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if b0 != 20 {
		goto r
	}
	ax = m.G1
	ay = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[277]))) = ay
	q = *(*int32)(unsafe.Add(a, uint32(ax+974084+ay<<2)+2564))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(q))) = bL
	b1 = m.Env.PyObject_Init(m, q, E)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	c = q
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
M:
	aG = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[268])))
	aa = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[278])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b3, aa, b4)
	a = m.M
	if t == 0 {
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		h = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aH + 1
	h = t
s:
	b8 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[279])))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aL == 0 {
		goto O
	}
	ca = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, h, aK)
	a = m.M
	j = ca
P:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto Q
	}
	if 1073741823 < F {
		goto t
	}
	aM = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cd = m.G43
	if cc == cd {
		goto R
	}
	r = 0
	aR = b + 60
	u = j
	aS = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ce
	aT = 0
	f = Fn11686(m, u, aR, aS, aT)
	a = m.M
	if r == aT {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if f != 0 {
		goto T
	}
	d = c
	e = 1024
a:
	bz = m.G1
	Fn11698(m, bz+81830, e, bz+1643)
	a = m.M
	n = d
	k = 0
h:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto v
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		B = k
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		B = k
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		B = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	B = k
	goto f
w:
	aq = (2 - l2) & 3
	if aq == 0 {
		X = l2
		goto U
	}
	V = l2
	W = b + 72 + l2<<2
	ar = aq
V:
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if bV == 0 {
		A = V
		goto c
	}
	as = V + 1
	at = ar + -1
	if at != 0 {
		V = as
		W = W + 4
		ar = at
		goto V
	}
	X = as
U:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = X
	p = b + 72 + X<<2
W:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	if bW == 0 {
		A = o
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bX != 0 {
		goto X
	}
	A = o + 1
	goto c
F:
	U = 0
	bT = m.G1
	bU = Fn11866(m, l3, al, b+56, U, b+72, l2, C, bT+81844, U)
	a = m.M
	if bU < U {
		goto d
	}
	goto w
p:
	if l2 != 2 {
		goto H
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto g
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = 0
	bO = m.G1
	bP = Fn11866(m, l3, al, b+56, R, b+72, l2, C, bO+81844, R)
	a = m.M
	if bP < R {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto w
G:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto q
X:
	bY = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bY == 0 {
		goto I
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bZ == 0 {
		goto J
	}
	au = o + 4
	if au != 2 {
		o = au
		p = p + 16
		goto W
	}
	goto g
r:
	b2 = *(*int32)(unsafe.Add(a, uint32(E)+152))
	az = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, E, 0)
	a = m.M
	if az != 0 {
		c = az
		goto K
	}
	aA = 1019
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		d = aB
		e = aA
		goto a
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	d = aD
	e = aA
	goto a
N:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto x
	}
	b5 = m.G11
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aI, b6)
	a = m.M
	if b7 != 0 {
		goto ac
	}
	d = c
	e = 1024
	goto a
x:
	aJ = Fn11701(m, aa)
	a = m.M
	if aJ != 0 {
		h = aJ
		goto s
	}
	d = c
	e = 1024
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
O:
	cb = m.Env.PyObject_GetAttr(m, h, aK)
	a = m.M
	j = cb
	goto P
l:
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		n = c
		k = z
		goto h
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		n = c
		k = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = c
	k = z
	goto h
ad:
	bw = m.G1
	Fn11698(m, bw+81830, 1038, bw+1643)
	a = m.M
	z = 0
	goto l
b:
	bv = m.G1
	Fn11698(m, bv+81830, l, bv+1643)
	a = m.M
	n = c
	k = 0
	goto h
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	l = aj
	goto b
n:
	cs = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[269])))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if be == 0 {
		goto ae
	}
	cu = m.T0[be].(func(*base.Module, int32, int32) int32)(m, i, bd)
	a = m.M
	g = cu
af:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if g == 0 {
		goto ag
	}
	if 1073741823 < H {
		goto y
	}
	bf = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bg + 1
ah:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	bi = m.Env.PyObject_VectorcallMethod(m, cx, b+56, int32(-2147483647), bh)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto o
	}
	ag = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		bl = ag
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk
ai:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if bi != 0 {
		goto aj
	}
	d = c
	e = 1026
	goto a
Q:
	if F <= 1073741823 {
		goto ak
	}
	l = 1024
	goto b
R:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
al:
	aO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aO + 1
am:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	r = ac
	aR = b + 56
	u = ab
	aS = 2
	goto S
T:
	cf = m.G31
	if f == cf {
		goto A
	}
	cg = m.G30
	if f == cg {
		goto A
	}
	ch = m.G5
	if f != ch {
		goto an
	}
A:
	ci = m.G31
	aZ = base.B2i32(f == ci)
ao:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if aZ != 0 {
		goto ap
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ck
	G = 1025
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	v = Fn11686(m, cm, b+60, -2147483647, ad)
	a = m.M
	if v == ad {
		d = c
		e = G
		goto a
	}
	ae = 0
	Fn11732(m, v, ae, ae, ae)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		d = c
		e = G
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		d = c
		e = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = c
	e = G
	goto a
aq:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a8 <= 1073741823 {
		goto ar
	}
	l = 1024
	goto b
an:
	aY = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aY < 0 {
		goto aq
	}
	aZ = aY
	goto ao
ap:
	a4 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[268])))
	af = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[282])))
	co = *(*int32)(unsafe.Add(a, uint32(af)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cn, af, co)
	a = m.M
	if w == 0 {
		goto as
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		i = w
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a5 + 1
	i = w
	goto n
as:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto C
	}
	cp = m.G11
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_GivenExceptionMatches(m, a6, cq)
	a = m.M
	if cr != 0 {
		goto at
	}
	d = c
	e = 1026
	goto a
C:
	a7 = Fn11701(m, af)
	a = m.M
	if a7 != 0 {
		i = a7
		goto n
	}
	d = c
	e = 1026
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ar:
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	ba = 1024
	if a9 == 0 {
		ai = f
		aj = ba
		goto m
	}
	l = ba
	goto b
ak:
	bb = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	bc = 1024
	if bb != 0 {
		l = bc
		goto b
	}
	ai = h
	aj = bc
	goto m
ae:
	cv = m.Env.PyObject_GetAttr(m, i, bd)
	a = m.M
	g = cv
	goto af
ag:
	if H <= 1073741823 {
		goto au
	}
	l = 1026
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi
	x = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[283])))
	cz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[284])))
	cA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[268])))
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[285])))
	y = Fn11687(m, x+849620, 0, cy, c, cz, cA, cB)
	a = m.M
	if y == 0 {
		d = c
		e = 1028
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bn + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	I = m.Env.PyObject_VectorcallMethod(m, cD, b+56, int32(-2147483646), int32(0))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if I == 0 {
		goto ad
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		goto E
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bs {
		z = ah
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bs + 1
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = cE
	goto l
au:
	bt = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	bu = 1026
	if bt != 0 {
		l = bu
		goto b
	}
	ai = i
	aj = bu
	goto m
}
func Fn12208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bP, b, bQ, ac, ad, at, bR, bS, s, K, bT, bU, bV, L, au int32
	var d, f, bW, ae, av, bX, bY, aw, bZ, b0, ax, b1, ay, b2, N, b3 int32
	var b4, b5, az, aA, b6, t, aB, b7, af, b8, A, aC, aD, b9, ca, cb int32
	var aE, k, cc, aF, cd, aG, ce, cf, w, aH, aI, aJ, aK, aL, aM, cg int32
	var aN, ch, aO, ci, cj, x, ag, O, aP, aQ, ck, cl, aR, cm, aS, cn int32
	var co, y, ah, cp, aT, P, ai, cq, cr, cs, aU, aV, ct, cu, aj, aW int32
	var aX, aY, ak, al, aZ, a0, a1, c, am, cv, a2, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, Q, a3, u, cH, cI, l, a4, a5, a6, R int32
	var a7, cJ, cK, an, a8, a9, g, cL, cM, h, cN, ba, cO, bb, cP, cQ int32
	var n, cR, bc, cS, bd, cT, cU, e, be, bf, bg, bh, ao, cV, bi, bj int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, S, c7, ap, T, bk int32
	var i, c8, c9, da, j, bl, aq, db, dc, dd, bm, de, df, bn, bo, bp int32
	var bq, br, U, bs, bt, bu, bv, V, W, X, bw, bx, by, ar, B, z int32
	var v, C, D, E, bz, bA, bB, bC, F, G, H, I, bD, bE, Y, Z int32
	var aa, bF, o, p, q, bG, bH, bI, bJ, bK, bL, r, ab, bM, bN, bO int32
	var J int32
	var dg int64
	_, _ = bV, b5
	as = 0
	bP = m.G0
	b = bP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bQ = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	if l3 == as {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto a
	}
	if ac == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 122975
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, N+122397, b)
	a = m.M
a:
	bO = m.G1
	Fn12095(m, bO+104627, 76, bO+798)
	a = m.M
	J = 0
d:
	m.G0 = b + 96
	return J
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		J = r
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bM {
		J = r
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bN
	if bN != 0 {
		J = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	J = r
	goto d
c:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto r
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if q == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bI {
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	if bJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if o == 0 {
		r = p
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bK {
		r = p
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	if bL != 0 {
		r = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = p
	goto b
e:
	bF = m.G1
	Fn12095(m, bF+104627, Z, bF+798)
	a = m.M
	o = Y
	p = 0
	q = aa
	goto c
j:
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		Y = G
		Z = H
		aa = I
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		Y = G
		Z = H
		aa = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	Y = G
	Z = H
	aa = I
	goto e
f:
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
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
	if B == 0 {
		Y = C
		Z = D
		aa = E
		goto e
	}
	F = B
	G = C
	H = D
	I = E
	goto j
t:
	ar = 0
	B = ar
	z = t
	v = bx
	C = ar
	D = by
	E = ar
	goto f
u:
	bx = 0
	by = 78
	goto t
g:
	bw = m.G1
	Fn12095(m, bw+104627, W, bw+798)
	a = m.M
	o = V
	p = 0
	q = X
	goto c
h:
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[293])))
	h = m.Env.PyUnicode_Join(m, cM, f)
	a = m.M
	if h != 0 {
		goto N
	}
	V = 0
	W = 81
	X = g
	goto g
l:
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[300])))
	l = m.Env.PyUnicode_Concat(m, cI, u)
	a = m.M
	if l != 0 {
		goto O
	}
	F = u
	G = 0
	H = 80
	I = c
	goto j
P:
	a3 = m.G1
	Fn12095(m, a3+104627, 77, a3+798)
	a = m.M
	r = 0
	goto b
v:
	if t != 0 {
		goto Q
	}
	aY = 78
R:
	ak = 0
	al = aY
w:
	V = ak
	W = al
	X = 0
	goto g
S:
	b6 = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	t = b6
	goto v
T:
	if s == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
m:
	f = m.Env.PyList_New(m, int32(1))
	a = m.M
	if f == 0 {
		goto P
	}
	bW = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[288])))
	av = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < av {
		aw = ae
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = av + 1
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[288])))
	aw = bY
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aw
	b0 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[289])))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if ay == 0 {
		goto S
	}
	b2 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	t = b2
	goto v
p:
	if l2 != 1 {
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	d = L
	goto m
q:
	bR = m.G1
	bS = Fn12189(m, l3, l1+l2<<2, b+64, b+60, l2, ac, bR+106022)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bS < 0 {
		goto T
	}
	if l2 != 0 {
		d = s
		goto m
	}
	if s != 0 {
		d = s
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 122975
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, K+122397, b+32)
	a = m.M
	goto a
L:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto q
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = m.G17
	if am != cv {
		goto X
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		u = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
	u = c
	goto l
Y:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		c = aZ
		goto n
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	c = a1
	goto n
Q:
	aB = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[290])))
	af = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[291])))
	b8 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b7, af, b8)
	a = m.M
	if A == 0 {
		goto Z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		k = A
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
	k = A
x:
	cc = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[292])))
	cd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aG == 0 {
		goto aa
	}
	ce = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, k, aF)
	a = m.M
	w = ce
ab:
	if w != 0 {
		goto ac
	}
	bx = k
	by = 78
	goto t
Z:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ad
	}
	b9 = m.G11
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aD, ca)
	a = m.M
	if cb == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aE = Fn12098(m, af)
	a = m.M
	if aE == 0 {
		goto u
	}
	k = aE
	goto x
aa:
	cf = m.Env.PyObject_GetAttr(m, k, aF)
	a = m.M
	w = cf
	goto ab
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if t != w {
		g = 0
		goto h
	}
	cg = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[301])))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aO == 0 {
		goto ae
	}
	ci = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, d, aN)
	a = m.M
	x = ci
af:
	ag = 79
	O = 0
	if x == O {
		ak = O
		al = ag
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	ck = m.G5
	if x == ck {
		goto Y
	}
	cl = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[301])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aS == 0 {
		goto ag
	}
	cn = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, d, aR)
	a = m.M
	y = cn
ah:
	if y == 0 {
		ak = O
		al = ag
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ah = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	aT = b + 68
	P = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[303])))
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[304])))
	if ai != cq {
		goto ai
	}
	aU = 24
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(P+aU)))
	if aV == 0 {
		goto C
	}
	ct = m.T0[aV].(func(*base.Module, int32, int32, int32, int32) int32)(m, P, aT, -2147483646, 0)
	a = m.M
	aj = ct
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if aj != 0 {
		c = aj
		goto n
	}
	aY = ag
	goto R
ae:
	cj = m.Env.PyObject_GetAttr(m, d, aN)
	a = m.M
	x = cj
	goto af
ag:
	co = m.Env.PyObject_GetAttr(m, d, aR)
	a = m.M
	y = co
	goto ah
C:
	cu = m.Env.PyObject_VectorcallDict(m, P, aT, int32(-2147483646), int32(0))
	a = m.M
	aj = cu
	goto ak
ai:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+85)))
	if cr&8 == 0 {
		goto C
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	aU = cs
	goto aj
X:
	cw = m.G36
	if am != cw {
		goto al
	}
	cx = m.G36
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+44))
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Q = cz
E:
	if Q != 0 {
		u = Q
		goto l
	}
	V = O
	W = 80
	X = c
	goto g
al:
	cA = m.G35
	if am == cA {
		cB = m.G35
		cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
		cD = m.T0[cC].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		Q = cD
		goto E
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[295])))
	cG = m.Env.PyObject_Format(m, c, cF)
	a = m.M
	Q = cG
	goto E
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a6 <= R {
		goto G
	}
	if R <= a6>>1 {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a7 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(cJ+R<<2))) = l
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		g = c
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		g = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = c
	goto h
G:
	cK = m.Env.PyList_Append(m, f, l)
	a = m.M
	if cK != -1 {
		goto an
	}
	an = 0
	B = an
	z = l
	v = an
	C = an
	D = 80
	E = c
	goto f
N:
	cN = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[289])))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bb == 0 {
		goto ao
	}
	cP = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	n = cP
ap:
	if n != 0 {
		goto aq
	}
	V = h
	W = 82
	X = g
	goto g
ao:
	cQ = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	n = cQ
	goto ap
aq:
	cR = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[294])))
	cS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bd == 0 {
		goto ar
	}
	cT = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, n, bc)
	a = m.M
	e = cT
as:
	be = 82
	bf = 0
	if e != 0 {
		goto at
	}
	B = 0
	z = n
	v = bf
	C = h
	D = be
	E = g
	goto f
ar:
	cU = m.Env.PyObject_GetAttr(m, n, bc)
	a = m.M
	e = cU
	goto as
at:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cV = m.G17
	if ao != cV {
		goto au
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if bi <= 1073741823 {
		goto av
	}
	i = e
o:
	c8 = m.G5
	if h != c8 {
		j = h
		goto aw
	}
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[296])))
	j = da
aw:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bl + 1
ax:
	aq = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	bm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	de = *(*int32)(unsafe.Add(a, uint32(i)+8))
	df = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bn = 25
	bo = 31
	bp = 2
	bq = 7
	br = *(*int32)(unsafe.Add(a, uint32(i)+16))
	U = Fn12196(m, b+64, 5, de+df+12, bm<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bm)>>(uint(bp)%32))&bq|(br<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(br)>>(uint(bp)%32))&bq))
	a = m.M
	if U == 0 {
		B = j
		z = i
		v = bf
		C = h
		D = be
		E = g
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		o = h
		p = U
		q = g
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		o = h
		p = U
		q = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = h
	p = U
	q = g
	goto c
J:
	if 1073741823 < ap {
		i = T
		goto o
	}
	bk = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		i = T
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = T
	goto o
au:
	cW = m.G36
	if ao != cW {
		goto ay
	}
	cX = m.G36
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+44))
	cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	S = cZ
K:
	if S != 0 {
		goto az
	}
	F = e
	G = h
	H = 82
	I = g
	goto j
av:
	bj = bi + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	ap = bj
	T = e
	goto J
ay:
	c0 = m.G35
	if ao == c0 {
		c1 = m.G35
		c2 = *(*int32)(unsafe.Add(a, uint32(c1)+44))
		c3 = m.T0[c2].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		S = c3
		goto K
	}
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[295])))
	c6 = m.Env.PyObject_Format(m, e, c5)
	a = m.M
	S = c6
	goto K
az:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = c7
	T = S
	goto J
}
func Fn12682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cA = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[306])))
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
	bV = Fn12564(m, l3, l1+l2<<2, b+80, 0, b+64, ar, O, bU+39726, as)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 39726
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 30144
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, I+122397, b+32)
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
	Fn12445(m, bS+39627, 883, bS+854)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[307])))
	aa = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[308])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[309])))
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
	Fn12445(m, bx+39627, bu, bx+854)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 39726
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 30144
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, B+122397, b)
	a = m.M
	goto d
v:
	bt = m.G1
	Fn12445(m, bt+39627, br, bt+854)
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
	Fn12445(m, bq+39627, 884, bq+854)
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
	aD = Fn12448(m, aa)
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
	c = Fn12434(m, w, aN, aO, ad)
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
	cg = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[307])))
	ae = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[310])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[311])))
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
	i = Fn12434(m, y, a4, a5, a6)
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
	bc = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[312])))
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
	aW = Fn12448(m, ae)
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
	Fn12445(m, bo+39627, 885, bo+854)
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
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[313])))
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
func Fn13027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c5 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[315])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 41757
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 30144
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, K+122397, b)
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
	Fn12988(m, bU+41748, 40, bU+779)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 41757
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 30144
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, V+122397, b+32)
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
	aj = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[316])))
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
	Fn12981(m, C)
	a = m.M
	Fn12981(m, E)
	a = m.M
	Fn12981(m, D)
	a = m.M
	bB = m.G1
	Fn12988(m, bB+41748, F, bB+779)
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
	b2 = Fn13028(m, l3, aB, b+64, b+80, l2, J, b1+41757)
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
	bX = Fn13028(m, l3, aB, b+64, b+80, l2, J, bW+41757)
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
	cd = Fn13029(m, aj, A)
	a = m.M
	e = cd
	goto q
ai:
	q = Fn13030(m, e, k)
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
	ak = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[317])))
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
	cl = Fn13029(m, ak, L)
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
	al = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[318])))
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
	ct = Fn13029(m, al, z)
	a = m.M
	l = ct
	goto w
ao:
	c = Fn13030(m, q, l)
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
	f = Fn13031(m, A, c)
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
	g = Fn13031(m, z, c)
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
	an = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[319])))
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
	cB = Fn13029(m, an, f)
	a = m.M
	d = cB
	goto B
as:
	cE = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[320])))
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
	cJ = Fn13029(m, ao, g)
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
	o = Fn13031(m, d, n)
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
	h = Fn13031(m, A, c)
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
	aq = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[321])))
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
	cR = Fn13029(m, aq, h)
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
	j = Fn13031(m, z, c)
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
	B = Fn13030(m, i, p)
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
	ar = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[322])))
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
	cZ = Fn13029(m, ar, j)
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
func Fn13144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	cT = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[325])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	bU = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto H
	}
	ah = o + 6181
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
	bX = m.Env.PyErr_Format(m, bW, o+122397, b)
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
	Fn13086(m, bJ+100527, 39, bJ+1308)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30144
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, C+122397, b+32)
	a = m.M
	goto g
b:
	bY = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[327])))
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
	Fn13086(m, bo+100527, f, bo+1308)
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
	bO = Fn13133(m, l3, l1+l2<<2, b+64, h, b+96, l2, J, bN+102489, 1)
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
	s = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[326])))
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
	u = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[326])))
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
	ah = o + 7131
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
	ap = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[328])))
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
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[329])))
	au = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[330])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[331])))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[332])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[333])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[334])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[333])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[334])))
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
	be = cu + 76398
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
	aU = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[326])))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cB)+64))
	if aV == 0 {
		goto aA
	}
	cC = m.G1
	cD = m.Env.Py_EnterRecursiveCall(m, cC+19140)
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
	w = Fn13089(m, cz, b+68, -2147483647)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[335])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[336])))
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
	be = cE + 55227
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
