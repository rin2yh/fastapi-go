//go:build !arm64 && !amd64

package p88

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p87"
	"unsafe"
)

func Fn637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, b, Q, bF, R, S, ag, bG, bH, ah, bI, ai, bJ, aj, T, ak int32
	var bK, al, bL, am, U, an, bM, ao, bN, ap, V, bO, z, bP, bQ, bR int32
	var A, aq, ar, W, as, bS, k, bT, at, bU, au, bV, B, X, Y, Z int32
	var av, C, D, aw, bW, ax, ay, q, bX, E, bY, bZ, b0, F, az, aA int32
	var G, aB, aC, H, aD, aE, aF, b1, aG, aH, aI, aJ, aK, c, r, g int32
	var aL, b2, b3, b4, aM, b5, b6, b7, aN, b8, b9, ca, aa, cb, cc, cd int32
	var j, aO, ce, cf, cg, h, aP, aQ, aR, aS, aT, aU, aV, ch, ab, ci int32
	var s, aW, aX, cj, ck, cl, aY, d, aZ, cm, ac, cn, t, a0, a1, co int32
	var cp, cq, a2, I, i, l, ad, u, cr, cs, ct, cu, v, cv, cw, ae int32
	var af, a3, a4, a5, a6, w, a7, n, a8, cx, cy, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, o, p, bm, bn, bo, bp, J, bq int32
	var br, e, f, bs, x, K, bt, bu, L, bv, bw, N, bx, by, O, bz int32
	var bA, P, bB, bC, y int32
	var bD, cz, cA int64
	_, _, _ = bR, bX, b0
	bE = m.G0
	b = bE - 112
	m.G0 = b
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	Q = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	cz = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cA
	if l3 == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto e
	}
	if R == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 4784
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 89434
	bY = m.G13
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, E+88888, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	aF = m.G1
	Fn363(m, aF+4766, 631, aF+1587)
	a = m.M
	y = 0
d:
	m.G0 = b + 112
	return y
r:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		y = x
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		y = x
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		y = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	y = x
	goto d
a:
	bs = m.G1
	Fn363(m, bs+4766, f, bs+1587)
	a = m.M
	x = 0
	K = e
	goto r
t:
	r = 636
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		e = c
		f = r
		goto a
	}
	aL = 0
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[3])))
	b4 = m.Env.PyDict_SetItem(m, g, b3, Y)
	a = m.M
	if b4 < aL {
		h = aL
		goto b
	}
	aM = 0
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[4])))
	b7 = m.Env.PyDict_SetItem(m, g, b6, Z)
	a = m.M
	if b7 < aM {
		h = aM
		goto b
	}
	aN = 0
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[5])))
	ca = m.Env.PyDict_SetItem(m, g, b9, X)
	a = m.M
	if ca < aN {
		h = aN
		goto b
	}
	aa = 0
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[6])))
	cd = m.Env.PyDict_SetItem(m, g, cc, D)
	a = m.M
	if cd < aa {
		h = aa
		goto b
	}
	j = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if j == 0 {
		h = aa
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aO + 1
L:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = D
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[7])))
	cg = m.Env.PyDict_SetItem(m, g, cf, j)
	a = m.M
	if 0 <= cg {
		goto M
	}
	h = j
b:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if h == 0 {
		e = c
		f = r
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		e = c
		f = r
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		e = c
		f = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = c
	f = r
	goto a
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+152))
	aG = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if aG != 0 {
		c = aG
		goto t
	}
	aH = 631
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		e = aI
		f = aH
		goto a
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	e = aK
	f = aH
	goto a
l:
	av = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[8])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[9])))
	if aw < 1 {
		goto v
	}
	bW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bW != 12 {
		goto v
	}
	ax = m.G1
	ay = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[9]))) = ay
	q = *(*int32)(unsafe.Add(a, uint32(ax+753684+ay<<2)+3740))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	bX = m.Env.PyObject_Init(m, q, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	c = q
	goto t
p:
	if l2 != 1 {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	bS = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(bS)))
	if k < 1073741824 {
		goto O
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
P:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
w:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	X = B
	Y = B
	Z = B
	goto l
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
q:
	bG = m.G1
	bH = Fn574(m, l3, l1+l2<<2, b+80, b+64, l2, R, bG+4784)
	a = m.M
	if bH < 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah != 0 {
		T = ah
		goto Q
	}
	bI = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ai {
		goto R
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ai + 1
R:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	T = aj
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak != 0 {
		U = ak
		goto S
	}
	bK = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < al {
		goto T
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = al + 1
T:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	U = am
S:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an != 0 {
		V = an
		goto U
	}
	bM = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ao {
		goto V
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = ao + 1
V:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	V = ap
U:
	if l2 != 0 {
		X = V
		Y = T
		Z = U
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bO != 0 {
		X = V
		Y = T
		Z = U
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 4784
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 89434
	bP = m.G13
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, z+88888, b+32)
	a = m.M
	goto e
J:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto q
X:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = k + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	if 1073741821 < k {
		goto w
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = k + 3
	goto w
O:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	if k != 1073741823 {
		goto X
	}
	goto P
M:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	aV = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[10])))
	ab = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[11])))
	ci = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ab, ci)
	a = m.M
	if s == 0 {
		goto Y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		d = s
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW + 1
	d = s
y:
	aZ = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[10])))
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[12])))
	cn = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ac, cn)
	a = m.M
	if t == 0 {
		goto Z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		I = t
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a0 + 1
	I = t
z:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		bl = I
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto aa
	}
	o = 0
	p = i
B:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if o == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	J = 639
	if p == 0 {
		e = c
		f = J
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		e = c
		f = J
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		e = c
		f = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = c
	f = J
	goto a
A:
	o = bl
	p = 0
	goto B
D:
	bl = 0
	goto A
n:
	e = c
	f = 639
	goto a
Y:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto ab
	}
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aX, ck)
	a = m.M
	if cl == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aY = Fn366(m, ab)
	a = m.M
	if aY == 0 {
		goto n
	}
	d = aY
	goto y
Z:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto ac
	}
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, a1, cp)
	a = m.M
	if cq == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	a2 = Fn366(m, ac)
	a = m.M
	if a2 == 0 {
		goto D
	}
	I = a2
	goto z
aa:
	ad = 0
	u = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	cu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	v = Fn353(m, u+605012, ad, cr, c, cs, ct, cu)
	a = m.M
	if v == ad {
		o = l
		p = i
		goto B
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = m.G28
	if cv == cw {
		goto ad
	}
	w = d
	a7 = b + 80 | 4
	n = ad
	a8 = -2147483644
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cy
	a9 = 0
	ba = Fn352(m, w, a7, a8, a9)
	a = m.M
	if n == a9 {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if ba != 0 {
		x = ba
		K = c
		goto r
	}
	goto n
ad:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a3 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a3 + 1
af:
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a4 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
ag:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto I
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	w = ae
	a7 = b + 80
	n = af
	a8 = 5
	goto ae
}
func Fn878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bt, b, bu, L, N, ac, bv, bw, q, D, bx, by, bz, E, ad int32
	var j, bA, bB, bC, F, bD, bE, bF, ae, af, ag, bG, O, bH, w, ah int32
	var ai, bI, bJ, bK, aj, r, bL, P, s, bM, ak, Q, al, R, am, bN int32
	var k, d, e, an, bO, S, bP, x, ao, ap, bQ, bR, bS, aq, f, bT int32
	var T, ar, as, at, au, bU, bV, bW, bX, l, av, aw, ax, ay, az, aA int32
	var bY, U, bZ, y, aB, aC, b0, b1, b2, aD, h, b3, aE, b4, aF, b5 int32
	var b6, n, aG, aH, b7, b8, i, b9, ca, cb, cc, cd, V, aI, aJ, aK int32
	var aL, aM, ce, W, cf, aN, aO, aP, aQ, cg, ch, ci, cj, ck, cl, cm int32
	var o, aR, aS, aT, aU, cn, X, aV, co, cp, z, aW, G, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, Y, A, B, cq, cr, cs, H int32
	var a9, ba, bb, ct, Z, bc, cu, cv, u, cw, bd, cx, be, cy, cz, g int32
	var aa, t, I, v, bf, bg, bh, bi, J, bj, bk, bl, bm, bn, bo, p int32
	var bp, c, K, bq, br, bs, C int32
	var cA int64
	_, _ = bz, bF
	ab = 0
	bt = m.G0
	b = bt - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	bu = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	if l3 == ab {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 14616
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 89434
	bD = m.G13
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, F+88888, b)
	a = m.M
c:
	bs = m.G1
	Fn762(m, bs+14597, 168, bs+2085)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		C = c
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		C = c
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		C = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	C = c
	goto e
b:
	bp = m.G1
	Fn762(m, bp+14597, p, bp+2085)
	a = m.M
	c = 0
	goto a
h:
	cw = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[18])))
	cx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if be == 0 {
		goto N
	}
	cy = m.T0[be].(func(*base.Module, int32, int32) int32)(m, j, bd)
	a = m.M
	g = cy
O:
	aa = 0
	if g == aa {
		v = aa
		goto s
	}
	t = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if t == 0 {
		v = aa
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = u
	I = m.Env.PyNumber_InPlaceMultiply(m, t, g)
	a = m.M
	if I != 0 {
		goto P
	}
	v = t
s:
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		goto t
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if g == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	J = 176
	if v == 0 {
		p = J
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		p = J
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		p = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = J
	goto b
Q:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(r)+92))
	P = bL
R:
	s = *(*int32)(unsafe.Add(a, uint32(P)))
	if s == 0 {
		goto S
	}
	bM = m.G5
	if s != bM {
		goto T
	}
S:
	ak = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ak != 0 {
		P = ak
		goto R
	}
	Q = 0
	k = Q
	d = Q
	e = Q
U:
	an = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[19])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[20])))
	bP = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bO, S, bP)
	a = m.M
	if x == 0 {
		goto V
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		f = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
	f = x
u:
	bT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[21])))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	at = *(*int32)(unsafe.Add(a, uint32(ar)+56))
	if at == 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if au == 0 {
		goto v
	}
	bU = m.T0[au].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	l = bU
w:
	if l == 0 {
		Y = f
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	ax = Fn879(m, j, l)
	a = m.M
	if 0 <= ax {
		goto W
	}
	A = 0
	B = l
f:
	Fn748(m, B)
	a = m.M
	Fn748(m, A)
	a = m.M
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = Fn761(m, r, cr)
	a = m.M
	if cs == 0 {
		goto X
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+88))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = a9
	if H == a9 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	Fn764(m, r, d, k, e)
	a = m.M
g:
	ct = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[21])))
	bc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bc {
		c = Z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bc + 1
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[21])))
	c = cv
	goto a
Y:
	ag = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[19])))
	O = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[22])))
	bH = *(*int32)(unsafe.Add(a, uint32(O)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bG, O, bH)
	a = m.M
	if w == 0 {
		goto Z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		u = w
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ah + 1
	u = w
	goto h
aa:
	if q == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
l:
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[18])))
	bC = m.Env.PyObject_HasAttrWithError(m, j, bB)
	a = m.M
	switch bC + 1 {
	case 0:
		p = 175
		goto b
	case 1:
		goto Q
	default:
		goto Y
	}
q:
	if l2 != 1 {
		goto M
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	j = E
	goto l
r:
	bv = m.G1
	bw = Fn860(m, l3, l1+l2<<2, b+64, b+76, l2, L, bv+14616)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bw < 0 {
		goto aa
	}
	if l2 != 0 {
		j = q
		goto l
	}
	if q != 0 {
		j = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 14616
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 89434
	bx = m.G13
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, D+88888, b+32)
	a = m.M
	goto c
L:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto r
Z:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto y
	}
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ai, bJ)
	a = m.M
	if bK != 0 {
		goto ad
	}
	p = 176
	goto b
y:
	aj = Fn774(m, O)
	a = m.M
	if aj != 0 {
		u = aj
		goto h
	}
	p = 176
	goto b
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
T:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al + 1
ae:
	R = *(*int32)(unsafe.Add(a, uint32(s)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
af:
	bN = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	k = s
	d = R
	e = bN
	goto U
X:
	Fn764(m, r, d, k, e)
	a = m.M
	p = 181
	goto b
j:
	A = Y
	B = 0
	goto f
d:
	Y = 0
	goto j
V:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ag
	}
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, ap, bR)
	a = m.M
	if bS == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aq = Fn774(m, S)
	a = m.M
	if aq == 0 {
		goto d
	}
	f = aq
	goto u
v:
	if as == 0 {
		goto ah
	}
	bV = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if bV != 0 {
		bW = Fn779(m, f, T)
		a = m.M
		l = bW
		goto w
	}
ah:
	bX = Fn780(m, f, T)
	a = m.M
	l = bX
	goto w
W:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto z
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if ax != 0 {
		goto A
	}
	aA = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[19])))
	U = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[23])))
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bY, U, bZ)
	a = m.M
	if y == 0 {
		goto ai
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		h = y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
	h = y
B:
	b3 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[24])))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aF == 0 {
		goto aj
	}
	b5 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	n = b5
ak:
	if n != 0 {
		goto al
	}
	A = 0
	B = h
	goto f
C:
	if d == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if e == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto g
A:
	cn = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[25])))
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aV {
		z = X
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aV + 1
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[25])))
	z = cp
am:
	aW = *(*int32)(unsafe.Add(a, uint32(r)+92))
	G = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = k
	if G == 0 {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if e == 0 {
		c = z
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		c = z
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		c = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = z
	goto a
ai:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto an
	}
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aC, b1)
	a = m.M
	if b2 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aD = Fn774(m, U)
	a = m.M
	if aD == 0 {
		goto d
	}
	h = aD
	goto B
aj:
	b6 = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	n = b6
	goto ak
al:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[26])))
	i = m.Env.PyObject_RichCompare(m, n, b8, int32(5))
	a = m.M
	if i == 0 {
		Y = n
		goto j
	}
	b9 = m.G11
	if i == b9 {
		goto E
	}
	ca = m.G12
	if i == ca {
		goto E
	}
	cb = m.G5
	if i != cb {
		goto ao
	}
E:
	cc = m.G11
	V = base.B2i32(i == cc)
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto F
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	aK = 0
	if V < aK {
		A = n
		B = aK
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto G
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	if V == 0 {
		goto C
	}
	ce = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[21])))
	cf = m.G21
	aN = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	if aP == 0 {
		goto H
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if aQ == 0 {
		goto H
	}
	cg = m.G21
	ch = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, cg, W)
	a = m.M
	o = ch
I:
	if o == 0 {
		goto d
	}
	aR = 0
	aS = Fn879(m, j, o)
	a = m.M
	if aS < aR {
		A = o
		B = aR
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto J
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	if aS == 0 {
		goto C
	}
	goto A
ao:
	cd = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	V = cd
	goto ap
H:
	if aO == 0 {
		goto aq
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if ci != 0 {
		cj = m.G21
		ck = Fn779(m, cj, W)
		a = m.M
		o = ck
		goto I
	}
aq:
	cl = m.G21
	cm = Fn780(m, cl, W)
	a = m.M
	o = cm
	goto I
N:
	cz = m.Env.PyObject_GetAttr(m, j, bd)
	a = m.M
	g = cz
	goto O
P:
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		c = I
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = I
	goto a
}
func Fn1448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, b, ah, bu, C, ai, Q, aj, R, ak, bv, bw, S, al, T, am int32
	var D, bx, by, bz, bA, bB, an, U, V, ao, bC, ap, aq, W, o, p int32
	var bD, bE, bF, bG, ar, as, E, bH, X, at, bI, au, av, t, bJ, bK int32
	var aw, ax, ay, az, aA, d, aB, aC, bL, bM, q, Y, Z, aD, bN, bO int32
	var c, u, aE, aF, aG, bP, aH, aa, bQ, aI, bR, bS, h, bT, bU, v int32
	var w, aJ, aK, ab, ac, aL, aM, e, f, F, G, bV, bW, l, aN, H int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, bX, aW, ad, bY, aX, bZ, b0, aY int32
	var g, ae, aZ, b1, b2, b3, a0, b4, b5, b6, x, b7, b8, b9, ca, r int32
	var y, a1, I, a2, a3, z, n, a4, a5, a6, a7, a8, af, a9, s, J int32
	var ba, bb, bc, ag, i, bd, be, bf, bg, j, k, bh, bi, K, bj, bk int32
	var L, bl, bm, A, N, cb, cc, cd, O, bn, bo, P, bp, bq, br, B int32
	var ce, bs int64
	_, _, _ = bz, bJ, cd
	bt = m.G0
	b = bt - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ah = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	ce = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
	if l3 == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto r
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto s
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 25148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 18628
	bx = m.G13
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, D+88888, b)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bp {
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bq
	if bq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	br = m.G1
	Fn1227(m, br+25125, 595, br+1069)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 25148
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 18628
	cb = m.G13
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, N+88888, b+32)
	a = m.M
	goto c
H:
	A = o + 2
	goto a
I:
	A = o + 3
	goto a
f:
	as = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[29])))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[30])))
	if at < 1 {
		goto t
	}
	bI = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bI != 16 {
		goto t
	}
	au = m.G1
	av = at + -1
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[30]))) = av
	t = *(*int32)(unsafe.Add(a, uint32(au+762676+av<<2)+2308))
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(t))) = bs
	bJ = m.Env.PyObject_Init(m, t, E)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	d = t
J:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	aB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aB {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aB + 1
K:
	aC = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[32])))
	q = Fn1218(m, bM, b+64, 1)
	a = m.M
	if q != 0 {
		goto L
	}
	Y = 598
	Z = d
u:
	aD = m.G1
	Fn1227(m, aD+25125, Y, aD+1069)
	a = m.M
	j = 0
	k = Z
b:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto v
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		B = j
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		B = j
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bm
	if bm != 0 {
		B = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = j
	goto e
w:
	an = (2 - l2) & 3
	if an == 0 {
		W = l2
		goto M
	}
	U = l2
	V = b + 56 + l2<<2
	ao = an
N:
	bC = *(*int32)(unsafe.Add(a, uint32(V)))
	if bC == 0 {
		A = U
		goto a
	}
	ap = U + 1
	aq = ao + -1
	if aq != 0 {
		U = ap
		V = V + 4
		ao = aq
		goto N
	}
	W = ap
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = W
	p = b + 56 + W<<2
O:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if bD == 0 {
		A = o
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bE != 0 {
		goto P
	}
	A = o + 1
	goto a
E:
	bA = m.G1
	bB = Fn1354(m, l3, ai, b+64, b+56, l2, C, bA+25148)
	a = m.M
	if bB < 0 {
		goto c
	}
	goto w
r:
	if l2 != 2 {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto f
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bv = m.G1
	bw = Fn1354(m, l3, ai, b+64, b+56, l2, C, bv+25148)
	a = m.M
	if bw < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto s
P:
	bF = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bF == 0 {
		goto H
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bG == 0 {
		goto I
	}
	ar = o + 4
	if ar != 2 {
		o = ar
		p = p + 16
		goto O
	}
	goto f
L:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[31])))
	c = Fn1219(m, q, bO)
	a = m.M
	if c != 0 {
		goto U
	}
	s = q
	J = 598
j:
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	bc = m.G1
	Fn1227(m, bc+25125, J, bc+1069)
	a = m.M
	ag = 0
	if c == ag {
		j = ag
		k = d
		goto b
	}
	i = ag
k:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto y
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if i != 0 {
		goto V
	}
	j = 0
	k = d
	goto b
t:
	bK = *(*int32)(unsafe.Add(a, uint32(E)+152))
	aw = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, E, 0)
	a = m.M
	if aw != 0 {
		d = aw
		goto J
	}
	ax = 595
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		Y = ax
		Z = ay
		goto u
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	Y = ax
	Z = aA
	goto u
U:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	if u == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
W:
	bP = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[33])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aI == 0 {
		goto X
	}
	bR = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, aa, aH)
	a = m.M
	h = bR
Y:
	if h != 0 {
		goto Z
	}
	z = 603
	n = c
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if h == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	a8 = m.G1
	Fn1227(m, a8+25125, z, a8+1069)
	a = m.M
aa:
	i = 0
	goto k
X:
	bS = m.Env.PyObject_GetAttr(m, aa, aH)
	a = m.M
	h = bS
	goto Y
n:
	a9 = m.G1
	Fn1227(m, a9+25125, af, a9+1069)
	a = m.M
	goto aa
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = m.G28
	if bT == bU {
		goto ab
	}
	e = 0
	f = c
	F = b + 64 | 4
	G = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	bW = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[34])))
	if l == 0 {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aN + 1
ad:
	H = m.Env.PyObject_Vectorcall(m, f, F, G, l)
	a = m.M
	if e == 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto p
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if H != 0 {
		goto ae
	}
	af = 600
	goto n
ab:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ + 1
af:
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
ag:
	ab = 2
	ac = b + 64
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		e = w
		f = v
		F = ac
		G = ab
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		e = w
		f = v
		F = ac
		G = ab
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = w
	f = v
	F = ac
	G = ab
	goto o
ac:
	I = 600
	if e == 0 {
		z = I
		n = f
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		z = I
		n = f
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		z = I
		n = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	z = I
	n = f
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	bX = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[35])))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(bY)+76))
	if aX == 0 {
		goto ah
	}
	bZ = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, ad, aW, H)
	a = m.M
	aY = bZ
ai:
	if 0 <= aY {
		goto aj
	}
	af = 605
	goto n
ah:
	b0 = m.Env.PyObject_SetAttr(m, ad, aW, H)
	a = m.M
	aY = b0
	goto ai
aj:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		af = 607
		goto n
	}
	ae = 607
	aZ = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[36])))
	b2 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[37])))
	b3 = m.Env.PyDict_SetItem(m, g, b1, b2)
	a = m.M
	if b3 < 0 {
		s = g
		J = ae
		goto j
	}
	a0 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[38])))
	b5 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[39])))
	b6 = m.Env.PyDict_SetItem(m, g, b4, b5)
	a = m.M
	if b6 < 0 {
		s = g
		J = ae
		goto j
	}
	x = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[40])))
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[41])))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[42])))
	ca = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	r = Fn1222(m, x+616652, b7, d, b8, b9, ca)
	a = m.M
	if r == 0 {
		s = g
		J = ae
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = g
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	if y == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		i = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a1 + 1
	i = r
	goto k
V:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		j = i
		k = d
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		j = i
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = i
	k = d
	goto b
}
func Fn1951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, b, w, bP, T, U, aq, V, bQ, bR, ar, bS, as, bT, at, W int32
	var au, bU, av, bV, aw, X, ax, bW, ay, bX, az, Y, aA, bY, aB, bZ int32
	var aC, Z, aD, b0, aE, b1, aF, aa, b2, x, b3, b4, b5, y, aG, aH int32
	var ab, aI, b6, o, b7, aJ, aK, b8, aL, b9, ca, aM, ac, cb, cc, aN int32
	var z, cd, ce, cf, A, aO, aP, B, aQ, aR, C, aS, aT, D, aU, aV int32
	var E, aW, aX, aY, cg, ch, ad, ci, cj, p, q, ae, af, ag, ah, c int32
	var aZ, ck, a0, a1, r, k, a2, cl, F, a3, a4, a5, a6, a7, a8, a9 int32
	var d, e, ba, cm, ai, cn, s, bb, bc, co, cp, cq, bd, i, cr, cs int32
	var aj, ak, be, bf, bg, bh, l, j, bi, bj, ct, n, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, al, am, G, an, ao, bt, bu, H, I, J, K int32
	var bv, bw, f, g, h, bx, t, L, u, by, bz, bA, bB, N, bC, bD int32
	var O, bE, bF, P, bG, bH, Q, bI, bJ, R, bK, bL, S, bM, bN, v int32
	var ap, cu, cv, cw int64
	_, _ = b5, cf
	bO = m.G0
	b = bO - 128
	m.G0 = b
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	w = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bP
	cu = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	if l3 == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
	}
	if T == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 61430
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 89434
	cd = m.G13
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, z+88888, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	aY = m.G1
	Fn1783(m, aY+61404, 1826, aY+2303)
	a = m.M
	v = 0
