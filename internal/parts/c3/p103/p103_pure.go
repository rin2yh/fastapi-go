//go:build !arm64 && !amd64

package p103

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p102"
	"unsafe"
)

func Fn297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G18
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, t, bK, V, W, ag, X, ah, Y, bL, bM, ai, bN, aj, bO int32
	var ak, u, al, bP, v, am, w, an, bQ, ao, bR, ap, x, aq, bS, ar int32
	var bT, as, y, bU, Z, bV, aa, at, ab, au, bW, av, bX, bY, bZ, z int32
	var aw, b0, ax, b1, b2, b3, ay, b4, az, aA, A, b5, b6, b7, B, C int32
	var D, E, aB, b8, f, b9, ac, ca, p, aC, aD, cb, cc, cd, aE, c int32
	var ce, aF, cf, aG, cg, ch, g, aH, aI, ci, aJ, cj, aK, ck, cl, d int32
	var aL, aM, cm, cn, ad, ae, aN, aO, aP, aQ, h, e, aR, aS, co, l int32
	var aT, q, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, cp, cq, F, a4 int32
	var a5, a6, a7, a8, G, r, a9, ba, i, k, j, o, bb, bc, bd, be int32
	var bf, bg, bh, bi, n, H, bj, bk, I, bl, bm, J, bn, bo, K, bp int32
	var bq, L, br, bs, N, bt, bu, bv, O, cr, cs, ct, P, bw, bx, Q int32
	var by, bz, R, bA, bB, S, bC, bD, T, bE, bF, U, bG, bH, bI, s int32
	var af, cu, cv, cw int64
	_, _ = b7, ct
	bJ = m.G0
	b = bJ - 128
	m.G0 = b
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	t = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	cu = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	if l3 == 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto e
	}
	if V == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 60429
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21920
	b5 = m.G12
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, A+104287, b)
	a = m.M
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	bI = m.G1
	Fn269(m, bI+60402, 574, bI+2151)
	a = m.M
	s = 0
c:
	m.G0 = b + 128
	return s
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if P == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bx
	if bx != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 60429
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 21920
	cr = m.G12
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, O+104287, b+32)
	a = m.M
	goto e
d:
	aB = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b9 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[5])))
	ac = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[6])))
	ca = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, b9, ac, ca)
	a = m.M
	if p == 0 {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		c = p
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aC + 1
	c = p
x:
	ce = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[7])))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aG == 0 {
		goto K
	}
	cg = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, f, aF)
	a = m.M
	g = cg
L:
	aH = 590
	if g != 0 {
		goto M
	}
	aI = 0
	i = aI
	k = c
	j = aI
	o = aH
a:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto y
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if j == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	bh = m.G1
	Fn269(m, bh+60402, o, bh+2151)
	a = m.M
z:
	n = 0
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto n
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto r
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto r
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		s = n
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		s = n
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		s = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	s = n
	goto c
t:
	if l2 != 2 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < at {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = at + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	bW = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < av {
		goto P
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = av + 1
P:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[4])))
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aw + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	b0 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ax {
		goto R
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = ax + 1
R:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	b3 = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ay {
		goto S
	}
	b4 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b4))) = ay + 1
S:
	az = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = m.G5
	B = z
	C = aA
	D = aA
	E = az
	goto d
u:
	Y = 0
	bL = m.G1
	bM = Fn401(m, l3, l1+l2<<2, b+96, Y, b+64, l2, V, bL+60429, Y)
	a = m.M
	if bM < Y {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai != 0 {
		u = ai
		goto T
	}
	bN = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aj {
		goto U
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aj + 1
U:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	u = ak
T:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al != 0 {
		w = al
		goto V
	}
	bP = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[4])))
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	w = v
V:
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if an != 0 {
		x = an
		goto X
	}
	bQ = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ao {
		goto Y
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = ao + 1
Y:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	x = ap
X:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aq != 0 {
		y = aq
		goto Z
	}
	bS = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ar {
		goto aa
	}
	bT = m.G10
	*(*int32)(unsafe.Add(a, uint32(bT))) = ar + 1
aa:
	as = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	y = as
Z:
	if 1 < uint32(l2) {
		B = w
		C = u
		D = x
		E = y
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bU == 0 {
		bv = l2
		goto w
	}
	Z = l2 + 1
	if Z == 2 {
		B = w
		C = u
		D = x
		E = y
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+64+Z<<2)))
	if bV == 0 {
		bv = Z
		goto w
	}
	B = w
	C = u
	D = x
	E = y
	goto d
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	goto u
H:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ag {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ag + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto v
A:
	bi = m.G1
	Fn269(m, bi+60402, 584, bi+2151)
	a = m.M
	goto z
J:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ad
	}
	cb = m.G16
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aD, cc)
	a = m.M
	if cd == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aE = Fn272(m, ac)
	a = m.M
	if aE == 0 {
		goto A
	}
	c = aE
	goto x
K:
	ch = m.Env.PyObject_GetAttr(m, f, aF)
	a = m.M
	g = ch
	goto L
M:
	ci = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[8])))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aK == 0 {
		goto ae
	}
	ck = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, g, aJ)
	a = m.M
	d = ck
af:
	if d != 0 {
		goto ag
	}
	i = 0
	k = c
	j = g
	o = aH
	goto a
ae:
	cl = m.Env.PyObject_GetAttr(m, g, aJ)
	a = m.M
	d = cl
	goto af
ag:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = m.G21
	if cm == cn {
		goto ah
	}
	h = c
	e = 0
	aR = b + 96 | 4
	aS = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	co = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[9])))
	if l == 0 {
		goto aj
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aT + 1
ak:
	q = m.Env.PyObject_Vectorcall(m, h, aR, aS, l)
	a = m.M
	if e == 0 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto s
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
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
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if q != 0 {
		goto al
	}
	a2 = m.G1
	Fn269(m, a2+60402, 584, a2+2151)
	a = m.M
	goto z
ah:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aN + 1
am:
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
an:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto F
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	h = ad
	e = ae
	aR = b + 96
	aS = 2
	goto ai
aj:
	G = 584
	r = 0
	if e == r {
		i = d
		k = h
		j = r
		o = G
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		i = d
		k = h
		j = r
		o = G
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		i = d
		k = h
		j = r
		o = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = d
	k = h
	j = r
	o = G
	goto a
al:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a3 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	F = m.Env.PyObject_VectorcallMethod(m, cq, b+96, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if F != 0 {
		goto ap
	}
	a6 = m.G1
	Fn269(m, a6+60402, 592, a6+2151)
	a = m.M
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		n = F
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		n = F
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = F
	goto m
}
func Fn480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, b9, b, ay, az, Z, aa, aA, ab, aB, ac, aC, ad, ca, cb, aD int32
	var cc, aE, cd, aF, ae, aG, G, aH, af, ce, H, cf, cg, ch, I, aI int32
	var aJ, J, aK, aL, K, aM, ag, ah, ai, aN, ci, aO, cj, aP, aj, L int32
	var aQ, h, i, ck, aR, p, cl, aS, cm, v, cn, aT, aU, aV, co, cp int32
	var cq, N, aW, aX, O, aY, aZ, a0, cr, c, ak, a1, a2, q, a3, a4 int32
	var cs, ct, n, a5, a6, a7, a8, a9, ba, al, cu, bb, bc, bd, cv, am int32
	var cw, A, be, bf, cx, cy, cz, cA, cB, bg, bh, bi, an, bj, bk, k int32
	var cC, cD, ao, ap, bl, bm, bn, bo, bp, o, r, bq, cE, s, br, d int32
	var bs, bt, bu, bv, bw, bx, cF, cG, by, cH, bz, cI, cJ, l, cK, j int32
	var bA, bB, cL, bC, bD, bE, bF, bG, cM, cN, bH, cO, bI, bJ, bK, bL int32
	var bM, aq, ar, as, at, bN, au, av, bO, aw, ax, bP, bQ, bR, bS, bT int32
	var bU, bV, w, x, y, z, P, Q, R, S, bW, bX, e, f, g, bY int32
	var T, U, V, B, C, D, bZ, b0, t, u, b1, b2, W, b3, b4, X int32
	var b5, b6, Y, b7, b8, E int32
	var cP, cQ int64
	_, _, _ = ch, cn, cq
	F = 0
	b9 = m.G0
	b = b9 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ay = m.G1
	cP = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == F {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto f
	}
	if Z == 0 {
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
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 73096
	cn = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto N
	}
	aT = v + 5130
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 1 {
		goto P
	}
	aU = 3
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	if l2 < 1 {
		goto R
	}
	aV = v + 21920
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	co = m.G12
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, v+104287, b)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	a0 = m.G1
	Fn269(m, a0+73019, 682, a0+2151)
	a = m.M
	E = 0
d:
	m.G0 = b + 96
	return E
s:
	ak = 684
	if c != 0 {
		goto T
	}
	a1 = 0
	e = a1
	f = a1
	g = ak
a:
	bY = m.G1
	Fn269(m, bY+73019, g, bY+2151)
	a = m.M
	T = e
	U = f
	V = 0
t:
	if U == 0 {
		t = T
		u = V
		goto i
	}
	B = T
	C = U
	D = V
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		t = B
		u = D
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		t = B
		u = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = B
	u = D
i:
	if t == 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto j
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if W == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b6
	if b6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		E = u
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b7 {
		E = u
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b8
	if b8 != 0 {
		E = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	E = u
	goto d
U:
	cr = m.Env.PyObject_GetAttr(m, p, aR)
	a = m.M
	c = cr
	goto s
e:
	ck = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[13])))
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aS == 0 {
		goto U
	}
	cm = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, p, aR)
	a = m.M
	c = cm
	goto s
o:
	switch l2 + -1 {
	case 0:
		ag = 0
		ah = F
		goto v
	case 1:
		aL = F
		goto w
	case 2:
		goto V
	default:
		goto M
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
p:
	ad = 0
	ca = m.G1
	cb = Fn401(m, l3, l1+l2<<2, b+80, ad, b+64, l2, Z, ca+73096, ad)
	a = m.M
	if cb < ad {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD != 0 {
		ae = aD
		goto W
	}
	cc = m.G9
	aE = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aE {
		goto X
	}
	cd = m.G9
	*(*int32)(unsafe.Add(a, uint32(cd))) = aE + 1
X:
	aF = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	ae = aF
W:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG != 0 {
		af = aG
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aH {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aH + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	af = G
Y:
	if l2 != 0 {
		h = ae
		i = af
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ce != 0 {
		h = ae
		i = af
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 73096
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 104833
	cf = m.G12
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, H+104287, b+32)
	a = m.M
	goto f
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	goto p
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	goto q
L:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	goto r
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aN {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aN + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	if ag != 0 {
		aj = ag
		goto ae
	}
	ci = m.G9
	aO = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aO {
		goto af
	}
	cj = m.G9
	*(*int32)(unsafe.Add(a, uint32(cj))) = aO + 1
af:
	aP = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aj = aP
ae:
	if ah != 0 {
		h = aj
		i = ah
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	h = aj
	i = L
	goto e
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aM + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	ag = K
	ah = aL
	goto v
V:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aK + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	aL = J
	goto w
N:
	aT = v + 5883
	goto O
P:
	aU = 1
	goto Q
R:
	aV = v + 104833
	goto S
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
aj:
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q == 0 {
		goto ak
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a3 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a4 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	n = m.Env.PyObject_VectorcallMethod(m, ct, b+80, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto z
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	al = 0
	if n != 0 {
		goto an
	}
	e = al
	f = 0
	g = ak
	goto a
A:
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bW {
		e = P
		f = Q
		g = S
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bX
	if bX != 0 {
		e = P
		f = Q
		g = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	e = P
	f = Q
	g = S
	goto a
b:
	if y == 0 {
		e = w
		f = x
		g = z
		goto a
	}
	P = w
	Q = x
	R = y
	S = z
	goto A
B:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	w = bR
	x = bT
	y = bU
	z = bV
	goto b
C:
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bP
	bQ = 0
	if bP != 0 {
		w = bQ
		x = av
		y = aw
		z = ax
		goto b
	}
	bR = bQ
	bS = au
	bT = av
	bU = aw
	bV = ax
	goto B
D:
	bN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bN <= 1073741823 {
		au = aq
		av = ar
		bO = bN
		aw = as
		ax = at
		goto C
	}
	w = 0
	x = ar
	y = as
	z = at
	goto b
m:
	cC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cD = m.G21
	if cC == cD {
		goto ao
	}
	bp = b + 80 | 4
	o = 0
	r = k
	bq = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	cE = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[15])))
	if s == 0 {
		goto aq
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = br + 1
ar:
	d = m.Env.PyObject_Vectorcall(m, r, bp, bq, s)
	a = m.M
	if o == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	cF = m.G5
	if d != 0 {
		goto as
	}
	e = 0
	f = cF
	g = 687
	goto a
ak:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		e = bh
		f = bh
		g = ak
		goto a
	}
	an = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an == 0 {
		goto at
	}
	bj = 0
	au = c
	av = bj
	bO = an
	aw = bj
	ax = 684
	goto C
an:
	cu = m.G5
	if n == cu {
		goto au
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if bc <= 1073741823 {
		goto av
	}
	T = bb
	U = n
	V = n
	goto t
au:
	bd = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[5])))
	am = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[16])))
	cw = *(*int32)(unsafe.Add(a, uint32(am)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cv, am, cw)
	a = m.M
	if A == 0 {
		goto aw
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		k = A
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = be + 1
	k = A
	goto m
av:
	*(*int32)(unsafe.Add(a, uint32(n))) = bc + 1
	T = bb
	U = n
	V = n
	goto t
aw:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto G
	}
	cx = m.G16
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.G5
	cA = m.Env.PyErr_GivenExceptionMatches(m, bf, cy)
	a = m.M
	if cA != 0 {
		goto ax
	}
	e = al
	f = cz
	g = 687
	goto a
G:
	cB = m.G5
	bg = Fn272(m, am)
	a = m.M
	if bg != 0 {
		k = bg
		goto m
	}
	e = al
	f = cB
	g = 687
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
at:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bk = 0
	aq = c
	ar = bk
	as = bk
	at = 684
	goto D
ao:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bl + 1
ay:
	bm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bm {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bm + 1
az:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto H
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bp = b + 80
	o = ap
	r = ao
	bq = 2
	goto ap
aq:
	bL = m.G5
	bM = 687
	if o != 0 {
		aq = o
		ar = bL
		as = r
		at = bM
		goto D
	}
	P = 0
	Q = bL
	R = r
	S = bM
	goto A
as:
	cG = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[13])))
	cH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if bz == 0 {
		goto aA
	}
	cI = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, p, by)
	a = m.M
	l = cI
aB:
	cK = m.G5
	if l != 0 {
		goto aC
	}
	e = d
	f = cK
	g = 688
	goto a
aA:
	cJ = m.Env.PyObject_GetAttr(m, p, by)
	a = m.M
	l = cJ
	goto aB
aC:
	j = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if j == 0 {
		goto I
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bA + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bB + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = i
	cL = m.Env.PyObject_SetItem(m, l, j, d)
	a = m.M
	if cL < 0 {
		goto I
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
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
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = m.G5
	if bG <= 1073741823 {
		goto aF
	}
	B = d
	C = cM
	D = d
	goto u
I:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	cO = m.G5
	if bH <= 1073741823 {
		goto aG
	}
	w = d
	x = cO
	y = j
	z = 688
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(d))) = bG + 1
	cN = m.G5
	B = d
	C = cN
	D = d
	goto u
aG:
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	bJ = 688
	bK = m.G5
	if bI != 0 {
		w = d
		x = bK
		y = j
		z = bJ
		goto b
	}
	bR = d
	bS = l
	bT = bK
	bU = j
	bV = bJ
	goto B
}
func Fn2793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bM, b, j, I, o, bN, bO, i, bP, af, bQ, ag, J, ah, bR int32
	var ai, bS, aj, K, ak, bT, al, bU, am, L, an, bV, ao, bW, ap, N int32
	var aq, bX, ar, bY, as, O, at, bZ, au, b0, av, P, aw, b1, ax, b2 int32
	var ay, Q, az, b3, aA, b4, aB, R, aC, b5, aD, b6, aE, b7, c, b8 int32
	var aF, b9, aG, ca, aH, cb, aI, cc, aJ, cd, aK, ce, aL, cf, aM, cg int32
	var d, p, ch, ci, cj, aN, aO, q, aP, aQ, r, aR, aS, s, aT, aU int32
	var t, aV, aW, u, aX, aY, v, aZ, a0, w, a1, a2, x, a3, a4, a5 int32
	var S, T, U, V, W, X, Y, Z, aa, a6, ck, ab, cl, k, a7, a8 int32
	var cm, cn, co, a9, f, cp, cq, ac, ad, ba, bb, bc, bd, e, g, be int32
	var bf, bg, cr, h, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, l, y, bu, bv, z, bw, bx, A, by, bz, B, bA, bB, C, bC int32
	var bD, D, bE, bF, E, bG, bH, F, bI, bJ, G, bK, bL, n int32
	var H, cs, ct, cu, cv, cw int64
	_ = cj
	ae = 0
	bM = m.G0
	b = bM - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	j = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	if l3 == ae {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I <= -1 {
		goto a
	}
	if I == 0 {
		goto v
	}
	if l2 != 0 {
		goto w
	}
	o = 0
	bN = m.G1
	bO = Fn2754(m, l3, l1+l2<<2, b+80, o, b+32, o, I, bN+69881, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bO < o {
		goto D
	}
	if i != 0 {
		J = i
		goto E
	}
	bP = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < af {
		goto F
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = af + 1
F:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	J = ag
E:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ah != 0 {
		K = ah
		goto G
	}
	bR = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ai {
		goto H
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = ai + 1
H:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	K = aj
G:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ak != 0 {
		L = ak
		goto I
	}
	bT = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < al {
		goto J
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = al + 1
J:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	L = am
I:
	an = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if an != 0 {
		N = an
		goto K
	}
	bV = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ao {
		goto L
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = ao + 1
L:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	N = ap
K:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aq != 0 {
		O = aq
		goto M
	}
	bX = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ar {
		goto N
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ar + 1
N:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	O = as
M:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at != 0 {
		P = at
		goto O
	}
	bZ = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < au {
		goto P
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = au + 1
P:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	P = av
O:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw != 0 {
		Q = aw
		goto Q
	}
	b1 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ax {
		goto R
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = ax + 1
R:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	Q = ay
Q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az != 0 {
		R = az
		goto S
	}
	b3 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aA {
		goto T
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = aA + 1
T:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	R = aB
S:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aC != 0 {
		S = J
		T = aC
		U = K
		V = L
		W = N
		X = O
		Y = P
		Z = Q
		aa = R
		goto x
	}
	b5 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aD {
		goto U
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aD + 1
U:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	S = J
	T = aE
	U = K
	V = L
	W = N
	X = O
	Y = P
	Z = Q
	aa = R
x:
	a6 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[22])))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[23])))
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ab, cl)
	a = m.M
	if k == 0 {
		goto V
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		f = k
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a7 + 1
	f = k
y:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cq = m.G21
	if cp == cq {
		goto W
	}
	e = 0
	g = f
	be = b + 80 | 4
	bf = -2147483648
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	bg = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	h = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[25])))
	if h == 0 {
		goto Y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bh + 1
Z:
	bi = m.Env.PyObject_Vectorcall(m, g, be, bf, h)
	a = m.M
	if e == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto A
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if bi == 0 {
		goto b
	}
	l = bi
aa:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if B == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		n = l
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		n = l
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	if bL != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = l
c:
	m.G0 = b + 128
	return n
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	a5 = m.G1
	Fn2648(m, a5+69855, 656, a5+2613)
	a = m.M
	n = 0
	goto c
D:
	if i == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 69881
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21920
	ch = m.G12
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, p+104287, b)
	a = m.M
	goto a
v:
	if l2 != 0 {
		goto w
	}
	b7 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b7)))
	if c < 1073741824 {
		goto ab
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8
ac:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
ad:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
ae:
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
af:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cc
ag:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd
ah:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ce
ai:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
B:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	Y = d
	Z = d
	aa = d
	goto x
aj:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	if 1073741815 < c {
		goto B
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = c + 9
	goto B
ak:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	if c != 1073741817 {
		goto aj
	}
	goto ai
al:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	if c < 1073741818 {
		goto ak
	}
	goto ah
am:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	if c != 1073741819 {
		goto al
	}
	goto ag
an:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI
	if c < 1073741820 {
		goto am
	}
	goto af
ao:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	if c != 1073741821 {
		goto an
	}
	goto ae
ap:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG
	if c < 1073741822 {
		goto ao
	}
	goto ad
ab:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	if c != 1073741823 {
		goto ap
	}
	goto ac
b:
	bt = m.G1
	Fn2648(m, bt+69855, 690, bt+2613)
	a = m.M
	l = 0
	goto aa
V:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aq
	}
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, a8, cn)
	a = m.M
	if co == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	a9 = Fn2664(m, ab)
	a = m.M
	if a9 == 0 {
		goto b
	}
	f = a9
	goto y
W:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ba {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ba + 1
ar:
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bb + 1
as:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	e = ad
	g = ac
	be = b + 80
	bf = 1
	goto X
Y:
	if e == 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto u
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
}
func Fn2796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bM, b, j, I, o, bN, bO, i, bP, af, bQ, ag, J, ah, bR int32
	var ai, bS, aj, K, ak, bT, al, bU, am, L, an, bV, ao, bW, ap, N int32
	var aq, bX, ar, bY, as, O, at, bZ, au, b0, av, P, aw, b1, ax, b2 int32
	var ay, Q, az, b3, aA, b4, aB, R, aC, b5, aD, b6, aE, b7, c, b8 int32
	var aF, b9, aG, ca, aH, cb, aI, cc, aJ, cd, aK, ce, aL, cf, aM, cg int32
	var d, p, ch, ci, cj, aN, aO, q, aP, aQ, r, aR, aS, s, aT, aU int32
	var t, aV, aW, u, aX, aY, v, aZ, a0, w, a1, a2, x, a3, a4, a5 int32
	var S, T, U, V, W, X, Y, Z, aa, a6, ck, ab, cl, k, a7, a8 int32
	var cm, cn, co, a9, f, cp, cq, ac, ad, ba, bb, bc, bd, e, g, be int32
	var bf, bg, cr, h, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, l, y, bu, bv, z, bw, bx, A, by, bz, B, bA, bB, C, bC int32
	var bD, D, bE, bF, E, bG, bH, F, bI, bJ, G, bK, bL, n int32
	var H, cs, ct, cu, cv, cw int64
	_ = cj
	ae = 0
	bM = m.G0
	b = bM - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	j = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	if l3 == ae {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I <= -1 {
		goto a
	}
	if I == 0 {
		goto v
	}
	if l2 != 0 {
		goto w
	}
	o = 0
	bN = m.G1
	bO = Fn2754(m, l3, l1+l2<<2, b+80, o, b+32, o, I, bN+71564, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bO < o {
		goto D
	}
	if i != 0 {
		J = i
		goto E
	}
	bP = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < af {
		goto F
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = af + 1
F:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	J = ag
E:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ah != 0 {
		K = ah
		goto G
	}
	bR = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ai {
		goto H
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = ai + 1
H:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	K = aj
G:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ak != 0 {
		L = ak
		goto I
	}
	bT = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < al {
		goto J
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = al + 1
J:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	L = am
I:
	an = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if an != 0 {
		N = an
		goto K
	}
	bV = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ao {
		goto L
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = ao + 1
L:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	N = ap
K:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aq != 0 {
		O = aq
		goto M
	}
	bX = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ar {
		goto N
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ar + 1
N:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	O = as
M:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at != 0 {
		P = at
		goto O
	}
	bZ = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < au {
		goto P
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = au + 1
P:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	P = av
O:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw != 0 {
		Q = aw
		goto Q
	}
	b1 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ax {
		goto R
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = ax + 1
R:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	Q = ay
Q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az != 0 {
		R = az
		goto S
	}
	b3 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aA {
		goto T
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = aA + 1
T:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	R = aB
S:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aC != 0 {
		S = J
		T = aC
		U = K
		V = L
		W = N
		X = O
		Y = P
		Z = Q
		aa = R
		goto x
	}
	b5 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aD {
		goto U
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aD + 1
U:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	S = J
	T = aE
	U = K
	V = L
	W = N
	X = O
	Y = P
	Z = Q
	aa = R
x:
	a6 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[22])))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[23])))
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ab, cl)
	a = m.M
	if k == 0 {
		goto V
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		f = k
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a7 + 1
	f = k
y:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cq = m.G21
	if cp == cq {
		goto W
	}
	e = 0
	g = f
	be = b + 80 | 4
	bf = -2147483648
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	bg = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	h = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[27])))
	if h == 0 {
		goto Y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bh + 1
Z:
	bi = m.Env.PyObject_Vectorcall(m, g, be, bf, h)
	a = m.M
	if e == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto A
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if bi == 0 {
		goto b
	}
	l = bi
aa:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if B == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		n = l
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		n = l
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	if bL != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = l
c:
	m.G0 = b + 128
	return n
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	a5 = m.G1
	Fn2648(m, a5+71538, 856, a5+2613)
	a = m.M
	n = 0
	goto c
D:
	if i == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 71564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21920
	ch = m.G12
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, p+104287, b)
	a = m.M
	goto a
v:
	if l2 != 0 {
		goto w
	}
	b7 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b7)))
	if c < 1073741824 {
		goto ab
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8
ac:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
ad:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
ae:
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
af:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cc
ag:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd
ah:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ce
ai:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
B:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	Y = d
	Z = d
	aa = d
	goto x
aj:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	if 1073741815 < c {
		goto B
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = c + 9
	goto B
ak:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	if c != 1073741817 {
		goto aj
	}
	goto ai
al:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	if c < 1073741818 {
		goto ak
	}
	goto ah
am:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	if c != 1073741819 {
		goto al
	}
	goto ag
an:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI
	if c < 1073741820 {
		goto am
	}
	goto af
ao:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	if c != 1073741821 {
		goto an
	}
	goto ae
ap:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG
	if c < 1073741822 {
		goto ao
	}
	goto ad
ab:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	if c != 1073741823 {
		goto ap
	}
	goto ac
b:
	bt = m.G1
	Fn2648(m, bt+71538, 891, bt+2613)
	a = m.M
	l = 0
	goto aa
V:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aq
	}
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, a8, cn)
	a = m.M
	if co == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	a9 = Fn2664(m, ab)
	a = m.M
	if a9 == 0 {
		goto b
	}
	f = a9
	goto y
W:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ba {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ba + 1
ar:
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bb + 1
as:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	e = ad
	g = ac
	be = b + 80
	bf = 1
	goto X
Y:
	if e == 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto u
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
}
func Fn4153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, af, bD, x, ag, N, ah, O, ai, bE, bF, P, aj, Q, ak int32
	var y, bG, bH, bI, bJ, bK, al, R, S, am, bL, an, ao, T, q, r int32
	var bM, bN, bO, bP, ap, k, bQ, bR, bS, z, aq, bT, ar, as, A, U int32
	var bU, bV, bW, at, au, bX, bY, f, av, aw, ax, bZ, b0, g, ay, V int32
	var az, aA, aB, l, b1, W, n, b2, aC, X, aD, Y, aE, b3, d, o int32
	var e, b4, aF, b5, aG, b6, b7, c, aH, b8, aI, b9, aJ, ca, cb, s int32
	var cc, cd, B, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, Z, aZ, a0, a1, t, ce, p, i, cf, a2, cg, ch, ci, cj int32
	var ck, aa, a3, a4, ab, cl, a5, ac, a6, cm, cn, ad, co, C, a7, D int32
	var a8, a9, ba, E, bb, bc, bd, be, bf, bg, bh, F, bi, bj, bk, bl int32
	var bm, bn, bo, cp, bp, bq, ae, G, br, bs, j, h, H, bt, bu, I int32
	var bv, bw, u, J, cq, cr, cs, K, bx, by, L, bz, bA, bB, v, w int32
	var ct int64
	_, _ = bI, cs
	bC = m.G0
	b = bC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	ct = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ct
	if l3 == 0 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto v
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto w
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 31413
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 21920
	bG = m.G12
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, y+104287, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	bB = m.G1
	Fn4053(m, bB+31346, 351, bB+1180)
	a = m.M
	v = 0
	w = b
f:
	m.G0 = w + 80
	return v
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = by
	if by != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 31413
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 21920
	cq = m.G12
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, J+104287, b+32)
	a = m.M
	goto d
L:
	u = q + 2
	goto c
M:
	u = q + 3
	goto c
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto N
	}
	bQ = m.G1
	bR = m.G6
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+43478)
	a = m.M
x:
	bs = m.G1
	Fn4053(m, bs+31346, 352, bs+1180)
	a = m.M
	j = 0
	h = b
h:
	H = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if H == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if I == 0 {
		v = j
		w = h
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		v = j
		w = h
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		v = j
		w = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	v = j
	w = h
	goto f
y:
	al = (2 - l2) & 3
	if al == 0 {
		T = l2
		goto O
	}
	R = l2
	S = b + 56 + l2<<2
	am = al
P:
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if bL == 0 {
		u = R
		goto c
	}
	an = R + 1
	ao = am + -1
	if ao != 0 {
		R = an
		S = S + 4
		am = ao
		goto P
	}
	T = an
O:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = T
	r = b + 56 + T<<2
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if bM == 0 {
		u = q
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bN != 0 {
		goto R
	}
	u = q + 1
	goto c
I:
	bJ = m.G1
	bK = Fn4093(m, l3, ag, b+64, b+56, l2, x, bJ+31413)
	a = m.M
	if bK < 0 {
		goto d
	}
	goto y
v:
	if l2 != 2 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto g
w:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	bE = m.G1
	bF = Fn4093(m, l3, ag, b+64, b+56, l2, x, bE+31413)
	a = m.M
	if bF < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto y
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto w
R:
	bO = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bO == 0 {
		goto L
	}
	bP = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bP == 0 {
		goto M
	}
	ap = q + 4
	if ap != 2 {
		q = ap
		r = r + 16
		goto Q
	}
	goto g
N:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aq + 1
W:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ar = b + 68
	as = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[30])))
	U = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[31])))
	if U != bU {
		goto X
	}
	at = 24
Y:
	au = *(*int32)(unsafe.Add(a, uint32(A+at)))
	if au == 0 {
		goto z
	}
	bX = m.T0[au].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, ar, -2147483646, 0)
	a = m.M
	f = bX
Z:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if f == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	g = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483646), int32(0))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto m
	}
	V = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		aA = V
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto m
	}
	aA = az
ab:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		goto x
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	W = b1
ac:
	n = *(*int32)(unsafe.Add(a, uint32(W)))
	if n == 0 {
		goto ad
	}
	b2 = m.G5
	if n != b2 {
		goto ae
	}
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aC != 0 {
		W = aC
		goto ac
	}
	X = 0
	d = X
	o = X
	e = X
af:
	b4 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[33])))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aG == 0 {
		goto ag
	}
	b6 = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, z, aF)
	a = m.M
	c = b6
ah:
	if c == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
ai:
	b8 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[34])))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aJ == 0 {
		goto aj
	}
	ca = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, g, aI)
	a = m.M
	s = ca
ak:
	if s == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	B = m.Env.PyObject_VectorcallMethod(m, cd, b+64, int32(-2147483646), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if B == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	if d == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if e == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto b
	}
am:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if bp <= 1073741823 {
		goto an
	}
	j = g
	h = b
	goto h
z:
	bY = m.Env.PyObject_VectorcallDict(m, A, ar, int32(-2147483646), int32(0))
	a = m.M
	f = bY
	goto Z
X:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(U)+85)))
	if bV&8 == 0 {
		goto z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(U)+28))
	at = bW
	goto Y
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aD + 1
ao:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
ap:
	b3 = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	d = Y
	o = n
	e = b3
	goto af
ag:
	b7 = m.Env.PyObject_GetAttr(m, z, aF)
	a = m.M
	c = b7
	goto ah
F:
	if 1073741823 < ae {
		j = G
		h = b
		goto h
	}
	br = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		j = G
		h = b
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = G
	h = b
	goto h
a:
	t = *(*int32)(unsafe.Add(a, uint32(l)+88))
	ce = m.G55
	if t == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = *(*int32)(unsafe.Add(a, uint32(ce)))
	if p != i {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = 0
	D = t
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		goto p
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a9
	if a9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	ba = *(*int32)(unsafe.Add(a, uint32(l)+92))
	E = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = o
	if E == 0 {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto q
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto r
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg == 0 {
		goto am
	}
	goto b
aj:
	cb = m.Env.PyObject_GetAttr(m, g, aI)
	a = m.M
	s = cb
	goto ak
al:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	Z = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		a0 = Z
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ
as:
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
i:
	bh = *(*int32)(unsafe.Add(a, uint32(l)+92))
	F = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = o
	if F == 0 {
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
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
	if e == 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto u
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	bo = m.G1
	Fn4053(m, bo+31346, 354, bo+1180)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = cp
	G = 0
	goto F
aq:
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cf)+84))
	if a2&67108864 == 0 {
		goto at
	}
	cg = Fn4094(m, p, i)
	a = m.M
	ad = cg
G:
	if ad == 0 {
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(l)+88))
	C = co
H:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = a7
	if C == a7 {
		goto p
	}
	D = C
	goto ar
at:
	ch = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+84))
	if -1 < ci {
		goto j
	}
	if -1 < a2 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if cj&1073741824 == 0 {
		goto j
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if ck&64 == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if aa == 0 {
		goto au
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if a3 < 1 {
		goto i
	}
	a4 = a3
	ab = aa + 16
av:
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cl == i {
		C = t
		goto H
	}
	a5 = a4 + -1
	if a5 == 0 {
		goto i
	}
	a4 = a5
	ab = ab + 4
	goto av
j:
	cn = m.Env.PyErr_GivenExceptionMatches(m, p, i)
	a = m.M
	ad = cn
	goto G
au:
	ac = p
aw:
	if ac == 0 {
		goto ax
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if a6 != i {
		ac = a6
		goto aw
	}
	C = t
	goto H
ax:
	cm = m.G18
	ad = base.B2i32(i == cm)
	goto G
an:
	bq = bp + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	ae = bq
	G = g
	goto F
}
func Fn4622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, b, ac, bG, B, ad, O, ae, P, af, bH, ag, bI, Q, ah, R int32
	var ai, C, bJ, bK, bL, bM, aj, bN, ak, S, T, al, bO, am, an, U int32
	var n, o, bP, bQ, bR, bS, ao, ap, bT, bU, bV, V, bW, r, aq, ar int32
	var bX, bY, bZ, as, h, b0, at, b1, au, b2, b3, l, av, aw, e, D int32
	var ax, b4, b5, b6, b7, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, b8 int32
	var W, b9, s, aI, aJ, ca, cb, cc, aK, f, cd, aL, ce, aM, cf, cg int32
	var d, E, aN, aO, ch, X, ci, t, aP, aQ, cj, ck, cl, aR, i, cm int32
	var aS, cn, aT, co, cp, j, aU, aV, cq, cr, Y, Z, aW, aX, aY, aZ int32
	var u, a0, p, a1, a2, v, a3, a4, a5, a6, cs, ct, aa, ab, a7, a8 int32
	var a9, ba, q, bb, w, bc, bd, k, be, bf, bg, bh, bi, bj, x, bk int32
	var bl, y, bm, bn, bo, bp, bq, br, F, bs, bt, bu, G, H, c, bv int32
	var g, I, bw, bx, J, by, bz, z, K, cu, cv, cw, L, bA, bB, N int32
	var bC, bD, bE, A int32
	var cx int64
	_, _ = bL, cw
	bF = m.G0
	b = bF - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	cx = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cx
	if l3 == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
		goto n
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto o
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 30788
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 21920
	bJ = m.G12
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, C+104287, b)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	bE = m.G1
	Fn4346(m, bE+30781, 1561, bE+2225)
	a = m.M
	A = 0
f:
	m.G0 = b + 80
	return A
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 30788
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 21920
	cu = m.G12
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, K+104287, b+32)
	a = m.M
	goto d
L:
	z = n + 2
	goto c
M:
	z = n + 3
	goto c
g:
	ap = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bV = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[37])))
	V = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[38])))
	bW = *(*int32)(unsafe.Add(a, uint32(V)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bV, V, bW)
	a = m.M
	if r == 0 {
		goto N
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		h = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
	h = r
p:
	b0 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[39])))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if au == 0 {
		goto O
	}
	b2 = m.T0[au].(func(*base.Module, int32, int32) int32)(m, h, at)
	a = m.M
	l = b2
P:
	if l != 0 {
		goto Q
	}
	F = h
R:
	bs = *(*int32)(unsafe.Add(a, uint32(F)))
	if bs <= 1073741823 {
		goto S
	}
	c = 1567
a:
	bv = m.G1
	Fn4346(m, bv+30781, c, bv+2225)
	a = m.M
	g = 0
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		A = g
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		A = g
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		A = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	A = g
	goto f
q:
	ak = (2 - l2) & 3
	if ak == 0 {
		U = l2
		goto T
	}
	S = l2
	T = b + 72 + l2<<2
	al = ak
U:
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if bO == 0 {
		z = S
		goto c
	}
	am = S + 1
	an = al + -1
	if an != 0 {
		S = am
		T = T + 4
		al = an
		goto U
	}
	U = am
T:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = U
	o = b + 72 + U<<2
V:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if bP == 0 {
		z = n
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bQ != 0 {
		goto W
	}
	z = n + 1
	goto c
I:
	bM = m.G1
	aj = 0
	bN = Fn4490(m, l3, ad, b+56, b+72, l2, B, bM+30788, aj)
	a = m.M
	if bN < aj {
		goto d
	}
	goto q
n:
	if l2 != 2 {
		goto K
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto g
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	bH = m.G1
	ag = 0
	bI = Fn4490(m, l3, ad, b+56, b+72, l2, B, bH+30788, ag)
	a = m.M
	if bI < ag {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto o
W:
	bR = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bR == 0 {
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bS == 0 {
		goto M
	}
	ao = n + 4
	if ao != 2 {
		n = ao
		o = o + 16
		goto V
	}
	goto g
N:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto r
	}
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, ar, bY)
	a = m.M
	if bZ != 0 {
		goto ab
	}
	c = 1567
	goto a
r:
	as = Fn4370(m, V)
	a = m.M
	if as != 0 {
		h = as
		goto p
	}
	c = 1567
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
O:
	b3 = m.Env.PyObject_GetAttr(m, h, at)
	a = m.M
	l = b3
	goto P
h:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c = G
	goto a
Q:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	e = Fn4556(m, bT, l)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto ac
	}
	if 1073741823 < D {
		goto t
	}
	ax = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	b4 = m.G9
	if e == b4 {
		goto u
	}
	b5 = m.G10
	if e == b5 {
		goto u
	}
	b6 = m.G5
	if e != b6 {
		goto ad
	}
u:
	b7 = m.G9
	aB = base.B2i32(e == b7)
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if aB != 0 {
		goto af
	}
	aE = m.G9
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		g = aE
		goto b
	}
	aG = m.G9
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	g = aG
	goto b
ac:
	if D <= 1073741823 {
		goto ag
	}
	c = 1567
	goto a
ad:
	ay = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ay {
		aB = ay
		goto ae
	}
	F = e
	goto R
ag:
	az = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	aA = 1567
	if az == 0 {
		G = aA
		H = l
		goto h
	}
	c = aA
	goto a
af:
	aH = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[37])))
	W = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[40])))
	b9 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b8, W, b9)
	a = m.M
	if s == 0 {
		goto ah
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		f = s
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
	f = s
w:
	cd = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[41])))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aM == 0 {
		goto ai
	}
	cf = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, f, aL)
	a = m.M
	d = cf
aj:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto ak
	}
	if 1073741823 < E {
		goto x
	}
	aN = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aO = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[37])))
	X = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[38])))
	ci = *(*int32)(unsafe.Add(a, uint32(X)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, ch, X, ci)
	a = m.M
	if t == 0 {
		goto al
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		i = t
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aP + 1
	i = t
y:
	cm = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[42])))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aT == 0 {
		goto am
	}
	co = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, i, aS)
	a = m.M
	j = co
an:
	if j == 0 {
		y = i
		goto z
	}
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
	cq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cr = m.G21
	if cq == cr {
		goto ao
	}
	u = j
	a0 = b + 60
	p = 0
	a1 = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	a2 = 0
	v = Fn4371(m, u, a0, a1, a2)
	a = m.M
	if p == a2 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	if v == 0 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = m.G21
	if cs == ct {
		goto aq
	}
	q = 0
	bb = b + 60
	w = d
	bc = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	bd = 0
	k = Fn4371(m, w, bb, bc, bd)
	a = m.M
	if q == bd {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if k != 0 {
		goto as
	}
	c = 1567
	goto a
ah:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto E
	}
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aJ, cb)
	a = m.M
	if cc != 0 {
		goto at
	}
	c = 1567
	goto a
E:
	aK = Fn4370(m, W)
	a = m.M
	if aK != 0 {
		f = aK
		goto w
	}
	c = 1567
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ai:
	cg = m.Env.PyObject_GetAttr(m, f, aL)
	a = m.M
	d = cg
	goto aj
z:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bo = 1568
	if y == 0 {
		c = bo
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bp {
		c = bo
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bq
	br = 1568
	if bq == 0 {
		G = br
		H = y
		goto h
	}
	c = br
	goto a
l:
	y = 0
	goto z
ak:
	if E <= 1073741823 {
		goto au
	}
	c = 1567
	goto a
al:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto av
	}
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aQ, ck)
	a = m.M
	if cl == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aR = Fn4370(m, X)
	a = m.M
	if aR == 0 {
		goto l
	}
	i = aR
	goto y
am:
	cp = m.Env.PyObject_GetAttr(m, i, aS)
	a = m.M
	j = cp
	goto an
ao:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aW {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aW + 1
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aX {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	u = Y
	a0 = b + 56
	p = Z
	a1 = 2
	goto ap
aq:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a7 + 1
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a8 + 1
az:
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
	q = ab
	bb = b + 56
	w = aa
	bc = 2
	goto ar
as:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		g = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	if x == 1073741823 {
		g = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	if x != 0 {
		g = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = k
	goto b
au:
	bk = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	bl = 1567
	if bk != 0 {
		c = bl
		goto a
	}
	G = bl
	H = f
	goto h
S:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	bu = 1567
	if bt != 0 {
		c = bu
		goto a
	}
	G = bu
	H = F
	goto h
}
func Fn6064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, b, I, bx, J, K, aa, L, ab, N, ac, O, ad, P, by, bz int32
	var ae, bA, r, af, s, bB, bC, Q, ag, bD, R, bE, ah, S, ai, aj int32
	var t, ak, al, T, U, am, V, an, bF, u, ao, W, bG, X, ap, o int32
	var bH, aq, ar, bI, bJ, bK, d, f, as, bL, bM, bN, at, Y, bO, bP int32
	var au, bQ, bR, av, bS, bT, aw, ax, ay, bU, bV, az, aA, aB, bW, aC int32
	var bX, aD, bY, bZ, e, b0, aE, b1, aF, Z, b2, b3, aG, b4, b5, b6 int32
	var b7, aH, c, aI, aJ, aK, aL, aM, aN, b8, b9, g, aO, aP, ca, cb int32
	var cc, cd, aQ, aR, aS, aT, aU, aV, aW, ce, cf, cg, ch, ci, cj, ck int32
	var l, cl, cm, v, aX, aY, aZ, a0, n, cn, a1, co, cp, cq, a2, a3 int32
	var a4, cr, a5, cs, w, x, a6, a7, k, j, a8, a9, h, i, ba, y int32
	var p, bb, bc, z, bd, be, A, bf, bg, B, bh, bi, C, bj, bk, bl int32
	var D, ct, cu, cv, E, bm, bn, F, bo, bp, G, bq, br, H, bs, bt int32
	var bu, q int32
	var bv, cw, cx int64
	_, _, _, _ = bH, bK, ci, cv
	bw = m.G0
	b = bw - 128
	m.G0 = b
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	I = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	cw = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	if l3 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto g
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
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 73820
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	bH = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto L
	}
	aq = o + 5130
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	if l2 < 2 {
		goto N
	}
	ar = 4
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	bI = m.G12
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, o+104287, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if F == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if G == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if H == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	bu = m.G1
	Fn5898(m, bu+73664, 201, bu+1745)
	a = m.M
	q = 0
f:
	m.G0 = b + 128
	return q
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if E == 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + 73820
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D + 21920
	ct = m.G12
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, D+104287, b+48)
	a = m.M
	goto g
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+116))
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as + 1
P:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[47])))
	if bN == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
Q:
	Y = 202
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[55])))
	au = Fn6045(m, d, bP)
	a = m.M
	if au < 0 {
		k = Y
		j = d
		goto b
	}
	if au != 0 {
		goto u
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[56])))
	av = Fn6045(m, d, bR)
	a = m.M
	if av < 0 {
		k = Y
		j = d
		goto b
	}
	if av != 0 {
		goto u
	}
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[46])))
	aw = Fn6045(m, d, bT)
	a = m.M
	if aw < 0 {
		k = Y
		j = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if aw != 0 {
		goto d
	}
	bU = m.G40
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	az = 0
	Fn5932(m, bV, az, az)
	a = m.M
	h = f
	i = 202
a:
	ba = m.G1
	Fn5898(m, ba+73664, i, ba+1745)
	a = m.M
	y = h
	p = 0
R:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto w
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if A == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if B == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if C == 0 {
		q = p
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		q = p
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		q = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = p
	goto f
o:
	ah = 1
	switch l2 + -2 {
	case 0:
		al = ah
		T = 0
		goto x
	case 1:
		aj = ah
		goto y
	case 2:
		goto S
	default:
		goto K
	}
p:
	P = 0
	by = m.G1
	bz = Fn6017(m, l3, l1+l2<<2, b+80, P, b+112, l2, J, by+73820, P)
	a = m.M
	if bz < P {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ae != 0 {
		s = ae
		goto T
	}
	bA = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[46])))
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	s = r
T:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bB != 0 {
		goto V
	}
	bC = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[46])))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
