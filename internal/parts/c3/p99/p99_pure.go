//go:build !arm64 && !amd64

package p99

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p98"
	"unsafe"
)

func Fn1216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 5298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 100125
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, E+99579, b)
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
	Fn942(m, aF+5280, 631, aF+1742)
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
	Fn942(m, bs+5280, f, bs+1742)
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
	q = *(*int32)(unsafe.Add(a, uint32(ax+840532+ay<<2)+3740))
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
	bH = Fn1153(m, l3, l1+l2<<2, b+80, b+64, l2, R, bG+5298)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 5298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 100125
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, z+99579, b+32)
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
	cj = m.G18
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aX, ck)
	a = m.M
	if cl == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aY = Fn945(m, ab)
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
	co = m.G18
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, a1, cp)
	a = m.M
	if cq == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	a2 = Fn945(m, ac)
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
	v = Fn932(m, u+670580, ad, cr, c, cs, ct, cu)
	a = m.M
	if v == ad {
		o = l
		p = i
		goto B
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = m.G23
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
	ba = Fn931(m, w, a7, a8, a9)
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
func Fn1457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 16668
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 100125
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, F+99579, b)
	a = m.M
c:
	bs = m.G1
	Fn1341(m, bs+16649, 168, bs+2240)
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
	Fn1341(m, bp+16649, p, bp+2240)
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
	ax = Fn1458(m, j, l)
	a = m.M
	if 0 <= ax {
		goto W
	}
	A = 0
	B = l
f:
	Fn1327(m, B)
	a = m.M
	Fn1327(m, A)
	a = m.M
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = Fn1340(m, r, cr)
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
	Fn1343(m, r, d, k, e)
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
	bw = Fn1439(m, l3, l1+l2<<2, b+64, b+76, l2, L, bv+16668)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 16668
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 100125
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, D+99579, b+32)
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
	bI = m.G18
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ai, bJ)
	a = m.M
	if bK != 0 {
		goto ad
	}
	p = 176
	goto b
y:
	aj = Fn1353(m, O)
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
	Fn1343(m, r, d, k, e)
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
	bQ = m.G18
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, ap, bR)
	a = m.M
	if bS == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aq = Fn1353(m, S)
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
		bW = Fn1358(m, f, T)
		a = m.M
		l = bW
		goto w
	}
ah:
	bX = Fn1359(m, f, T)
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
	b0 = m.G18
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aC, b1)
	a = m.M
	if b2 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aD = Fn1353(m, U)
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
	b9 = m.G9
	if i == b9 {
		goto E
	}
	ca = m.G10
	if i == ca {
		goto E
	}
	cb = m.G5
	if i != cb {
		goto ao
	}
E:
	cc = m.G9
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
	cf = m.G32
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
	cg = m.G32
	ch = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, cg, W)
	a = m.M
	o = ch
I:
	if o == 0 {
		goto d
	}
	aR = 0
	aS = Fn1458(m, j, o)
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
		cj = m.G32
		ck = Fn1358(m, cj, W)
		a = m.M
		o = ck
		goto I
	}
aq:
	cl = m.G32
	cm = Fn1359(m, cl, W)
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
func Fn1947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bF, b, bG, X, Y, at, bH, bI, h, K, bJ, bK, bL, L, au int32
	var c, N, Z, aa, bM, bN, av, O, bO, bP, bQ, aw, ax, bR, bS, bT int32
	var ay, q, az, aA, bU, ab, bV, A, aB, aC, bW, bX, bY, aD, ac, B int32
	var aE, aF, aG, aH, aI, aJ, ad, bZ, b0, f, b1, aK, b2, aL, b3, b4 int32
	var d, ae, aM, aN, b5, b6, P, Q, aO, aP, aQ, aR, aS, C, af, aT int32
	var aU, r, aV, aW, ag, ah, aX, aY, i, b7, ai, j, b8, aZ, aj, a0 int32
	var ak, a1, b9, al, s, t, ca, cb, a2, a3, D, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, am, u, cl, g, cm, a4, cn, a5, co, cp, e, a6 int32
	var a7, cq, cr, E, F, a8, a9, an, ao, ba, bb, k, R, G, S, H int32
	var bc, bd, I, be, bf, bg, l, n, v, bh, T, bi, bj, bk, bl, bm int32
	var bn, w, x, bo, bp, bq, U, br, bs, ap, y, z, V, bt, bu, bv int32
	var bw, W, bx, by, bz, bA, bB, cs, aq, ar, o, p, bC, bD, bE, J int32
	var ct int64
	_, _ = bL, bQ
	as = 0
	bF = m.G0
	b = bF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	bG = m.G1
	ct = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	if l3 == as {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto a
	}
	if X == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 26067
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 100125
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, O+99579, b)
	a = m.M
a:
	bE = m.G1
	Fn1806(m, bE+26044, 128, bE+1136)
	a = m.M
	J = 0
e:
	m.G0 = b + 80
	return J
d:
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bC {
		J = p
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bD
	if bD != 0 {
		J = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	J = p
	goto e
t:
	if aq == 0 {
		J = ar
		goto e
	}
	o = aq
	p = ar
	goto d
f:
	if aa&268435456 != 0 {
		goto g
	}
	bR = m.G36
	if Z == bR {
		goto g
	}
	if aa&134217728 != 0 {
		goto g
	}
	bS = m.G36
	bT = m.Env.PyType_IsSubtype(m, Z, bS)
	a = m.M
	if bT == 0 {
		goto u
	}
g:
	ay = m.Env.PyObject_Size(m, c)
	a = m.M
	if ay == -1 {
		goto v
	}
	q = m.Env.PyLong_FromSsize_t(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	if q != 0 {
		goto K
	}
	az = 0
	ap = 138
	y = az
	z = az
w:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	if y == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	if z == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	bB = m.G1
	Fn1806(m, bB+26044, ap, bB+1136)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aq = cs
	ar = 0
	goto t
L:
	if h == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
l:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if aa&16777216 == N {
		goto f
	}
	bM = m.G9
	if c == bM {
		goto f
	}
	bN = m.G10
	if c == bN {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
M:
	aq = c
	ar = c
	goto t
r:
	if l2 != 1 {
		goto J
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	c = L
	goto l
s:
	bH = m.G1
	bI = Fn1933(m, l3, l1+l2<<2, b+56, b+52, l2, X, bH+26067)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bI < 0 {
		goto L
	}
	if l2 != 0 {
		c = h
		goto l
	}
	if h != 0 {
		c = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 26067
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 100125
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, K+99579, b+32)
	a = m.M
	goto a
I:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	goto s
x:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	ap = bo
	y = bp
	z = bq
	goto w
b:
	bo = w
	bp = 0
	bq = x
	goto x
v:
	w = 138
	x = 0
	goto b
u:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	ai = b7
P:
	j = *(*int32)(unsafe.Add(a, uint32(ai)))
	if j == 0 {
		goto Q
	}
	b8 = m.G5
	if j != b8 {
		goto R
	}
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aZ != 0 {
		ai = aZ
		goto P
	}
	aj = 0
	al = aj
	s = aj
	t = aj
S:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G12
	if ca != cb {
		goto T
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		v = c
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
	v = c
y:
	bh = *(*int32)(unsafe.Add(a, uint32(i)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = al
	if T == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	if s == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if t == 0 {
		o = c
		p = v
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		o = c
		p = v
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		o = c
		p = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = c
	p = v
	goto d
K:
	aA = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[28])))
	ab = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[29])))
	bV = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bU, ab, bV)
	a = m.M
	if A == 0 {
		goto U
	}
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = A
W:
	aE = 0
	aF = Fn1948(m, q, B)
	a = m.M
	if aE <= aF {
		goto X
	}
	w = 138
	x = aE
	goto b
U:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto z
	}
	bW = m.G18
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, aC, bX)
	a = m.M
	if bY != 0 {
		goto Y
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	w = 138
	x = aD
	goto b
z:
	ac = Fn1809(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	if ac == 0 {
		goto v
	}
	B = ac
	goto W
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
X:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	if aF == ad {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[30])))
	f = Fn1799(m, b0)
	a = m.M
	if f == 0 {
		ap = 139
		y = ad
		z = 0
		goto w
	}
	b1 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[31])))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aL == 0 {
		goto Z
	}
	b3 = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, f, aK)
	a = m.M
	d = b3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ae = 139
	if d != 0 {
		goto ab
	}
	bo = ae
	bp = f
	bq = 0
	goto x
Z:
	b4 = m.Env.PyObject_GetAttr(m, f, aK)
	a = m.M
	d = b4
	goto aa
ab:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b6 = m.G23
	if b5 == b6 {
		goto ac
	}
	aS = b + 60
	C = d
	af = 0
	aT = -2147483648
ad:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	r = Fn1802(m, C, aS, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	Fn1782(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	if r == ag {
		w = ae
		x = ag
		goto b
	}
	ah = 0
	Fn1843(m, r, ah, ah)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	w = ae
	x = ah
	goto b
ac:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aO + 1
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aP {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aP + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	aS = b + 56
	C = Q
	af = P
	aT = 1
	goto ad
R:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a0 + 1
ag:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a1 + 1
ah:
	b9 = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	al = j
	s = ak
	t = b9
	goto S
T:
	a3 = m.Env.PyNumber_Long(m, c)
	a = m.M
	if a3 != 0 {
		v = a3
		goto y
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = Fn1942(m, i, cd)
	a = m.M
	if ce != 0 {
		goto p
	}
	cf = m.G26
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = Fn1942(m, i, cg)
	a = m.M
	if ch != 0 {
		goto p
	}
	ci = m.G24
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = Fn1942(m, i, cj)
	a = m.M
	if ck != 0 {
		goto p
	}
	l = 142
	n = D
c:
	Fn1944(m, i, s, al, t)
	a = m.M
	w = l
	x = n
	goto b
p:
	am = m.G1
	Fn1806(m, am+26044, 142, am+1136)
	a = m.M
	Fn1943(m, i, b+72, b+68, b+76)
	a = m.M
	u = 144
	cl = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[30])))
	g = Fn1799(m, cl)
	a = m.M
	if g == 0 {
		l = u
		n = D
		goto c
	}
	cm = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[31])))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a5 == 0 {
		goto ai
	}
	co = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, g, a4)
	a = m.M
	e = co
aj:
	if e != 0 {
		goto ak
	}
	l = u
	n = g
	goto c
ai:
	cp = m.Env.PyObject_GetAttr(m, g, a4)
	a = m.M
	e = cp
	goto aj
ak:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto G
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = m.G23
	if cq == cr {
		goto al
	}
	k = e
	R = b + 60
	G = 0
	S = -2147483648
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = Fn1802(m, k, R, S)
	a = m.M
	Fn1782(m, G)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	I = 0
	if H == I {
		l = u
		n = I
		goto c
	}
	be = 0
	Fn1843(m, H, be, be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		l = u
		n = I
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		l = u
		n = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	l = u
	n = I
	goto c
al:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a8 + 1
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
an:
	an = 1
	ao = b + 56
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		k = E
		R = ao
		G = F
		S = an
		goto q
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		k = E
		R = ao
		G = F
		S = an
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = E
	R = ao
	G = F
	S = an
	goto q
}
func Fn1986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b0, b, aA, b1, L, aB, ae, aC, af, aD, b2, b3, ag, aE, ah, aF int32
	var N, b4, b5, b6, b7, b8, aG, ai, aj, aH, b9, aI, aJ, ak, n, o int32
	var ca, cb, cc, cd, aK, p, aL, O, al, ce, aM, cf, aN, cg, ch, c int32
	var aO, q, am, aP, aQ, an, aR, aS, P, ao, ci, cj, f, ck, aT, cl int32
	var aU, cm, cn, d, aV, aW, co, cp, ap, aq, aX, aY, aZ, a0, a1, r int32
	var Q, a2, cq, i, a3, B, a4, a5, a6, a7, R, a8, a9, ba, bb, bc int32
	var bd, cr, be, cs, bf, ct, cu, g, bg, bh, cv, bi, s, bj, bk, bl int32
	var bm, bn, C, bo, cw, cx, h, cy, bp, cz, bq, cA, cB, e, br, bs int32
	var cC, cD, ar, as, bt, bu, bv, bw, S, t, bx, by, cE, j, bz, D int32
	var bA, bB, bC, bD, T, at, au, bE, bF, bG, bH, U, V, bI, av, aw int32
	var ax, ay, az, bJ, u, v, w, x, bK, bL, y, z, E, A, F, G int32
	var H, I, bM, W, X, Y, bN, bO, k, l, bP, bQ, Z, bR, bS, aa int32
	var bT, bU, J, ab, cF, cG, cH, ac, bV, bW, ad, bX, bY, bZ, K int32
	var cI int64
	_, _ = b6, cH
	b0 = m.G0
	b = b0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aA = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	cI = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cI
	if l3 == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto o
	}
	aB = l1 + l2<<2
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
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 27952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 20997
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, N+99579, b)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	bZ = m.G1
	Fn1806(m, bZ+27929, 216, bZ+1136)
	a = m.M
	K = 0
e:
	m.G0 = b + 80
	return K
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bV {
		goto d
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bW
	if bW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 27952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 20997
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, ab+99579, b+32)
	a = m.M
	goto c
G:
	J = n + 2
	goto a
H:
	J = n + 3
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = m.Env.PyObject_Size(m, O)
	a = m.M
	if al != -1 {
		goto I
	}
	bL = 217
J:
	y = 0
	z = y
	E = y
	A = y
	F = y
	G = y
	H = y
	I = bL
g:
	Fn1782(m, E)
	a = m.M
	Fn1782(m, G)
	a = m.M
	Fn1782(m, H)
	a = m.M
	Fn1782(m, F)
	a = m.M
	bM = m.G1
	Fn1806(m, bM+27929, I, bM+1136)
	a = m.M
	if A == 0 {
		k = z
		l = aL
		goto j
	}
	W = z
	X = aL
	Y = A
K:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		k = W
		l = X
		goto j
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bO
	if bO != 0 {
		k = W
		l = X
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	k = W
	l = X
j:
	if k == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bR {
		goto l
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bS
	if bS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		K = l
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bT {
		K = l
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bU
	if bU != 0 {
		K = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	K = l
	goto e
q:
	aG = (2 - l2) & 3
	if aG == 0 {
		ak = l2
		goto L
	}
	ai = l2
	aj = b + 72 + l2<<2
	aH = aG
M:
	b9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if b9 == 0 {
		J = ai
		goto a
	}
	aI = ai + 1
	aJ = aH + -1
	if aJ != 0 {
		ai = aI
		aj = aj + 4
		aH = aJ
		goto M
	}
	ak = aI
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = ak
	o = b + 72 + ak<<2
N:
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if ca == 0 {
		J = n
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cb != 0 {
		goto O
	}
	J = n + 1
	goto a
D:
	b7 = m.G1
	b8 = Fn1933(m, l3, aB, b+56, b+72, l2, L, b7+27952)
	a = m.M
	if b8 < 0 {
		goto c
	}
	goto q
o:
	if l2 != 2 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aF {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aF + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto f
p:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	b2 = m.G1
	b3 = Fn1933(m, l3, aB, b+56, b+72, l2, L, b2+27952)
	a = m.M
	if b3 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
E:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	goto p
O:
	cc = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cc == 0 {
		goto G
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cd == 0 {
		goto H
	}
	aK = n + 4
	if aK != 2 {
		n = aK
		o = o + 16
		goto N
	}
	goto f
I:
	ce = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[34])))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aN == 0 {
		goto T
	}
	cg = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, p, aM)
	a = m.M
	c = cg
U:
	if c != 0 {
		goto V
	}
	bL = 219
	goto J
T:
	ch = m.Env.PyObject_GetAttr(m, p, aM)
	a = m.M
	c = ch
	goto U
V:
	aO = 220
	q = m.Env.PyLong_FromSsize_t(m, al)
	a = m.M
	if q != 0 {
		goto W
	}
	am = 0
	u = am
	v = am
	w = am
	x = aO
b:
	bK = 0
	z = bK
	E = bK
	A = c
	F = u
	G = v
	H = w
	I = x
	goto g
W:
	aP = 0
	aQ = Fn1987(m, q, c)
	a = m.M
	if !(aP <= aQ) {
		an = 0
		z = an
		E = q
		A = c
		F = an
		G = aP
		H = an
		I = aO
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if aQ == 0 {
		goto X
	}
	P = 221
	ao = 0
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[30])))
	f = Fn1799(m, cj)
	a = m.M
	if f == ao {
		az = ao
		goto m
	}
	ck = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[35])))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aU == 0 {
		goto Y
	}
	cm = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, f, aT)
	a = m.M
	d = cm
Z:
	if d != 0 {
		goto aa
	}
	u = 0
	v = ao
	w = f
	x = P
	goto b
m:
	bJ = 0
	u = bJ
	v = az
	w = bJ
	x = P
	goto b
X:
	cr = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[36])))
	cs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if bf == 0 {
		goto ab
	}
	ct = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, p, be)
	a = m.M
	g = ct
ac:
	bg = 0
	if g != 0 {
		goto ad
	}
	bh = 0
	u = bh
	v = bg
	w = bh
	x = 223
	goto b