d:
	m.G0 = b + 128
	return v
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
I:
	ck = m.G5
	if q == ck {
		goto J
	}
	a0 = 1860
	a1 = m.Env.PyObject_Size(m, c)
	a = m.M
	if a1 != -1 {
		goto K
	}
	f = 0
	g = c
	h = a0
a:
	bx = m.G1
	Fn1783(m, bx+61404, h, bx+2303)
	a = m.M
	t = f
	L = g
	u = 0
L:
	if t == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto u
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bH
	if bH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bK {
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bL
	if bL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		v = u
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		v = u
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		v = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	v = u
	goto d
v:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	if 1073741823 < ad {
		goto M
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ad + 1
M:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	q = p
	ae = p
	af = p
	ag = p
	ah = p
	goto k
w:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ad = ch
	goto v
s:
	if l2 != 1 {
		goto H
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aI {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	b6 = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(b6)))
	if o < 1073741824 {
		goto O
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b7
P:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	b8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	ac = b8
Q:
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cb
	if 1073741823 < ac {
		goto w
	}
	cc = m.G5
	aN = ac + 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = aN
	ad = aN
	goto v
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
t:
	V = 0
	bQ = m.G1
	bR = Fn1888(m, l3, l1+l2<<2, b+96, V, b+64, l2, T, bQ+61430, V)
	a = m.M
	if bR < V {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar != 0 {
		W = ar
		goto R
	}
	bS = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < as {
		goto S
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = as + 1
S:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	W = at
R:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au != 0 {
		X = au
		goto T
	}
	bU = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < av {
		goto U
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = av + 1
U:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	X = aw
T:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax != 0 {
		Y = ax
		goto V
	}
	bW = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ay {
		goto W
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = ay + 1
W:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	Y = az
V:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aA != 0 {
		Z = aA
		goto X
	}
	bY = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aB {
		goto Y
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aB + 1
Y:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	Z = aC
X:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD != 0 {
		aa = aD
		goto Z
	}
	b0 = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aE {
		goto aa
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = aE + 1
aa:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	aa = aF
Z:
	if l2 != 0 {
		q = W
		ae = aa
		af = X
		ag = Y
		ah = Z
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b2 != 0 {
		q = W
		ae = aa
		af = X
		ag = Y
		ah = Z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 61430
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 89434
	b3 = m.G13
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, x+88888, b+32)
	a = m.M
	goto e
G:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	goto t
ac:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = o + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	if o < 1073741822 {
		goto ad
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b9
	goto w
O:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	if o != 1073741823 {
		goto ac
	}
	goto P
ad:
	ca = m.G5
	aM = o + 3
	*(*int32)(unsafe.Add(a, uint32(ca))) = aM
	ac = aM
	goto Q
x:
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		f = I
		g = J
		h = K
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		f = I
		g = J
		h = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	f = I
	g = J
	h = K
	goto a
y:
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	if al == 0 {
		f = am
		g = an
		h = ao
		goto a
	}
	H = al
	I = am
	J = an
	K = ao
	goto x
b:
	ba = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[48])))
	ai = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[49])))
	cn = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ai, cn)
	a = m.M
	if s == 0 {
		goto ae
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		i = s
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb + 1
	i = s
A:
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cs = m.G28
	if cr == cs {
		goto af
	}
	l = i
	j = 0
	bi = b + 96 | 4
	bj = -2147483648
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	ct = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[50])))
	if n == 0 {
		goto ah
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bk + 1
ai:
	bl = m.Env.PyObject_Vectorcall(m, l, bi, bj, n)
	a = m.M
	if j == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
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
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto C
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if bl != 0 {
		t = d
		L = e
		u = bl
		goto L
	}
	f = d
	g = e
	h = 1864
	goto a
J:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		d = a7
		e = c
		goto b
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	d = a9
	e = c
	goto b
K:
	r = m.Env.PyLong_FromSsize_t(m, a1)
	a = m.M
	if r == 0 {
		f = 0
		g = c
		h = a0
		goto a
	}
	k = m.Env.PyList_New(m, int32(1))
	a = m.M
	if k == 0 {
		f = r
		g = c
		h = 1861
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a2 + 1
aj:
	cl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(cl))) = q
	F = m.Env.PyNumber_Add(m, c, k)
	a = m.M
	if F == 0 {
		al = 0
		am = r
		G = k
		an = c
		ao = 1861
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(a5 <= 1073741823) {
		d = r
		e = F
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		d = r
		e = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = r
	e = F
	goto b
ae:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto E
	}
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, bc, cp)
	a = m.M
	if cq != 0 {
		goto ak
	}
	f = d
	g = e
	h = 1864
	goto a
E:
	bd = Fn1799(m, ai)
	a = m.M
	if bd != 0 {
		i = bd
		goto A
	}
	f = d
	g = e
	h = 1864
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < be {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = be + 1
al:
	bf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bf {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bf + 1
am:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	l = aj
	j = ak
	bi = b + 96
	bj = 1
	goto ag
ah:
	bs = 1864
	if j == 0 {
		H = l
		I = d
		J = e
		K = bs
		goto x
	}
	al = l
	am = d
	G = j
	an = e
	ao = bs
	goto y
}
func Fn1987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, b, f, bU, j, C, D, ag, E, bV, bW, ah, bX, ai, bY, aj int32
	var F, ak, bZ, al, b0, am, G, an, b1, ao, b2, ap, H, aq, b3, ar int32
	var b4, as, I, at, b5, au, b6, av, J, aw, b7, ax, b8, ay, K, az int32
	var b9, aA, ca, aB, L, aC, cb, aD, cc, aE, N, aF, cd, aG, ce, aH int32
	var O, aI, cf, aJ, cg, aK, P, aL, ch, aM, ci, aN, Q, cj, k, ck int32
	var cl, cm, l, aO, aP, cn, aQ, co, aR, R, aS, cp, aT, cq, aU, S int32
	var aV, cr, aW, cs, aX, T, aY, ct, aZ, cu, a0, U, a1, cv, a2, cw int32
	var a3, V, a4, cx, a5, cy, a6, W, a7, cz, a8, cA, a9, X, ba, cB int32
	var bb, cC, bc, Y, bd, cD, be, cE, bf, Z, bg, cF, bh, cG, bi, aa int32
	var bj, cH, bk, cI, bl, n, o, p, q, r, s, t, u, v, w, x int32
	var bm, cJ, cK, ab, cL, i, bn, y, cM, cN, cO, z, ac, A, bo, bp int32
	var bq, br, bs, cP, cQ, cR, bt, d, cS, cT, ad, ae, bu, bv, bw, bx int32
	var c, e, by, bz, bA, cU, g, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, af, B, bP, bQ, bR, bS int32
	var h, cV, cW, cX, cY, cZ, c0 int64
	_, _ = cm, cO
	bT = m.G0
	b = bT - 176
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	f = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	cV = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	if l3 == 0 {
		goto i
	}
	j = 0
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < j {
		z = j
		goto c
	}
	if C == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 59863
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 89434
	cM = m.G13
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, y+88888, b)
	a = m.M
	z = 0
c:
	ac = z
q:
	A = *(*int32)(unsafe.Add(a, uint32(b+64+ac)))
	if A == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
d:
	bq = ac + 4
	if bq != 48 {
		ac = bq
		goto q
	}
	br = m.G1
	Fn1783(m, br+59837, 3540, br+2303)
	a = m.M
	bS = 0
r:
	m.G0 = b + 176
	return bS
k:
	af = 0
s:
	B = *(*int32)(unsafe.Add(a, uint32(b+64+af)))
	if B == 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bP {
		goto e
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ
	if bQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
e:
	bR = af + 4
	if bR != 48 {
		af = bR
		goto s
	}
	bS = bO
	goto r
a:
	bN = m.G1
	Fn1783(m, bN+59837, 3587, bN+2303)
	a = m.M
	bO = 0
	goto k
f:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cT = m.G28
	if cS == cT {
		goto t
	}
	c = 0
	e = d
	by = b + 112 | 4
	bz = -2147483648
u:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	bA = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cU
	g = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[59])))
	if g == 0 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bB + 1
w:
	bC = m.Env.PyObject_Vectorcall(m, e, by, bz, g)
	a = m.M
	if c == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if bC == 0 {
		goto a
	}
	bO = bC
	goto k
x:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto y
	}
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, bs, cQ)
	a = m.M
	if cR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	bt = Fn1799(m, ab)
	a = m.M
	if bt == 0 {
		goto a
	}
	d = bt
	goto f
b:
	bm = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cK = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[48])))
	ab = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[60])))
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, cK, ab, cL)
	a = m.M
	if i == 0 {
		goto x
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		d = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bn + 1
	d = i
	goto f
i:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if aO < 1073741824 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
A:
	cn = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aQ {
		goto B
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = aQ + 1
B:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	R = aR
C:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aS != 0 {
		S = aS
		goto D
	}
	cp = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aT {
		goto E
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aT + 1
E:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	S = aU
D:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aV != 0 {
		T = aV
		goto F
	}
	cr = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aW {
		goto G
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aW + 1
G:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	T = aX
F:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aY != 0 {
		U = aY
		goto H
	}
	ct = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aZ {
		goto I
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aZ + 1
I:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	U = a0
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a1 != 0 {
		V = a1
		goto J
	}
	cv = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < a2 {
		goto K
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = a2 + 1
K:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	V = a3
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a4 != 0 {
		W = a4
		goto L
	}
	cx = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < a5 {
		goto M
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = a5 + 1
M:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	W = a6
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a7 != 0 {
		X = a7
		goto N
	}
	cz = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < a8 {
		goto O
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = a8 + 1
O:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	X = a9
N:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ba != 0 {
		Y = ba
		goto P
	}
	cB = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < bb {
		goto Q
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = bb + 1
Q:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	Y = bc
P:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bd != 0 {
		Z = bd
		goto R
	}
	cD = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < be {
		goto S
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = be + 1
S:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	Z = bf
R:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bg != 0 {
		aa = bg
		goto T
	}
	cF = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < bh {
		goto U
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = bh + 1
U:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	aa = bi
T:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bj != 0 {
		n = T
		o = S
		p = U
		q = V
		r = W
		s = R
		t = X
		u = Y
		v = Z
		w = aa
		x = bj
		goto b
	}
	cH = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < bk {
		goto V
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = bk + 1
V:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	n = T
	o = S
	p = U
	q = V
	r = W
	s = R
	t = X
	u = Y
	v = Z
	w = aa
	x = bl
	goto b
j:
	E = 0
	bV = m.G1
	bW = Fn1888(m, l3, l1+l2<<2, b+112, E, b+64, l2, C, bV+59863, E)
	a = m.M
	if bW < E {
		z = j
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah != 0 {
		F = ah
		goto W
	}
	bX = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ai {
		goto X
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ai + 1
X:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	F = aj
W:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak != 0 {
		G = ak
		goto Y
	}
	bZ = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < al {
		goto Z
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = al + 1
Z:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	G = am
Y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an != 0 {
		H = an
		goto aa
	}
	b1 = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ao {
		goto ab
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = ao + 1
ab:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	H = ap
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq != 0 {
		I = aq
		goto ac
	}
	b3 = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ar {
		goto ad
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ar + 1
ad:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	I = as
ac:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if at != 0 {
		J = at
		goto ae
	}
	b5 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < au {
		goto af
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = au + 1
af:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	J = av
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw != 0 {
		K = aw
		goto ag
	}
	b7 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ax {
		goto ah
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ax + 1
ah:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	K = ay
ag:
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if az != 0 {
		L = az
		goto ai
	}
	b9 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aA {
		goto aj
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aA + 1
aj:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	L = aB
ai:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aC != 0 {
		N = aC
		goto ak
	}
	cb = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aD {
		goto al
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = aD + 1
al:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	N = aE
ak:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aF != 0 {
		O = aF
		goto am
	}
	cd = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aG {
		goto an
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aG + 1
an:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	O = aH
am:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI != 0 {
		P = aI
		goto ao
	}
	cf = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aJ {
		goto ap
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = aJ + 1
ap:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	P = aK
ao:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aL != 0 {
		Q = aL
		goto aq
	}
	ch = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aM {
		goto ar
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = aM + 1
ar:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	Q = aN
aq:
	if l2 != 0 {
		n = H
		o = G
		p = I
		q = J
		r = K
		s = F
		t = L
		u = N
		v = O
		w = P
		x = Q
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cj != 0 {
		n = H
		o = G
		p = I
		q = J
		r = K
		s = F
		t = L
		u = N
		v = O
		w = P
		x = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 59863
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	ck = m.G13
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, k+88888, b+32)
	a = m.M
	z = j
	goto c
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(l))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aP != 0 {
		R = aP
		goto C
	}
	goto A
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bu {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bu + 1
at:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bv {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bv + 1
au:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto n
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	c = ae
	e = ad
	by = b + 112
	bz = 1
	goto u
v:
	if c == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, bx, b, X, Y, I, J, Z, K, aa, L, ab, by, bz, ac, bA int32
	var ad, bB, ae, N, af, t, ag, O, bC, u, bD, bE, bF, v, ah, ai int32
	var w, aj, ak, x, al, P, Q, R, am, bG, an, bH, ao, S, y, ap int32
	var g, f, i, bI, bJ, bK, k, bL, aq, ar, as, bM, bN, bO, z, at int32
	var au, A, av, aw, ax, d, ay, az, aA, B, T, bP, bQ, bR, aB, aC int32
	var bS, bT, e, aD, aE, aF, aG, aH, bU, bV, C, aI, U, aJ, aK, aL int32
	var aM, aN, bW, aO, aP, h, bX, aQ, bY, aR, bZ, b0, aS, aT, aU, b1 int32
	var aV, b2, aW, b3, b4, b5, b6, aX, aY, b7, V, b8, o, aZ, a0, b9 int32
	var ca, cb, a1, j, a2, a3, a4, cc, cd, a5, ce, W, cf, a6, cg, ch int32
	var ci, cj, l, p, a7, ck, cl, q, a8, a9, ba, bb, bc, cm, bd, cn int32
	var be, co, cp, bf, bg, bh, bi, cq, bj, cr, cs, bk, bl, bm, bn, D int32
	var E, bo, bp, c, bq, n, F, br, bs, G, bt, bu, H, bv, bw, r int32
	var ct, cu int64
	_, _, _ = bF, bL, bO
	s = 0
	bx = m.G0
	b = bx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	X = m.G1
	ct = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == s {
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
		goto p
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68419
	bL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	aq = k + 4318
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	if l2 < 1 {
		goto G
	}
	ar = 3
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	if l2 < 1 {
		goto I
	}
	as = k + 18628
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	bM = m.G13
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, k+88888, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	ax = m.G1
	Fn2215(m, ax+64926, 747, ax+741)
	a = m.M
	r = 0
c:
	m.G0 = b + 96
	return r
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bs
	if bs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G == 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H == 0 {
		r = n
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		r = n
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		r = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	r = n
	goto c
a:
	bq = m.G1
	Fn2215(m, bq+64926, c, bq+741)
	a = m.M
	n = 0
	goto h
K:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ay + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	az = b + 68
	aA = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[63])))
	T = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[64])))
	if T != bP {
		goto M
	}
	aB = 24
N:
	aC = *(*int32)(unsafe.Add(a, uint32(B+aB)))
	if aC == 0 {
		goto q
	}
	bS = m.T0[aC].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, az, -2147483646, 0)
	a = m.M
	e = bS
O:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	aF = 748
	if e == 0 {
		c = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aG + 1
P:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	C = m.Env.PyObject_VectorcallMethod(m, bV, b+64, int32(-2147483647), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto k
	}
	U = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		aK = U
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ
Q:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if C == 0 {
		c = aF
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	bW = m.G5
	if g != bW {
		goto R
	}
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO != 0 {
		h = aO
		goto l
	}
	c = 749
	goto a
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto K
	}
	bI = m.G1
	bJ = m.G6
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+36336)
	a = m.M
	c = 748
	goto a
m:
	switch l2 + -1 {
	case 0:
		P = 0
		Q = s
		goto t
	case 1:
		ak = s
		goto u
	case 2:
		goto S
	default:
		goto D
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
n:
	by = m.G1
	bz = Fn2322(m, l3, l1+l2<<2, b+64, b+80, l2, I, by+68419)
	a = m.M
	if bz < 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac != 0 {
		N = ac
		goto T
	}
	bA = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ad {
		goto U
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ad + 1
U:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	N = ae
T:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af != 0 {
		O = af
		goto V
	}
	t = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	O = t
V:
	if l2 != 0 {
		g = N
		f = O
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bC != 0 {
		g = N
		f = O
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 89434
	bD = m.G13
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, u+88888, b+32)
	a = m.M
	goto e
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	goto n
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto o
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto p
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	if P != 0 {
		S = P
		goto ab
	}
	bG = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < an {
		goto ac
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = an + 1
ac:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	S = ao
ab:
	if Q != 0 {
		g = S
		f = Q
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ap {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ap + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	g = S
	f = y
	goto d
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	P = x
	Q = ak
	goto t
S:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	ak = w
	goto u
E:
	aq = k + 5029
	goto F
G:
	ar = 1
	goto H
I:
	as = k + 89434
	goto J
q:
	bT = m.Env.PyObject_VectorcallDict(m, B, az, int32(-2147483646), int32(0))
	a = m.M
	e = bT
	goto O
M:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+85)))
	if bQ&8 == 0 {
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)+28))
	aB = bR
	goto N
l:
	bX = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[66])))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bY)+76))
	if aR == 0 {
		goto ag
	}
	bZ = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, d, aQ, h)
	a = m.M
	aS = bZ
ah:
	if 0 <= aS {
		goto ai
	}
	D = 749
	E = h
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		c = D
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		c = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	c = D
	goto a
R:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		h = g
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aP + 1
	h = g
	goto l
ag:
	b0 = m.Env.PyObject_SetAttr(m, d, aQ, h)
	a = m.M
	aS = b0
	goto ah
ai:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	b1 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[67])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if aW == 0 {
		goto ak
	}
	b3 = m.G12
	b4 = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, d, aV, b3)
	a = m.M
	aX = b4
al:
	if 0 <= aX {
		goto am
	}
	c = 750
	goto a
ak:
	b5 = m.G12
	b6 = m.Env.PyObject_SetAttr(m, d, aV, b5)
	a = m.M
	aX = b6
	goto al
am:
	aY = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[68])))
	V = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[69])))
	b8 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, b7, V, b8)
	a = m.M
	if o == 0 {
		goto an
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		j = o
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ + 1
	j = o
w:
	a2 = m.Env.PyObject_IsInstance(m, f, j)
	a = m.M
	if a2 != -1 {
		goto ao
	}
	D = 752
	E = j
	goto aj
an:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto x
	}
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, a0, ca)
	a = m.M
	if cb != 0 {
		goto ap
	}
	c = 752
	goto a
x:
	a1 = Fn2218(m, V)
	a = m.M
	if a1 != 0 {
		j = a1
		goto w
	}
	c = 752
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if a2 == 0 {
		goto z
	}
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[70])))
	a5 = Fn2409(m, f, cd)
	a = m.M
	if 0 <= a5 {
		goto aq
	}
	c = 752
	goto a
ar:
	cm = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[71])))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if be == 0 {
		goto as
	}
	co = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, d, bd, f)
	a = m.M
	bf = co
at:
	if 0 <= bf {
		goto au
	}
	c = 754
	goto a
z:
	ce = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[72])))
	cf = m.G5
	if W == cf {
		goto av
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(a6)+84))
	ch = m.G10
	if a6 == ch {
		goto A
	}
	if cg&268435456 == 0 {
		goto A
	}
av:
	ci = m.Env.PyNumber_Remainder(m, W, f)
	a = m.M
	l = ci
aw:
	p = 753
	if l == 0 {
		c = p
		goto a
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	ck = m.G38
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	q = Fn2205(m, cl, b+68, -2147483647, a7)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if q == 0 {
		c = p
		goto a
	}
	ba = 0
	Fn2252(m, q, ba, ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		c = p
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	if bc != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = p
	goto a
aq:
	if a5 == 0 {
		goto ar
	}
	goto z
A:
	cj = m.Env.PyUnicode_Format(m, W, f)
	a = m.M
	l = cj
	goto aw
as:
	cp = m.Env.PyObject_SetAttr(m, d, bd, f)
	a = m.M
	bf = cp
	goto at
au:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[73])))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[74])))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cq)+76))
	if bj == 0 {
		goto ax
	}
	cr = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, d, bi, bh)
	a = m.M
	bk = cr
ay:
	if 0 <= bk {
		goto az
	}
	c = 755
	goto a
ax:
	cs = m.Env.PyObject_SetAttr(m, d, bi, bh)
	a = m.M
	bk = cs
	goto ay
az:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		n = bl
		goto h
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	n = bn
	goto h
}
func Fn2717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, bi, c, bj, ad, ae, ax, bk, bl, p, D, bm, bn, bo, E, ay int32
	var b, bp, bq, br, bs, az, bt, bu, F, bv, bw, bx, aA, aB, by, q int32
	var bz, bA, aC, bB, G, af, H, bC, bD, bE, bF, ag, aD, bG, I, bH int32
	var bI, aE, bJ, bK, aF, l, bL, bM, bN, aG, bO, r, aH, aI, bP, s int32
	var bQ, ah, bR, bS, bT, bU, bV, aJ, J, ai, K, bW, bX, bY, aj, aK int32
	var bZ, L, b0, aL, b1, aM, h, aN, ak, b2, b3, aO, d, j, t, aP int32
	var b4, u, b5, b6, aQ, b7, N, al, O, b8, b9, ca, cb, am, aR, cc int32
	var P, cd, ce, aS, cf, cg, aT, n, ch, ci, cj, aU, ck, v, aV, aW int32
	var cl, w, cm, an, cn, co, cp, cq, cr, aX, Q, ao, R, cs, ct, cu int32
	var ap, aY, cv, S, cw, aZ, cx, a0, i, a1, aq, cy, cz, a2, e, k int32
	var x, a3, cA, y, cB, cC, a4, cD, T, ar, U, cE, cF, cG, cH, as int32
	var a5, cI, V, cJ, cK, a6, cL, cM, a7, o, cN, cO, cP, a8, cQ, z int32
	var a9, ba, cR, A, cS, at, cT, cU, cV, cW, cX, W, au, X, cY, cZ int32
	var c0, av, bb, c1, Y, c2, bc, c3, bd, f, B, Z, be, aa, ab, bf int32
	var g, ac, bg, bh, C int32
	var c4 int64
	_, _ = bo, bx
	aw = 0
	bi = m.G0
	c = bi - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aw
	bj = m.G1
	c4 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = c4
	if l3 == aw {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto e
	}
	if ad == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 3218
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F + 89434
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, F+88888, c)
	a = m.M
