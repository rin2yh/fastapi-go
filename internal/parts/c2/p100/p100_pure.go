//go:build !arm64 && !amd64

package p100

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p99"
	"unsafe"
)

func Fn716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, b, ao, bU, J, ap, W, aq, X, ar, bV, as, bW, Y, at, Z int32
	var au, K, bX, bY, bZ, b0, av, b1, aw, aa, ab, ax, b2, ay, az, ac int32
	var p, q, b3, b4, b5, b6, aA, aB, L, y, ad, aC, b7, aD, aE, z int32
	var b8, b9, aF, aG, aH, aI, aJ, i, aK, e, ae, af, aL, ag, aM, aN int32
	var ca, cb, cc, A, cd, ce, cf, cg, k, B, aO, ch, ah, ci, C, aP int32
	var aQ, cj, ck, cl, aR, d, cm, aS, cn, aT, co, cp, f, N, aU, cq int32
	var cr, ai, aj, aV, aW, aX, aY, aZ, D, r, a0, c, a1, a2, a3, a4 int32
	var cs, ct, cu, cv, a5, a6, a7, a8, cw, cx, cy, cz, a9, ba, bb, cA int32
	var ak, cB, E, bc, bd, cC, cD, cE, be, g, cF, bf, cG, bg, cH, cI int32
	var h, O, P, F, al, bh, bi, bj, bk, bl, bm, cJ, cK, am, an, bn int32
	var bo, bp, bq, s, G, br, bs, cL, cM, Q, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, t, u, bC, bD, v, w, x, bE, bF, l, n, bG, bH int32
	var o, j, bI, bJ, R, bK, bL, S, bM, bN, H, T, cN, cO, cP, U int32
	var bO, bP, V, bQ, bR, bS, I int32
	var cQ int64
	_, _, _ = bZ, b8, cP
	bT = m.G0
	b = bT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ao = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	cQ = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	if l3 == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto q
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto r
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 43675
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27185
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, K+122245, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bR
	if bR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	bS = m.G1
	Fn646(m, bS+43646, 477, bS+3939)
	a = m.M
	I = 0
f:
	m.G0 = b + 80
	return I
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bP
	if bP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 43675
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27185
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, T+122245, b+32)
	a = m.M
	goto d
O:
	H = p + 2
	goto b
P:
	H = p + 3
	goto b
g:
	aB = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[2])))
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[3])))
	if aC < 1 {
		goto s
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if b7 != 12 {
		goto s
	}
	aD = m.G1
	aE = aC + -1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[3]))) = aE
	z = *(*int32)(unsafe.Add(a, uint32(aD+902324+aE<<2)+1092))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	b8 = m.Env.PyObject_Init(m, z, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	i = z
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
R:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto S
	}
	ae = 478
	af = i
t:
	aL = m.G1
	Fn646(m, aL+43646, ae, aL+3939)
	a = m.M
	o = af
	j = 0
h:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		I = j
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		I = j
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		I = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = j
	goto f
v:
	aw = (2 - l2) & 3
	if aw == 0 {
		ac = l2
		goto T
	}
	aa = l2
	ab = b + 72 + l2<<2
	ax = aw
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b2 == 0 {
		H = aa
		goto b
	}
	ay = aa + 1
	az = ax + -1
	if az != 0 {
		aa = ay
		ab = ab + 4
		ax = az
		goto U
	}
	ac = ay
T:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = ac
	q = b + 72 + ac<<2
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b3 == 0 {
		H = p
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b4 != 0 {
		goto W
	}
	H = p + 1
	goto b
L:
	b0 = m.G1
	av = 0
	b1 = Fn692(m, l3, ap, b+56, b+72, l2, J, b0+43675, av)
	a = m.M
	if b1 < av {
		goto d
	}
	goto v
q:
	if l2 != 2 {
		goto N
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	bV = m.G1
	as = 0
	bW = Fn692(m, l3, ap, b+56, b+72, l2, J, bV+43675, as)
	a = m.M
	if bW < as {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
M:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto r
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b5 == 0 {
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b6 == 0 {
		goto P
	}
	aA = p + 4
	if aA != 2 {
		p = aA
		q = q + 16
		goto V
	}
	goto g
S:
	ag = 0
	aM = 478
	aN = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4])))
	cb = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[5])))
	cc = m.Env.PyDict_SetItem(m, e, ca, cb)
	a = m.M
	if ag <= cc {
		goto ab
	}
	O = ag
	P = 0
	F = e
	al = aM
w:
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	bj = m.G1
	Fn646(m, bj+43646, al, bj+3939)
	a = m.M
	bk = 0
	if P != 0 {
		v = O
		w = P
		x = bk
		goto i
	}
	l = O
	n = bk
l:
	if l == 0 {
		o = i
		j = n
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		o = i
		j = n
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		o = i
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = i
	j = n
	goto h
s:
	b9 = *(*int32)(unsafe.Add(a, uint32(L)+152))
	aF = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, L, 0)
	a = m.M
	if aF != 0 {
		i = aF
		goto Q
	}
	aG = 477
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		ae = aG
		af = aH
		goto t
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	ae = aG
	af = aJ
	goto t
i:
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		l = v
		n = x
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		l = v
		n = x
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = v
	n = x
	goto l
y:
	v = bD
	w = k
	x = 0
	goto i
a:
	bC = m.G1
	Fn646(m, bC+43646, u, bC+3939)
	a = m.M
	bD = t
	goto y
m:
	t = 0
	u = 482
	goto a
c:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		v = c
		w = k
		x = bz
		goto i
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	v = c
	w = k
	x = bB
	goto i
ac:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cK = m.G27
	if cJ == cK {
		goto ad
	}
	s = 0
	G = h
	br = b + 60
	bs = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	Q = Fn639(m, G, br, bs)
	a = m.M
	if s == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if Q != 0 {
		goto af
	}
	t = c
	u = 485
	goto a
ab:
	A = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	k = Fn644(m, A+739972, cd, i, ce, cf, cg)
	a = m.M
	if k == 0 {
		O = ag
		P = 0
		F = e
		al = aM
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = e
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	if B == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aO = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[9])))
	ah = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[11])))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ah, ci)
	a = m.M
	if C == 0 {
		goto ag
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		d = C
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aP + 1
	d = C
B:
	cm = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[12])))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aT == 0 {
		goto ah
	}
	co = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	f = co
ai:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto aj
	}
	if 1073741823 < N {
		goto C
	}
	aU = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cr = m.G27
	if cq == cr {
		goto ak
	}
	aZ = b + 60
	D = f
	r = 0
	a0 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	c = Fn639(m, D, aZ, a0)
	a = m.M
	if r == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if c == 0 {
		goto m
	}
	cs = m.G22
	if y == cs {
		goto E
	}
	ct = m.G21
	if y == ct {
		goto E
	}
	cu = m.G5
	if y != cu {
		goto am
	}
E:
	cv = m.G22
	a8 = base.B2i32(y == cv)
an:
	if a8 == 0 {
		goto c
	}
	cw = m.G22
	if c == cw {
		goto F
	}
	cx = m.G21
	if c == cx {
		goto F
	}
	cy = m.G5
	if c != cy {
		goto ao
	}
F:
	cz = m.G22
	ba = base.B2i32(c == cz)
ap:
	if ba != 0 {
		goto c
	}
	bb = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[9])))
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[13])))
	cB = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ak, cB)
	a = m.M
	if E == 0 {
		goto aq
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		g = E
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bc + 1
	g = E
G:
	cF = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[14])))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bg == 0 {
		goto ar
	}
	cH = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, g, bf)
	a = m.M
	h = cH
as:
	if h != 0 {
		goto ac
	}
	O = c
	P = k
	F = g
	al = 485
	goto w
ag:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto at
	}
	cj = m.G13
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aQ, ck)
	a = m.M
	if cl == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aR = Fn648(m, ah)
	a = m.M
	if aR == 0 {
		goto m
	}
	d = aR
	goto B
ah:
	cp = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	f = cp
	goto ai
aj:
	if 1073741823 < N {
		goto H
	}
	a6 = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	a7 = m.G1
	Fn646(m, a7+43646, 482, a7+3939)
	a = m.M
	bD = 0
	goto y
ak:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aV + 1
au:
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aW + 1
av:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	aZ = b + 56
	D = ai
	r = aj
	a0 = 2
	goto al
am:
	a5 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= a5 {
		a8 = a5
		goto an
	}
	t = c
	u = 484
	goto a
ao:
	a9 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= a9 {
		ba = a9
		goto ap
	}
	t = c
	u = 484
	goto a
aq:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto J
	}
	cC = m.G13
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, bd, cD)
	a = m.M
	if cE != 0 {
		goto aw
	}
	t = c
	u = 485
	goto a
J:
	be = Fn648(m, ak)
	a = m.M
	if be != 0 {
		g = be
		goto G
	}
	t = c
	u = 485
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ar:
	cI = m.Env.PyObject_GetAttr(m, g, bf)
	a = m.M
	h = cI
	goto as
ad:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bn {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bn + 1
ax:
	bo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bo + 1
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	s = an
	G = am
	br = b + 56
	bs = 2
	goto ae
af:
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
}
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, b, an, bX, J, ao, W, ap, X, aq, bY, ar, bZ, Y, as, Z int32
	var at, K, b0, b1, b2, b3, au, b4, av, aa, ab, aw, b5, ax, ay, ac int32
	var p, q, b6, b7, b8, b9, az, aA, L, y, ad, aB, ca, aC, aD, z int32
	var cb, cc, aE, aF, aG, aH, aI, i, aJ, e, ae, af, aK, aL, aM, aN int32
	var cd, ce, cf, aO, A, cg, ch, ci, cj, k, B, aP, ck, ag, cl, C int32
	var aQ, aR, cm, cn, co, aS, d, cp, aT, cq, aU, cr, cs, f, N, aV int32
	var ct, cu, ah, ai, aW, aX, aY, aZ, a0, D, r, a1, a2, c, a3, a4 int32
	var a5, a6, cv, cw, cx, cy, a7, a8, a9, ba, cz, cA, cB, cC, bb, bc int32
	var bd, cD, aj, cE, E, be, bf, cF, cG, cH, bg, g, cI, bh, cJ, bi int32
	var cK, cL, h, O, P, F, ak, bj, bk, bl, bm, bn, bo, cM, cN, al int32
	var am, bp, bq, br, bs, s, G, bt, bu, cO, cP, bv, Q, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, t, u, bF, bG, v, w, x, bH, bI, l int32
	var n, bJ, bK, o, j, bL, bM, R, bN, bO, S, bP, bQ, H, T, cQ int32
	var cR, cS, U, bR, bS, V, bT, bU, bV, I int32
	var cT int64
	_, _, _ = b2, cb, cS
	bW = m.G0
	b = bW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	an = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	cT = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cT
	if l3 == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto q
	}
	ao = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto r
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 43454
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27185
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, K+122245, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	bV = m.G1
	Fn750(m, bV+43422, 1002, bV+3987)
	a = m.M
	I = 0
f:
	m.G0 = b + 80
	return I
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bS
	if bS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 43454
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27185
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, T+122245, b+32)
	a = m.M
	goto d
O:
	H = p + 2
	goto b
P:
	H = p + 3
	goto b
g:
	aA = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[17])))
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[18])))
	if aB < 1 {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if ca != 12 {
		goto s
	}
	aC = m.G1
	aD = aB + -1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[18]))) = aD
	z = *(*int32)(unsafe.Add(a, uint32(aC+903748+aD<<2)+1312))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	cb = m.Env.PyObject_Init(m, z, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	i = z
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
R:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto S
	}
	ae = 1003
	af = i
t:
	aK = m.G1
	Fn750(m, aK+43422, ae, aK+3987)
	a = m.M
	o = af
	j = 0
h:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		I = j
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		I = j
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ != 0 {
		I = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = j
	goto f
v:
	av = (2 - l2) & 3
	if av == 0 {
		ac = l2
		goto T
	}
	aa = l2
	ab = b + 72 + l2<<2
	aw = av
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b5 == 0 {
		H = aa
		goto b
	}
	ax = aa + 1
	ay = aw + -1
	if ay != 0 {
		aa = ax
		ab = ab + 4
		aw = ay
		goto U
	}
	ac = ax
T:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = ac
	q = b + 72 + ac<<2
V:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b6 == 0 {
		H = p
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b7 != 0 {
		goto W
	}
	H = p + 1
	goto b
L:
	b3 = m.G1
	au = 0
	b4 = Fn799(m, l3, ao, b+56, b+72, l2, J, b3+43454, au)
	a = m.M
	if b4 < au {
		goto d
	}
	goto v
q:
	if l2 != 2 {
		goto N
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	bY = m.G1
	ar = 0
	bZ = Fn799(m, l3, ao, b+56, b+72, l2, J, bY+43454, ar)
	a = m.M
	if bZ < ar {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
M:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto r
W:
	b8 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b8 == 0 {
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b9 == 0 {
		goto P
	}
	az = p + 4
	if az != 2 {
		p = az
		q = q + 16
		goto V
	}
	goto g
S:
	aL = 0
	aM = 1003
	aN = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[19])))
	ce = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[20])))
	cf = m.Env.PyDict_SetItem(m, e, cd, ce)
	a = m.M
	if aL <= cf {
		goto ab
	}
	O = aL
	P = 0
	F = e
	ak = aM
w:
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	bl = m.G1
	Fn750(m, bl+43422, ak, bl+3987)
	a = m.M
	bm = 0
	if P != 0 {
		v = O
		w = P
		x = bm
		goto i
	}
	l = O
	n = bm
l:
	if l == 0 {
		o = i
		j = n
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		o = i
		j = n
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		o = i
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = i
	j = n
	goto h
s:
	cc = *(*int32)(unsafe.Add(a, uint32(L)+152))
	aE = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, L, 0)
	a = m.M
	if aE != 0 {
		i = aE
		goto Q
	}
	aF = 1002
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		ae = aF
		af = aG
		goto t
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	ae = aF
	af = aI
	goto t
i:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		l = v
		n = x
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		l = v
		n = x
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = v
	n = x
	goto l
y:
	v = bG
	w = k
	x = 0
	goto i
a:
	bF = m.G1
	Fn750(m, bF+43422, u, bF+3987)
	a = m.M
	bG = t
	goto y
m:
	t = 0
	u = 1010
	goto a
c:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		v = c
		w = k
		x = bC
		goto i
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	v = c
	w = k
	x = bE
	goto i
ac:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cN = m.G27
	if cM == cN {
		goto ad
	}
	s = 0
	G = h
	bt = b + 60
	bu = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cP
	bv = 0
	Q = Fn742(m, G, bt, bu, bv)
	a = m.M
	if s == bv {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto n
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto A
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if Q != 0 {
		goto af
	}
	t = c
	u = 1013
	goto a
ab:
	aO = 0
	A = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[22])))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	ci = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[24])))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25])))
	k = Fn747(m, A+742020, aO, cg, i, ch, ci, cj)
	a = m.M
	if k == 0 {
		O = aO
		P = 0
		F = e
		ak = aM
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = e
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	if B == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aP = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[24])))
	ag = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[26])))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ag, cl)
	a = m.M
	if C == 0 {
		goto ag
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		d = C
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ + 1
	d = C
B:
	cp = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[27])))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aU == 0 {
		goto ah
	}
	cr = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, d, aT)
	a = m.M
	f = cr
ai:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto aj
	}
	if 1073741823 < N {
		goto C
	}
	aV = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cu = m.G27
	if ct == cu {
		goto ak
	}
	a0 = b + 60
	D = f
	r = 0
	a1 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	a2 = 0
	c = Fn742(m, D, a0, a1, a2)
	a = m.M
	if r == a2 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if c == 0 {
		goto m
	}
	cv = m.G22
	if y == cv {
		goto E
	}
	cw = m.G21
	if y == cw {
		goto E
	}
	cx = m.G5
	if y != cx {
		goto am
	}
E:
	cy = m.G22
	ba = base.B2i32(y == cy)
an:
	if ba == 0 {
		goto c
	}
	cz = m.G22
	if c == cz {
		goto F
	}
	cA = m.G21
	if c == cA {
		goto F
	}
	cB = m.G5
	if c != cB {
		goto ao
	}
F:
	cC = m.G22
	bc = base.B2i32(c == cC)
ap:
	if bc != 0 {
		goto c
	}
	bd = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[24])))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[28])))
	cE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cD, aj, cE)
	a = m.M
	if E == 0 {
		goto aq
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		g = E
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = be + 1
	g = E
G:
	cI = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[29])))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if bi == 0 {
		goto ar
	}
	cK = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, g, bh)
	a = m.M
	h = cK
as:
	if h != 0 {
		goto ac
	}
	O = c
	P = k
	F = g
	ak = 1013
	goto w
ag:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto at
	}
	cm = m.G13
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aR, cn)
	a = m.M
	if co == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aS = Fn752(m, ag)
	a = m.M
	if aS == 0 {
		goto m
	}
	d = aS
	goto B
ah:
	cs = m.Env.PyObject_GetAttr(m, d, aT)
	a = m.M
	f = cs
	goto ai
aj:
	if 1073741823 < N {
		goto H
	}
	a8 = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	a9 = m.G1
	Fn750(m, a9+43422, 1010, a9+3987)
	a = m.M
	bG = 0
	goto y
ak:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aW + 1
au:
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aX {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX + 1
av:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto I
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	a0 = b + 56
	D = ah
	r = ai
	a1 = 2
	goto al
am:
	a7 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= a7 {
		ba = a7
		goto an
	}
	t = c
	u = 1012
	goto a
ao:
	bb = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bb {
		bc = bb
		goto ap
	}
	t = c
	u = 1012
	goto a
aq:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto J
	}
	cF = m.G13
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, bf, cG)
	a = m.M
	if cH != 0 {
		goto aw
	}
	t = c
	u = 1013
	goto a
J:
	bg = Fn752(m, aj)
	a = m.M
	if bg != 0 {
		g = bg
		goto G
	}
	t = c
	u = 1013
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ar:
	cL = m.Env.PyObject_GetAttr(m, g, bh)
	a = m.M
	h = cL
	goto as
ad:
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bp {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bp + 1
ax:
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bq {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bq + 1
ay:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto K
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	s = am
	G = al
	bt = b + 56
	bu = 2
	goto ae
af:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bB
	if bB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
}
func Fn977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bK, b, al, B, am, S, an, T, ao, U, ap, bL, bM, V, aq int32
	var W, ar, X, as, C, bN, bO, bP, bQ, bR, at, au, Y, Z, bS, aa int32
	var ab, n, o, bT, bU, bV, bW, av, g, aw, ax, ay, f, az, bX, ac int32
	var bY, r, aA, aB, bZ, b0, b1, aC, aD, h, b2, aE, b3, aF, b4, b5 int32
	var j, D, aG, b6, b7, ad, ae, aH, aI, aJ, aK, p, s, aL, aM, aN int32
	var t, aO, aP, aQ, aR, aS, aT, b8, b9, aU, ca, cb, cc, cd, ce, af int32
	var aV, cf, cg, E, ch, aW, ci, aX, cj, c, aY, ck, ag, cl, u, aZ int32
	var a0, cm, cn, co, a1, a2, a3, i, cp, a4, cq, a5, cr, cs, k, F int32
	var a6, ct, cu, ah, ai, a7, a8, a9, ba, q, v, bb, bc, bd, w, be int32
	var bf, bg, bh, bi, bj, cv, cw, bk, cx, cy, cz, cA, cB, bl, cC, cD int32
	var cE, cF, bm, bn, bo, bp, bq, br, bs, d, e, bt, cG, G, H, aj int32
	var bu, x, y, I, J, bv, bw, l, K, bx, by, L, bz, bA, N, bB int32
	var bC, z, O, cH, cI, cJ, P, bD, bE, Q, bF, bG, R, bH, bI, bJ int32
	var A int32
	var cK, cL int64
	_, _ = bP, cJ
	ak = 0
	bK = m.G0
	b = bK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	al = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	if l3 == ak {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto q
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 47006
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 27185
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+122245, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	bJ = m.G1
	Fn874(m, bJ+46952, 131, bJ+1234)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 47006
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 27185
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, O+122245, b+32)
	a = m.M
	goto c
K:
	z = o + 2
	goto b
L:
	z = o + 3
	goto b
M:
	z = l2 + Z
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
N:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto O
	}
	az = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[32])))
	ac = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[33])))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bX, ac, bY)
	a = m.M
	if r == 0 {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		h = r
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aA + 1
	h = r
t:
	b2 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[34])))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aF == 0 {
		goto Q
	}
	b4 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	j = b4
R:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto S
	}
	if 1073741823 < D {
		goto u
	}
	aG = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = m.G27
	if b6 == b7 {
		goto T
	}
	p = 0
	s = j
	aL = b + 68
	aM = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aN = 0
	t = Fn864(m, s, aL, aM, aN)
	a = m.M
	if p == aN {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if t != 0 {
		goto V
	}
	d = g
	e = 145
a:
	bt = m.G1
	Fn874(m, bt+46952, e, bt+1234)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	G = 0
	H = d
	aj = cG
W:
	if 1073741823 < aj {
		x = G
		y = H
		goto j
	}
	bu = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		x = G
		y = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	x = G
	y = H
j:
	if y == 0 {
		l = x
		goto k
	}
	I = x
	J = y
X:
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		l = I
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		l = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	l = I
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		A = l
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		A = l
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		A = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = l
	goto e
w:
	at = 3
	au = l2 & at
	if au == at {
		ab = l2
		goto Y
	}
	Y = b + 80 + l2<<2
	Z = 0
Z:
	bS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bS == 0 {
		goto M
	}
	aa = Z + 1
	if au^aa != 3 {
		Y = Y + 4
		Z = aa
		goto Z
	}
	ab = l2 + aa
Y:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 80 + ab<<2
	o = ab
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if bT == 0 {
		z = o
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bU != 0 {
		goto ab
	}
	z = o + 1
	goto b
H:
	bQ = m.G1
	bR = Fn959(m, l3, am, b+64, b+80, l2, B, bQ+47006)
	a = m.M
	if bR < 0 {
		goto c
	}
	goto w
q:
	if l2 != 3 {
		goto J
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	goto f
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	bL = m.G1
	bM = Fn959(m, l3, am, b+64, b+80, l2, B, bL+47006)
	a = m.M
	if bM < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto r
I:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto s
ab:
	bV = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bV == 0 {
		goto K
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bW == 0 {
		goto L
	}
	av = o + 4
	if av != 3 {
		n = n + 16
		o = av
		goto aa
	}
	goto f
O:
	aD = m.G1
	Fn874(m, aD+46952, 143, aD+1234)
	a = m.M
	I = 0
	J = g
	goto X
P:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto x
	}
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aB, b0)
	a = m.M
	if b1 != 0 {
		goto ai
	}
	d = g
	e = 145
	goto a
x:
	aC = Fn877(m, ac)
	a = m.M
	if aC != 0 {
		h = aC
		goto t
	}
	d = g
	e = 145
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
Q:
	b5 = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	j = b5
	goto R
y:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	d = br
	e = bs
	goto a
n:
	cp = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[34])))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a5 == 0 {
		goto aj
	}
	cr = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, i, a4)
	a = m.M
	k = cr
ak:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto al
	}
	if 1073741823 < F {
		goto z
	}
	a6 = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	ct = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cu = m.G27
	if ct == cu {
		goto am
	}
	q = 0
	v = k
	bb = b + 68
	bc = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bd = 0
	w = Fn864(m, v, bb, bc, bd)
	a = m.M
	if q == bd {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if w != 0 {
		goto ao
	}
	d = c
	e = 152
	goto a
S:
	if D <= 1073741823 {
		goto ap
	}
	d = g
	e = 145
	goto a
T:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
aq:
	aI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aI {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aI + 1
ar:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	p = ae
	s = ad
	aL = b + 64
	aM = 2
	goto U
V:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	b8 = m.G5
	b9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[35])))
	if t == b8 {
		goto as
	}
	ca = m.Env.PyDict_SetItem(m, f, aU, ay)
	a = m.M
	if !(0 <= ca) {
		d = g
		e = 146
		goto a
	}
at:
	cd = m.G5
	if g != cd {
		c = g
		goto p
	}
	ce = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[36])))
	aV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aV {
		E = af
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aV + 1
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[36])))
	E = cg
au:
	ch = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aW {
		c = E
		goto p
	}
	ci = m.G5
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = aX
	if aX != 0 {
		c = E
		goto p
	}
	cj = m.G5
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	c = E
p:
	aY = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[32])))
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[37])))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ag, cl)
	a = m.M
	if u == 0 {
		goto av
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		i = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ + 1
	i = u
	goto n
as:
	cb = m.G5
	cc = m.Env.PyDict_SetItem(m, f, aU, cb)
	a = m.M
	if 0 <= cc {
		goto at
	}
	d = g
	e = 148
	goto a
av:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto D
	}
	cm = m.G13
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, a0, cn)
	a = m.M
	if co != 0 {
		goto aw
	}
	d = c
	e = 152
	goto a
D:
	a1 = Fn877(m, ag)
	a = m.M
	if a1 != 0 {
		i = a1
		goto n
	}
	d = c
	e = 152
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ap:
	a2 = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	a3 = 145
	if a2 == 0 {
		bq = h
		br = g
		bs = a3
		goto y
	}
	d = g
	e = a3
	goto a
aj:
	cs = m.Env.PyObject_GetAttr(m, i, a4)
	a = m.M
	k = cs
	goto ak
al:
	if F <= 1073741823 {
		goto ax
	}
	d = c
	e = 152
	goto a
am:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a8 + 1
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	q = ai
	v = ah
	bb = b + 64
	bc = 2
	goto an
ao:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	cv = m.G5
	cw = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[38])))
	if w == cv {
		goto aA
	}
	cx = m.Env.PyDict_SetItem(m, f, bk, c)
	a = m.M
	if !(0 <= cx) {
		d = c
		e = 153
		goto a
	}
aB:
	cA = m.G5
	cB = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[39])))
	if ax != cA {
		goto aC
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[36])))
	cE = m.Env.PyDict_SetItem(m, f, bl, cD)
	a = m.M
	if 0 <= cE {
		goto G
	}
	d = c
	e = 158
	goto a
aA:
	cy = m.G5
	cz = m.Env.PyDict_SetItem(m, f, bk, cy)
	a = m.M
	if 0 <= cz {
		goto aB
	}
	d = c
	e = 155
	goto a
G:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if bm <= 1073741823 {
		goto aD
	}
	x = f
	y = c
	goto j
aC:
	cF = m.Env.PyDict_SetItem(m, f, bl, ax)
	a = m.M
	if 0 <= cF {
		goto G
	}
	d = c
	e = 160
	goto a
aD:
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	G = f
	H = c
	aj = bn
	goto W
ax:
	bo = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	bp = 152
	if bo != 0 {
		d = c
		e = bp
		goto a
	}
	bq = i
	br = c
	bs = bp
	goto y
}
func Fn987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bZ, b, ap, b0, D, aq, T, ar, U, as, b1, b2, V, at, W, au int32
	var E, b3, b4, b5, b6, b7, av, X, Y, aw, b8, ax, ay, Z, o, p int32
	var b9, ca, cb, cc, az, cd, aA, e, aa, ce, aB, cf, cg, f, aC, ch int32
	var aD, ci, aE, cj, ck, h, F, cl, aF, cm, aG, cn, co, d, cp, aH int32
	var cq, aI, cr, cs, g, aJ, ct, ab, cu, y, aK, aL, cv, cw, cx, aM int32
	var i, cy, aN, cz, aO, cA, cB, k, G, aP, cC, cD, ac, ad, aQ, aR int32
	var aS, aT, q, aU, l, aV, cE, n, aW, c, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, ae, a5, a6, a7, cF, cG, cH, cI, cJ, cK, cL, cM, H, a8 int32
	var a9, af, cN, I, ba, bb, bc, j, cO, cP, ag, ah, bd, be, bf, bg int32
	var r, z, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, J, K, L, N, ai, aj, ak, al, am, by, s, t, u int32
	var v, an, w, x, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, ao, bP, A, O, bQ, bR, P, bS, bT, B, Q, cQ int32
	var cR, cS, R, bU, bV, S, bW, bX, bY, C int32
	var cT int64
	_, _ = b5, cS
	bZ = m.G0
	b = bZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ap = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	cT = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	if l3 == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto s
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto t
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 8468
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27185
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, E+122245, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	bY = m.G1
	Fn874(m, bY+7885, 275, bY+1234)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bV
	if bV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 8468
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27185
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, Q+122245, b+32)
	a = m.M
	goto c
P:
	B = o + 2
	goto a
Q:
	B = o + 3
	goto a
f:
	cd = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[42])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aB == 0 {
		goto R
	}
	cf = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, aa, aA)
	a = m.M
	f = cf
S:
	aC = 276
	if f == 0 {
		ao = aC
		goto u
	}
	ch = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[43])))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aE == 0 {
		goto T
	}
	cj = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	h = cj
U:
	F = 0
	if h != 0 {
		goto V
	}
	bw = 277
W:
	bx = 0
	J = F
	K = bx
	L = bw
	N = bx
h:
	ai = J
	aj = K
	ak = L
	al = N
	am = 0
v:
	by = 0
	s = by
	t = ai
	u = by
	v = aj
	an = ak
	w = al
	x = am
w:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if h == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if x == 0 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	ao = an
u:
	bP = m.G1
	Fn874(m, bP+7885, ao, bP+1234)
	a = m.M
	A = 0
X:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		C = A
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		C = A
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		C = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	C = A
	goto e
y:
	av = (2 - l2) & 3
	if av == 0 {
		Z = l2
		goto Y
	}
	X = l2
	Y = b + 56 + l2<<2
	aw = av
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b8 == 0 {
		B = X
		goto a
	}
	ax = X + 1
	ay = aw + -1
	if ay != 0 {
		X = ax
		Y = Y + 4
		aw = ay
		goto Z
	}
	Z = ax
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = Z
	p = b + 56 + Z<<2
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b9 == 0 {
		B = o
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ca != 0 {
		goto ab
	}
	B = o + 1
	goto a
M:
	b6 = m.G1
	b7 = Fn959(m, l3, aq, b+64, b+56, l2, D, b6+8468)
	a = m.M
	if b7 < 0 {
		goto c
	}
	goto y
s:
	if l2 != 2 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	b1 = m.G1
	b2 = Fn959(m, l3, aq, b+64, b+56, l2, D, b1+8468)
	a = m.M
	if b2 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
N:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto t
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cb == 0 {
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cc == 0 {
		goto Q
	}
	az = o + 4
	if az != 2 {
		o = az
		p = p + 16
		goto aa
	}
	goto f
R:
	cg = m.Env.PyObject_GetAttr(m, aa, aA)
	a = m.M
	f = cg
	goto S
T:
	ck = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	h = ck
	goto U
V:
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[44])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aG == 0 {
		goto ag
	}
	cn = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, e, aF)
	a = m.M
	d = cn
ah:
	if d != 0 {
		goto ai
	}
	bw = 278
	goto W
ag:
	co = m.Env.PyObject_GetAttr(m, e, aF)
	a = m.M
	d = co
	goto ah
ai:
	cp = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[45])))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aI == 0 {
		goto aj
	}
	cr = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, e, aH)
	a = m.M
	g = cr
ak:
	if g != 0 {
		goto al
	}
	J = F
	K = d
	L = 279
	N = 0
	goto h
aj:
	cs = m.Env.PyObject_GetAttr(m, e, aH)
	a = m.M
	g = cs
	goto ak
al:
	aJ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[32])))
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[46])))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ab, cu)
	a = m.M
	if y == 0 {
		goto am
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		i = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	i = y
z:
	cy = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[47])))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aO == 0 {
		goto an
	}
	cA = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	k = cA
ao:
	G = 280
	if k != 0 {
		goto ap
	}
	aP = 0
	s = i
	t = F
	u = aP
	v = d
	an = G
	w = g
	x = aP
	goto w
A:
	J = F
	K = d
	L = 280
	N = g
	goto h
am:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto aq
	}
	cv = m.G13
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aL, cw)
	a = m.M
	if cx == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aM = Fn877(m, ab)
	a = m.M
	if aM == 0 {
		goto A
	}
	i = aM
	goto z
an:
	cB = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	k = cB
	goto ao
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = m.G27
	if cC == cD {
		goto ar
	}
	q = i
	aU = b + 68
	l = 0
	aV = -2147483648
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	cE = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[48])))
	if n == 0 {
		a5 = q
		a6 = k
		a7 = l
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
au:
	c = m.Env.PyObject_Vectorcall(m, q, aU, aV, n)
	a = m.M
	if l == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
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
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	if c != 0 {
		goto av
	}
	ae = 0
	a5 = ae
	a6 = ae
	a7 = ae
at:
	s = a5
	t = 0
	u = a6
	v = d
	an = G
	w = g
	x = a7
	goto w
ar:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	q = ac
	aU = b + 64
	l = ad
	aV = 1
	goto as
av:
	cF = m.G5
	if c == cF {
		cG = m.G1
		cH = m.G10
		cI = *(*int32)(unsafe.Add(a, uint32(cH)))
		m.Env.PyErr_SetString(m, cI, cG+61584)
		a = m.M
		cJ = m.G5
		ai = cJ
		aj = d
		ak = G
		al = g
		am = 0
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = m.G9
	if cK != cL {
		goto ay
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if cM != 1 {
		goto az
	}
	j = c
b:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G27
	if cO == cP {
		goto aA
	}
	r = 0
	z = f
	bh = b + 64 | 4
	bi = -2147483645
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bj = m.Env.PyObject_VectorcallDict(m, z, bh, bi, j)
	a = m.M
	if r == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if bj != 0 {
		A = bj
		goto X
	}
	ao = aC
	goto u
K:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = bc
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	cN = m.G9
	I = Fn864(m, cN, b+68, -2147483647, af)
	a = m.M
	if I != 0 {
		goto aC
	}
	ai = c
	aj = d
	ak = 276
	al = g
	am = af
	goto v
az:
	H = m.Env.PyDict_Copy(m, c)
	a = m.M
	if H == 0 {
		J = c
		K = d
		L = G
		N = g
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		j = H
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 == 0 {
		bc = H
		goto K
	}
	j = H
	goto b
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		j = I
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		j = I
		goto b
	}
	bc = I
	goto K
aA:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd + 1
aD:
	be = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = be + 1
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	r = ah
	z = ag
	bh = b + 64
	bi = 4
	goto aB
}
func Fn992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bZ, b, ap, b0, D, aq, T, ar, U, as, b1, b2, V, at, W, au int32
	var E, b3, b4, b5, b6, b7, av, X, Y, aw, b8, ax, ay, Z, o, p int32
	var b9, ca, cb, cc, az, cd, aA, e, aa, ce, aB, cf, cg, f, aC, ch int32
	var aD, ci, aE, cj, ck, h, F, cl, aF, cm, aG, cn, co, d, cp, aH int32
	var cq, aI, cr, cs, g, aJ, ct, ab, cu, y, aK, aL, cv, cw, cx, aM int32
	var i, cy, aN, cz, aO, cA, cB, k, G, aP, cC, cD, ac, ad, aQ, aR int32
	var aS, aT, q, aU, l, aV, cE, n, aW, c, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, ae, a5, a6, a7, cF, cG, cH, cI, cJ, cK, cL, cM, H, a8 int32
	var a9, af, cN, I, ba, bb, bc, j, cO, cP, ag, ah, bd, be, bf, bg int32
	var r, z, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, J, K, L, N, ai, aj, ak, al, am, by, s, t, u int32
	var v, an, w, x, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, ao, bP, A, O, bQ, bR, P, bS, bT, B, Q, cQ int32
	var cR, cS, R, bU, bV, S, bW, bX, bY, C int32
	var cT int64
	_, _ = b5, cS
	bZ = m.G0
	b = bZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ap = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	cT = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	if l3 == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto s
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto t
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 8468
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27185
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, E+122245, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	bY = m.G1
	Fn874(m, bY+7966, 338, bY+1234)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bV
	if bV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 8468
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27185
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, Q+122245, b+32)
	a = m.M
	goto c
P:
	B = o + 2
	goto a
Q:
	B = o + 3
	goto a
f:
	cd = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[49])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aB == 0 {
		goto R
	}
	cf = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, aa, aA)
	a = m.M
	f = cf
S:
	aC = 339
	if f == 0 {
		ao = aC
		goto u
	}
	ch = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[43])))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aE == 0 {
		goto T
	}
	cj = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	h = cj
U:
	F = 0
	if h != 0 {
		goto V
	}
	bw = 340
W:
	bx = 0
	J = F
	K = bx
	L = bw
	N = bx
h:
	ai = J
	aj = K
	ak = L
	al = N
	am = 0
v:
	by = 0
	s = by
	t = ai
	u = by
	v = aj
	an = ak
	w = al
	x = am
w:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if h == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if x == 0 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	ao = an
u:
	bP = m.G1
	Fn874(m, bP+7966, ao, bP+1234)
	a = m.M
	A = 0
X:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		C = A
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		C = A
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		C = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	C = A
	goto e
y:
	av = (2 - l2) & 3
	if av == 0 {
		Z = l2
		goto Y
	}
	X = l2
	Y = b + 56 + l2<<2
	aw = av
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b8 == 0 {
		B = X
		goto a
	}
	ax = X + 1
	ay = aw + -1
	if ay != 0 {
		X = ax
		Y = Y + 4
		aw = ay
		goto Z
	}
	Z = ax
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = Z
	p = b + 56 + Z<<2
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b9 == 0 {
		B = o
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ca != 0 {
		goto ab
	}
	B = o + 1
	goto a
M:
	b6 = m.G1
	b7 = Fn959(m, l3, aq, b+64, b+56, l2, D, b6+8468)
	a = m.M
	if b7 < 0 {
		goto c
	}
	goto y
s:
	if l2 != 2 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	b1 = m.G1
	b2 = Fn959(m, l3, aq, b+64, b+56, l2, D, b1+8468)
	a = m.M
	if b2 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
N:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto t
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cb == 0 {
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cc == 0 {
		goto Q
	}
	az = o + 4
	if az != 2 {
		o = az
		p = p + 16
		goto aa
	}
	goto f
R:
	cg = m.Env.PyObject_GetAttr(m, aa, aA)
	a = m.M
	f = cg
	goto S
T:
	ck = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	h = ck
	goto U
V:
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[44])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aG == 0 {
		goto ag
	}
	cn = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, e, aF)
	a = m.M
	d = cn
ah:
	if d != 0 {
		goto ai
	}
	bw = 341
	goto W
ag:
	co = m.Env.PyObject_GetAttr(m, e, aF)
	a = m.M
	d = co
	goto ah
ai:
	cp = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[45])))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aI == 0 {
		goto aj
	}
	cr = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, e, aH)
	a = m.M
	g = cr
ak:
	if g != 0 {
		goto al
	}
	J = F
	K = d
	L = 342
	N = 0
	goto h
aj:
	cs = m.Env.PyObject_GetAttr(m, e, aH)
	a = m.M
	g = cs
	goto ak
al:
	aJ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[32])))
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[46])))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ab, cu)
	a = m.M
	if y == 0 {
		goto am
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		i = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	i = y
z:
	cy = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[47])))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aO == 0 {
		goto an
	}
	cA = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	k = cA
ao:
	G = 343
	if k != 0 {
		goto ap
	}
	aP = 0
	s = i
	t = F
	u = aP
	v = d
	an = G
	w = g
	x = aP
	goto w
A:
	J = F
	K = d
	L = 343
	N = g
	goto h
am:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto aq
	}
	cv = m.G13
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aL, cw)
	a = m.M
	if cx == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aM = Fn877(m, ab)
	a = m.M
	if aM == 0 {
		goto A
	}
	i = aM
	goto z
