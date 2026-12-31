//go:build !arm64 && !amd64

package p106

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p105"
	"unsafe"
)

func Fn1441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bL, b, af, A, ag, K, ah, L, ai, N, aj, O, bM, bN, P int32
	var ak, Q, al, R, am, B, bO, bP, bQ, S, bR, bS, an, ao, T, U int32
	var bT, V, W, r, s, bU, bV, bW, bX, ap, f, bY, bZ, aq, b0, ar int32
	var b1, X, b2, u, as, at, b3, b4, b5, au, j, b6, b7, Y, Z, av int32
	var aw, ax, ay, v, az, t, aA, aB, e, aC, aD, aE, aF, aG, b8, b9 int32
	var ca, cb, aH, aI, aJ, aK, aL, cc, aa, cd, w, aM, aN, ce, cf, cg int32
	var aO, aP, aQ, aR, aS, k, ch, aT, ci, aU, cj, ck, c, aV, aW, aX int32
	var cl, ab, cm, x, aY, aZ, cn, co, cp, a0, l, cq, a1, cr, a2, cs int32
	var ct, g, a3, a4, cu, cv, ac, ad, a5, a6, a7, a8, n, h, a9, ba int32
	var cw, q, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, C, bl, bm, bn int32
	var bo, i, o, bp, bq, br, bs, bt, bu, bv, bw, d, bx, p, D, by int32
	var bz, E, bA, bB, F, bC, bD, y, G, cx, cy, cz, H, bE, bF, I int32
	var bG, bH, J, bI, bJ, bK, z int32
	var cA, cB int64
	_, _ = bQ, cz
	ae = 0
	bL = m.G0
	b = bL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	af = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	if l3 == ae {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto o
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 44243
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 29282
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+107209, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bK = m.G1
	Fn1332(m, bK+44216, 298, bK+2799)
	a = m.M
	z = 0
g:
	m.G0 = b + 96
	return z
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 44243
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29282
	cx = m.G16
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, G+107209, b+32)
	a = m.M
	goto e
P:
	y = s + 2
	goto c
Q:
	y = s + 3
	goto c
R:
	y = l2 + U
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+87)))
	if bZ&16 != 0 {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		p = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aq + 1
	p = f
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		z = p
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		z = p
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		z = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	z = p
	goto g
r:
	an = 3
	ao = l2 & an
	if ao == an {
		W = l2
		goto T
	}
	T = b + 64 + l2<<2
	U = 0
U:
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if bT == 0 {
		goto R
	}
	V = U + 1
	if ao^V != 3 {
		T = T + 4
		U = V
		goto U
	}
	W = l2 + V
T:
	if uint32(l2) < 3 {
		goto h
	}
	r = b + 64 + W<<2
	s = W
V:
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if bU == 0 {
		y = s
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bV != 0 {
		goto W
	}
	y = s + 1
	goto c
M:
	S = 0
	bR = m.G1
	bS = Fn1408(m, l3, ag, b+80, S, b+64, l2, A, bR+44243, S)
	a = m.M
	if bS < S {
		goto e
	}
	goto r
o:
	if l2 != 3 {
		goto O
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	goto h
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = 0
	bM = m.G1
	bN = Fn1408(m, l3, ag, b+80, O, b+64, l2, A, bM+44243, O)
	a = m.M
	if bN < O {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto r
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	goto p
N:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	goto q
W:
	bW = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bW == 0 {
		goto P
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bX == 0 {
		goto Q
	}
	ap = s + 4
	if ap != 3 {
		r = r + 16
		s = ap
		goto V
	}
	goto h
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ar = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	X = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	b2 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b1, X, b2)
	a = m.M
	if u == 0 {
		goto ad
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		j = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as + 1
	j = u
s:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = m.G32
	if b6 == b7 {
		goto ae
	}
	v = j
	az = b + 84
	t = 0
	aA = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	aB = 0
	e = Fn1326(m, v, az, aA, aB)
	a = m.M
	if t == aB {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	aG = 304
	if e == 0 {
		d = aG
		goto a
	}
	b8 = m.G26
	if e == b8 {
		goto u
	}
	b9 = m.G14
	if e == b9 {
		goto u
	}
	ca = m.G5
	if e != ca {
		goto ag
	}
u:
	cb = m.G26
	aI = base.B2i32(e == cb)
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if aI == 0 {
		goto ai
	}
	aL = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[2])))
	aa = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[4])))
	cd = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cc, aa, cd)
	a = m.M
	if w == 0 {
		goto aj
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		k = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
	k = w
w:
	ch = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[5])))
	ci = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aU == 0 {
		goto ak
	}
	cj = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, k, aT)
	a = m.M
	c = cj
al:
	if c == 0 {
		C = k
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aX = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[2])))
	ab = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[6])))
	cm = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cl, ab, cm)
	a = m.M
	if x == 0 {
		goto am
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		l = x
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aY + 1
	l = x
z:
	cq = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[7])))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if a2 == 0 {
		goto an
	}
	cs = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l, a1)
	a = m.M
	g = cs
ao:
	if g == 0 {
		C = l
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = m.G32
	if cu == cv {
		goto ap
	}
	n = c
	h = 0
	a9 = b + 80 | 4
	ba = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	cw = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[8])))
	if q == 0 {
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
as:
	bc = m.Env.PyObject_Vectorcall(m, n, a9, ba, q)
	a = m.M
	if h == 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if bc != 0 {
		p = bc
		goto d
	}
	d = 305
a:
	bx = m.G1
	Fn1332(m, bx+44216, d, bx+2799)
	a = m.M
	p = 0
	goto d
ad:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto E
	}
	b3 = m.G20
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, at, b4)
	a = m.M
	if b5 != 0 {
		goto at
	}
	d = 304
	goto a
E:
	au = Fn1334(m, X)
	a = m.M
	if au != 0 {
		j = au
		goto s
	}
	d = 304
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ae:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
au:
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
av:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto F
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	v = Y
	az = b + 80
	t = Z
	aA = 2
	goto af
aw:
	d = 305
	goto a
G:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	d = bv
	goto a
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		d = aG
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	aS = 304
	if aR == 0 {
		bv = aS
		bw = e
		goto G
	}
	d = aS
	goto a
ag:
	aH = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aH < 0 {
		goto ax
	}
	aI = aH
	goto ah
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		p = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aP + 1
	p = f
	goto d
aj:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto H
	}
	ce = m.G20
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aN, cf)
	a = m.M
	if cg != 0 {
		goto ay
	}
	d = 305
	goto a
H:
	aO = Fn1334(m, aa)
	a = m.M
	if aO != 0 {
		k = aO
		goto w
	}
	d = 305
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ak:
	ck = m.Env.PyObject_GetAttr(m, k, aT)
	a = m.M
	c = ck
	goto al
b:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	br = 305
	if i == 0 {
		d = br
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		d = br
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	bu = 305
	if bt != 0 {
		d = bu
		goto a
	}
	bv = bu
	bw = i
	goto G
ar:
	if h == 0 {
		i = g
		o = n
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		i = g
		o = n
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		i = g
		o = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = g
	o = n
	goto b
x:
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if c == 0 {
		goto aw
	}
	i = 0
	o = c
	goto b
am:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto K
	}
	cn = m.G20
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aZ, co)
	a = m.M
	if cp != 0 {
		goto az
	}
	i = 0
	o = c
	goto b
K:
	a0 = Fn1334(m, ab)
	a = m.M
	if a0 != 0 {
		l = a0
		goto z
	}
	i = 0
	o = c
	goto b
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
an:
	ct = m.Env.PyObject_GetAttr(m, l, a1)
	a = m.M
	g = ct
	goto ao
ap:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a6 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a6 + 1
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto L
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	n = ac
	h = ad
	a9 = b + 80
	ba = 2
	goto aq
}
func Fn1723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn1659(m, bI+9965, 31, bI+2352)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 10040
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 29282
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, R+107209, b+32)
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
	cq = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[10])))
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
	bL = Fn1705(m, l3, l1+l2<<2, b+64, f, b+80, as, V, bK+10040, 1)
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
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[11])))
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
	Fn1659(m, bm+9965, y, bm+2352)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 10040
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 29282
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, E+107209, b)
	a = m.M
	goto c
ae:
	bW = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[12])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b9
	G = 35
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	B = Fn1658(m, cb, b+68, -2147483647)
	a = m.M
	if B == aK {
		y = G
		goto e
	}
	Fn1715(m, B, 0)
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
	Fn1659(m, bj+9965, bi, bj+2352)
	a = m.M
	w = 0
	x = d
	goto j
k:
	bg = m.G1
	Fn1659(m, bg+9965, N, bg+2352)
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
	bZ = m.G25
	if ag == bZ {
		goto h
	}
	b0 = m.G27
	if ag != b0 {
		goto an
	}
	if e != z {
		goto h
	}
	A = 1
	goto i
an:
	b1 = m.G33
	if ag != b1 {
		goto h
	}
	if e != z {
		goto al
	}
	A = 1
	goto i
am:
	b2 = m.G26
	if i == b2 {
		goto B
	}
	b3 = m.G14
	if i == b3 {
		goto B
	}
	b4 = m.G5
	if i != b4 {
		goto ao
	}
B:
	b5 = m.G26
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
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[14])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[15])))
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
	ci = m.Env.Py_EnterRecursiveCall(m, ch+14230)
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
	cl = m.G24
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	m.Env.PyErr_SetString(m, cm, ck+53462)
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
func Fn2374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bD, b, bE, V, W, ap, X, bF, bG, q, I, bH, bI, bJ, J int32
	var aq, h, bK, ar, bL, as, bM, K, bN, bO, bP, at, au, bQ, c, av int32
	var aw, bR, Y, bS, y, ax, ay, bT, bU, bV, az, n, bW, aA, bX, aB int32
	var bY, bZ, j, aC, aD, aE, b0, b1, r, k, aF, Z, aG, aH, aI, b2 int32
	var b3, b4, b5, aJ, aK, aL, aM, aN, b6, aa, b7, z, aO, aP, b8, b9 int32
	var ca, aQ, l, cb, aR, cc, aS, cd, ce, o, L, aT, cf, cg, ab, ac int32
	var aU, aV, aW, aX, aY, s, A, aZ, a0, N, a1, a2, a3, a4, a5, a6 int32
	var d, ch, ci, cj, ck, a7, a8, a9, ad, ba, cl, O, cm, P, cn, co int32
	var i, cp, B, cq, cr, ae, cs, ct, cu, bb, p, cv, cw, cx, cy, cz int32
	var af, bc, bd, cA, C, be, bf, cB, ag, bg, cC, cD, cE, bh, cF, bi int32
	var cG, cH, ah, t, cI, u, bj, cJ, cK, D, bk, bl, bm, cL, bn, cM int32
	var cN, ai, aj, bo, cO, cP, cQ, cR, Q, R, S, T, bp, bq, br, E int32
	var F, G, bs, bt, bu, ak, al, am, an, e, f, g, bv, v, w, x int32
	var bw, bx, by, bz, U, bA, bB, bC, H int32
	var cS int64
	_, _, _ = bJ, bP, cR
	ao = 0
	bD = m.G0
	b = bD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	bE = m.G1
	cS = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cS
	if l3 == ao {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 90375
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 107829
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, K+107209, b+16)
	a = m.M
b:
	bC = m.G1
	Fn2266(m, bC+89783, 85, bC+777)
	a = m.M
	H = 0
c:
	m.G0 = b + 96
	return H
o:
	if c != 0 {
		goto M
	}
	av = 0
	e = av
	f = av
	g = 86
a:
	bv = m.G1
	Fn2266(m, bv+89783, g, bv+777)
	a = m.M
	v = e
	w = f
	x = 0
p:
	if v == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	if w == 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		H = x
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bA {
		H = x
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bB
	if bB != 0 {
		H = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	H = x
	goto c
N:
	bQ = m.Env.PyObject_GetAttr(m, h, ar)
	a = m.M
	c = bQ
	goto o
O:
	if q == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
h:
	bK = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[17])))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if as == 0 {
		goto N
	}
	bM = m.T0[as].(func(*base.Module, int32, int32) int32)(m, h, ar)
	a = m.M
	c = bM
	goto o
m:
	if l2 != 1 {
		goto L
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aq + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	h = J
	goto h
n:
	X = 0
	bF = m.G1
	bG = Fn2356(m, l3, l1+l2<<2, b+80, X, b+76, l2, V, bF+90375, X)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bG < X {
		goto O
	}
	if l2 != 0 {
		h = q
		goto h
	}
	if q != 0 {
		h = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 90375
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 107829
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, I+107209, b+48)
	a = m.M
	goto b
K:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto n
M:
	aw = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[18])))
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[19])))
	bS = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bR, Y, bS)
	a = m.M
	if y == 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		n = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
	n = y
q:
	bW = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[20])))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aB == 0 {
		goto S
	}
	bY = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, n, aA)
	a = m.M
	j = bY
T:
	if j != 0 {
		goto U
	}
	E = c
	F = n
	G = 87
r:
	bs = *(*int32)(unsafe.Add(a, uint32(F)))
	if bs <= 1073741823 {
		goto V
	}
	e = E
	f = 0
	g = G
	goto a
s:
	e = c
	f = 0
	g = 87
	goto a
R:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto W
	}
	bT = m.G20
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, ay, bU)
	a = m.M
	if bV == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	az = Fn2273(m, Y)
	a = m.M
	if az == 0 {
		goto s
	}
	n = az
	goto q
S:
	bZ = m.Env.PyObject_GetAttr(m, n, aA)
	a = m.M
	j = bZ
	goto T
i:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = ak
	f = am
	g = an
	goto a
U:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aE + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	r = 0
	k = m.Env.PyObject_VectorcallMethod(m, b1, b+80, int32(-2147483646), r)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto j
	}
	Z = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		aH = Z
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG
Y:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if k == 0 {
		e = c
		f = r
		g = 87
		goto a
	}
	b2 = m.G26
	if k == b2 {
		goto u
	}
	b3 = m.G14
	if k == b3 {
		goto u
	}
	b4 = m.G5
	if k != b4 {
		goto Z
	}
u:
	b5 = m.G26
	aK = base.B2i32(k == b5)
aa:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if aK == 0 {
		goto ab
	}
	d = c
k:
	ch = m.G26
	if d == ch {
		goto w
	}
	ci = m.G14
	if d == ci {
		goto w
	}
	cj = m.G5
	if d != cj {
		goto ac
	}
w:
	ck = m.G26
	ba = base.B2i32(d == ck)
ad:
	cl = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[22])))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if ba == 0 {
		goto ae
	}
	if P == 0 {
		goto af
	}
	cn = m.T0[P].(func(*base.Module, int32, int32) int32)(m, h, O)
	a = m.M
	i = cn
ag:
	if i == 0 {
		goto x
	}
	cp = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[23])))
	cq = m.G5
	if B != cq {
		goto ah
	}
	cr = m.G5
	if i != cr {
		goto d
	}
	C = 1
e:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if C == 0 {
		goto ai
	}
	cB = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[24])))
	bg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bg {
		t = ag
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bg + 1
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[24])))
	t = cD
z:
	cI = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[25])))
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bj + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	D = m.Env.PyObject_VectorcallMethod(m, cK, b+80, int32(-2147483645), int32(0))
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto A
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if D != 0 {
		goto ak
	}
	e = d
	f = t
	g = 91
	goto a
x:
	e = d
	f = r
	g = 90
	goto a
B:
	v = d
	w = t
	x = br
	goto p
C:
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bp {
		e = Q
		f = S
		g = T
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bq
	if bq == 0 {
		ak = Q
		al = R
		am = S
		an = T
		goto i
	}
	e = Q
	f = S
	g = T
	goto a
Z:
	aJ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= aJ {
		aK = aJ
		goto aa
	}
	Q = c
	R = k
	S = 0
	T = 87
	goto C
al:
	if L <= 1073741823 {
		goto am
	}
	e = c
	f = r
	g = 88
	goto a
ab:
	aN = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[18])))
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[19])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b6, aa, b7)
	a = m.M
	if z == 0 {
		goto an
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		l = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aO + 1
	l = z
D:
	cb = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[27])))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aS == 0 {
		goto ao
	}
	cd = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, l, aR)
	a = m.M
	o = cd
ap:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if o == 0 {
		goto al
	}
	if 1073741823 < L {
		goto E
	}
	aT = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	cf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cg = m.G32
	if cf == cg {
		goto aq
	}
	aY = b + 84
	s = 0
	A = o
	aZ = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	a0 = 0
	N = Fn2257(m, A, aY, aZ, a0)
	a = m.M
	if s == a0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if N != 0 {
		goto as
	}
	e = c
	f = 0
	g = 88
	goto a
an:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto G
	}
	b8 = m.G20
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aP, b9)
	a = m.M
	if ca != 0 {
		goto at
	}
	e = c
	f = r
	g = 88
	goto a
G:
	aQ = Fn2273(m, aa)
	a = m.M
	if aQ != 0 {
		l = aQ
		goto D
	}
	e = c
	f = r
	g = 88
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ao:
	ce = m.Env.PyObject_GetAttr(m, l, aR)
	a = m.M
	o = ce
	goto ap
aq:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aU + 1
au:
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aV {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aV + 1
av:
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto H
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	aY = b + 80
	s = ac
	A = ab
	aZ = 2
	goto ar
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		d = N
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		d = N
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = N
	goto k
ac:
	a7 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a7 {
		ba = a7
		goto ad
	}
	e = d
	f = 0
	g = 89
	goto a
am:
	a8 = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	a9 = 88
	ad = 0
	if a8 == ad {
		ak = c
		al = l
		am = ad
		an = a9
		goto i
	}
	e = c
	f = ad
	g = a9
	goto a
aw:
	bo = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	cP = m.G16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, bo+29047, b)
	a = m.M
	Q = d
	R = D
	S = t
	T = 91
	goto C
ae:
	if P == 0 {
		goto ax
	}
	cM = m.T0[P].(func(*base.Module, int32, int32) int32)(m, h, O)
	a = m.M
	ai = cM
ay:
	aj = 0
	if ai == aj {
		goto az
	}
	v = d
	w = aj
	x = ai
	goto p
af:
	co = m.Env.PyObject_GetAttr(m, h, O)
	a = m.M
	i = co
	goto ag
aA:
	cA = m.Env.PyUnicode_Equal(m, i, B)
	a = m.M
	C = base.B2i32(cA != 0)
	goto e
d:
	bb = 90
	p = m.Env.PyObject_RichCompare(m, i, B, int32(2))
	a = m.M
	if p != 0 {
		goto aB
	}
	E = d
	F = i
	G = bb
	goto r
ah:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cs = m.G25
	if ae == cs {
		goto d
	}
	ct = m.G27
	if ae != ct {
		goto aC
	}
	if i != B {
		goto d
	}
	C = 1
	goto e
aC:
	cu = m.G33
	if ae != cu {
		goto d
	}
	if i != B {
		goto aA
	}
	C = 1
	goto e
aB:
	cv = m.G26
	if p == cv {
		goto I
	}
	cw = m.G14
	if p == cw {
		goto I
	}
	cx = m.G5
	if p != cx {
		goto aD
	}
I:
	cy = m.G26
	af = base.B2i32(p == cy)
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	if 0 <= af {
		C = af
		goto e
	}
	E = d
	F = i
	G = bb
	goto r
aD:
	cz = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	af = cz
	goto aE
ai:
	cE = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[22])))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if bi == 0 {
		goto aF
	}
	cG = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, h, bh)
	a = m.M
	ah = cG
aG:
	if ah == 0 {
		goto x
	}
	t = ah
	goto z
aF:
	cH = m.Env.PyObject_GetAttr(m, h, bh)
	a = m.M
	ah = cH
	goto aG
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cL = m.G33
	if bm == cL {
		br = D
		goto B
	}
	bn = m.G5
	if D != bn {
		goto aw
	}
	br = bn
	goto B
ax:
	cN = m.Env.PyObject_GetAttr(m, h, O)
	a = m.M
	ai = cN
	goto ay
az:
	e = d
	f = aj
	g = 92
	goto a
V:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	bu = 0
	if bt != 0 {
		e = E
		f = bu
		g = G
		goto a
	}
	ak = E
	al = F
	am = bu
	an = G
	goto i
}
func Fn2693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dD = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L + 52164
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L + 107829
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, L+107209, b+112)
	a = m.M
b:
	bM = m.G1
	Fn2591(m, bM+52150, 29, bM+2886)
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
	Fn2591(m, bD+52150, p, bD+2886)
	a = m.M
	A = n
	B = o
	C = 0
	D = q
	goto h
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = m.G13
	if aJ == b2 {
		goto G
	}
	b3 = m.G5
	if f == b3 {
		goto s
	}
	aK = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK + 70888
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, aK+29047, b+96)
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
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[30])))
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
	bV = m.G33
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
	bQ = Fn2694(m, l3, l1+l2<<2, b+168, ah, b+164, l2, af, bP+52164, ah)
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
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J + 52164
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J + 107829
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, J+107209, b+144)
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
	dA = m.G16
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	m.Env.PyErr_SetString(m, dB, dz+71904)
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
	cg = m.G33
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
	ci = m.G33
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
	ck = m.G33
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
	r = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[31])))
	if r == 0 {
		goto x
	}
	cp = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[32])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[33])))
	if aX != 0 {
		aZ = aX
		goto ag
	}
	aY = 0
	cB = Fn2701(m)
	a = m.M
	if cB < aY {
		a0 = aY
		goto ah
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[33])))
	aZ = cD