e:
	be = m.G1
	Fn2629(m, be+3211, 165, be+2013)
	a = m.M
	C = 0
j:
	m.G0 = c + 80
	return C
a:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ac == 0 {
		C = g
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bg {
		C = g
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bh
	if bh != 0 {
		C = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	C = g
	goto j
k:
	Fn2616(m, aa)
	a = m.M
	bf = m.G1
	Fn2629(m, bf+3211, ab, bf+2013)
	a = m.M
	g = 0
	goto a
t:
	by = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[77])))
	bz = m.G5
	if q == bz {
		goto u
	}
	bA = m.G11
	if q == b {
		r = bA
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = m.G32
	if aC != bB {
		goto R
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G < af {
		goto S
	}
	H = af
T:
	if H != 0 {
		goto U
	}
	bC = m.G12
	bD = m.G11
	if G == 0 {
		r = bD
		goto g
	}
	d = bC
	j = 0
b:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto V
	}
	if 1073741823 < t {
		goto v
	}
	aP = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	b4 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[79])))
	b5 = m.G5
	if u == b5 {
		goto w
	}
	b6 = m.G11
	if u == b {
		v = b6
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = m.G32
	if aQ != b7 {
		goto W
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+8))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N < al {
		goto X
	}
	O = al
Y:
	if O != 0 {
		goto Z
	}
	b8 = m.G12
	b9 = m.G11
	if N == 0 {
		v = b9
		goto h
	}
	e = b8
	k = 0
c:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto aa
	}
	if 1073741823 < x {
		goto x
	}
	a3 = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	cA = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[80])))
	cB = m.G5
	if y == cB {
		goto y
	}
	cC = m.G11
	if y == b {
		z = cC
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cD = m.G32
	if a4 != cD {
		goto ab
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T < ar {
		goto ac
	}
	U = ar
ad:
	if U != 0 {
		goto ae
	}
	cE = m.G12
	cF = m.G11
	if T == 0 {
		z = cF
		goto i
	}
	f = cE
d:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		g = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
	if B == 1073741823 {
		g = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		g = f
		goto a
	}
	Z = f
z:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	g = Z
	goto a
af:
	if p == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
n:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[76])))
	if bq == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+87)))
	if bs&8 != 0 {
		goto t
	}
	az = 0
	bt = m.G50
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	Fn2686(m, bu, az)
	a = m.M
	aa = az
	ab = 167
	goto k
r:
	if l2 != 1 {
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = E
	b = E
	goto n
s:
	bk = m.G1
	bl = Fn2685(m, l3, l1+l2<<2, c+64, c+76, l2, ad, bk+3218)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bl < 0 {
		goto af
	}
	if l2 != 0 {
		b = p
		goto n
	}
	if p != 0 {
		b = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D + 3218
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D + 89434
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, D+88888, c+32)
	a = m.M
	goto e
P:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ae
	goto s
f:
	aa = 0
	ab = 168
	goto k
o:
	aN = m.G11
	ak = base.B2i32(h == aN)
	if h == aN {
		d = h
		j = ak
		goto b
	}
	b2 = m.G12
	if h == b2 {
		d = h
		j = ak
		goto b
	}
	b3 = m.G5
	if h == b3 {
		d = h
		j = ak
		goto b
	}
	aO = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aO {
		d = h
		j = aO
		goto b
	}
	aa = h
	ab = 168
	goto k
g:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	bP = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[78])))
	bQ = m.G5
	if s == bQ {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bR = m.G27
	if ah == bR {
		goto l
	}
	bS = m.G26
	if ah != bS {
		goto ai
	}
	bT = m.G11
	if b != s {
		goto l
	}
	d = bT
	j = 1
	goto b
B:
	bL = m.G11
	if l == bL {
		goto C
	}
	bM = m.G12
	if l == bM {
		goto C
	}
	bN = m.G5
	if l != bN {
		goto aj
	}
C:
	aG = m.G11
	if l == aG {
		r = aG
		goto g
	}
	h = l
	goto o
u:
	aF = m.Env.PyObject_RichCompare(m, q, b, int32(1))
	a = m.M
	if aF == 0 {
		goto f
	}
	l = aF
	goto B
R:
	bJ = m.G41
	if aC != bJ {
		goto u
	}
	bK = Fn2718(m, q, b)
	a = m.M
	l = bK
	goto B
U:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	ag = bE - bF
	if H < 2 {
		I = ag
		goto D
	}
	if ag != 0 {
		I = ag
		goto D
	}
	aD = 16
	bG = m.Env.Memcmp(m, q+aD, b+aD, H)
	a = m.M
	I = bG
D:
	bH = m.G12
	bI = m.G11
	if I != 0 {
		goto ak
	}
	aE = G - af
al:
	if aE < 1 {
		r = bI
		goto g
	}
	d = bH
	j = 0
	goto b
S:
	H = G
	goto T
ak:
	aE = I
	goto al
aj:
	bO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bO == 0 {
		h = l
		goto o
	}
	r = l
	goto g
l:
	aM = m.Env.PyObject_RichCompare(m, b, s, int32(1))
	a = m.M
	if aM == 0 {
		goto f
	}
	h = aM
	goto o
ai:
	bU = m.G32
	if ah != bU {
		goto l
	}
	bV = m.G11
	aJ = 1
	if b == s {
		d = bV
		j = aJ
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if J < ai {
		goto am
	}
	K = ai
an:
	if K != 0 {
		goto ao
	}
	bW = m.G11
	if J == 0 {
		d = bW
		j = aJ
		goto b
	}
ap:
	b1 = m.G12
	d = b1
	j = 0
	goto b
ao:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	aj = bX - bY
	if K < 2 {
		L = aj
		goto E
	}
	if aj != 0 {
		L = aj
		goto E
	}
	aK = 16
	bZ = m.Env.Memcmp(m, b+aK, s+aK, K)
	a = m.M
	L = bZ
E:
	b0 = m.G11
	if L != 0 {
		goto aq
	}
	aL = J - ai
ar:
	if aL < 1 {
		d = b0
		j = 1
		goto b
	}
	goto ap
am:
	K = J
	goto an
aq:
	aL = L
	goto ar
p:
	a1 = m.G11
	aq = base.B2i32(i == a1)
	if i == a1 {
		e = i
		k = aq
		goto c
	}
	cy = m.G12
	if i == cy {
		e = i
		k = aq
		goto c
	}
	cz = m.G5
	if i == cz {
		e = i
		k = aq
		goto c
	}
	a2 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= a2 {
		e = i
		k = a2
		goto c
	}
	aa = i
	ab = 168
	goto k
h:
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	cl = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[81])))
	cm = m.G5
	if w == cm {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cn = m.G27
	if an == cn {
		goto m
	}
	co = m.G26
	if an != co {
		goto as
	}
	cp = m.G11
	if b != w {
		goto m
	}
	e = cp
	k = 1
	goto c
G:
	ch = m.G11
	if n == ch {
		goto H
	}
	ci = m.G12
	if n == ci {
		goto H
	}
	cj = m.G5
	if n != cj {
		goto at
	}
H:
	aU = m.G11
	if n == aU {
		v = aU
		goto h
	}
	i = n
	goto p
V:
	if 1073741823 < t {
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	if t == 1073741823 {
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t == 0 {
		Z = d
		goto z
	}
	g = d
	goto a
w:
	aT = m.Env.PyObject_RichCompare(m, u, b, int32(1))
	a = m.M
	if aT == 0 {
		goto f
	}
	n = aT
	goto G
W:
	cf = m.G41
	if aQ != cf {
		goto w
	}
	cg = Fn2718(m, u, b)
	a = m.M
	n = cg
	goto G
Z:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	am = ca - cb
	if O < 2 {
		P = am
		goto I
	}
	if am != 0 {
		P = am
		goto I
	}
	aR = 16
	cc = m.Env.Memcmp(m, u+aR, b+aR, O)
	a = m.M
	P = cc
I:
	cd = m.G12
	ce = m.G11
	if P != 0 {
		goto au
	}
	aS = N - al
av:
	if aS < 1 {
		v = ce
		goto h
	}
	e = cd
	k = 0
	goto c
X:
	O = N
	goto Y
au:
	aS = P
	goto av
at:
	ck = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if ck == 0 {
		i = n
		goto p
	}
	v = n
	goto h
m:
	a0 = m.Env.PyObject_RichCompare(m, b, w, int32(1))
	a = m.M
	if a0 == 0 {
		goto f
	}
	i = a0
	goto p
as:
	cq = m.G32
	if an != cq {
		goto m
	}
	cr = m.G11
	aX = 1
	if b == w {
		e = cr
		k = aX
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if Q < ao {
		goto aw
	}
	R = ao
ax:
	if R != 0 {
		goto ay
	}
	cs = m.G11
	if Q == 0 {
		e = cs
		k = aX
		goto c
	}
az:
	cx = m.G12
	e = cx
	k = 0
	goto c
ay:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	ap = ct - cu
	if R < 2 {
		S = ap
		goto J
	}
	if ap != 0 {
		S = ap
		goto J
	}
	aY = 16
	cv = m.Env.Memcmp(m, b+aY, w+aY, R)
	a = m.M
	S = cv
J:
	cw = m.G11
	if S != 0 {
		goto aA
	}
	aZ = Q - ao
aB:
	if aZ < 1 {
		e = cw
		k = 1
		goto c
	}
	goto az
aw:
	R = Q
	goto ax
aA:
	aZ = S
	goto aB
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	cR = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[82])))
	cS = m.G5
	if A == cS {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cT = m.G27
	if at == cT {
		goto q
	}
	cU = m.G26
	if at != cU {
		goto aC
	}
	cV = m.G11
	if b == A {
		f = cV
		goto d
	}
q:
	bd = m.Env.PyObject_RichCompare(m, b, A, int32(1))
	a = m.M
	if bd == 0 {
		goto f
	}
	f = bd
	goto d
L:
	cN = m.G11
	if o == cN {
		goto M
	}
	cO = m.G12
	if o == cO {
		goto M
	}
	cP = m.G5
	if o != cP {
		goto aD
	}
M:
	a8 = m.G11
	if o == a8 {
		z = a8
		goto i
	}
	f = o
	goto d
aa:
	if 1073741823 < x {
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	if x == 1073741823 {
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x == 0 {
		Z = e
		goto z
	}
	g = e
	goto a
y:
	a7 = m.Env.PyObject_RichCompare(m, y, b, int32(1))
	a = m.M
	if a7 == 0 {
		goto f
	}
	o = a7
	goto L
ab:
	cL = m.G41
	if a4 != cL {
		goto y
	}
	cM = Fn2718(m, y, b)
	a = m.M
	o = cM
	goto L
ae:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	as = cG - cH
	if U < 2 {
		V = as
		goto N
	}
	if as != 0 {
		V = as
		goto N
	}
	a5 = 16
	cI = m.Env.Memcmp(m, y+a5, b+a5, U)
	a = m.M
	V = cI
N:
	cJ = m.G12
	cK = m.G11
	if V != 0 {
		goto aE
	}
	a6 = T - ar
aF:
	if a6 < 1 {
		z = cK
		goto i
	}
	f = cJ
	goto d
ac:
	U = T
	goto ad
aE:
	a6 = V
	goto aF
aD:
	cQ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cQ == 0 {
		f = o
		goto d
	}
	z = o
	goto i
aC:
	cW = m.G32
	if at != cW {
		goto q
	}
	cX = m.G11
	if b == A {
		f = cX
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if W < au {
		goto aG
	}
	X = au
aH:
	if X != 0 {
		goto aI
	}
	cY = m.G11
	if W == 0 {
		f = cY
		goto d
	}
aJ:
	c3 = m.G12
	f = c3
	goto d
aI:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	av = cZ - c0
	if X < 2 {
		Y = av
		goto O
	}
	if av != 0 {
		Y = av
		goto O
	}
	bb = 16
	c1 = m.Env.Memcmp(m, b+bb, A+bb, X)
	a = m.M
	Y = c1
O:
	c2 = m.G11
	if Y != 0 {
		goto aK
	}
	bc = W - au
aL:
	if bc < 1 {
		f = c2
		goto d
	}
	goto aJ
aG:
	X = W
	goto aH
aK:
	bc = Y
	goto aL
}
func Fn3685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bp, b, bq, S, T, ad, br, ae, bs, o, K, bt, bu, bv, L int32
	var af, f, ag, bw, U, bx, A, ah, N, by, bz, bA, ai, aj, ak, bB int32
	var bC, bD, al, am, i, bE, an, bF, ao, bG, bH, g, ap, aq, bI, ar int32
	var bJ, as, bK, bL, t, bM, bN, V, W, at, au, av, aw, ax, B, u int32
	var ay, az, c, aA, aB, aC, aD, aE, aF, bO, bP, bQ, bR, aG, aH, aI int32
	var p, aJ, bS, aK, bT, aL, bU, bV, j, aM, bW, X, bX, C, aN, aO int32
	var bY, bZ, b0, aP, k, b1, aQ, b2, aR, b3, b4, q, aS, aT, aU, d int32
	var aV, aW, aX, aY, b5, b6, b7, b8, aZ, a0, r, a1, b9, a2, ca, a3 int32
	var cb, cc, h, a4, cd, Y, ce, D, a5, a6, cf, cg, ch, a7, l, ci int32
	var a8, cj, a9, ck, cl, s, ba, bb, v, bc, bd, be, bf, E, Z, aa int32
	var ab, O, F, P, Q, bg, bh, G, H, I, bi, bj, w, x, y, z int32
	var bk, bl, n, bm, e, R, bn, bo, J int32
	var cm int64
	_, _ = bv, bA
	ac = 0
	bp = m.G0
	b = bp - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	bq = m.G1
	cm = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cm
	if l3 == ac {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 37412
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 89434
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, N+88888, b)
	a = m.M
c:
	am = m.G1
	Fn3477(m, am+37405, 660, am+1979)
	a = m.M
	J = 0
d:
	m.G0 = b + 64
	return J
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		J = e
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bn {
		J = e
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bo
	if bo != 0 {
		J = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	J = e
	goto d
b:
	bm = m.G1
	Fn3477(m, bm+37405, n, bm+1979)
	a = m.M
	e = 0
	goto a
f:
	bE = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[86])))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ao == 0 {
		goto L
	}
	bG = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, i, an)
	a = m.M
	g = bG
M:
	if g != 0 {
		goto N
	}
	G = i
	H = 0
	I = 661
o:
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		w = H
		x = I
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		w = H
		x = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	w = H
	x = I
e:
	if w == 0 {
		n = x
		goto b
	}
	y = w
	z = x
g:
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		n = z
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		n = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = z
	goto b
O:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto p
	}
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, ak, bC)
	a = m.M
	if bD != 0 {
		goto P
	}
	n = 661
	goto b
Q:
	if o == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
h:
	ag = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[84])))
	U = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[85])))
	bx = *(*int32)(unsafe.Add(a, uint32(U)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bw, U, bx)
	a = m.M
	if A == 0 {
		goto O
	}
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		i = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
	i = A
	goto f
m:
	if l2 != 1 {
		goto K
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	f = L
	goto h
n:
	br = m.G1
	ae = 0
	bs = Fn3620(m, l3, l1+l2<<2, b+56, b+52, l2, S, br+37412, ae)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bs < ae {
		goto Q
	}
	if l2 != 0 {
		f = o
		goto h
	}
	if o != 0 {
		f = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 37412
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 89434
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, K+88888, b+32)
	a = m.M
	goto c
J:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto n
p:
	al = Fn3501(m, U)
	a = m.M
	if al != 0 {
		i = al
		goto f
	}
	n = 661
	goto b
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
L:
	bH = m.Env.PyObject_GetAttr(m, i, an)
	a = m.M
	g = bH
	goto M
N:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bI = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[87])))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if as == 0 {
		goto T
	}
	bK = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, ar)
	a = m.M
	t = bK
U:
	if t != 0 {
		goto V
	}
	y = g
	z = 661
	goto g
T:
	bL = m.Env.PyObject_GetAttr(m, f, ar)
	a = m.M
	t = bL
	goto U
V:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bN = m.G28
	if bM == bN {
		goto W
	}
	ax = b + 60
	B = g
	u = 0
	ay = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	az = 0
	c = Fn3502(m, B, ax, ay, az)
	a = m.M
	if u == az {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	if c != 0 {
		goto Y
	}
	n = 661
	goto b
W:
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
Z:
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
aa:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	ax = b + 56
	B = V
	u = W
	ay = 2
	goto X
Y:
	bO = m.G11
	if c == bO {
		goto u
	}
	bP = m.G12
	if c == bP {
		goto u
	}
	bQ = m.G5
	if c != bQ {
		goto ab
	}
u:
	bR = m.G11
	aI = base.B2i32(c == bR)
ac:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI != 0 {
		goto ad
	}
	if 1073741823 < p {
		goto v
	}
	aJ = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bS = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[88])))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aL == 0 {
		goto ae
	}
	bU = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, f, aK)
	a = m.M
	j = bU
af:
	if j != 0 {
		goto ag
	}
	n = 662
	goto b
j:
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto w
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	if O == 0 {
		w = P
		x = Q
		goto e
	}
	G = O
	H = P
	I = Q
	goto o
k:
	O = 0
	F = Z
	P = aa
	Q = ab
	goto j
ab:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aG <= aH {
		aI = aH
		goto ac
	}
	Z = c
	aa = aG
	ab = 661
	goto k
ag:
	aM = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[84])))
	X = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[85])))
	bX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, bW, X, bX)
	a = m.M
	if C == 0 {
		goto ah
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		k = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aN + 1
	k = C
x:
	b1 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[89])))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aR == 0 {
		goto ai
	}
	b3 = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, k, aQ)
	a = m.M
	q = b3
aj:
	aS = 662
	if q == 0 {
		Z = j
		aa = k
		ab = aS
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	d = Fn3686(m, j, q)
	a = m.M
	if d != 0 {
		goto ak
	}
	O = q
	F = j
	P = 0
	Q = aS
	goto j
ad:
	if 1073741823 < p {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	if p == 1073741823 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto a
ae:
	bV = m.Env.PyObject_GetAttr(m, f, aK)
	a = m.M
	j = bV
	goto af
z:
	Z = j
	aa = 0
	ab = 662
	goto k
ah:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto al
	}
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aO, bZ)
	a = m.M
	if b0 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aP = Fn3501(m, X)
	a = m.M
	if aP == 0 {
		goto z
	}
	k = aP
	goto x
ai:
	b4 = m.Env.PyObject_GetAttr(m, k, aQ)
	a = m.M
	q = b4
	goto aj
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	b5 = m.G11
	if d == b5 {
		goto C
	}
	b6 = m.G12
	if d == b6 {
		goto C
	}
	b7 = m.G5
	if d != b7 {
		goto am
	}
C:
	b8 = m.G11
	a0 = base.B2i32(d == b8)
an:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 == 0 {
		goto ao
	}
	if 1073741823 < r {
		goto D
	}
	a1 = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	b9 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[90])))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if a3 == 0 {
		goto ap
	}
	cb = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, f, a2)
	a = m.M
	h = cb
aq:
	if h != 0 {
		goto ar
	}
	n = 663
	goto b
am:
	aZ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aZ {
		a0 = aZ
		goto an
	}
	w = d
	x = 662
	goto e
ar:
	a4 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[84])))
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[85])))
	ce = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cd, Y, ce)
	a = m.M
	if D == 0 {
		goto as
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		l = D
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
	l = D
E:
	ci = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[91])))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a9 == 0 {
		goto at
	}
	ck = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, l, a8)
	a = m.M
	s = ck
au:
	if s != 0 {
		goto av
	}
	G = l
	H = h
	I = 663
	goto o
ao:
	if r <= 1073741823 {
		goto aw
	}
	e = d
	goto a
ap:
	cc = m.Env.PyObject_GetAttr(m, f, a2)
	a = m.M
	h = cc
	goto aq
aw:
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	if r == 1073741823 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		e = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = d
	goto a
as:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto F
	}
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, a6, cg)
	a = m.M
	if ch != 0 {
		goto ax
	}
	y = h
	z = 663
	goto g
F:
	a7 = Fn3501(m, Y)
	a = m.M
	if a7 != 0 {
		l = a7
		goto E
	}
	y = h
	z = 663
	goto g
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
at:
	cl = m.Env.PyObject_GetAttr(m, l, a8)
	a = m.M
	s = cl
	goto au
av:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto G
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	v = Fn3647(m, h, s)
	a = m.M
	if v == 0 {
		O = 0
		F = s
		P = h
		Q = 663
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto I
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
	if E == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E
	if E != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	e = v
	goto a
}
func Fn3719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, c, bs, H, I, ae, J, af, K, ag, L, ah, N, ai, O int32
	var aj, P, ak, Q, al, bt, am, bu, bv, bw, R, an, ao, bx, i, ap int32
	var j, aq, by, ar, bz, as, k, bA, bB, at, bC, bD, bE, bF, au, bG int32
	var bH, av, bI, aw, bJ, ax, l, bK, S, bL, T, ay, U, az, V, aA int32
	var W, aB, X, aC, Y, aD, Z, aE, aa, aF, bM, bN, ab, aG, aH, bO int32
	var n, aI, ac, aJ, bP, aK, bQ, aL, ad, bR, bS, aM, bT, bU, bV, bW int32
	var aN, bX, bY, aO, bZ, aP, b0, aQ, d, b1, aR, aS, b2, b3, b4, e int32
	var f, g, b5, b6, o, p, aT, aU, q, aV, aW, r, aX, aY, s, aZ int32
	var a0, t, a1, a2, u, a3, a4, v, a5, a6, w, a7, a8, a9, x, b7 int32
	var b8, b9, y, ba, bb, z, bc, bd, A, be, bf, B, bg, bh, C, bi int32
	var bj, D, bk, bl, E, bm, bn, F, bo, bp, bq, h int32
	var G, ca, cb, cc, cd int64
	_, _, _ = b1, b4, b9
	br = m.G0
	b = br - 144
	m.G0 = b
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	c = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	ca = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	if l3 == 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto d
	}
	if H == 0 {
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
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 50775
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 18628
	b1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto K
	}
	aR = d + 4318
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 2 {
		goto M
	}
	aS = 8
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	b2 = m.G13
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, d+88888, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if D == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if E == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if F == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	bq = m.G1
	Fn3477(m, bq+50768, 1075, bq+1979)
	a = m.M
	h = 0
c:
	m.G0 = b + 144
	return h
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 50775
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	b7 = m.G13
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, x+88888, b+32)
	a = m.M
	goto d
a:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	o = Fn3720(m, b5, b6, e, g, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u == 0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if w == 0 {
		h = o
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		h = o
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		h = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = o
	goto c
s:
	switch l2 + -2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto O
	default:
		goto J
	}
t:
	bt = m.G1
	am = 0
	bu = Fn3620(m, l3, l1+l2<<2, b+64, b+112, l2, H, bt+50775, am)
	a = m.M
	if bu < am {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bv != 0 {
		goto P
	}
	bw = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[97])))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
P:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao != 0 {
		j = ao
		goto R
	}
	bx = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[97])))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	j = i
R:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aq != 0 {
		k = aq
		goto T
	}
	by = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ar {
		goto U
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ar + 1
U:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	k = as
T:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bA != 0 {
		goto V
	}
	bB = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < at {
		goto W
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = at + 1
W:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bD
V:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bE != 0 {
		goto X
	}
	bF = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < au {
		goto Y
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = au + 1
Y:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bH
X:
	av = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if av != 0 {
		l = av
		goto Z
	}
	bI = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aw {
		goto aa
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aw + 1
aa:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	l = ax
Z:
	if 1 < uint32(l2) {
		e = j
		f = l
		g = k
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bK == 0 {
		a9 = l2
		goto B
	}
	S = l2 + 1
	if S == 2 {
		e = j
		f = l
		g = k
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+112+S<<2)))
	if bL == 0 {
		a9 = S
		goto B
	}
	e = j
	f = l
	g = k
	goto a
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	goto t
v:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	goto u
w:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	goto v
x:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	goto w
y:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	goto x
z:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = K
	goto y
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J
	goto z
I:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	goto A
C:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aF + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	bM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bM != 0 {
		goto al
	}
	bN = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[97])))
	aG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aG {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aG + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
al:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aH != 0 {
		ac = aH
		goto an
	}
	bO = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[97])))
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aI + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	ac = n
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aJ != 0 {
		ad = aJ
		goto ap
	}
	bP = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aK {
		goto aq
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aK + 1
aq:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	ad = aL
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bR != 0 {
		goto ar
	}
	bS = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aM {
		goto as
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aM + 1
as:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
ar:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bV != 0 {
		goto at
	}
	bW = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aN {
		goto au
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aN + 1
au:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
at:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aO != 0 {
		e = ac
		f = aO
		g = ad
		goto a
	}
	bZ = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aP {
		goto av
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aP + 1
av:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	e = ac
	f = aQ
	g = ad
	goto a
D:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aD {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	goto C
E:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aC {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aC + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	goto D
F:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aB {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aB + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	goto E
G:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aA {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	goto F
H:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto G
O:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ay + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	goto H
K:
	aR = d + 5029
	goto L
M:
	aS = 2
	goto N
}
func Fn3745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, c, i, S, d, T, U, V, j, W, X, Y, Z, k, l, aa int32
	var n, o, ab, p, ac, q, ad, r, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, e, ao, s, ap, t, u, v, aq, w, x, ar, as, y, at int32
	var z, A, au, av, B, aw, ax, C, D, ay, E, az, F, aA, G, aB int32
	var H, I, J, aC, K, aD, L, aE, aF, f, aG, aH, N, aI, b int32
	var aJ, aK, O, P, g, aL, h, Q float64
	_ = am
	R = m.G0
	c = R - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = m.G27
	if i != S {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = m.G27
	if d != T {
		goto l
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_mul(aJ, aK))
	a = m.M
	b = U
a:
	m.G0 = c + 16
	return b
d:
	Q = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_ne(Q, float64(0)) != 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N <= 1073741823 {
		goto n
	}
	b = l0
	goto a
k:
	an = m.G26
	if i != an {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = m.G26
	if e != ao {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(s) {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = ap * (1 - s&3)
	if t != 0 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto s
	}
	b = l0
	goto a
l:
	V = m.G26
	if d != V {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = base.F64_convert_i32_s(W * (1 - j&3))
	goto d
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if Y&1 == 0 {
		goto e
	}
	Z = m.G27
	k = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l == 0 {
		goto e
	}
	aa = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = aa
	goto a
u:
	O = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(O, float64(-1)) != 0 {
		h = O
		goto d
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		h = float64(-1)
		goto d
	}
	b = 0
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o == 0 {
		goto b
	}
	ab = m.G43
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ab != p {
		b = p
		goto a
	}
	ac = m.G43
	q = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < q {
		goto b
	}
	ad = m.G43
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = r
	if r != 0 {
		goto b
	}
	ae = m.G43
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 42
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, aj+89279, c)
	a = m.M
	b = 0
	goto a
f:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aH = m.Env.PyFloat_FromDouble(m, base.F64_mul(g, aL))
	a = m.M
	b = aH
	goto a
g:
	aG = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	b = aG
	goto a
o:
	aF = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	b = aF
	goto a
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D == 0 {
		goto c
	}
	ay = m.G43
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ay != E {
		b = E
		goto a
	}
	az = m.G43
	F = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < F {
		goto c
	}
	aA = m.G43
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = G
	if G != 0 {
		goto c
	}
	aB = m.G43
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if H == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(J) {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = aC * (1 - J&3)
	goto g
p:
	av = m.G27
	if e != av {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(B) {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = base.F64_convert_i32_s(aw * (1 - B&3))
	goto f
j:
	at = m.G26
	z = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if z == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto h
	}
	au = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = au
	goto a
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if as&1 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y <= 1073741823 {
		goto x
	}
	b = l1
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(v) {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = aq * (1 - v&3)
	if w != 0 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x <= 1073741823 {
		goto z
	}
	b = l1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
y:
	ar = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(w)*base.I64_extend_i32_s(t))
	a = m.M
	b = ar
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
	b = l1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
	b = l1
	goto a
w:
	P = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(P, float64(-1)) != 0 {
		g = P
		goto f
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		g = float64(-1)
		goto f
	}
	b = 0
	goto a
i:
	L = 0
	aE = m.G1
	Fn3641(m, l0, l1, aE+88804, L)
	a = m.M
	b = L
	goto a
v:
	K = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if K != -1 {
		f = K
		goto g
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		f = -1
		goto g
	}
	b = 0
	goto a
m:
	aI = m.Env.PyFloat_FromDouble(m, base.F64_mul(h, Q))
	a = m.M
	b = aI
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + 1
	b = l0
	goto a
}
func Fn5120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bp, b, H, I, J, U, K, V, L, W, bq, br, X, bs, r int32
	var Y, k, Z, bt, s, aa, l, bu, N, bv, O, bw, P, ab, Q, ac int32
	var R, ad, bx, t, ae, by, u, af, v, bz, bA, bB, h, i, bC, ag int32
	var ah, c, bD, ai, bE, bF, n, aj, ak, bG, bH, bI, bJ, bK, al, bL int32
	var am, bM, an, bN, bO, ao, bP, ap, bQ, aq, bR, bS, ar, bT, as, bU int32
	var at, bV, bW, au, bX, av, bY, aw, bZ, b0, ax, ay, az, aA, b1, aB int32
	var b2, b3, aC, aD, aE, aF, b4, aG, b5, b6, aH, b7, e, b8, aI, b9 int32
	var aJ, ca, cb, aK, aL, aM, cc, f, cd, aN, ce, aO, cf, cg, aP, aQ int32
	var aR, g, ch, aS, ci, aT, cj, ck, aU, aV, aW, aX, aY, aZ, o, p int32
	var a0, a1, d, a2, j, w, a3, a4, x, a5, a6, y, a7, a8, z, a9 int32
	var ba, A, bb, bc, S, B, cl, cm, cn, C, bd, be, D, bf, bg, E int32
	var bh, bi, F, bj, bk, G, bl, bm, bn, q int32
	var bo, co, cp, cq int64
	_, _ = bB, cn
	T = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	H = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	if l3 == T {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 18628
	bz = m.G13
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, v+88888, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	bn = m.G1
	Fn5010(m, bn+64884, 73, bn+1176)
	a = m.M
	q = 0
d:
	m.G0 = b + 128
	return q
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 18628
	cl = m.G13
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, B+88888, b+32)
	a = m.M
	goto e
b:
	bC = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[103])))
	if bD == 0 {
		goto s
	}
	ai = 81
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[114])))
	n = Fn5006(m, bF)
	a = m.M
	if n == 0 {
		d = ai
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bG = m.G5
	if n != bG {
		goto s
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[115])))
	bJ = m.G50
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	al = 0
	Fn5051(m, bK, bI, al, al)
	a = m.M
	d = ai
a:
	a2 = m.G1
	Fn5010(m, a2+64884, d, a2+1176)
	a = m.M
	j = 0
u:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto n
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		q = j
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		q = j
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		q = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = j
	goto d
o:
	if l2 != 3 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ab {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ab + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ad + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	bx = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[101])))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	by = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[102])))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = af + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	h = u
	i = t
	goto b
p:
	bq = m.G1
	br = Fn5114(m, l3, l1+l2<<2, b+64, b+96, l2, I, bq+68419)
	a = m.M
	if br < 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X != 0 {
		k = X
		goto G
	}
	bs = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[101])))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	k = r
G:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z != 0 {
		l = Z
		goto I
	}
	bt = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[102])))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	l = s
I:
	if 2 < uint32(l2) {
		h = l
		i = k
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bu != 0 {
		goto K
	}
	S = l2
	goto j
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	goto p
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto q
z:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	goto r
K:
	N = l2 + 1
	if N == 3 {
		h = l
		i = k
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if bv == 0 {
		S = N
		goto j
	}
	O = l2 + 2
	if O == 3 {
		h = l
		i = k
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+O<<2)))
	if bw == 0 {
		S = O
		goto j
	}
	h = l
	i = k
	goto b
s:
	bL = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[104])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bM)+76))
	if an == 0 {
		goto O
	}
	bN = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, ah)
	a = m.M
	ao = bN
P:
	if 0 <= ao {
		goto Q
	}
	d = 82
	goto a
O:
	bO = m.Env.PyObject_SetAttr(m, c, am, ah)
	a = m.M
	ao = bO
	goto P
Q:
	bP = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[105])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bQ)+76))
	if aq == 0 {
		goto R
	}
	bR = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, ag)
	a = m.M
	ar = bR
S:
	if 0 <= ar {
		goto T
	}
	d = 83
	goto a
R:
	bS = m.Env.PyObject_SetAttr(m, c, ap, ag)
	a = m.M
	ar = bS
	goto S
T:
	bT = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[106])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bU)+76))
	if at == 0 {
		goto U
	}
	bV = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, as, i)
	a = m.M
	au = bV
V:
	if 0 <= au {
		goto W
	}
	d = 84
	goto a
U:
	bW = m.Env.PyObject_SetAttr(m, c, as, i)
	a = m.M
	au = bW
	goto V
W:
	bX = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[107])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bY)+76))
	if aw == 0 {
		goto X
	}
	bZ = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, h)
	a = m.M
	ax = bZ
Y:
	if 0 <= ax {
		goto Z
	}
	d = 85
	goto a
X:
	b0 = m.Env.PyObject_SetAttr(m, c, av, h)
	a = m.M
	ax = b0
	goto Y
Z:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[108])))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[109])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b1)+76))
	if aB == 0 {
		goto aa
	}
	b2 = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, az)
	a = m.M
	aC = b2
ab:
	if 0 <= aC {
		goto ac
	}
	d = 86
	goto a
aa:
	b3 = m.Env.PyObject_SetAttr(m, c, aA, az)
	a = m.M
	aC = b3
	goto ab
ac:
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[108])))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[110])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if aG == 0 {
		goto ad
	}
	b5 = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, aF, aE)
	a = m.M
	aH = b5
ae:
	if 0 <= aH {
		goto af
	}
	d = 87
	goto a
ad:
	b6 = m.Env.PyObject_SetAttr(m, c, aF, aE)
	a = m.M
	aH = b6
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	b7 = m.G41
	e = Fn5017(m, b7, b+68, -2147483648)
	a = m.M
	if e == 0 {
		d = 88
		goto a
	}
	b8 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[111])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aJ == 0 {
		goto ag
	}
	ca = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aI, e)
	a = m.M
	aK = ca
ah:
	if 0 <= aK {
		goto ai
	}
	o = 88
	p = e
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		d = o
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		d = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = o
	goto a
ag:
	cb = m.Env.PyObject_SetAttr(m, c, aI, e)
	a = m.M
	aK = cb
	goto ah
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cc = m.G41
	f = Fn5017(m, cc, b+68, -2147483648)
	a = m.M
	if f == 0 {
		d = 89
		goto a
	}
	cd = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[112])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ce)+76))
	if aO == 0 {
		goto aj
	}
	cf = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, f)
	a = m.M
	aP = cf
ak:
	if 0 <= aP {
		goto al
	}
	o = 89
	p = f
	goto v
aj:
	cg = m.Env.PyObject_SetAttr(m, c, aN, f)
	a = m.M
	aP = cg
	goto ak
al:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g == 0 {
		d = 90
		goto a
	}
	ch = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[113])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if aT == 0 {
		goto am
	}
	cj = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, g)
	a = m.M
	aU = cj
an:
	if 0 <= aU {
		goto ao
	}
	o = 90
	p = g
	goto v
am:
	ck = m.Env.PyObject_SetAttr(m, c, aS, g)
	a = m.M
	aU = ck
	goto an
ao:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		j = aX
		goto u
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	j = aZ
	goto u
}
func Fn5842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b5, d, b6, j, b7, au, b8, b9, ca, cb, cc, cd, ce, r, cf, av int32
	var aw, ax, cg, ch, ay, ci, az, ab, cj, aA, ck, cl, b, cm, aB, aC int32
	var cn, co, cp, cq, cr, aD, ac, cs, aE, aF, ct, cu, cv, cw, aG, cx int32
	var u, aH, aI, aJ, cy, ad, cz, v, aK, aL, aM, aN, cA, ae, cB, w int32
	var aO, aP, cC, cD, cE, aQ, aR, cF, cG, cH, aS, f, cI, aT, af, cJ int32
	var aU, cK, cL, h, aV, aW, aX, cM, aY, ag, cN, aZ, cO, cP, k, cQ int32
	var cR, ah, ai, a0, a1, a2, a3, s, a4, a5, l, cS, n, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, Q, bi, bj, bk, bl, e, cT int32
	var bm, aj, cU, bn, cV, cW, g, cX, bo, ak, cY, bp, cZ, c0, i, c1 int32
	var bq, al, c2, br, c3, c4, o, c5, c6, am, an, bs, bt, bu, bv, p int32
	var bw, bx, t, c7, q, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, x, bM, bN, bO, bP, bQ, ao, ap, aq, ar, as, y, bR int32
	var bS, z, A, B, C, D, bT, bU, E, F, G, H, R, S, T, U int32
	var bV, bW, I, J, K, V, W, X, bX, bY, L, N, Y, Z, bZ, b0 int32
	var O, P, b1, b2, c, at, c8, b3, aa, b4 int32
	var c9, da float64
	b5 = m.G0
	d = b5 - 16
	m.G0 = d
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b6 != 0 {
		b4 = 0
		goto J
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b7 = m.G5
	if l2 == b7 {
		goto K
	}
	au = 65
	if l2 == 0 {
		c = au
		goto a
	}
	b8 = m.G1
	b9 = m.G13
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetString(m, ca, b8+48817)
	a = m.M
	c = au
a:
	at = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c8 == at {
		aa = at
		goto g
	}
	b3 = m.G1
	Fn5837(m)
	a = m.M
	Fn5721(m, b3+31811, c, b3+1313)
	a = m.M
	aa = at
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5731(m, l0)
	a = m.M
	b4 = aa
J:
	m.G0 = d + 16
	return b4
K:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[116])))
	if cc == 0 {
		goto n
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[123])))
	r = Fn5830(m, ce)
	a = m.M
	if r != 0 {
		goto L
	}
	c = 66
	goto a
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		c = P
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b2
	if b2 != 0 {
		c = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = P
	goto a
n:
	ci = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[117])))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aA == 0 {
		goto M
	}
	ck = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, ab, az)
	a = m.M
	b = ck
N:
	if b != 0 {
		goto O
	}
	c = 67
	goto a
L:
	cf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = m.Env.PyObject_IsInstance(m, cf, r)
	a = m.M
	if av == -1 {
		O = r
		P = 66
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if av != 0 {
		goto n
	}
	cg = m.G50
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ay = 0
	Fn5753(m, ch, ay, ay)
	a = m.M
	c = 66
	goto a
M:
	cl = m.Env.PyObject_GetAttr(m, ab, az)
	a = m.M
	b = cl
	goto N
O:
	cm = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[118])))
	if b == aB {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cn = m.G26
	if aC != cn {
		goto P
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if co&-6 != 8 {
		goto Q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = base.B2i32(cp == 204)
q:
	if ac != 0 {
		goto p
	}
Q:
	cs = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[124])))
	if b != aE {
		goto R
	}
	u = 1
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if u != 0 {
		goto c
	}
	aJ = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[119])))
	ad = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[125])))
	cz = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ad, cz)
	a = m.M
	if v == 0 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		e = v
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	e = v
s:
	cT = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[126])))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bn == 0 {
		goto T
	}
	cV = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, aj, bm)
	a = m.M
	g = cV
U:
	if g != 0 {
		goto V
	}
	Y = 69
	Z = e
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bZ {
		c = Y
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0
	if b0 != 0 {
		c = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	c = Y
	goto a
d:
	if N == 0 {
		c = L
		goto a
	}
	Y = L
	Z = N
	goto W
t:
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		L = V
		N = W
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		L = V
		N = W
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	L = V
	N = W
	goto d
e:
	if K == 0 {
		L = I
		N = J
		goto d
	}
	V = I
	W = J
	X = K
	goto t
u:
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		I = R
		J = T
		K = U
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		I = R
		J = T
		K = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = R
	J = T
	K = U
	goto e
f:
	if F == 0 {
		I = E
		J = G
		K = H
		goto e
	}
	R = E
	S = F
	T = G
	U = H
	goto u
i:
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		E = A
		F = B
		G = C
		H = D
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bU
	if bU != 0 {
		E = A
		F = B
		G = C
		H = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	E = A
	F = B
	G = C
	H = D
	goto f
v:
	if y == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		goto j
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if ao == 0 {
		E = ap
		F = aq
		G = ar
		H = as
		goto f
	}
	z = ao
	A = ap
	B = aq
	C = ar
	D = as
	goto i
k:
	cI = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[117])))
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aU == 0 {
		goto X
	}
	cK = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, af, aT)
	a = m.M
	h = cK
Y:
	aV = 0
	aW = 68
	if h != 0 {
		goto Z
	}
	aX = 0
	z = f
	A = aW
	B = aX
	C = aV
	D = aX
	goto i
S:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto w
	}
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, aR, cG)
	a = m.M
	if cH != 0 {
		goto aa
	}
	c = 69
	goto a
c:
	aN = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[119])))
	ae = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	cB = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ae, cB)
	a = m.M
	if w == 0 {
		goto ab
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		f = w
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
	f = w
	goto k
p:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto c
P:
	cq = m.G27
	if aC == cq {
		c9 = *(*float64)(unsafe.Add(a, uint32(b)+8))
		ac = base.F64_eq(c9, float64(204))
		goto q
	}
	cr = m.Env.PyObject_RichCompare(m, b, aB, int32(2))
	a = m.M
	aD = Fn5840(m, cr)
	a = m.M
	if 0 <= aD {
		ac = aD
		goto q
	}
	O = b
	P = 67
	goto h
R:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ct = m.G26
	if aF != ct {
		goto ac
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cu&-6 != 8 {
		u = 0
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = base.B2i32(cx == 304)
	goto b
ac:
	cv = m.G27
	if aF == cv {
		da = *(*float64)(unsafe.Add(a, uint32(b)+8))
		u = base.F64_eq(da, float64(304))
		goto b
	}
	cw = m.Env.PyObject_RichCompare(m, b, aE, int32(2))
	a = m.M
	aG = Fn5840(m, cw)
	a = m.M
	if 0 <= aG {
		u = aG
		goto b
	}
	O = b
	P = 67
	goto h
ab:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto x
	}
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, aP, cD)
	a = m.M
	if cE != 0 {
		goto ad
	}
	c = 68
	goto a
x:
	aQ = Fn5763(m, ae)
	a = m.M
	if aQ != 0 {
		f = aQ
		goto k
	}
	c = 68
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
w:
	aS = Fn5763(m, ad)
	a = m.M
	if aS != 0 {
		e = aS
		goto s
	}
	c = 69
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
X:
	cL = m.Env.PyObject_GetAttr(m, af, aT)
	a = m.M
	h = cL
	goto Y
Z:
	cM = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[121])))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aZ == 0 {
		goto ae
	}
	cO = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, ag, aY)
	a = m.M
	k = cO
af:
	if k != 0 {
		goto ag
	}
	z = f
	A = aW
	B = h
	C = aV
	D = 0
	goto i
ae:
	cP = m.Env.PyObject_GetAttr(m, ag, aY)
	a = m.M
	k = cP
	goto af
ag:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cR = m.G28
	if cQ == cR {
		goto ah
	}
	s = f
	a4 = d + 4
	a5 = -2147483648
	l = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	cS = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[122])))
	if n == 0 {
		bi = s
		bj = h
		bk = k
		bl = l
		goto aj
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a6 + 1
ak:
	a7 = m.Env.PyObject_Vectorcall(m, s, a4, a5, n)
	a = m.M
	if l == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto A
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto B
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	if a7 != 0 {
		aa = a7
		goto g
	}
	Q = 0
	bi = Q
	bj = Q
	bk = Q
	bl = Q
aj:
	ao = bi
	ap = 68
	aq = bj
	ar = 0
	as = bk
	y = bl
	goto v
ah:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a0 + 1
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a1 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a1 + 1
am:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	s = ah
	a4 = d
	a5 = 1
	l = ai
	goto ai
T:
	cW = m.Env.PyObject_GetAttr(m, aj, bm)
	a = m.M
	g = cW
	goto U
V:
	cX = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[117])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if bp == 0 {
		goto an
	}
	cZ = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, ak, bo)
	a = m.M
	i = cZ
ao:
	if i != 0 {
		goto ap
	}
	V = 69
	W = e
	X = g
	goto t
an:
	c0 = m.Env.PyObject_GetAttr(m, ak, bo)
	a = m.M
	i = c0
	goto ao
ap:
	c1 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[121])))
	al = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if br == 0 {
		goto aq
	}
	c3 = m.T0[br].(func(*base.Module, int32, int32) int32)(m, al, bq)
	a = m.M
	o = c3
ar:
	if o != 0 {
		goto as
	}
	R = 69
	S = i
	T = e
	U = g
	goto u
aq:
	c4 = m.Env.PyObject_GetAttr(m, al, bq)
	a = m.M
	o = c4
	goto ar
as:
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c6 = m.G28
	if c5 == c6 {
		goto at
	}
	p = 0
	bw = d | 4
	bx = -2147483647
	t = e
au:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	c7 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[122])))
	if q == 0 {
		bM = p
		bN = i
		bO = t
		bP = g
		bQ = o
		goto av
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = by + 1
aw:
	bz = m.Env.PyObject_Vectorcall(m, t, bw, bx, q)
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
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto D
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bG {
		goto F
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bH
	if bH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bI {
		goto G
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	if bJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if bz != 0 {
		aa = bz
		goto g
	}
	x = 0
	bM = x
	bN = x
	bO = x
	bP = x
	bQ = x
av:
	ao = bM
	ap = 69
	aq = bN
	ar = bO
	as = bP
	y = bQ
	goto v
at:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bs + 1
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bt {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bt + 1
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	p = an
	bw = d
	bx = 2
	t = am
	goto au
}
func Fn6043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bB, b, bC, P, Q, ag, bD, bE, n, C, bF, bG, bH, D, ah int32
	var c, bI, ai, bJ, aj, bK, E, bL, bM, bN, ak, al, bO, r, am, an int32
	var bP, ao, bQ, R, bR, w, ap, aq, bS, bT, bU, ar, g, bV, as, bW int32
	var at, bX, bY, e, au, av, bZ, aw, b0, ax, b1, b2, f, S, ay, b3 int32
	var T, b4, x, az, aA, b5, b6, b7, aB, h, b8, aC, b9, aD, ca, cb int32
	var i, aE, aF, aG, cc, U, cd, y, aH, aI, ce, cf, cg, aJ, j, ch int32
	var aK, ci, aL, cj, ck, d, aM, aN, aO, cl, cm, s, V, aP, aQ, aR int32
	var cn, co, cp, cq, cr, cs, ct, cu, aS, aT, cv, t, u, aU, aV, cw int32
	var cx, W, X, aW, aX, aY, aZ, a0, z, v, a1, l, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, Y, cy, bc, cz, bd, cA, cB, be, F, bf int32
	var cC, bg, cD, bh, cE, cF, Z, bi, aa, bj, G, H, I, J, ab, ac int32
	var ad, bk, bl, K, L, N, bm, bn, o, p, q, bo, bp, bq, br, ae int32
	var bs, bt, bu, k, bv, A, O, bw, bx, by, B int32
	var cG, cH, cI, bz, bA int64
	var cJ float64
	_, _ = bH, bN
	af = 0
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	bC = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	if l3 == af {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 25642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 89434
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, E+88888, b)
	a = m.M
b:
	by = m.G1
	Fn5875(m, by+25602, 206, by+1686)
	a = m.M
	B = 0
d:
	m.G0 = b + 80
	return B
o:
	if r != 0 {
		goto J
	}
	k = 208
a:
	bv = m.G1
	Fn5875(m, bv+25602, k, bv+1686)
	a = m.M
	A = 0
K:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		B = A
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		B = A
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		B = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = A
	goto d
L:
	bO = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	r = bO
	goto o
M:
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
g:
	bI = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[128])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aj == 0 {
		goto L
	}
	bK = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	r = bK
	goto o
m:
	if l2 != 1 {
		goto I
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ah + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	c = D
	goto g
n:
	bD = m.G1
	bE = Fn6007(m, l3, l1+l2<<2, b+64, b+60, l2, P, bD+25642)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bE < 0 {
		goto M
	}
	if l2 != 0 {
		c = n
		goto g
	}
	if n != 0 {
		c = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 25642
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 89434
	bF = m.G13
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, C+88888, b+32)
	a = m.M
	goto b
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto n
J:
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bP = m.G5
	if r != bP {
		goto e
	}
	ao = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[129])))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[130])))
	bR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, R, bR)
	a = m.M
	if w == 0 {
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		g = w
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ap + 1
	g = w
q:
	bV = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[131])))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if at == 0 {
		goto Q
	}
	bX = m.T0[at].(func(*base.Module, int32, int32) int32)(m, g, as)
	a = m.M
	e = bX
R:
	if e == 0 {
		aa = g
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	bZ = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[132])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if ax == 0 {
		goto S
	}
	b1 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	f = b1
T:
	if f != 0 {
		goto U
	}
	S = 0
	K = S
	L = S
	N = S
V:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		o = K
		p = L
		q = N
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		o = K
		p = L
		q = N
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = K
	p = L
	q = N
i:
	if o == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	ae = 209
	if p == 0 {
		k = ae
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		k = ae
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		k = ae
		goto a
	}
	bu = p
W:
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
s:
	k = 209
	goto a
t:
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	if bl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if e == 0 {
		o = ab
		p = ac
		q = ad
		goto i
	}
	K = ab
	L = ac
	N = ad
	goto V
f:
	J = G
	ab = H
	ac = 0
	ad = I
	goto t
h:
	bj = 0
	G = aa
	H = bj
	I = bj
	goto f
v:
	G = f
	H = 0
	I = i
	goto f
X:
	if 1073741823 < F {
		k = Y
		goto a
	}
	bi = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		k = Y
		goto a
	}
	bu = l
	goto W
e:
	cC = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[128])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if bh == 0 {
		goto Y
	}
	cE = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, bg)
	a = m.M
	Z = cE
Z:
	if Z != 0 {
		A = Z
		goto K
	}
	k = 210
	goto a
P:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto aa
	}
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, aq, bT)
	a = m.M
	if bU == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ar = Fn5878(m, R)
	a = m.M
	if ar == 0 {
		goto s
	}
	g = ar
	goto q
Q:
	bY = m.Env.PyObject_GetAttr(m, g, as)
	a = m.M
	e = bY
	goto R
S:
	b2 = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	f = b2
	goto T
U:
	ay = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[129])))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[130])))
	b4 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b3, T, b4)
	a = m.M
	if x == 0 {
		goto ab
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		h = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
	h = x
w:
	b8 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[133])))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aD == 0 {
		goto ac
	}
	ca = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, h, aC)
	a = m.M
	i = ca
ad:
	if i != 0 {
		goto ae
	}
	G = f
	H = h
	I = 0
	goto f
ab:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto af
	}
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aA, b6)
	a = m.M
	if b7 == 0 {
		aa = f
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aB = Fn5878(m, T)
	a = m.M
	if aB == 0 {
		aa = f
		goto h
	}
	h = aB
	goto w
ac:
	cb = m.Env.PyObject_GetAttr(m, h, aC)
	a = m.M
	i = cb
	goto ad
ae:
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
	aG = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[129])))
	U = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[130])))
	cd = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cc, U, cd)
	a = m.M
	if y == 0 {
		goto ag
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		j = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aH + 1
	j = y
y:
	ch = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[134])))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aL == 0 {
		goto ah
	}
	cj = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, j, aK)
	a = m.M
	d = cj
ai:
	if d == 0 {
		G = f
		H = j
		I = i
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = m.G26
	cm = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[135])))
	if aO != cl {
		goto aj
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V&1 == 0 {
		goto ak
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aP {
		u = s
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aP + 1
	u = s
A:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = m.G28
	if cw == cx {
		goto al
	}
	a0 = b + 64 | 4
	z = e
	v = 0
	a1 = -2147483645
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	l = Fn5873(m, z, a0, a1)
	a = m.M
	if v == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	Y = 209
	if l == 0 {
		k = Y
		goto a
	}
	cy = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[128])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cz)+76))
	if bd == 0 {
		goto an
	}
	cA = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, c, bc, l)
	a = m.M
	be = cA
ao:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if be < 0 {
		goto X
	}
	if 1073741823 < F {
		goto e
	}
	bf = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto e
ag:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ap
	}
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aI, cf)
	a = m.M
	if cg == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aJ = Fn5878(m, U)
	a = m.M
	if aJ == 0 {
		goto v
	}
	j = aJ
	goto y
ah:
	ck = m.Env.PyObject_GetAttr(m, j, aK)
	a = m.M
	d = ck
	goto ai
c:
	if t != 0 {
		u = t
		goto A
	}
	J = f
	ab = 0
	ac = d
	ad = i
	goto t
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aQ != 0 {
		goto ar
	}
	aT = aS
as:
	cv = m.Env.PyLong_FromLong(m, aT+16)
	a = m.M
	t = cv
	goto c
aj:
	cs = m.G27
	if aO != cs {
		goto at
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ct = m.Env.PyFloat_FromDouble(m, base.F64_add(cJ, float64(16)))
	a = m.M
	t = ct
	goto c
ak:
	aQ = V & 2
	aR = int32(uint32(V) >> 3)
	if aR == 1 {
		goto aq
	}
	if aR != 2 {
		goto au
	}
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bz = cH<<30 | cI
	if aQ != 0 {
		goto av
	}
	bA = bz
aw:
	cn = m.Env.PyLong_FromLongLong(m, bA+16)
	a = m.M
	t = cn
	goto c
au:
	co = m.G26
	cp = *(*int32)(unsafe.Add(a, uint32(co)+48))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, s, d)
	a = m.M
	t = cr
	goto c
av:
	bA = 0 - bz
	goto aw
at:
	cu = m.Env.PyNumber_Add(m, s, d)
	a = m.M
	t = cu
	goto c
ar:
	aT = 0 - aS
	goto as
al:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aW {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aW + 1
ax:
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aX + 1
ay:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	a0 = b + 64
	z = W
	v = X
	a1 = 4
	goto am
an:
	cB = m.Env.PyObject_SetAttr(m, c, bc, l)
	a = m.M
	be = cB
	goto ao
Y:
	cF = m.Env.PyObject_GetAttr(m, c, bg)
	a = m.M
	Z = cF
	goto Z
}
func Fn7194(m *base.Module) int32 {
	a := m.M
	var ag, b, C, c, w, ah, ai, aj, ak, D, x, al, am, an, ao, E int32
	var s, ap, aq, ar, as, at, au, F, o, av, aw, ax, ay, az, aA, aB int32
	var G, y, aC, aD, aE, aF, aG, H, f, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, I, t, aS, aT, aU, aV, aW, aX, J, h, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, K, i, a8, a9, ba, bb, L, bc int32
	var bd, be, bf, N, j, bg, bh, bi, bj, O, bk, bl, bm, bn, P, u int32
	var bo, bp, bq, br, bs, bt, Q, p, bu, bv, bw, bx, by, bz, R, k int32
	var bA, bB, bC, bD, bE, bF, bG, bH, S, g, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, T, d, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, U, l, cd, ce, cf int32
	var cg, ch, ci, cj, ck, V, n, cl, cm, cn, co, cp, cq, cr, cs, W int32
	var q, ct, cu, cv, cw, cx, cy, cz, X, r, cA, cB, cC, cD, cE, cF int32
	var cG, Y, v, cH, cI, cJ, cK, cL, cM, Z, e, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, aa, ab, ac, A, ad, B, ae, af int32
	var z int32
	var c0, c1, c2 int64
	ag = m.G0
	b = ag - 160
	m.G0 = b
	C = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		z = C
		goto b
	}
	w = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c0
	ah = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[138])))
	aj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[139])))
	ak = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[140])))
	D = Fn7212(m, b+92, b+96, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[141]))) = D
	if D == 0 {
		goto a
	}
	x = m.G1
	c1 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c1
	al = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[138])))
	an = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[139])))
	ao = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[143])))
	E = Fn7212(m, b+88, b+96, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[144]))) = E
	if E == 0 {
		goto a
	}
	s = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[138])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[148])))
	au = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	F = Fn7212(m, b+84, b+96, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150]))) = F
	if F == 0 {
		goto a
	}
	o = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
	G = Fn7212(m, b+80, b+96, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157]))) = G
	if G == 0 {
		goto a
	}
	y = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[138])))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[159])))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[160])))
	H = Fn7212(m, b+76, b+96, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[161]))) = H
	if H == 0 {
		goto a
	}
	f = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	I = Fn7212(m, b+72, b+96, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171]))) = I
	if I == 0 {
		goto a
	}
	t = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[138])))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174])))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[175])))
	J = Fn7212(m, b+68, b+96, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[176]))) = J
	if J == 0 {
		goto a
	}
	h = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	K = Fn7212(m, b+64, b+96, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184]))) = K
	if K == 0 {
		goto a
	}
	i = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb
	L = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190])))
	N = Fn7212(m, b+60, b+96, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[191]))) = N
	if N == 0 {
		goto a
	}
	j = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	bk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	P = Fn7212(m, b+56, b+96, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195]))) = P
	if P == 0 {
		goto a
	}
	u = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[197])))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[198])))
	Q = Fn7212(m, b+52, b+96, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[199]))) = Q
	if Q == 0 {
		goto a
	}
	p = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	c2 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[203])))
	R = Fn7212(m, b+48, b+96, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204]))) = R
	if R == 0 {
		goto a
	}
	k = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[210])))
	S = Fn7212(m, b+44, b+96, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[211]))) = S
	if S == 0 {
		goto a
	}
	g = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bS
	T = Fn7212(m, b+40, b+96, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218]))) = T
	if T == 0 {
		goto a
	}
	d = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	U = Fn7212(m, b+36, b+96, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231]))) = U
	if U == 0 {
		goto a
	}
	l = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[234])))
	ck = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[235])))
	V = Fn7212(m, b+32, b+96, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[236]))) = V
	if V == 0 {
		goto a
	}
	n = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[138])))
	cr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[238])))
	cs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[239])))
	W = Fn7212(m, b+28, b+96, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[240]))) = W
	if W == 0 {
		goto a
	}
	q = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[138])))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[243])))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[244])))
	X = Fn7212(m, b+24, b+96, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[245]))) = X
	if X == 0 {
		goto a
	}
	r = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	cF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[247])))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[248])))
	Y = Fn7212(m, b+20, b+96, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[249]))) = Y
	if Y == 0 {
		goto a
	}
	v = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[138])))
	cL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[251])))
	cM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[252])))
	Z = Fn7212(m, b+16, b+96, cK, cL, cM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[253]))) = Z
	if Z == 0 {
		goto a
	}
	e = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
	aa = Fn7212(m, b+12, b+96, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260]))) = aa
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
	A = 0
	if ac == A {
		af = A
		goto c
	}
	z = A
b:
	m.G0 = b + 160
	return z
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = af
	goto b
a:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		z = C
		goto b
	}
	B = -1
	ae = ad + B
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		z = B
		goto b
	}
	af = B
	goto c
}
func Fn7295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, b, j, U, an, V, W, ao, X, ap, aq, bP, bQ, ar, F, as int32
	var G, at, Y, Z, au, H, av, q, bR, aw, ax, ay, bS, bT, bU, I int32
	var az, aA, J, aB, aC, aD, aE, aF, t, u, aG, K, aa, aH, bV, aI int32
	var aJ, v, bW, ab, bX, aK, aL, aM, aN, aO, c, aP, aQ, aR, bY, ac int32
	var bZ, w, aS, b0, aT, aU, b1, b2, b3, ad, b4, ae, x, aV, aW, aX int32
	var af, aY, aZ, ag, a0, b5, a1, b6, L, N, b7, n, b8, b9, d, y int32
	var a2, a3, a4, ca, cb, z, A, a5, a6, ah, ai, a7, a8, O, p, o int32
	var P, cc, a9, ba, bb, bc, bd, aj, be, bf, bg, bh, k, B, cd, ce int32
	var cf, cg, l, ch, bi, ak, ci, bj, cj, ck, e, r, bk, cl, bl, al int32
	var cm, bm, cn, co, s, cp, cq, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, am, bx, by, bz, f, g, h, i, bA, C, Q, D, R, bB, bC int32
	var bD, bE, bF, bG, S, bH, bI, T, bJ, bK, bL, bM, E int32
	var bN int64
	_, _, _ = bR, bU, bW
	bO = m.G0
	b = bO - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto F
	}
	E = 0
d:
	m.G0 = b + 48
	return E
F:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == U {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V <= -1 {
		goto b
	}
	if V == 0 {
		goto p
	}
	switch l2 + -1 {
	case 0:
		goto q
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 42319
	bR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	aw = q + 4318
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 1 {
		goto K
	}
	ax = 2
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if l2 < 1 {
		goto M
	}
	ay = q + 18628
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, q+88888, b)
	a = m.M
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if J == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	aF = m.G1
	Fn7211(m, aF+42303, 148, aF+2436)
	a = m.M
	E = 0
	goto d
g:
	aG = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[261])))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[262])))
	if aH < 1 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if bV != 16 {
		goto s
	}
	aI = m.G1
	aJ = aH + -1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[262]))) = aJ
	v = *(*int32)(unsafe.Add(a, uint32(aI+814148+aJ<<2)+1084))
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(v))) = bN
	bW = m.Env.PyObject_Init(m, v, K)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	c = v
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	aP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aP {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aP + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ + 1
Q:
	aR = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[263])))
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[264])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bY, ac, bZ)
	a = m.M
	if w == 0 {
		goto R
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if aS < 1073741824 {
		goto S
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b0 == w {
		goto h
	}
t:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if b5 != 0 {
		goto T
	}
	k = 0
c:
	B = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[266])))
	ce = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[267])))
	cf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[263])))
	cg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[144])))
	l = Fn7203(m, B+706032, 0, cd, c, ce, cf, cg)
	a = m.M
	if l != 0 {
		goto U
	}
	f = 0
	g = k
	h = c
	i = 155
a:
	bA = m.G1
	Fn7211(m, bA+42303, i, bA+2436)
	a = m.M
	C = f
	Q = 0
	D = g
	R = h
V:
	if D == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	if C == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bF {
		goto u
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if T == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= bL {
		E = Q
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		E = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	E = Q
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	u = t
	goto g
W:
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
p:
	switch l2 + -1 {
	case 0:
		Y = U
		goto v
	case 1:
		goto X
	default:
		goto H
	}
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	aq = 0
	bP = m.G1
	bQ = Fn7273(m, l3, l1+l2<<2, b+36, j, b+24, aq, V, bP+42319, 1)
	a = m.M
	if bQ < aq {
		goto W
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ar != 0 {
		u = ar
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(an)+8))
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < as {
		t = F
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = as + 1
	t = F
	goto e
G:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	goto q
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	if Y != 0 {
		u = Y
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(an)+8))
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		t = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = av + 1
	t = H
	goto e
X:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	Y = G
	goto v
I:
	aw = q + 5029
	goto J
K:
	ax = 1
	goto L
M:
	ay = q + 89434
	goto N
s:
	ab = 0
	bX = *(*int32)(unsafe.Add(a, uint32(K)+152))
	aK = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, K, ab)
	a = m.M
	if aK != 0 {
		c = aK
		goto O
	}
	aL = 148
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if !(aN <= 1073741823) {
		f = 0
		g = ab
		h = aM
		i = aL
		goto a
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	f = 0
	g = ab
	h = aO
	i = aL
	goto a
ac:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		f = l
		g = k
		h = c
		i = r
		goto a
	}
	am = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		by = am
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		f = l
		g = k
		h = c
		i = r
		goto a
	}
	by = bx
ad:
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		f = l
		g = k
		h = c
		i = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = l
	g = k
	h = c
	i = r
	goto a
ae:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if bu <= 1073741823 {
		goto af
	}
	f = N
	g = 0
	h = c
	i = L
	goto a
w:
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	k = bg
	goto c
x:
	a0 = 0
	f = a0
	g = a0
	h = c
	i = 149
	goto a
h:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
ag:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	aY = *(*int32)(unsafe.Add(a, uint32(af)))
	if aY <= 1073741823 {
		goto ah
	}
	k = 0
	goto c
y:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1073741823 < ae {
		goto z
	}
	aW = ae + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	if aV != x {
		goto t
	}
	goto h
R:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto ai
	}
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aU, b2)
	a = m.M
	if b3 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	ad = Fn7214(m, ac)
	a = m.M
	if ad == 0 {
		goto x
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = b4
	x = ad
	goto y
S:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	ae = aT
	x = w
	goto y
z:
	if aV != x {
		goto t
	}
	goto h
ah:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = aZ
	ag = 0
	if aZ == ag {
		bg = ag
		bh = af
		goto w
	}
	k = ag
	goto c
T:
	a1 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b6
	L = 152
	N = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[265])))
	n = Fn7200(m, b7, b+36, 1)
	a = m.M
	if n == 0 {
		f = N
		g = 0
		h = c
		i = L
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[187])))
	d = Fn7288(m, n, b9)
	a = m.M
	if d == 0 {
		goto ae
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	if y == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
aj:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = m.G28
	if ca == cb {
		goto ak
	}
	O = b + 40
	p = d
	o = 0
	P = -2147483646
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cc
	a9 = Fn7206(m, p, O, P)
	a = m.M
	if o == 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if a9 != 0 {
		goto al
	}
	f = 0
	g = d
	h = c
	i = 153
	goto a
ak:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a5 + 1
am:
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a6 + 1
an:
	ah = 3
	ai = b + 36
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		O = ai
		p = z
		o = A
		P = ah
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		O = ai
		p = z
		o = A
		P = ah
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = ai
	p = z
	o = A
	P = ah
	goto n
al:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a9
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < be {
		k = d
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bf
	if bf != 0 {
		k = d
		goto c
	}
	bg = d
	bh = aj
	goto w
U:
	ch = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[163])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if bj == 0 {
		goto ao
	}
	cj = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, ak, bi)
	a = m.M
	e = cj
ap:
	r = 168
	if e == 0 {
		f = l
		g = k
		h = c
		i = r
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bk + 1
aq:
	cl = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[172])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if bm == 0 {
		goto ar
	}
	cn = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, al, bl)
	a = m.M
	s = cn
as:
	if s == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	bn = m.Env.PyObject_VectorcallMethod(m, cq, b+36, int32(-2147483645), int32(0))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if bn == 0 {
		f = l
		g = k
		h = c
		i = r
		goto a
	}
	C = l
	Q = bn
	D = k
	R = c
	goto V
ao:
	ck = m.Env.PyObject_GetAttr(m, ak, bi)
	a = m.M
	e = ck
	goto ap
ar:
	co = m.Env.PyObject_GetAttr(m, al, bl)
	a = m.M
	s = co
	goto as
af:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		f = N
		g = 0
		h = c
		i = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = N
	g = 0
	h = c
	i = L
	goto a
}
func Fn7443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bL, d, aq, bM, aa, bN, A, ar, as, bO, bP, bQ, at, i, bR, au int32
	var bS, av, bT, bU, v, K, aw, ax, L, bV, bW, ay, az, B, aA, aB int32
	var c, aC, aD, aE, bX, ab, bY, C, aF, aG, bZ, b0, b1, aH, j, b2 int32
	var aI, b3, aJ, b4, b5, b, ac, aK, aL, aM, aN, b6, ad, b7, D, aO int32
	var aP, b8, b9, ca, aQ, k, cb, aR, cc, aS, cd, ce, f, z, N, aT int32
	var aU, ae, cf, aV, aW, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var O, cr, P, af, aX, e, aY, cs, ag, ct, E, aZ, a0, cu, cv, cw int32
	var a1, l, cx, a2, cy, a3, cz, cA, g, a4, a5, ah, cB, a6, a7, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, Q, cN, R, ai, a8, h int32
	var aj, cO, a9, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, S, n int32
	var ba, bb, c0, bc, c1, c2, c3, bd, ak, al, am, an, be, F, bf, bg int32
	var bh, bi, bj, bk, bl, c4, c5, bm, bn, bo, bp, bq, br, bs, bt, ao int32
	var bu, bv, bw, bx, p, q, r, o, s, t, u, by, bz, T, U, V int32
	var W, X, Y, bA, bB, w, x, G, Z, y, bC, bD, bE, bF, bG, bH int32
	var bI, ap, H, I, bJ, bK, J int32
	bL = m.G0
	d = bL - 48
	m.G0 = d
	aq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[269])))
	aa = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[270])))
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bM, aa, bN)
	a = m.M
	if A == 0 {
		goto L
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		i = A
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ar + 1
	i = A
l:
	bR = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[271])))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if av == 0 {
		goto M
	}
	bT = m.T0[av].(func(*base.Module, int32, int32) int32)(m, i, au)
	a = m.M
	v = bT
N:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if v == 0 {
		goto O
	}
	if 1073741823 < K {
		goto m
	}
	aw = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	ax = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[272])))
	bV = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[273])))
	bW = m.Env.PyObject_GetOptionalAttr(m, v, bV, d+16)
	a = m.M
	if bW != 0 {
		goto P
	}
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		c = L
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
	c = L
n:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	aE = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[269])))
	ab = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[274])))
	bY = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, bX, ab, bY)
	a = m.M
	if C == 0 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		j = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aF + 1
	j = C
p:
	b2 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[275])))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aJ == 0 {
		goto R
	}
	b4 = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, j, aI)
	a = m.M
	b = b4
S:
	if b != 0 {
		goto T
	}
	ac = 0
	T = j
	U = ac
	V = ac
	W = c
	X = 350
	Y = ac
U:
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		w = U
		x = V
		G = W
		Z = X
		y = Y
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		w = U
		x = V
		G = W
		Z = X
		y = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	w = U
	x = V
	G = W
	Z = X
	y = Y