V:
	if 1 < uint32(l2) {
		d = s
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bD == 0 {
		bl = l2
		goto t
	}
	R = l2 + 1
	if R == 2 {
		d = s
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+112+R<<2)))
	if bE == 0 {
		bl = R
		goto t
	}
	d = s
	goto c
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	goto r
J:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	goto s
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	if T != 0 {
		W = T
		goto ad
	}
	bF = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[46])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	W = u
ad:
	if al == 0 {
		d = W
		goto c
	}
	bG = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[46])))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	d = W
	goto c
y:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	al = aj
	T = t
	goto x
S:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	aj = 0
	goto y
L:
	aq = o + 5883
	goto M
N:
	ar = 2
	goto O
b:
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
	h = f
	i = k
	goto a
d:
	bW = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[48])))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aD == 0 {
		goto ai
	}
	bY = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, f, aC)
	a = m.M
	e = bY
aj:
	if e != 0 {
		goto ak
	}
	h = f
	i = 203
	goto a
u:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
ai:
	bZ = m.Env.PyObject_GetAttr(m, f, aC)
	a = m.M
	e = bZ
	goto aj
ak:
	b0 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[49])))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b1)+64))
	if aF == 0 {
		goto al
	}
	Z = 203
	b2 = m.G1
	b3 = m.Env.Py_EnterRecursiveCall(m, b2+11065)
	a = m.M
	if b3 != 0 {
		k = Z
		j = e
		goto b
	}
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, e, aE, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		c = aG
		goto A
	}
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 != 0 {
		k = Z
		j = e
		goto b
	}
	b5 = m.G1
	b6 = m.G19
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.Env.PyErr_SetString(m, b7, b5+43629)
	a = m.M
	k = Z
	j = e
	goto b
A:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto C
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
am:
	aN = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	g = m.Env.PyObject_VectorcallMethod(m, b9, b+80, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if g != 0 {
		goto an
	}
	h = c
	i = 204
	goto a
al:
	aH = m.Env.PyObject_Call(m, e, aE, int32(0))
	a = m.M
	if aH != 0 {
		c = aH
		goto A
	}
	k = 203
	j = e
	goto b
an:
	ca = m.G9
	if g == ca {
		goto E
	}
	cb = m.G10
	if g == cb {
		goto E
	}
	cc = m.G5
	if g != cc {
		goto ao
	}
E:
	cd = m.G9
	aR = base.B2i32(g == cd)
ap:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto F
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if aR != 0 {
		goto aq
	}
	n = c
n:
	cn = m.G27
	a1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < a1 {
		goto ar
	}
	co = m.G27
	*(*int32)(unsafe.Add(a, uint32(co))) = a1 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[54])))
	a2 = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = m.Env.PyObject_VectorcallMethod(m, cq, b+80, int32(-2147483645), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a4 {
		goto G
	}
	cr = m.G27
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = a5
	if a5 != 0 {
		goto G
	}
	cs = m.G27
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
G:
	if a3 == 0 {
		goto as
	}
	y = n
	p = a3
	goto R
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		h = c
		i = w
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		h = c
		i = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = c
	i = w
	goto a
ao:
	aQ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto ap
	}
	w = 204
	x = g
	goto H
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	if aV == 0 {
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if aW != 0 {
		goto au
	}
at:
	ce = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ce
	cf = m.G1
	cg = m.G12
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, cf+61493, b+32)
	a = m.M
	h = c
	i = 206
	goto a
au:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[52])))
	l = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, ck)
	a = m.M
	if l == 0 {
		h = c
		i = 206
		goto a
	}
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[53])))
	v = m.Env.PyNumber_Add(m, cm, l)
	a = m.M
	if v == 0 {
		w = 206
		x = l
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		n = v
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		n = v
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = v
	goto n
as:
	h = n
	i = 207
	goto a
}
func Fn7508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bU, b, r, bV, ao, Y, Z, ap, aa, aq, ab, ar, ac, as, ad, at int32
	var bW, bX, au, bY, s, av, t, aw, bZ, u, ax, v, ay, b0, w, az int32
	var x, aA, y, aB, z, b1, ae, b2, g, A, aC, aD, B, aE, aF, aG int32
	var C, aH, af, ag, ah, ai, aI, aj, aJ, b3, D, aK, aL, b4, E, aM int32
	var aN, b5, F, aO, aP, G, aQ, j, b6, aR, aS, b7, b8, b9, k, l int32
	var n, H, ca, aT, aU, c, cb, aV, cc, cd, aW, aX, ce, aY, cf, aZ int32
	var cg, ch, a0, ci, a1, cj, a2, ck, cl, a3, cm, a4, cn, a5, co, cp int32
	var a6, a7, cq, ak, cr, o, a8, a9, cs, ct, cu, ba, e, cv, cw, al int32
	var am, bb, bc, bd, be, bf, h, p, bg, f, bh, bi, bj, bk, I, cx int32
	var bl, cy, bm, cz, cA, bn, J, bo, bp, bq, br, bs, d, bt, i, K int32
	var bu, bv, L, bw, bx, N, by, bz, O, bA, bB, P, bC, bD, Q, bE int32
	var bF, bG, R, cB, cC, cD, S, bH, bI, T, bJ, bK, U, bL, bM, V int32
	var bN, bO, W, bP, bQ, X, bR, bS, bT, q int32
	var an, cE, cF, cG int64
	_, _, _ = b6, b9, cD
	bU = m.G0
	b = bU - 128
	m.G0 = b
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	r = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	cE = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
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
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	b6 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	aR = j + 5130
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 2 {
		goto K
	}
	aS = 5
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	b7 = m.G12
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, j+104287, b)
	a = m.M
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		goto f
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bO
	if bO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W == 0 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto j
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	bT = m.G1
	Fn7376(m, bT+78907, 46, bT+1905)
	a = m.M
	q = 0
c:
	m.G0 = b + 128
	return q
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if S == 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		goto b
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bI
	if bI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 21920
	cB = m.G12
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, R+104287, b+32)
	a = m.M
	goto e
d:
	ca = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[64])))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cb)+76))
	if aV == 0 {
		goto M
	}
	cc = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, aU)
	a = m.M
	aW = cc
N:
	aX = 0
	if aX <= aW {
		goto O
	}
	d = 55
a:
	bt = m.G1
	Fn7376(m, bt+78907, d, bt+1905)
	a = m.M
	i = aX
x:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bA {
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bB
	if bB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P == 0 {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Q == 0 {
		q = i
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bE {
		q = i
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bF
	if bF != 0 {
		q = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	q = i
	goto c
q:
	g = 0
	switch l2 + -2 {
	case 0:
		af = g
		ag = g
		ah = g
		goto y
	case 1:
		aF = g
		aG = g
		goto z
	case 2:
		aD = g
		goto A
	case 3:
		goto P
	default:
		goto H
	}
r:
	bW = m.G1
	bX = Fn7509(m, l3, l1+l2<<2, b+64, b+96, l2, Y, bW+80351)
	a = m.M
	if bX < 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au != 0 {
		t = au
		goto Q
	}
	bY = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[61])))
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = av + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	t = s
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw != 0 {
		v = aw
		goto S
	}
	bZ = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[62])))
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	v = u
S:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay != 0 {
		x = ay
		goto U
	}
	b0 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[63])))
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = az + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	x = w
U:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aA != 0 {
		z = aA
		goto W
	}
	y = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	z = y
W:
	if 1 < uint32(l2) {
		k = x
		l = v
		n = t
		H = z
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if b1 == 0 {
		bG = l2
		goto w
	}
	ae = l2 + 1
	if ae == 2 {
		k = x
		l = v
		n = t
		H = z
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+96+ae<<2)))
	if b2 == 0 {
		bG = ae
		goto w
	}
	k = x
	l = v
	n = t
	H = z
	goto d
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	goto r
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = as + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	goto s
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ar {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ar + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	goto t
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aq + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	goto u
G:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ap + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	goto v
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	if ah != 0 {
		aL = ah
		goto af
	}
	b3 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[61])))
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	aL = D
af:
	if ag != 0 {
		aN = ag
		goto ah
	}
	b4 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[62])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	aN = E
ah:
	if af != 0 {
		aP = af
		goto aj
	}
	b5 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[63])))
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aO + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	aP = F
aj:
	G = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	k = aP
	l = aN
	n = aL
	H = G
	goto d
z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aH + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	af = aF
	ag = aG
	ah = C
	goto y
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aE + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	aF = aD
	aG = B
	goto z
P:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	aD = A
	goto A
I:
	aR = j + 5883
	goto J
K:
	aS = 2
	goto L
M:
	cd = m.Env.PyObject_SetAttr(m, c, aT, aU)
	a = m.M
	aW = cd
	goto N
O:
	ce = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[65])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aZ == 0 {
		goto ap
	}
	cg = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aY, n)
	a = m.M
	a0 = cg
aq:
	if 0 <= a0 {
		goto ar
	}
	d = 56
	goto a
ap:
	ch = m.Env.PyObject_SetAttr(m, c, aY, n)
	a = m.M
	a0 = ch
	goto aq
ar:
	ci = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[66])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if a2 == 0 {
		goto as
	}
	ck = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, a1, l)
	a = m.M
	a3 = ck
at:
	if 0 <= a3 {
		goto au
	}
	d = 57
	goto a
as:
	cl = m.Env.PyObject_SetAttr(m, c, a1, l)
	a = m.M
	a3 = cl
	goto at
au:
	cm = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[67])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if a5 == 0 {
		goto av
	}
	co = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, k)
	a = m.M
	a6 = co
aw:
	if 0 <= a6 {
		goto ax
	}
	d = 58
	goto a
av:
	cp = m.Env.PyObject_SetAttr(m, c, a4, k)
	a = m.M
	a6 = cp
	goto aw
ax:
	a7 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[68])))
	ak = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[69])))
	cr = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, cq, ak, cr)
	a = m.M
	if o == 0 {
		goto ay
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		e = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a8 + 1
	e = o
B:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = m.G21
	if cv == cw {
		goto az
	}
	bf = b + 68
	h = 0
	p = e
	bg = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	f = Fn7374(m, p, bf, bg)
	a = m.M
	if h == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto C
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	if bk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	I = 59
	if f == 0 {
		d = I
		goto a
	}
	cx = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[70])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cy)+76))
	if bm == 0 {
		goto aB
	}
	cz = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, c, bl, f)
	a = m.M
	bn = cz
aC:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if bn < 0 {
		goto aD
	}
	if 1073741823 < J {
		goto D
	}
	bo = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	bp = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		i = bp
		goto x
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = bq + 1
	i = br
	goto x
ay:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto E
	}
	cs = m.G16
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, a9, ct)
	a = m.M
	if cu != 0 {
		goto aE
	}
	d = 59
	goto a
E:
	ba = Fn7379(m, ak)
	a = m.M
	if ba != 0 {
		e = ba
		goto B
	}
	d = 59
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
az:
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bb + 1
aF:
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bc + 1
aG:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	bf = b + 64
	h = am
	p = al
	bg = 2
	goto aA
aB:
	cA = m.Env.PyObject_SetAttr(m, c, bl, f)
	a = m.M
	bn = cA
	goto aC
aD:
	if 1073741823 < J {
		d = I
		goto a
	}
	bs = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		d = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = I
	goto a
}
func Fn8025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bG, b, bH, U, V, at, W, bI, bJ, t, H, bK, bL, bM, I int32
	var au, f, u, bN, bO, bP, J, bQ, bR, bS, av, aw, d, X, bT, ax int32
	var bU, ay, bV, bW, g, az, aA, aB, aC, bX, bY, Y, h, aD, Z, aE int32
	var aF, aG, aH, bZ, b0, aI, aJ, aK, K, b1, aL, aa, c, L, ab, j int32
	var l, b2, b3, aM, b4, ac, aN, ad, aO, ae, aP, af, aQ, aR, b5, b6 int32
	var b7, aS, aT, b8, aU, b9, aV, ca, cb, aW, k, N, aX, aY, aZ, cc int32
	var ag, cd, y, a0, a1, ce, cf, cg, a2, n, ch, ci, ah, ai, a3, a4 int32
	var a5, a6, a7, z, x, a8, a9, e, ba, bb, bc, bd, O, cj, P, ck int32
	var Q, cl, cm, cn, co, cp, cq, cr, cs, ct, aj, v, be, bf, bg, cu int32
	var cv, cw, R, bh, bi, bj, S, ak, cx, cy, cz, bk, bl, cA, cB, cC int32
	var i, bm, bn, bo, bp, al, am, an, cD, bq, cE, br, cF, cG, ao, ap int32
	var aq, ar, A, o, w, B, bs, bt, bu, bv, p, q, r, s, bw, C int32
	var D, E, F, bx, by, bz, bA, bB, bC, T, bD, bE, bF, G int32
	var cH int64
	_, _ = bM, bS
	as = 0
	bG = m.G0
	b = bG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	bH = m.G1
	cH = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	if l3 == as {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto c
	}
	if U == 0 {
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
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 20430
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 104833
	bQ = m.G12
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, J+104287, b)
	a = m.M
c:
	bF = m.G1
	Fn7816(m, bF+20396, 150, bF+1028)
	a = m.M
	G = 0
e:
	m.G0 = b + 80
	return G
u:
	if F == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	if E == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	if C == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if T == 0 {
		G = D
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bD {
		G = D
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bE
	if bE != 0 {
		G = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	G = D
	goto e
a:
	bw = m.G1
	Fn7816(m, bw+20396, q, bw+1028)
	a = m.M
	C = p
	D = u
	E = r
	F = s
	goto u
d:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto v
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if o == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = A
	q = B
	r = h
	s = d
	goto a
k:
	A = ap
	o = 0
	w = aq
	B = ar
	goto d
w:
	ap = k
	aq = c
	ar = 157
	goto k
x:
	cD = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[72])))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if br == 0 {
		goto J
	}
	cF = m.T0[br].(func(*base.Module, int32, int32) int32)(m, f, bq)
	a = m.M
	ao = cF
K:
	if ao == 0 {
		goto L
	}
	C = am
	D = ao
	E = al
	F = an
	goto u
M:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto N
	}
	X = 0
	p = X
	q = 153
	r = X
	s = X
	goto a
O:
	if t == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
l:
	u = 0
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[72])))
	bP = m.Env.PyObject_HasAttrWithError(m, f, bO)
	a = m.M
	switch bP + 1 {
	case 0:
		p = u
		q = 152
		r = u
		s = u
		goto a
	case 1:
		goto M
	default:
		al = u
		am = u
		an = u
		goto x
	}
s:
	if l2 != 1 {
		goto I
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < au {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = au + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	f = I
	goto l
t:
	W = 0
	bI = m.G1
	bJ = Fn8002(m, l3, l1+l2<<2, b+64, W, b+56, l2, U, bI+20430, W)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bJ < W {
		goto O
	}
	if l2 != 0 {
		f = t
		goto l
	}
	if t != 0 {
		f = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 20430
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 104833
	bK = m.G12
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, H+104287, b+32)
	a = m.M
	goto c
H:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	goto t
N:
	bT = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[73])))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if ay == 0 {
		goto R
	}
	bV = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	g = bV
S:
	az = 154
	if g != 0 {
		goto T
	}
	aA = 0
	p = aA
	q = az
	r = aA
	s = d
	goto a
R:
	bW = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	g = bW
	goto S
T:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
U:
	aC = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	Y = 0
	h = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), Y)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto m
	}
	Z = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		aF = Z
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE
V:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if h == 0 {
		p = Y
		q = az
		r = 0
		s = d
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bZ = m.G32
	if aH == bZ {
		goto W
	}
	b0 = m.G31
	if aH != b0 {
		goto X
	}
W:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		aa = aI
		c = h
		L = aI
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ + 1
	aK = 0
	aa = aK
	c = h
	L = aK
y:
	ab = b + 68
	j = 0
	l = aa
n:
	if L != 0 {
		goto Y
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = m.G32
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b2 != b3 {
		goto Z
	}
	if aM <= l {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(b4+l<<2)))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aN < 1073741824 {
		ae = ac
		aP = aN
		goto z
	}
	af = ac
A:
	k = af
	N = l + 1
aa:
	if j == 0 {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	aZ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[76])))
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[77])))
	cd = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cc, ag, cd)
	a = m.M
	if y == 0 {
		goto ab
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		n = y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 1
	n = y
B:
	ch = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ci = m.G21
	if ch == ci {
		goto ac
	}
	a7 = -2147483647
	z = n
	x = 0
	a8 = ab
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	a9 = 0
	e = Fn7827(m, z, a8, a7, a9)
	a = m.M
	if x == a9 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	O = 157
	if e == 0 {
		ap = k
		aq = c
		ar = O
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	cj = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[78])))
	if P == 0 {
		goto ae
	}
	ck = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[79])))
	switch Q + -128 {
	case 0:
		goto af
	case 1:
		aj = Q
		goto q
	case 2:
		goto ag
	default:
	}
	if Q != 8 {
		aj = Q
		goto q
	}
	cl = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	i = cl
b:
	if i == 0 {
		A = k
		o = e
		w = c
		B = O
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		j = k
		l = N
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		j = k
		l = N
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = k
	l = N
	goto n
X:
	K = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if K == 0 {
		p = Y
		q = 156
		r = h
		s = d
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b1)+112))
	if aL != 0 {
		aa = -1
		c = K
		L = aL
		goto y
	}
	ap = 0
	aq = K
	ar = 156
	goto k
f:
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
	b8 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[72])))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aV == 0 {
		goto ah
	}
	ca = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, f, aU, d)
	a = m.M
	aW = ca
ai:
	if aW < 0 {
		goto aj
	}
	al = h
	am = j
	an = d
	goto x
Y:
	aQ = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aQ != 0 {
		k = aQ
		N = l
		goto aa
	}
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto f
	}
	b5 = m.G23
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = Fn7867(m, aR, b6)
	a = m.M
	if b7 != 0 {
		goto ak
	}
	A = j
	o = 0
	w = c
	B = 156
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aP + 1
	af = ae
	goto A
Z:
	if aM <= l {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		af = ad
		goto A
	}
	ae = ad
	aP = aO
	goto z
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
ah:
	cb = m.Env.PyObject_SetAttr(m, f, aU, d)
	a = m.M
	aW = cb
	goto ai
aj:
	p = j
	q = 159
	r = h
	s = d
	goto a
ab:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto al
	}
	ce = m.G16
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, a1, cf)
	a = m.M
	if cg == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	a2 = Fn7832(m, ag)
	a = m.M
	if a2 == 0 {
		goto w
	}
	n = a2
	goto B
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a3 + 1
am:
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4 + 1
an:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	a7 = 2
	z = ah
	x = ai
	a8 = b + 64
	goto ad
af:
	cC = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, d, b+60, 1)
	a = m.M
	i = cC
	goto b
r:
	bj = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[81])))
	if ak != cx {
		goto ao
	}
	bk = 24
ap:
	bl = *(*int32)(unsafe.Add(a, uint32(S+bk)))
	if bl == 0 {
		goto G
	}
	cA = m.T0[bl].(func(*base.Module, int32, int32, int32, int32) int32)(m, S, ab, -2147483646, 0)
	a = m.M
	i = cA
	goto b
q:
	if aj&1 == 0 {
		goto r
	}
	v = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if v == 0 {
		A = k
		o = e
		w = c
		B = O
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = be + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = e
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[78])))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[79]))))
	if cu&2 == 0 {
		goto ar
	}
	cv = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, d, v, 0)
	a = m.M
	R = cv
as:
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		i = R
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		i = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = R
	goto b
ae:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[80])))
	if co != 0 {
		goto r
	}
	cp = Fn8026(m)
	a = m.M
	if cp < 0 {
		A = k
		o = e
		w = c
		B = O
		goto d
	}
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[78])))
	if cr == 0 {
		goto r
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[79])))
	aj = ct
	goto q
ag:
	cm = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, b+60, 1, 0)
	a = m.M
	i = cm
	goto b
ar:
	cw = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	R = cw
	goto as
G:
	cB = m.Env.PyObject_VectorcallDict(m, S, ab, int32(-2147483646), int32(0))
	a = m.M
	i = cB
	goto b
ao:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+85)))
	if cy&8 == 0 {
		goto G
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	bk = cz
	goto ap
J:
	cG = m.Env.PyObject_GetAttr(m, f, bq)
	a = m.M
	ao = cG
	goto K
L:
	p = am
	q = 160
	r = al
	s = an
	goto a
}
func Fn8675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bB, b, ai, A, aj, Q, ak, R, al, S, am, T, bC, bD, U int32
	var an, V, ao, W, ap, B, bE, bF, bG, X, bH, bI, aq, ar, Y, Z int32
	var bJ, aa, ab, n, o, bK, bL, bM, bN, as, p, at, j, bO, q, bP int32
	var bQ, d, au, av, C, bR, bS, bT, aw, ax, ay, ac, D, ad, az, k int32
	var bU, bV, e, aA, aB, aC, l, bW, bX, bY, aD, aE, aF, E, ae, bZ int32
	var b0, b1, aG, aH, b2, b3, c, aI, aJ, aK, af, b4, aL, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, F, aM, i, cg, ch, ci, h, aN int32
	var ag, cj, ck, cl, aO, cm, cn, aP, aQ, aR, aS, aT, t, aU, aV, aW int32
	var aX, co, cp, G, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, u, v, H, w, x, bd, be, bf, bg, bh, bi, bj, bk int32
	var f, g, bl, r, s, bm, bn, I, bo, bp, J, bq, br, K, bs, bt int32
	var y, L, cq, cr, cs, N, bu, bv, O, bw, bx, P, by, bz, bA, z int32
	var ct, cu int64
	_, _ = bG, cs
	ah = 0
	bB = m.G0
	b = bB - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ai = m.G1
	ct = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	if l3 == ah {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto p
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21920
	bE = m.G12
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, B+104287, b)
	a = m.M
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if P == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < by {
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bz
	if bz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	bA = m.G1
	Fn8478(m, bA+79627, 36, bA+2303)
	a = m.M
	z = 0
e:
	m.G0 = b + 112
	return z
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 21920
	cq = m.G12
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, L+104287, b+32)
	a = m.M
	goto c
L:
	y = o + 2
	goto b
M:
	y = o + 3
	goto b
N:
	y = l2 + Z
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = at + 1
O:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	d = m.Env.PyObject_VectorcallMethod(m, bQ, b+80, int32(-2147483647), q)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	C = 37
	if d == 0 {
		f = q
		g = C
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = m.G32
	if bR != bS {
		goto t
	}
	bT = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, d)
	a = m.M
	if bT == 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw <= 1073741823 {
		goto P
	}
	k = d
i:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[85])))
	e = m.Env.PyUnicode_Join(m, bV, k)
	a = m.M
	if e != 0 {
		goto Q
	}
	aA = 0
	a9 = aA
	ba = aA
	bb = k
	bc = 37
R:
	u = a9
	v = ba
	H = bb
	w = 0
	x = bc