Y:
	cn = m.Env.PyObject_GetAttr(m, f, aT)
	a = m.M
	d = cn
	goto Z
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G23
	if co == cp {
		goto ae
	}
	a1 = b + 60
	r = d
	Q = 0
	a2 = -2147483648
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	cq = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[37])))
	if i == 0 {
		a8 = r
		a9 = Q
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
ah:
	B = m.Env.PyObject_Vectorcall(m, r, a1, a2, i)
	a = m.M
	Fn1782(m, Q)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	R = 0
	if B != 0 {
		goto ai
	}
	a8 = 0
	a9 = R
ag:
	u = a8
	v = a9
	w = 0
	x = P
	goto b
ae:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aX {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aX + 1
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aY {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aY + 1
ak:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	a1 = b + 56
	r = ap
	Q = aq
	a2 = 1
	goto af
ai:
	ba = 0
	Fn1843(m, B, ba, ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		az = R
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		az = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	bd = 0
	u = bd
	v = R
	w = bd
	x = P
	goto b
ab:
	cu = m.Env.PyObject_GetAttr(m, p, be)
	a = m.M
	g = cu
	goto ac
ad:
	cv = m.G5
	if g == cv {
		goto w
	}
	bi = 224
	s = m.Env.PyLong_FromSsize_t(m, al)
	a = m.M
	if s == 0 {
		U = bg
		V = bi
		goto h
	}
	bj = 0
	bk = Fn1948(m, s, g)
	a = m.M
	if bj <= bk {
		goto al
	}
	bl = 0
	z = g
	E = s
	A = c
	F = bl
	G = bj
	H = bl
	I = bi
	goto g
n:
	z = g
	E = 0
	A = c
	F = av
	G = aw
	H = ax
	I = ay
	goto g
h:
	bI = 0
	av = bI
	aw = U
	ax = bI
	ay = V
	goto n
w:
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bH + 1
am:
	W = g
	X = O
	Y = c
	goto K
al:
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto x
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if bk == 0 {
		goto w
	}
	C = 225
	bo = 0
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[30])))
	h = Fn1799(m, cx)
	a = m.M
	if h != 0 {
		goto an
	}
	at = bo
	au = 0
y:
	av = at
	aw = au
	ax = 0
	ay = C
	goto n
ao:
	bE = 0
	Fn1843(m, D, bE, bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		U = T
		V = C
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		U = T
		V = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	U = T
	V = C
	goto h
an:
	cy = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[38])))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if bq == 0 {
		goto ap
	}
	cA = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, h, bp)
	a = m.M
	e = cA
aq:
	if e != 0 {
		goto ar
	}
	av = bo
	aw = 0
	ax = h
	ay = C
	goto n
ap:
	cB = m.Env.PyObject_GetAttr(m, h, bp)
	a = m.M
	e = cB
	goto aq
ar:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto z
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	cC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cD = m.G23
	if cC == cD {
		goto as
	}
	S = 0
	t = e
	bx = b + 60
	by = -2147483648
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	cE = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[37])))
	if j == 0 {
		at = S
		au = t
		goto y
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bz + 1
au:
	D = m.Env.PyObject_Vectorcall(m, t, bx, by, j)
	a = m.M
	Fn1782(m, S)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto A
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		goto B
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	T = 0
	if D != 0 {
		goto ao
	}
	at = 0
	au = T
	goto y
as:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bt {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bt + 1
av:
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bu {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bu + 1
aw:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	S = as
	t = ar
	bx = b + 56
	by = 1
	goto at
}
func Fn2028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bJ, b, bK, Z, aa, al, bL, bM, s, G, bN, bO, bP, H, am int32
	var I, z, J, an, bQ, bR, bS, K, bT, bU, bV, ao, ap, bW, aq, bX int32
	var ar, bY, bZ, k, as, at, au, av, b0, b1, l, b2, aw, b3, ax, b4 int32
	var b5, d, ay, az, aA, aB, aC, n, b6, b7, L, t, aD, aE, aF, aG int32
	var b8, aH, ab, b9, aI, A, u, aJ, aK, aL, aM, B, aN, aO, aP, aQ int32
	var aR, aS, aT, C, ac, aU, aV, aW, aX, N, ad, ca, cb, cc, aY, aZ int32
	var cd, ce, y, a0, ae, a1, O, cf, c, a2, a3, cg, a4, ch, ci, cj int32
	var a5, e, ck, a6, af, cl, a7, ag, cm, cn, a8, co, cp, cq, cr, a9 int32
	var D, ba, bb, cs, f, bc, bd, ct, be, cu, cv, cw, g, cx, bf, ah int32
	var cy, bg, cz, cA, bh, cB, cC, cD, cE, bi, P, bj, bk, bl, bm, E int32
	var Q, bn, bo, ai, bp, h, i, j, bq, br, R, S, bs, aj, bt, bu int32
	var T, U, V, bv, bw, bx, W, X, v, w, x, by, o, p, q, bz int32
	var bA, bB, bC, bD, bE, bF, bG, r, Y, bH, bI, F int32
	var cF int64
	_, _, _, _, _ = bP, bS, bV, cj, cw
	ak = 0
	bJ = m.G0
	b = bJ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	bK = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	if l3 == ak {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto b
	}
	if Z == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 28602
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 100125
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, K+99579, b+48)
	a = m.M
b:
	bF = m.G1
	Fn1806(m, bF+28553, 607, bF+1136)
	a = m.M
	F = 0
e:
	m.G0 = b + 128
	return F
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		F = r
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bH {
		F = r
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bI
	if bI != 0 {
		F = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	F = r
	goto e
p:
	bG = m.G1
	Fn1806(m, bG+28553, 608, bG+1136)
	a = m.M
	r = 0
	goto d
J:
	bW = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[40])))
	bX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if ar == 0 {
		goto K
	}
	bY = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, J, aq)
	a = m.M
	k = bY
L:
	if k == 0 {
		goto p
	}
	as = 610
	at = m.Env.PyObject_Size(m, I)
	a = m.M
	if at == -1 {
		ae = as
		goto q
	}
	au = 0
	av = m.Env.PyObject_Size(m, k)
	a = m.M
	if av == -1 {
		v = as
		w = au
		x = au
		goto c
	}
	if at <= av {
		goto M
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[30])))
	l = Fn1799(m, b1)
	a = m.M
	if l != 0 {
		goto N
	}
	ae = 611
q:
	a1 = 0
	v = ae
	w = a1
	x = a1
c:
	by = m.G1
	Fn1806(m, by+28553, v, by+1136)
	a = m.M
	o = w
	p = x
	q = 0
f:
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if p == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if o == 0 {
		r = q
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		r = q
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = q
	goto d
O:
	if s == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	J = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if J != 0 {
		goto J
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 41590
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, an+54049, b)
	a = m.M
	goto p
n:
	if l2 != 1 {
		goto I
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = am + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	I = H
	goto l
o:
	bL = m.G1
	bM = Fn1933(m, l3, l1+l2<<2, b+112, b+108, l2, Z, bL+28602)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bM < 0 {
		goto O
	}
	if l2 != 0 {
		I = s
		goto l
	}
	if s != 0 {
		I = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G + 28602
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G + 100125
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, G+99579, b+80)
	a = m.M
	goto b
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = al + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	goto o
K:
	bZ = m.Env.PyObject_GetAttr(m, J, aq)
	a = m.M
	k = bZ
	goto L
g:
	v = W
	w = 0
	x = X
	goto c
s:
	v = 615
	w = f
	x = c
	goto c
t:
	o = bw
	p = bx
	q = 0
	goto f
h:
	bv = m.G1
	Fn1806(m, bv+28553, T, bv+1136)
	a = m.M
	bw = U
	bx = V
	goto t
i:
	aj = 615
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		T = aj
		U = f
		V = c
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		T = aj
		U = f
		V = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	T = aj
	U = f
	V = c
	goto h
j:
	bs = m.G1
	Fn1806(m, bs+28553, S, bs+1136)
	a = m.M
	bw = 0
	bx = R
	goto t
a:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		R = h
		S = j
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		R = h
		S = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	R = h
	S = j
	goto j
m:
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto u
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	ai = 0
	bp = 611
	if Q == ai {
		R = ai
		S = bp
		goto j
	}
	h = ai
	i = Q
	j = bp
	goto a
R:
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		goto v
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	if bm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	E = n
	Q = L
	goto m
S:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	cf = m.G11
	c = Fn1802(m, cf, b+116, -2147483647)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if c != 0 {
		goto T
	}
	v = a0
	w = O
	x = 0
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	aW = b + 116
	aX = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[41])))
	ad = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[42])))
	if ad != ca {
		goto U
	}
	aY = 24
V:
	aZ = *(*int32)(unsafe.Add(a, uint32(N+aY)))
	if aZ == 0 {
		goto x
	}
	cd = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, aW, -2147483646, 0)
	a = m.M
	y = cd
W:
	a0 = 613
	if y != 0 {
		goto S
	}
	ae = a0
	goto q
N:
	b2 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[43])))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if ax == 0 {
		goto X
	}
	b4 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, l, aw)
	a = m.M
	d = b4
Y:
	if d != 0 {
		goto Z
	}
	E = l
	Q = 0
	goto m
X:
	b5 = m.Env.PyObject_GetAttr(m, l, aw)
	a = m.M
	d = b5
	goto Y
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	aA = 0
	aB = 611
	aC = m.Env.PyObject_Size(m, k)
	a = m.M
	if aC == -1 {
		h = aA
		i = d
		j = aB
		goto a
	}
	n = m.Env.PyLong_FromSsize_t(m, aC)
	a = m.M
	if n == 0 {
		h = aA
		i = d
		j = aB
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = m.G23
	if b6 != b7 {
		goto aa
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aD + 1
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aE {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aE + 1
ac:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	b8 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[37])))
	if aH == 0 {
		goto R
	}
	A = L
	u = aH
	aJ = b + 112
	aK = t
	aL = 1
ad:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aM + 1
ae:
	B = m.Env.PyObject_Vectorcall(m, A, aJ, aL, u)
	a = m.M
	Fn1782(m, aK)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	if B != 0 {
		goto af
	}
	aT = 0
	T = 611
	U = aT
	V = aT
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	b9 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[37])))
	if aI == ab {
		E = n
		Q = d
		goto m
	}
	A = d
	u = aI
	aJ = b + 116
	aK = ab
	aL = -2147483648
	goto ad
af:
	C = 0
	Fn1843(m, B, C, C)
	a = m.M
	ac = 611
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		W = ac
		X = C
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		W = ac
		X = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	W = ac
	X = C
	goto g
x:
	ce = m.Env.PyObject_VectorcallDict(m, N, aW, int32(-2147483646), int32(0))
	a = m.M
	y = ce
	goto W
U:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	if cb&8 == 0 {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	aY = cc
	goto V
T:
	cg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if cg == 0 {
		a4 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4 + 41590
		ch = m.G16
		ci = *(*int32)(unsafe.Add(a, uint32(ch)))
		cj = m.Env.PyErr_Format(m, ci, a4+54049, b+16)
		a = m.M
		v = 614
		w = O
		x = c
		goto c
	}
	a5 = 614
	e = m.Env.PyDict_Copy(m, c)
	a = m.M
	if e == 0 {
		v = a5
		w = O
		x = c
		goto c
	}
	ck = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[44])))
	af = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cl)+64))
	if a7 == 0 {
		goto ag
	}
	ag = 614
	cm = m.G1
	cn = m.Env.Py_EnterRecursiveCall(m, cm+10430)
	a = m.M
	if cn != 0 {
		h = c
		i = e
		j = ag
		goto a
	}
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, af, a6, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a8 != 0 {
		D = a8
		goto D
	}
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co != 0 {
		h = c
		i = e
		j = ag
		goto a
	}
	cp = m.G1
	cq = m.G19
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	m.Env.PyErr_SetString(m, cr, cp+41256)
	a = m.M
	h = c
	i = e
	j = ag
	goto a
D:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	cs = m.G11
	f = Fn1802(m, cs, b+116, -2147483647)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	if f == 0 {
		W = a5
		X = c
		goto g
	}
	ct = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ct != 0 {
		goto ah
	}
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be + 16428
	cu = m.G16
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, be+54049, b+32)
	a = m.M
	goto s
ag:
	a9 = m.Env.PyObject_Call(m, af, a6, e)
	a = m.M
	if a9 != 0 {
		D = a9
		goto D
	}
	h = c
	i = e
	j = 614
	goto a
ah:
	g = m.Env.PyDict_Copy(m, f)
	a = m.M
	if g == 0 {
		goto s
	}
	cx = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[44])))
	ah = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cy)+64))
	if bg == 0 {
		goto ai
	}
	cz = m.G1
	cA = m.Env.Py_EnterRecursiveCall(m, cz+10430)
	a = m.M
	if cA != 0 {
		goto i
	}
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, ah, bf, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bh != 0 {
		P = bh
		goto G
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB != 0 {
		goto i
	}
	cC = m.G1
	cD = m.G19
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	m.Env.PyErr_SetString(m, cE, cC+41256)
	a = m.M
	goto i
G:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		o = f
		p = c
		q = P
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		o = f
		p = c
		q = P
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = f
	p = c
	q = P
	goto f
ai:
	bi = m.Env.PyObject_Call(m, ah, bf, g)
	a = m.M
	if bi == 0 {
		goto i
	}
	P = bi
	goto G
}
func Fn2497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, r, bz, K, L, ag, N, bA, bB, ah, bC, ai, bD, aj, O int32
	var ak, bE, al, bF, am, P, an, bG, ao, bH, ap, Q, aq, bI, ar, bJ int32
	var as, R, at, bK, s, au, S, bL, t, bM, bN, bO, u, av, aw, T int32
	var ax, bP, l, bQ, ay, az, bR, aA, bS, bT, aB, U, bU, bV, bW, bX int32
	var v, aC, w, V, c, W, X, Y, bY, aD, bZ, n, b0, b1, x, b2 int32
	var b3, b4, y, aE, aF, z, aG, aH, A, aI, aJ, B, aK, aL, C, aM int32
	var aN, aO, Z, b5, b6, b7, b8, aP, f, b9, ca, cb, cc, cd, aa, aQ int32
	var aR, aS, ce, aT, cf, aU, cg, aV, ch, ci, d, aW, cj, ab, ck, o int32
	var aX, aY, cl, cm, cn, aZ, g, co, cp, ac, ad, a0, a1, a2, a3, e int32
	var h, a4, a5, a6, cq, k, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var ae, bh, bi, i, j, bj, D, p, bk, bl, E, bm, bn, F, bo, bp int32
	var G, bq, br, H, bs, bt, I, bu, bv, J, bw, bx, q int32
	var af, cr, cs, ct int64
	_, _ = bO, b4
	by = m.G0
	b = by - 128
	m.G0 = b
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	r = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	cr = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	if l3 == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto g
	}
	if K == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 67899
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 100125
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, x+99579, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	aO = m.G1
	Fn2362(m, aO+67873, 395, aO+2486)
	a = m.M
	q = 0
c:
	m.G0 = b + 128
	return q
w:
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if E == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		q = p
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		q = p
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	q = p
	goto c
a:
	bj = m.G1
	Fn2362(m, bj+67873, j, bj+2486)
	a = m.M
	D = i
	p = 0
	goto w