ag:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	cE = Fn2583(m, aZ, F+12, -2147483647)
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
	aN = 29282
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM + aN
	cd = m.G34
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, aM+56032, b+80)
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
	ca = m.G34
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, b9+107293, b+64)
	a = m.M
	goto H
ak:
	aN = 107829
	goto al
p:
	bl = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dv
	dw = m.G16
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, bl+29047, b+48)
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
	s = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[31])))
	if s == 0 {
		goto A
	}
	cO = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[32])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[33])))
	if a5 != 0 {
		a7 = a5
		goto ar
	}
	a6 = 0
	c0 = Fn2701(m)
	a = m.M
	if c0 < a6 {
		a8 = a6
		goto as
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[33])))
	a7 = c2
ar:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	c3 = Fn2583(m, a7, G+12, -2147483647)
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
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[34])))
	cy = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	i = cy
	goto c
af:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[34])))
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
	cF = m.G33
	if a1 == cF {
		goto au
	}
	a2 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG
	cH = m.G16
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, a2+29047, b)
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[34])))
	cX = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, cW)
	a = m.M
	g = cX
	goto d
aq:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[34])))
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
	c4 = m.G33
	if a9 == c4 {
		goto ay
	}
	ba = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ba + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c5
	c6 = m.G16
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, ba+29047, b+32)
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
	dq = m.G33
	if bg == dq {
		goto aB
	}
	bh = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dr
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, bh+29047, b+16)
	a = m.M
B:
	bi = j
	bj = 37
	bk = g
	goto z
ay:
	c9 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[31])))
	if t == 0 {
		goto C
	}
	da = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[32])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[33])))
	if bc != 0 {
		be = bc
		goto aH
	}
	bd = 0
	dm = Fn2701(m)
	a = m.M
	if dm < bd {
		bf = bd
		goto aI
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[33])))
	be = do
aH:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	dp = Fn2583(m, be, H+12, -2147483647)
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[34])))
	dj = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, di)
	a = m.M
	j = dj
	goto e
aG:
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[34])))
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
func Fn3192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, ab, bK, O, P, ac, Q, ad, bL, bM, ae, bN, af, bO, ag int32
	var R, bP, E, bQ, bR, bS, F, ah, ai, G, aj, S, T, ak, bT, al int32
	var bU, am, j, c, an, ao, bV, bW, v, ap, aq, bX, bY, bZ, b0, o int32
	var b1, ar, as, at, b2, b3, b4, H, au, av, aw, ax, ay, az, aA, b5 int32
	var I, b6, J, b7, b8, p, q, K, aB, aC, b9, ca, aD, cb, aE, cc int32
	var cd, f, aF, ce, U, cf, w, aG, aH, cg, ch, ci, aI, g, cj, aJ int32
	var ck, aK, cl, cm, h, aL, aM, cn, aN, co, aO, cp, cq, l, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, V, cr, cs, aX, ct, cu, x, y, aY, aZ int32
	var a0, cv, W, a1, cw, cx, cy, cz, r, a2, a3, cA, cB, X, a4, cC int32
	var cD, a5, a6, cE, cF, a7, a8, a9, ba, n, bb, cG, Y, cH, z, bc int32
	var bd, cI, cJ, cK, be, i, cL, cM, Z, aa, bf, bg, bh, bi, bj, A int32
	var s, bk, bl, bm, bn, bo, bp, bq, t, u, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, d, e, bA, B, C, bB, bC, bD, bE, k, L, bF, bG int32
	var N, bH, bI, D int32
	var cN int64
	_, _, _ = bS, b1, b4
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	cN = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	if l3 == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 69348
	b1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto N
	}
	ar = o + 7868
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	if l2 < 1 {
		goto P
	}
	as = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	if l2 < 1 {
		goto R
	}
	at = o + 29282
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, o+107209, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	aw = m.G1
	Fn3061(m, aw+69336, 268, aw+1860)
	a = m.M
	D = 0
e:
	m.G0 = b + 80
	return D
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	if bG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		D = k
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		D = k
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	if bI != 0 {
		D = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	D = k
	goto e
p:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if C == 0 {
		k = B
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		k = B
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		k = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = B
	goto b
a:
	bA = m.G1
	Fn3061(m, bA+69336, e, bA+1860)
	a = m.M
	B = 0
	C = d
	goto p
r:
	b5 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[38])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aA == 0 {
		goto T
	}
	if J == 0 {
		goto U
	}
	b7 = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	p = b7
V:
	q = 0
	K = 277
	if p == q {
		d = q
		e = K
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	b9 = m.G5
	if p == b9 {
		goto t
	}
	ca = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[38])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aE == 0 {
		goto W
	}
	cc = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	f = cc
X:
	if f == 0 {
		d = q
		e = K
		goto a
	}
	aF = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[41])))
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[43])))
	cf = *(*int32)(unsafe.Add(a, uint32(U)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ce, U, cf)
	a = m.M
	if w == 0 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		g = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	g = w
u:
	cj = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[44])))
	ck = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aK == 0 {
		goto Z
	}
	cl = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, g, aJ)
	a = m.M
	h = cl
aa:
	if h == 0 {
		bq = g
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	cn = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[45])))
	co = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aO == 0 {
		goto ab
	}
	cp = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, h, aN)
	a = m.M
	l = cp
ac:
	if l != 0 {
		goto ad
	}
	t = 0
	u = h
x:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if t == 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	if u == 0 {
		d = q
		e = K
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		d = q
		e = K
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	bx = 277
	if bw != 0 {
		d = q
		e = bx
		goto a
	}
	by = u
	bz = bx
ae:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	d = 0
	e = bz
	goto a
af:
	az = m.G1
	Fn3061(m, az+69336, 275, az+1860)
	a = m.M
	k = 0
	goto b
ag:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ax <= ay {
		aA = ay
		goto r
	}
	d = ax
	e = 276
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
ah:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483647), ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto z
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if v == 0 {
		goto af
	}
	bX = m.G26
	if j == bX {
		goto A
	}
	bY = m.G14
	if j == bY {
		goto A
	}
	bZ = m.G5
	if j != bZ {
		goto ag
	}
A:
	b0 = m.G26
	aA = base.B2i32(j == b0)
	goto r
m:
	switch l2 + -1 {
	case 0:
		S = 0
		goto B
	case 1:
		goto ai
	default:
		goto M
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
n:
	bL = m.G1
	bM = Fn3150(m, l3, l1+l2<<2, b+64, b+56, l2, O, bL+69348)
	a = m.M
	if bM < 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae != 0 {
		R = ae
		goto aj
	}
	bN = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < af {
		goto ak
	}
	bO = m.G14
	*(*int32)(unsafe.Add(a, uint32(bO))) = af + 1
ak:
	ag = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	R = ag
aj:
	if l2 != 0 {
		j = R
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bP != 0 {
		j = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 69348
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 107829
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, E+107209, b+32)
	a = m.M
	goto g
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	goto n
L:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ac {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ac + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto o
B:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	if S != 0 {
		j = S
		goto f
	}
	bT = m.G14
	al = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < al {
		goto ao
	}
	bU = m.G14
	*(*int32)(unsafe.Add(a, uint32(bU))) = al + 1
ao:
	am = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	j = am
	goto f
ai:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	S = G
	goto B
N:
	ar = o + 8549
	goto O
P:
	as = 1
	goto Q
R:
	at = o + 107829
	goto S
v:
	t = bq
	u = 0
	goto x
C:
	bq = 0
	goto v
c:
	bb = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[41])))
	Y = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[42])))
	cH = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cG, Y, cH)
	a = m.M
	if z == 0 {
		goto aq
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		i = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bc + 1
	i = z
D:
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cM = m.G32
	if cL == cM {
		goto ar
	}
	bj = b + 68
	A = i
	s = 0
	bk = -2147483646
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bl = Fn3059(m, A, bj, bk)
	a = m.M
	if s == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if bl == 0 {
		goto l
	}
	B = bl
	C = n
	goto p
T:
	if J == 0 {
		goto at
	}
	cy = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	r = cy
au:
	if r != 0 {
		goto av
	}
	d = 0
	e = 280
	goto a
U:
	b8 = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	p = b8
	goto V
aw:
	cv = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[46])))
	a1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a1 {
		n = W
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a1 + 1
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[46])))
	n = cx
	goto c
t:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cs
	aX = 278
	ct = m.G34
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	x = Fn3059(m, cu, b+68, -2147483647)
	a = m.M
	if x == V {
		d = V
		e = aX
		goto a
	}
	y = 0
	Fn3094(m, x, y, y, y)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		d = y
		e = aX
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	a0 = 278
	if aZ == 0 {
		by = x
		bz = a0
		goto ae
	}
	d = y
	e = a0
	goto a
W:
	cd = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	f = cd
	goto X
Y:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto ax
	}
	cg = m.G20
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aH, ch)
	a = m.M
	if ci == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aI = Fn3064(m, U)
	a = m.M
	if aI == 0 {
		goto C
	}
	g = aI
	goto u
Z:
	cm = m.Env.PyObject_GetAttr(m, g, aJ)
	a = m.M
	h = cm
	goto aa
ab:
	cq = m.Env.PyObject_GetAttr(m, h, aN)
	a = m.M
	l = cq
	goto ac
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto F
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	aR = 0
	aS = Fn3170(m, f, l)
	a = m.M
	if aS < aR {
		t = l
		u = aR
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto G
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto H
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if aS == 0 {
		goto aw
	}
	goto t
at:
	cz = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	r = cz
	goto au
av:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	cA = m.G5
	if r != cA {
		goto ay
	}
	cB = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[48])))
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a4 {
		n = X
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a4 + 1
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[48])))
	n = cD
	goto c
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
az:
	a6 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a7 = 0
	a8 = m.Env.PyObject_VectorcallMethod(m, cF, b+64, int32(-2147483646), a7)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if a8 != 0 {
		n = a8
		goto c
	}
	d = a7
	e = 283
	goto a
l:
	d = n
	e = 284
	goto a
aq:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aA
	}
	cI = m.G20
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, bd, cJ)
	a = m.M
	if cK == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	be = Fn3064(m, Y)
	a = m.M
	if be == 0 {
		goto l
	}
	i = be
	goto D
ar:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bf {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bf + 1
aB:
	bg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bg {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bg + 1
aC:
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bj = b + 64
	A = Z
	s = aa
	bk = 3
	goto as
}
func Fn3368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, X, r, s, v, Y, Z, e, k, aa, ab, ac, l, w int32
	var f, x, n, y, ad, z, A, g, ae, o, af, ag, ah, B, C, ai int32
	var D, E, F, G, H, c, t, I, J, aj, h, ak, al, am, an, ao int32
	var p, K, L, i, N, O, P, Q, R, S, d, q, T, U, j int32
	var ap, V int64
	_, _, _ = ac, ae, ah
	u = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	X = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 66276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107829
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+107209, b)
	a = m.M
a:
	H = m.G1
	Fn3230(m, H+66224, 88, H+1058)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn3230(m, N+66224, 88, N+1058)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
n:
	aj = m.G2
	h = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	p = Fn3235(m, ak, aj+1661, al, c, am, an, ao)
	a = m.M
	if p == 0 {
		i = c
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L == 0 {
		R = p
		S = c
		goto h
	}
	d = p
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		c = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
	goto d
o:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[51])))
	if y < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 16 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[51]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+937156+A<<2)+708))
	V = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(g))) = V
	ae = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	Y = m.G1
	Z = Fn3343(m, l3, l1+l2<<2, b+64, b+76, l2, r, Y+66276)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto o
	}
	if l2 != 0 {
		f = e
		goto e
	}
	if e != 0 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 66276
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107829
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+107209, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn3659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, ai, bz, C, aj, W, ak, X, al, bA, bB, Y, am, Z, an int32
	var D, bC, bD, bE, bF, bG, ao, aa, ab, ap, bH, aq, ar, ac, s, t int32
	var bI, bJ, bK, bL, as, bM, c, e, at, bN, bO, bP, au, bQ, bR, bS int32
	var bT, av, bU, aw, bV, bW, f, bX, v, bY, bZ, ad, b0, b1, b2, ax int32
	var i, b3, b4, b5, b6, b7, ae, ay, az, aA, b8, w, aB, aC, b9, E int32
	var ca, F, cb, cc, j, cd, aD, ce, aE, cf, cg, x, aF, aG, ch, ci int32
	var k, cj, aH, ck, aI, cl, cm, y, aJ, aK, aL, aM, d, cn, p, co int32
	var aN, af, cp, cq, cr, cs, aO, aP, aQ, aR, aS, l, ct, cu, cv, cw int32
	var cx, ag, aT, aU, aV, cy, cz, G, cA, cB, cC, aW, cD, aX, cE, aY int32
	var cF, cG, n, aZ, cH, a0, cI, a1, cJ, cK, u, a2, a3, cL, cM, H int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, z, I, J int32
	var K, bh, bi, L, N, O, bj, bk, g, h, bl, cN, ah, P, Q, bm int32
	var q, r, bn, bo, o, R, bp, bq, S, br, bs, A, T, cO, cP, cQ int32
	var U, bt, bu, V, bv, bw, bx, B int32
	var cR int64
	_, _ = bE, cQ
	by = m.G0
	b = by - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ai = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	cR = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	if l3 == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto q
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto r
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 81572
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29282
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, D+107209, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bw
	if bw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	bx = m.G1
	Fn3552(m, bx+81534, 60, bx+3459)
	a = m.M
	B = 0
f:
	m.G0 = b + 80
	return B
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bt {
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bu
	if bu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 81572
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29282
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, T+107209, b+32)
	a = m.M
	goto d
P:
	A = s + 2
	goto b
Q:
	A = s + 3
	goto b
g:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto R
	}
	at = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[59])))
	bO = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[60])))
	bP = m.Env.PyDict_SetItem(m, e, bN, bO)
	a = m.M
	if bP < 0 {
		goto s
	}
	au = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[61])))
	bR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[62])))
	bS = m.Env.PyDict_SetItem(m, e, bQ, bR)
	a = m.M
	if bS < 0 {
		goto s
	}
	bT = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[63])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aw == 0 {
		goto S
	}
	bV = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	f = bV
T:
	if f != 0 {
		goto U
	}
	g = 0
	h = 64
a:
	bl = m.G1
	Fn3552(m, bl+81534, h, bl+3459)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = cN
	P = 0
	Q = g
V:
	if 1073741823 < ah {
		q = P
		r = Q
		goto n
	}
	bm = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		q = P
		r = Q
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = P
	r = Q
n:
	if r == 0 {
		o = q
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		o = q
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bo
	if bo != 0 {
		o = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	o = q
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		B = o
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		B = o
		goto f
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		B = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	B = o
	goto f
t:
	ao = (2 - l2) & 3
	if ao == 0 {
		ac = l2
		goto W
	}
	aa = l2
	ab = b + 56 + l2<<2
	ap = ao
X:
	bH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bH == 0 {
		A = aa
		goto b
	}
	aq = aa + 1
	ar = ap + -1
	if ar != 0 {
		aa = aq
		ab = ab + 4
		ap = ar
		goto X
	}
	ac = aq
W:
	if uint32(l2+1) < 3 {
		goto g
	}
	s = ac
	t = b + 56 + ac<<2
Y:
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if bI == 0 {
		A = s
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bJ != 0 {
		goto Z
	}
	A = s + 1
	goto b
M:
	bF = m.G1
	bG = Fn3650(m, l3, aj, b+64, b+56, l2, C, bF+81572)
	a = m.M
	if bG < 0 {
		goto d
	}
	goto t
q:
	if l2 != 2 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	bA = m.G1
	bB = Fn3650(m, l3, aj, b+64, b+56, l2, C, bA+81572)
	a = m.M
	if bB < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
N:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto r
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bK == 0 {
		goto P
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bL == 0 {
		goto Q
	}
	as = s + 4
	if as != 2 {
		s = as
		t = t + 16
		goto Y
	}
	goto g
u:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bj {
		g = L
		h = O
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bk
	if bk != 0 {
		g = L
		h = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	g = L
	h = O
	goto a
p:
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		goto v
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if J == 0 {
		g = I
		h = K
		goto a
	}
	L = I
	N = J
	O = K
	goto u
w:
	z = be
	I = 0
	J = bf
	K = bg
	goto p
x:
	be = bc
	bf = 0
	bg = bd
	goto w
y:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
ae:
	cD = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[64])))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aY == 0 {
		goto af
	}
	cF = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	n = cF
ag:
	aZ = 69
	if n != 0 {
		goto ah
	}
	z = c
	I = d
	J = 0
	K = aZ
	goto p
i:
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[65])))
	cC = m.Env.PyDict_SetItem(m, e, cB, G)
	a = m.M
	if 0 <= cC {
		goto y
	}
	g = d
	h = 68
	goto a
z:
	if aV == 0 {
		goto y
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[66])))
	G = cz
	goto i
j:
	aS = 67
	l = m.Env.PyObject_RichCompare(m, d, p, int32(2))
	a = m.M
	if l == 0 {
		g = d
		h = aS
		goto a
	}
	ct = m.G26
	if l == ct {
		goto A
	}
	cu = m.G14
	if l == cu {
		goto A
	}
	cv = m.G5
	if l != cv {
		goto ai
	}
A:
	cw = m.G26
	ag = base.B2i32(l == cw)
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if ag < 0 {
		g = d
		h = aS
		goto a
	}
	aV = ag
	goto z
C:
	o = 0
	goto h
R:
	aR = m.G1
	Fn3552(m, aR+81534, 61, aR+3459)
	a = m.M
	goto C
s:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	aQ = m.G1
	Fn3552(m, aQ+81534, 61, aQ+3459)
	a = m.M
	goto C
S:
	bW = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	f = bW
	goto T
U:
	bX = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[67])))
	bY = m.G5
	if v != bY {
		goto ak
	}
	bZ = m.G5
	if f != bZ {
		goto k
	}
	w = 1
l:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto E
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	b9 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[68])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if w == 0 {
		goto al
	}
	if F == 0 {
		goto am
	}
	cb = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	j = cb
an:
	if j != 0 {
		goto ao
	}
	g = 0
	h = 63
	goto a
ap:
	b8 = m.Env.PyUnicode_Equal(m, f, v)
	a = m.M
	w = base.B2i32(b8 != 0)
	goto l
k:
	ax = 64
	i = m.Env.PyObject_RichCompare(m, f, v, int32(2))
	a = m.M
	if i == 0 {
		bc = f
		bd = ax
		goto x
	}
	b3 = m.G26
	if i == b3 {
		goto F
	}
	b4 = m.G14
	if i == b4 {
		goto F
	}
	b5 = m.G5
	if i != b5 {
		goto aq
	}
F:
	b6 = m.G26
	ae = base.B2i32(i == b6)
ar:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto G
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	aA = 0
	if ae < aA {
		be = f
		bf = aA
		bg = ax
		goto w
	}
	w = ae
	goto l
ak:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b0 = m.G25
	if ad == b0 {
		goto k
	}
	b1 = m.G27
	if ad != b1 {
		goto as
	}
	if f != v {
		goto k
	}
	w = 1
	goto l
as:
	b2 = m.G33
	if ad != b2 {
		goto k
	}
	if f != v {
		goto ap
	}
	w = 1
	goto l
aq:
	b7 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ae = b7
	goto ar
c:
	cn = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[66])))
	co = m.G5
	if p != co {
		goto at
	}
	aN = m.G5
	if d == aN {
		G = aN
		goto i
	}
	goto j
H:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	d = aM
	goto c
al:
	if F == 0 {
		goto au
	}
	ch = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	k = ch
av:
	if k != 0 {
		goto aw
	}
	g = 0
	h = 65
	goto a
am:
	cc = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	j = cc
	goto an
ao:
	cd = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[69])))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aE == 0 {
		goto ax
	}
	cf = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, j, aD)
	a = m.M
	x = cf
ay:
	if x != 0 {
		goto az
	}
	bc = j
	bd = 63
	goto x
ax:
	cg = m.Env.PyObject_GetAttr(m, j, aD)
	a = m.M
	x = cg
	goto ay
az:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		d = x
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG == 0 {
		aL = j
		aM = x
		goto H
	}
	d = x
	goto c
au:
	ci = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	k = ci
	goto av
aw:
	cj = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[70])))
	ck = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aI == 0 {
		goto aA
	}
	cl = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, k, aH)
	a = m.M
	y = cl
aB:
	if y != 0 {
		goto aC
	}
	L = 0
	N = k
	O = 65
	goto u
aA:
	cm = m.Env.PyObject_GetAttr(m, k, aH)
	a = m.M
	y = cm
	goto aB
aC:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		d = y
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		d = y
		goto c
	}
	aL = k
	aM = y
	goto H
at:
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G25
	if af == cp {
		goto j
	}
	cq = m.G27
	if af != cq {
		goto aD
	}
	if d != p {
		goto j
	}
	G = p
	goto i
aD:
	cr = m.G33
	if af != cr {
		goto j
	}
	if d == p {
		G = p
		goto i
	}
	cs = m.Env.PyUnicode_Equal(m, d, p)
	a = m.M
	aV = base.B2i32(cs != 0)
	goto z