S:
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if u == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	if v == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if w == 0 {
		f = e
		g = x
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		f = e
		g = x
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		f = e
		g = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	f = e
	g = x
a:
	bl = m.G1
	Fn8478(m, bl+79627, g, bl+2303)
	a = m.M
	r = 0
	s = f
v:
	if s == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		z = r
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bs {
		z = r
		goto e
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bt
	if bt != 0 {
		z = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = r
	goto e
w:
	aq = 3
	ar = l2 & aq
	if ar == aq {
		ab = l2
		goto T
	}
	Y = b + 56 + l2<<2
	Z = 0
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bJ == 0 {
		goto N
	}
	aa = Z + 1
	if ar^aa != 3 {
		Y = Y + 4
		Z = aa
		goto U
	}
	ab = l2 + aa
T:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 56 + ab<<2
	o = ab
V:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if bK == 0 {
		y = o
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bL != 0 {
		goto W
	}
	y = o + 1
	goto b
I:
	X = 0
	bH = m.G1
	bI = Fn8676(m, l3, aj, b+80, X, b+56, l2, A, bH+80351, X)
	a = m.M
	if bI < X {
		goto c
	}
	goto w
p:
	if l2 != 3 {
		goto K
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	goto f
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = 0
	bC = m.G1
	bD = Fn8676(m, l3, aj, b+80, T, b+56, l2, A, bC+80351, T)
	a = m.M
	if bD < T {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto q
J:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	goto r
W:
	bM = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bM == 0 {
		goto L
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bN == 0 {
		goto M
	}
	as = o + 4
	if as != 3 {
		n = n + 16
		o = as
		goto V
	}
	goto f
o:
	cg = m.G5
	if e != cg {
		h = e
		goto ad
	}
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[86])))
	h = ci
ad:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aN + 1
ae:
	ag = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	aO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	cm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = 25
	aQ = 31
	aR = 2
	aS = 7
	aT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = Fn8677(m, b+80, 5, cm+cn+42, aO<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(aO)>>(uint(aR)%32))&aS|(aT<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(aT)>>(uint(aR)%32))&aS))
	a = m.M
	if t != 0 {
		goto af
	}
	u = c
	v = h
	H = c
	w = i
	x = 38
	goto S
ag:
	if 1073741823 < ac {
		f = q
		g = C
		goto a
	}
	aM = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		f = q
		g = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = q
	g = C
	goto a
x:
	if 1073741823 < ad {
		k = D
		goto i
	}
	az = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		k = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = D
	goto i
t:
	ay = m.Env.PySequence_List(m, d)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay == 0 {
		goto ag
	}
	D = ay
	ad = ac
	goto x
P:
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	D = d
	ad = ax
	goto x
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		bW = m.G1
		bX = m.G6
		bY = *(*int32)(unsafe.Add(a, uint32(bX)))
		m.Env.PyErr_SetString(m, bY, bW+43478)
		a = m.M
		f = e
		g = 38
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aD + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aE = b + 84
	aF = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[90])))
	ae = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[91])))
	if ae != bZ {
		goto ai
	}
	aG = 24
aj:
	aH = *(*int32)(unsafe.Add(a, uint32(E+aG)))
	if aH == 0 {
		goto z
	}
	b2 = m.T0[aH].(func(*base.Module, int32, int32, int32, int32) int32)(m, E, aE, -2147483646, 0)
	a = m.M
	c = b2
ak:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if c != 0 {
		goto al
	}
	f = e
	g = 38
	goto a
z:
	b3 = m.Env.PyObject_VectorcallDict(m, E, aE, int32(-2147483646), int32(0))
	a = m.M
	c = b3
	goto ak
ai:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+85)))
	if b0&8 == 0 {
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	aG = b1
	goto aj
al:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
am:
	af = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b4 = m.G27
	if af != b4 {
		goto an
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		i = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
	i = j
	goto o
an:
	b5 = m.G28
	if af != b5 {
		goto ao
	}
	b6 = m.G28
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+44))
	b8 = m.T0[b7].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	F = b8
B:
	if F != 0 {
		i = F
		goto o
	}
	a9 = c
	ba = 0
	bb = c
	bc = 38
	goto R
ao:
	b9 = m.G29
	if af == b9 {
		ca = m.G29
		cb = *(*int32)(unsafe.Add(a, uint32(ca)+44))
		cc = m.T0[cb].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		F = cc
		goto B
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[92])))
	cf = m.Env.PyObject_Format(m, j, ce)
	a = m.M
	F = cf
	goto B
af:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	G = m.Env.PyObject_VectorcallMethod(m, cp, b+72, int32(-2147483646), int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if G == 0 {
		f = e
		g = 38
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		r = a6
		s = e
		goto v
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	r = a8
	s = e
	goto v
}
func Fn9808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bH, b, ad, ae, i, af, bI, P, Q, ag, R, ah, ai, aj, bJ int32
	var bK, ak, S, T, al, bL, am, an, U, u, v, bM, bN, bO, bP, ao int32
	var V, ap, W, aq, F, bQ, bR, bS, ar, q, j, bT, X, bU, y, as int32
	var at, bV, bW, bX, au, k, bY, av, bZ, aw, b0, b1, r, ax, ay, az int32
	var aA, aB, s, aC, d, aD, aE, w, e, b2, b3, b4, b5, b6, aF, b7 int32
	var b8, aG, b9, ca, cb, cc, aH, G, aI, aJ, aK, aL, aM, aN, aO, cd int32
	var Y, ce, z, aP, aQ, cf, cg, ch, aR, l, ci, aS, cj, aT, ck, cl int32
	var f, aU, aV, aW, cm, cn, g, aX, Z, aY, aZ, a0, co, cp, cq, cr int32
	var a1, a2, a3, a4, t, a5, n, a6, a7, cs, a8, ct, cu, a9, cv, cw int32
	var cx, cy, ba, bb, H, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var I, J, bn, bo, o, h, p, bp, bq, A, B, br, bs, aa, ab, c int32
	var bt, cz, x, C, bu, bv, K, bw, bx, by, bz, D, L, cA, cB, cC int32
	var N, bA, bB, O, bC, bD, bE, bF, bG, E int32
	var cD int64
	_, _ = bS, cC
	ac = 0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = 2
	if ad < l2 {
		goto L
	}
	ae = ad
M:
	i = m.Env.PyTuple_FromArray(m, l1+8, ae+-2)
	a = m.M
	if i == 0 {
		E = ac
		goto d
	}
	af = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	cD = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	if l3 == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto n
	}
	if P == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
O:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
N:
	ai = 2
	if l2 < ai {
		goto R
	}
	aj = ai
S:
	bJ = m.G1
	bK = Fn9778(m, l3, l1+l2<<2, b+56, b+72, aj, P, bJ+17345)
	a = m.M
	if bK < 0 {
		goto n
	}
	if 1 < l2 {
		goto e
	}
	ak = (2 - l2) & 3
	if ak == 0 {
		U = l2
		goto T
	}
	S = b + 72 + l2<<2
	T = l2
	al = ak
U:
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if bL == 0 {
		D = T
		goto f
	}
	am = T + 1
	an = al + -1
	if an != 0 {
		S = S + 4
		T = am
		al = an
		goto U
	}
	U = am
T:
	if uint32(l2+1) < 3 {
		goto e
	}
	u = b + 72 + U<<2
	v = U
V:
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if bM == 0 {
		D = v
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bN != 0 {
		goto W
	}
	D = v + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 17345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 21920
	cA = m.G12
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, L+104287, b+32)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	bG = m.G1
	Fn9652(m, bG+17336, 270, bG+2501)
	a = m.M
	E = ac
d:
	m.G0 = b + 80
	return E
L:
	ae = l2
	goto M
X:
	D = v + 2
	goto f
Y:
	D = v + 3
	goto f
e:
	ar = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[96])))
	X = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[97])))
	bU = *(*int32)(unsafe.Add(a, uint32(X)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bT, X, bU)
	a = m.M
	if y == 0 {
		goto Z
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		k = y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = as + 1
	k = y
p:
	bY = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[98])))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aw == 0 {
		goto aa
	}
	b0 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, k, av)
	a = m.M
	r = b0
ab:
	if r != 0 {
		goto ac
	}
	o = 0
	h = k
	p = 272
b:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if o == 0 {
		c = p
		goto a
	}
	A = o
	B = p
r:
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < br {
		c = B
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bs
	if bs != 0 {
		c = B
		goto a
	}
	aa = A
	ab = B
s:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	c = ab
a:
	bt = m.G1
	Fn9652(m, bt+17336, c, bt+2501)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	x = cz
	C = 0
t:
	if x == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= by {
		E = C
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		E = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	E = C
	goto d
m:
	if l2 < 2 {
		goto ad
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto e
R:
	aj = l2
	goto S
W:
	bO = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bO == 0 {
		goto X
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bP == 0 {
		goto Y
	}
	ao = v + 4
	if ao != 2 {
		u = u + 16
		v = ao
		goto V
	}
	goto e
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 17345
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 21920
	bQ = m.G12
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, F+104287, b)
	a = m.M
	goto g
Z:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto u
	}
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, at, bW)
	a = m.M
	if bX != 0 {
		goto ag
	}
	c = 272
	goto a
u:
	au = Fn9665(m, X)
	a = m.M
	if au != 0 {
		k = au
		goto p
	}
	c = 272
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
aa:
	b1 = m.Env.PyObject_GetAttr(m, k, av)
	a = m.M
	r = b1
	goto ab
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	az = m.Env.PySequence_Contains(m, r, j)
	a = m.M
	if !(0 <= az) {
		A = r
		B = 272
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if az != 1 {
		goto ah
	}
	s = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if s != 0 {
		goto ai
	}
	c = 273
	goto a
x:
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bn {
		c = J
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bo
	if bo == 0 {
		aa = I
		ab = J
		goto s
	}
	c = J
	goto a
h:
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if bk <= 1073741823 {
		goto aj
	}
	c = 275
	goto a
c:
	bh = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bi {
		x = j
		C = bh
		goto t
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi + 1
	x = j
	C = bj
	goto t
y:
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto c
ah:
	aO = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[96])))
	Y = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[97])))
	ce = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cd, Y, ce)
	a = m.M
	if z == 0 {
		goto ak
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		l = z
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aP + 1
	l = z
z:
	ci = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[99])))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aT == 0 {
		goto al
	}
	ck = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l, aS)
	a = m.M
	f = ck
am:
	if f != 0 {
		goto an
	}
	o = 0
	h = l
	p = 274
	goto b
ai:
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	d = m.Env.PyNumber_Add(m, s, i)
	a = m.M
	if d == 0 {
		A = s
		B = 273
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	w = 273
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		o = 0
		h = d
		p = w
		goto b
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[100])))
	b4 = m.G10
	b5 = m.Env.PyDict_SetItem(m, e, b3, b4)
	a = m.M
	if b5 < 0 {
		o = e
		h = d
		p = w
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+64))
	if aF == 0 {
		goto ap
	}
	b7 = m.G1
	b8 = m.Env.Py_EnterRecursiveCall(m, b7+11065)
	a = m.M
	if b8 != 0 {
		o = e
		h = d
		p = w
		goto b
	}
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, j, d, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		G = aG
		goto B
	}
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 != 0 {
		o = e
		h = d
		p = w
		goto b
	}
	ca = m.G1
	cb = m.G19
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	m.Env.PyErr_SetString(m, cc, ca+43629)
	a = m.M
	o = e
	h = d
	p = w
	goto b
B:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto D
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aN
	if aN == 0 {
		bg = G
		goto y
	}
	goto c
ap:
	aH = m.Env.PyObject_Call(m, j, d, e)
	a = m.M
	if aH == 0 {
		o = e
		h = d
		p = w
		goto b
	}
	G = aH
	goto B
ak:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto E
	}
	cf = m.G16
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aQ, cg)
	a = m.M
	if ch != 0 {
		goto aq
	}
	c = 274
	goto a
E:
	aR = Fn9665(m, Y)
	a = m.M
	if aR != 0 {
		l = aR
		goto z
	}
	c = 274
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
al:
	cl = m.Env.PyObject_GetAttr(m, l, aS)
	a = m.M
	f = cl
	goto am
an:
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	g = m.Env.PyObject_VectorcallMethod(m, cn, b+56, int32(-2147483646), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto l
	}
	Z = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		aZ = Z
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY
as:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		c = 274
		goto a
	}
	co = m.G9
	if g == co {
		goto G
	}
	cp = m.G10
	if g == cp {
		goto G
	}
	cq = m.G5
	if g != cq {
		goto at
	}
G:
	cr = m.G9
	a2 = base.B2i32(g == cr)
au:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	if a2 != 0 {
		goto c
	}
	t = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if t != 0 {
		goto av
	}
	c = 275
	goto a
at:
	a1 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= a1 {
		a2 = a1
		goto au
	}
	I = g
	J = 274
	goto x
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a5 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	n = m.Env.PyNumber_Add(m, t, i)
	a = m.M
	if n == 0 {
		I = t
		J = 275
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	cs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cs)+64))
	if a8 == 0 {
		goto ax
	}
	ct = m.G1
	cu = m.Env.Py_EnterRecursiveCall(m, ct+11065)
	a = m.M
	if cu != 0 {
		goto h
	}
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, j, n, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a9 != 0 {
		H = a9
		goto J
	}
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv != 0 {
		goto h
	}
	cw = m.G1
	cx = m.G19
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.Env.PyErr_SetString(m, cy, cw+43629)
	a = m.M
	goto h
J:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		goto c
	}
	bg = H
	goto y
ax:
	ba = 0
	bb = m.Env.PyObject_Call(m, j, n, ba)
	a = m.M
	if bb == ba {
		goto h
	}
	H = bb
	goto J
aj:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	bm = 275
	if bl != 0 {
		c = bm
		goto a
	}
	aa = n
	ab = bm
	goto s
}
func Fn10290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, U, bw, z, V, G, W, H, X, I, bx, by, J, Y, K int32
	var Z, A, bz, bA, bB, L, bC, bD, aa, N, O, ab, bE, ac, ad, P int32
	var q, r, bF, bG, bH, bI, ae, af, e, c, bJ, Q, bK, u, ag, ah int32
	var bL, bM, bN, ai, n, aj, ak, al, bO, am, bP, an, bQ, bR, i, bS int32
	var ao, bT, ap, bU, bV, aq, ar, as, bW, at, bX, au, bY, bZ, j, b0 int32
	var av, b1, aw, b2, b3, ax, ay, az, b4, aA, b5, aB, b6, b7, k, b8 int32
	var aC, b9, aD, ca, cb, aE, aF, aG, o, cc, aH, cd, aI, ce, cf, aJ int32
	var aK, aL, l, cg, aM, ch, aN, aO, aP, ci, cj, ck, aQ, cl, aR, cm int32
	var cn, aS, aT, aU, aV, co, R, cp, v, aW, aX, cq, cr, cs, aY, f int32
	var ct, cu, S, T, aZ, a0, a1, a2, s, a3, w, a4, a5, p, a6, a7 int32
	var a8, a9, cv, ba, cw, bb, cx, cy, bc, bd, be, bf, bg, bh, bi, g int32
	var h, bj, bk, d, bl, t, B, bm, bn, C, bo, bp, x, D, cz, cA int32
	var cB, E, bq, br, F, bs, bt, bu, y int32
	var cC int64
	_, _ = bB, cB
	bv = m.G0
	b = bv - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	U = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	cC = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	if l3 == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto l
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto m
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21920
	bz = m.G12
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, A+104287, b)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bu = m.G1
	Fn10080(m, bu+79592, 963, bu+2360)
	a = m.M
	y = 0
g:
	m.G0 = b + 80
	return y
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bq {
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = br
	if br != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 21920
	cz = m.G12
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, D+104287, b+32)
	a = m.M
	goto e
E:
	x = q + 2
	goto c
F:
	x = q + 3
	goto c
h:
	af = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[104])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[105])))
	bK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, Q, bK)
	a = m.M
	if u == 0 {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		n = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
	n = u
n:
	aj = m.Env.PyObject_IsInstance(m, e, n)
	a = m.M
	if aj != -1 {
		goto H
	}
	g = 964
	h = n
b:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		d = g
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = g
a:
	bl = m.G1
	Fn10080(m, bl+79592, d, bl+2360)
	a = m.M
	t = 0
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		y = t
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		y = t
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		y = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	y = t
	goto g
p:
	aa = (2 - l2) & 3
	if aa == 0 {
		P = l2
		goto I
	}
	N = l2
	O = b + 72 + l2<<2
	ab = aa
J:
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if bE == 0 {
		x = N
		goto c
	}
	ac = N + 1
	ad = ab + -1
	if ad != 0 {
		N = ac
		O = O + 4
		ab = ad
		goto J
	}
	P = ac
I:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = P
	r = b + 72 + P<<2
K:
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if bF == 0 {
		x = q
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bG != 0 {
		goto L
	}
	x = q + 1
	goto c
B:
	L = 0
	bC = m.G1
	bD = Fn10172(m, l3, V, b+56, L, b+72, l2, z, bC+80351, L)
	a = m.M
	if bD < L {
		goto e
	}
	goto p
l:
	if l2 != 2 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto h
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	bx = m.G1
	by = Fn10172(m, l3, V, b+56, I, b+72, l2, z, bx+80351, I)
	a = m.M
	if by < I {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto m
L:
	bH = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bH == 0 {
		goto E
	}
	bI = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bI == 0 {
		goto F
	}
	ae = q + 4
	if ae != 2 {
		q = ae
		r = r + 16
		goto K
	}
	goto h
G:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto q
	}
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, ah, bM)
	a = m.M
	if bN != 0 {
		goto Q
	}
	d = 964
	goto a
q:
	ai = Fn10099(m, Q)
	a = m.M
	if ai != 0 {
		n = ai
		goto n
	}
	d = 964
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
H:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if aj == 0 {
		goto R
	}
	bO = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[106])))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if an == 0 {
		goto S
	}
	bQ = m.T0[an].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	i = bQ
T:
	if i != 0 {
		goto U
	}
	d = 965
	goto a
d:
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		t = bg
		goto o
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	t = bi
	goto o
s:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto d
R:
	o = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if o != 0 {
		goto V
	}
	d = 969
	goto a
S:
	bR = m.Env.PyObject_GetAttr(m, e, am)
	a = m.M
	i = bR
	goto T
U:
	bS = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[106])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if ap == 0 {
		goto W
	}
	bU = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, i)
	a = m.M
	aq = bU
X:
	if 0 <= aq {
		goto Y
	}
	g = 965
	h = i
	goto b
W:
	bV = m.Env.PyObject_SetAttr(m, c, ao, i)
	a = m.M
	aq = bV
	goto X
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	bW = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[107])))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if au == 0 {
		goto Z
	}
	bY = m.T0[au].(func(*base.Module, int32, int32) int32)(m, e, at)
	a = m.M
	j = bY
aa:
	if j != 0 {
		goto ab
	}
	d = 966
	goto a
Z:
	bZ = m.Env.PyObject_GetAttr(m, e, at)
	a = m.M
	j = bZ
	goto aa
ab:
	b0 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[107])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b1)+76))
	if aw == 0 {
		goto ac
	}
	b2 = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, j)
	a = m.M
	ax = b2
ad:
	if 0 <= ax {
		goto ae
	}
	g = 966
	h = j
	goto b
ac:
	b3 = m.Env.PyObject_SetAttr(m, c, av, j)
	a = m.M
	ax = b3
	goto ad
ae:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	b4 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[108])))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aB == 0 {
		goto af
	}
	b6 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	k = b6
ag:
	if k != 0 {
		goto ah
	}
	d = 967
	goto a
af:
	b7 = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	k = b7
	goto ag
ah:
	b8 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[108])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aD == 0 {
		goto ai
	}
	ca = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aC, k)
	a = m.M
	aE = ca
aj:
	if 0 <= aE {
		goto ak
	}
	g = 967
	h = k
	goto b
ai:
	cb = m.Env.PyObject_SetAttr(m, c, aC, k)
	a = m.M
	aE = cb
	goto aj
ak:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG == 0 {
		bf = k
		goto s
	}
	goto d
V:
	cc = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[106])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if aI == 0 {
		goto al
	}
	ce = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, c, aH, o)
	a = m.M
	aJ = ce
am:
	if 0 <= aJ {
		goto an
	}
	g = 969
	h = o
	goto b
al:
	cf = m.Env.PyObject_SetAttr(m, c, aH, o)
	a = m.M
	aJ = cf
	goto am
an:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	l = m.Env.PyList_New(m, int32(2))
	a = m.M
	if l == 0 {
		d = 970
		goto a
	}
	cg = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aM {
		goto ao
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aM + 1
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		goto ap
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = aP + 1
ap:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cj
	ck = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[107])))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if aR == 0 {
		goto aq
	}
	cm = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aQ, l)
	a = m.M
	aS = cm
ar:
	if 0 <= aS {
		goto as
	}
	g = 970
	h = l
	goto b
aq:
	cn = m.Env.PyObject_SetAttr(m, c, aQ, l)
	a = m.M
	aS = cn
	goto ar
as:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aV = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[104])))
	R = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[109])))
	cp = *(*int32)(unsafe.Add(a, uint32(R)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, co, R, cp)
	a = m.M
	if v == 0 {
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		f = v
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aW + 1
	f = v
x:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cu = m.G21
	if ct == cu {
		goto au
	}
	s = 0
	a3 = b + 60
	w = f
	a4 = -2147483648
av:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	p = Fn10092(m, w, a3, a4)
	a = m.M
	if s == a5 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if p != 0 {
		goto aw
	}
	d = 971
	goto a
at:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto z
	}
	cq = m.G16
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aX, cr)
	a = m.M
	if cs != 0 {
		goto ax
	}
	d = 971
	goto a
z:
	aY = Fn10099(m, R)
	a = m.M
	if aY != 0 {
		f = aY
		goto x
	}
	d = 971
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
au:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aZ + 1
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a0 + 1
az:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	s = T
	a3 = b + 56
	w = S
	a4 = 1
	goto av
aw:
	cv = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[108])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if bb == 0 {
		goto aA
	}
	cx = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, p)
	a = m.M
	bc = cx
aB:
	if 0 <= bc {
		goto aC
	}
	g = 971
	h = p
	goto b
aA:
	cy = m.Env.PyObject_SetAttr(m, c, ba, p)
	a = m.M
	bc = cy
	goto aB
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		goto d
	}
	bf = p
	goto s
}
func Fn10875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, bJ, c, bK, Y, Z, av, aa, bL, bM, p, H, bN, bO, bP, I int32
	var aw, t, bQ, ax, bR, ay, bS, J, bT, bU, bV, az, aA, bW, n, aB int32
	var b, K, aC, aD, aE, aF, bX, bY, h, aG, aH, ab, bZ, b0, b1, b2 int32
	var aI, aJ, aK, aL, aM, aN, b3, b4, i, aO, aP, b5, b6, b7, b8, aQ int32
	var aR, aS, aT, b9, ca, aU, cb, d, aV, aW, cc, q, cd, aX, ce, u int32
	var ac, aY, ad, aZ, a0, a1, a2, v, a3, ae, af, ag, cf, cg, ah, a4 int32
	var ch, ci, cj, ck, ai, cl, w, L, cm, cn, co, a5, r, cp, cq, x int32
	var N, a6, cr, cs, y, a7, a8, aj, a9, ba, bb, bc, bd, O, be, bf int32
	var bg, bh, bi, ct, cu, z, bj, P, bk, cv, j, cw, bl, cx, ak, cy int32
	var bm, k, cz, cA, cB, cC, cD, Q, bn, bo, cE, A, al, bp, am, bq int32
	var br, bs, bt, B, bu, an, ao, ap, cF, cG, aq, bv, cH, cI, C, cJ int32
	var cK, D, bw, R, bx, cL, cM, by, cN, cO, E, ar, bz, bA, bB, S int32
	var T, U, e, f, bC, cP, g, bD, bE, as, V, at, W, bF, o, l int32
	var X, bG, bH, bI, F, G int32
	var cQ int64
	var s float64
	_, _ = bP, bV
	au = 0
	bJ = m.G0
	c = bJ - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	bK = m.G1
	cQ = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cQ
	if l3 == au {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto c
	}
	if Y == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 6143
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J + 104833
	bT = m.G12
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, J+104287, c)
	a = m.M