e:
	if x == 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	if w == 0 {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if y == 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	bI = m.G1
	Fn7350(m, bI+50220, Z, bI+2462)
	a = m.M
	ap = 0
	if G == ap {
		J = ap
		goto c
	}
	H = ap
	I = G
q:
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		J = H
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	if bK != 0 {
		J = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = H
c:
	m.G0 = d + 48
	return J
a:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if p == 0 {
		w = q
		x = r
		G = s
		Z = t
		y = u
		goto e
	}
	T = p
	U = q
	V = r
	W = s
	X = t
	Y = u
	goto U
b:
	aB = m.G1
	Fn7350(m, aB+50220, 349, aB+2462)
	a = m.M
	J = 0
	goto c
L:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto V
	}
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, as, bP)
	a = m.M
	if bQ == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	at = Fn7352(m, aa)
	a = m.M
	if at == 0 {
		goto b
	}
	i = at
	goto l
M:
	bU = m.Env.PyObject_GetAttr(m, i, au)
	a = m.M
	v = bU
	goto N
O:
	if 1073741823 < K {
		goto b
	}
	aA = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
P:
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if az != 0 {
		c = az
		goto n
	}
	B = 0
	p = B
	q = B
	r = B
	o = v
	s = B
	t = 349
	u = B
	goto a
s:
	p = bv
	q = bw
	r = b
	o = b
	s = c
	t = bx
	u = 0
	goto a
t:
	bu = 0
	bv = bu
	bw = bu
	bx = 352
	goto s
i:
	p = ao
	q = 0
	r = b
	o = b
	s = c
	t = z
	u = N
	goto a
d:
	bt = m.G1
	Fn7350(m, bt+50220, 350, bt+2462)
	a = m.M
	H = 0
	I = c
	goto q
Q:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto W
	}
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aG, b0)
	a = m.M
	if b1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aH = Fn7352(m, ab)
	a = m.M
	if aH == 0 {
		goto d
	}
	j = aH
	goto p
R:
	b5 = m.Env.PyObject_GetAttr(m, j, aI)
	a = m.M
	b = b5
	goto S
T:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aM {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 1
X:
	aN = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[269])))
	ad = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[270])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, b6, ad, b7)
	a = m.M
	if D == 0 {
		goto Y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		k = D
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aO + 1
	k = D
v:
	cb = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[276])))
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aS == 0 {
		goto Z
	}
	cd = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, k, aR)
	a = m.M
	f = cd
aa:
	z = 352
	N = 0
	if f == N {
		ao = k
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = m.G10
	if ae != cf {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if aV <= 1073741823 {
		goto ac
	}
	e = f
j:
	aY = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[269])))
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[270])))
	ct = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cs, ag, ct)
	a = m.M
	if E == 0 {
		goto ad
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		l = E
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ + 1
	l = E
x:
	cx = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[277])))
	cy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if a3 == 0 {
		goto ae
	}
	cz = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, l, a2)
	a = m.M
	g = cz
af:
	if g != 0 {
		goto ag
	}
	p = e
	q = l
	r = b
	o = b
	s = c
	t = z
	u = N
	goto a
Y:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ah
	}
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aP, b9)
	a = m.M
	if ca == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aQ = Fn7352(m, ad)
	a = m.M
	if aQ == 0 {
		goto t
	}
	k = aQ
	goto v
Z:
	ce = m.Env.PyObject_GetAttr(m, k, aR)
	a = m.M
	f = ce
	goto aa
y:
	if 1073741823 < af {
		e = P
		goto j
	}
	aX = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		e = P
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = P
	goto j
ab:
	cg = m.G26
	if ae != cg {
		goto ai
	}
	ch = m.G26
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+44))
	cj = m.T0[ci].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	O = cj
z:
	if O != 0 {
		goto aj
	}
	bv = 0
	bw = f
	bx = z
	goto s
ac:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	P = f
	af = aW
	goto y
ai:
	ck = m.G27
	if ae == ck {
		cl = m.G27
		cm = *(*int32)(unsafe.Add(a, uint32(cl)+44))
		cn = m.T0[cm].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		O = cn
		goto z
	}
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[278])))
	cq = m.Env.PyObject_Format(m, f, cp)
	a = m.M
	O = cq
	goto z
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	P = O
	af = cr
	goto y
ad:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto ak
	}
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, a0, cv)
	a = m.M
	if cw == 0 {
		ao = e
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	a1 = Fn7352(m, ag)
	a = m.M
	if a1 == 0 {
		ao = e
		goto i
	}
	l = a1
	goto x
ae:
	cA = m.Env.PyObject_GetAttr(m, l, a2)
	a = m.M
	g = cA
	goto af
ag:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cB = m.G10
	if ah != cB {
		goto al
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a6 <= 1073741823 {
		goto am
	}
	h = g
k:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = m.G10
	if aj != cO {
		goto an
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		n = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
	n = c
B:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bb
	c0 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ak = 25
	al = 31
	am = 2
	an = 7
	be = *(*int32)(unsafe.Add(a, uint32(n)+16))
	F = Fn7344(m, d+16, 6, c1+c2+c3+17, bd<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(bd)>>(uint(am)%32))&an|(bc<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(bc)>>(uint(am)%32))&an)|(be<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(be)>>(uint(am)%32))&an))
	a = m.M
	if F != 0 {
		goto ao
	}
	p = e
	q = h
	r = b
	o = b
	s = c
	t = z
	u = n
	goto a
C:
	if 1073741823 < ai {
		h = R
		goto k
	}
	a8 = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		h = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = R
	goto k
al:
	cC = m.G26
	if ah != cC {
		goto ap
	}
	cD = m.G26
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+44))
	cF = m.T0[cE].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	Q = cF
D:
	if Q != 0 {
		goto aq
	}
	p = e
	q = 0
	r = b
	o = b
	s = c
	t = z
	u = g
	goto a
am:
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	R = g
	ai = a7
	goto C
ap:
	cG = m.G27
	if ah == cG {
		cH = m.G27
		cI = *(*int32)(unsafe.Add(a, uint32(cH)+44))
		cJ = m.T0[cI].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		Q = cJ
		goto D
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[278])))
	cM = m.Env.PyObject_Format(m, g, cL)
	a = m.M
	Q = cM
	goto D
aq:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	R = Q
	ai = cN
	goto C
an:
	cP = m.G26
	if aj != cP {
		goto ar
	}
	cQ = m.G26
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+44))
	cS = m.T0[cR].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	S = cS
E:
	if S != 0 {
		n = S
		goto B
	}
	p = e
	q = h
	r = b
	o = b
	s = c
	t = z
	u = N
	goto a
ar:
	cT = m.G27
	if aj == cT {
		cU = m.G27
		cV = *(*int32)(unsafe.Add(a, uint32(cU)+44))
		cW = m.T0[cV].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		S = cW
		goto E
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[278])))
	cZ = m.Env.PyObject_Format(m, c, cY)
	a = m.M
	S = cZ
	goto E
ao:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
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
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	bl = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	bm = m.Env.PyObject_VectorcallMethod(m, c5, d+4, int32(-2147483645), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
I:
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < br {
		goto K
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	if bs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
K:
	if bm != 0 {
		H = bm
		I = c
		goto q
	}
	goto d
	goto d
}
func Fn7742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, bz, b, J, K, L, ah, N, ai, O, aj, P, ak, Q, al, bA int32
	var bB, am, bC, an, bD, ao, l, ap, bE, aq, bF, ar, n, bG, R, bH int32
	var S, bI, t, as, at, u, au, T, U, V, av, W, aw, X, ax, bJ int32
	var ay, bK, az, Y, bL, aA, bM, aB, o, bN, aC, aD, bO, bP, bQ, c int32
	var i, bR, bS, bT, g, bU, bV, bW, aE, aF, Z, aG, aH, bX, h, aI int32
	var bY, bZ, v, aJ, aK, aL, aM, aN, aO, aP, b0, aa, b1, p, aQ, aR int32
	var b2, b3, b4, aS, d, b5, aT, b6, aU, b7, b8, e, ab, aV, b9, ca int32
	var ac, ad, aW, aX, aY, aZ, j, a0, q, a1, cb, cc, w, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, ae, af, x, bb, f, bc, k, y, bd, be int32
	var z, bf, bg, A, bh, bi, B, bj, bk, C, bl, bm, ag, D, cd, ce int32
	var cf, E, bn, bo, F, bp, bq, G, br, bs, H, bt, bu, I, bv, bw int32
	var bx, r int32
	var by, cg, ch, ci int64
	_, _, _ = bN, bQ, cf
	s = 0
	bz = m.G0
	b = bz - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	J = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	if l3 == s {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto f
	}
	if K == 0 {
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
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 28864
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	bN = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto L
	}
	aC = o + 4318
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 3 {
		goto N
	}
	aD = 5
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bO = m.G13
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, o+88888, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bx = m.G1
	Fn7499(m, bx+28836, 1037, bx+2191)
	a = m.M
	r = 0
d:
	m.G0 = b + 128
	return r
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 28864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 18628
	cd = m.G13
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, D+88888, b+32)
	a = m.M
	goto f
b:
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c == bR {
		goto x
	}
	bU = m.G12
	if c == bU {
		goto x
	}
	bV = m.G5
	if c != bV {
		goto P
	}
x:
	bW = m.G11
	aF = base.B2i32(c == bW)
Q:
	if aF == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		aH = Z
		goto R
	}
	aG = Z + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	aH = aG
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bX = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[286])))
	if h == 0 {
		goto S
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
T:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[287])))
	v = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483646), h)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if v != 0 {
		goto U
	}
	f = 1040
a:
	bc = m.G1
	Fn7499(m, bc+28836, f, bc+2191)
	a = m.M
	k = 0
A:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		r = k
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		r = k
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		r = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = k
	goto d
r:
	switch l2 + -3 {
	case 0:
		T = s
		U = 0
		goto B
	case 1:
		at = s
		goto C
	case 2:
		goto V
	default:
		goto K
	}
s:
	bA = m.G1
	bB = Fn7624(m, l3, l1+l2<<2, b+64, b+96, l2, K, bA+28864)
	a = m.M
	if bB < 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		l = am
		goto W
	}
	bC = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < an {
		goto X
	}
	bD = m.G12
	*(*int32)(unsafe.Add(a, uint32(bD))) = an + 1
X:
	ao = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	l = ao
W:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ap != 0 {
		n = ap
		goto Y
	}
	bE = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto Z
	}
	bF = m.G11
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
Z:
	ar = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	n = ar
Y:
	if 2 < uint32(l2) {
		c = n
		i = l
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bG != 0 {
		goto aa
	}
	ag = l2
	goto k
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto t
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto u
w:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto v
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto w
aa:
	R = l2 + 1
	if R == 3 {
		c = n
		i = l
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bH == 0 {
		ag = R
		goto k
	}
	S = l2 + 2
	if S == 3 {
		c = n
		i = l
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bI == 0 {
		ag = S
		goto k
	}
	c = n
	i = l
	goto b
B:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if U != 0 {
		Y = U
		goto aj
	}
	bJ = m.G12
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ay {
		goto ak
	}
	bK = m.G12
	*(*int32)(unsafe.Add(a, uint32(bK))) = ay + 1
ak:
	az = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	Y = az
aj:
	if T != 0 {
		c = T
		i = Y
		goto b
	}
	bL = m.G11
	aA = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aA {
		goto al
	}
	bM = m.G11
	*(*int32)(unsafe.Add(a, uint32(bM))) = aA + 1
al:
	aB = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	c = aB
	i = Y
	goto b
C:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	T = at
	U = u
	goto B
V:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	at = t
	goto C
L:
	aC = o + 5029
	goto M
N:
	aD = 3
	goto O
P:
	aE = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aE {
		aF = aE
		goto Q
	}
	f = 1039
	goto a
D:
	if 1073741823 < af {
		f = x
		goto a
	}
	bb = af + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bb
	if bb != 0 {
		f = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	f = x
	goto a
e:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		k = a8
		goto A
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	k = ba
	goto A
p:
	b5 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[290])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aU == 0 {
		goto ao
	}
	b7 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, d, aT)
	a = m.M
	e = b7
ap:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto aq
	}
	ae = d
	af = ab
	x = 1041
	goto D
S:
	ae = g
	af = aH
	x = 1040
	goto D
U:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	aP = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[288])))
	aa = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[289])))
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, b0, aa, b1)
	a = m.M
	if p == 0 {
		goto ar
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		d = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ + 1
	d = p
	goto p
ar:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto F
	}
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aR, b3)
	a = m.M
	if b4 != 0 {
		goto as
	}
	f = 1041
	goto a
F:
	aS = Fn7512(m, aa)
	a = m.M
	if aS != 0 {
		d = aS
		goto p
	}
	f = 1041
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ao:
	b8 = m.Env.PyObject_GetAttr(m, d, aT)
	a = m.M
	e = b8
	goto ap
aq:
	if 1073741823 < ab {
		goto G
	}
	aV = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G28
	if b9 == ca {
		goto at
	}
	j = 0
	a0 = b + 68
	q = e
	a1 = -2147483646
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	cb = m.G78
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	w = Fn7493(m, q, a0, a1)
	a = m.M
	if j == 0 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if w != 0 {
		goto av
	}
	f = 1041
	goto a
at:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aW {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aW + 1
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aX {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aX + 1
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto I
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	j = ad
	a0 = b + 64
	q = ac
	a1 = 3
	goto au
av:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto e
}
func Fn8096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, be, b, bf, X, Y, al, Z, bg, bh, v, I, bi, bj, bk, J int32
	var am, i, bl, an, bm, ao, bn, K, bo, bp, bq, ap, aq, br, k, bs int32
	var ar, bt, as, bu, bv, e, x, y, aa, bw, at, au, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, L, B, bI, ab, N, av, c, bJ, aw int32
	var bK, ax, bL, bM, f, C, ac, bN, ay, az, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, O, bZ, ad, P, aA, d, b0, b1, Q, z, aB int32
	var aC, ae, b2, b3, l, af, aD, aE, b4, aF, b5, aG, b6, b7, g, ag int32
	var b8, aH, aI, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, R, aJ int32
	var ck, S, ah, aK, j, cl, aL, cm, aM, cn, co, h, aN, ai, cp, aO int32
	var aP, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, T, cB, aj, U int32
	var aQ, n, A, cC, cD, cE, cF, cG, cH, aR, cI, cJ, cK, cL, cM, aS int32
	var D, E, F, G, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, o, p, q, r, s, t, u, a8, V, a9, ba, w, W int32
	var bb, bc, bd, H int32
	var cN int64
	_, _ = bk, bq
	ak = 0
	be = m.G0
	b = be - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	bf = m.G1
	cN = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	if l3 == ak {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto b
	}
	if X == 0 {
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
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 89434
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, K+88888, b)
	a = m.M
b:
	bd = m.G1
	Fn7925(m, bd+74308, 562, bd+2114)
	a = m.M
	H = 0
c:
	m.G0 = b + 112
	return H
l:
	if k == 0 {
		goto C
	}
	bs = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[293])))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if as == 0 {
		goto D
	}
	bu = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, ar)
	a = m.M
	e = bu
E:
	x = 564
	if e != 0 {
		goto F
	}
	y = 0
	o = y
	p = y
	q = y
	r = x
	s = y
	t = y
	u = y
a:
	Fn7909(m, o)
	a = m.M
	Fn7909(m, p)
	a = m.M
	Fn7909(m, q)
	a = m.M
	Fn7909(m, s)
	a = m.M
	Fn7909(m, t)
	a = m.M
	Fn7909(m, u)
	a = m.M
	a8 = m.G1
	Fn7925(m, a8+74308, r, a8+2114)
	a = m.M
	V = 0
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		w = V
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		w = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	w = V
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		H = w
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bb {
		H = w
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bc
	if bc != 0 {
		H = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	H = w
	goto c
H:
	br = m.Env.PyObject_GetAttr(m, i, an)
	a = m.M
	k = br
	goto l
I:
	if v == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
e:
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[292])))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ao == 0 {
		goto H
	}
	bn = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, i, an)
	a = m.M
	k = bn
	goto l
j:
	if l2 != 1 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	i = J
	goto e
k:
	Z = 0
	bg = m.G1
	bh = Fn8017(m, l3, l1+l2<<2, b+64, Z, b+60, l2, X, bg+74669, Z)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bh < Z {
		goto I
	}
	if l2 != 0 {
		i = v
		goto e
	}
	if v != 0 {
		i = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 89434
	bi = m.G13
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, I+88888, b+32)
	a = m.M
	goto b
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = al + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	goto k
C:
	a7 = m.G1
	Fn7925(m, a7+74308, 563, a7+2114)
	a = m.M
	w = 0
	goto d
D:
	bv = m.Env.PyObject_GetAttr(m, k, ar)
	a = m.M
	e = bv
	goto E
F:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = m.G10
	if aa != bw {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at <= 1073741823 {
		goto M
	}
	c = e
f:
	bJ = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[295])))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ax == 0 {
		goto N
	}
	bL = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, k, aw)
	a = m.M
	f = bL
O:
	if f != 0 {
		goto P
	}
	C = 0
	o = C
	p = c
	q = C
	r = x
	s = C
	t = C
	u = C
	goto a
m:
	if 1073741823 < ab {
		c = N
		goto f
	}
	av = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		c = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = N
	goto f
L:
	bx = m.G26
	if aa != bx {
		goto Q
	}
	by = m.G26
	bz = *(*int32)(unsafe.Add(a, uint32(by)+44))
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	L = bA
n:
	if L != 0 {
		goto R
	}
	B = 0
	o = e
	p = B
	q = B
	r = x
	s = B
	t = B
	u = B
	goto a
M:
	au = at + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	ab = au
	N = e
	goto m
Q:
	bB = m.G27
	if aa == bB {
		bC = m.G27
		bD = *(*int32)(unsafe.Add(a, uint32(bC)+44))
		bE = m.T0[bD].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		L = bE
		goto n
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[294])))
	bH = m.Env.PyObject_Format(m, e, bG)
	a = m.M
	L = bH
	goto n
R:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = bI
	N = L
	goto m
N:
	bM = m.Env.PyObject_GetAttr(m, k, aw)
	a = m.M
	f = bM
	goto O
P:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bN = m.G10
	if ac != bN {
		goto S
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if ay <= 1073741823 {
		goto T
	}
	d = f
g:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	z = Fn7937(m, b1, b+68, -2147483647)
	a = m.M
	if z != 0 {
		goto U
	}
	aB = Q
	aC = d
V:
	ae = 0
	o = aB
	p = c
	q = aC
	r = x
	s = ae
	t = ae
	u = ae
	goto a
U:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[297])))
	l = m.Env.PyObject_Format(m, z, b3)
	a = m.M
	if l != 0 {
		goto W
	}
	af = 0
	o = z
	p = c
	q = d
	r = x
	s = af
	t = af
	u = af
	goto a
o:
	if 1073741823 < ad {
		d = P
		goto g
	}
	aA = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		d = P
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = P
	goto g
S:
	bO = m.G26
	if ac != bO {
		goto X
	}
	bP = m.G26
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	O = bR
p:
	if O != 0 {
		goto Y
	}
	aB = f
	aC = 0
	goto V
T:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	ad = az
	P = f
	goto o
X:
	bS = m.G27
	if ac == bS {
		bT = m.G27
		bU = *(*int32)(unsafe.Add(a, uint32(bT)+44))
		bV = m.T0[bU].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		O = bV
		goto p
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[294])))
	bY = m.Env.PyObject_Format(m, f, bX)
	a = m.M
	O = bY
	goto p
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = bZ
	P = O
	goto o
W:
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	b4 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[298])))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aG == 0 {
		goto Z
	}
	b6 = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, i, aF)
	a = m.M
	g = b6
aa:
	if g != 0 {
		goto ab
	}
	aN = 0
ac:
	o = Q
	p = c
	q = d
	r = 565
	s = l
	t = aN
	u = 0
	goto a
Z:
	b7 = m.Env.PyObject_GetAttr(m, i, aF)
	a = m.M
	g = b7
	goto aa
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cp = m.G10
	if ai != cp {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO <= 1073741823 {
		goto af
	}
	n = h
h:
	A = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = 25
	E = 31
	F = 2
	G = 7
	aT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aW = Fn8035(m, b+64, 11, cI+cJ+cK+cL+cM+16, aS<<(uint(D)%32)>>(uint(E)%32)+int32(uint32(aS)>>(uint(F)%32))&G|(aR<<(uint(D)%32)>>(uint(E)%32)+int32(uint32(aR)>>(uint(F)%32))&G)|(aT<<(uint(D)%32)>>(uint(E)%32)+int32(uint32(aT)>>(uint(F)%32))&G)|(aU<<(uint(D)%32)>>(uint(E)%32)+int32(uint32(aU)>>(uint(F)%32))&G)|(aV<<(uint(D)%32)>>(uint(E)%32)+int32(uint32(aV)>>(uint(F)%32))&G))
	a = m.M
	if aW == 0 {
		o = Q
		p = c
		q = d
		r = x
		s = l
		t = j
		u = n
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto u
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	V = aW
	goto G
ab:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b8 = m.G10
	if ag != b8 {
		goto ag
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if aH <= 1073741823 {
		goto ah
	}
	j = g
i:
	cl = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[299])))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aM == 0 {
		goto ai
	}
	cn = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, i, aL)
	a = m.M
	h = cn
aj:
	if h != 0 {
		goto ad
	}
	aN = j
	goto ac
w:
	if 1073741823 < ah {
		j = S
		goto i
	}
	aK = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		j = S
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = S
	goto i
ag:
	b9 = m.G26
	if ag != b9 {
		goto ak
	}
	ca = m.G26
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+44))
	cc = m.T0[cb].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	R = cc
x:
	if R != 0 {
		goto al
	}
	aJ = 0
	o = g
	p = c
	q = d
	r = 565
	s = l
	t = aJ
	u = aJ
	goto a
ah:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	S = g
	ah = aI
	goto w
ak:
	cd = m.G27
	if ag == cd {
		ce = m.G27
		cf = *(*int32)(unsafe.Add(a, uint32(ce)+44))
		cg = m.T0[cf].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		R = cg
		goto x
	}
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[294])))
	cj = m.Env.PyObject_Format(m, g, ci)
	a = m.M
	R = cj
	goto x
al:
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	S = R
	ah = ck
	goto w
ai:
	co = m.Env.PyObject_GetAttr(m, i, aL)
	a = m.M
	h = co
	goto aj
y:
	if 1073741823 < aj {
		n = U
		goto h
	}
	aQ = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		n = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = U
	goto h
ae:
	cq = m.G26
	if ai != cq {
		goto am
	}
	cr = m.G26
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+44))
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	T = ct
z:
	if T != 0 {
		goto an
	}
	o = h
	p = c
	q = d
	r = 565
	s = l
	t = j
	u = 0
	goto a
af:
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	aj = aP
	U = h
	goto y
am:
	cu = m.G27
	if ai == cu {
		cv = m.G27
		cw = *(*int32)(unsafe.Add(a, uint32(cv)+44))
		cx = m.T0[cw].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		T = cx
		goto z
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[294])))
	cA = m.Env.PyObject_Format(m, h, cz)
	a = m.M
	T = cA
	goto z