ai:
	cx = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	ag = cx
	goto aj
af:
	cG = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	n = cG
	goto ag
ah:
	cH = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[71])))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a1 == 0 {
		goto aE
	}
	cJ = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, n, a0)
	a = m.M
	u = cJ
aF:
	if u != 0 {
		goto aG
	}
	z = c
	I = d
	J = n
	K = aZ
	goto p
aE:
	cK = m.Env.PyObject_GetAttr(m, n, a0)
	a = m.M
	u = cK
	goto aF
aG:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.Env.PyObject_VectorcallMethod(m, cM, b+64, int32(-2147483644), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if H == 0 {
		g = d
		h = 69
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(ba <= 1073741823) {
		q = e
		r = d
		goto n
	}
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	ah = bb
	P = e
	Q = d
	goto V
}
func Fn3996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, bN, b, e, bO, bP, ao, Q, bQ, bR, bS, bT, ap, R, bU, aq int32
	var bV, bW, j, ar, z, bX, as, bY, at, bZ, b0, h, E, au, b1, av int32
	var b2, aw, S, b3, b4, T, ax, b5, b6, b7, b8, ay, az, k, aA, aB int32
	var aC, aD, b9, ca, F, aE, aF, U, aG, aH, aI, cb, G, aJ, cc, cd int32
	var ce, cf, aK, cg, aL, ch, ci, t, cj, aM, V, aN, aO, ck, H, aP int32
	var cl, cm, cn, co, aQ, cp, aR, cq, cr, q, I, cs, ct, cu, cv, aS int32
	var aT, W, aU, cw, cx, aV, X, aW, aX, aY, cy, Y, cz, A, aZ, a0 int32
	var cA, cB, cC, a1, f, cD, J, cE, a2, cF, a3, cG, cH, g, a4, Z int32
	var cI, a5, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, K, a6, a7 int32
	var cU, cV, i, aa, a8, a9, cW, L, cX, ba, cY, bb, cZ, c0, ab, c1 int32
	var N, c2, bc, c3, bd, c4, c5, r, c6, c7, ac, ad, be, bf, bg, bh int32
	var bi, s, u, bj, c8, c9, da, db, v, bk, bl, bm, bn, bo, bp, ae int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, af, ag, ah, O, ai, bz, bA int32
	var bB, aj, ak, bC, dc, dd, de, l, n, o, p, bD, bE, B, C, D int32
	var w, x, y, bF, bG, d, c, P, bH, bI, bJ, bK, al, df, bL, am int32
	var bM int32
	_, _, _ = ce, cn, de
	an = 0
	bN = m.G0
	b = bN - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bO != 0 {
		bM = an
		goto G
	}
	bP = m.G5
	if l2 == bP {
		goto H
	}
	ao = 1170
	Q = 0
	if l2 == Q {
		d = ao
		c = Q
		goto a
	}
	bQ = m.G1
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+68759)
	a = m.M
	d = ao
	c = Q
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	if c == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	al = 0
	df = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if df == al {
		am = al
		goto l
	}
	bL = m.G1
	Fn3992(m)
	a = m.M
	Fn3811(m, bL+53143, d, bL+1634)
	a = m.M
	am = al
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3822(m, l0)
	a = m.M
	bM = am
G:
	m.G0 = b + 80
	return bM
H:
	bT = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[73])))
	R = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aq == 0 {
		goto I
	}
	bV = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, R, ap)
	a = m.M
	j = bV
J:
	ar = 1171
	z = 0
	if j == z {
		W = z
		goto h
	}
	bX = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[74])))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if at == 0 {
		goto K
	}
	bZ = m.T0[at].(func(*base.Module, int32, int32) int32)(m, j, as)
	a = m.M
	h = bZ
L:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if h == 0 {
		goto M
	}
	if 1073741823 < E {
		goto m
	}
	au = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	b1 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[75])))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b2)+64))
	if aw == 0 {
		goto N
	}
	S = 1171
	b3 = m.G1
	b4 = m.Env.Py_EnterRecursiveCall(m, b3+14230)
	a = m.M
	if b4 == 0 {
		goto O
	}
	w = h
	x = S
	y = 0
c:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		d = x
		c = y
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		d = x
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = x
	c = y
	goto a
I:
	bW = m.Env.PyObject_GetAttr(m, R, ap)
	a = m.M
	j = bW
	goto J
d:
	if B == 0 {
		d = C
		c = D
		goto a
	}
	w = B
	x = C
	y = D
	goto c
b:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		B = l
		C = n
		D = o
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		B = l
		C = n
		D = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	B = l
	C = n
	D = o
	goto d
i:
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC + 59867
	dc = m.G17
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, bC+68169, b+32)
	a = m.M
	l = aj
	n = ak
	o = 0
	p = f
	goto b
n:
	bB = 0
	l = bB
	n = a4
	o = bB
	p = f
	goto b
o:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto p
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	if ai == 0 {
		B = af
		C = ag
		D = ah
		goto d
	}
	l = af
	n = ag
	o = ah
	p = ai
	goto b
q:
	if aU == 0 {
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = Fn3997(m, cw, cx)
	a = m.M
	if aV != 0 {
		goto P
	}
	d = 1175
	c = I
	goto a
h:
	d = 1171
	c = W
	goto a
K:
	b0 = m.Env.PyObject_GetAttr(m, j, as)
	a = m.M
	h = b0
	goto L
M:
	if 1073741823 < E {
		d = ar
		c = z
		goto a
	}
	aT = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		d = ar
		c = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	W = z
	goto h
r:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto s
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aC + 1
Q:
	aD = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	F = 0
	aE = m.Env.PyObject_VectorcallMethod(m, ca, b+48, int32(-2147483646), F)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto j
	}
	U = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		aH = U
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG
R:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if aE == 0 {
		W = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aE
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if G != 0 {
		goto S
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 59867
	cc = m.G17
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, aJ+68169, b)
	a = m.M
	d = 1172
	c = F
	goto a
N:
	ay = 0
	az = m.Env.PyObject_Call(m, h, av, ay)
	a = m.M
	if az != 0 {
		k = az
		goto r
	}
	w = h
	x = 1171
	y = ay
	goto c
O:
	T = 0
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, h, av, T)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ax != 0 {
		k = ax
		goto r
	}
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 != 0 {
		w = h
		x = S
		y = T
		goto c
	}
	b6 = m.G1
	b7 = m.G24
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.Env.PyErr_SetString(m, b8, b6+53462)
	a = m.M
	w = h
	x = S
	y = T
	goto c
S:
	cf = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[78])))
	cg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aL == 0 {
		goto T
	}
	ch = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, G, aK)
	a = m.M
	t = ch
U:
	if t != 0 {
		goto V
	}
	d = 1172
	c = F
	goto a
T:
	ci = m.Env.PyObject_GetAttr(m, G, aK)
	a = m.M
	t = ci
	goto U
V:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aM = Fn3997(m, cj, t)
	a = m.M
	if aM == 0 {
		V = 0
		af = V
		ag = 1172
		ah = V
		O = t
		ai = V
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aM
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if H == 0 {
		aP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP + 59867
		cl = m.G17
		cm = *(*int32)(unsafe.Add(a, uint32(cl)))
		cn = m.Env.PyErr_Format(m, cm, aP+68169, b+16)
		a = m.M
		d = 1173
		c = 0
		goto a
	}
	co = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[79])))
	cp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aR == 0 {
		goto W
	}
	cq = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, H, aQ)
	a = m.M
	q = cq
X:
	I = 0
	if q != 0 {
		goto Y
	}
	d = 1173
	c = I
	goto a
W:
	cr = m.Env.PyObject_GetAttr(m, H, aQ)
	a = m.M
	q = cr
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	cs = m.G26
	if q == cs {
		goto u
	}
	ct = m.G14
	if q == ct {
		goto u
	}
	cu = m.G5
	if q != cu {
		goto Z
	}
u:
	cv = m.G26
	aU = base.B2i32(q == cv)
	goto q
Z:
	aS = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= aS {
		aU = aS
		goto q
	}
	d = 1174
	c = 0
	goto a
e:
	aY = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[80])))
	Y = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[81])))
	cz = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cy, Y, cz)
	a = m.M
	if A == 0 {
		goto aa
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		f = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ + 1
	f = A
v:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if J != 0 {
		goto ab
	}
	aj = 0
	ak = 1178
	goto i
P:
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
aa:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto w
	}
	cA = m.G20
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, a0, cB)
	a = m.M
	if cC != 0 {
		goto ac
	}
	d = 1176
	c = I
	goto a
w:
	a1 = Fn3814(m, Y)
	a = m.M
	if a1 != 0 {
		f = a1
		goto v
	}
	d = 1176
	c = I
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ab:
	cE = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[82])))
	cF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a3 == 0 {
		goto ad
	}
	cG = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, J, a2)
	a = m.M
	g = cG
ae:
	a4 = 1178
	if g == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cI = m.G33
	if Z != cI {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a5 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
ah:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto x
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[83])))
	i = Fn3998(m, b+76, cV)
	a = m.M
	if i == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if L != 0 {
		goto ai
	}
	aj = i
	ak = 1180
	goto i
ad:
	cH = m.Env.PyObject_GetAttr(m, J, a2)
	a = m.M
	g = cH
	goto ae
af:
	cJ = m.G27
	if Z != cJ {
		goto aj
	}
	cK = m.G27
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+44))
	cM = m.T0[cL].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	K = cM
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	if K != 0 {
		goto ah
	}
	l = g
	n = a4
	o = 0
	p = f
	goto b
aj:
	cN = m.G25
	if Z == cN {
		cO = m.G25
		cP = *(*int32)(unsafe.Add(a, uint32(cO)+44))
		cQ = m.T0[cP].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		K = cQ
		goto z
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[84])))
	cT = m.Env.PyObject_Format(m, g, cS)
	a = m.M
	K = cT
	goto z
ai:
	cX = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[85])))
	cY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if bb == 0 {
		goto ak
	}
	cZ = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, L, ba)
	a = m.M
	ab = cZ
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	if ab != 0 {
		goto am
	}
	l = i
	n = 1180
	o = 0
	p = f
	goto b
ak:
	c0 = m.Env.PyObject_GetAttr(m, L, ba)
	a = m.M
	ab = c0
	goto al
am:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if N == 0 {
		aj = i
		ak = 1181
		goto i
	}
	c2 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[86])))
	c3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bd == 0 {
		goto an
	}
	c4 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, N, bc)
	a = m.M
	r = c4
ao:
	if r != 0 {
		goto ap
	}
	l = i
	n = 1181
	o = 0
	p = f
	goto b
an:
	c5 = m.Env.PyObject_GetAttr(m, N, bc)
	a = m.M
	r = c5
	goto ao
ap:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c7 = m.G32
	if c6 == c7 {
		goto aq
	}
	bi = b + 48 | 4
	s = 0
	u = f
	bj = -2147483648
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	da = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c8
	db = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[87])))
	if v == 0 {
		goto as
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bk + 1
at:
	bl = m.Env.PyObject_Vectorcall(m, u, bi, bj, v)
	a = m.M
	if s == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto A
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto C
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	if bl != 0 {
		am = bl
		goto l
	}
	d = 1176
	c = 0
	goto a
aq:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < be {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = be + 1
au:
	bf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bf {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bf + 1
av:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bi = b + 48
	s = ad
	u = ac
	bj = 1
	goto ar
as:
	by = 1176
	if s == 0 {
		l = i
		n = by
		o = r
		p = u
		goto b
	}
	af = i
	ag = by
	ah = r
	O = s
	ai = u
	goto o
}
func Fn4012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aX, b, aY, r, s, x, t, aZ, a0, g, k, a1, a2, a3, l int32
	var y, f, d, n, z, a4, a5, a6, o, a7, a8, a9, A, B, ba, C int32
	var bb, D, bc, bd, e, E, F, G, H, be, bf, bg, I, J, bh, bi int32
	var bj, K, L, bk, bl, bm, N, O, bn, bo, bp, P, Q, bq, br, bs int32
	var R, S, bt, bu, bv, T, U, bw, bx, by, V, W, bz, bA, bB, X int32
	var Y, bC, bD, bE, Z, aa, bF, bG, bH, ab, ac, bI, bJ, bK, ad, ae int32
	var bL, bM, bN, af, ag, bO, bP, bQ, ah, ai, bR, bS, bT, aj, ak, bU int32
	var bV, bW, al, am, bX, bY, bZ, an, ao, b0, b1, b2, ap, aq, b3, b4 int32
	var b5, ar, as, b6, b7, b8, at, au, b9, ca, cb, av, aw, cc, cd, ce int32
	var ax, ay, cf, cg, ch, az, aA, ci, cj, ck, aB, aC, cl, cm, cn, aD int32
	var aE, co, cp, cq, cr, h, aF, cs, ct, p, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, c, aQ, u, aR, aS, aT, i, aU, cu, v, q, aV int32
	var aW, j int32
	var cv int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a3, a6, a9, bg, bj, bm, bp, bs, bv, by, bB, bE, bH, bK, bN, bQ
	_, _, _, _, _, _, _, _, _, _, _, _ = bT, bW, bZ, b2, b5, b8, cb, ce, ch, ck, cn, cq
	w = 0
	aX = m.G0
	b = aX - 592
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = w
	aY = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cv
	if l3 == w {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+432))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = o + 38454
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = o + 107829
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, o+107209, b+416)
	a = m.M
c:
	aW = m.G1
	Fn3811(m, aW+38323, 1480, aW+1634)
	a = m.M
	j = 0
d:
	m.G0 = b + 592
	return j
h:
	if 1073741823 < v {
		j = q
		goto d
	}
	aV = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		j = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = q
	goto d
b:
	aU = m.G1
	Fn3811(m, aU+38323, i, aU+1634)
	a = m.M
	if f != 0 {
		goto o
	}
	j = 0
	goto d
p:
	ba = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[89])))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	D = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if D == 0 {
		goto q
	}
	bc = m.T0[D].(func(*base.Module, int32, int32) int32)(m, n, C)
	a = m.M
	e = bc
r:
	E = 1481
	if e == 0 {
		i = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
s:
	G = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if G != 0 {
		goto t
	}
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 57508
	be = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, H+68169, b+16)
	a = m.M
	c = 1482
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		i = c
		goto b
	}
	u = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		aS = u
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		i = c
		goto b
	}
	aS = aR
u:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		i = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = c
	goto b
v:
	if g == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if n != 0 {
		goto p
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 59867
	a4 = m.G17
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, z+68169, b)
	a = m.M
	i = 1481
	goto b
f:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = l
	f = l
	goto e
g:
	t = 0
	aZ = m.G1
	a0 = Fn3972(m, l3, l1+l2<<2, b+480, t, b+476, l2, r, aZ+38454, t)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+476))
	if a0 < t {
		goto v
	}
	if l2 != 0 {
		f = g
		goto e
	}
	if g != 0 {
		f = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+464))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = k + 38454
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = k + 107829
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, k+107209, b+448)
	a = m.M
	goto c
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = s
	goto g
q:
	bd = m.Env.PyObject_GetAttr(m, n, C)
	a = m.M
	e = bd
	goto r
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if I == 0 {
		J = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 54012
		bh = m.G17
		bi = *(*int32)(unsafe.Add(a, uint32(bh)))
		bj = m.Env.PyErr_Format(m, bi, J+68169, b+32)
		a = m.M
		c = 1484
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if K == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 74188
		bk = m.G17
		bl = *(*int32)(unsafe.Add(a, uint32(bk)))
		bm = m.Env.PyErr_Format(m, bl, L+68169, b+48)
		a = m.M
		c = 1485
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if N == 0 {
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = O + 23552
		bn = m.G17
		bo = *(*int32)(unsafe.Add(a, uint32(bn)))
		bp = m.Env.PyErr_Format(m, bo, O+68169, b+64)
		a = m.M
		c = 1486
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P == 0 {
		Q = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q + 27150
		bq = m.G17
		br = *(*int32)(unsafe.Add(a, uint32(bq)))
		bs = m.Env.PyErr_Format(m, br, Q+68169, b+80)
		a = m.M
		c = 1487
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if R == 0 {
		S = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = S + 659
		bt = m.G17
		bu = *(*int32)(unsafe.Add(a, uint32(bt)))
		bv = m.Env.PyErr_Format(m, bu, S+68169, b+96)
		a = m.M
		c = 1488
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if T == 0 {
		U = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = U + 48147
		bw = m.G17
		bx = *(*int32)(unsafe.Add(a, uint32(bw)))
		by = m.Env.PyErr_Format(m, bx, U+68169, b+112)
		a = m.M
		c = 1489
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if V == 0 {
		W = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = W + 48138
		bz = m.G17
		bA = *(*int32)(unsafe.Add(a, uint32(bz)))
		bB = m.Env.PyErr_Format(m, bA, W+68169, b+128)
		a = m.M
		c = 1490
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if X == 0 {
		Y = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = Y + 25392
		bC = m.G17
		bD = *(*int32)(unsafe.Add(a, uint32(bC)))
		bE = m.Env.PyErr_Format(m, bD, Y+68169, b+144)
		a = m.M
		c = 1491
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z == 0 {
		aa = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = aa + 77836
		bF = m.G17
		bG = *(*int32)(unsafe.Add(a, uint32(bF)))
		bH = m.Env.PyErr_Format(m, bG, aa+68169, b+160)
		a = m.M
		c = 1492
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ab == 0 {
		ac = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = ac + 27853
		bI = m.G17
		bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
		bK = m.Env.PyErr_Format(m, bJ, ac+68169, b+176)
		a = m.M
		c = 1493
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if ad == 0 {
		ae = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae + 77088
		bL = m.G17
		bM = *(*int32)(unsafe.Add(a, uint32(bL)))
		bN = m.Env.PyErr_Format(m, bM, ae+68169, b+192)
		a = m.M
		c = 1494
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if af == 0 {
		ag = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = ag + 73433
		bO = m.G17
		bP = *(*int32)(unsafe.Add(a, uint32(bO)))
		bQ = m.Env.PyErr_Format(m, bP, ag+68169, b+208)
		a = m.M
		c = 1495
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if ah == 0 {
		ai = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = ai + 73360
		bR = m.G17
		bS = *(*int32)(unsafe.Add(a, uint32(bR)))
		bT = m.Env.PyErr_Format(m, bS, ai+68169, b+224)
		a = m.M
		c = 1496
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if aj == 0 {
		ak = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = ak + 28691
		bU = m.G17
		bV = *(*int32)(unsafe.Add(a, uint32(bU)))
		bW = m.Env.PyErr_Format(m, bV, ak+68169, b+240)
		a = m.M
		c = 1497
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if al == 0 {
		am = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+256)) = am + 12823
		bX = m.G17
		bY = *(*int32)(unsafe.Add(a, uint32(bX)))
		bZ = m.Env.PyErr_Format(m, bY, am+68169, b+256)
		a = m.M
		c = 1498
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if an == 0 {
		ao = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = ao + 17769
		b0 = m.G17
		b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
		b2 = m.Env.PyErr_Format(m, b1, ao+68169, b+272)
		a = m.M
		c = 1499
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if ap == 0 {
		aq = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+288)) = aq + 68414
		b3 = m.G17
		b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
		b5 = m.Env.PyErr_Format(m, b4, aq+68169, b+288)
		a = m.M
		c = 1500
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ar == 0 {
		as = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = as + 81585
		b6 = m.G17
		b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
		b8 = m.Env.PyErr_Format(m, b7, as+68169, b+304)
		a = m.M
		c = 1501
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if at == 0 {
		au = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+320)) = au + 18852
		b9 = m.G17
		ca = *(*int32)(unsafe.Add(a, uint32(b9)))
		cb = m.Env.PyErr_Format(m, ca, au+68169, b+320)
		a = m.M
		c = 1502
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if av == 0 {
		aw = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+336)) = aw + 70667
		cc = m.G17
		cd = *(*int32)(unsafe.Add(a, uint32(cc)))
		ce = m.Env.PyErr_Format(m, cd, aw+68169, b+336)
		a = m.M
		c = 1503
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ax == 0 {
		ay = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+352)) = ay + 81469
		cf = m.G17
		cg = *(*int32)(unsafe.Add(a, uint32(cf)))
		ch = m.Env.PyErr_Format(m, cg, ay+68169, b+352)
		a = m.M
		c = 1504
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if az == 0 {
		aA = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+368)) = aA + 48829
		ci = m.G17
		cj = *(*int32)(unsafe.Add(a, uint32(ci)))
		ck = m.Env.PyErr_Format(m, cj, aA+68169, b+368)
		a = m.M
		c = 1505
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aB == 0 {
		aC = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+384)) = aC + 60015
		cl = m.G17
		cm = *(*int32)(unsafe.Add(a, uint32(cl)))
		cn = m.Env.PyErr_Format(m, cm, aC+68169, b+384)
		a = m.M
		c = 1506
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aD == 0 {
		aE = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+400)) = aE + 17951
		co = m.G17
		cp = *(*int32)(unsafe.Add(a, uint32(co)))
		cq = m.Env.PyErr_Format(m, cp, aE+68169, b+400)
		a = m.M
		c = 1507
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	cr = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[90])))
	if h == 0 {
		goto y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aF + 1
z:
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[91])))
	p = m.Env.PyObject_VectorcallMethod(m, ct, b+480, int32(-2147483645), h)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if p == 0 {
		i = E
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO <= 1073741823 {
		goto A
	}
	j = f
	goto d
y:
	c = 1481
	goto a
A:
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	v = aP
	q = f
	goto h
o:
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	v = cu
	q = 0
	goto h
}
func Fn4620(m *base.Module) int32 {
	a := m.M
	var a1, b, F, a2, G, f, a3, a4, a5, a6, a7, a8, H, u, a9, ba int32
	var I, J, bb, K, L, N, O, bc, P, j, bd, be, bf, bg, Q, R int32
	var bh, S, v, bi, bj, T, d, bk, bl, bm, bn, bo, bp, bq, br, U int32
	var k, bs, bt, bu, bv, V, W, bw, X, p, bx, by, bz, Y, e, bA int32
	var bB, bC, bD, bE, bF, bG, bH, Z, q, bI, bJ, bK, aa, w, bL, bM int32
	var ab, x, bN, bO, ac, ad, bP, ae, y, bQ, bR, af, z, bS, bT, ag int32
	var h, bU, bV, bW, bX, bY, ah, ai, bZ, aj, r, b0, b1, b2, ak, g int32
	var b3, b4, b5, b6, b7, b8, al, c, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, am, l, cj, ck, cl, cm, an, A, cn, ao, s, co, cp, cq int32
	var ap, aq, cr, ar, i, cs, ct, cu, cv, cw, as, at, cx, au, B, cy int32
	var cz, av, aw, cA, ax, ay, cB, az, n, cC, cD, cE, cF, aA, cG, aB int32
	var cH, aC, aD, cI, aE, aF, aG, cJ, aH, aI, cK, aJ, aK, C, cL, cM int32
	var aL, aM, cN, aN, cO, aO, cP, aP, cQ, aQ, cR, aR, aS, cS, aT, D int32
	var cT, cU, aU, E, cV, cW, aV, t, cX, cY, cZ, aW, o, c0, c1, c2 int32
	var c3, aX, c4, aY, c5, aZ, a0 int32
	var c6, c7 int64
	a1 = m.G0
	b = a1 - 48
	m.G0 = b
	F = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[93]))) = G
	if G == 0 {
		goto a
	}
	f = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	H = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100]))) = H
	if H == 0 {
		goto a
	}
	u = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[103]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[105]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	c6 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b))) = c6
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[109]))) = P
	if P == 0 {
		goto a
	}
	j = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	Q = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[116]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[119]))) = T
	if T == 0 {
		goto a
	}
	d = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = br
	U = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121]))) = U
	if U == 0 {
		goto a
	}
	k = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv
	V = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	X = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[126]))) = X
	if X == 0 {
		goto a
	}
	p = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	Y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128]))) = Y
	if Y == 0 {
		goto a
	}
	e = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bH
	Z = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129]))) = Z
	if Z == 0 {
		goto a
	}
	q = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	aa = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131]))) = aa
	if aa == 0 {
		goto a
	}
	w = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[133]))) = ab
	if ab == 0 {
		goto a
	}
	x = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[135]))) = ac
	if ac == 0 {
		goto a
	}
	ad = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bP
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[136]))) = ae
	if ae == 0 {
		goto a
	}
	y = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	af = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[137]))) = af
	if af == 0 {
		goto a
	}
	z = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bT
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140]))) = ag
	if ag == 0 {
		goto a
	}
	h = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bY
	ah = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143]))) = ah
	if ah == 0 {
		goto a
	}
	ai = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[144]))) = aj
	if aj == 0 {
		goto a
	}
	r = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	ak = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146]))) = ak
	if ak == 0 {
		goto a
	}
	g = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b8
	al = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147]))) = al
	if al == 0 {
		goto a
	}
	c = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci
	am = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = am
	if am == 0 {
		goto a
	}
	l = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm
	an = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[160]))) = an
	if an == 0 {
		goto a
	}
	A = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	c7 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b))) = c7
	ao = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[163]))) = ao
	if ao == 0 {
		goto a
	}
	s = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	ap = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[166]))) = ap
	if ap == 0 {
		goto a
	}
	aq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	ar = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[168]))) = ar
	if ar == 0 {
		goto a
	}
	i = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cw
	as = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171]))) = as
	if as == 0 {
		goto a
	}
	at = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	au = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[173]))) = au
	if au == 0 {
		goto a
	}
	B = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[175]))) = av
	if av == 0 {
		goto a
	}
	aw = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cA
	ax = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[177]))) = ax
	if ax == 0 {
		goto a
	}
	ay = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cB
	az = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[178]))) = az
	if az == 0 {
		goto a
	}
	n = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cF
	aA = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[179]))) = aA
	if aA == 0 {
		goto a
	}
	cG = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG
	aB = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	aC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[181]))) = aC
	if aC == 0 {
		goto a
	}
	aD = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[182])))
	aE = m.G5
	aF = m.Env.PySlice_New(m, cI, aE, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[183]))) = aF
	if aF == 0 {
		goto a
	}
	aG = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	aH = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[185]))) = aH
	if aH == 0 {
		goto a
	}
	aI = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[186])))
	aJ = m.G5
	aK = m.Env.PySlice_New(m, cK, aJ, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[187]))) = aK
	if aK == 0 {
		goto a
	}
	C = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cM
	aL = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[188]))) = aL
	if aL == 0 {
		goto a
	}
	aM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cN
	aN = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[189]))) = aN
	if aN == 0 {
		goto a
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	aO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cP
	aP = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[191]))) = aP
	if aP == 0 {
		goto a
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	aQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cR
	aR = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[192]))) = aR
	if aR == 0 {
		goto a
	}
	aS = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cS
	aT = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[194]))) = aT
	if aT == 0 {
		goto a
	}
	D = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	aU = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[196]))) = aU
	if aU == 0 {
		goto a
	}
	E = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	aV = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[197]))) = aV
	if aV == 0 {
		goto a
	}
	t = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cZ
	aW = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[201]))) = aW
	if aW == 0 {
		goto a
	}
	o = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c3
	aX = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[202]))) = aX
	if aX == 0 {
		goto a
	}
	c4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	aY = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	aZ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[204]))) = aZ
	if aZ != 0 {
		a0 = 0
		goto b
	}