c:
	bI = m.G1
	Fn10711(m, bI+6073, 197, bI+2414)
	a = m.M
	F = 0
	G = c
e:
	m.G0 = G + 64
	return F
s:
	if n == 0 {
		goto f
	}
	aB = 0
	b = Fn10866(m, n, 1, aB)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if b == aB {
		goto O
	}
	if 1073741823 < K {
		goto t
	}
	aC = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aD = m.G5
	if b == aD {
		g = aD
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 1
P:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aF
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	h = m.Env.PyObject_VectorcallMethod(m, bY, c+56, int32(-2147483647), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	ab = 201
	if h == 0 {
		e = b
		f = ab
		goto a
	}
	bZ = m.G9
	if h == bZ {
		goto v
	}
	b0 = m.G10
	if h == b0 {
		goto v
	}
	b1 = m.G5
	if h != b1 {
		goto Q
	}
v:
	b2 = m.G9
	aJ = base.B2i32(h == b2)
R:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if aJ == 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aM {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 1
S:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aN
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	i = m.Env.PyObject_VectorcallMethod(m, b4, c+56, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	if i == 0 {
		e = b
		f = ab
		goto a
	}
	b5 = m.G9
	if i == b5 {
		goto z
	}
	b6 = m.G10
	if i == b6 {
		goto z
	}
	b7 = m.G5
	if i != b7 {
		goto T
	}
z:
	b8 = m.G9
	aR = base.B2i32(i == b8)
U:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if aR == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ca = m.G28
	if b9 != ca {
		goto V
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		d = b
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aU + 1
	d = b
B:
	if d != 0 {
		goto W
	}
	e = b
	f = 202
a:
	bC = m.G1
	Fn10711(m, bC+6073, f, bC+2414)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	as = cP
	V = 0
	at = e
	W = c
X:
	if 1073741823 < as {
		o = V
		l = W
		goto g
	}
	bF = as + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bF
	if bF != 0 {
		o = V
		l = W
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	o = V
	l = W
g:
	X = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if X == 0 {
		F = o
		G = l
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		F = o
		G = l
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		F = o
		G = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	F = o
	G = l
	goto e
Y:
	bW = m.Env.PyObject_GetAttr(m, t, ax)
	a = m.M
	n = bW
	goto s
Z:
	if p == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
m:
	bQ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[113])))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ay == 0 {
		goto Y
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, t, ax)
	a = m.M
	n = bS
	goto s
q:
	if l2 != 1 {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	t = I
	goto m
r:
	aa = 0
	bL = m.G1
	bM = Fn10842(m, l3, l1+l2<<2, c+56, aa, c+52, l2, Y, bL+6143, aa)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bM < aa {
		goto Z
	}
	if l2 != 0 {
		t = p
		goto m
	}
	if p != 0 {
		t = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H + 6143
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H + 104833
	bN = m.G12
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, H+104287, c+32)
	a = m.M
	goto c
M:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	goto r
b:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		o = g
		l = c
		goto g
	}
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	as = bE
	V = g
	at = g
	W = c
	goto X
n:
	e = d
	f = 205
	goto a
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	e = T
	f = U
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cM
	by = 206
	cN = m.G22
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	E = Fn10701(m, cO, c+60, -2147483647)
	a = m.M
	if E != 0 {
		goto ac
	}
	e = d
	f = by
	goto a
i:
	cv = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[115])))
	cw = m.G5
	if j == cw {
		goto C
	}
	if d == j {
		g = d
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = m.G29
	if bl != cx {
		goto ad
	}
	s = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(ak) {
		goto ae
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if base.F64_le(s, base.F64_convert_i32_s(cy*(1-ak&3))) != 0 {
		g = d
		goto b
	}
	goto d
D:
	if bk == 0 {
		goto d
	}
	goto i
j:
	bk = base.B2i32(P < 1)
	goto D
o:
	if z == 0 {
		goto i
	}
	if u&2 != 0 {
		goto af
	}
	bj = z
ag:
	P = bj
	goto j
ah:
	ct = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = ct - cu
	goto o
ai:
	if 1073741823 < N {
		e = b
		f = w
		goto a
	}
	bh = N + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	bi = 204
	if bh == 0 {
		S = r
		T = b
		U = bi
		goto h
	}
	e = b
	f = bi
	goto a
E:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		e = b
		f = ab
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bf
	bg = 201
	if bf == 0 {
		S = O
		T = b
		U = bg
		goto h
	}
	e = b
	f = bg
	goto a
f:
	bd = m.G1
	Fn10711(m, bd+6073, 199, bd+2414)
	a = m.M
	o = 0
	l = c
	goto g
O:
	if 1073741823 < K {
		goto f
	}
	bc = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
Q:
	aI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aI < 0 {
		O = h
		goto E
	}
	aJ = aI
	goto R
x:
	cl = m.G1
	w = 204
	L = m.Env.PyObject_Repr(m, b)
	a = m.M
	if L == 0 {
		e = b
		f = w
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[116])))
	cn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	co = m.G27
	if cn == co {
		r = L
		goto aj
	}
	a5 = Fn10877(m, L, cm)
	a = m.M
	if a5 == 0 {
		e = b
		f = w
		goto a
	}
	r = a5
aj:
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[117])))
	x = m.Env.PyUnicode_Concat(m, cq, r)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if x == 0 {
		goto ai
	}
	if 1073741823 < N {
		goto F
	}
	a6 = N + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = x
	cr = m.G22
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	y = Fn10701(m, cs, c+60, -2147483647)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	if y == 0 {
		e = b
		f = w
		goto a
	}
	aj = 0
	Fn10744(m, y, aj, aj, aj)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		e = b
		f = w
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	bb = 204
	if ba == 0 {
		S = y
		T = b
		U = bb
		goto h
	}
	e = b
	f = bb
	goto a
T:
	aQ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aQ < 0 {
		O = i
		goto E
	}
	aR = aQ
	goto U
V:
	cb = m.Env.PyNumber_Long(m, b)
	a = m.M
	d = cb
	goto B
W:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		goto H
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
H:
	cc = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[118])))
	cd = m.G5
	if q == cd {
		goto I
	}
	if q == d {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G28
	if aX != ce {
		goto ak
	}
	u = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u != ac {
		goto al
	}
	v = int32(uint32(u) >> 3)
am:
	if v == 0 {
		goto i
	}
	if v == 1 {
		goto ah
	}
	a3 = v<<2 + 8
	ae = q + a3
	af = v
	ag = d + a3
an:
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = cf - cg
	if uint32(af) < 2 {
		z = ah
		goto o
	}
	a4 = -4
	if ah == 0 {
		ae = ae + a4
		af = af + -1
		ag = ag + a4
		goto an
	}
	z = ah
	goto o
J:
	if 0 <= ai {
		bk = ai
		goto D
	}
	goto n
I:
	cj = m.Env.PyObject_RichCompare(m, q, d, int32(1))
	a = m.M
	ck = Fn10856(m, cj)
	a = m.M
	ai = ck
	goto J
ak:
	ch = m.G29
	if aX != ch {
		goto I
	}
	ci = Fn10876(m, q, d)
	a = m.M
	ai = ci
	goto J
al:
	aY = 3
	ad = u & aY
	aZ = ac & aY
	if !(uint32(ad) <= uint32(aZ)) {
		P = -1
		goto j
	}
	if !(uint32(aZ) <= uint32(ad)) {
		P = 1
		goto j
	}
	a0 = 3
	a1 = int32(uint32(u) >> (uint(a0) % 32))
	a2 = (a1 - int32(uint32(ac)>>(uint(a0)%32))) * (1 - ad)
	if a2 != 0 {
		P = a2
		goto j
	}
	v = a1
	goto am
af:
	bj = 0 - z
	goto ag
K:
	if bx != 0 {
		g = d
		goto b
	}
	goto d
k:
	bx = base.B2i32(R < 1)
	goto K
p:
	if D == 0 {
		g = d
		goto b
	}
	if A&2 != 0 {
		goto ao
	}
	bw = D
ap:
	R = bw
	goto k
aq:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	D = cJ - cK
	goto p
l:
	if C < 0 {
		goto n
	}
	bx = C
	goto K
C:
	cH = m.Env.PyObject_RichCompare(m, d, j, int32(1))
	a = m.M
	cI = Fn10856(m, cH)
	a = m.M
	C = cI
	goto l
ad:
	cE = m.G28
	if bl != cE {
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if A != al {
		goto ar
	}
	B = int32(uint32(A) >> 3)
as:
	if B == 0 {
		g = d
		goto b
	}
	if B == 1 {
		goto aq
	}
	bu = B<<2 + 8
	an = d + bu
	ao = B
	ap = j + bu
at:
	cF = *(*int32)(unsafe.Add(a, uint32(an)))
	cG = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = cF - cG
	if uint32(ao) < 2 {
		D = aq
		goto p
	}
	bv = -4
	if aq == 0 {
		an = an + bv
		ao = ao + -1
		ap = ap + bv
		goto at
	}
	D = aq
	goto p
ae:
	if uint64(base.I64_reinterpret_f64(s)<<1) < 18437736874454810624 {
		goto au
	}
	if base.F64_le(s, float64(0)) != 0 {
		g = d
		goto b
	}
	goto d
au:
	bm = ak & 3
	if base.F64_ge(s, float64(0)) == 0 {
		goto av
	}
	if 1 < uint32(bm) {
		goto d
	}
	if base.F64_lt(s, float64(1.073741824e+09)) != 0 {
		g = d
		goto b
	}
aw:
	k = m.Env.PyObject_RichCompare(m, d, j, int32(1))
	a = m.M
	if k == 0 {
		goto n
	}
	cz = m.G9
	if k == cz {
		goto L
	}
	cA = m.G10
	if k == cA {
		goto L
	}
	cB = m.G5
	if k != cB {
		goto ax
	}
L:
	cC = m.G9
	Q = base.B2i32(k == cC)
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		C = Q
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		C = Q
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	C = Q
	goto l
av:
	if bm == 0 {
		g = d
		goto b
	}
	if base.F64_gt(s, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto aw
ax:
	cD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	Q = cD
	goto ay
ar:
	bp = 3
	am = A & bp
	bq = al & bp
	if !(uint32(am) <= uint32(bq)) {
		R = -1
		goto k
	}
	if !(uint32(bq) <= uint32(am)) {
		R = 1
		goto k
	}
	br = 3
	bs = int32(uint32(A) >> (uint(br) % 32))
	bt = (bs - int32(uint32(al)>>(uint(br)%32))) * (1 - am)
	if bt != 0 {
		R = bt
		goto k
	}
	B = bs
	goto as
ao:
	bw = 0 - D
	goto ap
ac:
	ar = 0
	Fn10744(m, E, ar, ar, ar)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if !(bz <= 1073741823) {
		e = d
		f = by
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	bB = 206
	if bA != 0 {
		e = d
		f = bB
		goto a
	}
	S = E
	T = d
	U = bB
	goto h
}
func Fn10904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, aI, bY, an, ao, aJ, ap, aK, aq, bZ, b0, aL, b1, V, aM int32
	var ar, b2, W, b3, b4, b5, X, aN, aO, Y, aP, as, at, aQ, b6, Z int32
	var aR, G, aS, f, g, aT, aU, z, b7, aV, aW, aX, b8, b9, ca, aa int32
	var aY, aZ, a0, au, a1, a2, q, ab, d, a3, cb, cc, H, cd, ce, c int32
	var a4, a5, a6, a7, a8, a9, cf, n, cg, ba, ch, av, ci, bb, o, cj int32
	var ck, cl, cm, cn, ac, bc, bd, co, I, aw, be, ax, bf, bg, bh, bi int32
	var J, bj, bk, ay, az, aA, cp, cq, aB, bl, cr, cs, K, ct, cu, L int32
	var bm, ad, bn, bo, bp, bq, br, cv, bs, bt, aC, ae, bu, p, bv, bw int32
	var N, bx, by, e, bz, aD, cw, bA, cx, O, cy, A, bB, bC, bD, aE int32
	var cz, aF, aG, bE, P, cA, aH, bF, bG, af, cB, cC, cD, cE, cF, bH int32
	var B, r, C, D, E, bI, bJ, ag, ah, ai, aj, ak, bK, bL, s, t int32
	var u, v, w, x, bM, bN, cG, cH, cI, cJ, cK, h, i, j, k, l int32
	var bO, Q, y, R, S, bP, bQ, bR, bS, al, bT, bU, am, bV, bW, T int32
	var U int32
	var cL int64
	var F float64
	_, _, _, _, _ = b5, b7, ca, cF, cK
	bX = m.G0
	b = bX - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aI = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	cL = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	if l3 == 0 {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto j
	}
	if an == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 68577
	b7 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	aV = z + 5130
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 1 {
		goto O
	}
	aW = 2
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	if l2 < 1 {
		goto Q
	}
	aX = z + 21920
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	b8 = m.G12
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, z+104287, b)
	a = m.M
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
k:
	a0 = m.G1
	Fn10711(m, a0+68564, 501, a0+2414)
	a = m.M
	T = b
	U = 0
f:
	m.G0 = T + 112
	return U
w:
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
	if Q == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if al == 0 {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(y)+92))
	if am == 0 {
		T = y
		U = S
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bV {
		T = y
		U = S
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bW
	if bW != 0 {
		T = y
		U = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	T = y
	U = S
	goto f
a:
	bO = m.G1
	Fn10711(m, bO+68564, i, bO+2414)
	a = m.M
	Q = h
	y = j
	R = k
	S = l
	goto w
S:
	au = 0
	a1 = m.Env.PyLong_FromSsize_t(m, aT)
	a = m.M
	if a1 == au {
		h = au
		i = aS
		j = b
		k = au
		l = f
		goto a
	}
	a2 = 0
	q = a2
	ab = a2
	d = a1
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb+596568+ab)))
	if 1073741823 < a3 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a3 + 1
U:
	H = m.Env.PyUnicode_FromOrdinal(m, cc)
	a = m.M
	if H != 0 {
		goto V
	}
	ag = q
	ah = 504
	ai = d
	aj = g
	ak = 0
W:
	bK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bK {
		s = ag
		t = ah
		u = b
		v = ai
		w = f
		x = ak
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bL
	if bL != 0 {
		s = ag
		t = ah
		u = b
		v = ai
		w = f
		x = ak
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	s = ag
	t = ah
	u = b
	v = ai
	w = f
	x = ak
o:
	if x == 0 {
		h = s
		i = t
		j = u
		k = v
		l = w
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		h = s
		i = t
		j = u
		k = v
		l = w
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		h = s
		i = t
		j = u
		k = v
		l = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = s
	i = t
	j = u
	k = v
	l = w
	goto a
g:
	aS = 502
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aT = m.Env.PyObject_Size(m, g)
	a = m.M
	if aT != -1 {
		goto S
	}
	aU = 0
	h = aU
	i = aS
	j = b
	k = aU
	l = f
	goto a
t:
	switch l2 + -1 {
	case 0:
		as = 0
		goto x
	case 1:
		goto X
	default:
		goto L
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aO
	if aO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
u:
	aq = 0
	bZ = m.G1
	b0 = Fn10842(m, l3, l1+l2<<2, b+96, aq, b+88, l2, an, bZ+68577, aq)
	a = m.M
	if b0 < aq {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aL != 0 {
		ar = aL
		goto Y
	}
	b1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[118])))
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aM {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	ar = V
Y:
	if l2 != 0 {
		G = ar
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b2 != 0 {
		G = ar
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W + 68577
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W + 104833
	b3 = m.G12
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, W+104287, b+64)
	a = m.M
	goto j
v:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aK {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aK + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	goto u
K:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aJ + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	goto v
x:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aQ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aQ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	if as != 0 {
		G = as
		goto g
	}
	b6 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[118])))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	G = Z
	goto g
X:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	as = Y
	goto x
M:
	aV = z + 5883
	goto N
O:
	aW = 1
	goto P
Q:
	aX = z + 104833
	goto R
y:
	cG = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cG
	cH = m.G1
	cI = m.G12
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+61493, b+32)
	a = m.M
	h = c
	i = 507
	j = b
	k = e
	l = f
	goto a
d:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto z
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if D == 0 {
		s = c
		t = B
		u = b
		v = C
		w = f
		x = E
		goto o
	}
	ag = c
	ah = B
	ai = C
	aj = D
	ak = E
	goto W
af:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bz)+56))
	if aD == 0 {
		goto y
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if cw == 0 {
		goto y
	}
	bA = 507
	cx = m.G5
	O = m.Env.PySlice_New(m, G, e, cx)
	a = m.M
	if O == 0 {
		h = c
		i = bA
		j = b
		k = e
		l = f
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	A = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, g, O)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		goto A
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	if A == 0 {
		h = c
		i = bA
		j = b
		k = e
		l = f
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bD)+56))
	if aE == 0 {
		goto B
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if cz == 0 {
		goto B
	}
	aF = 507
	aG = 0
	bE = m.G5
	P = m.Env.PySlice_New(m, e, bE, bE)
	a = m.M
	if P != 0 {
		goto ag
	}
	B = aF
	r = A
	C = e
	D = 0
	E = aG
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	c = m.Env.PyObject_VectorcallMethod(m, ce, b+96, int32(-2147483645), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	if c == 0 {
		h = q
		i = 504
		j = b
		k = d
		l = f
		goto a
	}
	if q == 0 {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a8 {
		goto p
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	if a9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	cf = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[118])))
	cg = m.G5
	if n == cg {
		goto E
	}
	if c == n {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = m.G29
	if ba != ch {
		goto ah
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 15 < uint32(av) {
		goto ai
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if base.F64_ge(F, base.F64_convert_i32_s(ci*(1-av&3))) == 0 {
		e = d
		goto c
	}
b:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + 1
aj:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
ak:
	bq = Fn10905(m, c, d)
	a = m.M
	if 0 <= bq {
		goto al
	}
	B = 506
	r = c
	C = d
	D = 0
	E = d
	goto d
c:
	if uint32(ab) < 8 {
		q = c
		ab = ab + 4
		d = e
		goto T
	}
	goto af
F:
	if bn == 0 {
		e = d
		goto c
	}
	goto b
h:
	bn = int32(uint32(ad^-1) >> 31)
	goto F
q:
	if L == 0 {
		goto b
	}
	if I&2 != 0 {
		goto am
	}
	bm = L
an:
	ad = bm
	goto h
ao:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	L = ct - cu
	goto q
i:
	if 0 <= K {
		bn = K
		goto F
	}
	h = c
	i = 505
	j = b
	k = d
	l = f
	goto a
E:
	cr = m.Env.PyObject_RichCompare(m, c, n, int32(5))
	a = m.M
	cs = Fn10856(m, cr)
	a = m.M
	K = cs
	goto i
ah:
	co = m.G28
	if ba != co {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if I != aw {
		goto ap
	}
	J = int32(uint32(I) >> 3)
aq:
	if J == 0 {
		goto b
	}
	if J == 1 {
		goto ao
	}
	bj = J << 2
	bk = 8
	ay = c + bj + bk
	az = J
	aA = n + bj + bk
ar:
	cp = *(*int32)(unsafe.Add(a, uint32(ay)))
	cq = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = cp - cq
	if uint32(az) < 2 {
		L = aB
		goto q
	}
	bl = -4
	if aB == 0 {
		ay = ay + bl
		az = az + -1
		aA = aA + bl
		goto ar
	}
	L = aB
	goto q
ai:
	if uint64(base.I64_reinterpret_f64(F)<<1) < 18437736874454810624 {
		goto as
	}
	if base.F64_ge(F, float64(0)) != 0 {
		goto b
	}
	e = d
	goto c
as:
	bb = av & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto at
	}
	if 1 < uint32(bb) {
		goto b
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		e = d
		goto c
	}
au:
	o = m.Env.PyObject_RichCompare(m, c, n, int32(5))
	a = m.M
	if o != 0 {
		goto av
	}
	h = c
	i = 505
	j = b
	k = d
	l = f
	goto a
at:
	if bb == 0 {
		e = d
		goto c
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto au
av:
	cj = m.G9
	if o == cj {
		goto G
	}
	ck = m.G10
	if o == ck {
		goto G
	}
	cl = m.G5
	if o != cl {
		goto aw
	}
G:
	cm = m.G9
	ac = base.B2i32(o == cm)
ax:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		K = ac
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		K = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	K = ac
	goto i
aw:
	cn = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	ac = cn
	goto ax
ap:
	be = 3
	ax = I & be
	bf = aw & be
	if !(uint32(ax) <= uint32(bf)) {
		ad = -1
		goto h
	}
	if !(uint32(bf) <= uint32(ax)) {
		ad = 1
		goto h
	}
	bg = 3
	bh = int32(uint32(I) >> (uint(bg) % 32))
	bi = (bh - int32(uint32(aw)>>(uint(bg)%32))) * (1 - ax)
	if bi != 0 {
		ad = bi
		goto h
	}
	J = bh
	goto aq
am:
	bm = 0 - L
	goto an
al:
	if bq == 0 {
		goto ay
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
az:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = cv
	ae = c
aA:
	if 1073741823 < aC {
		p = ae
		goto r
	}
	bu = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		p = ae
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = ae
r:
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
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
	if N == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	e = p
	goto c
ay:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		p = d
		goto r
	}
	bt = bs + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	aC = bt
	ae = d
	goto aA
B:
	cB = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cB
	cC = m.G1
	cD = m.G12
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, cC+61493, b+48)
	a = m.M
	bH = 0
	B = 507
	r = A
	C = e
	D = bH
	E = bH
	goto d
ag:
	cA = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aH = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	if aH == 0 {
		B = aF
		r = A
		C = e
		D = 0
		E = aG
		goto d
	}
	af = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if af == 0 {
		B = aF
		r = A
		C = e
		D = aH
		E = aG
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = A
	Q = c
	y = b
	R = e
	S = af
	goto w
}
func Fn10912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bH, b, bI, T, U, ai, V, bJ, bK, o, J, bL, bM, bN, K int32
	var aj, f, ak, al, bO, bP, p, g, am, an, L, bQ, bR, bS, ao, ap int32
	var bT, bU, bV, bW, aq, ar, as, at, bX, au, bY, W, bZ, v, av, aw int32
	var b0, b1, b2, ax, b3, X, b4, w, ay, az, b5, b6, b7, aA, h, b8 int32
	var aB, b9, aC, ca, cb, j, N, aD, cc, cd, Y, Z, aE, aF, aG, aH int32
	var aI, r, x, aJ, e, aK, aL, aM, aN, aO, ce, aa, cf, y, aP, aQ int32
	var cg, ch, ci, aR, aS, aT, aU, k, cj, aV, ck, aW, cl, cm, q, aX int32
	var aY, aZ, a0, a1, a2, cn, co, a3, cp, cq, z, ab, a4, a5, a6, l int32
	var cr, a7, cs, a8, ct, cu, n, O, P, Q, a9, ba, bb, bc, cv, cw int32
	var ac, ad, bd, be, bf, bg, A, bh, s, bi, cx, cy, i, bj, bk, bl int32
	var bm, cz, cA, cB, cC, bn, bo, bp, bq, br, ae, cD, cE, bs, cF, cG int32
	var B, R, bt, bu, bv, af, ag, bw, bx, by, C, D, E, bz, bA, F int32
	var G, H, c, d, bB, t, u, bC, bD, S, bE, bF, bG, I int32
	var cH int64
	_, _ = bN, bS
	ah = 0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bI = m.G1
	cH = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	if l3 == ah {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 5278
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 104833
	bQ = m.G12
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, L+104287, b)
	a = m.M
b:
	bG = m.G1
	Fn10711(m, bG+5265, 546, bG+2414)
	a = m.M
	I = 0
d:
	m.G0 = b + 80
	return I
e:
	if t == 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		I = u
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		I = u
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		I = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = u
	goto d
a:
	bB = m.G1
	Fn10711(m, bB+5265, c, bB+2414)
	a = m.M
	t = d
	u = 0
	goto e
I:
	bT = m.G9
	if g == bT {
		goto n
	}
	bU = m.G10
	if g == bU {
		goto n
	}
	bV = m.G5
	if g != bV {
		goto J
	}
n:
	bW = m.G9
	ar = base.B2i32(g == bW)
K:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	bX = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[125])))
	if ar == 0 {
		goto L
	}
	bY = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[130])))
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, au, W, bZ)
	a = m.M
	if v == 0 {
		goto M
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		l = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = av + 1
	l = v
p:
	cr = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[131])))
	cs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a8 == 0 {
		goto N
	}
	ct = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l, a7)
	a = m.M
	n = ct