an:
	cB = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	k = cB
	goto ao
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = m.G27
	if cC == cD {
		goto ar
	}
	q = i
	aU = b + 68
	l = 0
	aV = -2147483648
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	cE = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[48])))
	if n == 0 {
		a5 = q
		a6 = k
		a7 = l
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
au:
	c = m.Env.PyObject_Vectorcall(m, q, aU, aV, n)
	a = m.M
	if l == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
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
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	if c != 0 {
		goto av
	}
	ae = 0
	a5 = ae
	a6 = ae
	a7 = ae
at:
	s = a5
	t = 0
	u = a6
	v = d
	an = G
	w = g
	x = a7
	goto w
ar:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	q = ac
	aU = b + 64
	l = ad
	aV = 1
	goto as
av:
	cF = m.G5
	if c == cF {
		cG = m.G1
		cH = m.G10
		cI = *(*int32)(unsafe.Add(a, uint32(cH)))
		m.Env.PyErr_SetString(m, cI, cG+61584)
		a = m.M
		cJ = m.G5
		ai = cJ
		aj = d
		ak = G
		al = g
		am = 0
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = m.G9
	if cK != cL {
		goto ay
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if cM != 1 {
		goto az
	}
	j = c
b:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G27
	if cO == cP {
		goto aA
	}
	r = 0
	z = f
	bh = b + 64 | 4
	bi = -2147483645
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bj = m.Env.PyObject_VectorcallDict(m, z, bh, bi, j)
	a = m.M
	if r == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if bj != 0 {
		A = bj
		goto X
	}
	ao = aC
	goto u
K:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = bc
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	cN = m.G9
	I = Fn864(m, cN, b+68, -2147483647, af)
	a = m.M
	if I != 0 {
		goto aC
	}
	ai = c
	aj = d
	ak = 339
	al = g
	am = af
	goto v
az:
	H = m.Env.PyDict_Copy(m, c)
	a = m.M
	if H == 0 {
		J = c
		K = d
		L = G
		N = g
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		j = H
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 == 0 {
		bc = H
		goto K
	}
	j = H
	goto b
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		j = I
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		j = I
		goto b
	}
	bc = I
	goto K
aA:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd + 1
aD:
	be = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = be + 1
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	r = ah
	z = ag
	bh = b + 64
	bi = 4
	goto aB
}
func Fn1010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bZ, b, ap, b0, D, aq, T, ar, U, as, b1, b2, V, at, W, au int32
	var E, b3, b4, b5, b6, b7, av, X, Y, aw, b8, ax, ay, Z, o, p int32
	var b9, ca, cb, cc, az, cd, aA, e, aa, ce, aB, cf, cg, f, aC, ch int32
	var aD, ci, aE, cj, ck, h, F, cl, aF, cm, aG, cn, co, d, cp, aH int32
	var cq, aI, cr, cs, g, aJ, ct, ab, cu, y, aK, aL, cv, cw, cx, aM int32
	var i, cy, aN, cz, aO, cA, cB, k, G, aP, cC, cD, ac, ad, aQ, aR int32
	var aS, aT, q, aU, l, aV, cE, n, aW, c, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, ae, a5, a6, a7, cF, cG, cH, cI, cJ, cK, cL, cM, H, a8 int32
	var a9, af, cN, I, ba, bb, bc, j, cO, cP, ag, ah, bd, be, bf, bg int32
	var r, z, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, J, K, L, N, ai, aj, ak, al, am, by, s, t, u int32
	var v, an, w, x, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, ao, bP, A, O, bQ, bR, P, bS, bT, B, Q, cQ int32
	var cR, cS, R, bU, bV, S, bW, bX, bY, C int32
	var cT int64
	_, _ = b5, cS
	bZ = m.G0
	b = bZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ap = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	cT = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	if l3 == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto s
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto t
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 8468
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27185
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, E+122245, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	bY = m.G1
	Fn874(m, bY+8324, 616, bY+1234)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bV
	if bV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 8468
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27185
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, Q+122245, b+32)
	a = m.M
	goto c
P:
	B = o + 2
	goto a
Q:
	B = o + 3
	goto a
f:
	cd = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[50])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aB == 0 {
		goto R
	}
	cf = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, aa, aA)
	a = m.M
	f = cf
S:
	aC = 617
	if f == 0 {
		ao = aC
		goto u
	}
	ch = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[43])))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aE == 0 {
		goto T
	}
	cj = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	h = cj
U:
	F = 0
	if h != 0 {
		goto V
	}
	bw = 618
W:
	bx = 0
	J = F
	K = bx
	L = bw
	N = bx
h:
	ai = J
	aj = K
	ak = L
	al = N
	am = 0
v:
	by = 0
	s = by
	t = ai
	u = by
	v = aj
	an = ak
	w = al
	x = am
w:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if h == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if x == 0 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	ao = an
u:
	bP = m.G1
	Fn874(m, bP+8324, ao, bP+1234)
	a = m.M
	A = 0
X:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		C = A
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		C = A
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		C = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	C = A
	goto e
y:
	av = (2 - l2) & 3
	if av == 0 {
		Z = l2
		goto Y
	}
	X = l2
	Y = b + 56 + l2<<2
	aw = av
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b8 == 0 {
		B = X
		goto a
	}
	ax = X + 1
	ay = aw + -1
	if ay != 0 {
		X = ax
		Y = Y + 4
		aw = ay
		goto Z
	}
	Z = ax
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = Z
	p = b + 56 + Z<<2
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b9 == 0 {
		B = o
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ca != 0 {
		goto ab
	}
	B = o + 1
	goto a
M:
	b6 = m.G1
	b7 = Fn959(m, l3, aq, b+64, b+56, l2, D, b6+8468)
	a = m.M
	if b7 < 0 {
		goto c
	}
	goto y
s:
	if l2 != 2 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	b1 = m.G1
	b2 = Fn959(m, l3, aq, b+64, b+56, l2, D, b1+8468)
	a = m.M
	if b2 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
N:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto t
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cb == 0 {
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cc == 0 {
		goto Q
	}
	az = o + 4
	if az != 2 {
		o = az
		p = p + 16
		goto aa
	}
	goto f
R:
	cg = m.Env.PyObject_GetAttr(m, aa, aA)
	a = m.M
	f = cg
	goto S
T:
	ck = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	h = ck
	goto U
V:
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[44])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aG == 0 {
		goto ag
	}
	cn = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, e, aF)
	a = m.M
	d = cn
ah:
	if d != 0 {
		goto ai
	}
	bw = 619
	goto W
ag:
	co = m.Env.PyObject_GetAttr(m, e, aF)
	a = m.M
	d = co
	goto ah
ai:
	cp = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[45])))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aI == 0 {
		goto aj
	}
	cr = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, e, aH)
	a = m.M
	g = cr
ak:
	if g != 0 {
		goto al
	}
	J = F
	K = d
	L = 620
	N = 0
	goto h
aj:
	cs = m.Env.PyObject_GetAttr(m, e, aH)
	a = m.M
	g = cs
	goto ak
al:
	aJ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[32])))
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[46])))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ab, cu)
	a = m.M
	if y == 0 {
		goto am
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		i = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	i = y
z:
	cy = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[47])))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aO == 0 {
		goto an
	}
	cA = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	k = cA
ao:
	G = 621
	if k != 0 {
		goto ap
	}
	aP = 0
	s = i
	t = F
	u = aP
	v = d
	an = G
	w = g
	x = aP
	goto w
A:
	J = F
	K = d
	L = 621
	N = g
	goto h
am:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto aq
	}
	cv = m.G13
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aL, cw)
	a = m.M
	if cx == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aM = Fn877(m, ab)
	a = m.M
	if aM == 0 {
		goto A
	}
	i = aM
	goto z
an:
	cB = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	k = cB
	goto ao
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = m.G27
	if cC == cD {
		goto ar
	}
	q = i
	aU = b + 68
	l = 0
	aV = -2147483648
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	cE = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[48])))
	if n == 0 {
		a5 = q
		a6 = k
		a7 = l
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
au:
	c = m.Env.PyObject_Vectorcall(m, q, aU, aV, n)
	a = m.M
	if l == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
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
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	if c != 0 {
		goto av
	}
	ae = 0
	a5 = ae
	a6 = ae
	a7 = ae
at:
	s = a5
	t = 0
	u = a6
	v = d
	an = G
	w = g
	x = a7
	goto w
ar:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	q = ac
	aU = b + 64
	l = ad
	aV = 1
	goto as
av:
	cF = m.G5
	if c == cF {
		cG = m.G1
		cH = m.G10
		cI = *(*int32)(unsafe.Add(a, uint32(cH)))
		m.Env.PyErr_SetString(m, cI, cG+61584)
		a = m.M
		cJ = m.G5
		ai = cJ
		aj = d
		ak = G
		al = g
		am = 0
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = m.G9
	if cK != cL {
		goto ay
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if cM != 1 {
		goto az
	}
	j = c
b:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G27
	if cO == cP {
		goto aA
	}
	r = 0
	z = f
	bh = b + 64 | 4
	bi = -2147483645
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bj = m.Env.PyObject_VectorcallDict(m, z, bh, bi, j)
	a = m.M
	if r == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if bj != 0 {
		A = bj
		goto X
	}
	ao = aC
	goto u
K:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = bc
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	cN = m.G9
	I = Fn864(m, cN, b+68, -2147483647, af)
	a = m.M
	if I != 0 {
		goto aC
	}
	ai = c
	aj = d
	ak = 617
	al = g
	am = af
	goto v
az:
	H = m.Env.PyDict_Copy(m, c)
	a = m.M
	if H == 0 {
		J = c
		K = d
		L = G
		N = g
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		j = H
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 == 0 {
		bc = H
		goto K
	}
	j = H
	goto b
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		j = I
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		j = I
		goto b
	}
	bc = I
	goto K
aA:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd + 1
aD:
	be = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = be + 1
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	r = ah
	z = ag
	bh = b + 64
	bi = 4
	goto aB
}
func Fn1327(m *base.Module) int32 {
	a := m.M
	var ak, b, E, c, o, al, am, an, ao, ap, aq, ar, as, F, d, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var G, H, B, aK, aL, aM, aN, I, h, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, J, s, aY, aZ, a0, a1, a2, a3, K, t, a4, a5, a6 int32
	var a7, a8, L, u, a9, ba, bb, bc, bd, N, q, be, bf, bg, bh, bi int32
	var bj, bk, O, v, bl, bm, bn, bo, bp, P, w, bq, br, bs, bt, bu int32
	var Q, i, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, R, j, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, S, k, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, T, g, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, U, f, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, V, l, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, W, x, cD, cE, cF, cG, cH, X, r, cI, cJ, cK, cL, cM int32
	var cN, cO, Y, e, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, Z, n, c6, c7, c8, c9, da, db, dc, dd, de int32
	var aa, p, df, dg, ab, dh, di, dj, dk, dl, ac, y, dm, dn, do, dp int32
	var dq, ad, z, dr, ds, dt, du, dv, ae, af, ag, C, ah, D, ai, aj int32
	var A int32
	ak = m.G0
	b = ak - 160
	m.G0 = b
	E = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		A = E
		goto b
	}
	o = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	an = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	as = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	F = Fn1352(m, b+92, b+96, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	G = Fn1352(m, b+88, b+96, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = G
	if G == 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	B = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[56])))
	aM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[75])))
	aN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[76])))
	I = Fn1352(m, b+84, b+96, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[77]))) = I
	if I == H {
		goto a
	}
	h = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	J = Fn1352(m, b+80, b+96, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83]))) = J
	if J == 0 {
		goto a
	}
	s = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56])))
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86])))
	K = Fn1352(m, b+76, b+96, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87]))) = K
	if K == 0 {
		goto a
	}
	t = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[56])))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[61])))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[89])))
	L = Fn1352(m, b+72, b+96, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[90]))) = L
	if L == 0 {
		goto a
	}
	u = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[56])))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[63])))
	bd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92])))
	N = Fn1352(m, b+68, b+96, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[93]))) = N
	if N == 0 {
		goto a
	}
	q = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[56])))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85])))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[95])))
	O = Fn1352(m, b+64, b+96, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[96]))) = O
	if O == 0 {
		goto a
	}
	v = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[56])))
	bo = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[63])))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[98])))
	P = Fn1352(m, b+60, b+96, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[99]))) = P
	if P == 0 {
		goto a
	}
	w = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[56])))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[101])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	Q = Fn1352(m, b+56, b+96, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[103]))) = Q
	if Q == 0 {
		goto a
	}
	i = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	R = Fn1352(m, b+52, b+96, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110]))) = R
	if R == 0 {
		goto a
	}
	j = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	S = Fn1352(m, b+48, b+96, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113]))) = S
	if S == 0 {
		goto a
	}
	k = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	T = Fn1352(m, b+44, b+96, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116]))) = T
	if T == 0 {
		goto a
	}
	g = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	U = Fn1352(m, b+40, b+96, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120]))) = U
	if U == 0 {
		goto a
	}
	f = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	V = Fn1352(m, b+36, b+96, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123]))) = V
	if V == 0 {
		goto a
	}
	l = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	cB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	cC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	W = Fn1352(m, b+32, b+96, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126]))) = W
	if W == 0 {
		goto a
	}
	x = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[128])))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[129])))
	X = Fn1352(m, b+28, b+96, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[130]))) = X
	if X == 0 {
		goto a
	}
	r = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	cN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118])))
	cO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[132])))
	Y = Fn1352(m, b+24, b+96, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[133]))) = Y
	if Y == 0 {
		goto a
	}
	e = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	Z = Fn1352(m, b+20, b+96, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138]))) = Z
	if Z == 0 {
		goto a
	}
	n = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = da
	db = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	de = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141])))
	aa = Fn1352(m, b+16, b+96, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142]))) = aa
	if aa == 0 {
		goto a
	}
	p = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dg
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	dh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	dk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	dl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147])))
	ac = Fn1352(m, b+12, b+96, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148]))) = ac
	if ac == 0 {
		goto a
	}
	y = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[56])))
	dp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[150])))
	dq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[151])))
	ad = Fn1352(m, b+8, b+96, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[152]))) = ad
	if ad == 0 {
		goto a
	}
	z = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[56])))
	du = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	dv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[155])))
	ae = Fn1352(m, b+4, b+96, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[156]))) = ae
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		A = 0
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	C = 0
	if ag == C {
		aj = C
		goto c
	}
	A = C
b:
	m.G0 = b + 160
	return A
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = aj
	goto b
a:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		A = E
		goto b
	}
	D = -1
	ai = ah + D
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		A = D
		goto b
	}
	aj = D
	goto c
}
func Fn3493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, ax, b4, R, ay, ad, az, ae, aA, b5, b6, af, aB, ag, aC int32
	var S, b7, b8, b9, ca, cb, aD, ah, ai, aE, cc, aF, aG, aj, u, v int32
	var cd, ce, cf, cg, aH, aI, e, g, ch, ak, ci, G, aJ, aK, cj, ck int32
	var cl, aL, k, aM, aN, aO, al, aP, cm, aQ, aR, am, T, aS, h, aT int32
	var aU, H, aV, cn, co, aW, an, aX, aY, aZ, U, a0, j, c, a1, d int32
	var a2, i, cp, cq, a3, cr, V, ao, a4, a5, a6, a7, a8, I, a9, ba int32
	var ap, aq, ar, cs, ct, as, bb, cu, cv, cw, cx, at, bc, cy, cz, au int32
	var n, bd, be, l, bf, bg, bh, cA, bi, bj, W, av, bk, f, bl, bm int32
	var J, bn, bo, bp, cB, cC, w, bq, br, aw, bs, bt, bu, bv, bw, X int32
	var bx, by, bz, bA, bB, bC, x, o, p, q, r, s, t, bD, bE, bF int32
	var bG, bH, bI, y, z, A, B, bJ, bK, bL, bM, C, D, E, F, bN int32
	var K, L, N, O, bO, bP, bQ, bR, bS, bT, Y, bU, bV, Z, bW, bX int32
	var P, aa, cD, cE, cF, ab, bY, bZ, ac, b0, b1, b2, Q int32
	var cG int64
	_, _ = b9, cF
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ax = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b4
	cG = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	if l3 == 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto e
	}
	if R == 0 {
		goto v
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto w
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 71269
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 27185
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, S+122245, b)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	b2 = m.G1
	Fn3370(m, b2+71252, 310, b2+3301)
	a = m.M
	Q = 0
g:
	m.G0 = b + 80
	return Q
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bY {
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bZ
	if bZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 71269
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27185
	cD = m.G10
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, aa+122245, b+32)
	a = m.M
	goto e
Q:
	P = u + 2
	goto b
R:
	P = u + 3
	goto b
h:
	aI = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ch = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[159])))
	ak = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[160])))
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ak, ci)
	a = m.M
	if G == 0 {
		goto S
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aJ {
		k = G
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ + 1
	k = G
x:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + 1
T:
	aN = 0
	aO = Fn3494(m, k, e)
	a = m.M
	if aN <= aO {
		goto U
	}
	al = 0
	x = k
	o = aN
	p = al
	q = al
	r = e
	s = 311
	t = al
j:
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto y
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if r == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if p == 0 {
		y = o
		z = q
		A = s
		B = t
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		y = o
		z = q
		A = s
		B = t
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		y = o
		z = q
		A = s
		B = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	y = o
	z = q
	A = s
	B = t
c:
	C = y
	D = z
	E = A
	F = B
d:
	bN = m.G1
	Fn3370(m, bN+71252, E, bN+3301)
	a = m.M
	K = C
	L = 0
	N = D
	O = F
V:
	if K == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	if N == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	if O == 0 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		goto n
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bT
	if bT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		Q = L
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		Q = L
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		Q = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	Q = L
	goto g
z:
	aD = (2 - l2) & 3
	if aD == 0 {
		aj = l2
		goto W
	}
	ah = l2
	ai = b + 72 + l2<<2
	aE = aD
X:
	cc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cc == 0 {
		P = ah
		goto b
	}
	aF = ah + 1
	aG = aE + -1
	if aG != 0 {
		ah = aF
		ai = ai + 4
		aE = aG
		goto X
	}
	aj = aF
W:
	if uint32(l2+1) < 3 {
		goto h
	}
	u = aj
	v = b + 72 + aj<<2
Y:
	cd = *(*int32)(unsafe.Add(a, uint32(v)))
	if cd == 0 {
		P = u
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if ce != 0 {
		goto Z
	}
	P = u + 1
	goto b
N:
	ca = m.G1
	cb = Fn3462(m, l3, ay, b+56, b+72, l2, R, ca+71269)
	a = m.M
	if cb < 0 {
		goto e
	}
	goto z
v:
	if l2 != 2 {
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aB + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aC + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	goto h
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	b5 = m.G1
	b6 = Fn3462(m, l3, ay, b+56, b+72, l2, R, b5+71269)
	a = m.M
	if b6 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto z
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = az + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	goto w
Z:
	cf = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cf == 0 {
		goto Q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cg == 0 {
		goto R
	}
	aH = u + 4
	if aH != 2 {
		u = aH
		v = v + 16
		goto Y
	}
	goto h
A:
	C = bK
	D = bL
	E = bM
	F = 0
	goto d
B:
	bJ = 0
	bK = bJ
	bL = bJ
	bM = 311
	goto A
S:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto ae
	}
	cj = m.G13
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aK, ck)
	a = m.M
	if cl == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aL = Fn3383(m, ak)
	a = m.M
	if aL == 0 {
		goto B
	}
	k = aL
	goto x
U:
	if aO == 0 {
		goto af
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aP + 1
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	am = cm
	T = k
ah:
	if 1073741823 < am {
		h = T
		goto p
	}
	aS = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		h = T
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = T
p:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	if H == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aV + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aW = 0
	an = m.Env.PyObject_VectorcallMethod(m, co, b+56, int32(-2147483646), aW)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if an != 0 {
		goto aj
	}
	bK = h
	bL = aW
	bM = 312
	goto A
af:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		h = e
		goto p
	}
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	am = aR
	T = e
	goto ah
aj:
	aZ = 0
	U = 313
	a0 = Fn3494(m, h, e)
	a = m.M
	if !(aZ <= a0) {
		C = h
		D = an
		E = U
		F = aZ
		goto d
	}
	j = 0
	c = h
	a1 = a0
	d = an
ak:
	if a1 == 0 {
		goto E
	}
	a2 = m.Env.PyObject_Size(m, d)
	a = m.M
	if a2 == -1 {
		y = c
		z = d
		A = U
		B = j
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, a2)
	a = m.M
	if i == 0 {
		y = c
		z = d
		A = U
		B = j
		goto c
	}
	cp = m.G5
	if i != cp {
		goto al
	}
	cq = m.G5
	if c != cq {
		goto F
	}
	n = 1
a:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	if n == 0 {
		goto E
	}
	l = Fn3496(m, e, c)
	a = m.M
	if l != 0 {
		goto am
	}
	C = c
	D = d
	E = 314
	F = j
	goto d
E:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + 1
an:
	K = c
	L = d
	N = d
	O = j
	goto V
ao:
	C = bA
	D = aw
	E = bB
	F = f
	goto d
r:
	n = base.B2i32(au == 0)
	goto a
ap:
	cy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = cy - cz
	goto r
H:
	bc = 0
	if bc <= at {
		n = at
		goto a
	}
	x = i
	o = c
	p = bc
	q = d
	r = 0
	s = 313
	t = j
	goto j
F:
	cw = m.Env.PyObject_RichCompare(m, i, c, int32(2))
	a = m.M
	cx = Fn3472(m, cw)
	a = m.M
	at = cx
	goto H
al:
	if i == c {
		n = 1
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = m.G24
	if a3 != cr {
		goto aq
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V != ao {
		goto ar
	}
	I = int32(uint32(V) >> 3)
as:
	if I == 0 {
		n = 1
		goto a
	}
	if I == 1 {
		goto ap
	}
	a9 = I << 2
	ba = 8
	ap = I
	aq = i + a9 + ba
	ar = c + a9 + ba
at:
	cs = *(*int32)(unsafe.Add(a, uint32(aq)))
	ct = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = cs - ct
	if uint32(ap) < 2 {
		au = as
		goto r
	}
	bb = -4
	if as == 0 {
		ap = ap + -1
		aq = aq + bb
		ar = ar + bb
		goto at
	}
	au = as
	goto r
aq:
	cu = m.G25
	if a3 != cu {
		goto F
	}
	cv = Fn3495(m, i, c)
	a = m.M
	at = cv
	goto H
ar:
	a4 = 3
	a5 = V & a4
	if a5 != ao&a4 {
		n = 0
		goto a
	}
	a6 = 0
	a7 = 3
	a8 = int32(uint32(V) >> (uint(a7) % 32))
	if base.B2i32(a8-int32(uint32(ao)>>(uint(a7)%32)) != a6)&base.B2i32(a5 != 1) != 0 {
		n = a6
		goto a
	}
	I = a8
	goto as
am:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
au:
	bg = Fn3494(m, l, c)
	a = m.M
	if !(0 <= bg) {
		x = l
		o = c
		p = c
		q = d
		r = 0
		s = 314
		t = j
		goto j
	}
	if bg == 0 {
		goto av
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bh + 1
aw:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	W = l
	av = cA
ax:
	if 1073741823 < av {
		f = W
		goto s
	}
	bk = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		f = W
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = W
s:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	if J == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if j == 0 {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto u
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bp + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	w = m.Env.PyObject_VectorcallMethod(m, cC, b+56, int32(-2147483646), int32(0))
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if w != 0 {
		goto az
	}
	C = c
	D = d
	E = 315
	F = f
	goto d
av:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		f = c
		goto s
	}
	bj = bi + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	W = c
	av = bj
	goto ax
az:
	aw = Fn3481(m, d, w, 1)
	a = m.M
	if aw == 0 {
		bs = 0
		x = w
		o = c
		p = bs
		q = d
		r = bs
		s = 315
		t = f
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto L
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	X = Fn3481(m, c, f, 1)
	a = m.M
	if X != 0 {
		goto aA
	}
	bA = c
	bB = 316
aB:
	goto ao
aA:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto M
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bz = Fn3494(m, X, e)
	a = m.M
	if 0 <= bz {
		j = f
		c = X
		a1 = bz
		d = aw
		goto ak
	}
	bA = X
	bB = U
	goto aB
}
func Fn3555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, ai, bY, G, aj, W, ak, X, al, bZ, b0, Y, am, Z, an int32
	var H, b1, b2, b3, b4, b5, ao, aa, ab, ap, b6, aq, ar, ac, k, l int32
	var b7, b8, b9, ca, as, cb, at, au, c, cc, av, cd, ce, d, aw, cf int32
	var cg, ch, ci, ax, ay, az, aA, I, aB, cj, ad, ck, t, aC, aD, cl int32
	var cm, cn, aE, g, aF, co, ae, cp, u, aG, aH, cq, cr, cs, aI, e int32
	var ct, cu, af, ag, aJ, aK, aL, aM, aN, v, n, aO, cv, cw, o, aP int32
	var aQ, aR, aS, aT, aU, w, aV, aW, aX, aY, cx, cy, J, aZ, a0, a1 int32
	var a2, a3, a4, a5, cz, ah, cA, x, a6, a7, cB, cC, cD, a8, h, a9 int32
	var i, cE, ba, cF, cG, cH, cI, p, bb, bc, bd, q, be, bf, bg, bh int32
	var bi, cJ, cK, y, bj, bk, cL, cM, K, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, z, j, A, B, r int32
	var bD, bE, bF, bG, L, N, O, bH, bI, C, D, P, Q, bJ, bK, bL int32
	var bM, f, bN, s, R, bO, bP, S, bQ, bR, E, T, cN, cO, cP, U int32
	var bS, bT, V, bU, bV, bW, F int32
	var cQ int64
	_, _, _ = b3, cH, cP
	bX = m.G0
	b = bX - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ai = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	cQ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	if l3 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto n
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto o
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 13235
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 27185
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, H+122245, b+16)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	bW = m.G1
	Fn3370(m, bW+13219, 853, bW+3301)
	a = m.M
	F = 0
f:
	m.G0 = b + 96
	return F
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bT
	if bT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T + 13235
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T + 27185
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, T+122245, b+48)
	a = m.M
	goto d
S:
	E = k + 2
	goto b
T:
	E = k + 3
	goto b
g:
	cb = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[164])))
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if av == 0 {
		goto U
	}
	cd = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	d = cd
V:
	aw = 854
	if d == 0 {
		f = aw
		goto a
	}
	cf = m.G22
	if d == cf {
		goto p
	}
	cg = m.G21
	if d == cg {
		goto p
	}
	ch = m.G5
	if d != ch {
		goto W
	}
p:
	ci = m.G22
	ay = base.B2i32(d == ci)
X:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		goto Y
	}
	if 1073741823 < I {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
Z:
	aB = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[159])))
	ad = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[165])))
	ck = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ad, ck)
	a = m.M
	if t == 0 {
		goto aa
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		g = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
	g = t
r:
	aF = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[159])))
	ae = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[166])))
	cp = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, co, ae, cp)
	a = m.M
	if u == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		e = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aG + 1
	e = u
s:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = m.G27
	if ct == cu {
		goto ac
	}
	aN = b + 84
	v = e
	n = 0
	aO = -2147483646
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	o = Fn3379(m, v, aN, aO)
	a = m.M
	if n == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	aT = 855
	if o == 0 {
		by = aT
		goto u
	}
	aU = 0
	w = Fn3481(m, g, o, aU)
	a = m.M
	if w != 0 {
		goto ae
	}
	z = o
	j = g
	A = aU
	B = aT
	r = c
j:
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bD {
		goto v
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	if bE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if j == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if z == 0 {
		C = A
		D = B
		goto l
	}
	L = z
	N = A
	O = B
af:
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		C = N
		D = O
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		C = N
		D = O
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	C = N
	D = O
l:
	if C == 0 {
		f = D
		goto a
	}
	P = C
	Q = D
ag:
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		f = Q
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bK
	if bK != 0 {
		f = Q
		goto a
	}
	bL = P
	bM = Q
ah:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	f = bM
a:
	bN = m.G1
	Fn3370(m, bN+13219, f, bN+3301)
	a = m.M
	s = 0
w:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		F = s
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bQ {
		F = s
		goto f
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bR
	if bR != 0 {
		F = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	F = s
	goto f
x:
	ao = (2 - l2) & 3
	if ao == 0 {
		ac = l2
		goto ai
	}
	aa = l2
	ab = b + 72 + l2<<2
	ap = ao
aj:
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b6 == 0 {
		E = aa
		goto b
	}
	aq = aa + 1
	ar = ap + -1
	if ar != 0 {
		aa = aq
		ab = ab + 4
		ap = ar
		goto aj
	}
	ac = aq
ai:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = ac
	l = b + 72 + ac<<2
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b7 == 0 {
		E = k
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if b8 != 0 {
		goto al
	}
	E = k + 1
	goto b
P:
	b4 = m.G1
	b5 = Fn3462(m, l3, aj, b+80, b+72, l2, G, b4+13235)
	a = m.M
	if b5 < 0 {
		goto d
	}
	goto x
n:
	if l2 != 2 {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < am {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = am + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < an {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = an + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto g
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	bZ = m.G1
	b0 = Fn3462(m, l3, aj, b+80, b+72, l2, G, bZ+13235)
	a = m.M
	if b0 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto x
Q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ak {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto o
al:
	b9 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if b9 == 0 {
		goto S
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ca == 0 {
		goto T
	}
	as = k + 4
	if as != 2 {
		k = as
		l = l + 16
		goto ak
	}
	goto g
U:
	ce = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	d = ce
	goto V
y:
	z = bA
	j = bB
	A = 0
	B = bC
	r = c
	goto j
z:
	bz = 0
	bA = bz
	bB = bz
	bC = 855
	goto y
u:
	bA = 0
	bB = g
	bC = by
	goto y
A:
	by = 855
	goto u
B:
	P = c
	Q = 857
	goto ag
aq:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		f = aw
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	bx = 854
	if bw != 0 {
		f = bx
		goto a
	}
	bL = d
	bM = bx
	goto ah
W:
	ax = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ax < 0 {
		goto aq
	}
	ay = ax
	goto X
c:
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		s = bs
		goto w
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt + 1
	s = bu
	goto w
C:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	goto c
Y:
	if 1073741823 < I {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
ar:
	a5 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[159])))
	ah = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[168])))
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ah, cA)
	a = m.M
	if x == 0 {
		goto as
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		h = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a6 + 1
	h = x
D:
	a9 = 857
	i = m.Env.PyObject_Repr(m, au)
	a = m.M
	if i != 0 {
		goto at
	}
	be = 0
au:
	z = 0
	j = be
	A = c
	B = a9
	r = h
	goto j
aa:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto av
	}
	cl = m.G13
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aD, cm)
	a = m.M
	if cn == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aE = Fn3383(m, ad)
	a = m.M
	if aE == 0 {
		goto z
	}
	g = aE
	goto r
ab:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto aw
	}
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aH, cr)
	a = m.M
	if cs == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aI = Fn3383(m, ae)
	a = m.M
	if aI == 0 {
		goto A
	}
	e = aI
	goto s
ac:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aJ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
ax:
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aK {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
ay:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto E
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	aN = b + 80
	v = af
	n = ag
	aO = 3
	goto ad
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	J = m.Env.PyObject_VectorcallMethod(m, cy, b+80, int32(-2147483646), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto H
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto I
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if J == 0 {
		f = 855
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a3 {
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a4
	if a4 == 0 {
		br = J
		goto C
	}
	goto c
as:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto az
	}
	cB = m.G13
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, a7, cC)
	a = m.M
	if cD == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	a8 = Fn3383(m, ah)
	a = m.M
	if a8 == 0 {
		goto B
	}
	h = a8
	goto D
aA:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[170])))
	y = m.Env.PyNumber_Add(m, q, cK)
	a = m.M
	if y != 0 {
		goto aB
	}
	L = q
	N = c
	O = 857
	goto af
at:
	cE = m.G5
	if i != cE {
		goto aC
	}
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba + 65843
	cF = m.G4
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, ba+122409, b)
	a = m.M
	cI = m.G5
	bb = cI
aD:
	z = bb
	j = 0
	A = c
	B = a9
	r = h
	goto j
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto L
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	q = m.Env.PyNumber_Add(m, h, p)
	a = m.M
	if q != 0 {
		goto aA
	}
	be = p
	goto au
aC:
	p = m.Env.PyUnicode_AsASCIIString(m, i)
	a = m.M
	if p != 0 {
		goto aE
	}
	bb = i
	goto aD
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	K = m.Env.PyObject_VectorcallMethod(m, cM, b+80, int32(-2147483646), int32(0))
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if K == 0 {
		f = 857
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto c
	}
	br = K
	goto C
}
func Fn3595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bJ, b, bK, R, S, ai, bL, bM, n, C, bN, bO, bP, D, aj int32
	var c, ak, E, bQ, T, o, bR, al, U, F, bS, bT, bU, am, an, ao int32
	var V, ap, bV, t, g, h, aq, ar, bW, bX, i, as, at, au, av, aw int32
	var bY, bZ, b0, b1, b2, b3, b4, e, ax, ay, az, aA, b5, b6, p, aB int32
	var W, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, b7, b8, f, aN int32
	var aO, aP, X, b9, ca, aQ, G, aR, cb, aS, cc, cd, ce, aT, H, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, cf, I, q, k, cg int32
	var a6, ch, ci, cj, ck, cl, Y, a7, a8, Z, cm, a9, aa, ba, cn, co int32
	var ab, J, cp, ac, cq, v, bb, bc, cr, cs, ct, bd, j, cu, cv, ad int32
	var ae, be, bf, bg, bh, u, w, bi, bj, cw, cx, x, bk, bl, bm, bn int32
	var K, af, bo, bp, d, bq, L, br, bs, bt, bu, y, bv, bw, l, r int32
	var N, bx, by, O, bz, bA, P, bB, bC, bD, ag, z, A, bE, bF, s int32
	var Q, bG, bH, bI, B int32
	var cy int64
	_, _, _ = bP, bU, b2
	ah = 0
	bJ = m.G0
	b = bJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	bK = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	if l3 == ah {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + 69377
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F + 122704
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, F+122245, b+16)
	a = m.M
b:
	bI = m.G1
	Fn3370(m, bI+69359, 1376, bI+3301)
	a = m.M
	B = 0
e:
	m.G0 = b + 96
	return B
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
L:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	i = m.Env.PyObject_VectorcallMethod(m, bX, b+88, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if av == 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw != 0 {
		goto N
	}
M:
	bY = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	bZ = m.G1
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, bZ+64768, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
O:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+88))
	cf = m.G58
	I = 1378
	if a5 == a4 {
		d = I
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cf)))
	if q == k {
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cg)+84))
	if a6&67108864 == 0 {
		goto P
	}
	ch = Fn3384(m, q, k)
	a = m.M
	ab = ch
z:
	if ab == 0 {
		d = I
		goto a
	}
h:
	J = m.G1
	Fn3370(m, J+69359, 1378, J+3301)
	a = m.M
	Fn3371(m, E, b+84, b+76, b+80)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[159])))
	ac = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[173])))
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ac, cq)
	a = m.M
	if v == 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		j = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bb + 1
	j = v
A:
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cv = m.G27
	if cu == cv {
		goto R
	}
	u = 0
	w = j
	bi = -2147483647
	bj = b + 92
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	x = Fn3379(m, w, bj, bi)
	a = m.M
	if u == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	K = 1380
	if x == 0 {
		d = K
		goto a
	}
	af = 0
	Fn3418(m, x, af, af, af)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		d = K
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		d = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = K
a:
	bq = *(*int32)(unsafe.Add(a, uint32(E)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = t
	if L == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	y = 0
	if h == y {
		l = y
		r = d
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		l = y
		r = d
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		l = y
		r = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = y
	r = d
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	bD = m.G1
	Fn3370(m, bD+69359, r, bD+3301)
	a = m.M
	ag = 0
	if l == ag {
		s = ag
		goto o
	}
	z = ag
	A = l
C:
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bE {
		s = z
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bF
	if bF != 0 {
		s = z
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = z
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		B = s
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		B = s
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bH
	if bH != 0 {
		B = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	B = s
	goto e
T:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ao + 1
U:
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
V:
	bV = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	t = o
	g = V
	h = bV
	goto w
W:
	if n == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
p:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+92))
	T = bQ
X:
	o = *(*int32)(unsafe.Add(a, uint32(T)))
	if o == 0 {
		goto Y
	}
	bR = m.G5
	if o != bR {
		goto T
	}
Y:
	al = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if al != 0 {
		T = al
		goto X
	}
	U = 0
	t = U
	g = U
	h = U
	goto w
u:
	if l2 != 1 {
		goto K
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	c = D
	goto p
v:
	bL = m.G1
	bM = Fn3462(m, l3, l1+l2<<2, b+88, b+72, l2, R, bL+69377)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bM < 0 {
		goto W
	}
	if l2 != 0 {
		c = n
		goto p
	}
	if n != 0 {
		c = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 69377
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 122704
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+122245, b+48)
	a = m.M
	goto b
J:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	goto v
d:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		z = aY
		A = p
		goto C
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	z = a0
	A = p
	goto C
ab:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aT = 0
	H = m.Env.PyObject_VectorcallMethod(m, ce, b+88, int32(-2147483646), aT)
	a = m.M
	if H == aT {
		l = p
		r = X
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
E:
	cc = m.Env.PyList_Append(m, c, f)
	a = m.M
	if cc < 0 {
		l = p
		r = X
		goto c
	}
	goto d
y:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	goto g
N:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[176])))
	e = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	if e == 0 {
		goto O
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto F
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
ac:
	aA = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	p = m.Env.PyObject_VectorcallMethod(m, b6, b+88, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB < 1073741824 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
q:
	if p == 0 {
		goto y
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	if g == aF {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	f = m.Env.PyObject_VectorcallMethod(m, b8, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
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
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	X = 1382
	if f == aP {
		l = p
		r = X
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G28
	if b9 != ca {
		goto ab
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ <= G {
		goto E
	}
	if G <= aQ>>1 {
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aR + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cb+G<<2))) = f
	goto d
ad:
	W = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aD = W
ah:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto q
ag:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC
	goto ah
P:
	ci = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+84))
	if -1 < cj {
		goto f
	}
	if -1 < a6 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if ck&1073741824 == 0 {
		goto f
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cl&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if Y == 0 {
		goto ai
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if a7 < 1 {
		d = I
		goto a
	}
	a8 = a7
	Z = Y + 16
aj:
	cm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cm == k {
		goto h
	}
	a9 = a8 + -1
	if a9 == 0 {
		d = I
		goto a
	}
	a8 = a9
	Z = Z + 4
	goto aj
f:
	co = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	ab = co
	goto z
ai:
	aa = q
ak:
	if aa == 0 {
		goto al
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if ba != k {
		aa = ba
		goto ak
	}
	goto h
al:
	cn = m.G15
	ab = base.B2i32(k == cn)
	goto z
Q:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto H
	}
	cr = m.G13
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, bc, cs)
	a = m.M
	if ct != 0 {
		goto am
	}
	d = 1380
	goto a
H:
	bd = Fn3383(m, ac)
	a = m.M
	if bd != 0 {
		j = bd
		goto A
	}
	d = 1380
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
R:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
an:
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bf + 1
ao:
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
	u = ae
	w = ad
	bi = 2
	bj = b + 88
	goto S
}
func Fn3616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bO, b, bP, R, S, ag, bQ, bR, n, H, bS, bT, bU, I, ah int32
	var c, ai, bV, T, bW, r, aj, J, bX, bY, bZ, ak, al, am, b0, b1 int32
	var b2, an, f, ao, ap, b3, b4, aq, s, ar, as, b5, b6, U, V, at int32
	var au, av, aw, ax, t, q, ay, b7, b8, d, az, aA, aB, aC, aD, aE int32
	var aF, b9, ca, aG, cb, W, aH, aI, X, cc, cd, ce, cf, aJ, aK, aL int32
	var cg, ch, ci, aM, Y, aN, Z, aO, u, aP, aQ, e, aR, aS, aT, cj int32
	var aU, v, ck, cl, aV, aW, aX, aY, aZ, a0, cm, a1, cn, co, cp, a2 int32
	var K, w, a3, a4, a5, a6, a7, h, a8, cq, cr, a9, x, cs, ct, i int32
	var cu, cv, aa, ab, ba, bb, bc, bd, y, ac, be, bf, cw, cx, z, bg int32
	var bh, A, ad, bi, bj, bk, cy, cz, bl, B, bm, bn, bo, cA, cB, g int32
	var bp, bq, cC, cD, br, L, bs, cE, cF, cG, cH, bt, N, bu, bv, bw int32
	var bx, by, bz, bA, bB, C, O, ae, P, bC, bD, bE, bF, j, k, bG int32
	var D, E, F, bH, bI, o, p, bJ, bK, l, Q, bL, bM, bN, G int32
	var cI int64
	_, _, _, _, _ = bU, bZ, cf, ci, cp
	af = 0
	bO = m.G0
	b = bO - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	bP = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cI
	if l3 == af {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 54522
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 122704
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, J+122245, b+48)
	a = m.M
b:
	bN = m.G1
	Fn3370(m, bN+54504, 1474, bN+3301)
	a = m.M
	G = 0
f:
	m.G0 = b + 128
	return G
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		G = l
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bL {
		G = l
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bM
	if bM != 0 {
		G = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = l
	goto f
g:
	if p == 0 {
		l = o
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		l = o
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		l = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = o
	goto c
i:
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bH {
		o = E
		p = F
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bI
	if bI != 0 {
		o = E
		p = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	o = E
	p = F
	goto g
a:
	bG = m.G1
	Fn3370(m, bG+54504, j, bG+3301)
	a = m.M
	D = h
	E = a8
	F = k
	goto i
j:
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	bE = m.G1
	Fn3370(m, bE+54504, ae, bE+3301)
	a = m.M
	bF = 0
	if O != 0 {
		D = O
		E = bF
		F = P
		goto i
	}
	o = bF
	p = P
	goto g
d:
	a8 = 0
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[183])))
	a9 = Fn3487(m, h, cr)
	a = m.M
	if a8 <= a9 {
		goto O
	}
	j = 1477
	k = 0
	goto a
s:
	l = 0
	goto c
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto u
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	if a4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	if w == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	a7 = m.G1
	Fn3370(m, a7+54504, 1476, a7+3301)
	a = m.M
	goto s
e:
	a2 = m.G1
	Fn3370(m, a2+54504, 1476, a2+3301)
	a = m.M
	goto s
l:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
P:
	ap = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aq = 0
	s = m.Env.PyObject_VectorcallMethod(m, b4, b+112, int32(-2147483646), aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if s == 0 {
		K = f
		w = aq
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b6 = m.G27
	if b5 == b6 {
		goto Q
	}
	ax = b + 116
	t = f
	q = 0
	ay = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b8
	d = Fn3379(m, t, ax, ay)
	a = m.M
	if q == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if d == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b9 = m.G29
	if aF == b9 {
		goto S
	}
	ca = m.G28
	if aF != ca {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aG != 1 {
		X = aG
		goto y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(cb)))
	aH = *(*int32)(unsafe.Add(a, uint32(W)))
	if aH <= 1073741823 {
		Z = W
		aO = aH
		goto z
	}
	u = W
A:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		h = u
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ == 0 {
		aX = d
		aY = u
		goto B
	}
	h = u
	goto d
U:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto V
	}
	b0 = m.G13
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, am, b1)
	a = m.M
	if b2 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	an = Fn3383(m, T)
	a = m.M
	if an == 0 {
		goto e
	}
	f = an
	goto l
W:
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
n:
	ai = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[159])))
	T = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[180])))
	bW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bV, T, bW)
	a = m.M
	if r == 0 {
		goto U
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		f = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aj + 1
	f = r
	goto l
p:
	if l2 != 1 {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	c = I
	goto n
q:
	bQ = m.G1
	bR = Fn3462(m, l3, l1+l2<<2, b+112, b+108, l2, R, bQ+54522)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bR < 0 {
		goto W
	}
	if l2 != 0 {
		c = n
		goto n
	}
	if n != 0 {
		c = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 54522
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 122704
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, H+122245, b+80)
	a = m.M
	goto b
M:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	goto q
Q:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
Z:
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
aa:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto C
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	ax = b + 112
	t = U
	q = V
	ay = 3
	goto R
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	cm = Fn3511(m)
	a = m.M
	if cm != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 27185
	cn = m.G17
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, a1+52540, b+32)
	a = m.M
	goto e
B:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	h = aY
	goto d
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cj)+112))
	v = m.T0[aU].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if v == 0 {
		goto ab
	}
	ck = m.T0[aU].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cl = Fn3516(m, ck, 1)
	a = m.M
	if cl < 0 {
		K = v
		w = e
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		h = v
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		h = v
		goto d
	}
	aX = e
	aY = v
	goto B