a:
	a0 = -1
b:
	m.G0 = b + 48
	return a0
}
func Fn4963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b4, b, b5, Z, aa, aq, b6, b7, r, Q, b8, b9, ca, R, ar int32
	var S, as, cb, ab, cc, G, at, T, cd, ce, cf, au, av, aw, cg, ch int32
	var ci, ax, g, cj, ck, ac, ad, ay, az, aA, aB, A, H, aC, aD, aE int32
	var s, aF, aG, aH, aI, aJ, cl, ae, cm, I, aK, aL, cn, co, cp, aM int32
	var e, cq, aN, cr, aO, cs, ct, h, U, aP, cu, cv, af, ag, aQ, aR int32
	var aS, aT, J, B, aU, aV, aW, d, aX, aY, aZ, a0, C, cw, a1, cx int32
	var a2, cy, cz, c, a3, cA, ah, cB, K, a4, a5, cC, cD, cE, a6, a7 int32
	var a8, a9, L, ba, i, cF, bb, cG, bc, cH, cI, f, bd, be, cJ, bf int32
	var cK, bg, cL, cM, D, V, bh, bi, bj, bk, bl, bm, bn, k, cN, cO int32
	var cP, bo, bp, bq, br, E, bs, bt, bu, cQ, ai, cR, N, bv, bw, cS int32
	var cT, cU, bx, j, cV, cW, aj, ak, by, bz, bA, bB, bC, O, F, bD int32
	var bE, bF, bG, bH, bI, bJ, W, X, bK, bL, al, am, an, ao, t, u int32
	var v, bM, bN, bO, l, n, o, p, bP, bQ, bR, bS, w, x, y, z int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, q, Y, b1, b2, b3, P int32
	var cX int64
	_, _ = ca, cf
	ap = 0
	b4 = m.G0
	b = b4 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	b5 = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cX
	if l3 == ap {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto c
	}
	if Z == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 49125
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 107829
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, T+107209, b)
	a = m.M
c:
	b3 = m.G1
	Fn4659(m, b3+49098, 307, b3+1823)
	a = m.M
	P = 0
e:
	m.G0 = b + 80
	return P
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		P = q
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b1 {
		P = q
		goto e
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b2
	if b2 != 0 {
		P = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	P = q
	goto e
f:
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		goto s
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if w == 0 {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bV {
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bW
	if bW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if x == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	if z == 0 {
		q = y
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		q = y
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b0
	if b0 != 0 {
		q = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = y
	goto d
t:
	w = bQ
	x = bR
	y = 0
	z = bS
	goto f
a:
	bP = m.G1
	Fn4659(m, bP+49098, p, bP+1823)
	a = m.M
	bQ = l
	bR = n
	bS = o
	goto t
u:
	bO = 0
	l = bO
	n = bO
	o = bN
	p = 309
	goto a
v:
	bN = 0
	goto u
b:
	bM = m.G1
	Fn4659(m, bM+49098, v, bM+1823)
	a = m.M
	bQ = t
	bR = u
	bS = 0
	goto t
i:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	t = al
	u = am
	v = ao
	goto b
j:
	cF = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[208])))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bc == 0 {
		goto O
	}
	cH = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, i, bb)
	a = m.M
	f = cH
P:
	if f != 0 {
		goto Q
	}
	W = i
	X = 312
R:
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		t = d
		u = c
		v = X
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		t = d
		u = c
		v = X
		goto b
	}
	al = d
	am = c
	an = W
	ao = X
	goto i
k:
	ba = m.G1
	Fn4659(m, ba+49098, 308, ba+1823)
	a = m.M
	q = 0
	goto d
l:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ck = m.G32
	if cj == ck {
		goto S
	}
	A = 0
	H = g
	aC = b + 68
	aD = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	aE = 0
	s = Fn4655(m, H, aC, aD, aE)
	a = m.M
	if A == aE {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	if s == 0 {
		goto k
	}
	aJ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[206])))
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[209])))
	cm = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cl, ae, cm)
	a = m.M
	if I == 0 {
		goto U
	}
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aK {
		e = I
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aK + 1
	e = I
x:
	cq = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[210])))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aO == 0 {
		goto V
	}
	cs = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	h = cs
W:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto X
	}
	if 1073741823 < U {
		goto y
	}
	aP = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cv = m.G32
	if cu == cv {
		goto Y
	}
	J = h
	B = 0
	aU = b + 68
	aV = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	aW = 0
	d = Fn4655(m, J, aU, aV, aW)
	a = m.M
	if B == aW {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	C = 0
	if d == C {
		bN = C
		goto u
	}
	cw = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[211])))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a2 == 0 {
		goto aa
	}
	cy = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, s, a1)
	a = m.M
	c = cy
ab:
	if c != 0 {
		goto ac
	}
	l = d
	n = 0
	o = C
	p = 310
	goto a
ad:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ae
	}
	cg = m.G20
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aw, ch)
	a = m.M
	if ci == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	ax = Fn4666(m, ab)
	a = m.M
	if ax == 0 {
		goto k
	}
	g = ax
	goto l
af:
	if r == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
o:
	as = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[206])))
	ab = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[207])))
	cc = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ab, cc)
	a = m.M
	if G == 0 {
		goto ad
	}
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		g = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
	g = G
	goto l
q:
	if l2 != 1 {
		goto N
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	S = R
	goto o
r:
	b6 = m.G1
	b7 = Fn4926(m, l3, l1+l2<<2, b+64, b+60, l2, Z, b6+49125)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b7 < 0 {
		goto af
	}
	if l2 != 0 {
		S = r
		goto o
	}
	if r != 0 {
		S = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 49125
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 107829
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, Q+107209, b+32)
	a = m.M
	goto c
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aq {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aq + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto r
S:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
ai:
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	A = ad
	H = ac
	aC = b + 64
	aD = 2
	goto T
U:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ak
	}
	cn = m.G20
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aL, co)
	a = m.M
	if cp == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aM = Fn4666(m, ae)
	a = m.M
	if aM == 0 {
		goto v
	}
	e = aM
	goto x
V:
	ct = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	h = ct
	goto W
X:
	if U <= 1073741823 {
		goto al
	}
	a7 = 0
	t = a7
	u = a7
	v = 309
	goto b
Y:
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
am:
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
an:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	J = af
	B = ag
	aU = b + 64
	aV = 2
	goto Z
aa:
	cz = m.Env.PyObject_GetAttr(m, s, a1)
	a = m.M
	c = cz
	goto ab
ac:
	a3 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[206])))
	ah = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[209])))
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ah, cB)
	a = m.M
	if K == 0 {
		goto ao
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a4 {
		i = K
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a4 + 1
	i = K
	goto j
ao:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto C
	}
	cC = m.G20
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, a5, cD)
	a = m.M
	if cE != 0 {
		goto ap
	}
	l = d
	n = c
	o = C
	p = 312
	goto a
C:
	a6 = Fn4666(m, ah)
	a = m.M
	if a6 != 0 {
		i = a6
		goto j
	}
	l = d
	n = c
	o = C
	p = 312
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
al:
	a8 = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	a9 = 309
	L = 0
	if a8 == L {
		al = L
		am = L
		an = e
		ao = a9
		goto i
	}
	t = L
	u = L
	v = a9
	goto b
O:
	cI = m.Env.PyObject_GetAttr(m, i, bb)
	a = m.M
	f = cI
	goto P
Q:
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
	cJ = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[212])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bg == 0 {
		goto aq
	}
	cL = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, f, bf)
	a = m.M
	D = cL
ar:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if D == 0 {
		goto as
	}
	if 1073741823 < V {
		goto E
	}
	bh = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	if c != D {
		goto at
	}
	bk = 0
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		w = d
		x = c
		y = bl
		z = bk
		goto f
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	w = d
	x = c
	y = bn
	z = bk
	goto f
aq:
	cM = m.Env.PyObject_GetAttr(m, f, bf)
	a = m.M
	D = cM
	goto ar
G:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bu = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[206])))
	ai = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[213])))
	cR = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ai, cR)
	a = m.M
	if N == 0 {
		goto au
	}
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bv {
		j = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bv + 1
	j = N
I:
	cV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cW = m.G32
	if cV == cW {
		goto av
	}
	bC = b + 68
	O = j
	F = 0
	bD = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	bE = 0
	bF = Fn4655(m, O, bC, bD, bE)
	a = m.M
	if F == bE {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto J
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	if bF != 0 {
		w = d
		x = c
		y = bF
		z = E
		goto f
	}
	l = d
	n = c
	o = E
	p = 316
	goto a
as:
	if V <= 1073741823 {
		goto ax
	}
	t = d
	u = c
	v = 312
	goto b
at:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		l = d
		n = c
		o = C
		p = 315
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[214])))
	cP = m.Env.PyObject_GetOptionalAttr(m, d, cO, b+64)
	a = m.M
	if cP != 0 {
		goto ay
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bo + 1
az:
	E = k
	goto G
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bp != 0 {
		E = bp
		goto G
	}
	W = k
	X = 315
	goto R
ax:
	bq = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	br = 312
	if bq != 0 {
		t = d
		u = c
		v = br
		goto b
	}
	al = d
	am = c
	an = f
	ao = br
	goto i
au:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto K
	}
	cS = m.G20
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bw, cT)
	a = m.M
	if cU != 0 {
		goto aA
	}
	l = d
	n = c
	o = E
	p = 316
	goto a
K:
	bx = Fn4666(m, ai)
	a = m.M
	if bx != 0 {
		j = bx
		goto I
	}
	l = d
	n = c
	o = E
	p = 316
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
av:
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	by = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < by {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = by + 1
aB:
	bz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bz {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bz + 1
aC:
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	bC = b + 64
	O = aj
	F = ak
	bD = 3
	goto aw
}
func Fn6787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, b, as, b7, O, at, aa, au, ab, av, ac, b8, b9, ad, aw, ae int32
	var ax, P, ca, cb, cc, af, cd, ce, ay, ag, ah, az, cf, aA, aB, ai int32
	var r, s, cg, ch, ci, cj, aC, j, ck, cl, cm, aD, aE, cn, aF, aG int32
	var Q, aj, co, cp, cq, aH, aI, cr, cs, g, aJ, aK, aL, ct, cu, c int32
	var aM, ak, aN, aO, aP, aQ, cv, cw, aR, aS, R, aT, cx, aU, al, aV int32
	var aW, u, cy, cz, cA, cB, aX, aY, aZ, cC, cD, cE, S, a0, am, a1 int32
	var a2, a3, an, v, w, a4, a5, d, a6, a7, a8, cF, ao, k, x, a9 int32
	var cG, cH, ba, bb, bc, bd, be, e, f, bf, cI, ap, cJ, y, bg, bh int32
	var cK, cL, cM, bi, h, cN, bj, cO, bk, cP, cQ, l, z, A, B, C int32
	var bl, bm, bn, bo, bp, bq, br, bs, cR, cS, cT, T, bt, bu, aq, bv int32
	var bw, bx, U, by, bz, bA, bB, bC, bD, bE, bF, cU, bG, bH, cV, cW int32
	var cX, bI, D, E, F, G, H, bJ, bK, bL, bM, bN, bO, bP, bQ, n int32
	var t, o, bR, ar, I, J, K, bS, bT, p, q, bU, bV, bW, i, V int32
	var bX, bY, W, bZ, b0, L, X, cY, cZ, c0, Y, b1, b2, Z, b3, b4 int32
	var b5, N int32
	var c1 int64
	_, _, _, _, _ = cc, cB, cE, cX, c0
	b6 = m.G0
	b = b6 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	as = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b7
	c1 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c1
	if l3 == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto c
	}
	if O == 0 {
		goto o
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto p
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 27520
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 29282
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, P+107209, b+48)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b3 {
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b4
	if b4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	b5 = m.G1
	Fn6255(m, b5+27414, 932, b5+2714)
	a = m.M
	N = 0
e:
	m.G0 = b + 128
	return N
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X + 27520
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X + 29282
	cY = m.G16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, X+107209, b+80)
	a = m.M
	goto c
P:
	L = r + 2
	goto a
Q:
	L = r + 3
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto R
	}
	ck = m.G1
	cl = m.G6
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	m.Env.PyErr_SetString(m, cm, ck+53309)
	a = m.M
q:
	bW = m.G1
	Fn6255(m, bW+27414, 933, bW+2714)
	a = m.M
	i = 0
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		N = i
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		N = i
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		N = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	N = i
	goto e
r:
	ay = (2 - l2) & 3
	if ay == 0 {
		ai = l2
		goto S
	}
	ag = l2
	ah = b + 104 + l2<<2
	az = ay
T:
	cf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cf == 0 {
		L = ag
		goto a
	}
	aA = ag + 1
	aB = az + -1
	if aB != 0 {
		ag = aA
		ah = ah + 4
		az = aB
		goto T
	}
	ai = aA
S:
	if uint32(l2+1) < 3 {
		goto f
	}
	r = ai
	s = b + 104 + ai<<2
U:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if cg == 0 {
		L = r
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if ch != 0 {
		goto V
	}
	L = r + 1
	goto a
M:
	af = 0
	cd = m.G1
	ce = Fn6687(m, l3, at, b+112, af, b+104, l2, O, cd+27520, af)
	a = m.M
	if ce < af {
		goto c
	}
	goto r
o:
	if l2 != 2 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aw + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	goto f
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = 0
	b8 = m.G1
	b9 = Fn6687(m, l3, at, b+112, ac, b+104, l2, O, b8+27520, ac)
	a = m.M
	if b9 < ac {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	goto p
V:
	ci = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ci == 0 {
		goto P
	}
	cj = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cj == 0 {
		goto Q
	}
	aC = r + 4
	if aC != 2 {
		r = aC
		s = s + 16
		goto U
	}
	goto f
R:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aE + 1
aa:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	aF = b + 116
	aG = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[217])))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	co = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[218])))
	if aj != co {
		goto ab
	}
	aH = 24
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(Q+aH)))
	if aI == 0 {
		goto s
	}
	cr = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, aF, -2147483646, 0)
	a = m.M
	g = cr
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if g == 0 {
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aL + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	c = m.Env.PyObject_VectorcallMethod(m, cu, b+112, int32(-2147483646), int32(0))
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto k
	}
	ak = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		aO = ak
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN
af:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if c == 0 {
		goto q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = m.G13
	if aQ == cv {
		goto ag
	}
	cw = m.G11
	if aQ != cw {
		goto ah
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aR != 2 {
		u = aR
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aT {
		aU = aS
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aT + 1
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = cx
ai:
	al = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(al)))
	if aV <= 1073741823 {
		a2 = aV
		a3 = R
		an = al
		goto v
	}
	v = R
	w = al
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		e = v
		f = w
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 == 0 {
		bc = v
		bd = c
		be = w
		goto x
	}
	e = v
	f = w
h:
	bf = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[220])))
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[221])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cI, ap, cJ)
	a = m.M
	if y == 0 {
		goto aj
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		h = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bg + 1
	h = y
y:
	cN = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[222])))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bk == 0 {
		goto ak
	}
	cP = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, h, bj)
	a = m.M
	l = cP
al:
	if l != 0 {
		goto am
	}
	z = e
	A = 934
	B = h
	C = f