d:
	aW = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[49])))
	ab = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[50])))
	ck = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ab, ck)
	a = m.M
	if o == 0 {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		g = o
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aX + 1
	g = o
y:
	co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cp = m.G23
	if co == cp {
		goto K
	}
	e = 0
	h = g
	a4 = -2147483648
	a5 = b + 96 | 4
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	a6 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	k = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[52])))
	if k == 0 {
		goto M
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a7 + 1
N:
	a8 = m.Env.PyObject_Vectorcall(m, h, a5, a4, k)
	a = m.M
	if e == 0 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto r
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto z
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if a8 != 0 {
		D = d
		p = a8
		goto w
	}
	i = d
	j = 419
	goto a
e:
	ce = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aT {
		goto O
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aT + 1
O:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = m.G5
	if 1073741823 < aU {
		d = cg
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	ch = m.G5
	if aV != 0 {
		d = ch
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ci = m.G5
	d = ci
	goto d
B:
	if aS != 0 {
		goto e
	}
	d = c
	goto d
f:
	aP = 416
	f = m.Env.PyObject_RichCompare(m, c, n, int32(2))
	a = m.M
	if f != 0 {
		goto P
	}
	i = c
	j = aP
	goto a
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G34
	if Z == b5 {
		goto f
	}
	b6 = m.G12
	if Z != b6 {
		goto R
	}
	if c == n {
		goto e
	}
	goto f
s:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
S:
	bZ = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[53])))
	b0 = m.G5
	if n != b0 {
		goto Q
	}
	b1 = m.G5
	if c != b1 {
		goto f
	}
	goto e
u:
	if l2 != 1 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bP = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(bP)))
	if l < 1073741824 {
		goto U
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
V:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	U = bR
W:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bU
	if 1073741823 < U {
		goto C
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = U + 1
C:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[53])))
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aC + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = m.G5
	V = w
	c = v
	W = w
	X = w
	Y = w
	goto s
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
v:
	N = 0
	bA = m.G1
	bB = Fn2467(m, l3, l1+l2<<2, b+96, N, b+64, l2, K, bA+67899, N)
	a = m.M
	if bB < N {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah != 0 {
		O = ah
		goto Y
	}
	bC = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ai {
		goto Z
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ai + 1
Z:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	O = aj
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak != 0 {
		P = ak
		goto aa
	}
	bE = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < al {
		goto ab
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = al + 1
ab:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	P = am
aa:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an != 0 {
		Q = an
		goto ac
	}
	bG = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ao {
		goto ad
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ao + 1
ad:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	Q = ap
ac:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq != 0 {
		R = aq
		goto ae
	}
	bI = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ar {
		goto af
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ar + 1
af:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	R = as
ae:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if at != 0 {
		S = at
		goto ag
	}
	bK = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[53])))
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	S = s
ag:
	if l2 != 0 {
		V = R
		c = S
		W = O
		X = P
		Y = Q
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bL != 0 {
		V = R
		c = S
		W = O
		X = P
		Y = Q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 67899
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, t+99579, b+32)
	a = m.M
	goto g
H:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	goto v
aj:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = l + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	if l < 1073741822 {
		goto ak
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bS
	goto C
U:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	if l != 1073741823 {
		goto aj
	}
	goto V
ak:
	bT = m.G5
	aB = l + 3
	*(*int32)(unsafe.Add(a, uint32(bT))) = aB
	U = aB
	goto W
R:
	b7 = m.G14
	if Z != b7 {
		goto f
	}
	if c == n {
		goto e
	}
	b8 = m.Env.PyUnicode_Equal(m, c, n)
	a = m.M
	aS = base.B2i32(b8 != 0)
	goto B
P:
	b9 = m.G9
	if f == b9 {
		goto D
	}
	ca = m.G10
	if f == ca {
		goto D
	}
	cb = m.G5
	if f != cb {
		goto al
	}
D:
	cc = m.G9
	aa = base.B2i32(f == cc)
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if 0 <= aa {
		aS = aa
		goto B
	}
	i = c
	j = aP
	goto a
al:
	cd = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	aa = cd
	goto am
J:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto F
	}
	cl = m.G18
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aY, cm)
	a = m.M
	if cn != 0 {
		goto an
	}
	i = d
	j = 419
	goto a
F:
	aZ = Fn2378(m, ab)
	a = m.M
	if aZ != 0 {
		g = aZ
		goto y
	}
	i = d
	j = 419
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
K:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0 + 1
ao:
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a1 + 1
ap:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	e = ad
	h = ac
	a4 = 1
	a5 = b + 96
	goto L
M:
	if e == 0 {
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto t
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ae = 419
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		i = d
		j = ae
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		i = d
		j = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = d
	j = ae
	goto a
}
func Fn2571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, b, i, bF, T, U, ag, V, ah, W, bG, bH, ai, bI, aj, bJ int32
	var ak, n, al, bK, am, bL, an, o, ao, bM, ap, bN, aq, p, ar, bO int32
	var as, bP, at, q, au, bQ, av, bR, aw, r, ax, bS, ay, bT, az, s int32
	var bU, X, bV, Y, aA, Z, aB, bW, h, bX, aC, aD, bY, aE, bZ, b0 int32
	var aF, aa, b1, b2, aG, t, b3, b4, b5, b6, b7, ab, b8, b9, aH, ca int32
	var cb, ac, cc, cd, f, u, v, w, x, y, z, aI, ce, cf, cg, ad int32
	var ch, j, aJ, aK, ci, cj, ck, aL, d, cl, cm, ae, af, aM, aN, aO int32
	var aP, c, e, aQ, aR, aS, cn, g, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, k, A, a6, a7, B, a8, a9, C, ba, bb, D int32
	var bc, bd, E, be, bf, F, bg, bh, G, bi, bj, H, bk, bl, bm, I int32
	var co, cp, cq, J, bn, bo, K, bp, bq, L, br, bs, N, bt, bu, O int32
	var bv, bw, P, bx, by, Q, bz, bA, R, bB, bC, bD, l int32
	var S, cr, cs, ct, cu int64
	_, _ = b5, cq
	bE = m.G0
	b = bE - 144
	m.G0 = b
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	i = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	cr = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	if l3 == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
	}
	if T == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 67447
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 20997
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, t+99579, b)
	a = m.M
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if R == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	bD = m.G1
	Fn2362(m, bD+67421, 3914, bD+2486)
	a = m.M
	l = 0
c:
	m.G0 = b + 144
	return l
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 67447
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 20997
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, I+99579, b+32)
	a = m.M
	goto e
d:
	aI = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cg = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[49])))
	ad = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[50])))
	ch = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ad, ch)
	a = m.M
	if j == 0 {
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		d = j
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ + 1
	d = j
z:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cm = m.G23
	if cl == cm {
		goto I
	}
	c = 0
	e = d
	aQ = b + 96 | 4
	aR = -2147483648
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	aS = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cn
	g = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[60])))
	if g == 0 {
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aT + 1
L:
	aU = m.Env.PyObject_Vectorcall(m, e, aQ, aR, g)
	a = m.M
	if c == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if aU == 0 {
		goto a
	}
	k = aU
M:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto s
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto t
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H == 0 {
		l = k
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		l = k
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	l = k
	goto c
C:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	if 1073741823 < ab {
		goto N
	}
	b9 = m.G5
	aH = ab + 1
	*(*int32)(unsafe.Add(a, uint32(b9))) = aH
	ac = aH
O:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cc
	if 1073741823 < ac {
		goto P
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ac + 1
P:
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	u = f
	v = f
	w = f
	x = f
	y = f
	z = f
	goto d
D:
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ab = b7
	goto C
v:
	if l2 != 2 {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	bW = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(bW)))
	if h < 1073741824 {
		goto S
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bX
T:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	bY = *(*int32)(unsafe.Add(a, uint32(aD)))
	aa = bY
U:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	if 1073741823 < aa {
		goto D
	}
	b2 = m.G5
	aG = aa + 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = aG
	ab = aG
	goto C
w:
	W = 0
	bG = m.G1
	bH = Fn2467(m, l3, l1+l2<<2, b+96, W, b+64, l2, T, bG+67447, W)
	a = m.M
	if bH < W {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai != 0 {
		n = ai
		goto V
	}
	bI = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aj {
		goto W
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aj + 1
W:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	n = ak
V:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al != 0 {
		o = al
		goto X
	}
	bK = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < am {
		goto Y
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = am + 1
Y:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	o = an
X:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao != 0 {
		p = ao
		goto Z
	}
	bM = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ap {
		goto aa
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = ap + 1
aa:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	p = aq
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar != 0 {
		q = ar
		goto ab
	}
	bO = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < as {
		goto ac
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = as + 1
ac:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	q = at
ab:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au != 0 {
		r = au
		goto ad
	}
	bQ = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < av {
		goto ae
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = av + 1
ae:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	r = aw
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ax != 0 {
		s = ax
		goto af
	}
	bS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ay {
		goto ag
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ay + 1
ag:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	s = az
af:
	if 1 < uint32(l2) {
		u = n
		v = s
		w = o
		x = p
		y = q
		z = r
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bU == 0 {
		bm = l2
		goto y
	}
	X = l2 + 1
	if X == 2 {
		u = n
		v = s
		w = o
		x = p
		y = q
		z = r
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+64+X<<2)))
	if bV == 0 {
		bm = X
		goto y
	}
	u = n
	v = s
	w = o
	x = p
	y = q
	z = r
	goto d
x:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ah {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ah + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	goto w
F:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ag {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ag + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	goto x
aj:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	if h < 1073741822 {
		goto ak
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	goto D
S:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	if h != 1073741823 {
		goto aj
	}
	goto T
ak:
	b0 = m.G5
	aF = h + 3
	*(*int32)(unsafe.Add(a, uint32(b0))) = aF
	aa = aF
	goto U
N:
	ca = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ac = cb
	goto O
a:
	a5 = m.G1
	Fn2362(m, a5+67421, 3952, a5+2486)
	a = m.M
	k = 0
	goto M
H:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto al
	}
	ci = m.G18
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aK, cj)
	a = m.M
	if ck == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aL = Fn2378(m, ad)
	a = m.M
	if aL == 0 {
		goto a
	}
	d = aL
	goto z
I:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aM + 1
am:
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aN + 1
an:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	c = af
	e = ae
	aQ = b + 96
	aR = 1
	goto J
K:
	if c == 0 {
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76841
	bL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	aq = k + 4790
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
	as = k + 20997
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, k+99579, b)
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
	Fn2794(m, ax+72774, 747, ax+779)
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
	Fn2794(m, bq+72774, c, bq+779)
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
	m.Env.PyErr_SetString(m, bK, bI+41105)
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
	bz = Fn2901(m, l3, l1+l2<<2, b+64, b+80, l2, I, by+76841)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 100125
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, u+99579, b+32)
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
	aq = k + 5543
	goto F
G:
	ar = 1
	goto H
I:
	as = k + 100125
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
	b3 = m.G10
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
	b5 = m.G10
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
	b9 = m.G18
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, a0, ca)
	a = m.M
	if cb != 0 {
		goto ap
	}
	c = 752
	goto a
x:
	a1 = Fn2797(m, V)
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
	a5 = Fn2988(m, f, cd)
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
	ch = m.G14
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
	ck = m.G26
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	q = Fn2784(m, cl, b+68, -2147483647, a7)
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
	Fn2831(m, q, ba, ba)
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
func Fn3296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 3507
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F + 100125
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, F+99579, c)
	a = m.M
e:
	be = m.G1
	Fn3208(m, be+3500, 165, be+2168)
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
	Fn3195(m, aa)
	a = m.M
	bf = m.G1
	Fn3208(m, bf+3500, ab, bf+2168)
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
	bA = m.G9
	if q == b {
		r = bA
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = m.G13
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
	bC = m.G10
	bD = m.G9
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
	b6 = m.G9
	if u == b {
		v = b6
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = m.G13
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
	b8 = m.G10
	b9 = m.G9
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
	cC = m.G9
	if y == b {
		z = cC
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cD = m.G13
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
	cE = m.G10
	cF = m.G9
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
	bt = m.G37
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	Fn3265(m, bu, az)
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
	bl = Fn3264(m, l3, l1+l2<<2, c+64, c+76, l2, ad, bk+3507)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D + 3507
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D + 100125
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, D+99579, c+32)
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
	aN = m.G9
	ak = base.B2i32(h == aN)
	if h == aN {
		d = h
		j = ak
		goto b
	}
	b2 = m.G10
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
	bR = m.G34
	if ah == bR {
		goto l
	}
	bS = m.G12
	if ah != bS {
		goto ai
	}
	bT = m.G9
	if b != s {
		goto l
	}
	d = bT
	j = 1
	goto b
B:
	bL = m.G9
	if l == bL {
		goto C
	}
	bM = m.G10
	if l == bM {
		goto C
	}
	bN = m.G5
	if l != bN {
		goto aj
	}
C:
	aG = m.G9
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
	bJ = m.G36
	if aC != bJ {
		goto u
	}
	bK = Fn3297(m, q, b)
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
	bH = m.G10
	bI = m.G9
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
	bU = m.G13
	if ah != bU {
		goto l
	}
	bV = m.G9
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
	bW = m.G9
	if J == 0 {
		d = bW
		j = aJ
		goto b
	}
ap:
	b1 = m.G10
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
	b0 = m.G9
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
	a1 = m.G9
	aq = base.B2i32(i == a1)
	if i == a1 {
		e = i
		k = aq
		goto c
	}
	cy = m.G10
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
	cn = m.G34
	if an == cn {
		goto m
	}
	co = m.G12
	if an != co {
		goto as
	}
	cp = m.G9
	if b != w {
		goto m
	}
	e = cp
	k = 1
	goto c
G:
	ch = m.G9
	if n == ch {
		goto H
	}
	ci = m.G10
	if n == ci {
		goto H
	}
	cj = m.G5
	if n != cj {
		goto at
	}
H:
	aU = m.G9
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
	cf = m.G36
	if aQ != cf {
		goto w
	}
	cg = Fn3297(m, u, b)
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
	cd = m.G10
	ce = m.G9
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
	cq = m.G13
	if an != cq {
		goto m
	}
	cr = m.G9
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
	cs = m.G9
	if Q == 0 {
		e = cs
		k = aX
		goto c
	}
az:
	cx = m.G10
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
	cw = m.G9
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
	cT = m.G34
	if at == cT {
		goto q
	}
	cU = m.G12
	if at != cU {
		goto aC
	}
	cV = m.G9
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
	cN = m.G9
	if o == cN {
		goto M
	}
	cO = m.G10
	if o == cO {
		goto M
	}
	cP = m.G5
	if o != cP {
		goto aD
	}
M:
	a8 = m.G9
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
	cL = m.G36
	if a4 != cL {
		goto y
	}
	cM = Fn3297(m, y, b)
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
	cJ = m.G10
	cK = m.G9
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
	cW = m.G13
	if at != cW {
		goto q
	}
	cX = m.G9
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
	cY = m.G9
	if W == 0 {
		f = cY
		goto d
	}
aJ:
	c3 = m.G10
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
	c2 = m.G9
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
func Fn5171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, bH, b, q, bI, bJ, ag, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var ah, K, bT, ai, bU, bV, s, aj, ak, bW, t, al, am, bX, bY, r int32
	var an, ao, C, bZ, ap, L, b0, aq, b1, b2, ar, D, as, u, at, b3 int32
	var b4, b5, c, au, av, aw, b6, N, b7, b8, b9, ca, cb, cc, ax, ay int32
	var cd, az, aA, aB, aC, ce, cf, cg, ch, aD, ci, cj, E, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aE, f, cx, O, cy, cz int32
	var cA, cB, cC, P, aF, aG, cD, cE, cF, cG, cH, cI, Q, aH, aI, d int32
	var cJ, aJ, cK, cL, cM, cN, cO, cP, aK, aL, cQ, aM, aN, x, aO, aP int32
	var cR, aQ, cS, aR, aS, cT, cU, F, aT, aU, G, H, e, aV, aW, R int32
	var aX, aY, aZ, a0, cV, I, a1, a2, k, cW, y, S, cX, g, cY, h int32
	var cZ, c0, c1, c2, a3, c3, a4, T, a5, U, V, a6, a7, W, a8, c4 int32
	var z, a9, X, Y, ba, c5, bb, Z, v, c6, c7, c8, J, aa, bc, ab int32
	var bd, c9, be, ac, bf, da, bg, A, ad, db, ae, dc, i, bh, bi, dd int32
	var bj, j, bk, l, bl, bm, bn, bo, B, bp, bq, br, bs, n, o, p int32
	var bt, bu, bv, bw, bx, by, bz, de, df, w, bA, bB, dg, dh, bC, bD int32
	var bE, bF, di, bG int32
	var dj int64
	_, _ = cw, cC
	af = 0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bI {
	case 0:
		goto J
	case 1:
		goto K
	default:
		bG = af
	}
L:
	m.G0 = b + 80
	return bG
s:
	di = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bG = di
	goto L
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5082(m, l0)
	a = m.M
	goto s
b:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cW == 0 {
		goto h
	}
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if S != 0 {
		goto M
	}
	g = 0
N:
	cY = m.G27
	h = *(*int32)(unsafe.Add(a, uint32(cY)))
	if g == h {
		i = S
		goto O
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+84))
	if -1 < c0 {
		goto l
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if c1&64 == 0 {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c2)+84))
	if -1 < a3 {
		goto t
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if c3&64 == 0 {
		goto t
	}
	a4 = 1
	if g == h {
		z = a4
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if T == 0 {
		goto P
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if 1 <= a5 {
		goto Q
	}
	a9 = 0
R:
	ae = a9
u:
	if ae == 0 {
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(y)+88))
	i = dc
O:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = bh
	if i != 0 {
		goto S
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)+92))
	dd = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	n = dd
	o = bj
	p = bh
e:
	if n == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if p == 0 {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto n
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto o
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bz + 37669
	de = m.G6
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	w = m.Env.PyObject_CallFunction(m, df, bz+20997, b)
	a = m.M
	if w != 0 {
		goto T
	}
	if i == 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB == 0 {
		bE = i
		goto v
	}
c:
	bF = m.G1
	Fn5072(m, bF+89794, k, bF+1422)
	a = m.M
	goto h
U:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto s
i:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		goto h
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = a0 + 1
	goto h
a:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if e == 1 {
		goto U
	}
	if e != 0 {
		k = aw
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto i
j:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	e = G
	goto a
q:
	cJ = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[83])))
	if aJ != cK {
		goto V
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cL == 0 {
		goto W
	}
	cM = m.G1
	cN = m.G6
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetString(m, cO, cM+3259)
	a = m.M
	x = -1
x:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		e = x
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP == 0 {
		G = x
		H = d
		goto j
	}
	e = x
	goto a
k:
	if f != 0 {
		goto X
	}
	Fn5172(m, c)
	a = m.M
	e = -1
	goto a
Y:
	if 1073741823 < D {
		k = C
		goto b
	}
	aE = D + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		k = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = C
	goto b
K:
	if l2 != 0 {
		goto i
	}
	k = 96
	goto b
J:
	bJ = m.G5
	if l2 == bJ {
		goto Z
	}
	ag = 92
	if l2 == 0 {
		k = ag
		goto b
	}
	bK = m.G1
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.Env.PyErr_SetString(m, bM, bK+54604)
	a = m.M
	k = ag
	goto b
Z:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[84])))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bR = m.Env.PyObject_SetItem(m, bO, bP, bQ)
	a = m.M
	if !(0 <= bR) {
		k = 93
		goto b
	}
	bS = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[85])))
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if ai == 0 {
		goto aa
	}
	bU = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, K, ah)
	a = m.M
	s = bU
ab:
	if s != 0 {
		goto ac
	}
	k = 94
	goto b
aa:
	bV = m.Env.PyObject_GetAttr(m, K, ah)
	a = m.M
	s = bV
	goto ab