F:
	aR = 0
	C = d
	O = aR
	ae = 1476
	P = aR
	goto j
T:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto ac
	}
	goto F
z:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
	u = Z
	goto A
ad:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= aN {
		u = Y
		goto A
	}
	Z = Y
	aO = aN
	goto z
y:
	if X < 2 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cc = m.G1
	cd = m.G17
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, cc+122329, b)
	a = m.M
	goto F
S:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aI == 1 {
		goto ad
	}
	X = aI
	goto y
ae:
	aJ = 0
	if X < aJ {
		aM = aJ
		goto af
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 27185
	cg = m.G17
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, aL+52540, b+16)
	a = m.M
	aM = aK
af:
	C = d
	O = aM
	ae = 1476
	P = 0
	goto j
O:
	if a9 == 0 {
		goto ag
	}
	x = 1478
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[173])))
	i = Fn3367(m, ct)
	a = m.M
	if i != 0 {
		goto ah
	}
	j = x
	k = 0
	goto a
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bl = 0
	B = m.Env.PyObject_VectorcallMethod(m, cz, b+112, int32(-2147483646), bl)
	a = m.M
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
	if B != 0 {
		goto aj
	}
	j = 1479
	k = bl
	goto a
ah:
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cv = m.G27
	if cu == cv {
		goto ak
	}
	y = i
	ac = 0
	be = b + 116
	bf = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	z = Fn3379(m, y, be, bf)
	a = m.M
	Fn3355(m, ac)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	A = 0
	if z == A {
		j = x
		k = A
		goto a
	}
	ad = 0
	Fn3418(m, z, ad, ad, ad)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		j = x
		k = A
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		j = x
		k = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = x
	k = A
	goto a
ak:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ba {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ba + 1
am:
	bb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bb {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bb + 1
an:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	y = aa
	ac = ab
	be = b + 112
	bf = 2
	goto al
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	g = m.Env.PyObject_VectorcallMethod(m, cB, b+112, int32(-2147483646), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if g == 0 {
		j = 1480
		k = B
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = m.G28
	if cC != cD {
		goto ap
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br <= L {
		goto K
	}
	if L <= br>>1 {
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bs + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L + 1
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cE+L<<2))) = g
h:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	by = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		bB = by
		goto ar
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	bB = bA
ar:
	D = h
	E = bB
	F = B
	goto i
o:
	C = g
	O = h
	ae = 1480
	P = B
	goto j
ap:
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bt = 0
	N = m.Env.PyObject_VectorcallMethod(m, cH, b+112, int32(-2147483646), bt)
	a = m.M
	if N == bt {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto h
K:
	cF = m.Env.PyList_Append(m, c, g)
	a = m.M
	if 0 <= cF {
		goto h
	}
	goto o
	goto o
}
func Fn5370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bQ, b, N, O, P, al, Q, am, R, an, S, ao, T, ap, bR int32
	var bS, aq, bT, ar, bU, as, j, bV, U, bW, V, bX, W, bY, v, at int32
	var X, Y, au, Z, av, aa, aw, ab, ax, bZ, ay, b0, az, o, b1, aA int32
	var aB, b2, b3, b4, e, aC, w, ac, ad, ae, af, aD, b5, aE, aF, h int32
	var b6, b7, aG, aH, aI, aJ, aK, c, aL, aM, aN, aO, aP, f, aQ, b8 int32
	var b9, ca, cb, aR, cc, cd, aS, aT, aU, aV, d, aW, ce, cf, cg, aX int32
	var ch, ci, cj, p, aY, ck, cl, cm, cn, k, q, aZ, co, ag, cp, r int32
	var a0, a1, cq, cr, cs, a2, g, ct, cu, ah, ai, a3, a4, a5, a6, s int32
	var l, a7, a8, cv, a9, ba, bb, bc, bd, be, x, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, t, bp, aj, ak, bq, br, n, i, bs, bt, y int32
	var bu, bv, z, bw, bx, A, by, bz, B, bA, bB, C, bC, bD, D, E int32
	var cw, cx, cy, F, bE, bF, G, bG, bH, H, bI, bJ, I, bK, bL, J int32
	var bM, bN, bO, u int32
	var bP, cz, cA, cB, K int64
	_, _, _, _ = b1, b4, b6, cy
	L = 0
	bQ = m.G0
	b = bQ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	N = m.G1
	cz = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	if l3 == L {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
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
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77512
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	b1 = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto K
	}
	aA = o + 6388
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 4 {
		goto M
	}
	aB = 5
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, o+122245, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bO = m.G1
	Fn4944(m, bO+77461, 2522, bO+3579)
	a = m.M
	u = 0
d:
	m.G0 = b + 128
	return u
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 77512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27185
	cw = m.G10
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, E+122245, b+32)
	a = m.M
	goto f
a:
	aC = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[190])))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[191])))
	if aD < 1 {
		goto y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if b5 != 32 {
		goto y
	}
	aE = m.G1
	aF = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[191]))) = aF
	h = *(*int32)(unsafe.Add(a, uint32(aE+940308+aF<<2)+uint32(_consts[195])))
	K = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(h))) = K
	b6 = m.Env.PyObject_Init(m, h, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	c = h
O:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = af
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aN {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aN + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aO {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aO + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aP + 1
T:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
U:
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[192])))
	ca = m.Env.PyObject_GetOptionalAttr(m, f, b9, b+64)
	a = m.M
	if ca != 0 {
		goto V
	}
	cb = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aR {
		goto W
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = aR + 1
W:
	cd = m.G5
	aT = cd
X:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto Y
	}
	aj = c
	ak = 2531
A:
	bq = m.G1
	Fn4944(m, bq+77461, ak, bq+3579)
	a = m.M
	br = aj
Z:
	n = br
	i = 0
k:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto o
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		u = i
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		u = i
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		u = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = i
	goto d
s:
	switch l2 + -4 {
	case 0:
		X = L
		goto C
	case 1:
		goto aa
	default:
		goto J
	}
t:
	bR = m.G1
	bS = Fn5146(m, l3, l1+l2<<2, b+64, b+96, l2, O, bR+77512)
	a = m.M
	if bS < 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aq != 0 {
		j = aq
		goto ab
	}
	bT = m.G21
	ar = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ar {
		goto ac
	}
	bU = m.G21
	*(*int32)(unsafe.Add(a, uint32(bU))) = ar + 1
ac:
	as = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	j = as
ab:
	if 3 < uint32(l2) {
		e = j
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bV != 0 {
		goto ad
	}
	D = l2
	goto e
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	goto t
v:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto u
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto v
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto w
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	goto x
ad:
	U = l2 + 1
	if U == 4 {
		e = j
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bW == 0 {
		D = U
		goto e
	}
	V = l2 + 2
	if V == 4 {
		e = j
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b+96+V<<2)))
	if bX == 0 {
		D = V
		goto e
	}
	W = l2 + 3
	if W == 4 {
		e = j
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b+96+W<<2)))
	if bY == 0 {
		D = W
		goto e
	}
	e = j
	goto a
C:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ax {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ax + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	if X != 0 {
		e = X
		goto a
	}
	bZ = m.G21
	ay = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ay {
		goto an
	}
	b0 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b0))) = ay + 1
an:
	az = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	e = az
	goto a
aa:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	X = v
	goto C
K:
	aA = o + 6849
	goto L
M:
	aB = 4
	goto N
y:
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+152))
	aG = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if aG != 0 {
		c = aG
		goto O
	}
	aH = 2522
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		aj = aI
		ak = aH
		goto A
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	aj = aK
	ak = aH
	goto A
b:
	bp = m.G1
	Fn4944(m, bp+77461, t, bp+3579)
	a = m.M
	br = c
	goto Z
D:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	t = bn
	goto b
p:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if bk <= 1073741823 {
		goto ap
	}
	t = 2531
	goto b
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh <= 1073741823 {
		goto ar
	}
	t = 2529
	goto b
V:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aS == 0 {
		goto aq
	}
	aT = aS
	goto X
Y:
	aW = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[193])))
	cf = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[194])))
	cg = m.Env.PyDict_SetItem(m, d, ce, cf)
	a = m.M
	if cg < 0 {
		goto p
	}
	aX = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[196])))
	ci = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[197])))
	cj = m.Env.PyDict_SetItem(m, d, ch, ci)
	a = m.M
	if cj < 0 {
		goto p
	}
	p = m.G1
	aY = 0
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[198])))
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[199])))
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[201])))
	k = Fn4932(m, p+809192, aY, ck, c, cl, cm, cn)
	a = m.M
	if k == aY {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aZ = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[200])))
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[202])))
	cp = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, co, ag, cp)
	a = m.M
	if r == 0 {
		goto as
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		g = r
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 + 1
	g = r
E:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cu = m.G27
	if ct == cu {
		goto at
	}
	s = g
	l = 0
	a7 = b + 68
	a8 = -2147483646
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	cv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	a9 = Fn4931(m, s, a7, a8)
	a = m.M
	if l == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if a9 != 0 {
		x = a9
		goto av
	}
G:
	be = m.G1
	Fn4944(m, be+77461, 2548, be+3579)
	a = m.M
	x = 0
av:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		n = c
		i = x
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		n = c
		i = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = c
	i = x
	goto k
as:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto aw
	}
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, a1, cr)
	a = m.M
	if cs == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	a2 = Fn4947(m, ag)
	a = m.M
	if a2 == 0 {
		goto G
	}
	g = a2
	goto E
at:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a3 + 1
ax:
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a4 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4 + 1
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	s = ah
	l = ai
	a7 = b + 64
	a8 = 3
	goto au
ar:
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	bj = 2529
	if bi == 0 {
		bn = bj
		bo = f
		goto D
	}
	t = bj
	goto b
ap:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	bm = 2531
	if bl != 0 {
		t = bm
		goto b
	}
	bn = bm
	bo = d
	goto D
}
func Fn5508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, d, f, g, k, l, c, n, h, i int32
	_ = l
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	l = Fn5516(m, k, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn5509(m, l0, c, l1)
	a = m.M
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return n
}
func Fn6871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, as, bY, G, at, X, au, Y, av, bZ, b0, Z, aw, aa, ax int32
	var H, b1, b2, b3, b4, b5, ay, ab, ac, az, b6, aA, aB, ad, o, p int32
	var b7, b8, b9, ca, aC, aD, c, ae, aE, y, cb, af, i, cc, aF, ag int32
	var aG, ah, aH, cd, ai, q, r, aI, aj, e, ce, cf, cg, ch, aJ, aK int32
	var aL, aM, aN, j, ci, cj, d, g, ck, cl, h, cm, cn, ak, al, aO int32
	var aP, aQ, aR, z, aS, am, aT, s, aU, aV, aW, co, cp, cq, aX, aY int32
	var cr, cs, I, an, aZ, a0, a1, a2, a3, ao, a4, A, ct, cu, t, a5 int32
	var a6, a7, a8, a9, J, ba, bb, bc, bd, be, K, bf, bg, bh, bi, bj int32
	var bk, bl, bm, u, v, w, bn, bo, bp, bq, br, bs, ap, bt, bu, L int32
	var cv, cw, cx, bv, aq, cy, bw, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, N, k, B, cK, cL, C, bx, by, bz, cM, cN, D, bA, bB int32
	var x, bC, bD, l, f, O, bE, bF, P, bG, bH, Q, bI, bJ, bK, bL int32
	var bM, ar, bN, R, S, bO, bP, n, T, bQ, bR, E, U, cO, cP, cQ int32
	var V, bS, bT, W, bU, bV, bW, F int32
	var cR int64
	_, _ = b3, cQ
	bX = m.G0
	b = bX - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	as = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	cR = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	if l3 == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto q
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto r
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 37886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 27185
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, H+122245, b)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	bW = m.G1
	Fn6726(m, bW+37855, 303, bW+1482)
	a = m.M
	F = 0
f:
	m.G0 = b + 96
	return F
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bS {
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bT
	if bT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 37886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27185
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, U+122245, b+32)
	a = m.M
	goto d
K:
	E = o + 2
	goto b
L:
	E = o + 3
	goto b
g:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	aE = b + 76
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(y)+92))
	af = cb
M:
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	if i == 0 {
		goto N
	}
	cc = m.G5
	if i != cc {
		goto O
	}
N:
	aF = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aF != 0 {
		af = aF
		goto M
	}
	ag = 0
	ai = ag
	q = ag
	r = ag
P:
	aI = 305
	aj = 0
	e = m.Env.PyNumber_Remainder(m, c, aD)
	a = m.M
	if e == aj {
		bl = aI
		goto s
	}
	ce = m.G22
	if e == ce {
		goto t
	}
	cf = m.G21
	if e == cf {
		goto t
	}
	cg = m.G5
	if e != cg {
		goto Q
	}
t:
	ch = m.G22
	aL = base.B2i32(e == ch)
R:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto u
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aL == 0 {
		goto S
	}
	j = 306
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[205])))
	d = Fn6722(m, cj)
	a = m.M
	if d == 0 {
		bl = j
		goto s
	}
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto T
	}
	u = j
	v = d
	w = 0
c:
	bn = 0
	bo = u
	bp = v
	bq = w
U:
	br = bn
	bs = 0
	ap = bo
	bt = bp
	bu = bq
V:
	Fn6709(m, br)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	Fn6709(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	Fn6709(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	Fn6709(m, bs)
	a = m.M
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = Fn6826(m, y, cw)
	a = m.M
	if cx == L {
		l = ap
		f = aj
		goto a
	}
	bv = m.G1
	Fn6726(m, bv+37855, ap, bv+1482)
	a = m.M
	Fn6824(m, y, b+92, b+88, b+84)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = m.G26
	if aq != cy {
		goto W
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		k = c
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
	k = c
v:
	B = 309
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[206])))
	C = m.Env.PyUnicode_Concat(m, cL, k)
	a = m.M
	if C != 0 {
		goto X
	}
	l = B
	f = k
a:
	Fn6828(m, y, q, ai, r)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if O == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	bM = m.G1
	Fn6726(m, bM+37855, l, bM+1482)
	a = m.M
	ar = 0
	bN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bN == ar {
		n = ar
		goto m
	}
	R = bN
	S = ar
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		n = S
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		n = S
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	n = S
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		F = n
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bQ {
		F = n
		goto f
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bR
	if bR != 0 {
		F = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	F = n
	goto f
w:
	ay = (2 - l2) & 3
	if ay == 0 {
		ad = l2
		goto Z
	}
	ab = l2
	ac = b + 64 + l2<<2
	az = ay
aa:
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b6 == 0 {
		E = ab
		goto b
	}
	aA = ab + 1
	aB = az + -1
	if aB != 0 {
		ab = aA
		ac = ac + 4
		az = aB
		goto aa
	}
	ad = aA
Z:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = ad
	p = b + 64 + ad<<2
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b7 == 0 {
		E = o
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if b8 != 0 {
		goto ac
	}
	E = o + 1
	goto b
H:
	b4 = m.G1
	b5 = Fn6817(m, l3, at, b+72, b+64, l2, G, b4+37886)
	a = m.M
	if b5 < 0 {
		goto d
	}
	goto w
q:
	if l2 != 2 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto g
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	bZ = m.G1
	b0 = Fn6817(m, l3, at, b+72, b+64, l2, G, bZ+37886)
	a = m.M
	if b0 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto w
I:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	goto r
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if b9 == 0 {
		goto K
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if ca == 0 {
		goto L
	}
	aC = o + 4
	if aC != 2 {
		o = aC
		p = p + 16
		goto ab
	}
	goto g
O:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
ah:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aH + 1
ai:
	cd = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	ai = i
	q = ah
	r = cd
	goto P
s:
	bm = 0
	u = bl
	v = bm
	w = bm
	goto c
Q:
	aJ = 0
	aK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aJ <= aK {
		aL = aK
		goto R
	}
	bn = e
	bo = aI
	bp = 0
	bq = aJ
	goto U
S:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
aj:
	be = *(*int32)(unsafe.Add(a, uint32(y)+92))
	K = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ai
	if K == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	R = c
	S = c
	goto Y
T:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[207])))
	h = Fn6722(m, cl)
	a = m.M
	if h == 0 {
		u = j
		v = d
		w = g
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cn = m.G27
	if cm == cn {
		goto ak
	}
	z = h
	aS = aE
	am = 0
	aT = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	s = Fn6723(m, z, aS, aT)
	a = m.M
	Fn6709(m, am)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	if s == 0 {
		u = j
		v = d
		w = g
		goto c
	}
	aW = 0
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[208])))
	cq = m.Env.PyDict_SetItem(m, g, cp, s)
	a = m.M
	if cq < aW {
		br = aW
		bs = s
		ap = j
		bt = d
		bu = g
		goto V
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = m.G27
	if cr == cs {
		goto am
	}
	a3 = -2147483646
	ao = 0
	a4 = aE
	A = d
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	t = Fn6723(m, A, a4, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	Fn6709(m, ao)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if t != 0 {
		goto ao
	}
	u = j
	v = 0
	w = a7
	goto c
ak:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
aq:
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
	z = ak
	aS = b + 72
	am = al
	aT = 2
	goto al
am:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aZ + 1
ar:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a0 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	a3 = 3
	ao = an
	a4 = b + 72
	A = I
	goto an
ao:
	J = 0
	Fn6759(m, t, J, J, J)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	u = j
	v = bc
	w = J
	goto c
W:
	cz = m.G24
	if aq != cz {
		goto at
	}
	cA = m.G24
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+44))
	cC = m.T0[cB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = cC
E:
	if N == 0 {
		l = 309
		f = aj
		goto a
	}
	k = N
	goto v
at:
	cD = m.G25
	if aq == cD {
		cE = m.G25
		cF = *(*int32)(unsafe.Add(a, uint32(cE)+44))
		cG = m.T0[cF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		N = cG
		goto E
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[209])))
	cJ = m.Env.PyObject_Format(m, c, cI)
	a = m.M
	N = cJ
	goto E
X:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	D = Fn6723(m, cN, b+76, -2147483647)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if D == 0 {
		l = B
		f = bz
		goto a
	}
	x = 0
	Fn6759(m, D, x, x, x)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bC {
		l = B
		f = x
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	if bD != 0 {
		l = B
		f = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	l = B
	f = x
	goto a
}
func Fn7335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, b, aA, bO, ak, al, aB, am, aC, bP, bQ, aD, bR, S, aE, an int32
	var bS, T, bT, bU, bV, U, aF, aG, V, aH, ao, ap, aI, bW, W, aJ int32
	var h, X, aq, Y, bX, ar, n, bY, aK, as, t, bZ, aL, aM, aN, b0 int32
	var b1, b2, Z, aO, aP, aQ, aR, at, aS, b3, u, v, w, aT, b4, b5 int32
	var b6, aU, b7, b8, b9, aV, aW, aX, aY, aZ, a0, c, aa, a1, au, E int32
	var ca, x, cb, cc, F, a2, a3, y, a4, a5, o, p, a6, cd, ce, z int32
	var cf, av, cg, a7, i, ch, ci, cj, ck, cl, ab, a8, a9, cm, cn, G int32
	var ba, co, bb, cp, cq, cr, cs, ct, aw, ax, j, bc, bd, A, be, H int32
	var bf, bg, bh, cu, cv, g, bi, q, bj, bk, cw, cx, cy, cz, cA, B int32
	var I, bl, bm, ay, az, bn, bo, ac, r, J, ad, bp, cB, cC, C, bq int32
	var br, bs, bt, ae, af, bu, bv, bw, bx, K, L, N, O, by, bz, d int32
	var e, f, ag, bA, bB, k, P, l, ah, bC, bD, bE, bF, bG, bH, bI int32
	var s, ai, bJ, bK, aj, bL, bM, Q int32
	var cD int64
	var cE, cF, cG, R, D, cH, cI float64
	_, _, _ = bV, bZ, b2
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aA = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO
	cD = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto j
	}
	if ak == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 58296
	bZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	aL = t + 6388
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 1 {
		goto Q
	}
	aM = 2
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	if l2 < 1 {
		goto S
	}
	aN = t + 27185
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, t+122245, b)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aQ = m.G1
	Fn7159(m, aQ+58245, 355, aQ+2508)
	a = m.M
	Q = 0
f:
	m.G0 = b + 96
	return Q
x:
	aT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b4 = m.G25
	if aT != b4 {
		goto U
	}
	cE = *(*float64)(unsafe.Add(a, uint32(X)+8))
	R = cE
y:
	if base.F64_ne(R, float64(-1)) != 0 {
		goto z
	}
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto z
	}
	aU = 0
	b7 = m.G17
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = Fn7297(m, Y, b8)
	a = m.M
	if b9 != 0 {
		goto V
	}
	o = 369
	p = 0
d:
	Fn7299(m, Y, v, w, u)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 == 0 {
		d = aU
		e = o
		f = p
		goto a
	}
	K = a6
	L = aU
	N = o
	O = p
A:
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		d = L
		e = N
		f = O
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		d = L
		e = N
		f = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	d = L
	e = N
	f = O
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		k = d
		P = e
		l = f
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bA {
		k = d
		P = e
		l = f
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bB
	if bB != 0 {
		k = d
		P = e
		l = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	k = d
	P = e
	l = f
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bC {
		goto l
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bD
	if bD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bI = m.G1
	Fn7159(m, bI+58245, P, bI+2508)
	a = m.M
	s = 0
o:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ai == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bK
	if bK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		Q = s
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bL {
		Q = s
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bM
	if bM != 0 {
		Q = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	Q = s
	goto f
W:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
X:
	at = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aS {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aS + 1
Y:
	b3 = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	u = b3
	v = at
	w = n
	goto x
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	ar = bX
Z:
	n = *(*int32)(unsafe.Add(a, uint32(ar)))
	if n == 0 {
		goto aa
	}
	bY = m.G5
	if n != bY {
		goto W
	}
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if aK != 0 {
		ar = aK
		goto Z
	}
	as = 0
	u = as
	v = as
	w = as
	goto x
u:
	switch l2 + -1 {
	case 0:
		ao = 0
		goto B
	case 1:
		goto ab
	default:
		goto N
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
v:
	bP = m.G1
	bQ = Fn7287(m, l3, l1+l2<<2, b+64, b+56, l2, ak, bP+58296)
	a = m.M
	if bQ < 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD != 0 {
		an = aD
		goto ac
	}
	bR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[212])))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	an = S
ac:
	if l2 != 0 {
		h = an
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bS != 0 {
		h = an
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 58296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 122704
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, T+122245, b+32)
	a = m.M
	goto j
w:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aC + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	goto v
M:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aB {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aB + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	goto w
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aI + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	if ao != 0 {
		h = ao
		goto h
	}
	bW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[212])))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	h = W
	goto h
ab:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	ao = V
	goto B
O:
	aL = t + 6849
	goto P
Q:
	aM = 1
	goto R
S:
	aN = t + 122704
	goto T
U:
	b5 = m.G24
	if aT == b5 {
		cF = m.Env.PyLong_AsDouble(m, X)
		a = m.M
		R = cF
		goto y
	}
	cG = Fn7336(m, X)
	a = m.M
	R = cG
	goto y
aj:
	cd = m.G5
	ce = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[213])))
	if c == cd {
		goto C
	}
	cf = m.G5
	if z == cf {
		goto C
	}
	if z == c {
		goto c
	}
	D = *(*float64)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 15 < uint32(av) {
		goto ak
	}
	cg = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if base.F64_ge(D, base.F64_convert_i32_s(cg*(1-av&3))) != 0 {
		goto c
	}
	j = 0
b:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if j == 0 {
		goto al
	}
	A = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	if A != 0 {
		goto am
	}
	be = 0
	d = be
	e = 373
	f = be
	goto a
V:
	au = m.G1
	Fn7159(m, au+58245, 369, au+2508)
	a = m.M
	Fn7298(m, Y, b+92, b+88, b+84)
	a = m.M
	E = 371
	ca = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[214])))
	x = Fn7146(m, ca)
	a = m.M
	if x != 0 {
		goto an
	}
	o = E
	p = 0
	goto d
z:
	if v == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if w == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if u == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	c = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	aa = 372
	a1 = 0
	if c != 0 {
		goto aj
	}
	d = a1
	e = aa
	f = 0
	goto a
an:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[215])))
	F = Fn7198(m, x, cc)
	a = m.M
	if F == 0 {
		o = E
		p = x
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	y = 0
	Fn7197(m, F, y, y, y)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		o = E
		p = y
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		o = E
		p = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	o = E
	p = y
	goto d
F:
	ax = 0
	if aw < ax {
		d = ax
		e = aa
		f = ax
		goto a
	}
	j = aw
	goto b
G:
	cs = m.Env.PyObject_RichCompare(m, c, h, int32(1))
	a = m.M
	ct = Fn7337(m, cs)
	a = m.M
	aw = ct
	goto F
c:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cp = m.G25
	if bb != cp {
		goto ao
	}
	cH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cI = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if base.F64_le(cH, cI) == 0 {
		goto ap
	}
	j = 1
	goto b
i:
	ba = 0
	if ba <= G {
		goto aq
	}
	d = ba
	e = aa
	f = 0
	goto a
C:
	cm = m.Env.PyObject_RichCompare(m, z, c, int32(1))
	a = m.M
	cn = Fn7337(m, cm)
	a = m.M
	G = cn
	goto i
ak:
	if uint64(base.I64_reinterpret_f64(D)<<1) < 18437736874454810624 {
		goto ar
	}
	if base.F64_ge(D, float64(0)) != 0 {
		goto c
	}
	j = 0
	goto b
ar:
	a7 = av & 3
	if base.F64_ge(D, float64(0)) == 0 {
		goto as
	}
	if 1 < uint32(a7) {
		goto c
	}
	if base.F64_lt(D, float64(1.073741824e+09)) != 0 {
		j = 0
		goto b
	}
at:
	i = m.Env.PyObject_RichCompare(m, z, c, int32(1))
	a = m.M
	if i != 0 {
		goto au
	}
	d = a1
	e = aa
	f = 0
	goto a
as:
	if a7 == 0 {
		j = 0
		goto b
	}
	if base.F64_gt(D, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto at
au:
	ch = m.G22
	if i == ch {
		goto H
	}
	ci = m.G21
	if i == ci {
		goto H
	}
	cj = m.G5
	if i != cj {
		goto av
	}
H:
	ck = m.G22
	ab = base.B2i32(i == ck)
aw:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		G = ab
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		G = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = ab
	goto i
av:
	cl = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ab = cl
	goto aw
aq:
	if G == 0 {
		j = 0
		goto b
	}
	co = m.G5
	if c == co {
		goto G
	}
	goto c
ap:
	j = 0
	goto b
ao:
	cq = m.G24
	if bb != cq {
		goto G
	}
	cr = Fn7338(m, c, h)
	a = m.M
	aw = cr
	goto F
I:
	k = 0
	P = bw
	l = bx
	goto g
al:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[214])))
	g = Fn7146(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	bi = 375
	if g != 0 {
		goto ax
	}
	d = bh
	e = bi
	f = 0
	goto a
am:
	H = m.Env.PyNumber_TrueDivide(m, A, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	if H == 0 {
		bw = 373
		bx = 0
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		s = H
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		s = H
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = H
	goto o
ax:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		bj = 0
		K = g
		L = bj
		N = 378
		O = bj
		goto A
	}
	bk = 0
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[216])))
	cy = m.Env.PyDict_SetItem(m, q, cx, h)
	a = m.M
	if !(bk <= cy) {
		K = g
		L = q
		N = 378
		O = bk
		goto A
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cA = m.G27
	if cz == cA {
		goto ay
	}
	ac = -2147483645
	r = g
	J = 0
	ad = b + 64 | 4
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	bp = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	C = Fn7152(m, r, ad, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	Fn7125(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	if C == ae {
		d = ae
		e = bi
		f = ae
		goto a
	}
	af = 0
	Fn7197(m, C, af, af, af)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bw = 375
	bx = af
	goto I
ay:
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bl + 1
az:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bm + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	ay = 4
	az = b + 64
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		ac = ay
		r = B
		J = I
		ad = az
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		ac = ay
		r = B
		J = I
		ad = az
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ac = ay
	r = B
	J = I
	ad = az
	goto t
}
func Fn7777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, h, U, z, A, B, V, r, bj, bk, bl, bm, W, bn, bo int32
	var bp, bq, X, br, bs, bt, bu, Y, bv, bw, bx, by, Z, bz, bA, bB int32
	var bC, aa, bD, bE, bF, bG, ab, bH, bI, bJ, bK, ac, bL, bM, bN, bO int32
	var ad, bP, bQ, bR, bS, ae, bT, bU, bV, bW, af, bX, bY, bZ, b0, ag int32
	var b1, b2, ah, s, ai, t, aj, b3, ak, al, am, C, b4, an, b5, b6 int32
	var b7, b8, ao, b9, ca, cb, cc, ap, cd, ce, cf, cg, aq, ch, ci, cj int32
	var ck, ar, cl, cm, cn, co, as, cp, cq, cr, cs, at, ct, cu, cv, cw int32
	var au, cx, cy, cz, cA, av, cB, cC, cD, cE, aw, cF, cG, ax, u, ay int32
	var i, cH, az, aA, cI, cJ, cK, D, E, v, aB, aC, aD, aE, n, o int32
	var aF, w, F, G, H, I, J, K, L, N, O, P, aG, aH, cL, aI int32
	var aJ, e, cM, cN, aK, aL, aM, aN, aO, c, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, d, Q, R, a0, a1, cO, cP, cQ, a2, cR, cS int32
	var cT, p, a3, cU, cV, cW, cX, f, q, cY, a4, a5, a6, a7, a8, a9 int32
	var ba, cZ, x, S, bb, j, g, bc, bd, T, y, be, bf, bg, bh int32
	var k, c0, c1, c2, c3, c4, c5, l int64
	_, _ = cK, cM
	bi = m.G0
	b = bi - 128
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	h = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < z {
		D = z
		goto j
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 69161
	cH = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cH
	if -1 < l2 {
		goto u
	}
	az = i + 6849
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if -1 < l2 {
		goto w
	}
	aA = i + 27185
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, i+122245, b)
	a = m.M
	D = 0
j:
	E = D
y:
	v = *(*int32)(unsafe.Add(a, uint32(b+80+E)))
	if v == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
c:
	aD = E + 4
	if aD != 48 {
		E = aD
		goto y
	}
	aE = m.G1
	Fn7562(m, aE+69145, 1865, aE+2283)
	a = m.M
	bh = 0
z:
	m.G0 = b + 128
	return bh
d:
	aF = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[225])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[226])))
	if aH < 1 {
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if cL != 52 {
		goto l
	}
	aI = m.G1
	aJ = aH + -1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[226]))) = aJ
	e = *(*int32)(unsafe.Add(a, uint32(aI+968836+aJ<<2)+2544))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	cM = m.Env.PyObject_Init(m, e, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aP {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aP + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aQ {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aR + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aS {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aS + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aT {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aT + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aU {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aU + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aV + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aW + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ + 1
L:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto M
	}
	Q = 2027
	R = c
m:
	a0 = m.G1
	Fn7562(m, a0+69145, Q, a0+2283)
	a = m.M
	j = 0
	g = R
a:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	T = 0
N:
	y = *(*int32)(unsafe.Add(a, uint32(b+80+T)))
	if y == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	bg = T + 4
	if bg != 48 {
		T = bg
		goto N
	}
	bh = j
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	o = n
	goto d
i:
	switch l2 {
	case 0:
		goto O
	case 1:
		goto P
	default:
		goto t
	}
k:
	r = 0
	bj = m.G1
	bk = Fn7687(m, l3, l1+l2<<2, b+32, r, b+80|4, r, A, bj+69161, r)
	a = m.M
	if bk < r {
		D = z
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bl != 0 {
		goto Q
	}
	bm = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < W {
		goto R
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = W + 1
R:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bp != 0 {
		goto S
	}
	bq = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < X {
		goto T
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = X + 1
T:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
S:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bt != 0 {
		goto U
	}
	bu = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < Y {
		goto V
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = Y + 1
V:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
U:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bx != 0 {
		goto W
	}
	by = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Z {
		goto X
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = Z + 1
X:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
W:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB != 0 {
		goto Y
	}
	bC = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < aa {
		goto Z
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = aa + 1
Z:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bF != 0 {
		goto aa
	}
	bG = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ab {
		goto ab
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ab + 1
ab:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bJ != 0 {
		goto ac
	}
	bK = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ac {
		goto ad
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ac + 1
ad:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bN != 0 {
		goto ae
	}
	bO = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ad {
		goto af
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ad + 1
af:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bQ
ae:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bR != 0 {
		goto ag
	}
	bS = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ae {
		goto ah
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ae + 1
ah:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU
ag:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bV != 0 {
		goto ai
	}
	bW = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < af {
		goto aj
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = af + 1
aj:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bY
ai:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bZ != 0 {
		goto ak
	}
	b0 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ag {
		goto al
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = ag + 1
al:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
ak:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah != 0 {
		o = ah
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		n = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ai + 1
	n = s
	goto b
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	goto k
o:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b7 != 0 {
		goto an
	}
	b8 = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ao {
		goto ao
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = ao + 1
ao:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
an:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cb != 0 {
		goto ap
	}
	cc = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ap {
		goto aq
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ap + 1
aq:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
ap:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cf != 0 {
		goto ar
	}
	cg = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aq {
		goto as
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aq + 1
as:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ci
ar:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cj != 0 {
		goto at
	}
	ck = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ar {
		goto au
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ar + 1
au:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
at:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cn != 0 {
		goto av
	}
	co = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < as {
		goto aw
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = as + 1
aw:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cq
av:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cr != 0 {
		goto ax
	}
	cs = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < at {
		goto ay
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = at + 1
ay:
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cu
ax:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cv != 0 {
		goto az
	}
	cw = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < au {
		goto aA
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = au + 1
aA:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cy
az:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cz != 0 {
		goto aB
	}
	cA = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < av {
		goto aC
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = av + 1
aC:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cC
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cD != 0 {
		goto aD
	}
	cE = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aw {
		goto aE
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = aw + 1
aE:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cG
aD:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ax != 0 {
		o = ax
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		n = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ay + 1
	n = u
	goto b
p:
	b4 = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < an {
		goto aF
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = an + 1
aF:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	goto o
f:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto p
O:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		C = ak
		goto f
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	C = am
	goto f
P:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= aj {
		C = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b3 == 0 {
		goto p
	}
	goto o
u:
	az = i + 6388
	goto v
w:
	aA = i + 122704
	goto x
M:
	a1 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[227])))
	cP = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[228])))
	cQ = m.Env.PyDict_SetItem(m, d, cO, cP)
	a = m.M
	if cQ < 0 {
		goto g
	}
	a2 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[229])))
	cS = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[228])))
	cT = m.Env.PyDict_SetItem(m, d, cR, cS)
	a = m.M
	if cT < 0 {
		goto g
	}
	p = m.G1
	a3 = 0
	cU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[230])))
	cV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[231])))
	cW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[232])))
	cX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[233])))
	f = Fn7544(m, p+844560, a3, cU, c, cV, cW, cX)
	a = m.M
	if f == a3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	cY = m.G5
	if aG != cY {
		goto aG
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a4 <= 1073741823 {
		goto aH
	}
	j = f
	g = c
	goto a
l:
	cN = *(*int32)(unsafe.Add(a, uint32(w)+152))
	aK = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if aK != 0 {
		c = aK
		goto A
	}
	aL = 1865
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		Q = aL
		R = aM
		goto m
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	Q = aL
	R = aO
	goto m
q:
	if 1073741823 < S {
		j = x
		g = c
		goto a
	}
	bb = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		j = x
		g = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = x
	g = c
	goto a
aG:
	a9 = Fn7778(m, f, aG)
	a = m.M
	if a9 != 0 {
		goto aI
	}
	ba = m.G1
	Fn7562(m, ba+69145, 2065, ba+2283)
	a = m.M
aI:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	x = a9
	S = cZ
	goto q
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto r
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	a8 = m.G1
	Fn7562(m, a8+69145, 2027, a8+2283)
	a = m.M
	j = 0
	g = c
	goto a
aH:
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	x = f
	S = a5
	goto q
}
func Fn8508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bx, b, au, F, av, V, aw, W, ax, X, ay, by, bz, Y, az int32
	var Z, aA, aa, aB, G, bA, bB, bC, bD, bE, aC, aD, ab, ac, bF, ad int32
	var ae, v, w, bG, bH, bI, bJ, aE, af, h, c, d, bK, aF, bL, bM int32
	var f, ag, bN, aG, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, H int32
	var ah, bZ, aH, b0, aI, b1, b2, e, aJ, b3, x, b4, b5, ai, b6, b7 int32
	var b8, i, b9, ca, cb, cc, cd, aj, aK, aL, aM, aN, ak, ce, y, aO int32
	var aP, cf, cg, aQ, aR, aS, g, o, al, ch, aT, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, z, cu, j, I, cv, aU, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, J, aV, aW, k, K, cH, cI, cJ int32
	var cK, aX, L, cL, cM, cN, aY, am, an, ao, aZ, A, a0, a1, a2, a3 int32
	var a4, a5, cO, cP, ap, aq, a6, a7, a8, a9, ba, bb, ar, B, C, bc int32
	var bd, be, bf, bg, bh, bi, N, as, O, p, q, r, s, t, u, bj int32
	var cQ, l, n, bk, bl, P, bm, bn, Q, bo, bp, D, R, cR, cS, cT int32
	var S, bq, br, T, bs, bt, U, bu, bv, bw, E int32
	var cU, cV int64
	_, _ = bC, cT
	at = 0
	bx = m.G0
	b = bx - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	au = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	if l3 == at {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto r
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 50819
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27185
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, G+122245, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	bw = m.G1
	Fn8389(m, bw+50792, 344, bw+1881)
	a = m.M
	E = 0
f:
	m.G0 = b + 112
	return E
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 50819
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27185
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, R+122245, b+32)
	a = m.M
	goto d
L:
	D = w + 2
	goto b
M:
	D = w + 3
	goto b
N:
	D = l2 + ac
	goto b
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bK = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	switch bK + 1 {
	case 0:
		p = h
		q = h
		r = 346
		s = h
		t = h
		u = h
		goto a
	case 1:
		goto O
	default:
	}
	bZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[236])))
	b0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aI == 0 {
		goto P
	}
	b1 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, af, aH)
	a = m.M
	e = b1
Q:
	aJ = 350
	if e == 0 {
		as = aJ
		goto m
	}
	b3 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[237])))
	b4 = m.G5
	if x != b4 {
		goto R
	}
	b5 = m.G5
	if e != b5 {
		goto h
	}
	y = 1
i:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if y == 0 {
		goto S
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G26
	if cf != cg {
		goto T
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		l = c
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
	l = c
	n = d
c:
	if n == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		E = l
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		E = l
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bp
	if bp != 0 {
		E = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = l
	goto f
v:
	aC = 3
	aD = l2 & aC
	if aD == aC {
		ae = l2
		goto U
	}
	ab = b + 56 + l2<<2
	ac = 0
V:
	bF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bF == 0 {
		goto N
	}
	ad = ac + 1
	if aD^ad != 3 {
		ab = ab + 4
		ac = ad
		goto V
	}
	ae = l2 + ad
U:
	if uint32(l2) < 3 {
		goto g
	}
	v = b + 56 + ae<<2
	w = ae
W:
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if bG == 0 {
		D = w
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bH != 0 {
		goto X
	}
	D = w + 1
	goto b
I:
	bD = m.G1
	bE = Fn8446(m, l3, av, b+80, b+56, l2, F, bD+50819)
	a = m.M
	if bE < 0 {
		goto d
	}
	goto v
r:
	if l2 != 3 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	goto g
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	by = m.G1
	bz = Fn8446(m, l3, av, b+80, b+56, l2, F, by+50819)
	a = m.M
	if bz < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto v
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto s
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	goto t
X:
	bI = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if bI == 0 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if bJ == 0 {
		goto M
	}
	aE = w + 4
	if aE != 3 {
		v = v + 16
		w = aE
		goto W
	}
	goto g
a:
	Fn8367(m, t)
	a = m.M
	Fn8367(m, q)
	a = m.M
	Fn8367(m, u)
	a = m.M
	Fn8367(m, p)
	a = m.M
	Fn8367(m, s)
	a = m.M
	bj = m.G1
	Fn8389(m, bj+50792, r, bj+1881)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = 0
	n = cQ
	goto c
m:
	O = 0
	p = O
	q = O
	r = as
	s = O
	t = h
	u = O
	goto a
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ch = m.G26
	if al != ch {
		goto ae
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if aT <= 1073741823 {
		goto af
	}
	j = o
	I = o
ag:
	cv = m.G26
	if I != cv {
		goto ah
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		k = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
	k = c
w:
	K = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	L = 7
	cL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	am = 25
	an = 31
	ao = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	A = Fn8457(m, b+80, L, cL+cM+cN+81, aY<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aY)>>(uint(ao)%32))&L|(aX<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aX)>>(uint(ao)%32))&L)|(aZ<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aZ)>>(uint(ao)%32))&L))
	a = m.M
	if A != 0 {
		goto ai
	}
	p = j
	q = f
	r = 348
	s = k
	t = h
	u = g
	goto a
O:
	aF = 347
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[242])))
	f = Fn8378(m, bM)
	a = m.M
	if f == 0 {
		as = aF
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G26
	if ag != bN {
		goto aj
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		g = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
	g = d
	goto p
aj:
	bO = m.G24
	if ag != bO {
		goto ak
	}
	bP = m.G24
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = bR
x:
	if H != 0 {
		g = H
		goto p
	}
	ah = 0
	p = ah
	q = f
	r = 348
	s = ah
	t = h
	u = ah
	goto a
ak:
	bS = m.G25
	if ag == bS {
		bT = m.G25
		bU = *(*int32)(unsafe.Add(a, uint32(bT)+44))
		bV = m.T0[bU].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		H = bV
		goto x
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[243])))
	bY = m.Env.PyObject_Format(m, d, bX)
	a = m.M
	H = bY
	goto x
P:
	b2 = m.Env.PyObject_GetAttr(m, af, aH)
	a = m.M
	e = b2
	goto Q
al:
	ce = m.Env.PyUnicode_Equal(m, e, x)
	a = m.M
	y = base.B2i32(ce != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, e, x, int32(2))
	a = m.M
	if i != 0 {
		goto am
	}
	aN = 0
an:
	ak = 0
	p = aN
	q = ak
	r = aJ
	s = ak
	t = e
	u = ak
	goto a
R:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = m.G25
	if ai == b6 {
		goto h
	}
	b7 = m.G24
	if ai != b7 {
		goto ao
	}
	if e != x {
		goto h
	}
	y = 1
	goto i
ao:
	b8 = m.G26
	if ai != b8 {
		goto h
	}
	if e != x {
		goto al
	}
	y = 1
	goto i
am:
	b9 = m.G22
	if i == b9 {
		goto y
	}
	ca = m.G21
	if i == ca {
		goto y
	}
	cb = m.G5
	if i != cb {
		goto ap
	}
y:
	cc = m.G22
	aj = base.B2i32(i == cc)
aq:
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
	aM = 0
	if aM <= aj {
		y = aj
		goto i
	}
	aN = aM
	goto an
ap:
	cd = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	aj = cd
	goto aq
S:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		l = c
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
	l = c
	n = d
	goto c
T:
	aR = m.Env.PyObject_Str(m, c)
	a = m.M
	if aR != 0 {
		l = aR
		n = d
		goto c
	}
	as = 351
	goto m
A:
	p = aV
	q = f
	r = aW
	s = 0
	t = h
	u = g
	goto a
j:
	if z != 0 {
		goto ar
	}
	aV = 0
	aW = 348
	goto A
ae:
	cj = m.G24
	if al != cj {
		goto as
	}
	ck = m.G24
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+44))
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	z = cm
	goto j
af:
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = ci
	goto j
as:
	cn = m.G25
	if al == cn {
		co = m.G25
		cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
		cq = m.T0[cp].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		z = cq
		goto j
	}
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[243])))
	ct = m.Env.PyObject_Format(m, o, cs)
	a = m.M
	z = ct
	goto j
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = z
	I = cu
	goto ag
ah:
	cw = m.G24
	if I != cw {
		goto at
	}
	cx = m.G24
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+44))
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = cz
B:
	if J != 0 {
		k = J
		goto w
	}
	aV = j
	aW = 348
	goto A
at:
	cA = m.G25
	if I == cA {
		cB = m.G25
		cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
		cD = m.T0[cC].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		J = cD
		goto B
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[243])))
	cG = m.Env.PyObject_Format(m, c, cF)
	a = m.M
	J = cG
	goto B
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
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
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G27
	if cO == cP {
		goto au
	}
	ba = b + 76
	bb = -2147483647
	ar = 0
	B = f
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	C = Fn8382(m, B, ba, bb)
	a = m.M
	Fn8367(m, ar)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	bg = 0
	if C == bg {
		goto q
	}
	Fn8458(m, C, 0)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	N = 0
	p = bg
	q = N
	r = aF
	s = N
	t = N
	u = N
	goto a
au:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a6 + 1
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	ba = b + 72
	bb = 2
	ar = aq
	B = ap
	goto av
}
func Fn8530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bx, b, au, F, av, V, aw, W, ax, X, ay, by, bz, Y, az int32
	var Z, aA, aa, aB, G, bA, bB, bC, bD, bE, aC, aD, ab, ac, bF, ad int32
	var ae, v, w, bG, bH, bI, bJ, aE, af, h, c, d, bK, aF, bL, bM int32
	var f, ag, bN, aG, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, H int32
	var ah, bZ, aH, b0, aI, b1, b2, e, aJ, b3, x, b4, b5, ai, b6, b7 int32
	var b8, i, b9, ca, cb, cc, cd, aj, aK, aL, aM, aN, ak, ce, y, aO int32
	var aP, cf, cg, aQ, aR, aS, g, o, al, ch, aT, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, z, cu, j, I, cv, aU, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, J, aV, aW, k, K, cH, cI, cJ int32
	var cK, aX, L, cL, cM, cN, aY, am, an, ao, aZ, A, a0, a1, a2, a3 int32
	var a4, a5, cO, cP, ap, aq, a6, a7, a8, a9, ba, bb, ar, B, C, bc int32
	var bd, be, bf, bg, bh, bi, N, as, O, p, q, r, s, t, u, bj int32
	var cQ, l, n, bk, bl, P, bm, bn, Q, bo, bp, D, R, cR, cS, cT int32
	var S, bq, br, T, bs, bt, U, bu, bv, bw, E int32
	var cU, cV int64
	_, _ = bC, cT
	at = 0
	bx = m.G0
	b = bx - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	au = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	if l3 == at {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto r
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 50819
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27185
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, G+122245, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	bw = m.G1
	Fn8389(m, bw+50742, 562, bw+1881)
	a = m.M
	E = 0
f:
	m.G0 = b + 112
	return E
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 50819
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27185
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, R+122245, b+32)
	a = m.M
	goto d
L:
	D = w + 2
	goto b
M:
	D = w + 3
	goto b
N:
	D = l2 + ac
	goto b
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bK = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	switch bK + 1 {
	case 0:
		p = h
		q = h
		r = 564
		s = h
		t = h
		u = h
		goto a
	case 1:
		goto O
	default:
	}
	bZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[236])))
	b0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aI == 0 {
		goto P
	}
	b1 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, af, aH)
	a = m.M
	e = b1
Q:
	aJ = 568
	if e == 0 {
		as = aJ
		goto m
	}
	b3 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[237])))
	b4 = m.G5
	if x != b4 {
		goto R
	}
	b5 = m.G5
	if e != b5 {
		goto h
	}
	y = 1
i:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if y == 0 {
		goto S
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G26
	if cf != cg {
		goto T
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		l = c
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
	l = c
	n = d
c:
	if n == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		E = l
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		E = l
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bp
	if bp != 0 {
		E = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = l
	goto f
v:
	aC = 3
	aD = l2 & aC
	if aD == aC {
		ae = l2
		goto U
	}
	ab = b + 56 + l2<<2
	ac = 0
V:
	bF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bF == 0 {
		goto N
	}
	ad = ac + 1
	if aD^ad != 3 {
		ab = ab + 4
		ac = ad
		goto V
	}
	ae = l2 + ad
U:
	if uint32(l2) < 3 {
		goto g
	}
	v = b + 56 + ae<<2
	w = ae
W:
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if bG == 0 {
		D = w
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bH != 0 {
		goto X
	}
	D = w + 1
	goto b
I:
	bD = m.G1
	bE = Fn8446(m, l3, av, b+80, b+56, l2, F, bD+50819)
	a = m.M
	if bE < 0 {
		goto d
	}
	goto v
r:
	if l2 != 3 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	goto g
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	by = m.G1
	bz = Fn8446(m, l3, av, b+80, b+56, l2, F, by+50819)
	a = m.M
	if bz < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto v
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto s
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	goto t
X:
	bI = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if bI == 0 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if bJ == 0 {
		goto M
	}
	aE = w + 4
	if aE != 3 {
		v = v + 16
		w = aE
		goto W
	}
	goto g
a:
	Fn8367(m, t)
	a = m.M
	Fn8367(m, q)
	a = m.M
	Fn8367(m, u)
	a = m.M
	Fn8367(m, p)
	a = m.M
	Fn8367(m, s)
	a = m.M
	bj = m.G1
	Fn8389(m, bj+50742, r, bj+1881)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = 0
	n = cQ
	goto c
m:
	O = 0
	p = O
	q = O
	r = as
	s = O
	t = h
	u = O
	goto a
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ch = m.G26
	if al != ch {
		goto ae
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if aT <= 1073741823 {
		goto af
	}
	j = o
	I = o
ag:
	cv = m.G26
	if I != cv {
		goto ah
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		k = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
	k = c
w:
	K = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	L = 7
	cL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	am = 25
	an = 31
	ao = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	A = Fn8457(m, b+80, L, cL+cM+cN+81, aY<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aY)>>(uint(ao)%32))&L|(aX<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aX)>>(uint(ao)%32))&L)|(aZ<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aZ)>>(uint(ao)%32))&L))
	a = m.M
	if A != 0 {
		goto ai
	}
	p = j
	q = f
	r = 566
	s = k
	t = h
	u = g
	goto a
O:
	aF = 565
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[242])))
	f = Fn8378(m, bM)
	a = m.M
	if f == 0 {
		as = aF
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G26
	if ag != bN {
		goto aj
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		g = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
	g = d
	goto p
aj:
	bO = m.G24
	if ag != bO {
		goto ak
	}
	bP = m.G24
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = bR
x:
	if H != 0 {
		g = H
		goto p
	}
	ah = 0
	p = ah
	q = f
	r = 566
	s = ah
	t = h
	u = ah
	goto a
ak:
	bS = m.G25
	if ag == bS {
		bT = m.G25
		bU = *(*int32)(unsafe.Add(a, uint32(bT)+44))
		bV = m.T0[bU].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		H = bV
		goto x
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[243])))
	bY = m.Env.PyObject_Format(m, d, bX)
	a = m.M
	H = bY
	goto x
P:
	b2 = m.Env.PyObject_GetAttr(m, af, aH)
	a = m.M
	e = b2
	goto Q
al:
	ce = m.Env.PyUnicode_Equal(m, e, x)
	a = m.M
	y = base.B2i32(ce != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, e, x, int32(2))
	a = m.M
	if i != 0 {
		goto am
	}
	aN = 0
an:
	ak = 0
	p = aN
	q = ak
	r = aJ
	s = ak
	t = e
	u = ak
	goto a
R:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = m.G25
	if ai == b6 {
		goto h
	}
	b7 = m.G24
	if ai != b7 {
		goto ao
	}
	if e != x {
		goto h
	}
	y = 1
	goto i
ao:
	b8 = m.G26
	if ai != b8 {
		goto h
	}
	if e != x {
		goto al
	}
	y = 1
	goto i
am:
	b9 = m.G22
	if i == b9 {
		goto y
	}
	ca = m.G21
	if i == ca {
		goto y
	}
	cb = m.G5
	if i != cb {
		goto ap
	}
y:
	cc = m.G22
	aj = base.B2i32(i == cc)
aq:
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
	aM = 0
	if aM <= aj {
		y = aj
		goto i
	}
	aN = aM
	goto an
ap:
	cd = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	aj = cd
	goto aq
S:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		l = c
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
	l = c
	n = d
	goto c
T:
	aR = m.Env.PyObject_Str(m, c)
	a = m.M
	if aR != 0 {
		l = aR
		n = d
		goto c
	}
	as = 569
	goto m
A:
	p = aV
	q = f
	r = aW
	s = 0
	t = h
	u = g
	goto a
j:
	if z != 0 {
		goto ar
	}
	aV = 0
	aW = 566
	goto A
ae:
	cj = m.G24
	if al != cj {
		goto as
	}
	ck = m.G24
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+44))
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	z = cm
	goto j
af:
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = ci
	goto j
as:
	cn = m.G25
	if al == cn {
		co = m.G25
		cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
		cq = m.T0[cp].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		z = cq
		goto j
	}
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[243])))
	ct = m.Env.PyObject_Format(m, o, cs)
	a = m.M
	z = ct
	goto j
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = z
	I = cu
	goto ag
ah:
	cw = m.G24
	if I != cw {
		goto at
	}
	cx = m.G24
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+44))
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = cz
B:
	if J != 0 {
		k = J
		goto w
	}
	aV = j
	aW = 566
	goto A
at:
	cA = m.G25
	if I == cA {
		cB = m.G25
		cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
		cD = m.T0[cC].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		J = cD
		goto B
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[243])))
	cG = m.Env.PyObject_Format(m, c, cF)
	a = m.M
	J = cG
	goto B
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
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
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G27
	if cO == cP {
		goto au
	}
	ba = b + 76
	bb = -2147483647
	ar = 0
	B = f
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	C = Fn8382(m, B, ba, bb)
	a = m.M
	Fn8367(m, ar)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	bg = 0
	if C == bg {
		goto q
	}
	Fn8458(m, C, 0)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	N = 0
	p = bg
	q = N
	r = aF
	s = N
	t = N
	u = N
	goto a
au:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a6 + 1
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	ba = b + 72
	bb = 2
	ar = aq
	B = ap
	goto av
}
func Fn8547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bP, b, al, A, am, P, an, Q, ao, R, ap, bQ, bR, S, aq int32
	var T, ar, U, as, B, bS, bT, bU, bV, bW, at, au, V, W, bX, X int32
	var Y, k, l, bY, bZ, b0, b1, av, aw, Z, b2, aa, b3, q, ax, ay int32
	var b4, b5, b6, az, e, b7, b8, ab, ac, aA, aB, aC, aD, r, aE, n int32
	var aF, aG, C, aH, aI, aJ, aK, aL, aM, aN, b9, ad, ca, s, aO, aP int32
	var cb, cc, cd, aQ, f, ce, aR, cf, aS, cg, ch, c, aT, aU, ci, aV int32
	var cj, aW, ck, cl, d, aX, cm, ae, cn, t, aY, aZ, co, cp, cq, a0 int32
	var g, cr, a1, cs, a2, ct, cu, h, a3, a4, cv, cw, af, ag, a5, a6 int32
	var a7, a8, u, o, a9, ba, bb, v, bc, bd, be, bf, cx, cy, ah, ai int32
	var bg, bh, bi, bj, p, bk, w, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, D, E, aj, bv, bw, F, bx, by, j, G, bz, bA, i, bB, x int32
	var H, bC, bD, I, bE, bF, J, bG, bH, y, K, cz, cA, cB, L, bI int32
	var bJ, N, bK, bL, O, bM, bN, bO, z int32
	var cC, cD int64
	_, _ = bU, cB
	ak = 0
	bP = m.G0
	b = bP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	al = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == ak {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto q
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27185
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, B+122245, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bO = m.G1
	Fn8389(m, bO+105763, 1074, bO+1881)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	if bJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27185
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, K+122245, b+32)
	a = m.M
	goto c
O:
	y = l + 2
	goto b
P:
	y = l + 3
	goto b
Q:
	y = l2 + W
	goto b
f:
	aw = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[246])))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[247])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b2, aa, b3)
	a = m.M
	if q == 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		e = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
	e = q
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b8 = m.G27
	if b7 == b8 {
		goto S
	}
	r = e
	aE = b + 68
	n = 0
	aF = -2147483648
T:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	C = Fn8382(m, r, aE, aF)
	a = m.M
	if n == aG {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if C != 0 {
		goto U
	}
	i = 1080
a:
	bB = m.G1
	Fn8389(m, bB+105763, i, bB+1881)
	a = m.M
	x = 0
V:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		z = x
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		z = x
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		z = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = x
	goto e
v:
	at = 3
	au = l2 & at
	if au == at {
		Y = l2
		goto W
	}
	V = b + 80 + l2<<2
	W = 0
X:
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if bX == 0 {
		goto Q
	}
	X = W + 1
	if au^X != 3 {
		V = V + 4
		W = X
		goto X
	}
	Y = l2 + X
W:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 80 + Y<<2
	l = Y
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if bY == 0 {
		y = l
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bZ != 0 {
		goto Z
	}
	y = l + 1
	goto b
L:
	bV = m.G1
	bW = Fn8446(m, l3, am, b+64, b+80, l2, A, bV+107534)
	a = m.M
	if bW < 0 {
		goto c
	}
	goto v
q:
	if l2 != 3 {
		goto N
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto f
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	bQ = m.G1
	bR = Fn8446(m, l3, am, b+64, b+80, l2, A, bQ+107534)
	a = m.M
	if bR < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto v
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	goto r
M:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto s
Z:
	b0 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if b0 == 0 {
		goto O
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if b1 == 0 {
		goto P
	}
	av = l + 4
	if av != 3 {
		k = k + 16
		l = av
		goto Y
	}
	goto f
R:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto w
	}
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, ay, b5)
	a = m.M
	if b6 != 0 {
		goto ag
	}
	i = 1080
	goto a
w:
	az = Fn8392(m, aa)
	a = m.M
	if az != 0 {
		e = az
		goto t
	}
	i = 1080
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
S:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
ai:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	r = ab
	aE = b + 64
	n = ac
	aF = 1
	goto T
U:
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
	aN = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[246])))
	ad = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[248])))
	ca = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b9, ad, ca)
	a = m.M
	if s == 0 {
		goto aj
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		f = s
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO + 1
	f = s
z:
	ce = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[249])))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aS == 0 {
		goto ak
	}
	cg = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, f, aR)
	a = m.M
	c = cg
al:
	if c == 0 {
		D = f
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	ci = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[250])))
	cj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aW == 0 {
		goto am
	}
	ck = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, Z, aV)
	a = m.M
	d = ck
an:
	if d != 0 {
		goto ao
	}
	F = 0
ap:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		j = F
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		j = F
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = F
m:
	G = 1081
	if j == 0 {
		i = G
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		i = G
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		i = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = G
	goto a
B:
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	if c == 0 {
		j = aj
		goto m
	}
	F = aj
	goto ap
g:
	E = D
	aj = 0
	goto B
n:
	i = 1081
	goto a
aj:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto aq
	}
	cb = m.G13
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aP, cc)
	a = m.M
	if cd == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aQ = Fn8392(m, ad)
	a = m.M
	if aQ == 0 {
		goto n
	}
	f = aQ
	goto z
ak:
	ch = m.Env.PyObject_GetAttr(m, f, aR)
	a = m.M
	c = ch
	goto al
am:
	cl = m.Env.PyObject_GetAttr(m, Z, aV)
	a = m.M
	d = cl
	goto an
ao:
	aX = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[246])))
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[248])))
	cn = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ae, cn)
	a = m.M
	if t == 0 {
		goto ar
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		g = t
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aY + 1
	g = t
D:
	cr = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[251])))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a2 == 0 {
		goto as
	}
	ct = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, g, a1)
	a = m.M
	h = ct