O:
	if n != 0 {
		goto P
	}
	O = 548
	P = 0
	Q = l
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a9 {
		c = O
		d = P
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba
	if ba == 0 {
		F = O
		G = P
		H = Q
		goto c
	}
	c = O
	d = P
	goto a
R:
	if o == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
g:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
S:
	al = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	p = 0
	g = m.Env.PyObject_VectorcallMethod(m, bP, b+64, int32(-2147483646), p)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g != 0 {
		goto I
	}
	c = 547
	d = p
	goto a
l:
	if l2 != 1 {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	f = K
	goto g
m:
	V = 0
	bJ = m.G1
	bK = Fn10842(m, l3, l1+l2<<2, b+64, V, b+60, l2, T, bJ+5278, V)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bK < V {
		goto R
	}
	if l2 != 0 {
		f = o
		goto g
	}
	if o != 0 {
		f = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 5278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 104833
	bL = m.G12
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, J+104287, b+32)
	a = m.M
	goto b
G:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto m
c:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c = F
	d = G
	goto a
h:
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		c = C
		d = D
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		c = C
		d = D
		goto a
	}
	F = C
	G = D
	H = E
	goto c
J:
	aq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aq {
		ar = aq
		goto K
	}
	C = 547
	D = 0
	E = g
	goto h
r:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		t = ag
		u = bw
		goto e
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	t = ag
	u = by
	goto e
P:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	cv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cw = m.G21
	if cv == cw {
		goto V
	}
	A = n
	bh = b + 68
	s = 0
	bi = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	i = Fn10701(m, A, bh, bi)
	a = m.M
	if s == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto t
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	if i != 0 {
		goto X
	}
	c = 548
	d = 0
	goto a
L:
	b3 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[126])))
	b4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, au, X, b4)
	a = m.M
	if w == 0 {
		goto Y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		h = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
	h = w
u:
	b8 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[127])))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aC == 0 {
		goto Z
	}
	ca = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, h, aB)
	a = m.M
	j = ca
aa:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto ab
	}
	if 1073741823 < N {
		goto v
	}
	aD = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cd = m.G21
	if cc == cd {
		goto ac
	}
	aI = b + 68
	r = 0
	x = j
	aJ = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	e = Fn10701(m, x, aI, aJ)
	a = m.M
	if r == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	if e != 0 {
		goto ae
	}
	c = 551
	d = 0
	goto a
M:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto x
	}
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aw, b1)
	a = m.M
	if b2 != 0 {
		goto af
	}
	c = 548
	d = p
	goto a
x:
	ax = Fn10718(m, W)
	a = m.M
	if ax != 0 {
		l = ax
		goto p
	}
	c = 548
	d = p
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
Y:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto y
	}
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, az, b6)
	a = m.M
	if b7 != 0 {
		goto ag
	}
	c = 551
	d = p
	goto a
y:
	aA = Fn10718(m, X)
	a = m.M
	if aA != 0 {
		h = aA
		goto u
	}
	c = 551
	d = p
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Z:
	cb = m.Env.PyObject_GetAttr(m, h, aB)
	a = m.M
	j = cb
	goto aa
k:
	cj = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[128])))
	ck = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aW == 0 {
		goto ah
	}
	cl = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, k, aV)
	a = m.M
	q = cl
ai:
	if q != 0 {
		goto aj
	}
	C = 552
	D = e
	E = k
	goto h
ab:
	if N <= 1073741823 {
		goto ak
	}
	c = 551
	d = p
	goto a
ac:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
al:
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
am:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aI = b + 64
	r = Z
	x = Y
	aJ = 2
	goto ad
ae:
	aO = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[125])))
	aa = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[126])))
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ce, aa, cf)
	a = m.M
	if y == 0 {
		goto an
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		k = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP + 1
	k = y
	goto k
an:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto A
	}
	cg = m.G16
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aQ, ch)
	a = m.M
	if ci != 0 {
		goto ao
	}
	c = 552
	d = e
	goto a
A:
	aR = Fn10718(m, aa)
	a = m.M
	if aR != 0 {
		k = aR
		goto k
	}
	c = 552
	d = e
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ak:
	aS = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	aT = 551
	aU = 0
	if aS != 0 {
		c = aT
		d = aU
		goto a
	}
	F = aT
	G = aU
	H = h
	goto c
ah:
	cm = m.Env.PyObject_GetAttr(m, k, aV)
	a = m.M
	q = cm
	goto ai
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	aZ = m.Env.PyObject_IsInstance(m, e, q)
	a = m.M
	if aZ == -1 {
		O = 552
		P = e
		Q = q
		goto Q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if aZ == 0 {
		ag = e
		goto r
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	a3 = 553
	cp = m.G22
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	z = Fn10701(m, cq, b+68, -2147483647)
	a = m.M
	if z == a2 {
		c = a3
		d = e
		goto a
	}
	ab = 0
	Fn10744(m, z, ab, ab, ab)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		c = a3
		d = e
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	a6 = 553
	if a5 == 0 {
		F = a6
		G = e
		H = z
		goto c
	}
	c = a6
	d = e
	goto a
N:
	cu = m.Env.PyObject_GetAttr(m, l, a7)
	a = m.M
	n = cu
	goto O
V:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bd {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bd + 1
ap:
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < be {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 1
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	A = ac
	bh = b + 64
	s = ad
	bi = 3
	goto W
X:
	cz = m.G9
	if i == cz {
		goto E
	}
	cA = m.G10
	if i == cA {
		goto E
	}
	cB = m.G5
	if i != cB {
		goto ar
	}
E:
	cC = m.G9
	bp = base.B2i32(i == cC)
as:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	if bp != 0 {
		ag = 0
		goto r
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	bs = 549
	cF = m.G22
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	B = Fn10701(m, cG, b+68, -2147483647)
	a = m.M
	if B == ae {
		c = bs
		d = ae
		goto a
	}
	R = 0
	Fn10744(m, B, R, R, R)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		c = bs
		d = R
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	bv = 549
	af = 0
	if bu == af {
		F = bv
		G = af
		H = B
		goto c
	}
	c = bv
	d = af
	goto a
ar:
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bn <= bo {
		bp = bo
		goto as
	}
	C = 548
	D = bn
	E = i
	goto h
}
func Fn11154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bD, d, bE, W, X, au, bF, bG, s, H, bH, bI, bJ, I, av int32
	var g, f, aw, J, bK, bL, bM, ax, ay, bN, az, bO, aA, bP, bQ, t int32
	var bR, bS, bT, aB, aC, aD, aE, bU, aF, bV, aG, bW, bX, c, aH, bY int32
	var Y, bZ, y, aI, aJ, b0, b1, b2, aK, i, b3, aL, b4, aM, b5, b6 int32
	var b, z, aN, aO, A, b7, aP, b8, b9, Z, aQ, ca, aa, aR, ab, j int32
	var cb, cc, cd, ce, cf, K, aS, aT, cg, aU, ch, L, ac, aV, aW, aX int32
	var aY, aZ, B, a0, ad, ae, af, ci, cj, ag, a1, ck, ah, a2, cl, ai int32
	var a3, aj, k, cm, cn, co, cp, cq, N, a4, a5, cr, cs, ct, cu, cv int32
	var a6, cw, cx, cy, cz, cA, a7, cB, cC, cD, cE, l, cF, cG, cH, cI int32
	var cJ, O, a8, a9, ak, al, q, ba, cK, cL, am, e, bb, bc, bd, be int32
	var cM, bf, cN, bg, cO, cP, n, cQ, bh, cR, bi, cS, cT, u, bj, bk int32
	var bl, cU, cV, cW, bm, bn, bo, bp, an, ao, ap, v, o, r, w, x int32
	var bq, br, bs, bt, P, Q, R, bu, bv, C, S, bw, bx, by, aq, cX int32
	var ar, T, U, as, bz, p, h, V, bA, bB, bC, D, E int32
	var cY int64
	var cZ, c0, F, G float64
	_, _ = bJ, bM
	at = 0
	bD = m.G0
	d = bD - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = at
	bE = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cY
	if l3 == at {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 94671
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J + 3020
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J + 104833
	bK = m.G12
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, J+104287, d)
	a = m.M
d:
	bC = m.G1
	Fn11017(m, bC+94661, 276, bC+2551)
	a = m.M
	D = 0
	E = d
h:
	m.G0 = E + 80
	return D
e:
	V = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if V == 0 {
		D = p
		E = h
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bA {
		D = p
		E = h
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bB
	if bB != 0 {
		D = p
		E = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	D = p
	E = h
	goto h
H:
	bN = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[135])))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aA == 0 {
		goto I
	}
	bP = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, g, az)
	a = m.M
	t = bP
J:
	if t != 0 {
		goto K
	}
	aB = 0
L:
	aC = 0
	v = aC
	o = aB
	r = f
	w = aC
	x = 277
g:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if o == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if v == 0 {
		C = w
		S = x
		goto k
	}
	P = v
	Q = w
	R = x
M:
	bu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bu {
		C = Q
		S = R
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bv
	if bv != 0 {
		C = Q
		S = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	C = Q
	S = R
k:
	bw = m.G1
	Fn11017(m, bw+94661, S, bw+2551)
	a = m.M
	if C != 0 {
		aq = C
		goto s
	}
	p = 0
	h = d
	goto e
N:
	if s == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
l:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto H
	}
	aw = m.G1
	Fn11017(m, aw+94661, 277, aw+2551)
	a = m.M
	p = 0
	h = d
	goto e
p:
	if l2 != 1 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < av {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = av + 1
O:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = I
	g = I
	goto l
q:
	bF = m.G1
	bG = Fn11118(m, l3, l1+l2<<2, d+64, d+76, l2, W, bF+94671)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if bG < 0 {
		goto N
	}
	if l2 != 0 {
		g = s
		goto l
	}
	if s != 0 {
		g = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H + 94671
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H + 3020
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = H + 104833
	bH = m.G12
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, H+104287, d+32)
	a = m.M
	goto d
F:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
P:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = X
	goto q
I:
	bQ = m.Env.PyObject_GetAttr(m, g, az)
	a = m.M
	t = bQ
	goto J
t:
	if 1073741823 < ar {
		p = T
		h = U
		goto e
	}
	bz = ar + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bz
	if bz != 0 {
		p = T
		h = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	p = T
	h = U
	goto e
s:
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = cX
	T = 0
	U = d
	as = aq
	goto t
u:
	by = m.G1
	Fn11017(m, by+94661, bx, by+2551)
	a = m.M
	aq = f
	goto s
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	bU = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[136])))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aG == 0 {
		goto R
	}
	bW = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, g, aF)
	a = m.M
	c = bW
S:
	if c != 0 {
		goto T
	}
	bx = 278
	goto u
K:
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[135])))
	bT = m.Env.PyDict_SetItem(m, f, bS, t)
	a = m.M
	if 0 <= bT {
		goto Q
	}
	aB = t
	goto L
R:
	bX = m.Env.PyObject_GetAttr(m, g, aF)
	a = m.M
	c = bX
	goto S
T:
	aH = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[137])))
	Y = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[138])))
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bY, Y, bZ)
	a = m.M
	if y == 0 {
		goto U
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		i = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aI + 1
	i = y
w:
	b3 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[139])))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aM == 0 {
		goto V
	}
	b5 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, i, aL)
	a = m.M
	b = b5
W:
	z = 278
	if b == 0 {
		an = i
		ao = c
		ap = z
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = m.G29
	if A != b7 {
		goto X
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = m.G29
	if aP != b8 {
		goto Y
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_eq(cZ, c0) != 0 {
		goto b
	}
	e = 1
a:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto y
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bd {
		goto z
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	if be != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
z:
	if e == 0 {
		goto i
	}
	cM = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[136])))
	cN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bg == 0 {
		goto Z
	}
	cO = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, g, bf)
	a = m.M
	n = cO
aa:
	if n != 0 {
		goto ab
	}
	bx = 281
	goto u
m:
	v = 0
	o = an
	r = ao
	w = f
	x = ap
	goto g
A:
	an = 0
	ao = c
	ap = 278
	goto m
U:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto ac
	}
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aJ, b1)
	a = m.M
	if b2 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aK = Fn11023(m, Y)
	a = m.M
	if aK == 0 {
		goto A
	}
	i = aK
	goto w
V:
	b6 = m.Env.PyObject_GetAttr(m, i, aL)
	a = m.M
	b = b6
	goto W
n:
	e = base.B2i32(am != 0)
	goto a
b:
	e = 0
	goto a
ad:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = cK - cL
	goto n
c:
	ba = 0
	if q < ba {
		v = b
		o = ba
		r = c
		w = f
		x = z
		goto g
	}
	e = q
	goto a
o:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	q = al
	goto c
f:
	l = m.Env.PyObject_RichCompare(m, c, b, int32(3))
	a = m.M
	if l != 0 {
		goto ae
	}
	v = b
	o = 0
	r = c
	w = f
	x = z
	goto g
X:
	cg = m.G28
	if A != cg {
		goto af
	}
	if c == b {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = m.G28
	if aU != ch {
		goto ag
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L != ac {
		goto ah
	}
	B = int32(uint32(L) >> 3)
ai:
	if B != 0 {
		goto aj
	}
	e = 0
	goto a
Y:
	b9 = m.G28
	if aP != b9 {
		goto f
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(Z) {
		goto ak
	}
	aQ = 1
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_eq(F, base.F64_convert_i32_s(ca*(aQ-Z&3))) != 0 {
		goto b
	}
	e = aQ
	goto a
ak:
	aa = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(F)<<1) {
		e = aa
		goto a
	}
	aR = Z & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto al
	}
	ab = 1
	if uint32(ab) < uint32(aR) {
		e = ab
		goto a
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		e = ab
		goto a
	}
am:
	j = m.Env.PyObject_RichCompare(m, c, b, int32(3))
	a = m.M
	if j != 0 {
		goto an
	}
	v = b
	o = 0
	r = c
	w = f
	x = z
	goto g
al:
	if aR == 0 {
		e = aa
		goto a
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		e = aa
		goto a
	}
	goto am
an:
	cb = m.G9
	if j == cb {
		goto B
	}
	cc = m.G10
	if j == cc {
		goto B
	}
	cd = m.G5
	if j != cd {
		goto ao
	}
B:
	ce = m.G9
	K = base.B2i32(j == ce)
ap:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		q = K
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT == 0 {
		ak = j
		al = K
		goto o
	}
	q = K
	goto c
ao:
	cf = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	K = cf
	goto ap
af:
	cr = m.G27
	if A != cr {
		goto aq
	}
	if c == b {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ct = m.G27
	if cs != ct {
		goto f
	}
	cu = m.Env.PyUnicode_Equal(m, c, b)
	a = m.M
	e = base.B2i32(cu == 0)
	goto a
ag:
	ck = m.G29
	if aU != ck {
		goto f
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ah) {
		goto ar
	}
	a2 = 1
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(G, base.F64_convert_i32_s(cl*(a2-ah&3))) != 0 {
		e = a2
		goto a
	}
	goto b
ah:
	aV = 3
	aW = L & aV
	if aW != ac&aV {
		e = 1
		goto a
	}
	aX = 1
	aY = 3
	aZ = int32(uint32(L) >> (uint(aY) % 32))
	if base.B2i32(aZ-int32(uint32(ac)>>(uint(aY)%32)) != 0)&base.B2i32(aW != aX) != 0 {
		e = aX
		goto a
	}
	B = aZ
	goto ai
aj:
	if B == 1 {
		goto ad
	}
	a0 = B<<2 + 8
	ad = B
	ae = c + a0
	af = b + a0
as:
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = ci - cj
	if uint32(ad) < 2 {
		am = ag
		goto n
	}
	a1 = -4
	if ag == 0 {
		ad = ad + -1
		ae = ae + a1
		af = af + a1
		goto as
	}
	am = ag
	goto n
ar:
	ai = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(G)<<1) {
		e = ai
		goto a
	}
	a3 = ah & 3
	if base.F64_ge(G, float64(0)) == 0 {
		goto at
	}
	aj = 1
	if uint32(aj) < uint32(a3) {
		e = aj
		goto a
	}
	if base.F64_lt(G, float64(1.073741824e+09)) != 0 {
		e = aj
		goto a
	}
au:
	k = m.Env.PyObject_RichCompare(m, c, b, int32(3))
	a = m.M
	if k != 0 {
		goto av
	}
	v = b
	o = 0
	r = c
	w = f
	x = z
	goto g
at:
	if a3 == 0 {
		e = ai
		goto a
	}
	if base.F64_gt(G, float64(-1.073741824e+09)) != 0 {
		e = ai
		goto a
	}
	goto au
av:
	cm = m.G9
	if k == cm {
		goto C
	}
	cn = m.G10
	if k == cn {
		goto C
	}
	co = m.G5
	if k != co {
		goto aw
	}
C:
	cp = m.G9
	N = base.B2i32(k == cp)
ax:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		q = N
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 == 0 {
		ak = k
		al = N
		goto o
	}
	q = N
	goto c
aw:
	cq = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	N = cq
	goto ax
aq:
	cv = m.G35
	if A != cv {
		goto ay
	}
	if c == b {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cw = m.G35
	if a6 != cw {
		goto az
	}
	cx = Fn11155(m, c, b)
	a = m.M
	e = cx
	goto a
ay:
	cA = m.G36
	if A != cA {
		goto f
	}
	if c == b {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cB = m.G36
	if a7 != cB {
		goto aA
	}
	cC = Fn11157(m, c, b)
	a = m.M
	e = cC
	goto a
az:
	cy = m.G36
	if a6 != cy {
		goto f
	}
	cz = Fn11156(m, c, b)
	a = m.M
	e = cz
	goto a
aA:
	cD = m.G35
	if a7 != cD {
		goto f
	}
	cE = Fn11158(m, c, b)
	a = m.M
	e = cE
	goto a
ae:
	cF = m.G9
	if l == cF {
		goto D
	}
	cG = m.G10
	if l == cG {
		goto D
	}
	cH = m.G5
	if l != cH {
		goto aB
	}
D:
	cI = m.G9
	O = base.B2i32(l == cI)
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		q = O
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		q = O
		goto c
	}
	ak = l
	al = O
	goto o
aB:
	cJ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	O = cJ
	goto aC
i:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo <= 1073741823 {
		goto aD
	}
	p = f
	h = d
	goto e
Z:
	cP = m.Env.PyObject_GetAttr(m, g, bf)
	a = m.M
	n = cP
	goto aa
ab:
	cQ = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[140])))
	cR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bi == 0 {
		goto aE
	}
	cS = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, n, bh)
	a = m.M
	u = cS
aF:
	if u != 0 {
		goto aG
	}
	P = n
	Q = f
	R = 281
	goto M
aE:
	cT = m.Env.PyObject_GetAttr(m, n, bh)
	a = m.M
	u = cT
	goto aF
aG:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bl = 0
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[136])))
	cW = m.Env.PyDict_SetItem(m, f, cV, u)
	a = m.M
	if !(bl <= cW) {
		an = bl
		ao = u
		ap = 281
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto i
aD:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	ar = bp
	T = f
	U = d
	as = f
	goto t
}
func Fn11233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cg, b, an, ch, aa, ci, G, ao, ap, cj, ck, cl, aq, f, cm, cn int32
	var co, cp, ar, as, at, au, av, aw, cq, ab, cr, H, ax, ay, cs, ct int32
	var cu, az, g, cv, cw, cx, cy, aA, aB, aC, aD, aE, aF, cz, ac, cA int32
	var I, aG, aH, cB, cC, cD, aI, j, cE, cF, ad, ae, aJ, aK, aL, aM int32
	var aN, J, w, aO, aP, c, aQ, aR, aS, aT, aU, cG, cH, aV, aW, V int32
	var aX, cI, aY, af, aZ, a0, K, cJ, cK, cL, cM, a1, a2, a3, cN, cO int32
	var cP, W, a4, ag, a5, a6, ah, a7, L, N, a8, a9, e, ba, bb, bc int32
	var cQ, ai, k, O, bd, cR, cS, be, bf, bg, bh, bi, h, d, bj, cT int32
	var aj, cU, P, bk, bl, cV, cW, cX, bm, i, cY, cZ, X, Q, bn, bo int32
	var bp, bq, c0, br, ak, c1, bs, bt, o, R, S, bu, bv, l, bw, bx int32
	var by, bz, bA, bB, bC, c2, bD, c3, bE, c4, c5, T, bF, bG, bH, Y int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, c6, bS, bT, c7, c8, c9 int32
	var al, bU, x, y, U, z, A, bV, bW, bX, bY, bZ, b0, B, C, D int32
	var E, b1, b2, b3, b4, b5, b6, p, q, F, b7, am, r, s, t, b8 int32
	var b9, u, v, ca, cb, Z, cc, cd, ce, cf, n int32
	_, _, _ = cM, cP, c9
	cg = m.G0
	b = cg - 48
	m.G0 = b
	an = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[137])))
	aa = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[141])))
	ci = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, ch, aa, ci)
	a = m.M
	if G == 0 {
		goto O
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		f = G
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
	f = G
m:
	cm = m.G9
	if f == cm {
		goto n
	}
	cn = m.G10
	if f == cn {
		goto n
	}
	co = m.G5
	if f != co {
		goto P
	}
n:
	cp = m.G9
	at = base.B2i32(f == cp)
Q:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if at == 0 {
		goto p
	}
	aw = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[137])))
	ab = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[142])))
	cr = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cq, ab, cr)
	a = m.M
	if H == 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		g = H
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ax + 1
	g = H