ac:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto y
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bW = m.G5
	if s != bW {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(q)+16))
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = al + 1
ad:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	r = m.Env.PyObject_VectorcallMethod(m, bY, b+48, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	C = 95
	if r == 0 {
		k = C
		goto b
	}
	bZ = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[85])))
	L = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if aq == 0 {
		goto ae
	}
	b1 = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, L, ap, r)
	a = m.M
	ar = b1
af:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if ar < 0 {
		goto Y
	}
	if 1073741823 < D {
		goto r
	}
	as = D + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	u = *(*int32)(unsafe.Add(a, uint32(q)+16))
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
ag:
	dj = *(*int64)(unsafe.Add(a, uint32(q)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = base.I64_rotl(dj, int64(32))
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	c = m.Env.PyObject_VectorcallMethod(m, b5, b+48, int32(-2147483644), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	aw = 96
	if c == 0 {
		k = aw
		goto b
	}
	b6 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[83])))
	if N != b7 {
		goto ah
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b8 == 0 {
		goto ai
	}
	b9 = m.G1
	ca = m.G6
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetString(m, cb, b9+3259)
	a = m.M
	e = -1
	goto a
ae:
	b2 = m.Env.PyObject_SetAttr(m, L, ap, r)
	a = m.M
	ar = b2
	goto af
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(N)+40))
	if aB == 0 {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		goto B
	}
	ce = m.T0[aC].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	f = ce
	goto k
ai:
	cc = m.G5
	ax = Fn5087(m, c, cc, b+76)
	a = m.M
	if ax != 1 {
		e = ax
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(cd)+40))
	if az == 0 {
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if aA == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aA
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	e = 1
	goto a
B:
	cf = m.G72
	if N != cf {
		goto D
	}
	cg = m.Env.PyGen_GetCode(m, c)
	a = m.M
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+25)))
	if ch&1 == 0 {
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aD {
		d = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
	d = c
	goto q
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[87])))
	E = m.Env.PyObject_VectorcallMethod(m, cj, b+48, int32(-2147483647), int32(0))
	a = m.M
	if E != 0 {
		f = E
		goto k
	}
	ck = m.G4
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_ExceptionMatches(m, cl)
	a = m.M
	if cm == 0 {
		f = E
		goto k
	}
	cn = m.G1
	co = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[87])))
	cq = m.Env.PyObject_HasAttr(m, c, cp)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, co)
	a = m.M
	if cq != 0 {
		f = E
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cs
	ct = m.G1
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, ct+37877, b+32)
	a = m.M
	e = -1
	goto a
X:
	cx = m.Env.PyIter_Check(m, f)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cx != 0 {
		goto ak
	}
	cy = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cy
	cz = m.G1
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, cz+99919, b+16)
	a = m.M
	P = -1
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		e = P
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG == 0 {
		G = P
		H = f
		goto j
	}
	e = P
	goto a
ak:
	cD = m.G73
	cE = m.G1
	if O == cD {
		goto al
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[83])))
	if O != cF {
		d = f
		goto q
	}
al:
	cG = m.G1
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	m.Env.PyErr_SetString(m, cI, cG+54731)
	a = m.M
	Q = -1
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		e = Q
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI == 0 {
		G = Q
		H = f
		goto j
	}
	e = Q
	goto a
V:
	cR = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	aQ = m.T0[cR].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	if aQ == 0 {
		goto am
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cS)+40))
	if aR == 0 {
		goto E
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if aS == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aS
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	e = 1
	goto a
W:
	cP = m.G5
	aK = Fn5087(m, d, cP, b+76)
	a = m.M
	if aK != 1 {
		x = aK
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cQ)+40))
	if aM == 0 {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if aN == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aN
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	x = 1
	goto x
am:
	cT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cU = Fn5102(m, cT, b+76)
	a = m.M
	if cU != 0 {
		goto ao
	}
	F = 0
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		e = F
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		e = F
		goto a
	}
	G = F
	H = d
	goto j
ao:
	F = -1
	goto ap
M:
	cX = *(*int32)(unsafe.Add(a, uint32(S)+4))
	g = cX
	goto N
l:
	db = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	ae = db
	goto u
t:
	if a3&67108864 == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= X {
		goto aq
	}
	ad = 0
G:
	ae = ad
	goto u
d:
	a9 = z
	goto R
P:
	W = g
ar:
	if W == 0 {
		goto as
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if a8 != h {
		W = a8
		goto ar
	}
	z = a4
	goto d
Q:
	U = T + 16
	V = a5 + -1
at:
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	a7 = base.B2i32(a6 == h)
	if a6 == h {
		z = a7
		goto d
	}
	if V != 0 {
		U = U + 4
		V = V + -1
		goto at
	}
	z = a7
	goto d
as:
	c4 = m.G21
	z = base.B2i32(h == c4)
	goto d
aq:
	Y = h + 16
	ba = X
au:
	c5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if g == c5 {
		goto av
	}
	bb = ba + -1
	if bb != 0 {
		Y = Y + 4
		ba = bb
		goto au
	}
	Z = 0
aw:
	v = *(*int32)(unsafe.Add(a, uint32(h+16+Z<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+84))
	if -1 < c7 {
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if c8&64 == 0 {
		goto f
	}
	J = 1
	if g == v {
		A = J
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if aa == 0 {
		goto ax
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bc < 1 {
		goto f
	}
	ab = aa + 16
	bd = bc
ay:
	c9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if c9 == v {
		A = J
		goto g
	}
	be = bd + -1
	if be == 0 {
		goto f
	}
	ab = ab + 4
	bd = be
	goto ay
av:
	ad = 1
	goto G
g:
	ad = A
	goto G
az:
	A = 0
	goto g
f:
	bg = Z + 1
	if bg != X {
		Z = bg
		goto aw
	}
	goto az
ax:
	ac = g
aA:
	if ac == 0 {
		goto aB
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if bf != v {
		ac = bf
		goto aA
	}
	A = J
	goto g
aB:
	da = m.G21
	if v == da {
		A = J
		goto g
	}
	goto f
S:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bk + 1
aC:
	l = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	if l == 0 {
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bl + 1
H:
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bm + 1
aD:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bn + 1
aE:
	bo = *(*int32)(unsafe.Add(a, uint32(y)+92))
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = i
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	if l == 0 {
		n = B
		o = 0
		p = j
		goto e
	}
aF:
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		n = B
		o = l
		p = j
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		n = B
		o = l
		p = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = B
	o = l
	p = j
	goto e
I:
	if l != 0 {
		goto aF
	}
	n = B
	o = 0
	p = j
	goto e
v:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto c
T:
	m.Env.PyException_SetCause(m, w, i)
	a = m.M
	dg = m.G6
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.Env.PyErr_SetObject(m, dh, w)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto c
	}
	bE = w
	goto v
}
func Fn6816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, s, bz, ah, Q, R, ai, S, aj, T, ak, U, al, bA, bB int32
	var am, bC, t, an, l, ao, bD, u, ap, n, aq, v, ar, o, bE, V int32
	var bF, W, bG, w, as, X, Y, at, Z, au, aa, av, bH, x, aw, ax int32
	var bI, y, ay, z, az, p, bJ, aA, aB, bK, bL, bM, h, q, i, f int32
	var bN, bO, bP, d, aC, bQ, bR, aD, aE, A, ab, bS, bT, bU, aF, aG int32
	var bV, bW, c, aH, aI, j, ac, aJ, ad, bX, g, aK, bY, bZ, B, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, b0, aT, b1, aU, b2, b3, aV, b4, aW int32
	var b5, aX, b6, b7, aY, b8, aZ, b9, a0, ca, cb, cc, cd, a1, a2, a3 int32
	var a4, ae, a5, a6, a7, e, a8, k, C, a9, ba, D, bb, bc, E, bd int32
	var be, F, bf, bg, G, bh, bi, H, bj, bk, af, I, ce, cf, cg, J int32
	var bl, bm, K, bn, bo, L, bp, bq, N, br, bs, O, bt, bu, P, bv int32
	var bw, bx, r int32
	var ag, ch, ci, cj int64
	_, _, _ = bJ, bM, cg
	by = m.G0
	b = by - 128
	m.G0 = b
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	s = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	ch = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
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
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 20997
	bJ = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto F
	}
	aA = p + 4790
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 3 {
		goto H
	}
	aB = 4
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, p+99579, b)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	bx = m.G1
	Fn6649(m, bx+73488, 191, bx+1841)
	a = m.M
	r = 0
d:
	m.G0 = b + 128
	return r
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 20997
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, I+99579, b+32)
	a = m.M
	goto e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto J
	}
	bN = m.G1
	bO = m.G6
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	m.Env.PyErr_SetString(m, bP, bN+41105)
	a = m.M
	e = 200
a:
	a8 = m.G1
	Fn6649(m, a8+73488, e, a8+1841)
	a = m.M
	k = 0
v:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		r = k
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		r = k
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		r = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	r = k
	goto d
q:
	switch l2 + -3 {
	case 0:
		X = 0
		goto w
	case 1:
		goto K
	default:
		goto E
	}
r:
	bA = m.G1
	bB = Fn6781(m, l3, l1+l2<<2, b+64, b+96, l2, Q, bA+76841)
	a = m.M
	if bB < 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		l = am
		goto L
	}
	bC = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[92])))
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	l = t
L:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		n = ao
		goto N
	}
	bD = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[93])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	n = u
N:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aq != 0 {
		o = aq
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ar + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	o = v
P:
	if 2 < uint32(l2) {
		h = l
		q = o
		i = n
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bE != 0 {
		goto R
	}
	af = l2
	goto k
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	goto r
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	goto s
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	goto t
D:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto u
R:
	V = l2 + 1
	if V == 3 {
		h = l
		q = o
		i = n
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+96+V<<2)))
	if bF == 0 {
		af = V
		goto k
	}
	W = l2 + 2
	if W == 3 {
		h = l
		q = o
		i = n
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+96+W<<2)))
	if bG == 0 {
		af = W
		goto k
	}
	h = l
	q = o
	i = n
	goto b
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if X != 0 {
		ax = X
		goto Z
	}
	bH = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[92])))
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	ax = x
Z:
	bI = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[93])))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	h = ax
	q = z
	i = y
	goto b
K:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	X = w
	goto w
F:
	aA = p + 5543
	goto G
H:
	aB = 3
	goto I
J:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
ae:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aD = b + 68
	aE = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[94])))
	ab = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[95])))
	if ab != bS {
		goto af
	}
	aF = 24
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(A+aF)))
	if aG == 0 {
		goto x
	}
	bV = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, aD, -2147483646, 0)
	a = m.M
	c = bV
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	j = 200
	if c == 0 {
		e = j
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		ad = ac
		goto ai
	}
	aJ = ac + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	ad = aJ
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bX = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[96])))
	if g == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aK + 1
ak:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[97])))
	B = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483645), g)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if B == 0 {
		e = j
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	b0 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[98])))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b1)+76))
	if aU == 0 {
		goto al
	}
	b2 = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, d, aT, h)
	a = m.M
	aV = b2
am:
	if 0 <= aV {
		goto an
	}
	e = 202
	goto a
x:
	bW = m.Env.PyObject_VectorcallDict(m, A, aD, int32(-2147483646), int32(0))
	a = m.M
	c = bW
	goto ah
af:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+85)))
	if bT&8 == 0 {
		goto x
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	aF = bU
	goto ag
aj:
	if 1073741823 < ad {
		e = j
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		a6 = ae
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		e = j
		goto a
	}
	a6 = a5
ao:
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		e = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = j
	goto a
al:
	b3 = m.Env.PyObject_SetAttr(m, d, aT, h)
	a = m.M
	aV = b3
	goto am
an:
	b4 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[99])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b5)+76))
	if aX == 0 {
		goto ap
	}
	b6 = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, d, aW, i)
	a = m.M
	aY = b6
aq:
	if 0 <= aY {
		goto ar
	}
	e = 203
	goto a
ap:
	b7 = m.Env.PyObject_SetAttr(m, d, aW, i)
	a = m.M
	aY = b7
	goto aq
ar:
	b8 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[100])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if a0 == 0 {
		goto as
	}
	ca = m.G5
	cb = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, d, aZ, ca)
	a = m.M
	a1 = cb
at:
	if 0 <= a1 {
		goto au
	}
	e = 204
	goto a
as:
	cc = m.G5
	cd = m.Env.PyObject_SetAttr(m, d, aZ, cc)
	a = m.M
	a1 = cd
	goto at
au:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		k = a2
		goto v
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	k = a4
	goto v
}
func Fn7301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bH, b, bI, U, V, aj, W, bJ, bK, j, F, bL, bM, bN, G int32
	var ak, c, bO, bP, bQ, H, bR, bS, bT, al, am, bU, an, bV, ao, bW int32
	var bX, e, ap, q, aq, bY, bZ, I, ar, as, at, au, av, aw, ax, ay int32
	var az, b0, X, b1, r, aA, aB, b2, b3, b4, aC, g, b5, aD, b6, aE int32
	var b7, b8, h, aF, b9, ca, aG, cb, cc, cd, l, aH, aI, ce, cf, Y int32
	var Z, aJ, aK, aL, aM, aN, n, s, aO, aP, i, aQ, aR, aS, aT, aU int32
	var aV, aW, cg, aX, ch, aY, ci, cj, aZ, J, a0, a1, ck, aa, cl, t int32
	var a2, a3, cm, cn, co, a4, a5, a6, f, a7, cp, ab, cq, u, a8, a9 int32
	var cr, cs, ct, ba, k, cu, bb, cv, bc, cw, cx, o, cy, cz, ac, ad int32
	var bd, be, bf, bg, bh, v, p, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, K, ae, af, ag, bt, bu, ah, L, N, O, P, bv, bw, w int32
	var x, y, Q, R, S, bx, by, z, A, B, C, bz, bA, bB, bC, d int32
	var bD, D, T, bE, bF, bG, E int32
	var cA int64
	_, _ = bN, bT
	ai = 0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	bI = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	if l3 == ai {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto b
	}
	if U == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 48715
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 100125
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, H+99579, b)
	a = m.M
b:
	bG = m.G1
	Fn7086(m, bG+48681, 189, bG+964)
	a = m.M
	E = 0
c:
	m.G0 = b + 80
	return E
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		E = D
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bE {
		E = D
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bF
	if bF != 0 {
		E = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	E = D
	goto c
a:
	bD = m.G1
	Fn7086(m, bD+48681, d, bD+964)
	a = m.M
	D = 0
	goto n
o:
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	d = bC
	goto a
g:
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		d = C
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bA
	if bA != 0 {
		d = C
		goto a
	}
	bB = B
	bC = C
	goto o
d:
	if z == 0 {
		d = A
		goto a
	}
	B = z
	C = A
	goto g
p:
	bx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bx {
		z = Q
		A = R
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = by
	if by != 0 {
		z = Q
		A = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	z = Q
	A = R
	goto d
e:
	if y == 0 {
		z = w
		A = x
		goto d
	}
	Q = w
	R = x
	S = y
	goto p
q:
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bv {
		w = L
		x = O
		y = P
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bw
	if bw != 0 {
		w = L
		x = O
		y = P
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	w = L
	x = O
	y = P
	goto e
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
	ah = 0
	if ae == ah {
		w = ah
		x = af
		y = ag
		goto e
	}
	L = ah
	N = ae
	O = af
	P = ag
	goto q
h:
	a7 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[106])))
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[108])))
	cq = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ab, cq)
	a = m.M
	if u == 0 {
		goto M
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a8 {
		k = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a8 + 1
	k = u
t:
	cu = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[102])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if bc == 0 {
		goto N
	}
	cw = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	o = cw
O:
	if o != 0 {
		goto P
	}
	L = f
	N = k
	O = 197
	P = 0
	goto q
Q:
	if 1073741823 < J {
		d = aW
		goto a
	}
	a5 = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	a6 = 196
	if a5 != 0 {
		d = a6
		goto a
	}
	bB = i
	bC = a6
	goto o
f:
	a1 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[106])))
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[109])))
	cl = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, ck, aa, cl)
	a = m.M
	if t == 0 {
		goto R
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		f = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a2 + 1
	f = t
	goto h
S:
	bU = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[103])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if ao == 0 {
		goto T
	}
	bW = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	e = bW
U:
	if e != 0 {
		goto V
	}
	d = 193
	goto a
W:
	if j == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[102])))
	bQ = m.Env.PyObject_HasAttrWithError(m, c, bP)
	a = m.M
	switch bQ + 1 {
	case 0:
		d = 191
		goto a
	case 1:
		goto S
	default:
		goto f
	}
l:
	if l2 != 1 {
		goto L
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	c = G
	goto i
m:
	W = 0
	bJ = m.G1
	bK = Fn7271(m, l3, l1+l2<<2, b+64, W, b+60, l2, U, bJ+48715, W)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bK < W {
		goto W
	}
	if l2 != 0 {
		c = j
		goto i
	}
	if j != 0 {
		c = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 48715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 100125
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, F+99579, b+32)
	a = m.M
	goto b
K:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto m
T:
	bX = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	e = bX
	goto U
V:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ap + 1
Z:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		K = e
		ae = e
		af = 193
		ag = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aq = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	I = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483645), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if I == 0 {
		d = 193
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	az = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[106])))
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[107])))
	b1 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, b0, X, b1)
	a = m.M
	if r == 0 {
		goto aa
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		g = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aA + 1
	g = r
y:
	b5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[103])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aE == 0 {
		goto ab
	}
	b7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	h = b7
ac:
	if h != 0 {
		goto ad
	}
	Q = 0
	R = 196
	S = g
	goto p
aa:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto z
	}
	b2 = m.G18
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aB, b3)
	a = m.M
	if b4 != 0 {
		goto ae
	}
	d = 196
	goto a