at:
	if h == 0 {
		E = d
		aj = g
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cw = m.G27
	if cv == cw {
		goto au
	}
	u = h
	o = 0
	a9 = b + 68
	ba = -2147483648
av:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	v = Fn8382(m, u, a9, ba)
	a = m.M
	if o == bb {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if v == 0 {
		D = d
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = m.G27
	if cx == cy {
		goto aw
	}
	p = 0
	bk = b + 68
	w = c
	bl = -2147483646
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bm = Fn8382(m, w, bk, bl)
	a = m.M
	if p == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if bm != 0 {
		x = bm
		goto V
	}
	goto n
ar:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto ay
	}
	co = m.G13
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aZ, cp)
	a = m.M
	if cq == 0 {
		D = d
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	a0 = Fn8392(m, ae)
	a = m.M
	if a0 == 0 {
		D = d
		goto g
	}
	g = a0
	goto D
as:
	cu = m.Env.PyObject_GetAttr(m, g, a1)
	a = m.M
	h = cu
	goto at
au:
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a5 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a5 + 1
az:
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a6 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a6 + 1
aA:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	u = af
	o = ag
	a9 = b + 64
	ba = 1
	goto av
aw:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bg {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bg + 1
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bh {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bh + 1
aC:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	p = ai
	bk = b + 64
	w = ah
	bl = 3
	goto ax
}
func Fn9014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, br, c, bs, N, O, ad, bt, bu, s, C, bv, bw, bx, D, ae int32
	var b, af, by, P, bz, v, ag, E, bA, bB, bC, ah, ai, aj, bD, bE int32
	var bF, ak, t, al, am, an, bG, ao, bH, ap, bI, bJ, Q, r, aq, bK int32
	var bL, bM, ar, bN, bO, bP, bQ, as, bR, at, bS, bT, e, w, R, bU int32
	var au, av, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, F, aw, b6 int32
	var S, G, ax, g, b7, ay, b8, az, b9, ca, f, T, cb, aA, aB, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, H, cn, I, U, aC, o int32
	var co, cp, aD, cq, cr, aE, aF, aG, aH, aI, J, aJ, aK, aL, aM, aN int32
	var cs, ct, cu, cv, aO, cw, aP, cx, cy, h, aQ, cz, x, cA, cB, V int32
	var cC, cD, cE, p, cF, cG, cH, cI, cJ, W, aR, aS, aT, aU, cK, y int32
	var aV, aW, cL, X, aX, cM, cN, cO, aY, cP, aZ, cQ, cR, i, a0, cS int32
	var z, cT, cU, Y, cV, cW, cX, q, cY, cZ, c0, c1, c2, Z, a1, a2 int32
	var a3, a4, c3, A, a5, a6, c4, aa, a7, c5, c6, c7, a8, c8, a9, c9 int32
	var da, u, ba, bb, db, dc, bc, bd, be, dd, ab, bf, de, df, bg, K int32
	var bh, bi, bj, bk, bl, bm, j, k, l, n, bn, d, L, bo, bp, bq int32
	var B int32
	var dg int64
	_, _ = bx, bC
	ac = 0
	br = m.G0
	c = br - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ac
	bs = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dg
	if l3 == ac {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto c
	}
	if N == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 57592
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E + 122704
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, E+122245, c)
	a = m.M
c:
	bq = m.G1
	Fn8890(m, bq+57564, 1029, bq+2197)
	a = m.M
	B = 0
d:
	m.G0 = c + 80
	return B
a:
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if L == 0 {
		B = d
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		B = d
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bp
	if bp != 0 {
		B = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = d
	goto d
b:
	Fn8862(m, k)
	a = m.M
	Fn8862(m, l)
	a = m.M
	Fn8862(m, j)
	a = m.M
	bn = m.G1
	Fn8890(m, bn+57564, n, bn+2197)
	a = m.M
	d = 0
	goto a
p:
	bm = 0
	j = bk
	k = bm
	l = bm
	n = bl
	goto b
q:
	bk = 0
	bl = 1031
	goto p
j:
	al = m.Env.PyObject_IsInstance(m, b, t)
	a = m.M
	if al != -1 {
		goto I
	}
	bh = 0
	bi = t
	bj = 1031
J:
	j = bh
	k = bi
	l = 0
	n = bj
	goto b
K:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto L
	}
	bD = m.G13
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aj, bE)
	a = m.M
	if bF == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	ak = Fn8893(m, P)
	a = m.M
	if ak == 0 {
		goto q
	}
	t = ak
	goto j
M:
	if s == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
k:
	af = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[253])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[254])))
	bz = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, by, P, bz)
	a = m.M
	if v == 0 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		t = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
	t = v
	goto j
n:
	if l2 != 1 {
		goto H
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = D
	b = D
	goto k
o:
	bt = m.G1
	bu = Fn8994(m, l3, l1+l2<<2, c+64, c+60, l2, N, bt+57592)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bu < 0 {
		goto M
	}
	if l2 != 0 {
		b = s
		goto k
	}
	if s != 0 {
		b = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C + 57592
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C + 122704
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, C+122245, c+32)
	a = m.M
	goto c
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = O
	goto o
I:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if al == 0 {
		goto P
	}
	bG = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[256])))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ap == 0 {
		goto Q
	}
	bI = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, b, ao)
	a = m.M
	Q = bI
R:
	if Q != 0 {
		d = Q
		goto a
	}
	bk = 0
	bl = 1032
	goto p
P:
	r = 0
	aq = 1033
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[255])))
	bM = m.Env.PyObject_HasAttrWithError(m, b, bL)
	a = m.M
	switch bM + 1 {
	case 0:
		j = r
		k = r
		l = r
		n = aq
		goto b
	case 1:
		goto s
	default:
	}
	ar = 0
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[256])))
	bP = m.Env.PyObject_HasAttrWithError(m, b, bO)
	a = m.M
	switch bP + 1 {
	case 0:
		j = ar
		k = r
		l = ar
		n = aq
		goto b
	case 1:
		goto s
	default:
	}
	bQ = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[255])))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if at == 0 {
		goto S
	}
	bS = m.T0[at].(func(*base.Module, int32, int32) int32)(m, b, as)
	a = m.M
	e = bS
T:
	w = 1034
	if e == 0 {
		K = w
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bU = m.G26
	if R != bU {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if au <= 1073741823 {
		goto V
	}
	g = e
l:
	b7 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[256])))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if az == 0 {
		goto W
	}
	b9 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, b, ay)
	a = m.M
	f = b9
X:
	if f != 0 {
		goto Y
	}
	j = 0
	k = r
	l = g
	n = w
	goto b
Q:
	bJ = m.Env.PyObject_GetAttr(m, b, ao)
	a = m.M
	Q = bJ
	goto R
e:
	bh = 0
	bi = r
	bj = K
	goto J
s:
	aN = 0
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[257])))
	cu = m.Env.PyObject_HasAttrWithError(m, b, ct)
	a = m.M
	switch cu + 1 {
	case 0:
		j = aN
		k = r
		l = aN
		n = 1037
		goto b
	case 1:
		goto t
	default:
	}
	cv = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[257])))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aP == 0 {
		goto Z
	}
	cx = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, b, aO)
	a = m.M
	h = cx
aa:
	aQ = 1038
	if h == 0 {
		K = aQ
		goto e
	}
	cz = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[258])))
	cA = m.G5
	if x != cA {
		goto ab
	}
	cB = m.G5
	if h != cB {
		goto f
	}
	y = 1
g:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if y == 0 {
		goto ac
	}
	cL = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[259])))
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aX {
		d = X
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aX + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[259])))
	d = cN
	goto a
S:
	bT = m.Env.PyObject_GetAttr(m, b, as)
	a = m.M
	e = bT
	goto T
v:
	if 1073741823 < S {
		g = G
		goto l
	}
	ax = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		g = G
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = G
	goto l
U:
	bV = m.G24
	if R != bV {
		goto ad
	}
	bW = m.G24
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+44))
	bY = m.T0[bX].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = bY
w:
	if F != 0 {
		goto ae
	}
	aw = 0
	j = aw
	k = e
	l = aw
	n = w
	goto b
V:
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	S = av
	G = e
	goto v
ad:
	bZ = m.G25
	if R == bZ {
		b0 = m.G25
		b1 = *(*int32)(unsafe.Add(a, uint32(b0)+44))
		b2 = m.T0[b1].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = b2
		goto w
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[260])))
	b5 = m.Env.PyObject_Format(m, e, b4)
	a = m.M
	F = b5
	goto w
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	S = b6
	G = F
	goto v
W:
	ca = m.Env.PyObject_GetAttr(m, b, ay)
	a = m.M
	f = ca
	goto X
Y:
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = m.G26
	if T != cb {
		goto af
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if aA <= 1073741823 {
		goto ag
	}
	o = f
m:
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = o
	cq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aF = 25
	aG = 31
	aH = 2
	aI = 7
	J = Fn9015(m, c+64, 3, cq+cr+1, aE<<(uint(aF)%32)>>(uint(aG)%32)+int32(uint32(aE)>>(uint(aH)%32))&aI|(aD<<(uint(aF)%32)>>(uint(aG)%32)+int32(uint32(aD)>>(uint(aH)%32))&aI))
	a = m.M
	if J == 0 {
		j = o
		k = r
		l = g
		n = w
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		d = J
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		d = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = J
	goto a
y:
	if 1073741823 < U {
		o = I
		goto m
	}
	aC = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		o = I
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = I
	goto m
af:
	cc = m.G24
	if T != cc {
		goto ah
	}
	cd = m.G24
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
	cf = m.T0[ce].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	H = cf
z:
	if H != 0 {
		goto ai
	}
	j = 0
	k = f
	l = g
	n = w
	goto b
ag:
	aB = aA + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	I = f
	U = aB
	goto y
ah:
	cg = m.G25
	if T == cg {
		ch = m.G25
		ci = *(*int32)(unsafe.Add(a, uint32(ch)+44))
		cj = m.T0[ci].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		H = cj
		goto z
	}
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[260])))
	cm = m.Env.PyObject_Format(m, f, cl)
	a = m.M
	H = cm
	goto z
ai:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	I = H
	U = cn
	goto y
t:
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bg {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bg + 1
	d = b
	goto a
Z:
	cy = m.Env.PyObject_GetAttr(m, b, aO)
	a = m.M
	h = cy
	goto aa
aj:
	cK = m.Env.PyUnicode_Equal(m, h, x)
	a = m.M
	y = base.B2i32(cK != 0)
	goto g
f:
	p = m.Env.PyObject_RichCompare(m, h, x, int32(2))
	a = m.M
	if p != 0 {
		goto ak
	}
	aU = 0
al:
	j = aU
	k = h
	l = 0
	n = aQ
	goto b
ab:
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = m.G25
	if V == cC {
		goto f
	}
	cD = m.G24
	if V != cD {
		goto am
	}
	if h != x {
		goto f
	}
	y = 1
	goto g
am:
	cE = m.G26
	if V != cE {
		goto f
	}
	if h != x {
		goto aj
	}
	y = 1
	goto g
ak:
	cF = m.G22
	if p == cF {
		goto A
	}
	cG = m.G21
	if p == cG {
		goto A
	}
	cH = m.G5
	if p != cH {
		goto an
	}
A:
	cI = m.G22
	W = base.B2i32(p == cI)
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	aT = 0
	if aT <= W {
		y = W
		goto g
	}
	aU = aT
	goto al
an:
	cJ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	W = cJ
	goto ao
ac:
	cO = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[257])))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if aZ == 0 {
		goto ap
	}
	cQ = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, b, aY)
	a = m.M
	i = cQ
aq:
	a0 = 1040
	if i == 0 {
		K = a0
		goto e
	}
	cS = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[262])))
	cT = m.G5
	if z != cT {
		goto ar
	}
	cU = m.G5
	if i != cU {
		goto h
	}
	A = 1
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if A == 0 {
		goto as
	}
	c4 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[263])))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a7 {
		d = aa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a7 + 1
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[263])))
	d = c6
	goto a
ap:
	cR = m.Env.PyObject_GetAttr(m, b, aY)
	a = m.M
	i = cR
	goto aq
at:
	c3 = m.Env.PyUnicode_Equal(m, i, z)
	a = m.M
	A = base.B2i32(c3 != 0)
	goto i
h:
	q = m.Env.PyObject_RichCompare(m, i, z, int32(2))
	a = m.M
	if q != 0 {
		goto au
	}
	a4 = 0
av:
	j = a4
	k = i
	l = 0
	n = a0
	goto b
ar:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cV = m.G25
	if Y == cV {
		goto h
	}
	cW = m.G24
	if Y != cW {
		goto aw
	}
	if i != z {
		goto h
	}
	A = 1
	goto i
aw:
	cX = m.G26
	if Y != cX {
		goto h
	}
	if i != z {
		goto at
	}
	A = 1
	goto i
au:
	cY = m.G22
	if q == cY {
		goto D
	}
	cZ = m.G21
	if q == cZ {
		goto D
	}
	c0 = m.G5
	if q != c0 {
		goto ax
	}
D:
	c1 = m.G22
	Z = base.B2i32(q == c1)
ay:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	a3 = 0
	if a3 <= Z {
		A = Z
		goto i
	}
	a4 = a3
	goto av
ax:
	c2 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	Z = c2
	goto ay
as:
	c7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[257])))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if a9 == 0 {
		goto az
	}
	c9 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, b, a8)
	a = m.M
	u = c9
aA:
	ba = 1042
	if u == 0 {
		K = ba
		goto e
	}
	bb = 0
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[264])))
	bc = Fn9016(m, u, dc)
	a = m.M
	if bb <= bc {
		goto aB
	}
	j = bb
	k = u
	l = 0
	n = ba
	goto b
az:
	da = m.Env.PyObject_GetAttr(m, b, a8)
	a = m.M
	u = da
	goto aA
aB:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if bc == 0 {
		goto t
	}
	dd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[265])))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bf {
		d = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bf + 1
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[265])))
	d = df
	goto a
}
func Fn10605(m *base.Module) int32 {
	a := m.M
	var aw, b, K, c, D, ax, ay, az, aA, aB, L, E, aC, aD, aE, aF int32
	var aG, N, h, aH, aI, aJ, aK, aL, aM, O, i, aN, aO, aP, aQ, aR int32
	var aS, P, F, aT, aU, aV, aW, aX, Q, G, aY, aZ, a0, a1, a2, R int32
	var d, a3, a4, S, a5, a6, a7, a8, T, j, a9, ba, bb, bc, bd, be int32
	var U, e, bf, bg, V, bh, bi, bj, bk, W, k, bl, bm, bn, bo, bp int32
	var bq, X, f, br, bs, bt, bu, bv, bw, bx, Y, l, by, bz, bA, bB int32
	var bC, bD, Z, n, bE, bF, bG, bH, bI, bJ, aa, o, bK, bL, bM, bN int32
	var bO, bP, ab, p, bQ, bR, bS, bT, bU, bV, ac, q, bW, bX, bY, bZ int32
	var b0, b1, ad, r, b2, b3, b4, b5, b6, b7, ae, s, b8, b9, ca, cb int32
	var cc, cd, af, t, ce, cf, cg, ch, ci, cj, ag, u, ck, cl, cm, cn int32
	var co, cp, ah, v, cq, cr, cs, ct, cu, cv, ai, w, cw, cx, cy, cz int32
	var cA, cB, aj, x, cC, cD, cE, cF, cG, cH, ak, y, cI, cJ, cK, cL int32
	var cM, cN, al, z, cO, cP, cQ, cR, cS, cT, am, A, cU, cV, cW, cX int32
	var cY, cZ, an, B, c0, c1, c2, c3, c4, c5, ao, C, c6, c7, c8, c9 int32
	var da, db, ap, g, dc, dd, de, df, dg, dh, aq, ar, as, I, at, J int32
	var au, av, H int32
	var di int64
	aw = m.G0
	b = aw - 144
	m.G0 = b
	K = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		H = K
		goto b
	}
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[268])))
	aA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[269])))
	aB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[270])))
	L = Fn10619(m, b+124, b+128, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[271]))) = L
	if L == 0 {
		goto a
	}
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[268])))
	aF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[269])))
	aG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[270])))
	N = Fn10619(m, b+120, b+128, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[273]))) = N
	if N == 0 {
		goto a
	}
	h = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[277])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[278])))
	O = Fn10619(m, b+116, b+128, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[279]))) = O
	if O == 0 {
		goto a
	}
	i = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[268])))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[282])))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[283])))
	P = Fn10619(m, b+112, b+128, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[284]))) = P
	if P == 0 {
		goto a
	}
	F = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[268])))
	aW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[286])))
	aX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[287])))
	Q = Fn10619(m, b+108, b+128, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[288]))) = Q
	if Q == 0 {
		goto a
	}
	G = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[268])))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[290])))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[291])))
	R = Fn10619(m, b+104, b+128, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[292]))) = R
	if R == 0 {
		goto a
	}
	d = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[286])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[295])))
	T = Fn10619(m, b+100, b+128, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[296]))) = T
	if T == 0 {
		goto a
	}
	j = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[268])))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[282])))
	be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[299])))
	U = Fn10619(m, b+96, b+128, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[300]))) = U
	if U == 0 {
		goto a
	}
	e = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bg
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268])))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
	W = Fn10619(m, b+92, b+128, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303]))) = W
	if W == 0 {
		goto a
	}
	k = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[268])))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[282])))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[306])))
	X = Fn10619(m, b+88, b+128, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[307]))) = X
	if X == 0 {
		goto a
	}
	f = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[268])))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	Y = Fn10619(m, b+84, b+128, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312]))) = Y
	if Y == 0 {
		goto a
	}
	l = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[268])))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[282])))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[315])))
	Z = Fn10619(m, b+80, b+128, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[316]))) = Z
	if Z == 0 {
		goto a
	}
	n = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[268])))
	bI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[282])))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[315])))
	aa = Fn10619(m, b+76, b+128, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[318]))) = aa
	if aa == 0 {
		goto a
	}
	o = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[268])))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[282])))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[315])))
	ab = Fn10619(m, b+72, b+128, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[320]))) = ab
	if ab == 0 {
		goto a
	}
	p = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[268])))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[282])))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[315])))
	ac = Fn10619(m, b+68, b+128, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[322]))) = ac
	if ac == 0 {
		goto a
	}
	q = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[268])))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[282])))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[315])))
	ad = Fn10619(m, b+64, b+128, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[324]))) = ad
	if ad == 0 {
		goto a
	}
	r = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[268])))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[282])))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[315])))
	ae = Fn10619(m, b+60, b+128, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[326]))) = ae
	if ae == 0 {
		goto a
	}
	s = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[268])))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[282])))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[315])))
	af = Fn10619(m, b+56, b+128, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[328]))) = af
	if af == 0 {
		goto a
	}
	t = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[268])))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[282])))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[315])))
	ag = Fn10619(m, b+52, b+128, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[330]))) = ag
	if ag == 0 {
		goto a
	}
	u = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[268])))
	co = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[282])))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[333])))
	ah = Fn10619(m, b+48, b+128, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[334]))) = ah
	if ah == 0 {
		goto a
	}
	v = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[268])))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[282])))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[336])))
	ai = Fn10619(m, b+44, b+128, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[337]))) = ai
	if ai == 0 {
		goto a
	}
	w = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[268])))
	cA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[282])))
	cB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[336])))
	aj = Fn10619(m, b+40, b+128, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[340]))) = aj
	if aj == 0 {
		goto a
	}
	x = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[268])))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[282])))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[343])))
	ak = Fn10619(m, b+36, b+128, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[344]))) = ak
	if ak == 0 {
		goto a
	}
	y = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[268])))
	cM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[282])))
	cN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[347])))
	al = Fn10619(m, b+32, b+128, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[348]))) = al
	if al == 0 {
		goto a
	}
	z = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[268])))
	cS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[282])))
	cT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[351])))
	am = Fn10619(m, b+28, b+128, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[352]))) = am
	if am == 0 {
		goto a
	}
	A = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[268])))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[282])))
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[355])))
	an = Fn10619(m, b+24, b+128, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[356]))) = an
	if an == 0 {
		goto a
	}
	B = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[268])))
	c4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[282])))
	c5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[359])))
	ao = Fn10619(m, b+20, b+128, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[360]))) = ao
	if ao == 0 {
		goto a
	}
	C = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[268])))
	da = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[282])))
	db = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[363])))
	ap = Fn10619(m, b+16, b+128, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[364]))) = ap
	if ap == 0 {
		goto a
	}
	g = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dc
	di = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = di
	dd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = de
	df = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[268])))
	dg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[282])))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[368])))
	aq = Fn10619(m, b+12, b+128, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[369]))) = aq
	if aq == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		H = 0
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	I = 0
	if as == I {
		av = I
		goto c
	}
	H = I
b:
	m.G0 = b + 144
	return H
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = av
	goto b
a:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		H = K
		goto b
	}
	J = -1
	au = at + J
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		H = J
		goto b
	}
	av = J
	goto c
}