z:
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bl {
		n = z
		t = A
		o = C
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bm
	if bm == 0 {
		bN = z
		bO = A
		bP = B
		bQ = C
		goto A
	}
	n = z
	t = A
	o = C
b:
	bR = m.G1
	Fn6255(m, bR+27414, t, bR+2714)
	a = m.M
	ar = 0
	if n == ar {
		p = ar
		q = o
		goto l
	}
	I = n
	J = ar
	K = o
B:
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		p = J
		q = K
		goto l
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		p = J
		q = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	p = J
	q = K
l:
	if q == 0 {
		i = p
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bU {
		i = p
		goto g
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	if bV != 0 {
		i = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = p
	goto g
s:
	cs = m.Env.PyObject_VectorcallDict(m, Q, aF, int32(-2147483646), int32(0))
	a = m.M
	g = cs
	goto ad
ab:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+85)))
	if cp&8 == 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	aH = cq
	goto ac
A:
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	n = bN
	t = bO
	o = bQ
	goto b
C:
	if D == 0 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if G == 0 {
		n = E
		t = F
		o = H
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bL {
		n = E
		t = F
		o = H
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bM
	if bM != 0 {
		n = E
		t = F
		o = H
		goto b
	}
	bN = E
	bO = F
	bP = G
	bQ = H
	goto A
D:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cU = Fn6738(m)
	a = m.M
	if cU != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
	bG = m.G1
	if k != 0 {
		goto ao
	}
	bH = 29282
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bG + bH
	cV = m.G34
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, bG+56032, b+32)
	a = m.M
an:
	bI = 0
	D = k
	E = bI
	F = 933
	G = 0
	H = bI
	goto C
F:
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bB {
		goto G
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bC
	if bC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	D = bw
	E = bz
	F = bx
	G = by
	H = bA
	goto C
n:
	bv = m.G1
	Fn6255(m, bv+27414, aq, bv+2714)
	a = m.M
	I = e
	J = 0
	K = f
	goto B
H:
	aq = 934
	goto n
am:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	bp = 0
	bq = Fn6788(m, e, l)
	a = m.M
	if bp <= bq {
		goto aq
	}
	bw = 0
	bx = 934
	U = l
	by = bp
	bz = e
	bA = f
	goto F
x:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	e = bc
	f = be
	goto h
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(cF)+112))
	k = m.T0[ao].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if k != 0 {
		goto as
	}
	bD = 0
	goto D
K:
	a6 = 0
	z = a6
	A = 933
	B = c
	C = a6
	goto z
ah:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d != 0 {
		goto ar
	}
	goto K
v:
	*(*int32)(unsafe.Add(a, uint32(an))) = a2 + 1
	v = a3
	w = an
	goto w
at:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a0 + 1
au:
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741824 <= a1 {
		v = S
		w = am
		goto w
	}
	a2 = a1
	a3 = S
	an = am
	goto v
u:
	if u < 3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cy = m.G1
	cz = m.G34
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, cy+107293, b)
	a = m.M
	goto K
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aW == 2 {
		goto at
	}
	u = aW
	goto u
av:
	aX = 0
	if u < aX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	aY = m.G1
	if u == 1 {
		goto ax
	}
	aZ = 29282
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY + aZ
	cC = m.G34
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, aY+56032, b+16)
	a = m.M
aw:
	z = aX
	A = 933
	B = c
	C = 0
	goto z
ax:
	aZ = 107829
	goto ay
as:
	x = m.T0[ao].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if x == 0 {
		bD = 1
		goto D
	}
	a9 = 0
	cG = m.T0[ao].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cH = Fn6741(m, cG, 2)
	a = m.M
	if !(a9 <= cH) {
		bw = k
		bx = 933
		U = x
		by = d
		bz = a9
		bA = 0
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		e = k
		f = x
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		e = k
		f = x
		goto h
	}
	bc = k
	bd = d
	be = x
	goto x
aj:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto az
	}
	cK = m.G20
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, bh, cL)
	a = m.M
	if cM == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bi = Fn6258(m, ap)
	a = m.M
	if bi == 0 {
		goto H
	}
	h = bi
	goto y
ak:
	cQ = m.Env.PyObject_GetAttr(m, h, bj)
	a = m.M
	l = cQ
	goto al
aq:
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	if bq == 0 {
		goto aA
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[223])))
	cT = m.Env.PyObject_SetItem(m, f, cS, aD)
	a = m.M
	if !(0 <= cT) {
		aq = 935
		goto n
	}
aA:
	T = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if T == 0 {
		aq = 936
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bt + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = e
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bu + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = f
	I = e
	J = T
	K = f
	goto B
ao:
	bH = 107829
	goto ap
}
func Fn6836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bA, b, ag, C, ah, L, ai, N, aj, O, ak, P, bB, bC, Q int32
	var al, R, am, S, an, D, bD, bE, bF, T, bG, bH, ao, ap, U, V int32
	var bI, W, X, n, o, bJ, bK, bL, bM, aq, p, ar, bN, bO, as, bP int32
	var bQ, f, at, au, av, bR, s, bS, bT, bU, Y, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, aw, ax, ay, az, aA, c, aB, aC, b3, b4, b5, b6, aD int32
	var aE, k, aF, aG, b7, Z, b8, t, aH, aI, b9, ca, cb, aJ, i, cc int32
	var cd, aa, ab, aK, aL, aM, aN, aO, q, u, aP, aQ, d, aR, aS, aT int32
	var aU, ce, cf, cg, ch, aV, aW, l, aX, aY, ci, ac, cj, v, aZ, a0 int32
	var ck, cl, cm, a1, j, cn, co, ad, ae, a2, a3, a4, a5, a6, r, w int32
	var a7, a8, h, a9, ba, bb, bc, cp, cq, cr, cs, bd, x, y, be, bf int32
	var bg, bh, g, bi, bj, bk, bl, ct, cu, z, bm, e, E, bn, bo, F int32
	var bp, bq, G, br, bs, A, H, cv, cw, cx, I, bt, bu, J, bv, bw int32
	var K, bx, by, bz, B int32
	var cy, cz int64
	_, _ = bF, cx
	af = 0
	bA = m.G0
	b = bA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ag = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	if l3 == af {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto q
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 58243
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29282
	bD = m.G16
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, D+107209, b)
	a = m.M
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	bz = m.G1
	Fn6255(m, bz+58227, 1738, bz+2714)
	a = m.M
	B = 0
f:
	m.G0 = b + 96
	return B
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bt {
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	if bu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 58243
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 29282
	cv = m.G16
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, H+107209, b+32)
	a = m.M
	goto d
P:
	A = o + 2
	goto c
Q:
	A = o + 3
	goto c
R:
	A = l2 + V
	goto c
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
S:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	as = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	f = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	av = 1741
	if f == 0 {
		g = av
		goto a
	}
	bR = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[228])))
	bS = m.G5
	if s != bS {
		goto T
	}
	bT = m.G5
	bU = m.G26
	if f != bT {
		goto h
	}
	c = bU
i:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	b3 = m.G26
	if c == b3 {
		goto v
	}
	b4 = m.G14
	if c == b4 {
		goto v
	}
	b5 = m.G5
	if c != b5 {
		goto U
	}
v:
	b6 = m.G26
	aE = base.B2i32(c == b6)
V:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE == 0 {
		goto W
	}
	if 1073741823 < k {
		goto w
	}
	aF = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aG = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[220])))
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[229])))
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b7, Z, b8)
	a = m.M
	if t == 0 {
		goto X
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		i = t
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aH + 1
	i = t
x:
	cc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cd = m.G32
	if cc == cd {
		goto Y
	}
	aO = b + 68
	q = 0
	u = i
	aP = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	aQ = 0
	d = Fn6235(m, u, aO, aP, aQ)
	a = m.M
	if q == aQ {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if d != 0 {
		goto aa
	}
	g = 1742
a:
	bi = m.G1
	Fn6255(m, bi+58227, g, bi+2714)
	a = m.M
	e = 0
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		B = e
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		B = e
		goto f
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		B = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	B = e
	goto f
z:
	ao = 3
	ap = l2 & ao
	if ap == ao {
		X = l2
		goto ab
	}
	U = b + 80 + l2<<2
	V = 0
ac:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if bI == 0 {
		goto R
	}
	W = V + 1
	if ap^W != 3 {
		U = U + 4
		V = W
		goto ac
	}
	X = l2 + W
ab:
	if uint32(l2) < 3 {
		goto g
	}
	n = b + 80 + X<<2
	o = X
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if bJ == 0 {
		A = o
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bK != 0 {
		goto ae
	}
	A = o + 1
	goto c
M:
	T = 0
	bG = m.G1
	bH = Fn6687(m, l3, ah, b+64, T, b+80, l2, C, bG+58243, T)
	a = m.M
	if bH < T {
		goto d
	}
	goto z
q:
	if l2 != 3 {
		goto O
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto g
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = 0
	bB = m.G1
	bC = Fn6687(m, l3, ah, b+64, P, b+80, l2, C, bB+58243, P)
	a = m.M
	if bC < P {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto z
s:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	goto r
N:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto s
ae:
	bL = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bL == 0 {
		goto P
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bM == 0 {
		goto Q
	}
	aq = o + 4
	if aq != 3 {
		n = n + 16
		o = aq
		goto ad
	}
	goto g
A:
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	ct = m.G26
	cu = m.G14
	if bj != 0 {
		goto al
	}
	z = ct
am:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		e = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bm + 1
	e = z
	goto b
C:
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	g = bh
	goto a
h:
	ax = m.Env.PyObject_RichCompare(m, f, s, int32(2))
	a = m.M
	if ax != 0 {
		c = ax
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		g = av
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	aA = 1741
	if az == 0 {
		bg = f
		bh = aA
		goto C
	}
	g = aA
	goto a
T:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G25
	if Y == bV {
		goto h
	}
	bW = m.G27
	if Y != bW {
		goto an
	}
	bX = m.G26
	if f == s {
		c = bX
		goto i
	}
	goto h
an:
	bY = m.G33
	if Y != bY {
		goto h
	}
	bZ = m.G26
	if f == s {
		c = bZ
		goto i
	}
	b0 = m.G14
	b1 = m.G26
	b2 = m.Env.PyUnicode_Equal(m, f, s)
	a = m.M
	if b2 != 0 {
		goto ao
	}
	aw = b0
ap:
	c = aw
	goto i
ao:
	aw = b1
	goto ap
o:
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		g = y
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		g = y
		goto a
	}
	bg = x
	bh = y
	goto C
U:
	aD = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aD {
		aE = aD
		goto V
	}
	x = c
	y = 1741
	goto o
W:
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		e = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto b
X:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto D
	}
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aI, ca)
	a = m.M
	if cb != 0 {
		goto aq
	}
	g = 1742
	goto a
D:
	aJ = Fn6258(m, Z)
	a = m.M
	if aJ != 0 {
		i = aJ
		goto x
	}
	g = 1742
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
Y:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK + 1
ar:
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aL + 1
as:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto E
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	aO = b + 64
	q = ab
	u = aa
	aP = 2
	goto Z
aa:
	ce = m.G26
	if d == ce {
		goto F
	}
	cf = m.G14
	if d == cf {
		goto F
	}
	cg = m.G5
	if d != cg {
		goto at
	}
F:
	ch = m.G26
	aW = base.B2i32(d == ch)
au:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW == 0 {
		goto av
	}
	if 1073741823 < l {
		goto G
	}
	aX = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	aY = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[220])))
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[229])))
	cj = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ci, ac, cj)
	a = m.M
	if v == 0 {
		goto aw
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		j = v
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
	j = v
H:
	cn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = m.G32
	if cn == co {
		goto ax
	}
	a6 = b + 68
	r = 0
	w = j
	a7 = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	a8 = 0
	h = Fn6235(m, w, a6, a7, a8)
	a = m.M
	if r == a8 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		goto I
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bc
	if bc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if h != 0 {
		goto az
	}
	g = 1743
	goto a
at:
	aV = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aV {
		aW = aV
		goto au
	}
	x = d
	y = 1742
	goto o
av:
	if l <= 1073741823 {
		goto aA
	}
	e = d
	goto b
aw:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto J
	}
	ck = m.G20
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, a0, cl)
	a = m.M
	if cm != 0 {
		goto aB
	}
	g = 1743
	goto a
J:
	a1 = Fn6258(m, ac)
	a = m.M
	if a1 != 0 {
		j = a1
		goto H
	}
	g = 1743
	goto a
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aA:
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	if l == 1073741823 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = d
	goto b
ax:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a2 + 1
aC:
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3 + 1
aD:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto K
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	a6 = b + 64
	r = ae
	w = ad
	a7 = 2
	goto ay
az:
	cp = m.G26
	if h == cp {
		goto L
	}
	cq = m.G14
	if h == cq {
		goto L
	}
	cr = m.G5
	if h != cr {
		goto aE
	}
L:
	cs = m.G26
	bj = base.B2i32(h == cs)
	goto A
aE:
	bd = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bd {
		bj = bd
		goto A
	}
	x = h
	y = 1743
	goto o
al:
	z = cu
	goto am
}
func Fn8817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, c, X, bO, e, Y, k, Z, aa, bP, K, bQ, x, ab, F, bR int32
	var bS, bT, ac, ad, bU, bV, bW, ae, i, bX, bY, L, N, af, ag, ah int32
	var ai, aj, y, p, ak, d, al, am, an, ao, O, ap, aq, bZ, b0, b1 int32
	var b2, ar, b3, P, as, at, au, b4, b5, av, aw, ax, ay, b6, Q, b7 int32
	var z, az, aA, b8, b9, ca, aB, j, cb, cc, R, S, aC, aD, aE, aF int32
	var aG, A, q, aH, b, aI, aJ, aK, aL, aM, aN, aO, cd, ce, cf, cg int32
	var aP, aQ, aR, aS, aT, aU, ch, ci, aV, cj, ck, cl, r, aW, aX, aY int32
	var cm, aZ, cn, co, a0, cp, cq, cr, s, a1, a2, cs, a3, ct, cu, a4 int32
	var a5, a6, cv, a7, G, cw, cx, cy, a8, h, cz, a9, T, cA, ba, cB int32
	var cC, n, bb, bc, cD, H, cE, cF, cG, bd, l, be, bf, bg, cH, cI int32
	var bh, cJ, cK, bi, bj, bk, bl, bm, B, bn, bo, bp, bq, cL, cM, C int32
	var br, bs, bt, bu, bv, bw, bx, t, u, v, by, bz, bA, bB, bC, bD int32
	var o, I, bE, bF, U, V, W, f, g, bG, D, E, bH, bI, w, bJ int32
	var bK, bL, bM, J int32
	_ = bT
	bN = m.G0
	c = bN - 48
	m.G0 = c
	if l3 == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto m
	}
	if X == 0 {
		goto l
	}
	bO = m.G1
	Fn8779(m, bO+88073, l3)
	a = m.M
m:
	ac = m.G1
	Fn8638(m, ac+88054, 599, ac+1614)
	a = m.M
	J = 0
c:
	m.G0 = c + 48
	return J
b:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto n
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		J = w
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		J = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	J = w
	goto c
d:
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bH {
		w = E
		goto b
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bI
	if bI != 0 {
		w = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = E
	goto b
a:
	bG = m.G1
	Fn8638(m, bG+88054, g, bG+1614)
	a = m.M
	D = f
	E = 0
	goto d
e:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = V
	g = W
	goto a
o:
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if bE <= 1073741823 {
		goto M
	}
	f = o
	g = I
	goto a
f:
	f = d
	g = 605
	goto a
p:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto q
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	if aR == 0 {
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = m.G9
	ci = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[232])))
	if aU == ch {
		goto N
	}
	cj = m.G10
	if aU != cj {
		goto O
	}
N:
	ck = Fn8799(m, b, aV)
	a = m.M
	r = ck
P:
	aW = 608
	if r == 0 {
		f = b
		g = aW
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	cm = m.G5
	if r == cm {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cn = m.G9
	co = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[233])))
	if aZ == cn {
		goto R
	}
	cp = m.G10
	if aZ != cp {
		goto S
	}
R:
	cq = Fn8799(m, b, a0)
	a = m.M
	s = cq
T:
	if s == 0 {
		f = b
		g = aW
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	cs = m.G5
	if s != cs {
		goto r
	}
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	a4 = m.Env.PyObject_VectorcallMethod(m, cu, c+32, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto u
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if a4 != 0 {
		D = b
		E = a4
		goto d
	}
	f = b
	g = 609
	goto a
g:
	aQ = m.G1
	Fn8638(m, aQ+88054, 602, aQ+1614)
	a = m.M
	w = 0
	goto b
h:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = m.G32
	if bX == bY {
		goto V
	}
	aj = c + 36
	y = i
	p = 0
	ak = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	d = Fn8624(m, y, aj, ak)
	a = m.M
	if p == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if d == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		aq = O
		goto X
	}
	ap = O + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = ap
X:
	bZ = m.G26
	if d == bZ {
		goto w
	}
	b0 = m.G14
	if d == b0 {
		goto w
	}
	b1 = m.G5
	if d != b1 {
		goto Y
	}
w:
	b2 = m.G26
	P = aq
	as = base.B2i32(d != b2)
Z:
	if 1073741823 < P {
		goto x
	}
	at = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if as != 0 {
		goto aa
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	av = m.Env.PyObject_VectorcallMethod(m, b5, c+32, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if av == 0 {
		goto ac
	}
	D = d
	E = av
	goto d
ad:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto ae
	}
	bU = m.G20
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, ad, bV)
	a = m.M
	if bW == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	ae = Fn8634(m, K)
	a = m.M
	if ae == 0 {
		goto g
	}
	i = ae
	goto h
l:
	if l2 != 2 {
		goto af
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
ag:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
ah:
	aa = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[230])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[231])))
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bP, K, bQ)
	a = m.M
	if x == 0 {
		goto ad
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ab {
		i = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ab + 1
	i = x
	goto h
af:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 88073
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F + 29282
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, F+107209, c)
	a = m.M
	goto m
V:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
ai:
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
aj:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto z
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aj = c + 32
	y = L
	p = N
	ak = 2
	goto W
Y:
	ar = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if !(0 <= ar) {
		o = d
		I = 602
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	P = b3
	as = base.B2i32(ar == 0)
	goto Z
aa:
	ay = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[230])))
	Q = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[236])))
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b6, Q, b7)
	a = m.M
	if z == 0 {
		goto ak
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		j = z
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
	j = z
A:
	cb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cc = m.G32
	if cb == cc {
		goto al
	}
	aG = c + 36
	A = j
	q = 0
	aH = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	b = Fn8624(m, A, aG, aH)
	a = m.M
	if q == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	if b == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 1
an:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	cd = m.G26
	if b == cd {
		goto D
	}
	ce = m.G14
	if b == ce {
		goto D
	}
	cf = m.G5
	if b != cf {
		goto ao
	}
D:
	cg = m.G26
	aR = base.B2i32(b == cg)
	goto p
ac:
	f = d
	g = 603
	goto a
ak:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ap
	}
	b8 = m.G20
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aA, b9)
	a = m.M
	if ca == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aB = Fn8634(m, Q)
	a = m.M
	if aB == 0 {
		goto f
	}
	j = aB
	goto A
al:
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
aq:
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
ar:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto E
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	aG = c + 32
	A = R
	q = S
	aH = 2
	goto am
ao:
	aP = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= aP {
		aR = aP
		goto p
	}
	o = b
	I = 605
	goto o
r:
	cv = m.G1
	a7 = 612
	G = m.Env.PyObject_Repr(m, k)
	a = m.M
	if G == 0 {
		f = b
		g = a7
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[237])))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cy = m.G33
	if cx == cy {
		h = G
		goto as
	}
	a8 = Fn8775(m, G, cw)
	a = m.M
	if a8 == 0 {
		f = b
		g = a7
		goto a
	}
	h = a8
as:
	cz = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[238])))
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if ba == 0 {
		goto at
	}
	cB = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, T, a9)
	a = m.M
	n = cB
au:
	bb = 613
	bc = 0
	if n != 0 {
		goto av
	}
	t = 0
	u = bb
	v = bc
F:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if v == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if t == 0 {
		f = b
		g = u
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		f = b
		g = u
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD == 0 {
		U = t
		V = b
		W = u
		goto e
	}
	f = b
	g = u
	goto a
O:
	cl = m.Env.PyObject_GetItem(m, b, aV)
	a = m.M
	r = cl
	goto P
S:
	cr = m.Env.PyObject_GetItem(m, b, a0)
	a = m.M
	s = cr
	goto T
at:
	cC = m.Env.PyObject_GetAttr(m, T, a9)
	a = m.M
	n = cC
	goto au
av:
	cD = m.G1
	H = m.Env.PyObject_Repr(m, n)
	a = m.M
	if H == 0 {
		goto H
	}
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[237])))
	cF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cG = m.G33
	if cF == cG {
		l = H
		goto aw
	}
	bd = Fn8775(m, H, cE)
	a = m.M
	if bd == 0 {
		goto H
	}
	l = bd
aw:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto I
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bg = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bj = 25
	bk = 31
	bl = 2
	bm = 7
	B = Fn8776(m, c+32, 4, cJ+cK+45, bi<<(uint(bj)%32)>>(uint(bk)%32)+int32(uint32(bi)>>(uint(bl)%32))&bm|(bh<<(uint(bj)%32)>>(uint(bk)%32)+int32(uint32(bh)>>(uint(bl)%32))&bm))
	a = m.M
	if B != 0 {
		goto ax
	}
	t = l
	u = 612
	v = bc
	goto F