z:
	aC = Fn7102(m, X)
	a = m.M
	if aC != 0 {
		g = aC
		goto y
	}
	d = 196
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ab:
	b8 = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	h = b8
	goto ac
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b9 = m.G11
	ca = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[104])))
	if aF == b9 {
		goto af
	}
	cb = m.G33
	if aF != cb {
		goto ag
	}
af:
	cc = Fn7283(m, h, aG)
	a = m.M
	l = cc
ah:
	if l != 0 {
		goto ai
	}
	K = h
	ae = 0
	af = 196
	ag = g
	goto r
ag:
	cd = m.Env.PyObject_GetItem(m, h, aG)
	a = m.M
	l = cd
	goto ah
ai:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = m.G23
	if ce == cf {
		goto aj
	}
	aN = b + 68
	n = 0
	s = g
	aO = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aP = 0
	i = Fn7097(m, s, aN, aO, aP)
	a = m.M
	if n == aP {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	aW = 196
	if i == 0 {
		d = aW
		goto a
	}
	cg = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[102])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if aY == 0 {
		goto al
	}
	ci = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, i)
	a = m.M
	aZ = ci
am:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if aZ < 0 {
		goto Q
	}
	if 1073741823 < J {
		goto f
	}
	a0 = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
aj:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aJ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aJ + 1
an:
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aK {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aK + 1
ao:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto D
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	aN = b + 64
	n = Z
	s = Y
	aO = 2
	goto ak
al:
	cj = m.Env.PyObject_SetAttr(m, c, aX, i)
	a = m.M
	aZ = cj
	goto am
R:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto E
	}
	cm = m.G18
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, a3, cn)
	a = m.M
	if co != 0 {
		goto ap
	}
	d = 197
	goto a
E:
	a4 = Fn7102(m, aa)
	a = m.M
	if a4 != 0 {
		f = a4
		goto h
	}
	d = 197
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
M:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto F
	}
	cr = m.G18
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, a9, cs)
	a = m.M
	if ct != 0 {
		goto aq
	}
	B = f
	C = 197
	goto g
F:
	ba = Fn7102(m, ab)
	a = m.M
	if ba != 0 {
		k = ba
		goto t
	}
	B = f
	C = 197
	goto g
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
N:
	cx = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	o = cx
	goto O
P:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cz = m.G23
	if cy == cz {
		goto ar
	}
	bh = b + 68
	v = f
	p = 0
	bi = -2147483646
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bj = 0
	bk = Fn7097(m, v, bh, bi, bj)
	a = m.M
	if p == bj {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto H
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto I
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	if bk != 0 {
		D = bk
		goto n
	}
	d = 197
	goto a
ar:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bd {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bd + 1
at:
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < be {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 1
au:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	bh = b + 64
	v = ac
	p = ad
	bi = 3
	goto as
}
func Fn7302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, b, n, af, Q, R, ag, S, ah, ai, bF, bG, t, bH, G, aj int32
	var H, ak, k, al, bI, am, bJ, an, bK, I, bL, bM, bN, ao, ap, J int32
	var aq, ar, as, bO, h, u, at, au, av, bP, bQ, T, c, aw, U, ax int32
	var ay, az, bR, bS, bT, bU, aA, aB, aC, p, aD, bV, aE, bW, aF, bX int32
	var bY, i, aG, aH, bZ, b0, aI, o, aJ, V, aK, aL, aM, aN, v, W int32
	var d, b1, K, b2, b3, b4, b5, w, aO, b6, X, aP, b7, aQ, aR, Y int32
	var aS, b8, aT, b9, aU, ca, cb, l, x, aV, cc, cd, Z, aa, aW, aX int32
	var aY, aZ, y, s, a0, a1, j, a2, a3, a4, a5, a6, a7, a8, ce, a9 int32
	var cf, ba, cg, ch, q, ci, r, bb, cj, ck, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, z, bm, L, A, B, C, bn, bo, bp, bq, ab, ac int32
	var ad, ae, e, f, g, br, D, E, N, bs, bt, bu, bv, O, bw, bx int32
	var P, by, bz, bA, bB, bC, bD, F int32
	_ = bN
	bE = m.G0
	b = bE - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto C
	}
	F = 0
d:
	m.G0 = b + 48
	return F
C:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	if l3 == af {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q <= -1 {
		goto c
	}
	if Q == 0 {
		goto o
	}
	if l2 != 2 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	ai = 0
	bF = m.G1
	bG = Fn7271(m, l3, l1+l2<<2, b+40, n, b+32, ai, Q, bF+29125, 1)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bG < ai {
		goto F
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k = t
	al = bH
G:
	bI = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[103])))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if an == 0 {
		goto H
	}
	bK = m.T0[an].(func(*base.Module, int32, int32) int32)(m, k, am)
	a = m.M
	h = bK
I:
	u = 200
	if h != 0 {
		goto J
	}
	at = 0
	e = at
	f = at
	g = u
a:
	br = m.G1
	Fn7086(m, br+29091, g, br+964)
	a = m.M
	D = e
	E = f
	N = 0
K:
	if D == 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto e
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	if E == 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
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
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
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
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= bA {
		F = N
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		F = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	F = N
	goto d
i:
	bD = m.G1
	Fn7086(m, bD+29091, 199, bD+964)
	a = m.M
	F = 0
	goto d
L:
	bC = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto i
H:
	bO = m.Env.PyObject_GetAttr(m, k, am)
	a = m.M
	h = bO
	goto I
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if J == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if as < 1073741824 {
		goto L
	}
	goto i
F:
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 29125
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 20997
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, I+99579, b)
	a = m.M
	goto c
o:
	if l2 != 2 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	k = G
	al = H
	goto G
J:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
O:
	av = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	T = 0
	c = m.Env.PyObject_VectorcallMethod(m, bQ, b+40, int32(-2147483646), T)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto k
	}
	U = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		ay = U
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax
P:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if c == 0 {
		e = 0
		f = T
		g = u
		goto a
	}
	bR = m.G9
	if c == bR {
		goto q
	}
	bS = m.G10
	if c == bS {
		goto q
	}
	bT = m.G5
	if c != bT {
		goto Q
	}
q:
	bU = m.G9
	aC = base.B2i32(c == bU)
R:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC != 0 {
		goto S
	}
	if 1073741823 < p {
		goto r
	}
	aD = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bV = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[103])))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aF == 0 {
		goto T
	}
	bX = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, k, aE)
	a = m.M
	i = bX
U:
	if i != 0 {
		goto V
	}
	e = 0
	f = T
	g = u
	goto a
l:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	e = ab
	f = ac
	g = ae
	goto a
s:
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	if B != 0 {
		goto W
	}
	e = d
	f = A
	g = C
	goto a
u:
	L = j
	A = j
	B = bm
	C = 204
	goto s
X:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		e = aA
		f = 0
		g = u
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	bl = 200
	z = 0
	if bk == z {
		ab = z
		ac = z
		ad = c
		ae = bl
		goto l
	}
	e = z
	f = z
	g = bl
	goto a
Q:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aB < aA {
		goto X
	}
	aC = aB
	goto R
b:
	b1 = m.G5
	if d != b1 {
		goto Y
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b3
	b4 = m.G6
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	w = Fn7097(m, b5, b+44, -2147483647, K)
	a = m.M
	aO = 202
	b6 = m.G5
	if w == K {
		e = b6
		f = K
		g = aO
		goto a
	}
	X = 0
	Fn7136(m, w, X, X)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	b7 = m.G5
	if 1073741823 < aP {
		e = b7
		f = X
		g = aO
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	aR = 202
	Y = 0
	aS = m.G5
	if aQ == Y {
		ab = aS
		ac = Y
		ad = w
		ae = aR
		goto l
	}
	e = aS
	f = Y
	g = aR
	goto a
v:
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	d = W
	goto b
V:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
Z:
	aH = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	aI = 0
	o = m.Env.PyObject_VectorcallMethod(m, b0, b+40, int32(-2147483646), aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto m
	}
	V = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		aL = V
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK
aa:
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aN = 0
	if o == aN {
		e = aI
		f = aN
		g = u
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < v {
		d = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
	if v == 1073741823 {
		d = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	if v != 0 {
		d = o
		goto b
	}
	W = o
	goto v
S:
	if 1073741823 < p {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	if p == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p == 0 {
		W = c
		goto v
	}
	d = c
	goto b
T:
	bY = m.Env.PyObject_GetAttr(m, k, aE)
	a = m.M
	i = bY
	goto U
Y:
	b8 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[114])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aU == 0 {
		goto ab
	}
	ca = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, d, aT)
	a = m.M
	l = ca
ac:
	if l != 0 {
		goto ad
	}
	e = d
	f = 0
	g = 203
	goto a
ab:
	cb = m.Env.PyObject_GetAttr(m, d, aT)
	a = m.M
	l = cb
	goto ac
ad:
	x = m.Env.PyDict_Copy(m, n)
	a = m.M
	if x == 0 {
		aV = 0
		L = l
		A = aV
		B = aV
		C = 203
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = m.G23
	if cc == cd {
		goto ae
	}
	y = l
	s = 0
	a0 = b + 44
	a1 = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	j = m.Env.PyObject_VectorcallDict(m, y, a0, a1, x)
	a = m.M
	if s == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto x
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	if a7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	if j != 0 {
		goto ag
	}
	e = d
	f = 0
	g = 203
	goto a
ae:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aW + 1
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aX {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX + 1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	y = Z
	s = aa
	a0 = b + 40
	a1 = 2
	goto af
ag:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a8 + 1
aj:
	ce = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[115])))
	cf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if ba == 0 {
		goto ak
	}
	cg = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, k, a9)
	a = m.M
	q = cg
al:
	if q != 0 {
		goto am
	}
	bm = 0
	goto u
ak:
	ch = m.Env.PyObject_GetAttr(m, k, a9)
	a = m.M
	q = ch
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	ci = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[116])))
	if r == 0 {
		bm = q
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bb + 1
an:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[117])))
	bc = m.Env.PyObject_VectorcallMethod(m, ck, b+40, int32(-2147483647), r)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto z
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto A
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		goto B
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	if bi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if bc != 0 {
		D = d
		E = j
		N = bc
		goto K
	}
	e = d
	f = j
	g = 204
	goto a
W:
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(bp <= 1073741823) {
		e = d
		f = A
		g = C
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		e = d
		f = A
		g = C
		goto a
	}
	ab = d
	ac = A
	ad = B
	ae = C
	goto l
}
func Fn8705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 47485
	bR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	aw = q + 4790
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
	ay = q + 20997
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, q+99579, b)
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
	Fn8629(m, aF+47469, 128, aF+2648)
	a = m.M
	E = 0
	goto d
g:
	aG = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[118])))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[119])))
	if aH < 1 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if bV != 16 {
		goto s
	}
	aI = m.G1
	aJ = aH + -1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[119]))) = aJ
	v = *(*int32)(unsafe.Add(a, uint32(aI+909124+aJ<<2)+1048))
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
	bY = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[120])))
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[121])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[124])))
	ce = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[125])))
	cf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[120])))
	cg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[126])))
	l = Fn8621(m, B+787376, 0, cd, c, ce, cf, cg)
	a = m.M
	if l != 0 {
		goto U
	}
	f = 0
	g = k
	h = c
	i = 135
a:
	bA = m.G1
	Fn8629(m, bA+47469, i, bA+2648)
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
	bQ = Fn8691(m, l3, l1+l2<<2, b+36, j, b+24, aq, V, bP+47485, 1)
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
	aw = q + 5543
	goto J
K:
	ax = 1
	goto L
M:
	ay = q + 100125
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
	aL = 128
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
	i = 129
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
	b1 = m.G18
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aU, b2)
	a = m.M
	if b3 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	ad = Fn8632(m, ac)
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
	b6 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b6
	L = 132
	N = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[123])))
	n = Fn8618(m, b7, b+36, 1)
	a = m.M
	if n == 0 {
		f = N
		g = 0
		h = c
		i = L
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[122])))
	d = Fn8706(m, n, b9)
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
	cb = m.G23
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
	a9 = Fn8624(m, p, O, P)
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
	i = 133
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
	bi = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[127])))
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
	r = 146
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
	bl = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[128])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[129])))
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
func Fn8713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 47415
	bR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	aw = q + 4790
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
	ay = q + 20997
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, q+99579, b)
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
	Fn8629(m, aF+47399, 148, aF+2648)
	a = m.M
	E = 0
	goto d
g:
	aG = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[130])))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[131])))
	if aH < 1 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if bV != 16 {
		goto s
	}
	aI = m.G1
	aJ = aH + -1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[131]))) = aJ
	v = *(*int32)(unsafe.Add(a, uint32(aI+909124+aJ<<2)+1084))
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
	bY = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[120])))
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[121])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[132])))
	ce = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[125])))
	cf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[120])))
	cg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[133])))
	l = Fn8621(m, B+787392, 0, cd, c, ce, cf, cg)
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
	Fn8629(m, bA+47399, i, bA+2648)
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
	bQ = Fn8691(m, l3, l1+l2<<2, b+36, j, b+24, aq, V, bP+47415, 1)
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
	aw = q + 5543
	goto J
K:
	ax = 1
	goto L
M:
	ay = q + 100125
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
	b1 = m.G18
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aU, b2)
	a = m.M
	if b3 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	ad = Fn8632(m, ac)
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
	b6 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b6
	L = 152
	N = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[123])))
	n = Fn8618(m, b7, b+36, 1)
	a = m.M
	if n == 0 {
		f = N
		g = 0
		h = c
		i = L
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[122])))
	d = Fn8706(m, n, b9)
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
	cb = m.G23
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
	a9 = Fn8624(m, p, O, P)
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
	bi = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[127])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[128])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[129])))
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
func Fn8722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bE, b, bF, P, Q, ae, R, bG, bH, n, E, bI, bJ, bK, F int32
	var af, j, bL, ag, bM, ah, bN, G, bO, bP, bQ, ai, aj, bR, e, S int32
	var ak, bS, al, bT, am, bU, bV, r, bW, bX, f, an, ao, ap, aq, ar int32
	var as, at, bY, bZ, au, av, aw, w, b0, ax, b1, H, T, I, J, ay int32
	var K, d, x, l, k, b2, b3, az, b4, U, aA, V, aB, aC, W, X int32
	var aD, aE, b5, b6, b7, aF, aG, aH, aI, aJ, y, c, aK, aL, aM, aN int32
	var b8, b9, z, aO, aP, aQ, aR, ca, cb, aS, cc, aT, cd, aU, ce, cf int32
	var aV, aW, cg, ch, A, aX, aY, aZ, a0, ci, a1, a2, cj, ck, B, a3 int32
	var a4, a5, a6, cl, a7, a8, cm, cn, s, a9, ba, bb, bc, co, cp, cq int32
	var bd, cr, be, cs, ct, t, cu, cv, cw, cx, C, bf, bg, bh, bi, bj int32
	var bk, bl, Y, bm, bn, bo, bp, bq, br, bs, bt, bu, Z, g, h, i int32
	var bv, aa, ab, bw, ac, bx, o, p, by, L, N, u, v, bz, bA, q int32
	var O, bB, bC, bD, D int32
	var cy int64
	_, _ = bK, bQ
	ad = 0
	bE = m.G0
	b = bE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bF = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	if l3 == ad {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 63482
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 100125
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, G+99579, b)
	a = m.M
b:
	bD = m.G1
	Fn8629(m, bD+63466, 170, bD+2648)
	a = m.M
	D = 0
d:
	m.G0 = b + 80
	return D
n:
	S = 171
	if e != 0 {
		goto L
	}
	o = S
	p = 0
c:
	by = m.G1
	Fn8629(m, by+63466, o, by+2648)
	a = m.M
	L = p
	N = 0
o:
	if L == 0 {
		q = N
		goto g
	}
	u = L
	v = N
h:
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		q = v
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bA
	if bA != 0 {
		q = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = v
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		D = q
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		D = q
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		D = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = q
	goto d
M:
	bR = m.Env.PyObject_GetAttr(m, j, ag)
	a = m.M
	e = bR
	goto n
N:
	if n == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	bL = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[127])))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ah == 0 {
		goto M
	}
	bN = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, j, ag)
	a = m.M
	e = bN
	goto n
l:
	if l2 != 1 {
		goto K
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	j = F
	goto i
m:
	R = 0
	bG = m.G1
	bH = Fn8691(m, l3, l1+l2<<2, b+64, R, b+60, l2, P, bG+63482, R)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH < R {
		goto N
	}
	if l2 != 0 {
		j = n
		goto i
	}
	if n != 0 {
		j = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 63482
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 100125
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, E+99579, b+32)
	a = m.M
	goto b
J:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto m
L:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
Q:
	bS = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[128])))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if am == 0 {
		goto R
	}
	bU = m.T0[am].(func(*base.Module, int32, int32) int32)(m, j, al)
	a = m.M
	r = bU
S:
	if r == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	f = m.Env.PyObject_VectorcallMethod(m, bX, b+64, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if f != 0 {
		goto U
	}
	o = S
	p = 0
	goto c
R:
	bV = m.Env.PyObject_GetAttr(m, j, al)
	a = m.M
	r = bV
	goto S
s:
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bx
	if bx != 0 {
		o = aa
		p = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	o = aa
	p = ab
	goto c
a:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		o = g
		p = h
		goto c
	}
	aa = g
	ab = h
	bw = bv
	ac = i
	goto s
t:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bu = 171
	Z = 0
	if w == Z {
		o = bu
		p = Z
		goto c
	}
	g = bu
	h = Z
	i = w
	goto a
v:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	g = bo
	h = bq
	i = br
	goto a
T:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		o = S
		p = 0
		goto c
	}
	Y = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	bm = 171
	bn = 0
	if Y != 0 {
		aa = bm
		ab = bn
		bw = Y
		ac = e
		goto s
	}
	bo = bm
	bp = e
	bq = bn
	br = e
	goto v