an:
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = cB
	U = T
	goto y
}
func Fn8161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, V, bs, y, W, H, X, I, Y, J, bt, bu, K, Z, L int32
	var aa, z, bv, bw, bx, N, by, bz, ab, O, P, ac, bA, ad, ae, Q int32
	var k, l, bB, bC, bD, bE, af, bF, ag, j, h, bG, ah, bH, bI, d int32
	var bJ, bK, bL, bM, ai, aj, ak, al, am, bN, bO, an, bP, bQ, p, ao int32
	var ap, aq, bR, bS, bT, bU, ar, as, at, bV, R, bW, q, au, av, bX int32
	var bY, bZ, aw, i, b0, b1, S, T, ax, ay, az, aA, r, aB, n, aC int32
	var aD, f, aE, aF, aG, aH, b2, b3, b4, b5, aI, aJ, aK, aL, aM, b6 int32
	var b7, aN, b8, b9, s, aO, aP, aQ, ca, aR, cb, aS, cc, cd, e, aT int32
	var aU, aV, ce, cf, g, aW, U, aX, aY, aZ, cg, ch, ci, cj, a0, a1 int32
	var a2, a3, a4, ck, cl, a5, cm, cn, t, a6, a7, a8, co, a9, cp, ba int32
	var cq, cr, bb, bc, bd, be, u, v, bf, bg, A, B, c, bh, o, C int32
	var bi, bj, D, bk, bl, w, E, cs, ct, cu, F, bm, bn, G, bo, bp int32
	var bq, x int32
	var cv int64
	_, _ = bx, cu
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	cv = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cv
	if l3 == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto m
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto n
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 31486
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 18628
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, z+88888, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	bq = m.G1
	Fn7925(m, bq+31469, 1340, bq+2114)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 31486
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 18628
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, E+88888, b+32)
	a = m.M
	goto c
F:
	w = k + 2
	goto b
G:
	w = k + 3
	goto b
f:
	bF = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[308])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if ah == 0 {
		goto H
	}
	bH = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, h, ag)
	a = m.M
	d = bH
I:
	if d != 0 {
		goto J
	}
	c = 1342
a:
	bh = m.G1
	Fn7925(m, bh+31469, c, bh+2114)
	a = m.M
	o = 0
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		x = o
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		x = o
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		x = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	x = o
	goto e
p:
	ab = (2 - l2) & 3
	if ab == 0 {
		Q = l2
		goto K
	}
	O = l2
	P = b + 72 + l2<<2
	ac = ab
L:
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if bA == 0 {
		w = O
		goto b
	}
	ad = O + 1
	ae = ac + -1
	if ae != 0 {
		O = ad
		P = P + 4
		ac = ae
		goto L
	}
	Q = ad
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = Q
	l = b + 72 + Q<<2
M:
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if bB == 0 {
		w = k
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bC != 0 {
		goto N
	}
	w = k + 1
	goto b
C:
	N = 0
	by = m.G1
	bz = Fn8017(m, l3, W, b+56, N, b+72, l2, y, by+31486, N)
	a = m.M
	if bz < N {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto f
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = 0
	bt = m.G1
	bu = Fn8017(m, l3, W, b+56, J, b+72, l2, y, bt+31486, J)
	a = m.M
	if bu < J {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto n
N:
	bD = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bD == 0 {
		goto F
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bE == 0 {
		goto G
	}
	af = k + 4
	if af != 2 {
		k = af
		l = l + 16
		goto M
	}
	goto f
H:
	bI = m.Env.PyObject_GetAttr(m, h, ag)
	a = m.M
	d = bI
	goto I
J:
	bJ = m.G11
	if d == bJ {
		goto q
	}
	bK = m.G12
	if d == bK {
		goto q
	}
	bL = m.G5
	if d != bL {
		goto S
	}
q:
	bM = m.G11
	aj = base.B2i32(d == bM)
T:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if aj != 0 {
		goto U
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
	an = 1343
	bP = m.G6
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	p = Fn7937(m, bQ, b+60, -2147483647)
	a = m.M
	if p == am {
		c = an
		goto a
	}
	Fn8051(m, p, 0)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		c = an
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	aq = 1343
	if ap != 0 {
		c = aq
		goto a
	}
	A = p
	B = aq
i:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	c = B
	goto a
j:
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		c = v
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	if bg != 0 {
		c = v
		goto a
	}
	A = u
	B = v
	goto i
S:
	ai = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ai {
		aj = ai
		goto T
	}
	u = d
	v = 1342
	goto j
U:
	bR = m.G11
	if j == bR {
		goto s
	}
	bS = m.G12
	if j == bS {
		goto s
	}
	bT = m.G5
	if j != bT {
		goto V
	}
s:
	bU = m.G11
	as = base.B2i32(j == bU)
W:
	if as == 0 {
		goto t
	}
	at = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[310])))
	R = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[311])))
	bW = *(*int32)(unsafe.Add(a, uint32(R)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bV, R, bW)
	a = m.M
	if q == 0 {
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		i = q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = au + 1
	i = q
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b1 = m.G28
	if b0 == b1 {
		goto Y
	}
	r = i
	aB = b + 60
	n = 0
	aC = -2147483648
Z:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	f = Fn7937(m, r, aB, aC)
	a = m.M
	if n == aD {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if f != 0 {
		goto aa
	}
	c = 1344
	goto a
V:
	ar = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= ar {
		as = ar
		goto W
	}
	c = 1344
	goto a
t:
	ca = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[312])))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aS == 0 {
		goto ab
	}
	cc = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, h, aR)
	a = m.M
	e = cc
ac:
	aT = 1346
	if e == 0 {
		c = aT
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aU + 1
ad:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	g = m.Env.PyObject_VectorcallMethod(m, cf, b+56, int32(-2147483647), aV)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto l
	}
	U = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		aY = U
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX
ae:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if g == 0 {
		c = aT
		goto a
	}
	cg = m.G11
	if g == cg {
		goto w
	}
	ch = m.G12
	if g == ch {
		goto w
	}
	ci = m.G5
	if g != ci {
		goto af
	}
w:
	cj = m.G11
	a1 = base.B2i32(g == cj)
ag:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if a1 == 0 {
		goto ah
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	a5 = 1347
	cm = m.G6
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	t = Fn7937(m, cn, b+60, -2147483647)
	a = m.M
	if t == a4 {
		c = a5
		goto a
	}
	Fn8051(m, t, 0)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		c = a5
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	a8 = 1347
	if a7 != 0 {
		c = a8
		goto a
	}
	A = t
	B = a8
	goto i
X:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto y
	}
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, av, bY)
	a = m.M
	if bZ != 0 {
		goto ai
	}
	c = 1344
	goto a
y:
	aw = Fn7944(m, R)
	a = m.M
	if aw != 0 {
		i = aw
		goto u
	}
	c = 1344
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Y:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
aj:
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
ak:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	r = S
	aB = b + 56
	n = T
	aC = 1
	goto Z
aa:
	b2 = m.G11
	if f == b2 {
		goto A
	}
	b3 = m.G12
	if f == b3 {
		goto A
	}
	b4 = m.G5
	if f != b4 {
		goto al
	}
A:
	b5 = m.G11
	aJ = base.B2i32(f == b5)
am:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if aJ != 0 {
		goto t
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b7
	aN = 1345
	b8 = m.G6
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	s = Fn7937(m, b9, b+60, -2147483647)
	a = m.M
	if s == aM {
		c = aN
		goto a
	}
	Fn8051(m, s, 0)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		c = aN
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	aQ = 1345
	if aP != 0 {
		c = aQ
		goto a
	}
	A = s
	B = aQ
	goto i
al:
	aI = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aI {
		aJ = aI
		goto am
	}
	u = f
	v = 1344
	goto j
ab:
	cd = m.Env.PyObject_GetAttr(m, h, aR)
	a = m.M
	e = cd
	goto ac
af:
	a0 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= a0 {
		a1 = a0
		goto ag
	}
	u = g
	v = 1346
	goto j
ah:
	co = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[316])))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cp)+76))
	if ba == 0 {
		goto an
	}
	cq = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, h, a9, j)
	a = m.M
	bb = cq
ao:
	if 0 <= bb {
		goto ap
	}
	c = 1348
	goto a
an:
	cr = m.Env.PyObject_SetAttr(m, h, a9, j)
	a = m.M
	bb = cr
	goto ao
ap:
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		o = bc
		goto o
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	o = be
	goto o
}
func Fn8697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b8, b, ap, aI, aq, aJ, aK, b9, aL, ca, cb, ab, aM, aN, cc, cd int32
	var aO, ce, J, p, ar, aP, c, aQ, aR, aS, cf, cg, ch, ci, aT, aU int32
	var aV, cj, ck, cl, cm, cn, d, ac, co, aW, cp, aX, cq, e, cr, cs int32
	var ct, cu, cv, as, aY, aZ, a0, a1, a2, at, cw, cx, ad, cy, cz, K int32
	var G, a3, a4, L, N, a5, ae, a6, cA, cB, q, au, av, a7, cC, aw int32
	var a8, a9, cD, af, ba, bb, bc, cE, ax, bd, be, cF, ag, bf, cG, bg int32
	var cH, bh, cI, cJ, O, cK, cL, cM, cN, H, bi, cO, bj, cP, bk, cQ int32
	var bl, bm, P, f, cR, cS, cT, ah, ay, cU, bn, cV, cW, g, h, bo int32
	var cX, az, cY, Q, bp, bq, cZ, c0, c1, br, bs, c2, aA, c3, R, bt int32
	var bu, c4, c5, c6, c7, c8, bv, i, c9, da, aB, aC, bw, bx, by, bz int32
	var S, bA, I, bB, j, bC, bD, bE, bF, db, bG, dc, aD, dd, T, bH int32
	var bI, de, df, dg, dh, di, bJ, ai, bK, dj, r, dk, bL, bM, bN, bO int32
	var dl, bP, dm, dn, aE, bQ, bR, aF, aj, s, bS, aG, bT, bU, t, u int32
	var v, w, k, x, bV, bW, ak, al, am, an, ao, bX, bY, y, z, A int32
	var B, bZ, b0, l, n, C, b1, aH, U, V, W, X, Y, b2, b3, D int32
	var o, E, F, b4, b5, b6, b7, Z, aa int32
	b8 = m.G0
	b = b8 - 16
	m.G0 = b
	if l2 == 0 {
		goto n
	}
	ap = 0
	aI = m.Env.PyDict_Size(m, l2)
	a = m.M
	if aI < ap {
		Z = b
		aa = ap
		goto d
	}
	if aI == 0 {
		goto n
	}
	Fn8698(m, l2)
	a = m.M
	Z = b
	aa = ap
d:
	m.G0 = Z + 16
	return aa
n:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aq {
		aK = aq
		goto L
	}
	aJ = aq + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aJ
	aK = aJ
L:
	b9 = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aL {
		ab = aK
		goto M
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aL + 1
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = cb
M:
	if 1073741823 < ab {
		aN = ab
		goto N
	}
	aM = ab + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM
	aN = aM
N:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = m.G5
	if 1 <= cc {
		goto O
	}
	q = 0
	au = aN
	av = cd
P:
	if 1073741823 < au {
		goto o
	}
	a7 = au + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
o:
	cC = m.G5
	if av == cC {
		goto Q
	}
	P = av
	f = q
f:
	cR = m.G12
	if P == cR {
		goto R
	}
	g = f
	h = P
g:
	bo = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[317])))
	az = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[318])))
	cY = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, cX, az, cY)
	a = m.M
	if Q == 0 {
		goto S
	}
	bp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bp {
		aj = Q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bp + 1
	aj = Q
p:
	s = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if s != 0 {
		goto T
	}
	bS = 0
	t = g
	u = bS
	v = bS
	w = h
	k = aj
	x = 140
b:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if v == 0 {
		y = t
		z = u
		A = w
		B = x
		goto h
	}
	ak = t
	al = u
	am = v
	an = w
	ao = x
U:
	bX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bX {
		y = ak
		z = al
		A = an
		B = ao
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bY
	if bY != 0 {
		y = ak
		z = al
		A = an
		B = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	y = ak
	z = al
	A = an
	B = ao
h:
	if z == 0 {
		l = y
		n = A
		C = B
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		l = y
		n = A
		C = B
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b0
	if b0 != 0 {
		l = y
		n = A
		C = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = y
	n = A
	C = B
a:
	b1 = m.G1
	Fn8555(m, b1+14753, C, b1+2168)
	a = m.M
	aH = 0
	if n == aH {
		D = l1
		o = l
		E = b
		F = aH
		goto e
	}
	U = l1
	V = l
	W = b
	X = aH
	Y = n
r:
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b2 {
		D = U
		o = V
		E = W
		F = X
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b3
	if b3 != 0 {
		D = U
		o = V
		E = W
		F = X
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	D = U
	o = V
	E = W
	F = X
e:
	if o == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b5
	if b5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b6 {
		Z = E
		aa = F
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b7
	if b7 != 0 {
		Z = E
		aa = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	Z = E
	aa = F
	goto d
O:
	aO = 0
	ce = m.G5
	J = aO
	p = ce
	ar = l1 + 16
	aP = aO
V:
	c = *(*int32)(unsafe.Add(a, uint32(ar)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
W:
	if J == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	cf = m.G11
	if c == cf {
		goto s
	}
	cg = m.G12
	if c == cg {
		goto s
	}
	ch = m.G5
	if c != ch {
		goto X
	}
s:
	ci = m.G11
	aV = base.B2i32(c == ci)
Y:
	if aV == 0 {
		ae = p
		goto t
	}
	cj = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+87)))
	cm = m.G12
	cn = m.G11
	if cl&16 != 0 {
		goto Z
	}
	d = cm
aa:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != cj {
		goto ab
	}
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
ac:
	co = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aW {
		goto u
	}
	cp = m.G5
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = aX
	if aX != 0 {
		goto u
	}
	cq = m.G5
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
u:
	ae = d
t:
	a6 = aP + 1
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a6 < cA {
		J = c
		p = ae
		ar = ar + 4
		aP = a6
		goto V
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = c
	au = cB
	av = ae
	goto P
v:
	t = c
	u = a5
	v = d
	w = p
	k = l1
	x = 132
	goto b
c:
	t = c
	u = 0
	v = L
	w = p
	k = l1
	x = N
	goto b
X:
	aT = 0
	aU = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aT <= aU {
		aV = aU
		goto Y
	}
	L = aT
	N = 128
	goto c
Z:
	d = cn
	goto aa
ab:
	if 1073741823 < ac {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
ad:
	e = m.Env.PyObject_RichCompare(m, d, p, int32(3))
	a = m.M
	if e == 0 {
		a5 = 0
		goto v
	}
	cr = m.G11
	if e == cr {
		goto w
	}
	cs = m.G12
	if e == cs {
		goto w
	}
	ct = m.G5
	if e != ct {
		goto ae
	}
w:
	cu = m.G11
	as = base.B2i32(e == cu)
af:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	a0 = 0
	if as < a0 {
		a5 = a0
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if as == 0 {
		ae = p
		goto t
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cx
	ad = 133
	cy = m.G13
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	K = Fn8545(m, cz, b+12, -2147483647)
	a = m.M
	if K == at {
		L = at
		N = ad
		goto c
	}
	G = 0
	Fn8588(m, K, G, G, G)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		L = G
		N = ad
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	if a4 != 0 {
		L = G
		N = ad
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	L = G
	N = ad
	goto c
ae:
	cv = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	as = cv
	goto af
R:
	bs = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[317])))
	aA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[320])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, c2, aA, c3)
	a = m.M
	if R == 0 {
		goto ag
	}
	bt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bt {
		i = R
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bt + 1
	i = R
z:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	da = m.G28
	if c9 == da {
		goto ah
	}
	S = i
	bA = b + 12
	I = 0
	bB = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	j = Fn8545(m, S, bA, bB)
	a = m.M
	if I == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		goto A
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	db = m.G12
	if j == 0 {
		aF = db
		goto l
	}
	bG = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[317])))
	aD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[321])))
	dd = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dc, aD, dd)
	a = m.M
	if T == 0 {
		goto aj
	}
	bH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bH {
		ai = T
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bH + 1
	ai = T
B:
	bK = 141
	dj = m.G12
	r = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if r != 0 {
		goto ak
	}
	t = f
	u = ai
	v = 0
	w = dj
	k = j
	x = bK
	goto b
C:
	cU = m.G5
	if 1073741823 < ay {
		g = ah
		h = cU
		goto g
	}
	bn = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bn
	cV = m.G5
	if bn != 0 {
		g = ah
		h = cV
		goto g
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	cW = m.G5
	g = ah
	h = cW
	goto g
al:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = m.G5
	ah = cT
	ay = cS
	goto C
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aw {
		a9 = aw
		goto am
	}
	a8 = aw + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a8
	a9 = a8
am:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cD < 1 {
		ah = q
		ay = a9
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ba {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ba + 1
an:
	if q == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	cE = m.G5
	if af != cE {
		O = af
		goto ao
	}
	ax = l1 + 20
	bd = 0
ap:
	be = bd + 1
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cF <= be {
		goto al
	}
	ag = *(*int32)(unsafe.Add(a, uint32(ax)))
	bf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bf + 1
aq:
	cG = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < bg {
		goto D
	}
	cH = m.G5
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = bh
	if bh != 0 {
		goto D
	}
	cI = m.G5
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
D:
	cJ = m.G5
	if ag == cJ {
		ax = ax + 4
		bd = be
		goto ap
	}
	O = ag
ao:
	cK = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+87)))
	cM = m.G12
	cN = m.G11
	if cL&16 != 0 {
		goto ar
	}
	H = cM
as:
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bi + 1
at:
	cO = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < bj {
		goto E
	}
	cP = m.G5
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = bk
	if bk != 0 {
		goto E
	}
	cQ = m.G5
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
E:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bl {
		P = H
		f = O
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bm
	if bm != 0 {
		P = H
		f = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	P = H
	f = O
	goto f
ar:
	H = cN
	goto as
S:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto F
	}
	cZ = m.G15
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bq, c0)
	a = m.M
	if c1 != 0 {
		goto au
	}
	l = g
	n = h
	C = 140
	goto a
F:
	br = Fn8562(m, az)
	a = m.M
	if br != 0 {
		aj = br
		goto p
	}
	l = g
	n = h
	C = 140
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
l:
	l = f
	n = aF
	C = 141
	goto a
ag:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto av
	}
	c4 = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.G12
	c7 = m.Env.PyErr_GivenExceptionMatches(m, bu, c5)
	a = m.M
	if c7 == 0 {
		aF = c6
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	c8 = m.G12
	bv = Fn8562(m, aA)
	a = m.M
	if bv == 0 {
		aF = c8
		goto l
	}
	i = bv
	goto z
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bw {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bw + 1
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bx {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bx + 1
ax:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	S = aB
	bA = b + 8
	I = aC
	bB = 2
	goto ai
H:
	bR = 0
	t = f
	u = bR
	v = bR
	w = bQ
	k = j
	x = 141
	goto b
aj:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto ay
	}
	de = m.G15
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.G12
	dh = m.Env.PyErr_GivenExceptionMatches(m, bI, df)
	a = m.M
	if dh == 0 {
		bQ = dg
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	di = m.G12
	bJ = Fn8562(m, aD)
	a = m.M
	if bJ == 0 {
		bQ = di
		goto H
	}
	ai = bJ
	goto B
ak:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ai
	dk = m.G12
	bL = m.Env.PyNumber_Add(m, j, r)
	a = m.M
	if bL == 0 {
		t = f
		u = 0
		v = r
		w = dk
		k = j
		x = bK
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	dl = m.G12
	if 1073741823 < bO {
		aE = dl
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bP
	dm = m.G12
	if bP != 0 {
		aE = dm
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	dn = m.G12
	aE = dn
J:
	U = l1
	V = f
	W = b
	X = bL
	Y = aE
	goto r
T:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aj
	aG = m.Env.PyNumber_Add(m, l1, s)
	a = m.M
	if aG == 0 {
		ak = g
		al = 0
		am = s
		an = h
		ao = 140
		goto U
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	if h != 0 {
		U = l1
		V = g
		W = b
		X = aG
		Y = h
		goto r
	}
	D = l1
	o = g
	E = b
	F = aG
	goto e
}
func Fn9411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, b, aj, by, A, ak, P, al, Q, am, R, bz, bA, S, an, T int32
	var ao, B, bB, bC, bD, U, bE, bF, ap, V, W, aq, bG, ar, as, X int32
	var p, q, bH, bI, bJ, bK, at, bL, Y, j, bM, Z, k, bN, au, aa int32
	var av, ab, aw, bO, l, c, d, ax, bP, ac, bQ, r, ay, az, bR, bS int32
	var bT, aA, f, bU, bV, s, t, aB, aC, ad, ae, aD, aE, n, g, C int32
	var D, aF, u, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, bW, aQ, bX int32
	var aR, bY, v, bZ, o, h, b0, aS, b1, b2, b3, b4, b5, af, aT, ag int32
	var aU, b6, aV, ah, aW, b7, b8, ai, b9, E, aX, F, aY, aZ, ca, a0 int32
	var cb, a1, G, a2, a3, a4, a5, cc, a6, cd, a7, ce, cf, a8, H, a9 int32
	var ba, bb, bc, bd, be, bf, cg, i, bg, I, bh, ch, ci, w, bi, bj int32
	var bk, bl, x, bm, bn, e, J, bo, bp, K, bq, br, y, L, cj, ck int32
	var cl, N, bs, bt, O, bu, bv, bw, z int32
	var cm int64
	_, _ = bD, cl
	bx = m.G0
	b = bx - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aj = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	cm = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cm
	if l3 == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto w
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto x
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 71509
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 18628
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+88888, b)
	a = m.M
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bw = m.G1
	Fn9206(m, bw+71297, 359, bw+2134)
	a = m.M
	z = 0
e:
	m.G0 = b + 80
	return z
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 71509
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 18628
	cj = m.G13
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, L+88888, b+32)
	a = m.M
	goto c
K:
	y = p + 2
	goto b
L:
	y = p + 3
	goto b
f:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(j)+92))
	Z = bM
M:
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	if k == 0 {
		goto N
	}
	bN = m.G5
	if k != bN {
		goto O
	}
N:
	au = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if au != 0 {
		Z = au
		goto M
	}
	aa = 0
	l = aa
	c = aa
	d = aa
P:
	ax = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[324])))
	ac = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[325])))
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bP, ac, bQ)
	a = m.M
	if r == 0 {
		goto Q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		f = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
	f = r
y:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G28
	if bU == bV {
		goto R
	}
	n = f
	g = 0
	C = b + 60
	D = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aF = 0
	u = Fn9204(m, n, C, D, aF)
	a = m.M
	if g == aF {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if u == 0 {
		goto l
	}
	if c == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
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
	if d == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bW = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[326])))
	bX = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aR == 0 {
		goto S
	}
	bY = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, Y, aQ)
	a = m.M
	i = bY
T:
	if i == 0 {
		goto U
	}
	bg = m.Env.PySequence_Contains(m, i, u)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if bg < 0 {
		goto V
	}
	if 1073741823 < I {
		goto A
	}
	bh = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	ch = m.G12
	ci = m.G11
	if bg == 1 {
		goto W
	}
	w = ch
X:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		x = w
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bi + 1
	x = w
B:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		e = x
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		e = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = x
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		z = e
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		z = e
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		z = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = e
	goto e