H:
	t = 0
	u = bb
	v = n
	goto F
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	cL = m.G34
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	C = Fn8624(m, cM, c+28, -2147483647)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	bt = 611
	if C == 0 {
		f = b
		g = bt
		goto a
	}
	bu = 0
	Fn8670(m, C, bu, bu)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		f = b
		g = bt
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	bx = 611
	if bw == 0 {
		U = C
		V = b
		W = bx
		goto e
	}
	f = b
	g = bx
	goto a
M:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bF
	if bF != 0 {
		f = o
		g = I
		goto a
	}
	U = o
	V = o
	W = I
	goto e
}
func Fn9444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ca, b, au, cb, C, av, R, aw, S, ax, cc, cd, T, ay, U, az int32
	var D, ce, cf, cg, ch, ci, aA, V, W, aB, cj, aC, aD, X, t, u int32
	var ck, cl, cm, cn, aE, co, aF, aG, aH, cp, Y, cq, x, aI, aJ, cr int32
	var cs, ct, aK, v, cu, Z, q, cv, aL, aa, aM, ab, aN, cw, ac, j int32
	var k, aO, cx, ad, cy, y, aP, aQ, cz, cA, cB, aR, g, cC, aS, cD int32
	var aT, cE, cF, l, E, aU, cG, cH, ae, af, aV, aW, aX, aY, p, h int32
	var aZ, a0, cI, r, a1, F, a2, a3, a4, a5, a6, a7, a8, a9, ag, ba int32
	var bb, bc, bd, be, bf, bg, bh, cJ, c, cK, s, cL, e, cM, cN, cO int32
	var z, ah, ai, bi, bj, aj, ak, bk, al, cP, am, bl, cQ, bm, an, bn int32
	var ao, ap, bo, bp, aq, bq, cR, d, G, cS, cT, br, H, bs, bt, bu int32
	var ar, bv, bw, I, bx, by, bz, bA, bB, bC, bD, bE, bF, as, w, bG int32
	var J, bH, bI, bJ, bK, bL, bM, i, cU, bN, cV, bO, cW, cX, f, K int32
	var bP, bQ, cY, cZ, bR, bS, at, bT, bU, bV, bW, bX, bY, bZ, n, b0 int32
	var o, L, b1, b2, N, b3, b4, A, O, c0, c1, c2, P, b5, b6, Q int32
	var b7, b8, b9, B int32
	var c3 int64
	_, _ = cg, c2
	ca = m.G0
	b = ca - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	au = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	c3 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c3
	if l3 == 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto f
	}
	if C == 0 {
		goto u
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto v
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 15622
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29282
	ce = m.G16
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, D+107209, b)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b7 {
		goto j
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8
	if b8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	b9 = m.G1
	Fn9258(m, b9+15617, 214, b9+3054)
	a = m.M
	B = 0
h:
	m.G0 = b + 80
	return B
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b5 {
		goto g
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b6
	if b6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 15622
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 29282
	c0 = m.G16
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, O+107209, b+32)
	a = m.M
	goto f
O:
	A = t + 2
	goto d
P:
	A = t + 3
	goto d
i:
	co = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if co != aG {
		goto Q
	}
	aH = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[243])))
	Y = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[244])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cp, Y, cq)
	a = m.M
	if x == 0 {
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		i = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI + 1
	i = x
w:
	cU = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[245])))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if bO == 0 {
		goto S
	}
	cW = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, i, bN)
	a = m.M
	f = cW
T:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == 0 {
		goto U
	}
	if 1073741823 < K {
		goto x
	}
	bP = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bR = m.Env.PyObject_VectorcallMethod(m, cZ, b+64, int32(-2147483646), int32(0))
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto k
	}
	at = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		bU = at
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT
W:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if bR != 0 {
		o = bR
		goto e
	}
	n = 217
c:
	b0 = m.G1
	Fn9258(m, b0+15617, n, b0+3054)
	a = m.M
	o = 0
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		B = o
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		B = o
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		B = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	B = o
	goto h
y:
	aA = (2 - l2) & 3
	if aA == 0 {
		X = l2
		goto X
	}
	V = l2
	W = b + 56 + l2<<2
	aB = aA
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if cj == 0 {
		A = V
		goto d
	}
	aC = V + 1
	aD = aB + -1
	if aD != 0 {
		V = aC
		W = W + 4
		aB = aD
		goto Y
	}
	X = aC
X:
	if uint32(l2+1) < 3 {
		goto i
	}
	t = X
	u = b + 56 + X<<2
Z:
	ck = *(*int32)(unsafe.Add(a, uint32(u)))
	if ck == 0 {
		A = t
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cl != 0 {
		goto aa
	}
	A = t + 1
	goto d
L:
	ch = m.G1
	ci = Fn9409(m, l3, av, b+64, b+56, l2, C, ch+15622)
	a = m.M
	if ci < 0 {
		goto f
	}
	goto y
u:
	if l2 != 2 {
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto i
v:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	cc = m.G1
	cd = Fn9409(m, l3, av, b+64, b+56, l2, C, cc+15622)
	a = m.M
	if cd < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto y
M:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto v
aa:
	cm = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cm == 0 {
		goto O
	}
	cn = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cn == 0 {
		goto P
	}
	aE = t + 4
	if aE != 2 {
		t = aE
		u = u + 16
		goto Z
	}
	goto i
z:
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	n = bY
	goto c
Q:
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(v)+92))
	Z = cu
af:
	q = *(*int32)(unsafe.Add(a, uint32(Z)))
	if q == 0 {
		goto ag
	}
	cv = m.G5
	if q != cv {
		goto ah
	}
ag:
	aL = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aL != 0 {
		Z = aL
		goto af
	}
	aa = 0
	ac = aa
	j = aa
	k = aa
ai:
	aO = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[243])))
	ad = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[244])))
	cy = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cx, ad, cy)
	a = m.M
	if y == 0 {
		goto aj
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		g = y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP + 1
	g = y
A:
	cC = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[247])))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aT == 0 {
		goto ak
	}
	cE = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, g, aS)
	a = m.M
	l = cE
al:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto am
	}
	if 1073741823 < E {
		goto B
	}
	aU = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cH = m.G32
	if cG == cH {
		goto an
	}
	p = l
	h = 0
	aZ = b + 68
	a0 = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	cI = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[248])))
	if r == 0 {
		goto ap
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a1 + 1
aq:
	F = m.Env.PyObject_Vectorcall(m, p, aZ, a0, r)
	a = m.M
	if h == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if F == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	ag = m.G26
	ba = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= ba {
		w = ag
		goto F
	}
	bF = ba
	as = ag
ar:
	*(*int32)(unsafe.Add(a, uint32(as))) = bF + 1
	w = as
F:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ac
	if J == 0 {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	if k == 0 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if j == 0 {
		o = w
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		o = w
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		o = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = w
	goto e
R:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto G
	}
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aJ, cs)
	a = m.M
	if ct != 0 {
		goto as
	}
	n = 217
	goto c
G:
	aK = Fn9265(m, Y)
	a = m.M
	if aK != 0 {
		i = aK
		goto w
	}
	n = 217
	goto c
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aM + 1
at:
	ab = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aN {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN + 1
au:
	cw = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	ac = q
	j = cw
	k = ab
	goto ai
b:
	bh = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if bh != 0 {
		goto av
	}
	c = 0
aw:
	cK = m.G71
	s = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = m.G34
	if c == s {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(cL)))
	if c == e {
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+84))
	if -1 < cN {
		goto H
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if cO&64 == 0 {
		goto H
	}
	if s == 0 {
		goto ax
	}
	z = 1
	if c == s {
		d = z
		goto a
	}
	if c == e {
		d = z
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ah != 0 {
		goto ay
	}
	ai = c
az:
	if ai == 0 {
		goto aA
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+128))
	if bi != s {
		ai = bi
		goto az
	}
	d = z
a:
	G = d
q:
	br = G
aB:
	if br == 0 {
		goto aC
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(v)+88))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = bs
	if H == bs {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	ar = m.G14
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bv < 1073741824 {
		bF = bv
		as = ar
		goto ar
	}
	w = ar
	goto F
aj:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto aD
	}
	cz = m.G20
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aQ, cA)
	a = m.M
	if cB == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	aR = Fn9265(m, ad)
	a = m.M
	if aR == 0 {
		goto b
	}
	g = aR
	goto A
ak:
	cF = m.Env.PyObject_GetAttr(m, g, aS)
	a = m.M
	l = cF
	goto al
I:
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto b
ap:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	if h == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto b
	}
	bg = h
	goto I
am:
	if 1073741823 < E {
		goto b
	}
	bb = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb == 0 {
		bg = g
		goto I
	}
	goto b
an:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aV + 1
aE:
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aW {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aW + 1
aF:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto K
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	p = ae
	h = af
	aZ = b + 64
	a0 = 2
	goto ao
av:
	cJ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	c = cJ
	goto aw
aC:
	bw = *(*int32)(unsafe.Add(a, uint32(v)+92))
	I = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ac
	if I == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto t
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	bB = 219
	if j == 0 {
		n = bB
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		n = bB
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	bE = 219
	if bD == 0 {
		bY = bE
		bZ = j
		goto z
	}
	n = bE
	goto c
H:
	cS = m.Env.PyErr_GivenExceptionMatches(m, c, s)
	a = m.M
	if cS != 0 {
		goto p
	}
	cT = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	br = cT
	goto aB
ax:
	bm = 1
	if c == e {
		d = bm
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if an == 0 {
		goto aG
	}
	bn = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if 1 <= bn {
		goto aH
	}
	G = 0
	goto q
aA:
	cP = m.G23
	if s == cP {
		d = z
		goto a
	}
	am = c
aI:
	if am == 0 {
		goto aJ
	}
	bl = *(*int32)(unsafe.Add(a, uint32(am)+128))
	if bl != e {
		am = bl
		goto aI
	}
	d = z
	goto a
ay:
	bj = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if !(1 <= bj) {
		G = 0
		goto q
	}
	aj = ah + 16
	ak = bj + -1
aK:
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = base.B2i32(bk == s) | base.B2i32(bk == e)
	if al != 0 {
		d = al
		goto a
	}
	if ak != 0 {
		aj = aj + 4
		ak = ak + -1
		goto aK
	}
	d = al
	goto a
aJ:
	cQ = m.G23
	G = base.B2i32(e == cQ)
	goto q
aG:
	aq = c
aL:
	if aq == 0 {
		goto aM
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	if bq != e {
		aq = bq
		goto aL
	}
	d = bm
	goto a
aH:
	ao = an + 16
	ap = bn + -1
aN:
	bo = *(*int32)(unsafe.Add(a, uint32(ao)))
	bp = base.B2i32(bo == e)
	if bo == e {
		d = bp
		goto a
	}
	if ap != 0 {
		ao = ao + 4
		ap = ap + -1
		goto aN
	}
	d = bp
	goto a
aM:
	cR = m.G23
	d = base.B2i32(e == cR)
	goto a
S:
	cX = m.Env.PyObject_GetAttr(m, i, bN)
	a = m.M
	f = cX
	goto T
U:
	if !(K <= 1073741823) {
		n = 217
		goto c
	}
	bW = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bW
	bX = 217
	if bW != 0 {
		n = bX
		goto c
	}
	bY = bX
	bZ = i
	goto z
}
func Fn10228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bJ, c, bK, N, O, aa, P, bL, bM, r, C, bN, bO, bP, D int32
	var ab, e, bQ, ac, bR, ad, bS, E, bT, bU, bV, ae, af, bW, j, ag int32
	var ah, ai, aj, bX, bY, F, b, ak, Q, al, am, an, bZ, ao, b0, ap int32
	var b1, b2, i, b3, aq, ar, b4, b5, b6, as, b7, at, b8, y, au, av int32
	var b9, ca, cb, cc, aw, ax, cd, ay, ce, az, cf, cg, k, aA, aB, aC int32
	var ch, ci, n, aD, R, aE, aF, aG, cj, ck, cl, cm, aH, aI, aJ, aK int32
	var aL, S, aM, cn, co, cp, cq, aN, aO, aP, aQ, T, cr, cs, v, aR int32
	var aS, aT, ct, cu, aU, aV, aW, U, aX, cv, aY, cw, aZ, cx, cy, l int32
	var a0, a1, a2, cz, cA, d, a3, V, a4, a5, a6, cB, cC, cD, cE, a7 int32
	var a8, a9, ba, cF, cG, w, bb, bc, cH, cI, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, W, cJ, cK, x, bo, bp, bq, cL, cM, br, s int32
	var z, A, bs, bt, bu, bv, X, bw, Y, G, H, bx, by, bz, bA, f int32
	var g, h, bB, o, p, q, I, J, K, bC, bD, t, u, bE, bF, L int32
	var bG, bH, bI, B int32
	var cN int64
	var cO float64
	_, _ = bP, bV
	Z = 0
	bJ = m.G0
	c = bJ - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	bK = m.G1
	cN = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cN
	if l3 == Z {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto b
	}
	if N == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 65461
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E + 107829
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, E+107209, c)
	a = m.M
b:
	bI = m.G1
	Fn10082(m, bI+65436, 420, bI+1036)
	a = m.M
	B = 0
e:
	m.G0 = c + 64
	return B
q:
	ag = 421
	if j != 0 {
		goto J
	}
	ah = 0
	f = ah
	g = ah
	h = ag
a:
	bB = m.G1
	Fn10082(m, bB+65436, h, bB+1036)
	a = m.M
	o = f
	p = g
	q = 0
c:
	if o == 0 {
		t = p
		u = q
		goto h
	}
	I = o
	J = p
	K = q
K:
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		t = J
		u = K
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		t = J
		u = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	t = J
	u = K
h:
	if t == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if L == 0 {
		B = u
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		B = u
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		B = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = u
	goto e
L:
	bW = m.Env.PyObject_GetAttr(m, e, ac)
	a = m.M
	j = bW
	goto q
M:
	if r == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
j:
	bQ = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[250])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ad == 0 {
		goto L
	}
	bS = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, ac)
	a = m.M
	j = bS
	goto q
o:
	if l2 != 1 {
		goto I
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	e = D
	goto j
p:
	P = 0
	bL = m.G1
	bM = Fn10183(m, l3, l1+l2<<2, c+56, P, c+52, l2, N, bL+65461, P)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bM < P {
		goto M
	}
	if l2 != 0 {
		e = r
		goto j
	}
	if r != 0 {
		e = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C + 65461
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C + 107829
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+107209, c+32)
	a = m.M
	goto b
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = O
	goto p
J:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
P:
	aj = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	F = 0
	b = m.Env.PyObject_VectorcallMethod(m, bY, c+56, int32(-2147483646), F)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto k
	}
	Q = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		am = Q
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto k
	}
	am = al
Q:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if b == 0 {
		f = 0
		g = F
		h = ag
		goto a
	}
	bZ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[253])))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if ap == 0 {
		goto R
	}
	b1 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	i = b1
S:
	if i != 0 {
		goto T
	}
	f = b
	g = F
	h = 422
	goto a
R:
	b2 = m.Env.PyObject_GetAttr(m, e, ao)
	a = m.M
	i = b2
	goto S
T:
	b3 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[254])))
	if i != aq {
		goto U
	}
	y = 1
f:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if y == 0 {
		goto V
	}
	b9 = m.G26
	if b == b9 {
		goto s
	}
	ca = m.G14
	if b == ca {
		goto s
	}
	cb = m.G5
	if b != cb {
		goto W
	}
s:
	cc = m.G26
	bm = base.B2i32(b == cc)
X:
	if bm == 0 {
		goto t
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bn {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bn + 1
Y:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = W
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	x = m.Env.PyObject_VectorcallMethod(m, cK, c+56, int32(-2147483647), W)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	if x != 0 {
		goto Z
	}
	f = b
	g = W
	h = 425
	goto a
t:
	bx = 0
	by = m.G14
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		o = b
		p = bx
		q = by
		goto c
	}
	bA = m.G14
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	o = b
	p = bx
	q = bA
	goto c
g:
	I = b
	J = 0
	K = H
	goto K
l:
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
	H = G
	goto g
aa:
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		goto v
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if br != 1 {
		goto t
	}
	X = m.G26
	bw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741824 <= bw {
		H = X
		goto g
	}
	Y = bw
	G = X
	goto l
d:
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bs {
		goto w
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	f = b
	g = A
	h = z
	goto a
U:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b4 = m.G27
	if ar != b4 {
		goto ab
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b5&-6 != 8 {
		y = 0
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	y = base.B2i32(b8 == 11)
	goto f
ab:
	b6 = m.G25
	if ar == b6 {
		cO = *(*float64)(unsafe.Add(a, uint32(i)+8))
		y = base.F64_eq(cO, float64(11))
		goto f
	}
	as = 0
	b7 = m.Env.PyObject_RichCompare(m, i, aq, int32(2))
	a = m.M
	at = Fn10202(m, b7)
	a = m.M
	if as <= at {
		y = at
		goto f
	}
	s = i
	z = 422
	A = as
	goto d
V:
	cd = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[250])))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if az == 0 {
		goto ac
	}
	cf = m.T0[az].(func(*base.Module, int32, int32) int32)(m, e, ay)
	a = m.M
	k = cf
ad:
	aA = 433
	if k == 0 {
		f = b
		g = F
		h = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB + 1
ae:
	aC = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	n = m.Env.PyObject_VectorcallMethod(m, ci, c+56, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto m
	}
	R = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		aF = R
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE
af:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if n != 0 {
		goto ag
	}
	f = b
	g = 0
	h = aA
	goto a
W:
	aw = 0
	ax = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if aw <= ax {
		bm = ax
		goto X
	}
	f = b
	g = aw
	h = 425
	goto a
ac:
	cg = m.Env.PyObject_GetAttr(m, e, ay)
	a = m.M
	k = cg
	goto ad
ag:
	cj = m.G26
	if n == cj {
		goto x
	}
	ck = m.G14
	if n == ck {
		goto x
	}
	cl = m.G5
	if n != cl {
		goto ah
	}
x:
	cm = m.G26
	aJ = base.B2i32(n == cm)
ai:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if aJ == 0 {
		goto aj
	}
	S = m.G14
	aM = *(*int32)(unsafe.Add(a, uint32(S)))
	if aM < 1073741824 {
		Y = aM
		G = S
		goto l
	}
	H = S
	goto g
ah:
	aH = 0
	aI = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if aH <= aI {
		aJ = aI
		goto ai
	}
	s = n
	z = 433
	A = aH
	goto d
aj:
	cn = m.G26
	if b == cn {
		goto z
	}
	co = m.G14
	if b == co {
		goto z
	}
	cp = m.G5
	if b != cp {
		goto ak
	}
z:
	cq = m.G26
	aP = base.B2i32(b == cq)
al:
	if aP == 0 {
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 1
am:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = T
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	v = m.Env.PyObject_VectorcallMethod(m, cs, c+56, int32(-2147483647), T)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	if v != 0 {
		goto an
	}
	f = b
	g = T
	h = 438
	goto a
ak:
	aN = 0
	aO = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if aN <= aO {
		aP = aO
		goto al
	}
	f = b
	g = aN
	h = 438
	goto a
A:
	cv = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[250])))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aZ == 0 {
		goto ao
	}
	cx = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, e, aY)
	a = m.M
	l = cx
ap:
	a0 = 442
	if l != 0 {
		goto aq
	}
	f = b
	g = 0
	h = a0
	goto a
an:
	aT = 0
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[256])))
	aU = m.Env.PySequence_Contains(m, v, cu)
	a = m.M
	if !(aT <= aU) {
		s = v
		z = 438
		A = aT
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if aU != 1 {
		goto A
	}
	U = m.G14
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	if aX < 1073741824 {
		Y = aX
		G = U
		goto l
	}
	H = U
	goto g
ao:
	cy = m.Env.PyObject_GetAttr(m, e, aY)
	a = m.M
	l = cy
	goto ap
aq:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a1 + 1
ar:
	a2 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l
	d = m.Env.PyObject_VectorcallMethod(m, cA, c+56, int32(-2147483646), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto n
	}
	V = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		a5 = V
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4
as:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if d == 0 {
		f = b
		g = 0
		h = a0
		goto a
	}
	cB = m.G26
	if d == cB {
		goto D
	}
	cC = m.G14
	if d == cC {
		goto D
	}
	cD = m.G5
	if d != cD {
		goto at
	}
D:
	cE = m.G26
	a8 = base.B2i32(d == cE)
au:
	if a8 == 0 {
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a9 + 1
av:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ba
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	w = m.Env.PyObject_VectorcallMethod(m, cG, c+56, int32(-2147483647), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if w != 0 {
		goto aw
	}
	f = b
	g = d
	h = 443
	goto a
at:
	a7 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a7 {
		a8 = a7
		goto au
	}
	f = b
	g = d
	h = 443
	goto a
E:
	bj = m.G26
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		o = b
		p = d
		q = bj
		goto c
	}
	bl = m.G26
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	o = b
	p = d
	q = bl
	goto c
aw:
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[256])))
	bd = m.Env.PySequence_Contains(m, w, cI)
	a = m.M
	if !(0 <= bd) {
		s = w
		z = 443
		A = d
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	if bd != 1 {
		goto E
	}
	bg = m.G14
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		o = b
		p = d
		q = bg
		goto c
	}
	bi = m.G14
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	o = b
	p = d
	q = bi
	goto c