U:
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = m.G31
	if at == bY {
		goto V
	}
	bZ = m.G32
	if at != bZ {
		goto W
	}
V:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if au <= 1073741823 {
		goto X
	}
	K = 0
	d = f
	x = 0
j:
	l = K
	k = 0
e:
	if x != 0 {
		goto Y
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = m.G31
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b2 != b3 {
		goto Z
	}
	if az <= l {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(b4+l<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if aA < 1073741824 {
		aC = aA
		W = U
		goto w
	}
	X = U
x:
	y = l + 1
	c = X
aa:
	if k == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
ab:
	aN = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	z = m.Env.PyObject_VectorcallMethod(m, b9, b+64, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if z != 0 {
		goto ac
	}
	g = 172
	h = c
	i = d
	goto a
z:
	if 1073741823 < T {
		K = H
		d = I
		x = J
		goto j
	}
	ay = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		K = H
		d = I
		x = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = H
	d = I
	x = J
	goto j
W:
	w = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if w == 0 {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	if ax == 0 {
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	H = -1
	T = b1
	I = w
	J = ax
	goto z
X:
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	aw = 0
	H = aw
	T = av
	I = f
	J = aw
	goto z
ad:
	cq = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[127])))
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if be == 0 {
		goto ae
	}
	cs = m.T0[be].(func(*base.Module, int32, int32) int32)(m, j, bd)
	a = m.M
	t = cs
af:
	if t != 0 {
		goto ag
	}
	g = 180
	h = c
	i = d
	goto a
f:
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
	aH = m.G9
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI <= 1073741823 {
		goto ah
	}
	L = k
	N = aH
	goto o
Y:
	aD = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aD != 0 {
		y = l
		c = aD
		goto aa
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto f
	}
	b5 = m.G27
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = Fn8721(m, aE, b6)
	a = m.M
	if b7 != 0 {
		goto ai
	}
	g = 171
	h = k
	i = d
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
	X = W
	goto x
Z:
	if az <= l {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+16+l<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		X = V
		goto x
	}
	aC = aB
	W = V
	goto w
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
ah:
	aJ = m.G9
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	L = k
	N = aJ
	goto o
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	ca = m.G5
	if z == ca {
		goto aj
	}
	cb = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aS {
		goto ak
	}
	cc = m.G10
	*(*int32)(unsafe.Add(a, uint32(cc))) = aS + 1
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = m.G10
	if 1073741823 < aT {
		u = c
		v = cd
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	ce = m.G10
	if aU != 0 {
		u = c
		v = ce
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cf = m.G10
	u = c
	v = cf
	goto h
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
al:
	aW = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.Env.PyObject_VectorcallMethod(m, ch, b+64, int32(-2147483646), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		g = 174
		h = c
		i = d
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	ci = m.G5
	if A != ci {
		l = y
		k = c
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
am:
	a2 = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	B = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483646), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if B == 0 {
		g = 175
		h = c
		i = d
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	cl = m.G5
	if B != cl {
		l = y
		k = c
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
an:
	a8 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, cn, b+64, int32(-2147483646), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if s == 0 {
		g = 176
		h = c
		i = d
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	co = m.G5
	if s != co {
		l = y
		k = c
		goto e
	}
ao:
	goto ad
H:
	cp = m.G5
	if s != cp {
		l = y
		k = c
		goto e
	}
	goto ao
ae:
	ct = m.Env.PyObject_GetAttr(m, j, bd)
	a = m.M
	t = ct
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	cw = m.G26
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	C = Fn8624(m, cx, b+68, -2147483646)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	bh = 179
	if C == 0 {
		g = bh
		h = c
		i = d
		goto a
	}
	Fn8704(m, C)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		g = bh
		h = c
		i = d
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	bk = 179
	if bj == 0 {
		bo = bk
		bp = C
		bq = c
		br = d
		goto v
	}
	g = bk
	h = c
	i = d
	goto a
}
func Fn9590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bC, b, bD, Q, R, Y, S, bE, bF, u, B, bG, bH, bI, C int32
	var Z, c, bJ, aa, bK, ab, bL, D, bM, bN, bO, ac, ad, bP, h, ae int32
	var bQ, af, bR, ag, bS, bT, y, bU, bV, E, ah, ai, aj, ak, al, am int32
	var an, ao, bW, ap, bX, aq, bY, bZ, j, ar, as, at, b0, b1, o, au int32
	var T, av, aw, ax, b2, b3, b4, b5, ay, az, aA, aB, aC, aD, b6, aE int32
	var b7, aF, b8, b9, d, ca, aG, cb, aH, cc, cd, i, U, t, aI, ce int32
	var cf, aJ, aK, aL, cg, V, F, aM, e, ch, aN, ci, aO, cj, ck, f int32
	var cl, aP, cm, cn, co, cp, G, aQ, aR, aS, cq, H, aT, aU, aV, g int32
	var cr, aW, cs, ct, aX, cu, aY, cv, cw, aZ, I, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, cx, a8, cy, a9, cz, cA, k, ba, bb, bc, cB, cC, J int32
	var bd, W, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, cD, l int32
	var p, q, r, s, bq, br, K, L, N, O, bs, bt, v, w, x, bu int32
	var bv, bw, bx, n, by, z, P, bz, bA, bB, A int32
	var cE int64
	_, _ = bI, bO
	X = 0
	bC = m.G0
	b = bC - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	bD = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cE
	if l3 == X {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto c
	}
	if Q == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 35117
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 100125
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, D+99579, b)
	a = m.M
c:
	bB = m.G1
	Fn9343(m, bB+35080, 1519, bB+2269)
	a = m.M
	A = 0
e:
	m.G0 = b + 64
	return A
o:
	if h != 0 {
		goto I
	}
	n = 1520
a:
	by = m.G1
	Fn9343(m, by+35080, n, by+2269)
	a = m.M
	z = 0
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		A = z
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		A = z
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		A = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	A = z
	goto e
J:
	bP = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	h = bP
	goto o
K:
	if u == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
g:
	bJ = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[143])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ab == 0 {
		goto J
	}
	bL = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	h = bL
	goto o
m:
	if l2 != 1 {
		goto H
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	c = C
	goto g
n:
	S = 0
	bE = m.G1
	bF = Fn9435(m, l3, l1+l2<<2, b+56, S, b+52, l2, Q, bE+35117, S)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bF < S {
		goto K
	}
	if l2 != 0 {
		c = u
		goto g
	}
	if u != 0 {
		c = u
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 35117
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 100125
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, B+99579, b+32)
	a = m.M
	goto c
G:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto n
I:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
N:
	bQ = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[144])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ag == 0 {
		goto O
	}
	bS = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	y = bS
P:
	if y != 0 {
		goto Q
	}
	K = h
	L = 1520
	N = 0
	O = h
R:
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bs {
		v = L
		w = N
		x = O
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bt
	if bt != 0 {
		v = L
		w = N
		x = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	v = L
	w = N
	x = O
h:
	if x == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	if w == 0 {
		n = v
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		n = v
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bx
	if bx != 0 {
		n = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = v
	goto a
O:
	bT = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	y = bT
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	E = m.Env.PyObject_VectorcallMethod(m, bV, b+56, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if E == 0 {
		n = 1520
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	bW = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[143])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aq == 0 {
		goto S
	}
	bY = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	j = bY
T:
	ar = 1521
	if j == 0 {
		n = ar
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = as + 1
U:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	o = m.Env.PyObject_VectorcallMethod(m, b1, b+56, int32(-2147483647), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto j
	}
	T = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		aw = T
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto j
	}
	aw = av
V:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if o == 0 {
		n = ar
		goto a
	}
	b2 = m.G9
	if o == b2 {
		goto u
	}
	b3 = m.G10
	if o == b3 {
		goto u
	}
	b4 = m.G5
	if o != b4 {
		goto W
	}
u:
	b5 = m.G9
	aB = base.B2i32(o == b5)
X:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if aB != 0 {
		goto f
	}
	b6 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[147])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aF == 0 {
		goto Y
	}
	b8 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	d = b8
Z:
	if d != 0 {
		goto aa
	}
	n = 1522
	goto a
S:
	bZ = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	j = bZ
	goto T
b:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto w
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if p == 0 {
		v = q
		w = r
		x = s
		goto h
	}
	K = p
	L = q
	N = r
	O = s
	goto R
W:
	ay = 0
	az = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if ay <= az {
		aB = az
		goto X
	}
	aA = 0
	l = o
	p = aA
	q = 1521
	r = ay
	s = aA
	goto b
x:
	cD = *(*int32)(unsafe.Add(a, uint32(bp)))
	m.Env.PyErr_SetString(m, cD, bn)
	a = m.M
	l = d
	p = bm
	q = t
	r = bo
	s = e
	goto b
y:
	l = d
	p = f
	q = t
	r = 0
	s = e
	goto b
f:
	cx = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[143])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if a9 == 0 {
		goto ab
	}
	cz = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	k = cz
ac:
	ba = 1523
	if k == 0 {
		n = ba
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bb + 1
ad:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	J = m.Env.PyObject_VectorcallMethod(m, cC, b+56, int32(-2147483647), bc)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto k
	}
	W = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		bf = W
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto k
	}
	bf = be
ae:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if J == 0 {
		n = ba
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		z = bj
		goto p
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	z = bl
	goto p
Y:
	b9 = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	d = b9
	goto Z
aa:
	ca = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[149])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aH == 0 {
		goto af
	}
	cc = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	i = cc
ag:
	U = 0
	t = 1522
	if i != 0 {
		goto ah
	}
	aI = 0
	l = d
	p = U
	q = t
	r = aI
	s = aI
	goto b
af:
	cd = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	i = cd
	goto ag
ah:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cf = m.G32
	if ce != cf {
		goto ai
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aJ <= 1073741823 {
		goto aj
	}
	e = i
l:
	ch = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[150])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aO == 0 {
		goto ak
	}
	cj = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	f = cj
al:
	if f != 0 {
		goto am
	}
	l = d
	p = U
	q = t
	r = 0
	s = e
	goto b
A:
	if 1073741823 < V {
		e = F
		goto l
	}
	aM = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		e = F
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = F
	goto l
ai:
	aL = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if aL != 0 {
		goto an
	}
	l = d
	p = U
	q = t
	r = i
	s = 0
	goto b
aj:
	aK = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	V = aK
	F = i
	goto A
an:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	V = cg
	F = aL
	goto A
ak:
	ck = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	f = ck
	goto al
am:
	cl = m.G1
	aP = m.G5
	cm = m.G15
	if f == aP {
		bm = aP
		bn = cl + 53884
		bo = 0
		bp = cm
		goto x
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = m.G11
	if cn != co {
		goto ao
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if cp != 1 {
		goto ap
	}
	g = f
d:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cr)+64))
	if aW == 0 {
		goto aq
	}
	cs = m.G1
	ct = m.Env.Py_EnterRecursiveCall(m, cs+10430)
	a = m.M
	if ct == 0 {
		goto ar
	}
	l = d
	p = 0
	q = t
	r = g
	s = e
	goto b
B:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = aV
	goto d
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	cq = m.G11
	H = Fn9355(m, cq, b+60, -2147483647)
	a = m.M
	if H == aS {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		g = H
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		g = H
		goto d
	}
	aV = H
	goto B
ap:
	G = m.Env.PyDict_Copy(m, f)
	a = m.M
	if G == 0 {
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		g = G
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR == 0 {
		aV = G
		goto B
	}
	g = G
	goto d
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto f
aq:
	aZ = m.Env.PyObject_Call(m, d, e, g)
	a = m.M
	if aZ != 0 {
		I = aZ
		goto C
	}
	l = d
	p = 0
	q = t
	r = g
	s = e
	goto b
ar:
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, d, e, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aX != 0 {
		I = aX
		goto C
	}
	cu = m.G1
	aY = 0
	cv = m.G19
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw != 0 {
		l = d
		p = aY
		q = t
		r = g
		s = e
		goto b
	}
	bm = aY
	bn = cu + 41256
	bo = g
	bp = cv
	goto x
ab:
	cA = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	k = cA
	goto ac
}
func Fn10115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10116(m, l2)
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
	cR = m.G10
	if P == cR {
		goto R
	}
	g = f
	h = P
g:
	bo = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[151])))
	az = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[152])))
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
	Fn9973(m, b1+16805, C, b1+2323)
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
	cf = m.G9
	if c == cf {
		goto s
	}
	cg = m.G10
	if c == cg {
		goto s
	}
	ch = m.G5
	if c != ch {
		goto X
	}
s:
	ci = m.G9
	aV = base.B2i32(c == ci)
Y:
	if aV == 0 {
		ae = p
		goto t
	}
	cj = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+87)))
	cm = m.G10
	cn = m.G9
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
	cr = m.G9
	if e == cr {
		goto w
	}
	cs = m.G10
	if e == cs {
		goto w
	}
	ct = m.G5
	if e != ct {
		goto ae
	}