C:
	ap = (2 - l2) & 3
	if ap == 0 {
		X = l2
		goto Y
	}
	V = l2
	W = b + 72 + l2<<2
	aq = ap
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if bG == 0 {
		y = V
		goto b
	}
	ar = V + 1
	as = aq + -1
	if as != 0 {
		V = ar
		W = W + 4
		aq = as
		goto Z
	}
	X = ar
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = X
	q = b + 72 + X<<2
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if bH == 0 {
		y = p
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bI != 0 {
		goto ab
	}
	y = p + 1
	goto b
H:
	U = 0
	bE = m.G1
	bF = Fn9333(m, l3, ak, b+56, U, b+72, l2, A, bE+71509, U)
	a = m.M
	if bF < U {
		goto c
	}
	goto C
w:
	if l2 != 2 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto f
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = 0
	bz = m.G1
	bA = Fn9333(m, l3, ak, b+56, R, b+72, l2, A, bz+71509, R)
	a = m.M
	if bA < R {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto C
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto x
ab:
	bJ = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bJ == 0 {
		goto K
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bK == 0 {
		goto L
	}
	at = p + 4
	if at != 2 {
		p = at
		q = q + 16
		goto aa
	}
	goto f
O:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
ag:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
ah:
	bO = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	l = k
	c = ab
	d = bO
	goto P
S:
	cg = m.Env.PyObject_GetAttr(m, Y, aQ)
	a = m.M
	i = cg
	goto T
l:
	v = *(*int32)(unsafe.Add(a, uint32(j)+88))
	bZ = m.G13
	if v == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if o != h {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = 0
	F = v
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	ca = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < a0 {
		goto ak
	}
	cb = m.G12
	*(*int32)(unsafe.Add(a, uint32(cb))) = a0 + 1
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	G = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = l
	if G == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto r
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	cc = m.G12
	if d == 0 {
		e = cc
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = m.G12
	if 1073741823 < a6 {
		e = cd
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	ce = m.G12
	if a7 != 0 {
		e = ce
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cf = m.G12
	e = cf
	goto a
Q:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto al
	}
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, az, bS)
	a = m.M
	if bT == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aA = Fn9209(m, ac)
	a = m.M
	if aA == 0 {
		goto l
	}
	f = aA
	goto y
R:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aB + 1
am:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aC + 1
an:
	ad = 2
	ae = b + 56
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		n = s
		g = t
		C = ae
		D = ad
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		n = s
		g = t
		C = ae
		D = ad
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = s
	g = t
	C = ae
	D = ad
	goto j
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	H = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = l
	if H == 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto t
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	if c == 0 {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto u
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bf = m.G1
	Fn9206(m, bf+71297, 361, bf+2134)
	a = m.M
	e = 0
	goto a
ai:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if aS&67108864 == 0 {
		goto ao
	}
	b1 = Fn9342(m, o, h)
	a = m.M
	ai = b1
D:
	if ai == 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	E = b9
E:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = aX
	if E == aX {
		goto q
	}
	F = E
	goto aj
ao:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	if -1 < b3 {
		goto h
	}
	if -1 < aS {
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if b4&1073741824 == 0 {
		goto h
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if b5&64 == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if af == 0 {
		goto ap
	}
	aT = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if aT < 1 {
		goto g
	}
	ag = af + 16
	aU = aT
aq:
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b6 == h {
		E = v
		goto E
	}
	aV = aU + -1
	if aV == 0 {
		goto g
	}
	ag = ag + 4
	aU = aV
	goto aq
h:
	b8 = m.Env.PyErr_GivenExceptionMatches(m, o, h)
	a = m.M
	ai = b8
	goto D
ap:
	ah = o
ar:
	if ah == 0 {
		goto as
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ah)+128))
	if aW != h {
		ah = aW
		goto ar
	}
	E = v
	goto E
as:
	b7 = m.G18
	ai = base.B2i32(h == b7)
	goto D
F:
	x = 0
	goto B
U:
	bl = m.G1
	Fn9206(m, bl+71297, 364, bl+2134)
	a = m.M
	goto F
V:
	if 1073741823 < I {
		goto G
	}
	bj = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bk = m.G1
	Fn9206(m, bk+71297, 364, bk+2134)
	a = m.M
	goto F
W:
	w = ci
	goto X
}
func Fn9664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, b, am, bG, W, X, an, Y, ao, bH, bI, ap, bJ, D, aq, Z int32
	var bK, E, bL, bM, bN, F, ar, as, G, at, aa, ab, au, bO, H, av int32
	var I, aw, d, bP, ac, bQ, t, ax, n, bR, ay, az, aA, bS, bT, bU int32
	var J, aB, aC, aD, aE, bV, bW, bX, aF, f, aG, aH, aI, aJ, bY, bZ int32
	var b0, b1, i, aK, aL, aM, b2, ad, b3, u, aN, aO, b4, b5, b6, aP int32
	var g, aQ, aR, aS, aT, b7, b8, b9, ca, c, aU, aV, aW, cb, ae, cc int32
	var v, aX, aY, cd, ce, cf, aZ, h, a0, a1, a2, a3, cg, ch, ci, cj int32
	var j, a4, a5, o, a6, a7, e, a8, a9, ba, ck, cl, bb, af, K, ag int32
	var cm, bc, L, ah, cn, co, cp, bd, be, cq, cr, w, bf, bg, ai, N int32
	var bh, bi, bj, bk, bl, O, bm, bn, bo, aj, ak, p, q, r, s, bp int32
	var P, x, al, bq, br, bs, l, Q, R, S, T, bt, bu, y, z, A int32
	var B, bv, bw, bx, by, bz, bA, k, U, bB, bC, V, bD, bE, C int32
	var cs int64
	_, _, _ = bN, bR, bU
	bF = m.G0
	b = bF - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	am = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	cs = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	if l3 == 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 59184
	bR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto R
	}
	ay = n + 4318
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if l2 < 1 {
		goto T
	}
	az = 2
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	if l2 < 1 {
		goto V
	}
	aA = n + 18628
W:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, n+88888, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	aD = m.G1
	Fn9467(m, aD+59176, 272, aD+2593)
	a = m.M
	C = 0
d:
	m.G0 = b + 96
	return C
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		C = k
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bD {
		C = k
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bE
	if bE != 0 {
		C = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	C = k
	goto d
q:
	if y == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if z == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	if B == 0 {
		k = A
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		k = A
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bA
	if bA != 0 {
		k = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = A
	goto b
e:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	y = Q
	z = S
	A = T
	B = R
	goto q
l:
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	bs = m.G1
	Fn9467(m, bs+59176, al, bs+2593)
	a = m.M
	l = 0
	if i == l {
		y = P
		z = l
		A = l
		B = l
		goto q
	}
	Q = P
	R = l
	S = l
	T = l
	goto e
a:
	bp = m.G1
	Fn9467(m, bp+59176, s, bp+2593)
	a = m.M
	Q = p
	R = q
	S = r
	T = 0
	goto e
t:
	ak = 0
	p = ak
	q = ak
	r = ak
	s = 274
	goto a
u:
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bm {
		goto v
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if bn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	bo = m.G1
	Fn9467(m, bo+59176, bl, bo+2593)
	a = m.M
	aj = 0
	Q = c
	R = aj
	S = aj
	T = aj
	goto e
w:
	bk = 0
	p = c
	q = bk
	r = bk
	s = 277
	goto a
x:
	bj = m.G1
	Fn9467(m, bj+59176, 273, bj+2593)
	a = m.M
	k = 0
	goto b
m:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+56))
	if aI == 0 {
		goto y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aJ == 0 {
		goto y
	}
	bY = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	i = bY
z:
	if i != 0 {
		goto X
	}
	P = 0
	x = f
	al = 273
	goto l
Y:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto Z
	}
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aE, bW)
	a = m.M
	if bX == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aF = Fn9486(m, ac)
	a = m.M
	if aF == 0 {
		goto x
	}
	f = aF
	goto m
f:
	aw = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[330])))
	ac = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[331])))
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bP, ac, bQ)
	a = m.M
	if t == 0 {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		f = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ax + 1
	f = t
	goto m
n:
	switch l2 + -1 {
	case 0:
		aa = 0
		goto A
	case 1:
		goto aa
	default:
		goto Q
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
o:
	bH = m.G1
	bI = Fn9620(m, l3, l1+l2<<2, b+64, b+56, l2, W, bH+59184)
	a = m.M
	if bI < 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap != 0 {
		Z = ap
		goto ab
	}
	bJ = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[329])))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	Z = D
ab:
	if l2 != 0 {
		I = Z
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bK != 0 {
		I = Z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 59184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 89434
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, E+88888, b+32)
	a = m.M
	goto g
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ao + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	goto o
P:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < an {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = an + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto p
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	if aa != 0 {
		I = aa
		goto f
	}
	bO = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[329])))
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	I = H
	goto f
aa:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aa = G
	goto A
R:
	ay = n + 5029
	goto S
T:
	az = 1
	goto U
V:
	aA = n + 89434
	goto W
y:
	if aH == 0 {
		goto ai
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if bZ != 0 {
		b0 = Fn9638(m, d, f)
		a = m.M
		i = b0
		goto z
	}
ai:
	b1 = Fn9639(m, d, f)
	a = m.M
	i = b1
	goto z
X:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aM = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[330])))
	ad = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[332])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b2, ad, b3)
	a = m.M
	if u == 0 {
		goto aj
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		g = u
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aN + 1
	g = u
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)+56))
	if aS == 0 {
		goto D
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if aT == 0 {
		goto D
	}
	b7 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	c = b7
E:
	if c != 0 {
		goto ak
	}
	bl = 274
	O = g
	goto u
aj:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto al
	}
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aO, b5)
	a = m.M
	if b6 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aP = Fn9486(m, ad)
	a = m.M
	if aP == 0 {
		goto t
	}
	g = aP
	goto C
D:
	if aR == 0 {
		goto am
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if b8 != 0 {
		b9 = Fn9638(m, d, g)
		a = m.M
		c = b9
		goto E
	}
am:
	ca = Fn9639(m, d, g)
	a = m.M
	c = ca
	goto E
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	aW = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[330])))
	ae = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[333])))
	cc = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ae, cc)
	a = m.M
	if v == 0 {
		goto an
	}
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		h = v
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aX + 1
	h = v
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	a2 = *(*int32)(unsafe.Add(a, uint32(a0)+56))
	if a2 == 0 {
		goto H
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if a3 == 0 {
		goto H
	}
	cg = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, d, h)
	a = m.M
	j = cg
I:
	if j != 0 {
		goto ao
	}
	P = c
	x = h
	al = 277
	goto l
an:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto ap
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aY, ce)
	a = m.M
	if cf == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aZ = Fn9486(m, ae)
	a = m.M
	if aZ == 0 {
		goto w
	}
	h = aZ
	goto G
H:
	if a1 == 0 {
		goto aq
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if ch != 0 {
		ci = Fn9638(m, d, h)
		a = m.M
		j = ci
		goto I
	}
aq:
	cj = Fn9639(m, d, h)
	a = m.M
	j = cj
	goto I
ao:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	o = Fn9665(m, j, i, 0)
	a = m.M
	if o == 0 {
		bl = 277
		O = j
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	e = Fn9665(m, o, c, 0)
	a = m.M
	if e == 0 {
		P = c
		x = o
		al = 277
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	ba = 0
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[334])))
	bb = Fn9666(m, I, cl)
	a = m.M
	if !(ba <= bb) {
		p = c
		q = ba
		r = e
		s = 279
		goto a
	}
	af = 0
	if bb == af {
		ai = af
		goto M
	}
	K = Fn9667(m, e, c, 0)
	a = m.M
	if K != 0 {
		goto ar
	}
	p = c
	q = af
	r = e
	s = 280
	goto a
M:
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N != 0 {
		goto as
	}
	p = c
	q = ai
	r = e
	s = 283
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ag = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	bc = b + 64 | 4
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[336])))
	ah = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[337])))
	if ah != cn {
		goto at
	}
	bd = 24
au:
	be = *(*int32)(unsafe.Add(a, uint32(L+bd)))
	if be == 0 {
		goto N
	}
	cq = m.T0[be].(func(*base.Module, int32, int32, int32, int32) int32)(m, L, bc, -2147483644, 0)
	a = m.M
	w = cq
av:
	if w != 0 {
		goto aw
	}
	p = c
	q = K
	r = e
	s = 281
	goto a
N:
	cr = m.Env.PyObject_VectorcallDict(m, L, bc, int32(-2147483644), int32(0))
	a = m.M
	w = cr
	goto av
at:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+85)))
	if co&8 == 0 {
		goto N
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	bd = cp
	goto au
aw:
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto O
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	ai = K
	goto M
as:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = c
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bi + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = e
	Q = c
	R = ai
	S = e
	T = N
	goto e
}
func Fn10416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, cp, b, aH, aI, j, cq, ap, aq, aJ, aK, aL, cr, cs, i, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, Y, aW, Z, ct, cu, cv, p int32
	var cw, aX, cx, aY, cy, cz, q, aZ, cA, ar, cB, r, a0, cC, cD, g int32
	var a1, a2, a3, a4, a5, a6, a7, cE, cF, a8, a9, ba, bb, aa, bc, cG int32
	var bd, cH, ab, as, ac, ad, be, ae, c, I, bf, s, e, f, cI, cJ int32
	var bg, cK, at, bh, au, bi, av, bj, aw, bk, bl, cL, cM, cN, bm, bn int32
	var bo, bp, bq, br, d, bs, cO, cP, bt, bu, af, bv, cQ, bw, ax, bx int32
	var by, J, cR, cS, cT, cU, bz, bA, cV, cW, cX, ag, bB, ay, bC, az int32
	var bD, bE, K, L, bF, bG, h, bH, bI, cY, aA, t, u, cZ, c0, bJ int32
	var bK, bL, bM, bN, v, w, bO, bP, bQ, bR, c1, bS, bT, bU, bV, bW int32
	var c2, bX, bY, c3, c4, c5, k, l, n, o, bZ, b0, aB, aC, aD, aE int32
	var aF, aG, ah, ai, aj, ak, al, b1, b2, b3, b4, b5, b6, b7, x, y int32
	var z, A, b8, N, O, P, Q, R, b9, ca, B, C, D, E, cb, cc int32
	var S, T, U, cd, F, V, G, H, ce, cf, cg, ch, am, ci, cj, ck int32
	var cl, an, c6, c7, c8, cm, cn, co, W, X int32
	var c9 int64
	_, _, _, _, _ = cv, cU, cX, c5, c8
	ao = 0
	cp = m.G0
	b = cp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	aH = 1
	if aH < l2 {
		goto I
	}
	aI = aH
J:
	j = m.Env.PyTuple_FromArray(m, l1+4, aI+-1)
	a = m.M
	if j == 0 {
		W = b
		X = ao
		goto d
	}
	cq = m.G1
	c9 = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c9
	if l3 == 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto a
	}
	if ap == 0 {
		goto p
	}
	if l2 == 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aJ + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
K:
	aK = 1
	if l2 < aK {
		goto M
	}
	aL = aK
N:
	cr = m.G1
	cs = Fn10385(m, l3, l1+l2<<2, b+112, b+108, aL, ap, cr+68419)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cs < 0 {
		goto O
	}
	if 0 < l2 {
		p = i
		goto h
	}
	aM = (1 - l2) & 7
	if aM == 0 {
		aR = l2
		goto P
	}
	aN = l2
	aO = aM
Q:
	if i == 0 {
		goto q
	}
	aP = aN + 1
	aQ = aO + -1
	if aQ != 0 {
		aN = aP
		aO = aQ
		goto Q
	}
	aR = aP
P:
	if uint32(l2+6) < 7 {
		p = i
		goto h
	}
	aS = aR + -1
R:
	if i == 0 {
		goto q
	}
	aT = aS + 8
	if aT != 0 {
		aS = aT
		goto R
	}
	p = i
h:
	cw = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[339])))
	cx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aY == 0 {
		goto S
	}
	cy = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, p, aX)
	a = m.M
	q = cy
T:
	if q != 0 {
		goto U
	}
	aZ = 0
	S = 147
	T = aZ
	U = aZ
e:
	cd = m.G1
	Fn10295(m, cd+65630, S, cd+1741)
	a = m.M
	F = b
	V = 0
	G = T
	H = U
r:
	if G == 0 {
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ce {
		goto i
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cf
	if cf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	if H == 0 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cg {
		goto j
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ch
	if ch != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(F)+108))
	if am == 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ci {
		goto k
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cj
	if cj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		W = F
		X = V
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	if cl != 0 {
		W = F
		X = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	W = F
	X = V
d:
	m.G0 = W + 128
	return X
I:
	aI = l2
	goto J
a:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto s
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	co = m.G1
	Fn10295(m, co+65630, 146, co+1741)
	a = m.M
	W = b
	X = ao
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an + 89434
	c6 = m.G13
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, an+88888, b+80)
	a = m.M
	goto a
p:
	if l2 < 1 {
		goto V
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	p = Y
	goto h
M:
	aL = l2
	goto N
O:
	if i == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 89434
	ct = m.G13
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, Z+88888, b)
	a = m.M
	goto a
S:
	cz = m.Env.PyObject_GetAttr(m, p, aX)
	a = m.M
	q = cz
	goto T
U:
	cA = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	cB = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[340])))
	if r == ar {
		a5 = q
		goto X
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 + 1
Y:
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[341])))
	g = m.Env.PyObject_Vectorcall(m, cD, b+112|4, int32(-2147483646), r)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto u
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if g != 0 {
		goto Z
	}
	a5 = 0
X:
	a6 = 0
	aC = a5
	aD = ar
	aE = a6
	aF = a6
aa:
	aG = 0
	if aC == aG {
		x = aD
		y = aE
		z = aF
		A = aG
		goto c
	}
	ah = aC
	ai = aD
	aj = aE
	ak = aF
	al = aG
ab:
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b1 {
		x = ai
		y = aj
		z = ak
		A = al
		goto c
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b2
	if b2 != 0 {
		x = ai
		y = aj
		z = ak
		A = al
		goto c
	}
	b3 = ah
	b4 = ai
	b5 = aj
	b6 = ak
	b7 = al
ac:
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	x = b4
	y = b5
	z = b6
	A = b7
c:
	b8 = 147
	if x == 0 {
		B = b8
		C = y
		D = z
		E = A
		goto l
	}
	N = b8
	O = x
	P = y
	Q = z
	R = A
v:
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		B = N
		C = P
		D = Q
		E = R
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		B = N
		C = P
		D = Q
		E = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = N
	C = P
	D = Q
	E = R
l:
	if E == 0 {
		S = B
		T = C
		U = D
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		S = B
		T = C
		U = D
		goto e
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		S = B
		T = C
		U = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	S = B
	T = C
	U = D
	goto e
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = m.G20
	if a7 == cE {
		goto ad
	}
	cF = m.G21
	if a7 != cF {
		goto ae
	}
ad:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a8 <= 1073741823 {
		goto af
	}
	ae = 0
	c = g
	I = 0
m:
	bf = 0
	s = ae
	e = bf
	f = bf
ag:
	if I != 0 {
		goto ah
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G20
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cI != cJ {
		goto ai
	}
	if bg <= s {
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(cK+s<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(at)))
	if bh < 1073741824 {
		av = at
		bj = bh
		goto w
	}
	aw = at
x:
	br = s + 1
	d = aw
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = m.G21
	if bs == cO {
		goto ak
	}
	cP = m.G20
	if bs != cP {
		goto al
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bt != 2 {
		J = bt
		goto y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bv {
		bw = bu
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bv + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bw = cQ
am:
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bx <= 1073741823 {
		az = ax
		bD = af
		bE = bx
		goto z
	}
	K = ax
	L = af
A:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		v = K
		w = L
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG == 0 {
		bL = d
		bM = K
		bN = L
		goto B
	}
	v = K
	w = L
g:
	if f == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	c1 = m.Env.PyObject_SetAttr(m, p, w, v)
	a = m.M
	if c1 != -1 {
		s = br
		e = v
		f = w
		goto ag
	}
	N = 148
	O = c
	P = w
	Q = v
	R = 0
	goto v
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		x = l
		y = n
		z = o
		A = 0
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	aB = 0
	if b0 == aB {
		b3 = k
		b4 = l
		b5 = n
		b6 = o
		b7 = aB
		goto ac
	}
	x = l
	y = n
	z = o
	A = aB
	goto c
C:
	if 1073741823 < as {
		ae = ab
		c = ac
		I = ad
		goto m
	}
	be = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		ae = ab
		c = ac
		I = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ae = ab
	c = ac
	I = ad
	goto m
ae:
	bb = 0
	aa = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if aa != 0 {
		goto an
	}
	bc = 0
	k = g
	l = bc
	n = bb
	o = bc
	goto b
af:
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	ba = 0
	ab = ba
	as = a9
	ac = g
	ad = ba
	goto C
an:
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cG)+112))
	if bd == 0 {
		k = g
		l = aa
		n = bb
		o = 0
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = -1
	as = cH
	ac = aa
	ad = bd
	goto C
D:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	c2 = Fn10412(m)
	a = m.M
	if c2 != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	bX = m.G1
	if t != 0 {
		goto ap
	}
	bY = 18628
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX + bY
	c3 = m.G38
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bX+37992, b+64)
	a = m.M
ao:
	aC = t
	aD = c
	aE = f
	aF = e
	goto aa
ar:
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bS {
		goto F
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bT
	if bT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	ah = t
	ai = c
	aj = f
	ak = e
	al = h
	goto ab
f:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		F = b
		V = bo
		G = f
		H = e
		goto r
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	F = b
	V = bq
	G = f
	H = e
	goto r
ah:
	bk = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bk != 0 {
		br = s
		d = bk
		goto aj
	}
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto f
	}
	cL = m.G37
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = Fn10317(m, bl, cM)
	a = m.M
	if cN != 0 {
		goto as
	}
	N = 147
	O = c
	P = f
	Q = e
	R = 0
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(av))) = bj + 1
	aw = av
	goto x
ai:
	if bg <= s {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16+s<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bi {
		aw = au
		goto x
	}
	av = au
	bj = bi
	goto w
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
B:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	v = bM
	w = bN
	goto g
al:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h == 0 {
		k = d
		l = c
		n = f
		o = e
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto H
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	cY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cY)+112))
	t = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if t != 0 {
		goto at
	}
	bU = 0
	goto D
z:
	*(*int32)(unsafe.Add(a, uint32(az))) = bE + 1
	K = az
	L = bD
	goto A
au:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bB {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bB + 1
av:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741824 <= bC {
		K = ay
		L = ag
		goto A
	}
	az = ay
	bD = ag
	bE = bC
	goto z
y:
	if J < 3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cR = m.G1
	cS = m.G38
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, cR+88972, b+32)
	a = m.M
	k = d
	l = c
	n = f
	o = e
	goto b
ak:
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by == 2 {
		goto au
	}
	J = by
	goto y
aw:
	if J < 0 {
		k = d
		l = c
		n = f
		o = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	bz = m.G1
	if J == 1 {
		goto ax
	}
	bA = 18628
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz + bA
	cV = m.G38
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, bz+37992, b+48)
	a = m.M
	k = d
	l = c
	n = f
	o = e
	goto b
ax:
	bA = 89434
	goto ay
at:
	u = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if u == 0 {
		bU = 1
		goto D
	}
	cZ = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c0 = Fn10409(m, cZ, 2)
	a = m.M
	if c0 < 0 {
		goto ar
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		v = u
		w = t
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		v = u
		w = t
		goto g
	}
	bL = h
	bM = u
	bN = t
	goto B
ap:
	bY = 89434
	goto aq
}