Z:
	bq = 0
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[258])))
	br = m.Env.PySequence_Contains(m, x, cM)
	a = m.M
	if bq <= br {
		goto aa
	}
	s = x
	z = 425
	A = bq
	goto d
}
func Fn10483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, af, bz, I, ag, V, ah, W, ai, bA, bB, X, aj, Y, ak int32
	var J, bC, bD, bE, bF, bG, al, Z, aa, am, bH, an, ao, ab, C, D int32
	var bI, bJ, bK, bL, ap, aq, j, c, bM, ac, bN, E, ar, as, bO, bP int32
	var bQ, at, k, au, K, av, bR, L, aw, bS, ax, bT, bU, bV, ay, d int32
	var az, bW, aA, bX, bY, bZ, b0, b1, aB, aC, aD, aE, aF, t, aG, b2 int32
	var aH, b3, aI, b4, b5, l, b6, aJ, b7, aK, b8, b9, u, aL, e, aM int32
	var aN, aO, aP, ca, cb, cc, cd, aQ, aR, v, aS, ce, aT, cf, aU, cg int32
	var ch, n, ci, aV, cj, aW, ck, cl, w, f, aX, aY, aZ, a0, cm, cn int32
	var co, cp, a1, a2, a3, x, a4, cq, a5, cr, a6, cs, ct, o, cu, a7 int32
	var cv, a8, cw, cx, y, a9, p, ba, bb, bc, bd, F, N, z, q, A int32
	var be, bf, O, bg, bh, bi, bj, ad, ae, P, Q, bk, bl, bm, bn, g int32
	var bo, cy, r, s, h, i, bp, bq, B, R, br, bs, G, S, cz, cA int32
	var cB, T, bt, bu, U, bv, bw, bx, H int32
	var cC int64
	_, _ = bE, cB
	by = m.G0
	b = by - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	cC = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	if l3 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto f
	}
	if I == 0 {
		goto m
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto n
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 92473
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 29282
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, J+107209, b)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	bx = m.G1
	Fn10363(m, bx+92288, 319, bx+2132)
	a = m.M
	H = 0
h:
	m.G0 = b + 80
	return H
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if T == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 92473
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 29282
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, S+107209, b+32)
	a = m.M
	goto f
P:
	G = C + 2
	goto e
Q:
	G = C + 3
	goto e
i:
	aq = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[261])))
	ac = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[262])))
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, bM, ac, bN)
	a = m.M
	if E == 0 {
		goto R
	}
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ar {
		k = E
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ar + 1
	k = E
o:
	au = m.Env.PyObject_IsInstance(m, j, k)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if au == -1 {
		goto S
	}
	if 1073741823 < K {
		goto p
	}
	av = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if au != 0 {
		goto T
	}
	bR = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[263])))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		r = c
		s = L
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
	r = c
	s = L
c:
	if r == 0 {
		B = s
		goto k
	}
	h = r
	i = s
b:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		B = i
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		B = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	B = i
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		H = B
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < br {
		H = B
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bs
	if bs != 0 {
		H = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	H = B
	goto h
q:
	al = (2 - l2) & 3
	if al == 0 {
		ab = l2
		goto U
	}
	Z = l2
	aa = b + 56 + l2<<2
	am = al
V:
	bH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bH == 0 {
		G = Z
		goto e
	}
	an = Z + 1
	ao = am + -1
	if ao != 0 {
		Z = an
		aa = aa + 4
		am = ao
		goto V
	}
	ab = an
U:
	if uint32(l2+1) < 3 {
		goto i
	}
	C = ab
	D = b + 56 + ab<<2
W:
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if bI == 0 {
		G = C
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if bJ != 0 {
		goto X
	}
	G = C + 1
	goto e
M:
	bF = m.G1
	bG = Fn10455(m, l3, ag, b+64, b+56, l2, I, bF+92473)
	a = m.M
	if bG < 0 {
		goto f
	}
	goto q
m:
	if l2 != 2 {
		goto O
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	goto i
n:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	bA = m.G1
	bB = Fn10455(m, l3, ag, b+64, b+56, l2, I, bA+92473)
	a = m.M
	if bB < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto q
N:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto n
X:
	bK = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if bK == 0 {
		goto P
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if bL == 0 {
		goto Q
	}
	ap = C + 4
	if ap != 2 {
		C = ap
		D = D + 16
		goto W
	}
	goto i
a:
	bo = m.G1
	Fn10363(m, bo+92288, g, bo+2132)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = cy
	s = 0
	goto c
R:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto r
	}
	bO = m.G20
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, as, bP)
	a = m.M
	if bQ != 0 {
		goto ac
	}
	g = 320
	goto a
r:
	at = Fn10356(m, ac)
	a = m.M
	if at != 0 {
		k = at
		goto o
	}
	g = 320
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	g = bn
	goto a
t:
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bk {
		g = Q
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bl
	if bl != 0 {
		g = Q
		goto a
	}
	bm = P
	bn = Q
	goto s
u:
	if ad == 0 {
		g = ae
		goto a
	}
	P = ad
	Q = ae
	goto t
v:
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	ad = bg
	ae = bh
	goto u
d:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if z == 0 {
		g = A
		goto a
	}
	O = z
	bg = 0
	bh = A
	goto v
y:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF == 0 {
		goto ad
	}
	if 1073741823 < t {
		goto z
	}
	aG = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	b2 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[264])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aI == 0 {
		goto ae
	}
	b4 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	l = b4
af:
	if l != 0 {
		goto ag
	}
	g = 323
	goto a
S:
	if K <= 1073741823 {
		goto ah
	}
	g = 320
	goto a
T:
	bS = m.G9
	ax = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ax {
		goto ai
	}
	bT = m.G9
	*(*int32)(unsafe.Add(a, uint32(bT))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[265])))
	ay = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	d = m.Env.PyObject_VectorcallMethod(m, bV, b+64, int32(-2147483645), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		goto A
	}
	bW = m.G9
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = aA
	if aA != 0 {
		goto A
	}
	bX = m.G9
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
A:
	if d == 0 {
		g = 322
		goto a
	}
	bY = m.G26
	if d == bY {
		goto B
	}
	bZ = m.G14
	if d == bZ {
		goto B
	}
	b0 = m.G5
	if d != b0 {
		goto aj
	}
B:
	b1 = m.G26
	aF = base.B2i32(d == b1)
	goto y
aj:
	aB = 0
	aC = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aB <= aC {
		aF = aC
		goto y
	}
	z = aB
	q = d
	A = 322
	goto d
ah:
	aD = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	aE = 320
	if aD != 0 {
		g = aE
		goto a
	}
	bm = k
	bn = aE
	goto s
ag:
	b6 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[264])))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aK == 0 {
		goto ak
	}
	b8 = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, j, aJ)
	a = m.M
	u = b8
al:
	aL = 323
	if u != 0 {
		goto am
	}
	z = 0
	q = l
	A = aL
	goto d
ad:
	if 1073741823 < t {
		r = c
		s = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	if t == 1073741823 {
		r = c
		s = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		r = c
		s = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = c
	s = d
	goto c
ae:
	b5 = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	l = b5
	goto af
ak:
	b9 = m.Env.PyObject_GetAttr(m, j, aJ)
	a = m.M
	u = b9
	goto al
am:
	e = Fn10484(m, l, u)
	a = m.M
	if e == 0 {
		z = u
		q = l
		A = aL
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	ca = m.G26
	if e == ca {
		goto E
	}
	cb = m.G14
	if e == cb {
		goto E
	}
	cc = m.G5
	if e != cc {
		goto an
	}
E:
	cd = m.G26
	aR = base.B2i32(e == cd)
ao:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR == 0 {
		goto ap
	}
	if 1073741823 < v {
		goto F
	}
	aS = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	ce = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[266])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aU == 0 {
		goto aq
	}
	cg = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	n = cg
ar:
	if n != 0 {
		goto as
	}
	g = 324
	goto a
an:
	aQ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto ao
	}
	ad = e
	ae = 323
	goto u
l:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	h = c
	i = N
	goto b
as:
	ci = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[266])))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aW == 0 {
		goto at
	}
	ck = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, j, aV)
	a = m.M
	w = ck
au:
	if w != 0 {
		goto av
	}
	P = n
	Q = 324
	goto t
ap:
	if 1073741823 < v {
		h = c
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	if v == 1073741823 {
		h = c
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v == 0 {
		N = e
		goto l
	}
	h = c
	i = e
	goto b
aq:
	ch = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	n = ch
	goto ar
at:
	cl = m.Env.PyObject_GetAttr(m, j, aV)
	a = m.M
	w = cl
	goto au
av:
	f = Fn10484(m, n, w)
	a = m.M
	if f == 0 {
		O = w
		bg = n
		bh = 324
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto H
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	cm = m.G26
	if f == cm {
		goto I
	}
	cn = m.G14
	if f == cn {
		goto I
	}
	co = m.G5
	if f != co {
		goto aw
	}
I:
	cp = m.G26
	a3 = base.B2i32(f == cp)
ax:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		goto ay
	}
	if 1073741823 < x {
		goto J
	}
	a4 = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	cq = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[267])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if a6 == 0 {
		goto az
	}
	cs = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	o = cs
aA:
	if o != 0 {
		goto aB
	}
	g = 325
	goto a
aw:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto ax
	}
	z = a1
	q = f
	A = 324
	goto d
aB:
	cu = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[267])))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if a8 == 0 {
		goto aC
	}
	cw = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, j, a7)
	a = m.M
	y = cw
aD:
	a9 = 325
	if y != 0 {
		goto aE
	}
	z = 0
	q = o
	A = a9
	goto d
ay:
	if 1073741823 < x {
		h = c
		i = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
	if x == 1073741823 {
		h = c
		i = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x == 0 {
		N = f
		goto l
	}
	h = c
	i = f
	goto b
az:
	ct = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	o = ct
	goto aA
aC:
	cx = m.Env.PyObject_GetAttr(m, j, a7)
	a = m.M
	y = cx
	goto aD
aE:
	p = Fn10484(m, o, y)
	a = m.M
	if p == 0 {
		z = y
		q = o
		A = a9
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto K
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		goto L
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		h = c
		i = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	if F == 1073741823 {
		h = c
		i = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	if F != 0 {
		h = c
		i = p
		goto b
	}
	N = p
	goto l
}
func Fn10502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, ad, bI, N, O, ae, P, af, bJ, bK, ag, bL, ah, bM, ai int32
	var Q, bN, B, bO, bP, bQ, C, aj, ak, D, al, R, S, am, bR, an int32
	var bS, ao, E, bT, o, F, bU, k, ap, bV, bW, G, l, aq, ar, p int32
	var bX, as, at, au, bY, bZ, b0, H, av, aw, ax, ay, b1, T, b2, s int32
	var az, aA, b3, b4, b5, aB, aC, g, b6, b7, U, V, aD, aE, aF, aG int32
	var q, aH, t, aI, f, aJ, aK, aL, aM, W, b8, b9, ca, cb, aN, aO int32
	var aP, aQ, aR, u, cc, cd, h, ce, cf, X, Y, aS, aT, aU, aV, Z int32
	var v, aW, aX, cg, ch, w, aY, aZ, x, a0, a1, a2, ci, a3, cj, a4 int32
	var ck, cl, c, a5, aa, cm, cn, n, a6, co, cp, r, a7, a8, a9, ba int32
	var bb, bc, cq, bd, I, cr, cs, ct, be, i, bf, cu, cv, cw, bg, bh int32
	var bi, bj, bk, ab, bl, bm, bn, bo, d, e, bp, J, bq, br, bs, bt int32
	var bu, bv, bw, ac, y, z, bx, by, bz, bA, bB, bC, j, K, bD, bE int32
	var L, bF, bG, A int32
	var cx int64
	_, _, _ = bQ, bX, b0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	cx = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	if l3 == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto f
	}
	if N == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 7456
	bX = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	as = p + 7868
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 1 {
		goto N
	}
	at = 2
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	if l2 < 1 {
		goto P
	}
	au = p + 29282
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, p+107209, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	ax = m.G1
	Fn10363(m, ax+7436, 394, ax+2132)
	a = m.M
	A = 0
d:
	m.G0 = b + 80
	return A
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bE
	if bE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		A = j
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		A = j
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	if bG != 0 {
		A = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	A = j
	goto d
q:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto r
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if l == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if y == 0 {
		j = z
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		j = z
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		j = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	j = z
	goto b
j:
	y = ac
	z = 0
	goto q
s:
	bw = m.G1
	Fn10363(m, bw+7436, bv, bw+2132)
	a = m.M
	ac = bu
	goto j
t:
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	bu = br
	bv = bq
	goto s
a:
	bp = m.G1
	Fn10363(m, bp+7436, e, bp+2132)
	a = m.M
	ac = d
	goto j
k:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = m.G32
	if b6 == b7 {
		goto R
	}
	q = 0
	aH = b + 68
	t = g
	aI = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	f = Fn10355(m, t, aH, aI)
	a = m.M
	if q == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	W = 0
	if f != 0 {
		goto T
	}
	d = W
	e = 399
	goto a
U:
	aC = m.G1
	Fn10363(m, aC+7436, 396, aC+2132)
	a = m.M
	j = F
	goto b
V:
	ay = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[261])))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[272])))
	b2 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b1, T, b2)
	a = m.M
	if s == 0 {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		g = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	g = s
	goto k
e:
	bT = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	F = 0
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[270])))
	k = Fn10347(m, bU, F, F)
	a = m.M
	if k == F {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	G = 0
	l = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483646), G)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if l != 0 {
		goto V
	}
	d = G
	e = 398
	goto a
n:
	switch l2 + -1 {
	case 0:
		R = 0
		goto x
	case 1:
		goto Y
	default:
		goto K
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
o:
	bJ = m.G1
	bK = Fn10455(m, l3, l1+l2<<2, b+64, b+56, l2, N, bJ+7456)
	a = m.M
	if bK < 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag != 0 {
		Q = ag
		goto Z
	}
	bL = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ah {
		goto aa
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = ah + 1
aa:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	Q = ai
Z:
	if l2 != 0 {
		E = Q
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bN != 0 {
		E = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 7456
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107829
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+107209, b+32)
	a = m.M
	goto f
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	goto o
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto p
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	if R != 0 {
		E = R
		goto e
	}
	bR = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < an {
		goto ae
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = an + 1
ae:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	E = ao
	goto e
Y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	R = D
	goto x
L:
	as = p + 8549
	goto M
N:
	at = 1
	goto O
P:
	au = p + 107829
	goto Q
W:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto y
	}
	b3 = m.G20
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aA, b4)
	a = m.M
	if b5 != 0 {
		goto ag
	}
	d = G
	e = 399
	goto a
y:
	aB = Fn10356(m, T)
	a = m.M
	if aB != 0 {
		g = aB
		goto k
	}
	d = G
	e = 399
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
R:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aD + 1
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aE + 1
ai:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	q = V
	aH = b + 64
	t = U
	aI = 2
	goto S
T:
	b8 = m.G26
	if f == b8 {
		goto A
	}
	b9 = m.G14
	if f == b9 {
		goto A
	}
	ca = m.G5
	if f != ca {
		goto aj
	}
A:
	cb = m.G26
	aP = base.B2i32(f == cb)
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if aP == 0 {
		goto al
	}
	u = 400
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[277])))
	h = Fn10353(m, cd)
	a = m.M
	if h == 0 {
		d = W
		e = u
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cf = m.G32
	if ce == cf {
		goto am
	}
	Z = 0
	v = h
	aW = b + 68
	aX = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	w = Fn10355(m, v, aW, aX)
	a = m.M
	Fn10337(m, Z)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	x = 0
	if w == x {
		d = x
		e = u
		goto a
	}
	a0 = 0
	Fn10394(m, w, a0, a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		d = x
		e = u
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		d = x
		e = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = x
	e = u
	goto a
aj:
	aN = 0
	aO = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aN <= aO {
		aP = aO
		goto ak
	}
	J = f
	bq = 399
	br = aN
	goto t
al:
	ci = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[273])))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a4 == 0 {
		goto ao
	}
	ck = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, k, a3)
	a = m.M
	c = ck
ap:
	if c != 0 {
		goto aq
	}
	d = W
	e = 403
	goto a
am:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS + 1
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aT + 1
as:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	Z = Y
	v = X
	aW = b + 64
	aX = 2
	goto an
ao:
	cl = m.Env.PyObject_GetAttr(m, k, a3)
	a = m.M
	c = cl
	goto ap
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aa = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cn
	n = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[276])))
	if n == 0 {
		goto au
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a6 + 1
av:
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[279])))
	r = m.Env.PyObject_VectorcallMethod(m, cp, b+64, int32(-2147483646), n)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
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
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if r != 0 {
		goto aw
	}
	bu = 0
	bv = 403
	goto s
au:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto m
	}
	ab = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		bm = ab
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl
ax:
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	bo = m.G1
	Fn10363(m, bo+7436, 403, bo+2132)
	a = m.M
	ac = 0
	goto j
aw:
	cq = m.G1
	bd = 410
	I = m.Env.PyObject_Str(m, r)
	a = m.M
	if I == 0 {
		d = r
		e = bd
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[280])))
	cs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ct = m.G33
	if cs == ct {
		i = I
		goto H
	}
	be = Fn10473(m, I, cr)
	a = m.M
	if be != 0 {
		i = be
		goto H
	}
	d = r
	e = bd
	goto a
H:
	bf = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	cw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = Fn10474(m, b+64, 3, cw+169, bg<<25>>31+int32(uint32(bg)>>2)&7)
	a = m.M
	if bh == 0 {
		J = i
		bq = 404
		br = r
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	y = r
	z = bh
	goto q
}
func Fn10509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b7, b, ap, E, aq, X, ar, Y, as, Z, at, b8, b9, aa, au int32
	var ab, av, ac, aw, F, ca, cb, cc, cd, ce, ax, ay, ad, ae, cf, af int32
	var ag, p, q, cg, ch, ci, cj, az, aA, ah, aB, d, ck, ai, cl, r int32
	var aC, aD, cm, cn, co, aE, i, aF, aG, aH, cp, aI, cq, cr, cs, aJ int32
	var aK, G, aL, ct, aM, cu, aN, aO, aP, s, aQ, cv, cw, aR, c, aS int32
	var aT, aU, cx, cy, aV, aW, H, aX, cz, aY, aj, aZ, a0, t, cA, cB int32
	var cC, cD, a1, a2, a3, cE, cF, cG, I, a4, ak, a5, al, a6, a7, u int32
	var v, a8, a9, e, ba, bb, cH, am, f, w, cI, cJ, bc, bd, be, bf int32
	var bg, g, h, bh, cK, cL, J, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var K, L, br, bs, bt, bu, bv, bw, bx, cM, by, bz, cN, cO, cP, an int32
	var x, y, bA, bB, bC, bD, N, bE, bF, bG, bH, j, k, bI, bJ, bK int32
	var bL, bM, O, P, bN, bO, l, n, o, bP, z, A, B, bQ, bR, bS int32
	var bT, Q, bU, bV, R, bW, bX, S, bY, bZ, C, T, cQ, cR, cS, U int32
	var b0, b1, V, b2, b3, W, b4, b5, b6, D int32
	var cT, cU int64
	_, _, _, _, _ = cc, cD, cG, cP, cS
	ao = 0
	b7 = m.G0
	b = b7 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	ap = m.G1
	cT = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cU
	if l3 == ao {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto c
	}
	if E == 0 {
		goto r
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 92740
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 29282
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, F+107209, b+48)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == 0 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b3
	if b3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b5
	if b5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	b6 = m.G1
	Fn10363(m, b6+92682, 523, b6+2132)
	a = m.M
	D = 0
e:
	m.G0 = b + 144
	return D
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U == 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b0 {
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b1
	if b1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T + 92740
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T + 29282
	cQ = m.G16
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, T+107209, b+80)
	a = m.M
	goto c
Q:
	C = q + 2
	goto b
R:
	C = q + 3
	goto b
S:
	C = l2 + ae
	goto b
f:
	aA = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ck = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[261])))
	ai = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[262])))
	cl = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ai, cl)
	a = m.M
	if r == 0 {
		goto T
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		i = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aC + 1
	i = r
u:
	aF = m.Env.PyObject_IsInstance(m, ah, i)
	a = m.M
	if aF != -1 {
		goto U
	}
	j = i
	k = 525
g:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		O = k
		P = bI
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		l = k
		n = bI
		o = 0
		goto a
	}
	bL = j
	bM = k
V:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	O = bM
	P = 0
l:
	l = O
	n = P
	o = 0
a:
	bP = m.G1
	Fn10363(m, bP+92682, l, bP+2132)
	a = m.M
	z = 0
	A = n
	B = o