w:
	cu = m.G9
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
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cx
	ad = 133
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	K = Fn9963(m, cz, b+12, -2147483647)
	a = m.M
	if K == at {
		L = at
		N = ad
		goto c
	}
	G = 0
	Fn10006(m, K, G, G, G)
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
	c2 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[151])))
	aA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[154])))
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
	da = m.G23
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
	j = Fn9963(m, S, bA, bB)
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
	db = m.G10
	if j == 0 {
		aF = db
		goto l
	}
	bG = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[151])))
	aD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[155])))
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
	dj = m.G10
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
	cM = m.G10
	cN = m.G9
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
	cZ = m.G18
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
	br = Fn9980(m, az)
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
	c4 = m.G18
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.G10
	c7 = m.Env.PyErr_GivenExceptionMatches(m, bu, c5)
	a = m.M
	if c7 == 0 {
		aF = c6
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	c8 = m.G10
	bv = Fn9980(m, aA)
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
	de = m.G18
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.G10
	dh = m.Env.PyErr_GivenExceptionMatches(m, bI, df)
	a = m.M
	if dh == 0 {
		bQ = dg
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	di = m.G10
	bJ = Fn9980(m, aD)
	a = m.M
	if bJ == 0 {
		bQ = di
		goto H
	}
	ai = bJ
	goto B
ak:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ai
	dk = m.G10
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
	dl = m.G10
	if 1073741823 < bO {
		aE = dl
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bP
	dm = m.G10
	if bP != 0 {
		aE = dm
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	dn = m.G10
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
func Fn10132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, cz, b, cA, am, an, aO, ao, cB, cC, p, W, cD, cE, cF, X int32
	var aP, z, cG, aQ, cH, aR, cI, Y, cJ, cK, cL, aS, aT, cM, q, aU int32
	var ap, c, aq, aV, aW, cN, cO, cP, cQ, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, cR, cS, a7, ar, a8, a9, as, ba, bb, bc, bd, cT, f int32
	var be, cU, cV, bf, d, bg, bh, bi, cW, cX, bj, bk, Z, bl, cY, at int32
	var aa, bm, cZ, bn, au, bo, bp, A, c0, c1, c2, c3, bq, br, bs, c4 int32
	var c5, c6, ab, bt, ac, bu, av, bv, bw, bx, aw, by, B, C, D, bz int32
	var bA, g, bB, bC, bD, c7, c8, ad, r, bE, c9, w, da, E, db, dc int32
	var bF, bG, bH, bI, bJ, bK, e, h, i, bL, bM, bN, bO, dd, de, x int32
	var bP, bQ, y, F, G, H, I, J, bR, bS, bT, bU, bV, bW, bX, ae int32
	var ax, ay, bY, bZ, df, dg, dh, di, dj, K, b0, az, L, aA, aB, aC int32
	var aD, b1, b2, aE, aF, N, aG, aH, b3, b4, O, b5, b6, b7, b8, b9 int32
	var af, ca, cb, cc, P, Q, R, S, T, U, cd, ce, cf, cg, ch, ci int32
	var cj, ck, j, k, l, n, o, cl, cm, cn, aI, aJ, aK, aL, aM, ag int32
	var ah, ai, aj, ak, co, cp, s, t, u, v, cq, cr, cs, ct, cu, cv int32
	var al, cw, cx, cy, V int32
	var dk int64
	_, _, _, _, _ = cF, cL, c3, c6, dj
	aN = 0
	cz = m.G0
	b = cz - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	cA = m.G1
	dk = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dk
	if l3 == aN {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 55130
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 100125
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, Y+99579, b+48)
	a = m.M
b:
	cy = m.G1
	Fn9973(m, cy+55056, 186, cy+2323)
	a = m.M
	V = 0
c:
	m.G0 = b + 112
	return V
p:
	if q != 0 {
		goto P
	}
	aU = 0
	aZ = aU
	a0 = aU
	a1 = 188
Q:
	a2 = 0
	j = aZ
	k = a0
	l = a2
	n = a2
	o = a1
a:
	cl = m.G1
	Fn9973(m, cl+55056, o, cl+2323)
	a = m.M
	aI = j
	aJ = k
	aK = l
	aL = n
	aM = 0
R:
	if aJ == 0 {
		s = aI
		t = aK
		u = aL
		v = aM
		goto e
	}
	ag = aI
	ah = aJ
	ai = aK
	aj = aL
	ak = aM
S:
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < co {
		s = ag
		t = ai
		u = aj
		v = ak
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cp
	if cp != 0 {
		s = ag
		t = ai
		u = aj
		v = ak
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	s = ag
	t = ai
	u = aj
	v = ak
e:
	if s == 0 {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cq {
		goto f
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cr
	if cr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	if t == 0 {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cs {
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ct
	if ct != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	if u == 0 {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cu {
		goto h
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cv
	if cv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if al == 0 {
		V = v
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cw {
		V = v
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cx
	if cx != 0 {
		V = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	V = v
	goto c
T:
	cM = m.Env.PyObject_GetAttr(m, z, aQ)
	a = m.M
	q = cM
	goto p
U:
	if p == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
i:
	cG = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[157])))
	cH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aR == 0 {
		goto T
	}
	cI = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, z, aQ)
	a = m.M
	q = cI
	goto p
n:
	if l2 != 1 {
		goto O
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aP {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aP + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	z = X
	goto i
o:
	ao = 0
	cB = m.G1
	cC = Fn10103(m, l3, l1+l2<<2, b+104, ao, b+100, l2, am, cB+55130, ao)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cC < ao {
		goto U
	}
	if l2 != 0 {
		z = p
		goto i
	}
	if p != 0 {
		z = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W + 55130
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W + 100125
	cD = m.G15
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, W+99579, b+80)
	a = m.M
	goto b
N:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	goto o
q:
	cn = 0
	aI = cn
	aJ = c
	aK = cn
	aL = 0
	aM = cm
	goto R
r:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	j = cf
	k = cg
	l = ci
	n = cj
	o = ck
	goto a
s:
	if R == 0 {
		j = P
		k = Q
		l = S
		n = T
		o = U
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		j = P
		k = Q
		l = S
		n = T
		o = U
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce != 0 {
		j = P
		k = Q
		l = S
		n = T
		o = U
		goto a
	}
	cf = P
	cg = Q
	ch = R
	ci = S
	cj = T
	ck = U
	goto r
t:
	cb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cb {
		goto u
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cc
	if cc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	P = b5
	Q = b6
	R = b7
	S = ca
	T = b8
	U = b9
	goto s
v:
	if N == 0 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto j
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = 0
	if aH == O {
		P = aE
		Q = c
		R = aF
		S = O
		T = O
		U = aG
		goto s
	}
	b5 = aE
	b6 = c
	b7 = aF
	b8 = O
	b9 = aG
	af = aH
	ca = O
	goto t
k:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto w
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	aE = az
	aF = aA
	N = aB
	aG = aD
	aH = aC
	goto v
x:
	if a3 != 0 {
		goto X
	}
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		cm = a4
		goto q
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	cm = a6
	goto q
P:
	ap = 0
	c = Fn10127(m, q, ap, ap)
	a = m.M
	if c == 0 {
		aq = 0
		az = ap
		L = q
		aA = aq
		aB = aq
		aC = aq
		aD = 188
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	cN = m.G9
	if c == cN {
		goto z
	}
	cO = m.G10
	if c == cO {
		goto z
	}
	cP = m.G5
	if c != cP {
		goto Y
	}
z:
	cQ = m.G9
	a3 = base.B2i32(c == cQ)
	goto x
Y:
	aX = 0
	aY = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aX <= aY {
		a3 = aY
		goto x
	}
	aZ = aX
	a0 = c
	a1 = 189
	goto Q
X:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+87)))
	if cS&16 == 0 {
		goto Z
	}
	a7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[159])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741824 <= a8 {
		f = ar
		goto A
	}
	bb = ar
	bc = a8
	bd = a7 + 923480
aa:
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc + 1
	cT = *(*int32)(unsafe.Add(a, uint32(bd)))
	f = cT
A:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bf = 0
	d = m.Env.PyObject_VectorcallMethod(m, cV, b+104, int32(-2147483646), bf)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto B
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if d != 0 {
		goto ac
	}
	j = f
	k = c
	l = bf
	n = 0
	o = 194
	goto a
Z:
	a9 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[158])))
	ba = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ba {
		f = as
		goto A
	}
	bb = as
	bc = ba
	bd = a9 + 925268
	goto aa
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = m.G32
	if bi == cW {
		goto ad
	}
	cX = m.G31
	if bi != cX {
		goto ae
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bj != 3 {
		A = bj
		goto C
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bl {
		at = bk
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bl + 1
	cY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = cY
af:
	aa = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bm {
		bn = at
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bm + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bn = cZ
ag:
	au = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(au)))
	if bo <= 1073741823 {
		bw = Z
		bx = aa
		aw = au
		by = bo
		goto D
	}
	B = Z
	C = aa
	D = au
E:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		e = B
		h = C
		i = D
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA == 0 {
		bH = B
		bI = d
		bJ = C
		bK = D
		goto F
	}
	e = B
	h = C
	i = D
d:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto G
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bN + 1
ah:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	x = m.Env.PyObject_VectorcallMethod(m, de, b+104, int32(-2147483647), bO)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		goto H
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	if x != 0 {
		goto ai
	}
	j = f
	k = e
	l = h
	n = i
	o = 195
	goto a
l:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto I
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	df = Fn10135(m)
	a = m.M
	if df != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	dg = m.G1
	dh = m.G26
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+42843, b+32)
	a = m.M
aj:
	K = 0
	b0 = 194
	if r == K {
		aE = f
		aF = K
		N = ae
		aG = b0
		aH = K
		goto v
	}
	az = f
	L = r
	aA = K
	aB = ae
	aC = K
	aD = b0
	goto k
ak:
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		goto J
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	bV = Fn10134(m, y, i)
	a = m.M
	if bV != 0 {
		goto al
	}
	b5 = f
	b6 = e
	b7 = 0
	b8 = i
	b9 = 195
	af = y
	ca = h
	goto t
m:
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		j = f
		k = F
		l = H
		n = I
		o = J
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		j = f
		k = F
		l = H
		n = I
		o = J
		goto a
	}
	cf = f
	cg = F
	ch = G
	ci = H
	cj = I
	ck = J
	goto r
F:
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	e = bH
	h = bJ
	i = bK
	goto d
am:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto K
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	r = m.T0[ad].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if r != 0 {
		goto an
	}
	bE = 0
	ae = bE
	ax = c7 + 20997
	ay = bE
	goto l
L:
	bB = 0
	F = c
	G = d
	H = bB
	I = bB
	J = 194
	goto m
ae:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto am
	}
	goto L
D:
	*(*int32)(unsafe.Add(a, uint32(aw))) = by + 1
	B = bw
	C = bx
	D = aw
	goto E
ao:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bt {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bt + 1
ap:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bu {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bu + 1
aq:
	av = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= bv {
		B = ab
		C = ac
		D = av
		goto E
	}
	bw = ab
	bx = ac
	aw = av
	by = bv
	goto D
C:
	if A < 4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	c0 = m.G1
	c1 = m.G26
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, c0+99663, b)
	a = m.M
	goto L
ad:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp == 3 {
		goto ao
	}
	A = bp
	goto C
ar:
	bq = 0
	if A < bq {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	br = m.G1
	if A == 1 {
		goto at
	}
	bs = 20997
au:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br + bs
	c4 = m.G26
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, br+42843, b+16)
	a = m.M
as:
	F = c
	G = d
	H = 0
	I = bq
	J = 194
	goto m
at:
	bs = 100125
	goto au
an:
	c9 = m.G1
	w = m.T0[ad].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if w == 0 {
		ae = 0
		ax = c9 + 100125
		ay = 1
		goto l
	}
	da = m.G1
	E = m.T0[ad].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if E == 0 {
		ae = w
		ax = da + 20997
		ay = 2
		goto l
	}
	db = m.T0[ad].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	dc = Fn10133(m, db, 3)
	a = m.M
	if !(0 <= dc) {
		az = f
		L = r
		aA = g
		aB = w
		aC = E
		aD = 194
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		e = r
		h = w
		i = E
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		e = r
		h = w
		i = E
		goto d
	}
	bH = r
	bI = g
	bJ = w
	bK = E
	goto F
ai:
	y = Fn10134(m, x, h)
	a = m.M
	if y != 0 {
		goto ak
	}
	F = e
	G = x
	H = h
	I = i
	J = 195
	goto m
al:
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		goto M
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bX
	if bX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	ag = f
	ah = e
	ai = h
	aj = i
	ak = bV
	goto S
}
func Fn10789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b1, b, b2, ak, al, aF, am, b3, b4, v, P, b5, b6, b7, Q int32
	var aG, F, aH, aI, b8, an, b9, G, aJ, R, ca, cb, cc, aK, aL, aM int32
	var cd, ce, cf, aN, ao, aO, j, cg, ch, S, ap, aP, aQ, aR, aS, A int32
	var aT, H, aU, aq, f, aV, aW, aX, aY, aZ, ar, as, a0, ci, a1, cj int32
	var a2, ck, cl, d, a3, a4, I, cm, cn, c, a5, at, a6, a7, a8, a9 int32
	var co, ba, cp, cq, cr, bb, cs, ct, bc, cu, bd, be, bf, bg, w, bh int32
	var bi, cv, cw, au, av, bj, bk, cx, T, U, J, aw, ax, ay, k, bl int32
	var bm, bn, bo, K, h, g, i, cy, V, bp, bq, e, br, bs, bt, cz int32
	var cA, B, L, bu, bv, az, aA, bw, bx, l, x, W, X, aB, y, by int32
	var bz, bA, bB, bC, bD, cB, cC, bE, bF, bG, bH, bI, bJ, Y, Z, aa int32
	var ab, bK, bL, ac, bM, n, o, p, q, ad, bN, bO, C, z, D, E int32
	var N, ae, bP, bQ, bR, cD, af, aC, ag, ah, ai, aD, bS, r, s, t int32
	var u, bT, bU, bV, bW, bX, bY, aj, bZ, b0, O int32
	var cE int64
	_, _, _ = b7, cc, cr
	aE = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	b2 = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	if l3 == aE {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto a
	}
	if ak == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 689
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R + 100125
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, R+99579, b+16)
	a = m.M
a:
	aO = m.G1
	Fn10624(m, aO+649, 141, aO+2289)
	a = m.M
	O = 0
d:
	m.G0 = b + 96
	return O
b:
	if r == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	if t == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if s == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aj == 0 {
		O = u
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bZ {
		O = u
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b0
	if b0 != 0 {
		O = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	O = u
	goto d
w:
	if 1073741823 < aD {
		r = af
		s = ag
		t = ah
		u = ai
		goto b
	}
	bS = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS
	if bS != 0 {
		r = af
		s = ag
		t = ah
		u = ai
		goto b
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	r = af
	s = ag
	t = ah
	u = ai
	goto b
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bP {
		goto j
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bQ
	if bQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	bR = m.G1
	Fn10624(m, bR+649, N, bR+2289)
	a = m.M
	if z != 0 {
		goto J
	}
	r = C
	s = D
	t = E
	u = 0
	goto b
K:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	ci = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[163])))
	cj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a2 == a0 {
		goto L
	}
	ck = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, F, a1)
	a = m.M
	d = ck
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	a3 = 143
	if d != 0 {
		goto N
	}
	ac = 0
k:
	bM = 0
	n = ac
	o = bM
	p = bM
	q = a3
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		C = n
		z = f
		D = o
		E = p
		N = q
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bN {
		C = n
		z = f
		D = o
		E = p
		N = q
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO
	if bO != 0 {
		C = n
		z = f
		D = o
		E = p
		N = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	C = n
	z = f
	D = o
	E = p
	N = q
	goto c
l:
	as = 0
	C = as
	z = as
	D = ar
	E = as
	N = 142
	goto c
x:
	cg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ch = m.G23
	if cg == ch {
		goto O
	}
	A = 0
	aT = b + 76
	H = j
	aU = -2147483648
P:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	f = Fn10622(m, H, aT, aU, aq)
	a = m.M
	if A == aq {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	if f != 0 {
		goto K
	}
	ar = aZ
	goto l
Q:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto z
	}
	cd = m.G18
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aM, ce)
	a = m.M
	if cf != 0 {
		goto R
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	ar = aN
	goto l
S:
	if v == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
n:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[164])))
	an = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[165])))
	b9 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, b8, an, b9)
	a = m.M
	if G == aH {
		goto Q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aJ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	j = G
	goto x
u:
	if l2 != 1 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	F = Q
	goto n
v:
	am = 0
	b3 = m.G1
	b4 = Fn10751(m, l3, l1+l2<<2, b+72, am, b+68, l2, ak, b3+689, am)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b4 < am {
		goto S
	}
	if l2 != 0 {
		F = v
		goto n
	}
	if v != 0 {
		F = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 689
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 100125
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, P+99579, b+48)
	a = m.M
	goto a
H:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aF + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	goto v
z:
	ao = Fn10627(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	if ao != 0 {
		j = ao
		goto x
	}
	ar = 0
	goto l
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
O:
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	A = ap
	aT = b + 72
	H = S
	aU = 1
	goto P
L:
	cl = m.Env.PyObject_GetAttr(m, F, a1)
	a = m.M
	d = cl
	goto M
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
Y:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	c = m.Env.PyObject_VectorcallMethod(m, cn, b+72, int32(-2147483647), I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto o
	}
	at = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		a7 = at
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6
Z:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	if c == a9 {
		ac = I
		goto k
	}
	co = m.G5
	if c == co {
		ba = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = ba + 15672
		cp = m.G4
		cq = *(*int32)(unsafe.Add(a, uint32(cp)))
		cr = m.Env.PyErr_Format(m, cq, ba+99830, b)
		a = m.M
		ac = I
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = m.G11
	ct = m.G1
	if bb == cs {
		goto aa
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[167])))
	cu = m.G33
	if bb != cu {
		goto ab
	}
aa:
	bd = m.Env.PyDict_Size(m, c)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be <= 1073741823 {
		goto ac
	}
	J = c
	aw = bd
	ax = 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	ay = 0
	if J == ay {
		n = I
		o = ay
		p = ay
		q = a3
		goto e
	}
	k = J
	bl = aw
	bm = ax
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	h = K
	g = K
	i = K
D:
	cy = Fn10790(m, k, bl, b+88, b+84, b+92, bm)
	a = m.M
	switch cy + 1 {
	case 0:
		Y = h
		Z = g
		aa = i
		ab = 143
		goto ae
	case 1:
		goto af
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h == 0 {
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if i == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bt + 1
ag:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = m.G23
	if cz == cA {
		goto ah
	}
	l = 0
	x = e
	W = -2147483648
	X = b + 76
r:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	y = Fn10622(m, x, X, W, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	if l == aB {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	if y != 0 {
		goto ai
	}
	bI = g
	bJ = 144
aj:
	Y = V
	Z = bI
	aa = e
	ab = bJ
ae:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		n = Y
		o = Z
		p = aa
		q = ab
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		n = Y
		o = Z
		p = aa
		q = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = Y
	o = Z
	p = aa
	q = ab
	goto e
F:
	k = w
	bl = 0
	bm = bg
	goto ad
ab:
	if bc == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bg = 0
	w = m.Env.PyObject_VectorcallMethod(m, bc, b+72, int32(-2147483647), bg)
	a = m.M
	if w != 0 {
		goto al
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	ac = bh
	goto k
ac:
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = be + bf
	J = c
	aw = bd
	ax = bf
	goto B
f:
	J = T
	aw = U
	ax = 0
	goto B
ak:
	cx = m.Env.PyObject_GetIter(m, c)
	a = m.M
	T = cx
	U = 0
	goto f
al:
	bi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cv = m.G32
	if bi == cv {
		goto F
	}
	cw = m.G31
	if bi == cw {
		goto F
	}
	au = m.Env.PyObject_GetIter(m, w)
	a = m.M
	av = 0
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		T = au
		U = av
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		T = au
		U = av
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	T = au
	U = av
	goto f
af:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if bG <= 1073741823 {
		goto am
	}
	r = h
	s = g
	t = i
	u = f
	goto b
an:
	bI = y
	bJ = 146
	goto aj
ah:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bu + 1
ao:
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bv + 1
ap:
	az = 1
	aA = b + 72
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		l = B
		x = L
		W = az
		X = aA
		goto r
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		l = B
		x = L
		W = az
		X = aA
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = B
	x = L
	W = az
	X = aA
	goto r
ai:
	if g == 0 {
		goto t
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto t
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cB = m.G5
	if y == cB {
		h = V
		g = y
		i = e
		goto D
	}
	cC = m.Env.PyObject_SetItem(m, f, V, y)
	a = m.M
	if 0 <= cC {
		h = V
		g = y
		i = e
		goto D
	}
	goto an
am:
	bH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	af = h
	aC = f
	ag = g
	ah = i
	ai = f
	aD = bH
	goto w
J:
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	af = C
	aC = z
	ag = D
	ah = E
	ai = 0
	aD = cD
	goto w
}
func Fn10826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b1, b, b2, ak, al, aF, am, b3, b4, v, P, b5, b6, b7, Q int32
	var aG, F, aH, aI, b8, an, b9, G, aJ, R, ca, cb, cc, aK, aL, aM int32
	var cd, ce, cf, aN, ao, aO, j, cg, ch, S, ap, aP, aQ, aR, aS, A int32
	var aT, H, aU, aq, f, aV, aW, aX, aY, aZ, ar, as, a0, ci, a1, cj int32
	var a2, ck, cl, d, a3, a4, I, cm, cn, c, a5, at, a6, a7, a8, a9 int32
	var co, ba, cp, cq, cr, bb, cs, ct, bc, cu, bd, be, bf, bg, w, bh int32
	var bi, cv, cw, au, av, bj, bk, cx, T, U, J, aw, ax, ay, k, bl int32
	var bm, bn, bo, K, h, g, i, cy, e, bp, bq, V, br, bs, bt, cz int32
	var cA, B, L, bu, bv, az, aA, bw, bx, l, x, W, X, aB, y, by int32
	var bz, bA, bB, bC, bD, cB, cC, bE, bF, bG, bH, bI, bJ, Y, Z, aa int32
	var ab, bK, bL, ac, bM, n, o, p, q, ad, bN, bO, C, z, D, E int32
	var N, ae, bP, bQ, bR, cD, af, aC, ag, ah, ai, aD, bS, r, s, t int32
	var u, bT, bU, bV, bW, bX, bY, aj, bZ, b0, O int32
	var cE int64
	_, _, _ = b7, cc, cr
	aE = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	b2 = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	if l3 == aE {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto a
	}
	if ak == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 689
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R + 100125
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, R+99579, b+16)
	a = m.M
a:
	aO = m.G1
	Fn10624(m, aO+618, 337, aO+2289)
	a = m.M
	O = 0
d:
	m.G0 = b + 96
	return O
b:
	if r == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	if t == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if s == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aj == 0 {
		O = u
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bZ {
		O = u
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b0
	if b0 != 0 {
		O = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	O = u
	goto d
w:
	if 1073741823 < aD {
		r = af
		s = ag
		t = ah
		u = ai
		goto b
	}
	bS = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS
	if bS != 0 {
		r = af
		s = ag
		t = ah
		u = ai
		goto b
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	r = af
	s = ag
	t = ah
	u = ai
	goto b
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bP {
		goto j
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bQ
	if bQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	bR = m.G1
	Fn10624(m, bR+618, N, bR+2289)
	a = m.M
	if z != 0 {
		goto J
	}
	r = C
	s = D
	t = E
	u = 0
	goto b
K:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	ci = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[163])))
	cj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a2 == a0 {
		goto L
	}
	ck = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, F, a1)
	a = m.M
	d = ck
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	a3 = 339
	if d != 0 {
		goto N
	}
	ac = 0
k:
	bM = 0
	n = ac
	o = bM
	p = bM
	q = a3
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		C = n
		z = f
		D = o
		E = p
		N = q
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bN {
		C = n
		z = f
		D = o
		E = p
		N = q
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO
	if bO != 0 {
		C = n
		z = f
		D = o
		E = p
		N = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	C = n
	z = f
	D = o
	E = p
	N = q
	goto c
l:
	as = 0
	C = as
	z = as
	D = ar
	E = as
	N = 338
	goto c
x:
	cg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ch = m.G23
	if cg == ch {
		goto O
	}
	A = 0
	aT = b + 76
	H = j
	aU = -2147483648
P:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	f = Fn10622(m, H, aT, aU, aq)
	a = m.M
	if A == aq {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	if f != 0 {
		goto K
	}
	ar = aZ
	goto l
Q:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto z
	}
	cd = m.G18
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aM, ce)
	a = m.M
	if cf != 0 {
		goto R
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	ar = aN
	goto l
S:
	if v == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
n:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[164])))
	an = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[168])))
	b9 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, b8, an, b9)
	a = m.M
	if G == aH {
		goto Q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aJ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	j = G
	goto x
u:
	if l2 != 1 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	F = Q
	goto n
v:
	am = 0
	b3 = m.G1
	b4 = Fn10751(m, l3, l1+l2<<2, b+72, am, b+68, l2, ak, b3+689, am)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b4 < am {
		goto S
	}
	if l2 != 0 {
		F = v
		goto n
	}
	if v != 0 {
		F = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 689
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 100125
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, P+99579, b+48)
	a = m.M
	goto a
H:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aF + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	goto v
z:
	ao = Fn10627(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	if ao != 0 {
		j = ao
		goto x
	}
	ar = 0
	goto l
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
O:
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	A = ap
	aT = b + 72
	H = S
	aU = 1
	goto P
L:
	cl = m.Env.PyObject_GetAttr(m, F, a1)
	a = m.M
	d = cl
	goto M
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
Y:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	c = m.Env.PyObject_VectorcallMethod(m, cn, b+72, int32(-2147483647), I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto o
	}
	at = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		a7 = at
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6
Z:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	if c == a9 {
		ac = I
		goto k
	}
	co = m.G5
	if c == co {
		ba = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = ba + 15672
		cp = m.G4
		cq = *(*int32)(unsafe.Add(a, uint32(cp)))
		cr = m.Env.PyErr_Format(m, cq, ba+99830, b)
		a = m.M
		ac = I
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = m.G11
	ct = m.G1
	if bb == cs {
		goto aa
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[167])))
	cu = m.G33
	if bb != cu {
		goto ab
	}
aa:
	bd = m.Env.PyDict_Size(m, c)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be <= 1073741823 {
		goto ac
	}
	J = c
	aw = bd
	ax = 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	ay = 0
	if J == ay {
		n = I
		o = ay
		p = ay
		q = a3
		goto e
	}
	k = J
	bl = aw
	bm = ax
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	h = K
	g = K
	i = K
D:
	cy = Fn10790(m, k, bl, b+88, b+84, b+92, bm)
	a = m.M
	switch cy + 1 {
	case 0:
		Y = h
		Z = g
		aa = i
		ab = 339
		goto ae
	case 1:
		goto af
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h == 0 {
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if i == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bt + 1
ag:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = m.G23
	if cz == cA {
		goto ah
	}
	l = 0
	x = e
	W = -2147483648
	X = b + 76
r:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	y = Fn10622(m, x, X, W, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	if l == aB {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	if y != 0 {
		goto ai
	}
	bI = g
	bJ = 340
aj:
	Y = e
	Z = bI
	aa = V
	ab = bJ
ae:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		n = Y
		o = Z
		p = aa
		q = ab
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		n = Y
		o = Z
		p = aa
		q = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = Y
	o = Z
	p = aa
	q = ab
	goto e
F:
	k = w
	bl = 0
	bm = bg
	goto ad
ab:
	if bc == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bg = 0
	w = m.Env.PyObject_VectorcallMethod(m, bc, b+72, int32(-2147483647), bg)
	a = m.M
	if w != 0 {
		goto al
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	ac = bh
	goto k
ac:
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = be + bf
	J = c
	aw = bd
	ax = bf
	goto B
f:
	J = T
	aw = U
	ax = 0
	goto B
ak:
	cx = m.Env.PyObject_GetIter(m, c)
	a = m.M
	T = cx
	U = 0
	goto f
al:
	bi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cv = m.G32
	if bi == cv {
		goto F
	}
	cw = m.G31
	if bi == cw {
		goto F
	}
	au = m.Env.PyObject_GetIter(m, w)
	a = m.M
	av = 0
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		T = au
		U = av
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		T = au
		U = av
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	T = au
	U = av
	goto f
af:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if bG <= 1073741823 {
		goto am
	}
	r = h
	s = g
	t = i
	u = f
	goto b
an:
	bI = y
	bJ = 342
	goto aj
ah:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bu + 1
ao:
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bv + 1
ap:
	az = 1
	aA = b + 72
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		l = B
		x = L
		W = az
		X = aA
		goto r
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		l = B
		x = L
		W = az
		X = aA
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = B
	x = L
	W = az
	X = aA
	goto r
ai:
	if g == 0 {
		goto t
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto t
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cB = m.G5
	if y == cB {
		h = e
		g = y
		i = V
		goto D
	}
	cC = m.Env.PyObject_SetItem(m, f, y, V)
	a = m.M
	if 0 <= cC {
		h = e
		g = y
		i = V
		goto D
	}
	goto an
am:
	bH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	af = h
	aC = f
	ag = g
	ah = i
	ai = f
	aD = bH
	goto w
J:
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	af = C
	aC = z
	ag = D
	ah = E
	ai = 0
	aD = cD
	goto w
}
func Fn11142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bO, b, bP, P, Q, am, bQ, bR, q, E, bS, bT, bU, F, an int32
	var d, bV, ao, bW, ap, bX, G, bY, bZ, b0, aq, ar, b1, f, as, at int32
	var au, b2, b3, h, av, R, aw, ax, ay, b4, b5, b6, b7, az, aA, aB int32
	var aC, S, aD, aE, b8, T, b9, y, aF, aG, ca, cb, cc, aH, i, cd int32
	var aI, ce, aJ, cf, cg, j, aK, aL, ch, aM, ci, aN, cj, ck, g, U int32
	var aO, aP, cl, cm, cn, co, aQ, aR, aS, aT, cp, aU, cq, aV, cr, cs int32
	var c, aW, aX, aY, ct, V, cu, z, aZ, a0, cv, cw, cx, a1, k, cy int32
	var a2, cz, a3, cA, cB, l, a4, a5, cC, a6, cD, a7, cE, cF, p, a8 int32
	var a9, ba, cG, W, cH, A, bb, bc, cI, cJ, cK, bd, n, cL, be, cM int32
	var bf, cN, cO, o, bg, bh, cP, bi, cQ, bj, cR, cS, H, bk, bl, r int32
	var cT, cU, bm, bn, bo, bp, bq, br, bs, X, bt, bu, Y, I, J, K int32
	var L, N, O, bv, Z, aa, ab, ac, ad, ae, bw, bx, af, ag, ah, ai int32
	var aj, by, s, t, u, v, bz, bA, bB, bC, bD, bE, B, C, bF, bG int32
	var bH, bI, e, bJ, ak, bK, w, x, bL, bM, bN, D int32
	var cV int64
	_, _ = bU, b0
	al = 0
	bO = m.G0
	b = bO - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	bP = m.G1
	cV = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
	if l3 == al {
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
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 29631
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 100125
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, G+99579, b)
	a = m.M
b:
	bN = m.G1
	Fn10885(m, bN+29589, 687, bN+2805)
	a = m.M
	D = 0
c:
	m.G0 = b + 64
	return D
o:
	as = 689
	if f == 0 {
		e = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
O:
	au = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	h = m.Env.PyObject_VectorcallMethod(m, b3, b+56, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto h
	}
	R = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		ax = R
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw
P:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if h == 0 {
		e = as
		goto a
	}
	b4 = m.G9
	if h == b4 {
		goto p
	}
	b5 = m.G10
	if h == b5 {
		goto p
	}
	b6 = m.G5
	if h != b6 {
		goto Q
	}
p:
	b7 = m.G9
	aA = base.B2i32(h == b7)
R:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if aA == 0 {
		goto S
	}
	S = m.G9
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	if aD < 1073741824 {
		bu = aD
		Y = S
		goto r
	}
	w = d
	x = S
d:
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bL {
		D = x
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bM
	if bM != 0 {
		D = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	D = x
	goto c
T:
	b1 = m.Env.PyObject_GetAttr(m, d, ao)
	a = m.M
	f = b1
	goto o
U:
	if q == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
i:
	bV = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[170])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ap == 0 {
		goto T
	}
	bX = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	f = bX
	goto o
m:
	if l2 != 1 {
		goto N
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	d = F
	goto i
n:
	bQ = m.G1
	bR = Fn11038(m, l3, l1+l2<<2, b+56, b+52, l2, P, bQ+29631)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bR < 0 {
		goto U
	}
	if l2 != 0 {
		d = q
		goto i
	}
	if q != 0 {
		d = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 29631
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 100125
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, E+99579, b+32)
	a = m.M
	goto b
M:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto n
a:
	bJ = m.G1
	Fn10885(m, bJ+29589, e, bJ+2805)
	a = m.M
	ak = 0
	bK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bK == ak {
		D = ak
		goto c
	}
	w = bK
	x = ak
	goto d
s:
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	e = bI
	goto a
j:
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		e = C
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		e = C
		goto a
	}
	bH = B
	bI = C
	goto s
Q:
	az = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= az {
		aA = az
		goto R
	}
	B = h
	C = 689
	goto j
e:
	if v == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if s == 0 {
		e = u
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		e = u
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		e = u
		goto a
	}
	bH = s
	bI = u
	goto s
t:
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = by
	if by != 0 {
		s = ag
		t = ah
		u = ai
		v = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	s = ag
	t = ah
	u = ai
	v = aj
	goto e
u:
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bw {
		s = ab
		t = ac
		u = ad
		v = ae
		goto e
	}
	bx = bw
	af = aa
	ag = ab
	ah = ac
	ai = ad
	aj = ae
	goto t
v:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		s = L
		t = N
		u = 696
		v = O
		goto e
	}
	Z = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		bx = Z
		af = c
		ag = L
		ah = N
		ai = 696
		aj = O
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aa = c
	ab = L
	ac = N
	ad = 696
	ae = O
	goto u
f:
	L = 0
	N = J
	O = K
	goto v
g:
	J = 0
	K = I
	goto f
w:
	I = 0
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bu + 1
	w = d
	x = Y
	goto d
S:
	aE = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[173])))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[174])))
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, b8, T, b9)
	a = m.M
	if y == 0 {
		goto X
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		i = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aF + 1
	i = y
x:
	cd = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[175])))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aJ == 0 {
		goto Y
	}
	cf = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, i, aI)
	a = m.M
	j = cf
Z:
	if j != 0 {
		goto aa
	}
	B = i
	C = 695
	goto j
X:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto y
	}
	ca = m.G18
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aG, cb)
	a = m.M
	if cc != 0 {
		goto ab
	}
	e = 695
	goto a