q:
	cv = m.G9
	if g == cv {
		goto r
	}
	cw = m.G10
	if g == cw {
		goto r
	}
	cx = m.G5
	if g != cx {
		goto S
	}
r:
	cy = m.G9
	aC = base.B2i32(g == cy)
T:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if aC == 0 {
		goto p
	}
	aF = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[137])))
	ac = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[141])))
	cA = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ac, cA)
	a = m.M
	if I == 0 {
		goto U
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aG {
		j = I
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aG + 1
	j = I
t:
	cE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cF = m.G21
	if cE == cF {
		goto V
	}
	aN = b + 44
	J = j
	w = 0
	aO = -2147483648
W:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	c = Fn11007(m, J, aN, aO)
	a = m.M
	if w == aP {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if c != 0 {
		goto X
	}
	Z = 648
i:
	cc = m.G1
	Fn11017(m, cc+62597, Z, cc+2551)
	a = m.M
	n = 0
a:
	m.G0 = b + 48
	return n
p:
	cd = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		n = cd
		goto a
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	n = cf
	goto a
d:
	Z = 647
	goto i
O:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto Y
	}
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, ap, ck)
	a = m.M
	if cl == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aq = Fn11023(m, aa)
	a = m.M
	if aq == 0 {
		goto d
	}
	f = aq
	goto m
e:
	if v == 0 {
		n = u
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		n = u
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		n = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = u
	goto a
c:
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b8 {
		u = r
		v = t
		goto e
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b9
	if b9 != 0 {
		u = r
		v = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	u = r
	v = t
	goto e
b:
	b7 = m.G1
	Fn11017(m, b7+62597, F, b7+2551)
	a = m.M
	am = 0
	if p == am {
		u = am
		v = q
		goto e
	}
	r = am
	s = p
	t = q
	goto c
v:
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	p = b4
	q = b5
	F = b6
	goto b
f:
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b1 {
		p = C
		q = D
		F = E
		goto b
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b2
	if b2 != 0 {
		p = C
		q = D
		F = E
		goto b
	}
	b3 = B
	b4 = C
	b5 = D
	b6 = E
	goto v
w:
	B = bZ
	C = b0
	D = 0
	E = 647
	goto f
P:
	ar = 0
	as = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if as < ar {
		bZ = f
		b0 = ar
		goto w
	}
	at = as
	goto Q
R:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto Z
	}
	cs = m.G16
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, ay, ct)
	a = m.M
	if cu == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	az = Fn11023(m, ab)
	a = m.M
	if az == 0 {
		goto d
	}
	g = az
	goto q
S:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aB < aA {
		bZ = g
		b0 = aA
		goto w
	}
	aC = aB
	goto T
U:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto x
	}
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aH, cC)
	a = m.M
	if cD != 0 {
		goto aa
	}
	Z = 648
	goto i
x:
	aI = Fn11023(m, ac)
	a = m.M
	if aI != 0 {
		j = aI
		goto t
	}
	Z = 648
	goto i
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
V:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aJ + 1
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	aN = b + 40
	J = ad
	w = ae
	aO = 1
	goto W
X:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = m.G31
	if aU == cG {
		goto ad
	}
	cH = m.G32
	if aU != cH {
		goto ae
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aV != 2 {
		K = aV
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aX {
		aY = aW
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aX + 1
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = cI
af:
	af = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if aZ <= 1073741823 {
		a6 = aZ
		ah = af
		a7 = V
		goto A
	}
	L = af
	N = V
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		h = L
		d = N
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 == 0 {
		bg = c
		bh = L
		bi = N
		goto C
	}
	h = L
	d = N
g:
	bj = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[137])))
	aj = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[143])))
	cU = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, cT, aj, cU)
	a = m.M
	if P == 0 {
		goto ag
	}
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bk {
		i = P
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bk + 1
	i = P
D:
	cY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cZ = m.G21
	if cY != cZ {
		goto ah
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bn + 1
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bo + 1
aj:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto E
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	c0 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[144])))
	if br == 0 {
		goto ak
	}
	bt = b + 40
	o = br
	R = Q
	S = X
	bu = 1
al:
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bv {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bv + 1
am:
	l = m.Env.PyObject_Vectorcall(m, S, bt, bu, o)
	a = m.M
	if R == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto F
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	if l != 0 {
		goto an
	}
	bC = m.G1
	Fn11017(m, bC+62597, 649, bC+2551)
	a = m.M
ao:
	r = 0
	s = d
	t = h
	goto c
k:
	bV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bV {
		goto H
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bW
	if bW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	if x == 0 {
		p = y
		q = z
		F = A
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		p = y
		q = z
		F = A
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		p = y
		q = z
		F = A
		goto b
	}
	b3 = x
	b4 = y
	b5 = z
	b6 = A
	goto v
I:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto J
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	c6 = Fn11127(m)
	a = m.M
	if c6 != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bP
	bS = m.G1
	if k != 0 {
		goto aq
	}
	bT = 21920
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS + bT
	c7 = m.G22
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, bS+45284, b+32)
	a = m.M
ap:
	if k == 0 {
		goto as
	}
	al = 0
	x = al
	y = al
	U = k
	z = al
	A = 648
	goto k
l:
	x = bH
	y = bK
	U = bJ
	z = bI
	A = bL
	goto k
K:
	bO = m.G1
	Fn11017(m, bO+62597, 649, bO+2551)
	a = m.M
	goto ao
at:
	x = 0
	y = d
	U = i
	z = h
	A = 649
	goto k
L:
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto l
C:
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	h = bh
	d = bi
	goto g
au:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto M
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(cQ)+112))
	k = m.T0[ai].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if k != 0 {
		goto av
	}
	bP = 0
	goto I
N:
	ba = 0
	B = c
	C = ba
	D = ba
	E = 648
	goto f
ae:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto au
	}
	goto N
A:
	*(*int32)(unsafe.Add(a, uint32(ah))) = a6 + 1
	L = ah
	N = a7
	goto B
aw:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a4 + 1
ax:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= a5 {
		L = ag
		N = W
		goto B
	}
	a6 = a5
	ah = ag
	a7 = W
	goto A
z:
	if K < 3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cJ = m.G1
	cK = m.G22
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, cJ+104371, b)
	a = m.M
	goto N
ad:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0 == 2 {
		goto aw
	}
	K = a0
	goto z
ay:
	a1 = 0
	if K < a1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	a2 = m.G1
	if K == 1 {
		goto aA
	}
	a3 = 21920
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2 + a3
	cN = m.G22
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, a2+45284, b+16)
	a = m.M
az:
	B = c
	C = a1
	D = 0
	E = 648
	goto f
aA:
	a3 = 104833
	goto aB
av:
	O = m.T0[ai].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if O == 0 {
		bP = 1
		goto I
	}
	bd = 0
	cR = m.T0[ai].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cS = Fn11126(m, cR, 2)
	a = m.M
	if !(bd <= cS) {
		bH = e
		Y = O
		bI = bd
		bJ = k
		bK = 0
		bL = 648
		goto L
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		h = O
		d = k
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		h = O
		d = k
		goto g
	}
	bg = e
	bh = O
	bi = k
	goto C
ag:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aC
	}
	cV = m.G16
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, bl, cW)
	a = m.M
	if cX == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bm = Fn11023(m, aj)
	a = m.M
	if bm == 0 {
		goto K
	}
	i = bm
	goto D
ak:
	bH = 0
	Y = Q
	bI = h
	bJ = X
	bK = d
	bL = 649
	goto L
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	c1 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[144])))
	if bs == ak {
		goto at
	}
	bt = b + 44
	o = bs
	R = ak
	S = i
	bu = -2147483648
	goto al
an:
	c2 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[145])))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bE == 0 {
		goto aD
	}
	c4 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, l, bD)
	a = m.M
	T = c4
aE:
	if T != 0 {
		goto aF
	}
	B = l
	C = d
	D = h
	E = 649
	goto f
aD:
	c5 = m.Env.PyObject_GetAttr(m, l, bD)
	a = m.M
	T = c5
	goto aE
aF:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(bF <= 1073741823) {
		r = T
		s = d
		t = h
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		r = T
		s = d
		t = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	r = T
	s = d
	t = h
	goto c
aq:
	bT = 104833
	goto ar
as:
	bU = m.G1
	Fn11017(m, bU+62597, 648, bU+2551)
	a = m.M
	n = 0
	goto a
}
func Fn11587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, b, ad, bL, O, P, ae, Q, af, R, bM, bN, bO, bP, ag, bQ int32
	var bR, bS, B, bT, bU, bV, C, ah, ai, S, aj, ak, T, al, bW, am int32
	var bX, bY, bZ, an, u, b0, ao, b1, x, b2, ap, aq, ar, b3, b4, b5 int32
	var D, as, at, au, b6, j, av, aw, b7, b8, b9, ax, c, ay, U, az int32
	var aA, aB, ca, cb, cc, cd, aC, aD, ce, aE, cf, aF, cg, ch, k, ci int32
	var cj, ck, cl, aG, aH, aI, aJ, aK, cm, aL, cn, aM, co, cp, f, cq int32
	var aN, cr, aO, cs, ct, i, V, s, aP, aQ, aR, W, cu, cv, aS, aT int32
	var aU, aV, cw, X, E, aW, g, cx, aX, cy, aY, cz, cA, e, cB, cC int32
	var cD, cE, aZ, a0, a1, v, a2, t, z, Y, d, cF, a3, cG, cH, cI int32
	var cJ, F, a4, a5, Z, cK, G, a6, a7, a8, h, cL, a9, cM, cN, ba int32
	var cO, aa, cP, cQ, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var cR, bn, bo, bp, r, l, n, o, p, q, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, y, ab, ac, bA, bB, bC, bD, H, I, J, K, bE int32
	var bF, w, L, bG, bH, N, bI, bJ, A int32
	var cS int64
	_, _, _ = bV, b2, b5
	bK = m.G0
	b = bK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	cS = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	if l3 == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto h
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
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 93909
	b2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto S
	}
	ap = x + 5130
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	if l2 < 1 {
		goto U
	}
	aq = 2
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	if l2 < 1 {
		goto W
	}
	ar = x + 21920
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	b3 = m.G12
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, x+104287, b)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	au = m.G1
	Fn11364(m, au+93085, 487, au+2380)
	a = m.M
	A = 0
f:
	m.G0 = b + 80
	return A
u:
	av = 490
	if j != 0 {
		goto Y
	}
	ab = 0
	ac = av
v:
	bA = m.G1
	Fn11364(m, bA+93085, ac, bA+2380)
	a = m.M
	H = 0
	I = ab
w:
	if I == 0 {
		w = H
		goto j
	}
	J = H
	K = I
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		w = J
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		w = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	w = J
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		A = w
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		A = w
		goto f
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		A = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = w
	goto f
aa:
	b6 = m.Env.PyObject_GetAttr(m, u, an)
	a = m.M
	j = b6
	goto u
g:
	bZ = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[148])))
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if ao == 0 {
		goto aa
	}
	b1 = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, u, an)
	a = m.M
	j = b1
	goto u
r:
	switch l2 + -1 {
	case 0:
		ak = 1
		goto x
	case 1:
		goto ab
	default:
		goto R
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto e
s:
	R = 0
	bM = m.G1
	bN = Fn11492(m, l3, l1+l2<<2, b+64, R, b+56, l2, O, bM+93909, R)
	a = m.M
	if bN < R {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bO != 0 {
		goto ac
	}
	bP = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ag {
		goto ad
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ag + 1
ad:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bR
ac:
	if l2 != 0 {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bS != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 104833
	bT = m.G12
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, B+104287, b+32)
	a = m.M
	goto h
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	goto s
Q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ae {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ae + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto t
x:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	if ak == 0 {
		goto g
	}
	bW = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < am {
		goto ah
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = am + 1
ah:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bY
	goto g
ab:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	ak = 0
	goto x
S:
	ap = x + 5883
	goto T
U:
	aq = 1
	goto V
W:
	ar = x + 104833
	goto X
y:
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC <= 1073741823 {
		goto aj
	}
	H = bB
	I = c
	goto w
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aw + 1
ak:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ax = 0
	c = m.Env.PyObject_VectorcallMethod(m, b9, b+64, int32(-2147483645), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto l
	}
	U = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		aA = U
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto l
	}
	aA = az
al:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if c == 0 {
		ab = ax
		ac = av
		goto v
	}
	ca = m.G9
	if c == ca {
		goto z
	}
	cb = m.G10
	if c == cb {
		goto z
	}
	cc = m.G5
	if c != cc {
		goto am
	}
z:
	cd = m.G9
	aD = base.B2i32(c == cd)
an:
	if aD == 0 {
		goto y
	}
	ce = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[150])))
	cf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aF == 0 {
		goto ao
	}
	cg = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, u, aE)
	a = m.M
	k = cg
ap:
	if k == 0 {
		goto A
	}
	ci = m.G9
	if k == ci {
		goto B
	}
	cj = m.G10
	if k == cj {
		goto B
	}
	ck = m.G5
	if k != ck {
		goto aq
	}
B:
	cl = m.G9
	aI = base.B2i32(k == cl)
ar:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto C
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if aI != 0 {
		goto y
	}
	cm = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[151])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aM == 0 {
		goto as
	}
	co = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	f = co
at:
	if f != 0 {
		goto au
	}
	y = 492
c:
	ab = c
	ac = y
	goto v
A:
	y = 491
	goto c
am:
	aC = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aC < 0 {
		goto A
	}
	aD = aC
	goto an
ao:
	ch = m.Env.PyObject_GetAttr(m, u, aE)
	a = m.M
	k = ch
	goto ap
a:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if n == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if p == 0 {
		y = o
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		y = o
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		y = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	y = o
	goto c
av:
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cv = m.G31
	if cu != cv {
		goto aw
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if aS <= 1073741823 {
		goto ax
	}
	g = i
p:
	cx = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[152])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aY == 0 {
		goto ay
	}
	cz = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	e = cz
az:
	if e == 0 {
		goto E
	}
	cB = m.G9
	if e == cB {
		goto F
	}
	cC = m.G10
	if e == cC {
		goto F
	}
	cD = m.G5
	if e != cD {
		goto aA
	}
F:
	cE = m.G9
	a1 = base.B2i32(e == cE)
aB:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if a1 != 0 {
		goto aC
	}
	if 1073741823 < v {
		goto G
	}
	a2 = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		d = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
	if z == 1073741823 {
		d = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z
	if z == 0 {
		Y = t
		goto H
	}
	d = t
b:
	cF = m.G1
	a3 = m.G5
	cG = m.G12
	if d != a3 {
		goto aD
	}
	bj = cF + 56954
	bk = 0
	bl = a3
	bm = cG
aE:
	cR = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, cR, bj)
	a = m.M
	r = f
	l = bk
	n = g
	o = s
	p = 0
	q = bl
	goto a
I:
	W = 0
	r = aP
	l = W
	n = W
	o = aQ
	p = aR
	q = W
	goto a
aq:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aG <= aH {
		aI = aH
		goto ar
	}
	aP = k
	aQ = 491
	aR = aG
	goto I
as:
	cp = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	f = cp
	goto at
au:
	cq = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[153])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aO == 0 {
		goto aF
	}
	cs = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	i = cs
aG:
	V = 0
	s = 492
	if i != 0 {
		goto av
	}
	aP = f
	aQ = s
	aR = V
	goto I
aF:
	ct = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	i = ct
	goto aG
J:
	if 1073741823 < X {
		g = E
		goto p
	}
	aW = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		g = E
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = E
	goto p
aw:
	aU = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if aU != 0 {
		goto aH
	}
	aV = 0
	r = f
	l = i
	n = aV
	o = s
	p = V
	q = aV
	goto a
ax:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	X = aT
	E = i
	goto J
aH:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	X = cw
	E = aU
	goto J
ay:
	cA = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	e = cA
	goto az
E:
	bp = 0
	r = f
	l = bp
	n = g
	o = s
	p = V
	q = bp
	goto a
aA:
	aZ = 0
	a0 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aZ <= a0 {
		a1 = a0
		goto aB
	}
	r = f
	l = 0
	n = g
	o = s
	p = e
	q = aZ
	goto a
H:
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	d = Y
	goto b
aC:
	if 1073741823 < v {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	if v == 1073741823 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		d = e
		goto b
	}
	Y = e
	goto H
K:
	bo = 0
	r = f
	l = bo
	n = g
	o = s
	p = bo
	q = d
	goto a
L:
	bn = 0
	r = f
	l = h
	n = g
	o = s
	p = bn
	q = bn
	goto a
q:
	J = bc
	K = c
	goto Z
aD:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G11
	if cH != cI {
		goto aI
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cJ != 1 {
		goto aJ
	}
	h = d
d:
	cL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cL)+64))
	if a9 == 0 {
		goto aK
	}
	cM = m.G1
	cN = m.Env.Py_EnterRecursiveCall(m, cM+11065)
	a = m.M
	if cN != 0 {
		goto L
	}
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, f, g, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ba != 0 {
		bc = ba
		goto M
	}
	cO = m.G1
	aa = 0
	cP = m.G19
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == aa {
		goto aL
	}
	r = f
	l = h
	n = g
	o = s
	p = 0
	q = aa
	goto a
N:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = a8
	goto d
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	cK = m.G11
	G = Fn11362(m, cK, b+68, -2147483647, Z)
	a = m.M
	if G == Z {
		goto K
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		h = G
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		h = G
		goto d
	}
	a8 = G
	goto N
aJ:
	F = m.Env.PyDict_Copy(m, d)
	a = m.M
	if F == 0 {
		goto K
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		h = F
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 == 0 {
		a8 = F
		goto N
	}
	h = F
	goto d
aL:
	bj = cO + 43629
	bk = h
	bl = aa
	bm = cP
	goto aE
M:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto O
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto P
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto q
aK:
	bb = m.Env.PyObject_Call(m, f, g, h)
	a = m.M
	if bb == 0 {
		goto L
	}
	bc = bb
	goto M
aj:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	H = bD
	I = c
	goto w
}
func Fn11941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, F, bI, t, V, G, W, H, X, I, Y, J, Z, bJ, bK int32
	var K, aa, L, ab, N, ac, O, ad, u, bL, bM, bN, bO, bP, ae, af int32
	var P, ag, Q, bQ, ah, ai, R, i, j, bR, bS, bT, bU, aj, ak, bV int32
	var al, am, g, an, c, bW, ao, bX, bY, ap, aq, bZ, ar, b0, as, b1 int32
	var b2, at, b3, au, b4, av, b5, b6, aw, ax, b7, S, b8, o, ay, az int32
	var b9, ca, cb, aA, e, cc, aB, cd, aC, ce, cf, f, cg, aD, ch, aE int32
	var ci, cj, k, ck, cl, T, U, aF, aG, aH, aI, p, l, aJ, aK, h int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, cm, aU, cn, aV, co, cp, aW int32
	var v, aX, aY, aZ, a0, cq, a1, cr, cs, a2, a3, a4, a5, ct, a6, cu int32
	var cv, a7, a8, a9, ba, cw, bb, cx, cy, bc, bd, be, bf, bg, bh, q int32
	var bi, bj, bk, bl, bm, bn, d, bo, n, w, bp, bq, x, br, bs, y int32
	var bt, bu, z, bv, bw, r, A, cz, cA, cB, B, bx, by, C, bz, bA int32
	var D, bB, bC, E, bD, bE, bF, s int32
	var bG, cC, cD int64
	_, _ = bN, cB
	bH = m.G0
	b = bH - 112
	m.G0 = b
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	F = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	cC = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto n
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21920
	bL = m.G12
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, u+104287, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bA
	if bA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bF = m.G1
	Fn11626(m, bF+79282, 1326, bF+2932)
	a = m.M
	s = 0
e:
	m.G0 = b + 112
	return s
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = by
	if by != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21920
	cz = m.G12
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, A+104287, b+32)
	a = m.M
	goto c
E:
	r = j + 2
	goto b
F:
	r = j + 3
	goto b
f:
	bV = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[157])))
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if ao == 0 {
		goto G
	}
	bX = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, al, g)
	a = m.M
	ap = bX
H:
	aq = 0
	if aq <= ap {
		goto I
	}
	d = 1327
a:
	bo = m.G1
	Fn11626(m, bo+79282, d, bo+2932)
	a = m.M
	n = aq
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto j
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < br {
		goto k
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bs
	if bs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		s = n
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		s = n
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		s = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = n
	goto e
s:
	ae = 0
	af = (ae - l2) & 3
	if af == ae {
		R = l2
		goto J
	}
	P = b + 96 + l2<<2
	ag = af
	Q = l2
K:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if bQ == 0 {
		r = Q
		goto b
	}
	ah = Q + 1
	ai = ag + -1
	if ai != 0 {
		P = P + 4
		ag = ai
		Q = ah
		goto K
	}
	R = ah
J:
	if uint32(l2+-1) < 3 {
		goto f
	}
	i = b + 96 + R<<2
	j = R
L:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if bR == 0 {
		r = j
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bS != 0 {
		goto M
	}
	r = j + 1
	goto b
B:
	bO = m.G1
	bP = Fn11780(m, l3, V, b+64, b+96, l2, t, bO+80351)
	a = m.M
	if bP < 0 {
		goto c
	}
	goto s
n:
	if l2 != 4 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto f
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	bJ = m.G1
	bK = Fn11780(m, l3, V, b+64, b+96, l2, t, bJ+80351)
	a = m.M
	if bK < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto s
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto p
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto q
M:
	bT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bT == 0 {
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bU == 0 {
		goto F
	}
	aj = 4
	ak = j + aj
	if ak != aj {
		i = i + 16
		j = ak
		goto L
	}
	goto f
G:
	bY = m.Env.PyObject_SetAttr(m, c, al, g)
	a = m.M
	ap = bY
	goto H
I:
	bZ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[158])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if as == 0 {
		goto V
	}
	b1 = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, am)
	a = m.M
	at = b1
W:
	if 0 <= at {
		goto X
	}
	d = 1328
	goto a
V:
	b2 = m.Env.PyObject_SetAttr(m, c, ar, am)
	a = m.M
	at = b2
	goto W
X:
	b3 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[159])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if av == 0 {
		goto Y
	}
	b5 = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, an)
	a = m.M
	aw = b5
Z:
	if 0 <= aw {
		goto aa
	}
	d = 1329
	goto a
Y:
	b6 = m.Env.PyObject_SetAttr(m, c, au, an)
	a = m.M
	aw = b6
	goto Z
aa:
	ax = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[160])))
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[161])))
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, b7, S, b8)
	a = m.M
	if o == 0 {
		goto ab
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		e = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + 1
	e = o
t:
	cc = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[162])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aC == 0 {
		goto ac
	}
	ce = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, g, aB)
	a = m.M
	f = ce
ad:
	if f != 0 {
		goto ae
	}
	q = 1330
af:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if f == 0 {
		d = q
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		d = q
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		d = q
		goto a
	}
	bm = q
	bn = f
ag:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	d = bm
	goto a
ab:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto v
	}
	b9 = m.G16
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, az, ca)
	a = m.M
	if cb != 0 {
		goto ah
	}
	d = 1330
	goto a
v:
	aA = Fn11645(m, S)
	a = m.M
	if aA != 0 {
		e = aA
		goto t
	}
	d = 1330
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
ac:
	cf = m.Env.PyObject_GetAttr(m, g, aB)
	a = m.M
	f = cf
	goto ad
ae:
	cg = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[163])))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aE == 0 {
		goto ai
	}
	ci = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, g, aD)
	a = m.M
	k = ci
aj:
	if k != 0 {
		goto ak
	}
	q = 1331
	goto af
ai:
	cj = m.Env.PyObject_GetAttr(m, g, aD)
	a = m.M
	k = cj
	goto aj
ak:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = m.G21
	if ck == cl {
		goto al
	}
	p = e
	l = 0
	aJ = b + 68
	aK = -2147483646
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	h = Fn11635(m, p, aJ, aK)
	a = m.M
	if l == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	aT = 1330
	if h == 0 {
		d = aT
		goto a
	}
	cm = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[164])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aV == 0 {
		goto an
	}
	co = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, h)
	a = m.M
	aW = co
ao:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if aW < 0 {
		goto ap
	}
	if 1073741823 < v {
		goto z
	}
	aX = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[165])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[166])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cq)+76))
	if a1 == 0 {
		goto aq
	}
	cr = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, aZ)
	a = m.M
	a2 = cr
ar:
	if 0 <= a2 {
		goto as
	}
	d = 1332
	goto a
al:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aF + 1
at:
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aG {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aG + 1
au:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	p = T
	l = U
	aJ = b + 64
	aK = 3
	goto am
an:
	cp = m.Env.PyObject_SetAttr(m, c, aU, h)
	a = m.M
	aW = cp
	goto ao
ap:
	if 1073741823 < v {
		d = aT
		goto a
	}
	bg = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	bh = 1330
	if bg != 0 {
		d = bh
		goto a
	}
	bm = bh
	bn = h
	goto ag
aq:
	cs = m.Env.PyObject_SetAttr(m, c, a0, aZ)
	a = m.M
	a2 = cs
	goto ar
as:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[165])))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[167])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ct)+76))
	if a6 == 0 {
		goto av
	}
	cu = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, a4)
	a = m.M
	a7 = cu
aw:
	if 0 <= a7 {
		goto ax
	}
	d = 1333
	goto a
av:
	cv = m.Env.PyObject_SetAttr(m, c, a5, a4)
	a = m.M
	a7 = cv
	goto aw
ax:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[165])))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[168])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if bb == 0 {
		goto ay
	}
	cx = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, a9)
	a = m.M
	bc = cx
az:
	if 0 <= bc {
		goto aA
	}
	d = 1334
	goto a
ay:
	cy = m.Env.PyObject_SetAttr(m, c, ba, a9)
	a = m.M
	bc = cy
	goto az
aA:
	bd = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
		n = bd
		goto r
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = be + 1
	n = bf
	goto r
}
func Fn12123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bU, b, f, bV, bW, ae, bX, bY, bZ, n, af, ag, b0, Q, b1, A int32
	var ah, ai, b2, b3, b4, aj, h, b5, ak, b6, al, b7, b8, t, am, an int32
	var b9, ca, ao, ap, aq, ar, as, R, at, au, av, cb, S, cc, B, aw int32
	var ax, cd, ce, cf, ay, i, cg, az, ch, aA, ci, cj, j, aB, aC, ck int32
	var cl, T, U, aD, aE, aF, aG, aH, C, aI, u, cm, c, aJ, aK, aL int32
	var aM, aN, cn, co, aO, aP, K, aQ, cp, aR, V, aS, aT, D, cq, cr int32
	var cs, ct, aU, aV, aW, cu, cv, cw, L, aX, W, aY, aZ, X, a0, E int32
	var F, a1, a2, e, a3, a4, cx, Y, o, G, cy, cz, a5, a6, a7, a8 int32
	var a9, H, I, Z, ba, bb, N, bc, bd, be, bf, bg, cA, bh, bi, cB int32
	var cC, cD, bj, bk, bl, k, bm, bn, cE, aa, cF, J, bo, bp, cG, cH int32
	var cI, bq, l, cJ, br, cK, bs, cL, cM, v, bt, bu, cN, cO, g, bv int32
	var bw, bx, by, cP, cQ, cR, cS, bz, q, r, bA, bB, bC, bD, bE, ab int32
	var bF, cT, bG, O, bH, bI, bJ, bK, bL, bM, w, s, p, x, bN, bO int32
	var bP, bQ, y, z, bR, bS, d, ac, cU, bT, P, ad int32
	_, _, _ = ct, cw, cD
	bU = m.G0
	b = bU - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bV {
	case 0:
		goto N
	case 1:
		goto O
	default:
		ad = 0
	}
k:
	m.G0 = b + 48
	return ad
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn12043(m, l0)
	a = m.M
	ad = P
	goto k
a:
	ac = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cU == ac {
		P = ac
		goto e
	}
	bT = m.G1
	Fn12127(m)
	a = m.M
	Fn12032(m, bT+223, d, bT+2742)
	a = m.M
	P = ac
	goto e
f:
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bR {
		d = y
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bS
	if bS != 0 {
		d = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = y
	goto a
c:
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto l
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	if p == 0 {
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto h
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	if x == 0 {
		d = w
		goto a
	}
	y = w
	z = x
	goto f
m:
	bM = 0
	w = 66
	s = n
	p = bM
	x = bM
	goto c
n:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if bC == 0 {
		goto P
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bF {
		bG = ab
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF + 1
	cT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bG = cT
Q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ad = bG
	goto k
d:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		d = r
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = r
	goto a
b:
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bm + 1
R:
	bn = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[169])))
	aa = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[170])))
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cE, aa, cF)
	a = m.M
	if J == 0 {
		goto S
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		l = J
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bo + 1
	l = J
p:
	cJ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[171])))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bs == 0 {
		goto T
	}
	cL = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, l, br)
	a = m.M
	v = cL
U:
	if v != 0 {
		goto V
	}
	w = 67
	s = l
	p = 0
	x = k
	goto c
q:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto b
O:
	if l2 != 0 {
		goto W
	}
	d = 68
	goto a
N:
	bW = m.G5
	if l2 == bW {
		goto X
	}
	ae = 45
	if l2 == 0 {
		d = ae
		goto a
	}
	bX = m.G1
	bY = m.G12
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+27013)
	a = m.M
	d = ae
	goto a
X:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
Y:
	ag = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[169])))
	Q = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[170])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b0, Q, b1)
	a = m.M
	if A == 0 {
		goto Z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		h = A
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
	h = A
r:
	b5 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[171])))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if al == 0 {
		goto aa
	}
	b7 = m.T0[al].(func(*base.Module, int32, int32) int32)(m, h, ak)
	a = m.M
	t = b7
ab:
	if t != 0 {
		goto ac
	}
	w = 66
	s = n
	p = h
	x = 0
	goto c
Z:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto ad
	}
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, ai, b3)
	a = m.M
	if b4 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aj = Fn12039(m, Q)
	a = m.M
	if aj == 0 {
		goto m
	}
	h = aj
	goto r
aa:
	b8 = m.Env.PyObject_GetAttr(m, h, ak)
	a = m.M
	t = b8
	goto ab
ac:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	ao = m.Env.PyObject_VectorcallMethod(m, ca, b+40, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if ao == 0 {
		d = 66
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ao
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = au
	if au != 0 {
		goto b
	}
	bl = R
	goto q
W:
	av = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[169])))
	S = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[170])))
	cc = *(*int32)(unsafe.Add(a, uint32(S)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cb, S, cc)
	a = m.M
	if B == 0 {
		goto ae
	}
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aw {
		i = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aw + 1
	i = B
v:
	cg = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[173])))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aA == 0 {
		goto af
	}
	ci = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, i, az)
	a = m.M
	j = ci
ag:
	if j != 0 {
		goto ah
	}
	y = 69
	z = i
	goto f
ae:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto w
	}
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, ax, ce)
	a = m.M
	if cf != 0 {
		goto ai
	}
	d = 69
	goto a
w:
	ay = Fn12039(m, S)
	a = m.M
	if ay != 0 {
		i = ay
		goto v
	}
	d = 69
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
af:
	cj = m.Env.PyObject_GetAttr(m, i, az)
	a = m.M
	j = cj
	goto ag
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	ck = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cl = m.G21
	if ck == cl {
		goto aj
	}
	aH = b + 44
	C = j
	aI = -2147483647
	u = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cm
	c = Fn12026(m, C, aH, aI)
	a = m.M
	if u == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if c != 0 {
		goto al
	}
	d = 69
	goto a
aj:
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
am:
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aE + 1
an:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aH = b + 40
	C = T
	aI = 2
	u = U
	goto ak
al:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = m.G31
	if aN == cn {
		goto ao
	}
	co = m.G32
	if aN != co {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 2 {
		D = aO
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aQ {
		aR = aP
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aQ + 1
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = cp
aq:
	V = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	if aS <= 1073741823 {
		aZ = K
		X = V
		a0 = aS
		goto B
	}
	E = K
	F = V
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		H = E
		I = F
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 == 0 {
		a7 = c
		a8 = E
		a9 = F
		goto D
	}
	H = E
	I = F
g:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	if N == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bd
	if bd == 0 {
		bl = N
		goto q
	}
	goto b
F:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	cA = Fn12126(m)
	a = m.M
	if cA != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be
	bh = m.G1
	if o != 0 {
		goto as
	}
	bi = 21920
at:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh + bi
	cB = m.G22
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, bh+45284, b+32)
	a = m.M
ar:
	bj = 69
	if o == 0 {
		d = bj
		goto a
	}
	bk = 0
	w = bj
	s = o
	p = bk
	x = bk
	goto c
D:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	H = a8
	I = a9
	goto g
ap:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto au
	}
	q = c
	r = 69
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(X))) = a0 + 1
	E = aZ
	F = X
	goto C
av:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aX + 1
aw:
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741824 <= aY {
		E = L
		F = W
		goto C
	}
	aZ = L
	X = W
	a0 = aY
	goto B
A:
	if D < 3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cq = m.G1
	cr = m.G22
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, cq+104371, b)
	a = m.M
	q = c
	r = 69
	goto d
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT == 2 {
		goto av
	}
	D = aT
	goto A
ax:
	aU = 69
	if D < 0 {
		q = c
		r = aU
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	aV = m.G1
	if D == 1 {
		goto ay
	}
	aW = 21920
az:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + aW
	cu = m.G22
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, aV+45284, b+16)
	a = m.M
	q = c
	r = aU
	goto d
ay:
	aW = 104833
	goto az
au:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(cx)+112))
	o = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if o == 0 {
		be = 0
		goto F
	}
	G = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if G == 0 {
		be = 1
		goto F
	}
	cy = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cz = Fn12125(m, cy, 2)
	a = m.M
	if !(0 <= cz) {
		w = 69
		s = o
		p = G
		x = e
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		H = o
		I = G
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		H = o
		I = G
		goto g
	}
	a7 = e
	a8 = o
	a9 = G
	goto D
as:
	bi = 104833
	goto at
S:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto I
	}
	cG = m.G16
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, bp, cH)
	a = m.M
	if cI != 0 {
		goto aA
	}
	y = 67
	z = k
	goto f
I:
	bq = Fn12039(m, aa)
	a = m.M
	if bq != 0 {
		l = bq
		goto p
	}
	y = 67
	z = k
	goto f
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
T:
	cM = m.Env.PyObject_GetAttr(m, l, br)
	a = m.M
	v = cM
	goto U
V:
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	g = m.Env.PyObject_VectorcallMethod(m, cO, b+40, int32(-2147483646), int32(0))
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if g == 0 {
		d = 67
		goto a
	}
	cP = m.G9
	if g == cP {
		goto M
	}
	cQ = m.G10
	if g == cQ {
		goto M
	}
	cR = m.G5
	if g != cR {
		goto aB
	}
M:
	cS = m.G9
	bC = base.B2i32(g == cS)
	goto n
aB:
	bz = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bz {
		bC = bz
		goto n
	}
	q = g
	r = 67
	goto d
P:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		P = bJ
		goto e
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	P = bL
	goto e
}
func Fn12132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, b, ax, bU, Q, ay, ak, az, al, aA, am, bV, bW, an, aB, ao int32
	var aC, R, bX, bY, bZ, ap, b0, b1, aD, aq, ar, aE, b2, aF, aG, as int32
	var A, B, b3, b4, b5, b6, aH, b7, j, aI, b8, b9, aJ, aK, S, aL int32
	var ca, aM, T, aN, aO, G, cb, cc, cd, ce, aP, aQ, cf, cg, ch, aR int32
	var U, aS, V, aT, g, ci, at, C, au, aU, cj, ck, aV, aW, aX, aY int32
	var aZ, cl, a0, a1, cm, cn, co, W, a2, d, c, n, cp, cq, cr, a3 int32
	var a4, a5, X, av, cs, ct, cu, a6, a7, cv, cw, i, a8, a9, cx, ba int32
	var cy, bb, cz, cA, e, Y, bc, bd, cB, cC, be, bf, f, cD, cE, cF int32
	var cG, cH, cI, cJ, bg, bh, cK, bi, h, cL, bj, aw, cM, cN, bk, cO int32
	var cP, cQ, cR, bl, Z, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var o, p, q, r, s, k, bx, by, t, u, v, w, x, bz, bA, H int32
	var I, J, K, aa, ab, ac, ad, bB, bC, L, N, ae, bD, bE, bF, D int32
	var E, F, bG, bH, y, z, bI, bJ, l, af, bK, bL, ag, bM, bN, O int32
	var ah, cS, cT, cU, ai, bO, bP, aj, bQ, bR, bS, P int32
	var cV int64
	_, _, _, _, _ = bZ, ce, ch, co, cU
	bT = m.G0
	b = bT - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	ax = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	cV = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cV
	if l3 == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto d
	}
	if Q == 0 {
		goto p
	}
	ay = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 94421
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + 21920
	bX = m.G12
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, R+104287, b+48)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	bS = m.G1
	Fn12032(m, bS+94367, 96, bS+2742)
	a = m.M
	P = 0
f:
	m.G0 = b + 128
	return P
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai == 0 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bO {
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bP
	if bP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah + 94421
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah + 21920
	cS = m.G12
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, ah+104287, b+80)
	a = m.M
	goto d
N:
	O = A + 2
	goto b
O:
	O = A + 3
	goto b
g:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b8 = m.G31
	if aI == b8 {
		goto P
	}
	b9 = m.G32
	if aI != b9 {
		goto Q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aJ != 2 {
		G = aJ
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	S = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		aM = aK
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
	ca = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aM = ca
R:
	T = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aN {
		d = T
		c = S
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + 1
	d = T
	c = S
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto S
	}
	cp = m.G1
	cq = m.G6
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	m.Env.PyErr_SetString(m, cr, cp+43478)
	a = m.M
T:
	bF = m.G1
	Fn12032(m, bF+94367, 98, bF+2742)
	a = m.M
	D = d
	E = c
	F = 0
m:
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		y = D
		z = F
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		y = D
		z = F
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	y = D
	z = F
n:
	if y == 0 {
		l = z
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		l = z
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		l = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	l = z
i:
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if af == 0 {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bK {
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bL
	if bL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ag == 0 {
		P = l
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bM {
		P = l
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bN
	if bN != 0 {
		P = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	P = l
	goto f
s:
	aD = (2 - l2) & 3
	if aD == 0 {
		as = l2
		goto U
	}
	aq = l2
	ar = b + 104 + l2<<2
	aE = aD
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b2 == 0 {
		O = aq
		goto b
	}
	aF = aq + 1
	aG = aE + -1
	if aG != 0 {
		aq = aF
		ar = ar + 4
		aE = aG
		goto V
	}
	as = aF
U:
	if uint32(l2+1) < 3 {
		goto g
	}
	A = as
	B = b + 104 + as<<2
W:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if b3 == 0 {
		O = A
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if b4 != 0 {
		goto X
	}
	O = A + 1
	goto b
K:
	ap = 0
	b0 = m.G1
	b1 = Fn12116(m, l3, ay, b+112, ap, b+104, l2, Q, b0+94421, ap)
	a = m.M
	if b1 < ap {
		goto d
	}
	goto s
p:
	if l2 != 2 {
		goto M
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aB + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aC {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aC + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	goto g
q:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aA {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aA + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	am = 0
	bV = m.G1
	bW = Fn12116(m, l3, ay, b+112, am, b+104, l2, Q, bV+94421, am)
	a = m.M
	if bW < am {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
L:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < az {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = az + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	goto q
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if b5 == 0 {
		goto N
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if b6 == 0 {
		goto O
	}
	aH = A + 4
	if aH != 2 {
		A = aH
		B = B + 16
		goto W
	}
	goto g
j:
	bD = m.G1
	Fn12032(m, bD+94367, ae, bD+2742)
	a = m.M
	bE = 0
	if N != 0 {
		D = L
		E = N
		F = bE
		goto m
	}
	y = L
	z = bE
	goto n
t:
	bB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bB {
		L = aa
		N = ac
		ae = ad
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bC
	if bC != 0 {
		L = aa
		N = ac
		ae = ad
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	L = aa
	N = ac
	ae = ad
	goto j
k:
	if I == 0 {
		L = H
		N = J
		ae = K
		goto j
	}
	aa = H
	ab = I
	ac = J
	ad = K
	goto t
c:
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bz {
		H = t
		I = u
		J = v
		K = x
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		H = t
		I = u
		J = v
		K = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	H = t
	I = u
	J = v
	K = x
	goto k
a:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto u
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if r == 0 {
		H = o
		I = p
		J = q
		K = s
		goto k
	}
	t = o
	u = p
	v = q
	w = r
	x = s
	goto c
v:
	l = 0
	goto i
Q:
	g = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if g == 0 {
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(ci)+112))
	C = m.T0[at].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if C != 0 {
		goto ac
	}
	aX = 0
ad:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	cl = Fn12126(m)
	a = m.M
	if cl != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX
	a0 = m.G1
	if C != 0 {
		goto af
	}
	a1 = 21920
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0 + a1
	cm = m.G22
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, a0+45284, b+32)
	a = m.M
ae:
	if C == 0 {
		goto w
	}
	W = 0
	o = W
	p = W
	q = W
	r = W
	s = 97
	k = C
	goto a
ah:
	U = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aS {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aS + 1
ai:
	V = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aT {
		d = V
		c = U
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aT + 1
	d = V
	c = U
	goto h
r:
	if G < 3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cb = m.G1
	cc = m.G22
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, cb+104371, b)
	a = m.M
y:
	aR = m.G1
	Fn12032(m, aR+94367, 97, aR+2742)
	a = m.M
	goto v
P:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aO == 2 {
		goto ah
	}
	G = aO
	goto r
aj:
	if G < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	aP = m.G1
	if G == 1 {
		goto ak
	}
	aQ = 21920
al:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP + aQ
	cf = m.G22
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, aP+45284, b+16)
	a = m.M
	goto y
ak:
	aQ = 104833
	goto al
w:
	a2 = m.G1
	Fn12032(m, a2+94367, 97, a2+2742)
	a = m.M
	goto v
ac:
	au = m.T0[at].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if au == 0 {
		aX = 1
		goto ad
	}
	aU = 0
	cj = m.T0[at].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ck = Fn12125(m, cj, 2)
	a = m.M
	if !(aU <= ck) {
		o = 0
		p = g
		q = aU
		r = au
		s = 97
		k = C
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	d = au
	c = C
	goto h
af:
	a1 = 104833
	goto ag
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a3 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	a4 = b + 116
	a5 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[176])))
	av = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[177])))
	if av != cs {
		goto an
	}
	a6 = 24
ao:
	a7 = *(*int32)(unsafe.Add(a, uint32(X+a6)))
	if a7 == 0 {
		goto A
	}
	cv = m.T0[a7].(func(*base.Module, int32, int32, int32, int32) int32)(m, X, a4, -2147483646, 0)
	a = m.M
	i = cv
ap:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if i == 0 {
		goto T
	}
	cx = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[178])))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if bb == 0 {
		goto aq
	}
	cz = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, i, ba)
	a = m.M
	e = cz
ar:
	Y = 98
	if e != 0 {
		goto as
	}
	t = d
	u = 0
	v = c
	w = i
	x = Y
	goto c
A:
	cw = m.Env.PyObject_VectorcallDict(m, X, a4, int32(-2147483646), int32(0))
	a = m.M
	i = cw
	goto ap
an:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(av)+85)))
	if ct&8 == 0 {
		goto A
	}
	cu = *(*int32)(unsafe.Add(a, uint32(av)+28))
	a6 = cu
	goto ao
aq:
	cA = m.Env.PyObject_GetAttr(m, i, ba)
	a = m.M
	e = cA
	goto ar
as:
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
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = m.G31
	if cB != cC {
		goto at
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		f = c
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
	f = c
D:
	cD = m.G5
	if d != cD {
		goto au
	}
	cE = m.G1
	cF = m.G12
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	m.Env.PyErr_SetString(m, cG, cE+56954)
	a = m.M
	cH = m.G5
	t = cH
	u = e
	v = c
	w = f
	x = Y
	goto c
at:
	bf = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if bf != 0 {
		f = bf
		goto D
	}
	aa = d
	ab = e
	ac = c
	ad = 98
	goto t
au:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G11
	if cI != cJ {
		goto av
	}
	bg = m.Env.PyDict_Copy(m, d)
	a = m.M
	if bg != 0 {
		h = bg
		goto E
	}
	t = d
	u = e
	v = c
	w = f
	x = Y
	goto c
E:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cL)+64))
	if bj == 0 {
		goto aw
	}
	aw = 98
	cM = m.G1
	cN = m.Env.Py_EnterRecursiveCall(m, cM+11065)
	a = m.M
	if cN != 0 {
		o = d
		p = e
		q = c
		r = f
		s = aw
		k = h
		goto a
	}
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, e, f, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bk != 0 {
		Z = bk
		goto F
	}
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO != 0 {
		o = d
		p = e
		q = c
		r = f
		s = aw
		k = h
		goto a
	}
	cP = m.G1
	cQ = m.G19
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetString(m, cR, cP+43629)
	a = m.M
	o = d
	p = e
	q = c
	r = f
	s = aw
	k = h
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
	cK = m.G11
	bi = Fn12026(m, cK, b+116, -2147483647)
	a = m.M
	if bi == bh {
		t = d
		u = e
		v = c
		w = f
		x = Y
		goto c
	}
	h = bi
	goto E
F:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	bs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	bu = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < bv {
		D = d
		E = c
		F = bu
		goto m
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv + 1
	D = d
	E = c
	F = bw
	goto m
aw:
	bl = m.Env.PyObject_Call(m, e, f, h)
	a = m.M
	if bl != 0 {
		Z = bl
		goto F
	}
	o = d
	p = e
	q = c
	r = f
	s = 98
	k = h
	goto a
}