W:
	if B == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if A == 0 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		goto n
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if R == 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bW {
		goto p
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bX
	if bX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		D = z
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		D = z
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ
	if bZ != 0 {
		D = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	D = z
	goto e
v:
	ax = 3
	ay = l2 & ax
	if ay == ax {
		ag = l2
		goto X
	}
	ad = b + 112 + l2<<2
	ae = 0
Y:
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cf == 0 {
		goto S
	}
	af = ae + 1
	if ay^af != 3 {
		ad = ad + 4
		ae = af
		goto Y
	}
	ag = l2 + af
X:
	if uint32(l2) < 3 {
		goto f
	}
	p = b + 112 + ag<<2
	q = ag
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	if cg == 0 {
		C = q
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ch != 0 {
		goto aa
	}
	C = q + 1
	goto b
N:
	cd = m.G1
	ce = Fn10455(m, l3, aq, b+128, b+112, l2, E, cd+92740)
	a = m.M
	if ce < 0 {
		goto c
	}
	goto v
r:
	if l2 != 3 {
		goto P
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	goto f
s:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	b8 = m.G1
	b9 = Fn10455(m, l3, aq, b+128, b+112, l2, E, b8+92740)
	a = m.M
	if b9 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto v
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	goto s
O:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	goto t
aa:
	ci = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if ci == 0 {
		goto Q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cj == 0 {
		goto R
	}
	az = q + 4
	if az != 3 {
		p = p + 16
		q = az
		goto Z
	}
	goto f
w:
	bO = 0
	l = 525
	n = bO
	o = bO
	goto a
T:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ah
	}
	cm = m.G20
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aD, cn)
	a = m.M
	if co == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aE = Fn10356(m, ai)
	a = m.M
	if aE == 0 {
		goto w
	}
	i = aE
	goto u
x:
	l = 529
	n = bN
	o = 0
	goto a
U:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if aF == 0 {
		goto ai
	}
	cp = m.G9
	aI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aI {
		goto aj
	}
	cq = m.G9
	*(*int32)(unsafe.Add(a, uint32(cq))) = aI + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[285])))
	aJ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = 0
	G = m.Env.PyObject_VectorcallMethod(m, cs, b+128, int32(-2147483644), aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aL {
		goto z
	}
	ct = m.G9
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = aM
	if aM != 0 {
		goto z
	}
	cu = m.G9
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
z:
	if G != 0 {
		goto ak
	}
	l = 527
	n = aK
	o = 0
	goto a
A:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto B
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if y == 0 {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	N = 0
	bE = 529
	if x == N {
		O = bE
		P = N
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bF {
		O = bE
		P = N
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bG
	bH = 529
	if bG != 0 {
		l = bH
		n = N
		o = 0
		goto a
	}
	bL = x
	bM = bH
	goto V
C:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto D
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	cM = Fn10475(m)
	a = m.M
	if cM != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	by = m.G1
	if f != 0 {
		goto am
	}
	bz = 29282
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + bz
	cN = m.G34
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, by+56032, b+32)
	a = m.M
al:
	an = 0
	if f == an {
		bN = an
		goto x
	}
	x = 0
	y = an
	goto A
h:
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		bu = br
		goto ao
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	bu = bt
ao:
	z = bu
	A = L
	B = K
	goto W
E:
	K = bq
	L = bp
	goto h
F:
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	bp = bn
	bq = bo
	goto E
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	aR = 0
	c = m.Env.PyObject_VectorcallMethod(m, cw, b+128, int32(-2147483646), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto G
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if c == 0 {
		bN = aR
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = m.G13
	if aU == cx {
		goto aq
	}
	cy = m.G11
	if aU != cy {
		goto ar
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aV != 2 {
		t = aV
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		aY = aW
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aX + 1
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = cz
as:
	aj = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aZ <= 1073741823 {
		al = aj
		a6 = H
		a7 = aZ
		goto I
	}
	u = aj
	v = H
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		g = u
		h = v
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 == 0 {
		be = c
		bf = u
		bg = v
		goto K
	}
	g = u
	h = v
i:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bh + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	J = m.Env.PyObject_VectorcallMethod(m, cL, b+128, int32(-2147483644), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto L
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if J != 0 {
		goto au
	}
	l = 530
	n = g
	o = h
	goto a
ak:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		K = aN
		L = aN
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	s = 0
	if aP == s {
		bm = G
		bn = s
		bo = s
		goto F
	}
	K = s
	L = s
	goto h
K:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	g = bf
	h = bg
	goto i
ar:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto av
	}
	j = c
	k = 529
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + 1
	u = al
	v = a6
	goto J
aw:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a4 + 1
ax:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741824 <= a5 {
		u = ak
		v = I
		goto J
	}
	al = ak
	a6 = I
	a7 = a5
	goto I
H:
	if t < 3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cA = m.G1
	cB = m.G34
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+107293, b)
	a = m.M
	j = c
	k = 529
	goto g
aq:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0 == 2 {
		goto aw
	}
	t = a0
	goto H
ay:
	a1 = 529
	if t < 0 {
		j = c
		k = a1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	a2 = m.G1
	if t == 1 {
		goto az
	}
	a3 = 29282
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2 + a3
	cE = m.G34
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, a2+56032, b+16)
	a = m.M
	j = c
	k = a1
	goto g
az:
	a3 = 107829
	goto aA
av:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(cH)+112))
	f = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if f == 0 {
		bv = 0
		goto C
	}
	w = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if w == 0 {
		bv = 1
		goto C
	}
	cI = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cJ = Fn10470(m, cI, 2)
	a = m.M
	if !(0 <= cJ) {
		x = e
		y = w
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		g = w
		h = f
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		g = w
		h = f
		goto i
	}
	be = e
	bf = w
	bg = f
	goto K
au:
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bk {
		bp = g
		bq = h
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	if bl != 0 {
		K = h
		L = g
		goto h
	}
	bm = J
	bn = g
	bo = h
	goto F
am:
	bz = 107829
	goto an
}
func Fn11798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, bR, b, ak, R, S, al, T, am, U, an, bS, bT, ao, bU, z int32
	var ap, V, aq, bV, A, ar, W, bW, B, bX, bY, bZ, C, as, at, D int32
	var au, av, E, aw, X, Y, Z, ax, b0, F, ay, aa, b1, G, az, H int32
	var I, aA, b2, b3, ab, b4, q, aB, l, b5, aC, aD, aE, b6, b7, b8 int32
	var J, aF, aG, K, aH, aI, aJ, aK, b9, ca, cb, aL, e, cc, aM, cd int32
	var aN, ce, cf, c, aO, aP, aQ, cg, ac, ch, r, aR, aS, ci, cj, ck int32
	var aT, f, cl, aU, cm, aV, cn, co, g, aW, aX, cp, cq, ad, ae, aY int32
	var aZ, a0, a1, a2, s, n, a3, i, a4, a5, a6, a7, a8, cr, af, cs int32
	var t, a9, ba, ct, cu, cv, bb, h, cw, bc, cx, bd, cy, cz, o, be int32
	var bf, cA, cB, ag, ah, bg, bh, bi, bj, u, bk, p, bl, d, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, cC, cD, L, bv, bw, bx, by, bz, bA int32
	var bB, ai, N, aj, bC, bD, v, w, bE, bF, bG, bH, j, bI, bJ, bK int32
	var k, O, bL, bM, P, bN, bO, Q, bP, bQ, x int32
	var cE, cF int64
	_, _, _ = bZ, b5, b8
	y = 0
	bR = m.G0
	b = bR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ak = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	if l3 == y {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto f
	}
	if R == 0 {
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
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 12403
	b5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Q
	}
	aC = l + 7868
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 1 {
		goto S
	}
	aD = 3
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	if l2 < 1 {
		goto U
	}
	aE = l + 29282
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, l+107209, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	aJ = m.G1
	Fn11729(m, aJ+12367, 97, aJ+934)
	a = m.M
	x = 0
d:
	m.G0 = b + 96
	return x
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		goto j
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	if bO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		x = k
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		x = k
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		x = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	x = k
	goto d
b:
	if j == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bK = m.G1
	Fn11729(m, bK+12367, 98, bK+934)
	a = m.M
	k = 0
	goto a
v:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if v == 0 {
		j = w
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bG {
		j = w
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bH
	if bH != 0 {
		j = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = w
	goto b
x:
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto y
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if c == 0 {
		j = aj
		goto b
	}
	v = 0
	w = aj
	goto v
l:
	N = ai
	aj = 0
	goto x
z:
	v = bB
	w = 0
	goto v
m:
	bB = 0
	goto z
n:
	bA = m.G1
	Fn11729(m, bA+12367, 98, bA+934)
	a = m.M
	k = 0
	goto a
o:
	cc = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[294])))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aN == 0 {
		goto W
	}
	ce = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	c = ce
X:
	if c == 0 {
		ai = e
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aQ = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[292])))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[293])))
	ch = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ac, ch)
	a = m.M
	if r == 0 {
		goto Y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		f = r
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aR + 1
	f = r
B:
	cl = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[295])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aV == 0 {
		goto Z
	}
	cn = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, f, aU)
	a = m.M
	g = cn
aa:
	if g == 0 {
		bB = f
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G32
	if cp == cq {
		goto ab
	}
	a2 = b + 68
	s = g
	n = 0
	a3 = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	i = Fn11726(m, s, a2, a3)
	a = m.M
	if n == 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if i == 0 {
		goto m
	}
	a8 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[292])))
	af = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[293])))
	cs = *(*int32)(unsafe.Add(a, uint32(af)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cr, af, cs)
	a = m.M
	if t == 0 {
		goto ad
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		h = t
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a9 + 1
	h = t
E:
	cw = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[296])))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if bd == 0 {
		goto ae
	}
	cy = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, h, bc)
	a = m.M
	o = cy
af:
	if o == 0 {
		N = i
		aj = h
		goto x
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = m.G32
	if cA == cB {
		goto ag
	}
	u = c
	bk = b + 68
	p = 0
	bl = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	d = Fn11726(m, u, bk, bl)
	a = m.M
	if p == 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	if d == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bu + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	L = m.Env.PyObject_VectorcallMethod(m, cD, b+64, int32(-2147483645), int32(0))
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	if L != 0 {
		goto aj
	}
	bx = m.G1
	Fn11729(m, bx+12367, 99, bx+934)
	a = m.M
aj:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		k = L
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		k = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = L
	goto a
ak:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto al
	}
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aK, ca)
	a = m.M
	if cb == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aL = Fn11735(m, ab)
	a = m.M
	if aL == 0 {
		goto n
	}
	e = aL
	goto o
e:
	aA = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b3 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[292])))
	ab = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[293])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b3, ab, b4)
	a = m.M
	if q == 0 {
		goto ak
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		e = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aB + 1
	e = q
	goto o
r:
	switch l2 + -1 {
	case 0:
		X = y
		Y = 0
		goto K
	case 1:
		av = y
		goto L
	case 2:
		goto am
	default:
		goto P
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
s:
	bS = m.G1
	bT = Fn11769(m, l3, l1+l2<<2, b+64, b+80, l2, R, bS+12403)
	a = m.M
	if bT < 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao != 0 {
		V = ao
		goto an
	}
	bU = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[290])))
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ap {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ap + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	V = z
an:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq != 0 {
		W = aq
		goto ap
	}
	bV = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[291])))
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ar + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	W = A
ap:
	if l2 != 0 {
		H = W
		I = V
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bW != 0 {
		H = W
		I = V
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 12403
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107829
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, B+107209, b+32)
	a = m.M
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	goto s
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto t
O:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto u
K:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	if Y != 0 {
		aa = Y
		goto av
	}
	b0 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[290])))
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ay {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ay + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	aa = F
av:
	if X != 0 {
		H = X
		I = aa
		goto e
	}
	b1 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[291])))
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = az + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	H = G
	I = aa
	goto e
L:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aw + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	X = av
	Y = E
	goto K
am:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	av = D
	goto L
Q:
	aC = l + 8549
	goto R
S:
	aD = 1
	goto T
U:
	aE = l + 107829
	goto V
W:
	cf = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	c = cf
	goto X
Y:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto aA
	}
	ci = m.G20
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aS, cj)
	a = m.M
	if ck == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	aT = Fn11735(m, ac)
	a = m.M
	if aT == 0 {
		goto m
	}
	f = aT
	goto B
Z:
	co = m.Env.PyObject_GetAttr(m, f, aU)
	a = m.M
	g = co
	goto aa
ab:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aY + 1
aB:
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aZ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ + 1
aC:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto M
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	a2 = b + 64
	s = ad
	n = ae
	a3 = 2
	goto ac
ad:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto aD
	}
	ct = m.G20
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, ba, cu)
	a = m.M
	if cv == 0 {
		ai = i
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bb = Fn11735(m, af)
	a = m.M
	if bb == 0 {
		ai = i
		goto l
	}
	h = bb
	goto E
ae:
	cz = m.Env.PyObject_GetAttr(m, h, bc)
	a = m.M
	o = cz
	goto af
ag:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bg + 1
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bh {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bh + 1
aF:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto N
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	u = ag
	bk = b + 64
	p = ah
	bl = 3
	goto ah
}
func Fn12249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, b, ah, bT, I, ai, W, aj, X, ak, bU, bV, Y, al, Z, am int32
	var J, bW, bX, bY, bZ, b0, an, aa, ab, ao, b1, ap, aq, ac, q, r int32
	var b2, b3, b4, b5, ar, b6, as, d, c, b7, at, b8, b9, n, au, av int32
	var aw, ax, ay, az, aA, ca, cb, aB, ad, aC, cc, cd, aD, ce, aE, cf int32
	var aF, cg, ch, o, aG, aH, aI, aJ, aK, ci, cj, aL, K, aM, aN, aO int32
	var aP, aQ, ck, cl, aR, aS, aT, aU, e, aV, cm, ae, cn, w, aW, aX int32
	var co, cp, cq, aY, i, aZ, cr, cs, a0, x, a1, a2, ct, cu, af, ag int32
	var a3, a4, a5, a6, a7, y, s, a8, j, a9, ba, bb, bc, bd, be, l int32
	var bf, bg, cv, bh, cw, bi, cx, cy, p, bj, cz, bk, bl, bm, bn, t int32
	var u, cA, bo, cB, bp, cC, cD, k, bq, br, bs, bt, cE, cF, cG, cH int32
	var L, bu, bv, bw, bx, by, bz, z, A, v, B, C, bA, bB, N, O int32
	var P, Q, bC, bD, f, g, h, bE, D, E, F, bF, bG, bH, bI, R int32
	var bJ, bK, S, bL, bM, G, T, cI, cJ, cK, U, bN, bO, V, bP, bQ int32
	var bR, H int32
	var cL int64
	_, _ = bY, cK
	bS = m.G0
	b = bS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	cL = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cL
	if l3 == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto p
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto q
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 55291
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 29282
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, J+107209, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	bR = m.G1
	Fn11851(m, bR+55241, 1628, bR+1278)
	a = m.M
	H = 0
f:
	m.G0 = b + 80
	return H
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto e
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bO
	if bO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 55291
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29282
	cI = m.G16
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, T+107209, b+32)
	a = m.M
	goto d
L:
	G = q + 2
	goto b
M:
	G = q + 3
	goto b
g:
	b6 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[300])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if at == 0 {
		goto N
	}
	b8 = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	n = b8
O:
	if n != 0 {
		goto P
	}
	au = 0
	f = au
	g = au
	h = 1637
a:
	bE = m.G1
	Fn11851(m, bE+55241, h, bE+1278)
	a = m.M
	D = f
	E = g
	F = 0
Q:
	if D == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if E == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		H = F
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		H = F
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		H = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	H = F
	goto f
r:
	an = (2 - l2) & 3
	if an == 0 {
		ac = l2
		goto R
	}
	aa = l2
	ab = b + 72 + l2<<2
	ao = an
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b1 == 0 {
		G = aa
		goto b
	}
	ap = aa + 1
	aq = ao + -1
	if aq != 0 {
		aa = ap
		ab = ab + 4
		ao = aq
		goto S
	}
	ac = ap
R:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = ac
	r = b + 72 + ac<<2
T:
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b2 == 0 {
		G = q
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b3 != 0 {
		goto U
	}
	G = q + 1
	goto b
I:
	bZ = m.G1
	b0 = Fn12037(m, l3, ai, b+56, b+72, l2, I, bZ+55291)
	a = m.M
	if b0 < 0 {
		goto d
	}
	goto r
p:
	if l2 != 2 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto g
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	bU = m.G1
	bV = Fn12037(m, l3, ai, b+56, b+72, l2, I, bU+55291)
	a = m.M
	if bV < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
J:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto q
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b4 == 0 {
		goto L
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b5 == 0 {
		goto M
	}
	ar = q + 4
	if ar != 2 {
		q = ar
		r = r + 16
		goto T
	}
	goto g
N:
	b9 = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	n = b9
	goto O
P:
	av = 0
	aw = m.Env.PySequence_Contains(m, n, d)
	a = m.M
	if av <= aw {
		goto Z
	}
	ax = 0
	z = ax
	A = ax
	v = n
	B = av
	C = 1637
m:
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if B == 0 {
		f = z
		g = A
		h = C
		goto a
	}
	N = z
	O = A
	P = B
	Q = C
aa:
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		f = N
		g = O
		h = Q
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		f = N
		g = O
		h = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	f = N
	g = O
	h = Q
	goto a
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aA = 0
	if aw != 0 {
		t = aA
		u = aA
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+87)))
	if cb&1 == 0 {
		goto ab
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aB + 1
ac:
	ad = 0
	aC = 1640
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[301])))
	aD = Fn12130(m, cd, d)
	a = m.M
	if aD < ad {
		f = d
		g = ad
		h = aC
		goto a
	}
	if aD == 0 {
		goto u
	}
	ce = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[302])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aF == 0 {
		goto ad
	}
	cg = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	o = cg
ae:
	if o == 0 {
		f = d
		g = ad
		h = aC
		goto a
	}
	aG = 0
	aH = Fn12083(m, d, o)
	a = m.M
	if aG <= aH {
		goto af
	}
	z = d
	A = 0
	v = o
	B = aG
	C = 1640
	goto m
n:
	f = e
	g = 0
	h = 1644
	goto a
v:
	z = by
	A = bw
	v = bx
	B = 0
	C = bz
	goto m
h:
	cA = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[300])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if bp == 0 {
		goto ag
	}
	cC = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	k = cC
ah:
	if k != 0 {
		goto ai
	}
	f = u
	g = t
	h = 1646
	goto a
c:
	aV = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[303])))
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[304])))
	cn = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ae, cn)
	a = m.M
	if w == 0 {
		goto aj
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		i = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aW + 1
	i = w
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	a0 = 0
	x = m.Env.PyObject_VectorcallMethod(m, cs, b+56, int32(-2147483646), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if x != 0 {
		goto al
	}
	N = e
	O = a0
	P = i
	Q = 1644
	goto aa
ab:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aR = 0
	aS = m.Env.PyObject_VectorcallMethod(m, cl, b+56, int32(-2147483646), aR)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if aS != 0 {
		e = aS
		goto c
	}
	f = 0
	g = aR
	h = 1643
	goto a
u:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aL = 0
	K = m.Env.PyObject_VectorcallMethod(m, cj, b+56, int32(-2147483646), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if K != 0 {
		goto ao
	}
	f = d
	g = aL
	h = 1641
	goto a
ad:
	ch = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	o = ch
	goto ae
af:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if aH != 0 {
		e = d
		goto c
	}
	goto u
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aO {
		e = d
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aP
	if aP != 0 {
		e = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	e = d
	goto c
aj:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto ap
	}
	co = m.G20
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aX, cp)
	a = m.M
	if cq == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aY = Fn11858(m, ae)
	a = m.M
	if aY == 0 {
		goto n
	}
	i = aY
	goto w
al:
	ct = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cu = m.G32
	if ct == cu {
		goto aq
	}
	a7 = b + 60
	y = i
	s = 0
	a8 = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	j = Fn11844(m, y, a7, a8)
	a = m.M
	if s == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a9 {
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if j == 0 {
		goto n
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto as
	}
	f = e
	g = j
	h = 1645
	goto a
aq:
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a3 + 1
at:
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a4 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 + 1
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	a7 = b + 56
	y = af
	s = ag
	a8 = 2
	goto ar
as:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bf + 1
av:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bg + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = e
	cv = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[300])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if bi == 0 {
		goto ax
	}
	cx = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	p = cx
ay:
	bj = 1645
	if p == 0 {
		bw = j
		bx = l
		by = e
		bz = bj
		goto v
	}
	cz = m.Env.PyObject_SetItem(m, p, d, l)
	a = m.M
	if 0 <= cz {
		goto az
	}
	z = e
	A = j
	v = l
	B = p
	C = bj
	goto m
ax:
	cy = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	p = cy
	goto ay
az:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bm {
		t = j
		u = e
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		t = j
		u = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = j
	u = e
	goto h
ag:
	cD = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	k = cD
	goto ah
ai:
	bq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	if bs == 0 {
		goto F
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		goto F
	}
	cE = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	L = cE
G:
	if L != 0 {
		goto aA
	}
	bw = t
	bx = k
	by = u
	bz = 1646
	goto v
F:
	if br == 0 {
		goto aB
	}
	cF = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if cF != 0 {
		cG = Fn12212(m, k, d)
		a = m.M
		L = cG
		goto G
	}
aB:
	cH = Fn12213(m, k, d)
	a = m.M
	L = cH
	goto G
aA:
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	D = u
	E = t
	F = L
	goto Q
}