y:
	aH = Fn10904(m, T)
	a = m.M
	if aH != 0 {
		i = aH
		goto x
	}
	e = 695
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Y:
	cg = m.Env.PyObject_GetAttr(m, i, aI)
	a = m.M
	j = cg
	goto Z
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	ch = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[176])))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aN == 0 {
		goto ac
	}
	cj = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, j, aM)
	a = m.M
	g = cj
ad:
	if g != 0 {
		goto ae
	}
	U = 0
	aa = j
	ab = U
	ac = U
	ad = 695
	ae = U
	goto u
ac:
	ck = m.Env.PyObject_GetAttr(m, j, aM)
	a = m.M
	g = ck
	goto ad
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cl = m.G9
	if g == cl {
		goto B
	}
	cm = m.G10
	if g == cm {
		goto B
	}
	cn = m.G5
	if g != cn {
		goto af
	}
B:
	co = m.G9
	aR = base.B2i32(g == co)
ag:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if aR == 0 {
		goto ah
	}
	cp = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[170])))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aV == 0 {
		goto ai
	}
	cr = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, aU)
	a = m.M
	c = cr
aj:
	aW = 696
	if c == 0 {
		e = aW
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
ak:
	aY = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[173])))
	V = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[174])))
	cu = *(*int32)(unsafe.Add(a, uint32(V)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, ct, V, cu)
	a = m.M
	if z == 0 {
		goto al
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		k = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ + 1
	k = z
D:
	cy = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[175])))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a3 == 0 {
		goto am
	}
	cA = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, k, a2)
	a = m.M
	l = cA
an:
	if l == 0 {
		I = k
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cC = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[177])))
	cD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a7 == 0 {
		goto ao
	}
	cE = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, l, a6)
	a = m.M
	p = cE
ap:
	if p != 0 {
		goto aq
	}
	J = l
	K = 0
	goto f
af:
	aQ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto ag
	}
	B = g
	C = 695
	goto j
ah:
	X = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741824 <= bt {
		w = d
		x = X
		goto d
	}
	bu = bt
	Y = X
	goto r
ai:
	cs = m.Env.PyObject_GetAttr(m, d, aU)
	a = m.M
	c = cs
	goto aj
al:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto ar
	}
	cv = m.G18
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, a0, cw)
	a = m.M
	if cx == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	a1 = Fn10904(m, V)
	a = m.M
	if a1 == 0 {
		goto w
	}
	k = a1
	goto D
am:
	cB = m.Env.PyObject_GetAttr(m, k, a2)
	a = m.M
	l = cB
	goto an
ao:
	cF = m.Env.PyObject_GetAttr(m, l, a6)
	a = m.M
	p = cF
	goto ap
aq:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	ba = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[173])))
	W = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[174])))
	cH = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cG, W, cH)
	a = m.M
	if A == 0 {
		goto as
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		n = A
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bb + 1
	n = A
G:
	cL = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[175])))
	cM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if bf == 0 {
		goto at
	}
	cN = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, n, be)
	a = m.M
	o = cN
au:
	if o == 0 {
		J = n
		K = p
		goto f
	}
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
	cP = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[176])))
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bj == 0 {
		goto av
	}
	cR = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, o, bi)
	a = m.M
	H = cR
aw:
	if H != 0 {
		goto ax
	}
	L = o
	N = 0
	O = p
	goto v
as:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto ay
	}
	cI = m.G18
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, bc, cJ)
	a = m.M
	if cK == 0 {
		I = p
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bd = Fn10904(m, W)
	a = m.M
	if bd == 0 {
		I = p
		goto g
	}
	n = bd
	goto G
at:
	cO = m.Env.PyObject_GetAttr(m, n, be)
	a = m.M
	o = cO
	goto au
av:
	cS = m.Env.PyObject_GetAttr(m, o, bi)
	a = m.M
	H = cS
	goto aw
ax:
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if r == 0 {
		J = H
		K = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bm = m.Env.PyObject_VectorcallMethod(m, cU, b+56, int32(-2147483646), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if bm != 0 {
		w = d
		x = bm
		goto d
	}
	e = aW
	goto a
}
