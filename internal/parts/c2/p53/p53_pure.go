//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p52"
	"unsafe"
)

func Fn1485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, b, aq, bU, J, ar, W, as, X, at, Y, bV, bW, Z, au, aa int32
	var av, K, bX, bY, bZ, ab, b0, b1, aw, ac, ad, ax, b2, ay, az, ae int32
	var p, q, b3, b4, b5, b6, aA, aB, L, y, af, aC, b7, aD, aE, z int32
	var b8, b9, aF, aG, aH, aI, aJ, i, aK, e, ag, ah, aL, ai, aM, aN int32
	var ca, cb, cc, A, cd, ce, cf, cg, k, B, aO, ch, aj, ci, C, aP int32
	var aQ, cj, ck, cl, aR, d, cm, aS, cn, aT, co, cp, f, N, aU, cq int32
	var cr, ak, al, aV, aW, aX, aY, aZ, D, r, a0, c, a1, a2, a3, a4 int32
	var cs, ct, cu, cv, a5, a6, a7, a8, cw, cx, cy, cz, a9, ba, bb, cA int32
	var am, cB, E, bc, bd, cC, cD, cE, be, g, cF, bf, cG, bg, cH, cI int32
	var h, O, P, F, an, bh, bi, bj, bk, bl, bm, cJ, cK, ao, ap, bn int32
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
	aq = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	cQ = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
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
	ar = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 43876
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
	Fn1351(m, bS+43856, 576, bS+4081)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 43876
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
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	z = *(*int32)(unsafe.Add(a, uint32(aD+908596+aE<<2)+1300))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	b8 = m.Env.PyObject_Init(m, z, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	i = z
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = af
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
R:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto S
	}
	ag = 577
	ah = i
t:
	aL = m.G1
	Fn1351(m, aL+43856, ag, aL+4081)
	a = m.M
	o = ah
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
		ae = l2
		goto T
	}
	ac = l2
	ad = b + 72 + l2<<2
	ax = aw
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b2 == 0 {
		H = ac
		goto b
	}
	ay = ac + 1
	az = ax + -1
	if az != 0 {
		ac = ay
		ad = ad + 4
		ax = az
		goto U
	}
	ae = ay
T:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = ae
	q = b + 72 + ae<<2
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
	ab = 0
	b0 = m.G1
	b1 = Fn1453(m, l3, ar, b+56, ab, b+72, l2, J, b0+43876, ab)
	a = m.M
	if b1 < ab {
		goto d
	}
	goto v
q:
	if l2 != 2 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = 0
	bV = m.G1
	bW = Fn1453(m, l3, ar, b+56, Y, b+72, l2, J, bV+43876, Y)
	a = m.M
	if bW < Y {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
M:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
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
	ai = 0
	aM = 577
	aN = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4])))
	cb = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[5])))
	cc = m.Env.PyDict_SetItem(m, e, ca, cb)
	a = m.M
	if ai <= cc {
		goto ab
	}
	O = ai
	P = 0
	F = e
	an = aM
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
	Fn1351(m, bj+43856, an, bj+4081)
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
	aG = 576
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		ag = aG
		ah = aH
		goto t
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	ag = aG
	ah = aJ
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
	Fn1351(m, bC+43856, u, bC+4081)
	a = m.M
	bD = t
	goto y
m:
	t = 0
	u = 581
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
	Q = Fn1337(m, G, br, bs)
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
	u = 584
	goto a
ab:
	A = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	k = Fn1341(m, A+751924, cd, i, ce, cf, cg)
	a = m.M
	if k == 0 {
		O = ai
		P = 0
		F = e
		an = aM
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
	aj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[11])))
	ci = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ch, aj, ci)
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
	c = Fn1337(m, D, aZ, a0)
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
	am = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[13])))
	cB = *(*int32)(unsafe.Add(a, uint32(am)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cA, am, cB)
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
	an = 584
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
	aR = Fn1354(m, aj)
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
	Fn1351(m, a7+43856, 581, a7+4081)
	a = m.M
	bD = 0
	goto y
ak:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aV + 1
au:
	aW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aW + 1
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
	D = ak
	r = al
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
	u = 583
	goto a
ao:
	a9 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= a9 {
		ba = a9
		goto ap
	}
	t = c
	u = 583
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
	u = 584
	goto a
J:
	be = Fn1354(m, am)
	a = m.M
	if be != 0 {
		g = be
		goto G
	}
	t = c
	u = 584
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
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bn {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bn + 1
ax:
	bo = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bo + 1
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
	s = ap
	G = ao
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
func Fn5317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hM, b, bp, hN, ct, bq, br, cu, bs, cv, bt, cw, bu, cx, hO, hP int32
	var cy, aO, cz, am, hQ, bv, hR, bw, hS, aP, cA, bx, by, cB, bz, cC int32
	var bA, cD, aQ, cE, an, hT, cF, cG, hU, hV, hW, H, cH, bB, h, bC int32
	var cI, hX, bD, hY, ao, cJ, cK, hZ, h0, h1, cL, bE, z, h2, h3, aR int32
	var bF, cM, cN, cO, cP, cQ, cR, ap, X, cS, d, cT, cU, cV, cW, aS int32
	var bG, aq, cX, h4, bH, h5, ar, cY, cZ, h6, h7, h8, c0, bI, I, h9 int32
	var c1, ia, c2, ib, ic, J, c3, c4, c5, c6, c7, c8, id, bJ, ie, as int32
	var c9, da, ig, ih, ii, db, s, ij, dc, ik, dd, il, im, K, de, df int32
	var dg, in, L, dh, io, ip, bK, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var iq, bL, ir, at, dr, ds, is, it, iu, dt, t, iv, du, iw, dv, ix int32
	var iy, N, bM, dw, dx, iz, O, dy, iA, iB, bN, dz, dA, dB, dC, dD int32
	var dE, dF, c, dG, iC, iD, iE, dH, iF, dI, iG, iH, P, dJ, dK, dL int32
	var dM, iI, iJ, iK, iL, iM, dN, dO, iN, bO, iO, au, dP, dQ, iP, iQ int32
	var iR, dR, bP, A, iS, dS, iT, dT, iU, iV, Y, dU, iW, iX, aT, bQ int32
	var dV, dW, dX, dY, Z, av, dZ, d0, aw, d1, d2, d3, d4, d5, d6, bR int32
	var d7, d8, d9, iY, ea, iZ, eb, i0, i1, k, i, ec, i2, i3, aa, ed int32
	var bS, ee, ef, eg, aU, i4, eh, ei, Q, i5, ej, ek, i6, i7, el, e int32
	var em, i8, en, eo, R, bT, ep, eq, bU, i9, bV, B, ja, aV, bW, er int32
	var es, et, eu, ax, ev, ew, ex, ey, aW, aX, ez, eA, eB, eC, eD, eE int32
	var bX, eF, eG, eH, aY, jb, bY, S, jc, eI, bZ, eJ, b0, eK, jd, T int32
	var n, o, eL, je, eM, jf, eN, jg, jh, C, ji, D, eO, jj, jk, jl int32
	var E, eP, jm, jn, ab, eQ, eR, eS, eT, eU, eV, eW, eX, eY, b1, eZ int32
	var e0, e1, ay, az, aA, aB, e2, e3, aC, F, G, e4, aZ, e5, e6, e7 int32
	var e8, e9, a0, fa, fb, fc, fd, fe, ff, b2, b3, b4, ac, jo, fg, jp int32
	var fh, fi, fj, fk, fl, fm, fn, jq, fo, jr, fp, js, jt, ju, fq, jv int32
	var jw, jx, jy, l, fr, fs, ft, fu, jz, jA, jB, jC, jD, b5, fv, fw int32
	var jE, b6, fx, a1, fy, fz, fA, fB, aD, fC, fD, jF, jG, fE, jH, jI int32
	var jJ, jK, ad, fF, fG, fH, fI, jL, jM, b7, fJ, fK, fL, p, fM, b8 int32
	var jN, jO, q, fN, fO, fP, fQ, jP, jQ, jR, jS, fR, fS, fT, fU, fV int32
	var b9, fW, jT, jU, u, ca, fX, jV, jW, jX, jY, jZ, ae, aE, fY, fZ int32
	var cb, cc, f0, f1, aF, U, a2, a3, cd, f2, f3, f4, f5, f6, v, f7 int32
	var f8, j0, ce, j1, aG, f9, ga, j2, j3, j4, gb, cf, gc, V, j5, gd int32
	var j6, ge, j7, j8, j, gf, gg, gh, gi, gj, j9, ka, kb, gk, kc, cg int32
	var kd, aH, gl, gm, ke, kf, kg, gn, r, kh, gp, ki, gq, kj, kk, af int32
	var kl, km, ch, ci, gr, gs, gt, gu, aI, ag, gv, gw, cj, gx, gy, gz int32
	var gA, gB, gC, kn, ko, a4, ck, gD, gE, gF, gG, gH, ah, gI, gJ, kp int32
	var W, gK, kq, kr, cl, gL, gM, gN, gO, gP, gQ, gR, gS, cm, cn, gT int32
	var gU, gV, gW, gX, gY, a5, a6, a7, a8, co, f, g, gZ, g0, g1, g2 int32
	var g3, cp, cq, g4, cr, g5, g6, g7, g8, g9, a9, ba, bb, bc, ha, w int32
	var ai, x, y, aj, ak, al, bd, hb, hc, hd, he, be, hf, hg, hh, hi int32
	var bf, hj, hk, hl, hm, hn, aJ, aK, aL, aM, ho, hp, hq, hr, hs, ht int32
	var bg, hu, hv, bh, hw, hx, bi, hy, hz, bj, hA, hB, cs, bk, ks, kt int32
	var ku, bl, hC, hD, bm, hE, hF, bn, hG, hH, bo, hI, hJ, hK, aN int32
	var hL, kv, kw int64
	_, _, _, _, _ = hT, hW, jX, kb, ku
	hM = m.G0
	b = hM - 160
	m.G0 = b
	hL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hL
	bp = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hN
	kv = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kw
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto X
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq < 0 {
		goto i
	}
	if bq == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 83348
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 27185
	hT = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bg
	}
	cF = an + 6388
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cF
	if l2 < 3 {
		goto bi
	}
	cG = 4
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG
	hU = m.G10
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_Format(m, hV, an+122245, b)
	a = m.M
d:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bm == 0 {
		goto j
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hE {
		goto j
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hF
	if hF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
j:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bn == 0 {
		goto k
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hG {
		goto k
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hH
	if hH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
k:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bo == 0 {
		goto l
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hI {
		goto l
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hJ
	if hJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
l:
	hK = m.G1
	Fn4944(m, hK+83297, 1675, hK+3579)
	a = m.M
	aN = 0
e:
	m.G0 = b + 160
	return aN
i:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bl == 0 {
		goto d
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hC {
		goto d
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hD
	if hD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk + 83348
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk + 27185
	ks = m.G10
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_Format(m, kt, bk+122245, b+64)
	a = m.M
	goto i
b:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	h = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	cI = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[18])))
	bD = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[19])))
	hY = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hX, bD, hY)
	a = m.M
	if ao == bC {
		goto bk
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cJ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	z = ao
bm:
	h2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h3 = m.G27
	if h2 == h3 {
		goto bn
	}
	cQ = -2147483648
	cR = b + 100
	ap = z
	X = 0
bo:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	d = Fn4931(m, ap, cR, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	if X == cS {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto n
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		goto ac
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ac:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	if d != 0 {
		goto bp
	}
	bG = aS
ad:
	aq = 0
	w = bG
	ai = aq
	x = aq
	y = aq
	aj = aq
	ak = aq
	al = 1682
c:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bd == 0 {
		goto o
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hb {
		goto o
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hc
	if hc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
o:
	if y == 0 {
		goto p
	}
	hd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hd {
		goto p
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = he
	if he != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	be = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if be == 0 {
		goto q
	}
	hf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hf {
		goto q
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hg
	if hg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
q:
	if x == 0 {
		goto r
	}
	hh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hh {
		goto r
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hi
	if hi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bf == 0 {
		goto s
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hj {
		goto s
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hk
	if hk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
s:
	if w == 0 {
		goto t
	}
	hl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hl {
		goto t
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hm
	if hm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	hn = m.G1
	Fn4944(m, hn+83297, al, hn+3579)
	a = m.M
	aJ = ai
	aK = 0
	aL = aj
	aM = ak
bq:
	if aJ == 0 {
		goto u
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ho {
		goto u
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hp
	if hp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
u:
	if aL == 0 {
		goto v
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hq {
		goto v
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hr
	if hr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
v:
	if aM == 0 {
		goto w
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hs {
		goto w
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ht
	if ht != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
w:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bg == 0 {
		goto x
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hu {
		goto x
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hv
	if hv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
x:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bh == 0 {
		goto y
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hw {
		goto y
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hx
	if hx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
y:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bi == 0 {
		goto z
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hy {
		goto z
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hz
	if hz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
z:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bj == 0 {
		aN = aK
		goto e
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hA {
		aN = aK
		goto e
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hB
	if hB != 0 {
		aN = aK
		goto e
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aN = aK
	goto e
X:
	switch l2 + -3 {
	case 0:
		bx = 0
		goto ae
	case 1:
		goto br
	default:
		goto bf
	}
Y:
	hO = m.G1
	hP = Fn5146(m, l3, l1+l2<<2, b+96, b+128, l2, bq, hO+83348)
	a = m.M
	if hP < 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cy != 0 {
		am = cy
		goto bs
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cz {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cz + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aO
	am = aO
bs:
	if 2 < uint32(l2) {
		H = am
		goto b
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if hQ != 0 {
		goto bu
	}
	cs = l2
	goto m
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cx {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cx + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	goto Y
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cw {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cw + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	goto Z
ab:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cv {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cv + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	goto aa
be:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cu + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = br
	goto ab
bu:
	bv = l2 + 1
	if bv == 3 {
		H = am
		goto b
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b+128+bv<<2)))
	if hR == 0 {
		cs = bv
		goto m
	}
	bw = l2 + 2
	if bw == 3 {
		H = am
		goto b
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b+128+bw<<2)))
	if hS == 0 {
		cs = bw
		goto m
	}
	H = am
	goto b
ae:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cB {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cB + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cC {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cC + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cD {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cD + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	if bx != 0 {
		H = bx
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cE {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cE + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	H = aQ
	goto b
br:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cA {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cA + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aP
	bx = aP
	goto ae
bg:
	cF = an + 6849
	goto bh
bi:
	cG = 3
	goto bj
bp:
	cX = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[18])))
	bH = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[20])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, h4, bH, h5)
	a = m.M
	if ar == 0 {
		goto bE
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cY {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cY + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	I = ar
bG:
	h9 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[21])))
	ia = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if c2 == 0 {
		goto bH
	}
	ib = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, I, c1)
	a = m.M
	J = ib
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = J
	if J == 0 {
		cr = aS
		goto A
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c3 {
		goto af
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c4
	if c4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if H != J {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c7 + 1
bK:
	c8 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[18])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[22])))
	ie = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, id, bJ, ie)
	a = m.M
	if as == 0 {
		goto bL
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c9 {
		s = as
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = c9 + 1
	s = as
ah:
	ij = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[23])))
	ik = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if dd == 0 {
		goto bM
	}
	il = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, s, dc)
	a = m.M
	K = il
bN:
	de = 1685
	if K == 0 {
		cp = s
		cq = de
		goto B
	}
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < df {
		goto ai
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dg
	if dg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	in = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[24])))
	if L == 0 {
		do = K
		goto bO
	}
	dh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dh {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dh + 1
bP:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[25])))
	bK = m.Env.PyObject_VectorcallMethod(m, ip, b+96, int32(-2147483646), L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bK
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		goto aj
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dj
	if dj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dk {
		goto ak
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dl
	if dl != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	dm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dm {
		goto al
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dn
	if dn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	if bK != 0 {
		c = bK
		goto am
	}
	do = 0
bO:
	g7 = 0
	g8 = do
	g9 = de
bQ:
	a9 = g7
	ba = g8
	bb = 0
	bc = g9
C:
	ha = 0
	w = a9
	ai = d
	x = ba
	y = bb
	aj = ha
	ak = ha
	al = bc
	goto c
bk:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto an
	}
	hZ = m.G13
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_GivenExceptionMatches(m, cK, h0)
	a = m.M
	if h1 != 0 {
		goto bR
	}
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cL
	bG = cL
	goto ad
an:
	bE = Fn4947(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	if bE != 0 {
		z = bE
		goto bm
	}
	bG = 0
	goto ad
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bn:
	aR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cM {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cM + 1
bS:
	cN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cN {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cN + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aR
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cO {
		goto ao
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cP
	if cP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	cQ = 1
	cR = b + 96
	ap = aR
	X = bF
	goto bo
ap:
	g7 = g5
	g8 = 0
	g9 = g6
	goto bQ
A:
	g5 = cr
	g6 = 1684
	goto ap
bE:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto aq
	}
	h6 = m.G13
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_GivenExceptionMatches(m, cZ, h7)
	a = m.M
	if h8 != 0 {
		goto bU
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c0
	cr = c0
	goto A
aq:
	bI = Fn4947(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bI
	if bI == 0 {
		cr = aS
		goto A
	}
	I = bI
	goto bG
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bH:
	ic = m.Env.PyObject_GetAttr(m, I, c1)
	a = m.M
	J = ic
	goto bI
ar:
	g5 = 0
	g6 = 1685
	goto ap
B:
	g4 = 0
	a9 = g4
	ba = g4
	bb = cp
	bc = cq
	goto C
as:
	g3 = 0
	a9 = g3
	ba = g3
	bb = d
	bc = 1687
	goto C
am:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dG
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[26])))
	if iD == dG {
		goto at
	}
	iE = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[27])))
	iF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if dI == 0 {
		goto bV
	}
	iG = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, c, dH)
	a = m.M
	P = iG
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P
	dJ = 1689
	if P == 0 {
		co = dJ
		goto D
	}
	dK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dK {
		goto au
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dL
	if dL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
au:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dM
	iI = m.G5
	if P != iI {
		goto at
	}
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[28])))
	iL = m.G55
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	dN = 0
	Fn4979(m, iM, iK, dN, dN)
	a = m.M
	f = dM
	g = dJ
a:
	gZ = f
	g0 = 0
	g1 = g
bX:
	g2 = 0
	w = gZ
	ai = d
	x = g0
	y = g2
	aj = c
	ak = g2
	al = g1
	goto c
bJ:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dp + 1
bY:
	dq = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[18])))
	bL = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[22])))
	ir = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bL, ir)
	a = m.M
	if at == 0 {
		goto bZ
	}
	dr = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dr {
		t = at
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dr + 1
	t = at
av:
	iv = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[23])))
	iw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if dv == 0 {
		goto b0
	}
	ix = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, t, du)
	a = m.M
	N = ix
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = N
	bM = 1687
	if N != 0 {
		goto b2
	}
	a9 = 0
	ba = t
	bb = d
	bc = bM
	goto C
bL:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto b3
	}
	ig = m.G13
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, da, ih)
	a = m.M
	if ii == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	db = Fn4947(m, bJ)
	a = m.M
	if db == 0 {
		goto ar
	}
	s = db
	goto ah
bM:
	im = m.Env.PyObject_GetAttr(m, s, dc)
	a = m.M
	K = im
	goto bN
bZ:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto b4
	}
	is = m.G13
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, ds, it)
	a = m.M
	if iu == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	dt = Fn4947(m, bL)
	a = m.M
	if dt == 0 {
		goto as
	}
	t = dt
	goto av
b0:
	iy = m.Env.PyObject_GetAttr(m, t, du)
	a = m.M
	N = iy
	goto b1
b2:
	dw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dw {
		goto aw
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dx
	if dx != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	iz = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[24])))
	if O == 0 {
		cp = d
		cq = bM
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dy {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dy + 1
b5:
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[29])))
	bN = m.Env.PyObject_VectorcallMethod(m, iB, b+96, int32(-2147483645), O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bN
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dz {
		goto ax
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dA
	if dA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	dB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dB {
		goto ay
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dC
	if dC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dE {
		goto az
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dF
	if dF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
az:
	if bN == 0 {
		cp = dD
		cq = bM
		goto B
	}
	c = bN
	goto am
D:
	f = 0
	g = co
	goto a
at:
	dO = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[18])))
	bO = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[30])))
	iO = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, iN, bO, iO)
	a = m.M
	if au == 0 {
		goto b6
	}
	dP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dP {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dP + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = au
	A = au
b8:
	iS = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[31])))
	iT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if dT == 0 {
		goto b9
	}
	iU = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, h, dS)
	a = m.M
	Y = iU
ca:
	dU = 1690
	if Y == 0 {
		co = dU
		goto D
	}
	iW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iX = m.G27
	if iW == iX {
		goto cb
	}
	Z = 0
	av = A
	dZ = b + 96 | 4
	d0 = -2147483645
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	aw = Fn4931(m, av, dZ, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	if Z == 0 {
		goto E
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d1 {
		goto E
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d2
	if d2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	d3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d3 {
		goto aA
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d4
	if d4 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aA:
	d5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d5 {
		goto aB
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d6
	if d6 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aB:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bR
	if aw == bR {
		f = bR
		g = dU
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d7 {
		goto aC
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d8
	if d8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aC:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d9
	iY = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[32])))
	iZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if eb == d9 {
		goto cd
	}
	i0 = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, h, ea)
	a = m.M
	k = i0
ce:
	i = 1692
	if k == 0 {
		co = i
		goto D
	}
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ec {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ec + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	aa = m.Env.PyObject_VectorcallMethod(m, i3, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if ed < 1073741824 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
F:
	aU = 0
	if aa == aU {
		f = aU
		g = i
		goto a
	}
	i4 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[34])))
	Q = m.Env.X_PyType_Lookup(m, eh, ei)
	a = m.M
	if Q == 0 {
		goto ch
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(i5)+136))
	if ej != 0 {
		goto ci
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ek {
		e = Q
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ek + 1
	e = Q
aD:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = em
	i8 = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[35])))
	R = m.Env.X_PyType_Lookup(m, en, eo)
	a = m.M
	if R == em {
		goto cj
	}
	bT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(bT)+136))
	if ep != 0 {
		goto ck
	}
	eq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eq {
		bV = bT
		B = R
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eq + 1
	bV = bT
	B = R
aE:
	ja = m.G27
	if bV == ja {
		goto cl
	}
	ax = B
	ev = 0
	ew = b + 100
	ex = -2147483648
cm:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ev
	aW = Fn4931(m, ax, ew, ex)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aX == ey {
		goto G
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ez {
		goto G
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eA
	if eA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eB {
		goto aF
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eC
	if eC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	if aW == 0 {
		goto H
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eD {
		goto aG
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eE
	if eE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aG:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eF = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eF {
		goto aH
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eG
	if eG != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aH:
	eH = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	aY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(aY)+92))
	bY = jb
cn:
	S = *(*int32)(unsafe.Add(a, uint32(bY)))
	if S == 0 {
		goto co
	}
	jc = m.G5
	if S != jc {
		goto cp
	}
co:
	eI = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if eI != 0 {
		bY = eI
		goto cn
	}
	bZ = 0
	T = bZ
	n = bZ
	o = bZ
cq:
	eL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eL {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eL + 1
cr:
	je = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[27])))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if eN == 0 {
		goto cs
	}
	jg = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, c, eM)
	a = m.M
	C = jg
ct:
	if C != 0 {
		goto cu
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ay = 1694
	az = ji
	aA = h
	aB = 0
cv:
	if az == 0 {
		aC = ay
		F = aA
		G = aB
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e2 {
		aC = ay
		F = aA
		G = aB
		goto f
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e3
	if e3 != 0 {
		aC = ay
		F = aA
		G = aB
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aC = ay
	F = aA
	G = aB
f:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e4
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aZ == e4 {
		goto I
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e5 {
		goto I
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e6
	if e6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
I:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e7
	if F == e7 {
		goto J
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e8 {
		goto J
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e9
	if e9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a0 == 0 {
		goto K
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fa {
		goto K
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fb
	if fb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
K:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fc
	if G == fc {
		goto L
	}
	fd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fd {
		goto L
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fe
	if fe != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	ff = m.G1
	Fn4944(m, ff+83297, aC, ff+3579)
	a = m.M
	Fn5254(m, aY, b+152, b+148, b+156)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	ac = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if ac == 0 {
		goto M
	}
	jo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(jo)+64))
	if fg != 0 {
		goto cw
	}
	jp = m.Env.PyObject_Call(m, e, ac, int32(0))
	a = m.M
	l = jp
aI:
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fr {
		goto aJ
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fs
	if fs != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	ft = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ft {
		goto aK
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fu
	if fu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aK:
	if l == 0 {
		goto M
	}
	jz = m.G22
	if l == jz {
		goto aL
	}
	jA = m.G21
	if l == jA {
		goto aL
	}
	jB = m.G5
	if l != jB {
		goto cx
	}
aL:
	jC = m.G22
	b5 = base.B2i32(l == jC)
cy:
	fv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fv {
		goto aM
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fw
	if fw != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aM:
	if b5 < 0 {
		goto M
	}
	if b5 != 0 {
		goto cz
	}
	jE = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4969(m, jE, b2, b3, b4)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b6
M:
	fx = *(*int32)(unsafe.Add(a, uint32(aY)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = T
	if a1 == 0 {
		goto N
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fy {
		goto N
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fz
	if fz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
N:
	if n == 0 {
		goto O
	}
	fA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fA {
		goto O
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fB
	if fB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	aD = 0
	if o == aD {
		f = aD
		g = i
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fC {
		f = aD
		g = i
		goto a
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fD
	if fD != 0 {
		f = aD
		g = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = aD
	g = i
	goto a
bV:
	iH = m.Env.PyObject_GetAttr(m, c, dH)
	a = m.M
	P = iH
	goto bW
b6:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto aN
	}
	iP = m.G13
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, dQ, iQ)
	a = m.M
	if iR != 0 {
		goto cA
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dR
	f = dR
	g = 1690
	goto a
aN:
	bP = Fn4947(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bP
	if bP != 0 {
		A = bP
		goto b8
	}
	f = 0
	g = 1690
	goto a
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
b9:
	iV = m.Env.PyObject_GetAttr(m, h, dS)
	a = m.M
	Y = iV
	goto ca
cb:
	aT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dV {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dV + 1
cB:
	dW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dW {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dW + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aT
	dX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dX {
		goto aO
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dY
	if dY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aO:
	Z = bQ
	av = aT
	dZ = b + 96
	d0 = 4
	goto cc
cd:
	i1 = m.Env.PyObject_GetAttr(m, h, ea)
	a = m.M
	k = i1
	goto ce
cg:
	bS = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS == 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ef = bS
cE:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eg
	if eg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto F
cD:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ee {
		goto F
	}
	ef = ee
	goto cE
ci:
	el = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, Q, aa, eh)
	a = m.M
	if el == 0 {
		f = aU
		g = i
		goto a
	}
	e = el
	goto aD
ch:
	i6 = m.G4
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	m.Env.PyErr_SetObject(m, i7, ei)
	a = m.M
	f = aU
	g = i
	goto a
g:
	w = a5
	ai = d
	x = a6
	y = 0
	aj = c
	ak = a7
	al = a8
	goto c
aP:
	gY = 0
	a5 = gY
	a6 = gY
	a7 = gW
	a8 = gX
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fM {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fM + 1
cF:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b8
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	q = m.Env.PyObject_VectorcallMethod(m, jO, b+96, int32(-2147483647), b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto aQ
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aQ:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fP
	fQ = 1702
	if q == fP {
		cm = b8
		cn = fQ
		goto P
	}
	jP = m.G22
	if q == jP {
		goto aR
	}
	jQ = m.G21
	if q == jQ {
		goto aR
	}
	jR = m.G5
	if q != jR {
		goto cG
	}
aR:
	jS = m.G22
	fT = base.B2i32(q == jS)
cH:
	fU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fU {
		goto aS
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fV
	if fV != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aS:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
	if fT == b9 {
		goto cI
	}
	v = p
cJ:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f7
	f8 = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[18])))
	ce = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[37])))
	j1 = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, j0, ce, j1)
	a = m.M
	if aG == f7 {
		goto cK
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f9 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = f9 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aG
	V = aG
cM:
	j5 = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[38])))
	j6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(j6)+72))
	if ge == 0 {
		goto cN
	}
	j7 = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, V, gd)
	a = m.M
	j = j7
cO:
	gf = 1705
	if j == 0 {
		gW = v
		gX = gf
		goto aP
	}
	gg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gg {
		goto aT
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gh
	if gh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aT:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gi
	if v != 0 {
		goto cP
	}
	gj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gj + 84287
	j9 = m.G41
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_Format(m, ka, gj+8717, b+48)
	a = m.M
	gZ = gi
	g0 = j
	g1 = 1707
	goto bX
cz:
	Fn4894(m, b2)
	a = m.M
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fL
	Fn4894(m, b3)
	a = m.M
	Fn4894(m, b4)
	a = m.M
	Fn5258(m, aY, n, T, o)
	a = m.M
	p = fL
	goto h
H:
	b7 = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fJ {
		f = b7
		g = i
		goto a
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fK
	if fK != 0 {
		f = b7
		g = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = b7
	g = i
	goto a
cj:
	jL = m.G4
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	m.Env.PyErr_SetObject(m, jM, eo)
	a = m.M
	goto H
ck:
	bU = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, R, aa, en)
	a = m.M
	if bU == 0 {
		goto H
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bV = i9
	B = bU
	goto aE
cl:
	aV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	bW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	er = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < er {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = er + 1
cQ:
	es = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < es {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = es + 1
cR:
	et = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < et {
		goto aU
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eu
	if eu != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aU:
	ax = bW
	ev = aV
	ew = b + 96
	ex = 1
	goto cm
cp:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eJ + 1
cS:
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eK {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eK + 1
cT:
	jd = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	T = S
	n = b0
	o = jd
	goto cq
cs:
	jh = m.Env.PyObject_GetAttr(m, c, eM)
	a = m.M
	C = jh
	goto ct
Q:
	fF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fF {
		goto aV
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fG
	if fG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aV:
	if ad == 0 {
		gW = ab
		gX = i
		goto aP
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if fH <= 1073741823 {
		goto cU
	}
	p = ab
	goto h
cV:
	jF = m.G1
	jG = m.Env.Py_EnterRecursiveCall(m, jF+12537)
	a = m.M
	if jG != 0 {
		goto aW
	}
	fE = m.T0[fp].(func(*base.Module, int32, int32, int32) int32)(m, e, fo, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fE != 0 {
		ad = fE
		goto Q
	}
	jH = m.Env.PyErr_Occurred(m)
	a = m.M
	if jH != 0 {
		goto aW
	}
	jI = m.G1
	jJ = m.G16
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	m.Env.PyErr_SetString(m, jK, jI+50997)
	a = m.M
aW:
	ad = 0
	goto Q
cw:
	jt = m.G1
	ju = m.Env.Py_EnterRecursiveCall(m, jt+12537)
	a = m.M
	if ju != 0 {
		goto aX
	}
	fq = m.T0[fg].(func(*base.Module, int32, int32, int32) int32)(m, e, ac, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fq != 0 {
		l = fq
		goto aI
	}
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv != 0 {
		goto aX
	}
	jw = m.G1
	jx = m.G16
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	m.Env.PyErr_SetString(m, jy, jw+50997)
	a = m.M
aX:
	l = 0
	goto aI
cW:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fh
	if n == fh {
		goto R
	}
	fi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fi {
		goto R
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fj
	if fj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	if T == 0 {
		goto S
	}
	fk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fk {
		goto S
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fl
	if fl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
S:
	if o == 0 {
		goto T
	}
	fm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fm {
		goto T
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fn
	if fn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	jq = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[39])))
	jr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jr)+64))
	if fp != 0 {
		goto cV
	}
	js = m.Env.PyObject_Call(m, e, fo, int32(0))
	a = m.M
	ad = js
	goto Q
cu:
	D = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = D
	if D == 0 {
		aC = 1695
		F = h
		G = C
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eO + 1
cX:
	jj = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(jj))) = c
	jk = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	jl = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	if E == 0 {
		eZ = D
		e0 = h
		e1 = C
		goto cY
	}
	eP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eP {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = eP + 1
cZ:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[41])))
	ab = m.Env.PyObject_VectorcallMethod(m, jn, b+96, int32(-2147483645), E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eQ {
		goto aY
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eR
	if eR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aY:
	eS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eS {
		goto aZ
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eT
	if eT != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aZ:
	eU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eU {
		goto a0
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eV
	if eV != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a0:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		goto a1
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eY
	if eY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a1:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b1
	if ab != 0 {
		goto cW
	}
	eZ = eW
	e0 = b1
	e1 = b1
cY:
	ay = 1693
	az = eZ
	aA = e0
	aB = e1
	goto cv
cx:
	jD = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	b5 = jD
	goto cy
cU:
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fI
	if fI != 0 {
		p = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	p = ab
	goto h
a2:
	w = gT
	ai = d
	x = gU
	y = 0
	aj = c
	ak = p
	al = gV
	goto c
P:
	gT = cm
	gU = 0
	gV = cn
	goto a2
cG:
	fR = 0
	fS = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if fS < fR {
		cm = fR
		cn = fQ
		goto P
	}
	fT = fS
	goto cH
cI:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fW
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[42])))
	u = Fn4925(m, jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	ca = 1703
	if u == fW {
		cm = b9
		cn = ca
		goto P
	}
	if p == 0 {
		fX = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fX + 84287
		jV = m.G41
		jW = *(*int32)(unsafe.Add(a, uint32(jV)))
		jX = m.Env.PyErr_Format(m, jW, fX+8717, b+32)
		a = m.M
		f = 0
		g = ca
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jZ = m.G27
	if jY == jZ {
		goto c0
	}
	aF = 0
	U = u
	a2 = -2147483646
	a3 = eH
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	cd = Fn4931(m, U, a3, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cd
	Fn4894(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f2 {
		goto a3
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f3
	if f3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a3:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f4
	if cd != 0 {
		goto c1
	}
	gT = 0
	gU = f4
	gV = ca
	goto a2
c0:
	ae = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fY {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fY + 1
c2:
	fZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fZ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fZ + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ae
	cb = 3
	cc = b + 96
	f0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f0 {
		aF = aE
		U = ae
		a2 = cb
		a3 = cc
		goto U
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f1
	if f1 != 0 {
		aF = aE
		U = ae
		a2 = cb
		a3 = cc
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	aF = aE
	U = ae
	a2 = cb
	a3 = cc
	goto U
c1:
	f5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f5 {
		goto a4
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f6
	if f6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	v = cd
	goto cJ
cK:
	ga = m.Env.PyErr_Occurred(m)
	a = m.M
	if ga == 0 {
		goto a5
	}
	j2 = m.G13
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_GivenExceptionMatches(m, ga, j3)
	a = m.M
	if j4 != 0 {
		goto c4
	}
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gb
	gc = gb
c5:
	a5 = gc
	a6 = 0
	a7 = v
	a8 = 1705
	goto g
a5:
	cf = Fn4947(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf
	if cf != 0 {
		V = cf
		goto cM
	}
	gc = 0
	goto c5
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
cN:
	j8 = m.Env.PyObject_GetAttr(m, V, gd)
	a = m.M
	j = j8
	goto cO
cP:
	gk = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[18])))
	cg = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[43])))
	kd = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, kc, cg, kd)
	a = m.M
	if aH == 0 {
		goto c6
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gl {
		r = aH
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gl + 1
	r = aH
a6:
	kh = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[44])))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if gq == 0 {
		goto c7
	}
	kj = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, c, gp)
	a = m.M
	af = kj
c8:
	if af != 0 {
		goto c9
	}
	w = r
	ai = d
	x = j
	y = 0
	aj = c
	ak = v
	al = 1708
	goto c
V:
	a5 = 0
	a6 = j
	a7 = v
	a8 = 1708
	goto g
c6:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto da
	}
	ke = m.G13
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_GivenExceptionMatches(m, gm, kf)
	a = m.M
	if kg == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	gn = Fn4947(m, cg)
	a = m.M
	if gn == 0 {
		goto V
	}
	r = gn
	goto a6
c7:
	kk = m.Env.PyObject_GetAttr(m, c, gp)
	a = m.M
	af = kk
	goto c8
c9:
	kl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	km = m.G27
	if kl == km {
		goto db
	}
	aI = r
	ag = 0
	gv = -2147483647
	gw = eH
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	cj = Fn4931(m, aI, gw, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cj
	if ag == 0 {
		goto W
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gx {
		goto W
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gy
	if gy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
W:
	gz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gz {
		goto a7
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gA
	if gA != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a7:
	gB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gB {
		goto a8
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gC
	if gC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a8:
	if cj == 0 {
		goto V
	}
	kn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ko = m.G27
	if kn == ko {
		goto dd
	}
	gH = -2147483646
	ah = j
	gI = 0
	gJ = b + 96 | 4
de:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gI
	kp = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[45])))
	if W == 0 {
		gS = ah
		goto df
	}
	gK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gK {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gK + 1
dg:
	kq = m.Env.PyObject_Vectorcall(m, ah, gJ, gH, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4894(m, kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gL {
		goto a9
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gM
	if gM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gN {
		goto ba
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gO
	if gO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ba:
	gP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gP {
		goto bb
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gQ
	if gQ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bb:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if gR != 0 {
		goto dh
	}
	gS = 0
df:
	a5 = 0
	a6 = gS
	a7 = v
	a8 = gf
	goto g
db:
	ch = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gr {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gr + 1
di:
	gs = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gs {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gs + 1
dj:
	gt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gt {
		goto bc
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gu
	if gu != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bc:
	aI = ch
	ag = ci
	gv = 2
	gw = b + 96
	goto dc
dd:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a4
	ck = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gD {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gD + 1
dk:
	gE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gE {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gE + 1
dl:
	gF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gF {
		goto bd
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gG
	if gG != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bd:
	gH = 3
	ah = ck
	gI = a4
	gJ = b + 96
	goto de
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aJ = d
	aK = gR
	aL = c
	aM = v
	goto bq
}
func Fn5318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ht, b, aM, hu, cw, bs, bt, cx, bu, cy, bv, cz, bw, cA, bx, cB int32
	var by, cC, hv, hw, cD, aN, cE, ae, cF, hx, cG, hy, cH, af, hz, bz int32
	var hA, bA, hB, bB, hC, bC, aO, cI, cJ, aP, cK, bD, bE, bF, cL, bG int32
	var cM, bH, cN, bI, cO, aQ, cP, bJ, hD, cQ, hE, cR, au, hF, cS, cT int32
	var hG, hH, hI, z, L, cU, cV, bK, j, bL, cW, hJ, bM, hK, av, cX int32
	var cY, hL, hM, hN, aR, bN, bO, A, hO, hP, aS, aT, cZ, c0, c1, c2 int32
	var c3, ag, aw, c4, c5, d, c6, c7, bP, c8, c9, da, db, hQ, bQ, hR int32
	var ax, dc, dd, hS, hT, hU, de, w, hV, df, hW, dg, hX, hY, N, bR int32
	var dh, di, dj, dk, dl, hZ, B, dm, h0, h1, bS, dn, do, dp, dq, dr int32
	var ds, dt, du, h2, O, dv, h3, h4, bT, dw, dx, dy, dz, dA, c, dB int32
	var h5, h6, h7, dC, h8, dD, h9, ia, P, dE, dF, dG, dH, ib, ic, id int32
	var ie, ig, dI, dJ, ih, bU, ii, ay, dK, dL, ij, ik, il, dM, bV, C int32
	var im, dN, in, dO, io, ip, ah, iq, ir, aU, bW, dP, dQ, dR, dS, az int32
	var ai, dT, dU, aA, dV, dW, dX, dY, dZ, d0, d1, bX, d2, d3, d4, is int32
	var d5, it, d6, iu, iv, o, n, d7, iw, ix, aj, d8, bY, d9, ea, eb int32
	var aV, iy, ec, ed, Q, iz, ee, ef, iA, iB, eg, i, eh, iC, ei, ej int32
	var R, bZ, ek, el, b0, iD, D, b1, iE, aW, b2, em, en, eo, ep, eq int32
	var aB, er, es, et, aX, aY, eu, ev, ew, ex, ey, ez, b3, eA, eB, eC int32
	var aZ, iF, b4, S, iG, eD, b5, eE, b6, eF, iH, T, r, s, eG, iI int32
	var eH, iJ, eI, iK, iL, x, U, eJ, iM, iN, iO, E, eK, iP, iQ, ak int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var iR, e1, iS, e2, iT, a0, e3, e4, V, a1, e5, e6, F, aC, a2, e7 int32
	var e8, e9, fa, fb, b7, b8, b9, al, iU, fc, iV, iW, iX, fd, iY, iZ int32
	var i0, i1, p, fe, ff, fg, fh, i2, i3, i4, i5, i6, ca, fi, fj, i7 int32
	var cb, fk, a3, fl, fm, fn, fo, aD, fp, fq, i8, i9, fr, ja, jb, jc int32
	var jd, am, fs, ft, fu, fv, je, jf, cc, fw, fx, fy, k, fz, cd, jg int32
	var jh, t, fA, fB, fC, fD, ji, jj, jk, jl, fE, fF, fG, fH, fI, ce int32
	var fJ, jm, jn, y, cf, fK, jo, jp, jq, jr, js, an, aE, fL, fM, cg int32
	var ch, fN, fO, W, aF, a4, a5, ci, fP, fQ, fR, fS, fT, q, fU, fV int32
	var jt, cj, ju, aG, fW, fX, jv, jw, jx, fY, ck, X, jy, fZ, jz, f0 int32
	var jA, jB, l, f1, f2, f3, f4, jC, jD, jE, f5, jF, cl, jG, aH, f6 int32
	var f7, jH, jI, jJ, f8, u, jK, f9, jL, ga, jM, jN, ao, gb, jO, jP int32
	var cm, cn, gc, gd, ge, gf, aI, ap, gg, gh, co, gi, gj, gk, gl, gm int32
	var gn, jQ, jR, a6, cp, gp, gq, gr, gs, gt, aq, gu, gv, jS, Y, gw int32
	var jT, jU, cq, gx, gy, gz, gA, gB, gC, aJ, gD, cr, cs, ct, cu, gE int32
	var gF, G, H, I, J, K, gG, gH, a7, a8, a9, ba, gI, e, f, g int32
	var h, Z, aa, ab, ac, ad, bb, gJ, gK, gL, gM, gN, aK, gO, bc, gP int32
	var gQ, bd, gR, gS, gT, gU, gV, ar, as, at, v, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, be, g4, g5, bf, g6, g7, bg, g8, g9, bh, ha, hb, bi int32
	var hc, hd, bj, he, hf, bk, bl, jV, jW, jX, bm, hg, hh, bn, hi, hj int32
	var bo, hk, hl, bp, hm, hn, bq, ho, hp, br, hq, hr, hs, aL int32
	var cv, jY, jZ, j0 int64
	_, _, _, _, _ = hF, hI, jq, jE, jX
	ht = m.G0
	b = ht - 176
	m.G0 = b
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cv
	aM = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hu
	jY = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j0
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto V
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs < 0 {
		goto j
	}
	if bs == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto a8
	default:
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 77040
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 27185
	hF = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto ba
	}
	cS = au + 6388
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	if l2 < 4 {
		goto bc
	}
	cT = 6
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT
	hG = m.G10
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_Format(m, hH, au+122245, b)
	a = m.M
e:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bn == 0 {
		goto k
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hi {
		goto k
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hj
	if hj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
k:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bo == 0 {
		goto l
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hk {
		goto l
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hl
	if hl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
l:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bp == 0 {
		goto m
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hm {
		goto m
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hn
	if hn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
m:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bq == 0 {
		goto n
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ho {
		goto n
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hp
	if hp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if br == 0 {
		goto o
	}
	hq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hq {
		goto o
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hr
	if hr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
o:
	hs = m.G1
	Fn4944(m, hs+76989, 1711, hs+3579)
	a = m.M
	aL = 0
f:
	m.G0 = b + 176
	return aL
j:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bm == 0 {
		goto e
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hg {
		goto e
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hh
	if hh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl + 77040
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl + 27185
	jV = m.G10
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.Env.PyErr_Format(m, jW, bl+122245, b+64)
	a = m.M
	goto j
b:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bL
	cW = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[18])))
	bM = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[19])))
	hK = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hJ, bM, hK)
	a = m.M
	if av == bL {
		goto be
	}
	cX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cX {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cX + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = av
	A = av
bg:
	hO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hP = m.G27
	if hO == hP {
		goto bh
	}
	c3 = b + 100
	ag = 0
	aw = A
	c4 = -2147483648
bi:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	d = Fn4931(m, aw, c3, c4)
	a = m.M
	if ag == c5 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		goto p
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c7
	if c7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bP
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c8 {
		goto ac
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c9
	if c9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if d != 0 {
		goto bj
	}
	da = 0
	e = da
	f = bP
	g = da
	h = 1724
a:
	Z = e
	aa = f
	ab = 0
	ac = g
	ad = h
c:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bb == 0 {
		goto q
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gJ {
		goto q
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gK
	if gK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
q:
	gL = ac
	gM = Z
	gN = aa
	aK = ab
	gO = ad
bk:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bc == 0 {
		goto r
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gP {
		goto r
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gQ
	if gQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
r:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bd == 0 {
		goto s
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gR {
		goto s
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gS
	if gS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
s:
	if aK == 0 {
		goto t
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gT {
		goto t
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gU
	if gU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
t:
	gV = m.G1
	Fn4944(m, gV+76989, gO, gV+3579)
	a = m.M
	ar = gL
	as = gM
	at = gN
	v = 0
ad:
	if as == 0 {
		goto u
	}
	gW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gW {
		goto u
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gX
	if gX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	if at == 0 {
		goto v
	}
	gY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gY {
		goto v
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gZ
	if gZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	if ar == 0 {
		goto w
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < g0 {
		goto w
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = g1
	if g1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g2 {
		goto x
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g3
	if g3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	be = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if be == 0 {
		goto y
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g4 {
		goto y
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = g5
	if g5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
y:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bf == 0 {
		goto z
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g6 {
		goto z
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g7
	if g7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
z:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bg == 0 {
		goto A
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < g8 {
		goto A
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = g9
	if g9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
A:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bh == 0 {
		goto B
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ha {
		goto B
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hb
	if hb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
B:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bi == 0 {
		goto C
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hc {
		goto C
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hd
	if hd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
C:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bj == 0 {
		aL = v
		goto f
	}
	he = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < he {
		aL = v
		goto f
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hf
	if hf != 0 {
		aL = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aL = v
	goto f
V:
	bC = 0
	switch l2 + -4 {
	case 0:
		bD = bC
		bE = bC
		goto ae
	case 1:
		cJ = bC
		goto af
	case 2:
		goto bl
	default:
		goto a9
	}
W:
	hv = m.G1
	hw = Fn5146(m, l3, l1+l2<<2, b+96, b+128, l2, bs, hv+77040)
	a = m.M
	if hw < 0 {
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cD != 0 {
		ae = cD
		goto bm
	}
	aN = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cE {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cE + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	ae = aN
bm:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cF != 0 {
		af = cF
		goto bo
	}
	hx = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < cG {
		goto bp
	}
	hy = m.G5
	*(*int32)(unsafe.Add(a, uint32(hy))) = cG + 1
bp:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cH
	af = cH
bo:
	if 3 < uint32(l2) {
		z = ae
		L = af
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if hz != 0 {
		goto bq
	}
	bk = l2
	goto g
X:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cC + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	goto W
Y:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cB {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cB + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	goto X
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cA {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cA + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bw
	goto Y
aa:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cz {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cz + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	goto Z
ab:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cy {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cy + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bu
	goto aa
a8:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cx {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cx + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	goto ab
bq:
	bz = l2 + 1
	if bz == 4 {
		z = ae
		L = af
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b+128+bz<<2)))
	if hA == 0 {
		bk = bz
		goto g
	}
	bA = l2 + 2
	if bA == 4 {
		z = ae
		L = af
		goto b
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b+128+bA<<2)))
	if hB == 0 {
		bk = bA
		goto g
	}
	bB = l2 + 3
	if bB == 4 {
		z = ae
		L = af
		goto b
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b+128+bB<<2)))
	if hC == 0 {
		bk = bB
		goto g
	}
	z = ae
	L = af
	goto b
ae:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cL {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cL + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cM {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cM + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cN {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cN + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cO {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cO + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	if bD != 0 {
		bJ = bD
		goto bB
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cP {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cP + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	bJ = aQ
bB:
	if bE != 0 {
		z = bJ
		L = bE
		goto b
	}
	hD = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < cQ {
		goto bD
	}
	hE = m.G5
	*(*int32)(unsafe.Add(a, uint32(hE))) = cQ + 1
bD:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cR
	z = bJ
	L = cR
	goto b
af:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cK {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cK + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	bD = aP
	bE = cJ
	goto ae
bl:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cI {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cI + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aO
	cJ = aO
	goto af
ba:
	cS = au + 6849
	goto bb
bc:
	cT = 4
	goto bd
be:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto ag
	}
	hL = m.G13
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_GivenExceptionMatches(m, cY, hM)
	a = m.M
	if hN != 0 {
		goto bG
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aR
	e = aR
	f = aR
	g = aR
	h = 1724
	goto a
ag:
	bN = Fn4947(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bN
	if bN != 0 {
		A = bN
		goto bg
	}
	bO = 0
	e = bO
	f = bO
	g = bO
	h = 1724
	goto a
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bh:
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cZ {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cZ + 1
bH:
	c0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < c0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = c0 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aT
	c1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c1 {
		goto ah
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c2
	if c2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	c3 = b + 96
	ag = aS
	aw = aT
	c4 = 1
	goto bi
bj:
	db = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[18])))
	bQ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[20])))
	hR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hQ, bQ, hR)
	a = m.M
	if ax == 0 {
		goto bJ
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dc {
		w = ax
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dc + 1
	w = ax
ai:
	hV = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[21])))
	hW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if dg == 0 {
		goto bK
	}
	hX = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, w, df)
	a = m.M
	N = hX
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	if N != 0 {
		goto bM
	}
	bR = 0
	G = bR
	H = bR
	I = bR
	J = w
	K = 1726
d:
	gG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gG {
		a7 = G
		a8 = H
		a9 = I
		ba = K
		goto D
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gH
	if gH != 0 {
		a7 = G
		a8 = H
		a9 = I
		ba = K
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	a7 = G
	a8 = H
	a9 = I
	ba = K
D:
	Z = d
	aa = a8
	ab = a9
	ac = a7
	ad = ba
	goto c
aj:
	e = d
	f = bP
	g = 0
	h = 1726
	goto a
bJ:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bN
	}
	hS = m.G13
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_GivenExceptionMatches(m, dd, hT)
	a = m.M
	if hU == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	de = Fn4947(m, bQ)
	a = m.M
	if de == 0 {
		goto aj
	}
	w = de
	goto ai
bK:
	hY = m.Env.PyObject_GetAttr(m, w, df)
	a = m.M
	N = hY
	goto bL
ak:
	e = d
	f = c
	g = 0
	h = gI
	goto a
al:
	Z = d
	aa = c
	ab = 0
	ac = q
	ad = 1747
	goto c
bM:
	dh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dh {
		goto am
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = di
	if di != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	dj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dj {
		goto an
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dk
	if dk != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if z != N {
		goto bO
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dl + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	hZ = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	if B == 0 {
		ds = d
		goto bQ
	}
	dm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dm {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dm + 1
bR:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[25])))
	bS = m.Env.PyObject_VectorcallMethod(m, h1, b+96, int32(-2147483646), B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bS
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	if do != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	dp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dp {
		goto ap
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dq
	if dq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dr
	if bS != 0 {
		c = bS
		goto aq
	}
	ds = dr
bQ:
	dt = 0
	cr = dt
	cs = dt
	ct = ds
	cu = 1727
bS:
	gE = 0
	if ct != 0 {
		G = cr
		H = cs
		I = gE
		J = ct
		K = cu
		goto d
	}
	a7 = cr
	a8 = cs
	a9 = gE
	ba = cu
	goto D
ar:
	G = q
	H = c
	I = 0
	J = l
	K = 1751
	goto d
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gF {
		ar = q
		as = d
		at = c
		v = aJ
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gF + 1
	ar = q
	as = d
	at = c
	v = aJ
	goto ad
aq:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dB
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[26])))
	if h6 == dB {
		goto as
	}
	h7 = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[27])))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if dD == 0 {
		goto bU
	}
	h9 = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	P = h9
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = P
	dE = 1731
	if P == 0 {
		gI = dE
		goto ak
	}
	dF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dF {
		goto at
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dG
	if dG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dH
	ib = m.G5
	if P != ib {
		goto as
	}
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[28])))
	ie = m.G55
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	dI = 0
	Fn4979(m, ig, id, dI, dI)
	a = m.M
	e = d
	f = c
	g = dH
	h = dE
	goto a
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < du {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = du + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	h2 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[24])))
	if O == 0 {
		goto bX
	}
	dv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dv {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dv + 1
bY:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[29])))
	bT = m.Env.PyObject_VectorcallMethod(m, h4, b+96, int32(-2147483645), O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bT
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dw {
		goto au
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dx
	if dx != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dy {
		goto av
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dz
	if dz != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
av:
	if bT != 0 {
		c = bT
		goto aq
	}
bX:
	dA = 0
	e = d
	f = dA
	g = dA
	h = 1729
	goto a
as:
	dJ = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[18])))
	bU = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[30])))
	ii = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, ih, bU, ii)
	a = m.M
	if ay == 0 {
		goto bZ
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dK {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dK + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ay
	C = ay
b1:
	im = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[31])))
	in = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if dO == 0 {
		goto b2
	}
	io = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, j, dN)
	a = m.M
	ah = io
b3:
	if ah != 0 {
		goto b4
	}
	e = d
	f = c
	g = 0
	h = 1732
	goto a
bU:
	ia = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	P = ia
	goto bV
b5:
	d2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d2 {
		goto aw
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d3
	if d3 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aw:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d4
	is = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[32])))
	it = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if d6 == d4 {
		goto b6
	}
	iu = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, j, d5)
	a = m.M
	o = iu
b7:
	n = 1734
	if o == 0 {
		gI = n
		goto ak
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d7 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d7 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	aj = m.Env.PyObject_VectorcallMethod(m, ix, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aj
	d8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if d8 < 1073741824 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
E:
	aV = 0
	if aj == aV {
		e = d
		f = c
		g = aV
		h = n
		goto a
	}
	iy = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[34])))
	Q = m.Env.X_PyType_Lookup(m, ec, ed)
	a = m.M
	if Q == 0 {
		goto ca
	}
	iz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(iz)+136))
	if ee != 0 {
		goto cb
	}
	ef = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ef {
		i = Q
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ef + 1
	i = Q
ax:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eh
	iC = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[35])))
	R = m.Env.X_PyType_Lookup(m, ei, ej)
	a = m.M
	if R == eh {
		goto cc
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(bZ)+136))
	if ek != 0 {
		goto cd
	}
	el = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < el {
		D = R
		b1 = bZ
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = el + 1
	D = R
	b1 = bZ
ay:
	iE = m.G27
	if b1 == iE {
		goto ce
	}
	eq = 0
	aB = D
	er = b + 100
	es = -2147483648
cf:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eq
	aX = Fn4931(m, aB, er, es)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aY == et {
		goto F
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eu {
		goto F
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ev
	if ev != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ew {
		goto az
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ex
	if ex != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
az:
	if aX == 0 {
		goto G
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ey {
		goto aA
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ez
	if ez != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aA:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	eA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eA {
		goto aB
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = eB
	if eB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aB:
	eC = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	b4 = iF
cg:
	S = *(*int32)(unsafe.Add(a, uint32(b4)))
	if S == 0 {
		goto ch
	}
	iG = m.G5
	if S != iG {
		goto ci
	}
ch:
	eD = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if eD != 0 {
		b4 = eD
		goto cg
	}
	b5 = 0
	T = b5
	r = b5
	s = b5
cj:
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eG {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eG + 1
ck:
	iI = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[27])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if eI == 0 {
		goto cl
	}
	iK = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, c, eH)
	a = m.M
	x = iK
cm:
	if x != 0 {
		goto cn
	}
	V = 1736
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a1 == 0 {
		F = j
		aC = V
		goto h
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e5 {
		F = j
		aC = V
		goto h
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e6
	if e6 != 0 {
		F = j
		aC = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	F = j
	aC = V
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a2 == 0 {
		goto I
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e7 {
		goto I
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e8
	if e8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
I:
	if F == 0 {
		goto J
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e9 {
		goto J
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fa
	if fa != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	fb = m.G1
	Fn4944(m, fb+76989, aC, fb+3579)
	a = m.M
	Fn5254(m, aZ, b+168, b+164, b+172)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
	al = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if al == 0 {
		goto K
	}
	iU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(iU)+64))
	if fc != 0 {
		goto co
	}
	iV = m.Env.PyObject_Call(m, i, al, int32(0))
	a = m.M
	p = iV
aC:
	fe = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fe {
		goto aD
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ff
	if ff != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	fg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fg {
		goto aE
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fh
	if fh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aE:
	if p == 0 {
		goto K
	}
	i2 = m.G22
	if p == i2 {
		goto aF
	}
	i3 = m.G21
	if p == i3 {
		goto aF
	}
	i4 = m.G5
	if p != i4 {
		goto cp
	}
aF:
	i5 = m.G22
	ca = base.B2i32(p == i5)
cq:
	fi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fi {
		goto aG
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fj
	if fj != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aG:
	if ca < 0 {
		goto K
	}
	if ca != 0 {
		goto cr
	}
	i7 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4969(m, i7, b7, b8, b9)
	a = m.M
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cb
K:
	fk = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = T
	if a3 == 0 {
		goto L
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fl {
		goto L
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fm
	if fm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
L:
	if r == 0 {
		goto M
	}
	fn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fn {
		goto M
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fo
	if fo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	aD = 0
	if s == aD {
		e = d
		f = c
		g = aD
		h = n
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fp {
		e = d
		f = c
		g = aD
		h = n
		goto a
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fq
	if fq != 0 {
		e = d
		f = c
		g = aD
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = d
	f = c
	g = aD
	h = n
	goto a
N:
	gL = 0
	gM = d
	gN = c
	aK = bX
	gO = 1732
	goto bk
bZ:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto aH
	}
	ij = m.G13
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_GivenExceptionMatches(m, dL, ik)
	a = m.M
	if il != 0 {
		goto cs
	}
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dM
	bX = dM
	goto N
aH:
	bV = Fn4947(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bV
	if bV != 0 {
		C = bV
		goto b1
	}
	bX = 0
	goto N
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
b2:
	ip = m.Env.PyObject_GetAttr(m, j, dN)
	a = m.M
	ah = ip
	goto b3
b4:
	iq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ir = m.G27
	if iq == ir {
		goto ct
	}
	az = C
	ai = 0
	dT = b + 96 | 4
	dU = -2147483645
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	aA = Fn4931(m, az, dT, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aA
	if ai == 0 {
		goto O
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dV {
		goto O
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dW
	if dW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
O:
	dX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dX {
		goto aI
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dY
	if dY != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aI:
	dZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dZ {
		goto aJ
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d0
	if d0 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aJ:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d1
	if aA != 0 {
		goto b5
	}
	bX = d1
	goto N
ct:
	aU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dP {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dP + 1
cv:
	dQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dQ {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dQ + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aU
	dR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dR {
		goto aK
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dS
	if dS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	az = aU
	ai = bW
	dT = b + 96
	dU = 4
	goto cu
b6:
	iv = m.Env.PyObject_GetAttr(m, j, d5)
	a = m.M
	o = iv
	goto b7
b9:
	bY = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY == 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ea = bY
cy:
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eb
	if eb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto E
cx:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		goto E
	}
	ea = d9
	goto cy
cb:
	eg = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, Q, aj, ec)
	a = m.M
	if eg == 0 {
		e = d
		f = c
		g = aV
		h = n
		goto a
	}
	i = eg
	goto ax
ca:
	iA = m.G4
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	m.Env.PyErr_SetObject(m, iB, ed)
	a = m.M
	e = d
	f = c
	g = aV
	h = n
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fz {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fz + 1
cz:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cd
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	t = m.Env.PyObject_VectorcallMethod(m, jh, b+96, int32(-2147483647), cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = t
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fA {
		goto aL
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fB
	if fB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fC
	fD = 1744
	if t == fC {
		Z = d
		aa = c
		ab = cd
		ac = k
		ad = fD
		goto c
	}
	ji = m.G22
	if t == ji {
		goto aM
	}
	jj = m.G21
	if t == jj {
		goto aM
	}
	jk = m.G5
	if t != jk {
		goto cA
	}
aM:
	jl = m.G22
	fG = base.B2i32(t == jl)
cB:
	fH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fH {
		goto aN
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fI
	if fI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ce
	if fG == ce {
		goto cC
	}
	q = k
cD:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fU
	fV = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[18])))
	cj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[37])))
	ju = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jt, cj, ju)
	a = m.M
	if aG == fU {
		goto cE
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fW {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fW + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	X = aG
cG:
	jy = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[50])))
	jz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if f0 == 0 {
		goto cH
	}
	jA = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, X, fZ)
	a = m.M
	l = jA
cI:
	if l == 0 {
		goto al
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f1 {
		goto aO
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f2
	if f2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aO:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f3
	if q != 0 {
		goto cJ
	}
	f4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f4 + 84287
	jC = m.G41
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_Format(m, jD, f4+8717, b+48)
	a = m.M
	G = 0
	H = c
	I = f3
	J = l
	K = 1749
	goto d
cr:
	Fn4894(m, b7)
	a = m.M
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fy
	Fn4894(m, b8)
	a = m.M
	Fn4894(m, b9)
	a = m.M
	Fn5258(m, aZ, r, T, s)
	a = m.M
	k = fy
	goto i
G:
	cc = 0
	fw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fw {
		e = d
		f = c
		g = cc
		h = n
		goto a
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fx
	if fx != 0 {
		e = d
		f = c
		g = cc
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = d
	f = c
	g = cc
	h = n
	goto a
cc:
	je = m.G4
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	m.Env.PyErr_SetObject(m, jf, ej)
	a = m.M
	goto G
cd:
	b0 = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, R, aj, ei)
	a = m.M
	if b0 == 0 {
		goto G
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	D = b0
	b1 = iD
	goto ay
ce:
	aW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aW
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	em = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < em {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = em + 1
cK:
	en = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < en {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = en + 1
cL:
	eo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eo {
		goto aP
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ep
	if ep != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aP:
	eq = aW
	aB = b2
	er = b + 96
	es = 1
	goto cf
ci:
	eE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eE {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eE + 1
cM:
	b6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eF {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eF + 1
cN:
	iH = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	T = S
	r = b6
	s = iH
	goto cj
cl:
	iL = m.Env.PyObject_GetAttr(m, c, eH)
	a = m.M
	x = iL
	goto cm
P:
	fs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fs {
		goto aQ
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ft
	if ft != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aQ:
	if am == 0 {
		e = d
		f = c
		g = ak
		h = n
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fu {
		k = ak
		goto i
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fv
	if fv != 0 {
		k = ak
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	k = ak
	goto i
cO:
	i8 = m.G1
	i9 = m.Env.Py_EnterRecursiveCall(m, i8+12537)
	a = m.M
	if i9 != 0 {
		goto aR
	}
	fr = m.T0[e2].(func(*base.Module, int32, int32, int32) int32)(m, i, e1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fr != 0 {
		am = fr
		goto P
	}
	ja = m.Env.PyErr_Occurred(m)
	a = m.M
	if ja != 0 {
		goto aR
	}
	jb = m.G1
	jc = m.G16
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	m.Env.PyErr_SetString(m, jd, jb+50997)
	a = m.M
aR:
	am = 0
	goto P
cn:
	U = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = U
	if U != 0 {
		goto cP
	}
	a0 = 1737
cQ:
	e3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e3 {
		V = a0
		goto H
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e4
	if e4 != 0 {
		V = a0
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	V = a0
	goto H
cP:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eJ {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eJ + 1
cR:
	iM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(iM))) = c
	iN = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	iO = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = E
	if E == 0 {
		goto cS
	}
	eK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eK {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = eK + 1
cT:
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[41])))
	ak = m.Env.PyObject_VectorcallMethod(m, iQ, b+96, int32(-2147483645), E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aS
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aS:
	eN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eN {
		goto aT
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eO
	if eO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aT:
	eP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eP {
		goto aU
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eQ
	if eQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aU:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eS {
		goto aV
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eT
	if eT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if ak != 0 {
		goto cU
	}
	F = eR
	aC = 1735
	goto h
cS:
	a0 = 1735
	goto cQ
cU:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eU
	if r == eU {
		goto Q
	}
	eV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eV {
		goto Q
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eW
	if eW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	if T == 0 {
		goto R
	}
	eX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eX {
		goto R
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eY
	if eY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	if s == 0 {
		goto S
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eZ {
		goto S
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e0
	if e0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	iR = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[39])))
	iS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(iS)+64))
	if e2 != 0 {
		goto cO
	}
	iT = m.Env.PyObject_Call(m, i, e1, int32(0))
	a = m.M
	am = iT
	goto P
co:
	iW = m.G1
	iX = m.Env.Py_EnterRecursiveCall(m, iW+12537)
	a = m.M
	if iX != 0 {
		goto aW
	}
	fd = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, i, al, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fd != 0 {
		p = fd
		goto aC
	}
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY != 0 {
		goto aW
	}
	iZ = m.G1
	i0 = m.G16
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	m.Env.PyErr_SetString(m, i1, iZ+50997)
	a = m.M
aW:
	p = 0
	goto aC
cp:
	i6 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	ca = i6
	goto cq
cA:
	fE = 0
	fF = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if fF < fE {
		Z = d
		aa = c
		ab = fE
		ac = k
		ad = fD
		goto c
	}
	fG = fF
	goto cB
cC:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fJ
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[42])))
	y = Fn4925(m, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = y
	cf = 1745
	if y == fJ {
		Z = d
		aa = c
		ab = ce
		ac = k
		ad = cf
		goto c
	}
	if k == 0 {
		fK = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fK + 84287
		jo = m.G41
		jp = *(*int32)(unsafe.Add(a, uint32(jo)))
		jq = m.Env.PyErr_Format(m, jp, fK+8717, b+32)
		a = m.M
		e = d
		f = c
		g = 0
		h = cf
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	js = m.G27
	if jr == js {
		goto cV
	}
	W = y
	aF = 0
	a4 = -2147483646
	a5 = eC
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	ci = Fn4931(m, W, a5, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ci
	Fn4894(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	fP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fP {
		goto aX
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fQ
	if fQ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aX:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fR
	if ci == fR {
		e = d
		f = c
		g = k
		h = cf
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fS {
		goto aY
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fT
	if fT != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	q = ci
	goto cD
cV:
	an = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fL {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fL + 1
cW:
	fM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fM {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fM + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	cg = 3
	ch = b + 96
	fN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fN {
		W = an
		aF = aE
		a4 = cg
		a5 = ch
		goto T
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fO
	if fO != 0 {
		W = an
		aF = aE
		a4 = cg
		a5 = ch
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	W = an
	aF = aE
	a4 = cg
	a5 = ch
	goto T
cE:
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX == 0 {
		goto aZ
	}
	jv = m.G13
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_GivenExceptionMatches(m, fX, jw)
	a = m.M
	if jx != 0 {
		goto cY
	}
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fY
	Z = d
	aa = c
	ab = fY
	ac = q
	ad = 1747
	goto c
aZ:
	ck = Fn4947(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	if ck == 0 {
		goto al
	}
	X = ck
	goto cG
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
cH:
	jB = m.Env.PyObject_GetAttr(m, X, fZ)
	a = m.M
	l = jB
	goto cI
cJ:
	f5 = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[18])))
	cl = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[43])))
	jG = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jF, cl, jG)
	a = m.M
	if aH == 0 {
		goto cZ
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f6 {
		u = aH
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = f6 + 1
	u = aH
a0:
	jK = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[44])))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(jL)+72))
	if ga == 0 {
		goto c0
	}
	jM = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, c, f9)
	a = m.M
	ao = jM
c1:
	gb = 1751
	if ao == 0 {
		G = q
		H = c
		I = u
		J = l
		K = gb
		goto d
	}
	jO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jP = m.G27
	if jO == jP {
		goto c2
	}
	aI = u
	ap = 0
	gg = -2147483647
	gh = eC
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	co = Fn4931(m, aI, gh, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	if ap == 0 {
		goto U
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gi {
		goto U
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gj
	if gj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
U:
	gk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gk {
		goto a1
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gl
	if gl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a1:
	gm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gm {
		goto a2
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gn
	if gn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a2:
	if co != 0 {
		goto c4
	}
	G = q
	H = c
	I = 0
	J = l
	K = gb
	goto d
cZ:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto c5
	}
	jH = m.G13
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_GivenExceptionMatches(m, f7, jI)
	a = m.M
	if jJ == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	f8 = Fn4947(m, cl)
	a = m.M
	if f8 == 0 {
		goto ar
	}
	u = f8
	goto a0
c0:
	jN = m.Env.PyObject_GetAttr(m, c, f9)
	a = m.M
	ao = jN
	goto c1
c2:
	cm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gc {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = gc + 1
c6:
	gd = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gd {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gd + 1
c7:
	ge = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ge {
		goto a3
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gf
	if gf != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a3:
	aI = cm
	ap = cn
	gg = 2
	gh = b + 96
	goto c3
c4:
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jR = m.G27
	if jQ == jR {
		goto c8
	}
	gt = 0
	aq = l
	gu = -2147483646
	gv = b + 96 | 4
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gt
	jS = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[51])))
	if Y == 0 {
		gD = aq
		goto da
	}
	gw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gw {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = gw + 1
db:
	jT = m.Env.PyObject_Vectorcall(m, aq, gv, gu, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn4894(m, jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gx = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gx {
		goto a4
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = gy
	if gy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gz {
		goto a5
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gA
	if gA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a5:
	gB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gB {
		goto a6
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gC
	if gC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a6:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aJ != 0 {
		goto bT
	}
	gD = 0
da:
	cr = q
	cs = c
	ct = gD
	cu = 1747
	goto bS
c8:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a6
	cp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gp {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gp + 1
dc:
	gq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gq {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gq + 1
dd:
	gr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gr {
		goto a7
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gs
	if gs != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a7:
	gt = a6
	aq = cp
	gu = 3
	gv = b + 96
	goto c9
}
func Fn6254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ci, hn, b, ho, br, bs, cj, hp, ck, hq, Q, aV, hr, hs, ht, aW int32
	var cl, c, av, cm, cn, hu, bt, hv, aw, co, aX, hw, hx, hy, cp, cq int32
	var cr, hz, hA, hB, cs, bu, ct, R, hC, cu, hD, cv, hE, hF, n, aY int32
	var aZ, cw, cx, cy, hG, bv, hH, ax, cz, cA, hI, hJ, hK, cB, bw, S int32
	var hL, cC, hM, cD, hN, hO, u, cE, cF, hP, hQ, cG, cH, cI, cJ, hR int32
	var hS, bx, cK, hT, hU, hV, hW, cL, cM, cN, cO, hX, cP, hY, cQ, hZ int32
	var h0, a0, cR, h1, by, h2, ay, cS, cT, h3, h4, h5, cU, bz, az, a1 int32
	var cV, cW, cX, bA, cY, cZ, h6, bB, h7, aA, c0, c1, h8, h9, ia, c2 int32
	var bC, aB, aC, c3, c4, c5, bD, ib, ic, B, id, c6, ie, c7, ig, ih int32
	var o, c8, c9, da, ii, ij, a2, bE, db, dc, dd, de, df, aD, bF, dg int32
	var p, dh, di, T, ik, il, im, in, dj, dk, dl, dm, dn, io, ip, C int32
	var a3, iq, do, ir, dp, is, it, iu, dq, iv, aE, iw, q, dr, ds, ix int32
	var iy, D, iz, dt, iA, du, iB, iC, v, dv, dw, iD, iE, iF, iG, dx int32
	var dy, dz, dA, dB, iH, dC, iI, dD, iJ, iK, af, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, aF, d, iL, iM, dM, a4, ag, iN, iO, E, iP, dN, iQ int32
	var dO, iR, iS, w, dP, dQ, iT, iU, bG, bH, dR, dS, dT, dU, dV, aG int32
	var bI, dW, dX, dY, dZ, iV, ah, U, iW, iX, a5, bJ, d0, d1, d2, d3 int32
	var d4, aH, bK, d5, r, d6, d7, d8, d9, ea, eb, iY, iZ, i0, i1, ec int32
	var ed, ee, ef, eg, V, eh, i2, i3, ei, ai, i4, i5, F, i6, ej, i7 int32
	var ek, i8, i9, x, el, em, ja, jb, bL, bM, en, eo, ep, eq, er, aI int32
	var bN, es, aJ, et, eu, ev, a6, jc, jd, aj, ew, ex, ey, ez, a7, je int32
	var jf, aK, eA, eB, jg, jh, ji, s, eC, eD, jj, jk, jl, eE, eF, bO int32
	var eG, eH, jm, jn, G, bP, jo, eI, jp, eJ, jq, jr, W, eK, eL, eM int32
	var eN, eO, eP, a8, js, jt, H, X, ju, eQ, jv, eR, jw, jx, bQ, eS int32
	var eT, bR, jy, jz, I, jA, eU, jB, eV, jC, jD, y, eW, eX, jE, jF int32
	var bS, bT, eY, eZ, e0, e1, e2, aL, bU, e3, e4, e5, e6, jG, ak, Y int32
	var jH, jI, jJ, a9, ba, e7, e8, e9, fa, aM, bV, fb, fc, t, fd, fe int32
	var ff, fg, al, jK, jL, jM, jN, fh, fi, fj, jO, jP, fk, fl, jQ, jR int32
	var bb, fm, Z, aN, bc, jS, fn, jT, jU, jV, fo, jW, jX, am, fp, fq int32
	var fr, jY, jZ, bW, fs, ft, fu, fv, fw, fx, aO, j0, j1, fy, an, j2 int32
	var j3, J, j4, fz, j5, fA, j6, j7, z, fB, fC, j8, j9, bX, bY, fD int32
	var fE, fF, fG, fH, aP, bZ, fI, fJ, fK, fL, ka, ao, fM, bd, kb, kc int32
	var ap, fN, fO, fP, fQ, be, kd, ke, aQ, b0, fR, fS, kf, kg, fT, aq int32
	var kh, ki, K, kj, fU, kk, fV, kl, km, A, fW, fX, kn, ko, b1, b2 int32
	var fY, fZ, f0, f1, f2, aR, b3, f3, f4, f5, f6, kp, ar, bf, kq, kr int32
	var as, f7, f8, f9, ga, bg, ks, kt, b4, gb, gc, bh, L, gd, at, ku int32
	var ge, kv, gf, kw, kx, i, bi, b5, ky, b6, gg, gh, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, aS, kK, b7, gi, gj, kL, kM, kN, l int32
	var gk, kO, aa, gl, kP, kQ, gm, kR, kS, b8, gn, gp, gq, gr, gs, gt int32
	var gu, gv, gw, gx, kT, kU, kV, kW, b9, kX, ca, kY, kZ, k0, k1, gy int32
	var gz, k2, k3, gA, gB, ab, gC, gD, k4, k5, au, gE, gF, gG, k6, k7 int32
	var gH, gI, gJ, cb, gK, gL, cc, gM, gN, cd, gO, gP, k8, k9, la, gQ int32
	var ce, cf, cg, lb, lc, ld, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, g5, g6, aT, g7, e, f, N, O, P, g8, g9, ha int32
	var hb, hc, g, h, hd, he, hf, ch, bj, bk, bl, bm, bn, bo, bp, le int32
	var lf, lg, hg, ac, ad, ae, hh, hi, k, j, hj, hk, bq, hl, hm, aU int32
	var lh int64
	_, _, _ = ht, hy, jV
	ci = 0
	hn = m.G0
	b = hn - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	ho = m.G1
	lh = *(*int64)(unsafe.Add(a, uint32(ho)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lh
	if l3 == ci {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if br < 0 {
		goto e
	}
	if br == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX + 60757
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX + 122704
	hw = m.G10
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, aX+122245, b+16)
	a = m.M
e:
	ct = m.G1
	Fn6125(m, ct+60732, 90, ct+2338)
	a = m.M
	aU = 0
h:
	m.G0 = b + 128
	return aU
c:
	hj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hj {
		goto q
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hk
	if hk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bq == 0 {
		aU = j
		goto h
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hl {
		aU = j
		goto h
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hm
	if hm != 0 {
		aU = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aU = j
	goto h
i:
	if ae == 0 {
		k = ac
		j = ad
		goto c
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hh {
		k = ac
		j = ad
		goto c
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hi
	if hi != 0 {
		k = ac
		j = ad
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	k = ac
	j = ad
	goto c
j:
	le = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn6104(m, le)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6104(m, lf)
	a = m.M
	Fn6104(m, bp)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6104(m, lg)
	a = m.M
	Fn6104(m, bk)
	a = m.M
	Fn6104(m, bl)
	a = m.M
	Fn6104(m, bn)
	a = m.M
	hg = m.G1
	Fn6125(m, hg+60732, bo, hg+2338)
	a = m.M
	ac = bj
	ad = 0
	ae = bm
	goto i
r:
	ch = 0
	bj = c
	bk = ch
	bl = hd
	bm = ch
	bn = he
	bo = hf
	bp = ch
	goto j
b:
	hd = 0
	he = g
	hf = h
	goto r
s:
	hC = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[55])))
	hD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if cv == 0 {
		goto aU
	}
	hE = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, R, cu)
	a = m.M
	n = hE
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	aY = 0
	aZ = 95
	if n == aY {
		g = aY
		h = aZ
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cw {
		goto t
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cx
	if cx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	cy = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[53])))
	bv = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[54])))
	hH = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hG, bv, hH)
	a = m.M
	if ax == 0 {
		goto aW
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cz {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cz + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	S = ax
aY:
	hL = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[56])))
	hM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if cD == 0 {
		goto aZ
	}
	hN = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, S, cC)
	a = m.M
	u = hN
a0:
	if u == 0 {
		g = aY
		h = aZ
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cE {
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cF
	if cF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hP = m.Env.PyObject_IsInstance(m, c, n)
	a = m.M
	if hP != 0 {
		goto a1
	}
	hQ = m.Env.PyObject_IsInstance(m, c, u)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cG {
		goto v
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cH
	if cH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if hQ != 0 {
		goto k
	}
	hR = m.G47
	if c != hR {
		goto a2
	}
	hS = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[57])))
	cK = *(*int32)(unsafe.Add(a, uint32(bx)))
	hT = m.G47
	if 1073741823 < cK {
		k = hT
		j = bx
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cK + 1
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[57])))
	hW = m.G47
	k = hW
	j = hV
	goto c
a3:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto x
	}
	hz = m.G13
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, cr, hA)
	a = m.M
	if hB != 0 {
		goto a4
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cs
	g = cs
	h = 95
	goto b
a5:
	if Q == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto e
l:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + 1
a6:
	cn = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[53])))
	bt = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[54])))
	hv = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bt, hv)
	a = m.M
	if aw == 0 {
		goto a3
	}
	co = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < co {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = co + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	R = aw
	goto s
o:
	if l2 != 1 {
		goto aT
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cl {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cl + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	c = aW
	goto l
p:
	hp = m.G1
	ck = 0
	hq = Fn6230(m, l3, l1+l2<<2, b+80, b+76, l2, br, hp+60757, ck)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if hq < ck {
		goto a5
	}
	if l2 != 0 {
		c = Q
		goto l
	}
	if Q != 0 {
		c = Q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV + 60757
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV + 122704
	hr = m.G10
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, aV+122245, b+48)
	a = m.M
	goto e
aS:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cj {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cj + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	goto p
x:
	bu = Fn6128(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bu
	if bu != 0 {
		R = bu
		goto s
	}
	g = 0
	h = 95
	goto b
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
aU:
	hF = m.Env.PyObject_GetAttr(m, R, cu)
	a = m.M
	n = hF
	goto aV
aW:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto y
	}
	hI = m.G13
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_GivenExceptionMatches(m, cA, hJ)
	a = m.M
	if hK != 0 {
		goto ba
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cB
	g = cB
	h = aZ
	goto b
y:
	bw = Fn6128(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	if bw == 0 {
		g = aY
		h = aZ
		goto b
	}
	S = bw
	goto aY
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
aZ:
	hO = m.Env.PyObject_GetAttr(m, S, cC)
	a = m.M
	u = hO
	goto a0
a2:
	cR = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[53])))
	by = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[58])))
	h2 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, h1, by, h2)
	a = m.M
	if ay == 0 {
		goto bb
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cS {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cS + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	az = ay
bd:
	a1 = 0
	cV = m.Env.PyObject_IsInstance(m, c, az)
	a = m.M
	if cV == -1 {
		cY = a1
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
A:
	if cV == 0 {
		goto be
	}
	bA = m.Env.PyObject_Repr(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	if bA != 0 {
		goto bf
	}
	g = a1
	h = 100
	goto b
k:
	hX = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[59])))
	hY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if cQ == 0 {
		goto bg
	}
	hZ = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	a0 = hZ
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	if a0 != 0 {
		goto bi
	}
	g = 0
	h = 96
	goto b
a1:
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto B
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto k
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cO
	if cO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto k
bg:
	h0 = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	a0 = h0
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k = c
	j = a0
	goto c
be:
	cZ = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[53])))
	bB = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[60])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, h6, bB, h7)
	a = m.M
	if aA == 0 {
		goto bj
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = c0 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = aA
bl:
	aC = 101
	c3 = m.Env.PyObject_IsInstance(m, c, aB)
	a = m.M
	if c3 == -1 {
		g = a1
		h = aC
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c4 {
		goto C
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c5
	if c5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bD
	if c3 != 0 {
		goto D
	}
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[61])))
	B = Fn6117(m, ic)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	if B == 0 {
		g = bD
		h = aC
		goto b
	}
	id = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[62])))
	ie = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if c7 == 0 {
		goto bm
	}
	ig = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, B, c6)
	a = m.M
	o = ig
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	if o == 0 {
		g = bD
		h = aC
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c8 {
		goto E
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c9
	if c9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = da
	ii = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ij = m.G27
	if ii == ij {
		goto bo
	}
	df = b + 84
	aD = o
	bF = da
	dg = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	p = Fn6131(m, aD, df, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	Fn6104(m, bF)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dh {
		goto F
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = di
	if di != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	if p == T {
		g = T
		h = aC
		goto b
	}
	ik = m.G22
	if p == ik {
		goto G
	}
	il = m.G21
	if p == il {
		goto G
	}
	im = m.G5
	if p != im {
		goto bq
	}
G:
	in = m.G22
	dl = base.B2i32(p == in)
br:
	dm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dm {
		goto H
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dn
	if dn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if dl != 0 {
		goto D
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[63])))
	C = Fn6117(m, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	a3 = 104
	if C == 0 {
		g = T
		h = a3
		goto b
	}
	iq = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[64])))
	ir = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if dp == 0 {
		goto bs
	}
	is = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, C, do)
	a = m.M
	q = is
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	if q == 0 {
		g = T
		h = a3
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dr {
		goto I
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ds
	if ds != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[63])))
	D = Fn6117(m, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	if D == 0 {
		g = T
		h = a3
		goto b
	}
	iz = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[65])))
	iA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	du = *(*int32)(unsafe.Add(a, uint32(iA)+72))
	if du == 0 {
		goto bu
	}
	iB = m.T0[du].(func(*base.Module, int32, int32) int32)(m, D, dt)
	a = m.M
	v = iB
bv:
	if v == 0 {
		g = T
		h = a3
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dv {
		goto J
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dw
	if dw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	iD = m.Env.PyObject_IsInstance(m, c, q)
	a = m.M
	if iD != 0 {
		goto K
	}
	iE = m.Env.PyObject_IsInstance(m, c, v)
	a = m.M
	if iE != 0 {
		goto K
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+84))
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dx {
		goto L
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dy
	if dy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	dz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dz {
		goto M
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dA
	if dA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dB
	if dB <= iG {
		goto bw
	}
	d = c
bx:
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[66])))
	dM = Fn6117(m, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	a4 = 0
	ag = 107
	if dM == a4 {
		e = a4
		f = ag
		goto a
	}
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[67])))
	E = Fn6117(m, iO)
	a = m.M
	if E == 0 {
		e = a4
		f = ag
		goto a
	}
	iP = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[68])))
	iQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if dO == 0 {
		goto by
	}
	iR = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, E, dN)
	a = m.M
	w = iR
bz:
	if w == 0 {
		N = E
		O = a4
		P = ag
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto N
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	iT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iU = m.G27
	if iT == iU {
		goto bA
	}
	dV = b + 84
	aG = w
	bI = 0
	dW = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	dX = Fn6131(m, aG, dV, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dX
	Fn6104(m, bI)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dY {
		ah = dX
		goto bC
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dZ
	if dZ != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bD:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ah = iV
bC:
	if ah == 0 {
		aT = ag
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	iW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iX = m.G27
	if iW == iX {
		goto bE
	}
	d4 = b + 84
	aH = U
	bK = 0
	d5 = -2147483647
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	r = Fn6131(m, aH, d4, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	Fn6104(m, bK)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d6 {
		goto O
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d7
	if d7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d9 {
		goto P
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ea
	if ea != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
P:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eb
	if r == eb {
		e = d8
		f = ag
		goto a
	}
	iY = m.G22
	if r == iY {
		goto Q
	}
	iZ = m.G21
	if r == iZ {
		goto Q
	}
	i0 = m.G5
	if r != i0 {
		goto bG
	}
Q:
	i1 = m.G22
	ee = base.B2i32(r == i1)
bH:
	ef = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ef {
		goto R
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eg
	if eg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	if ee == V {
		goto bI
	}
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eh
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[69])))
	ei = Fn6117(m, i3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ei
	ai = 108
	if ei == eh {
		e = V
		f = ai
		goto a
	}
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[67])))
	F = Fn6117(m, i5)
	a = m.M
	if F == 0 {
		e = V
		f = ai
		goto a
	}
	i6 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[70])))
	i7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if ek == 0 {
		goto bJ
	}
	i8 = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, F, ej)
	a = m.M
	x = i8
bK:
	if x == 0 {
		g4 = F
		g5 = V
		g6 = ai
		goto S
	}
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < el {
		goto T
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = em
	if em != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	ja = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jb = m.G27
	if ja == jb {
		goto bL
	}
	er = b + 84
	aI = x
	bN = 0
	es = -2147483647
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	aJ = Fn6131(m, aI, er, es)
	a = m.M
	Fn6104(m, bN)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < et {
		goto U
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eu
	if eu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
U:
	if aJ == 0 {
		aT = ai
		goto f
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[71])))
	aj = Fn6131(m, jd, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	Fn6104(m, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ew {
		goto V
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ex
	if ex != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ey {
		goto W
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ez
	if ez != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	a7 = 0
	if aj == a7 {
		e = a7
		f = ai
		goto a
	}
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[72])))
	aK = m.Env.PyUnicode_Join(m, jf, aj)
	a = m.M
	if aK == 0 {
		e = a7
		f = ai
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eA {
		goto X
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eB
	if eB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
X:
	jg = m.G5
	if aK != jg {
		s = aK
		goto bN
	}
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[73])))
	s = ji
bN:
	eC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eC {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eC + 1
bO:
	eD = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	jl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eE = 7
	eF = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bO = Fn6244(m, b+80, 3, jl+eE, eF<<25>>31+int32(uint32(eF)>>2)&eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	if bO != 0 {
		goto bP
	}
	gR = 0
	gS = aK
	gT = a7
	gU = 109
	gV = s
bQ:
	bj = d
	bk = 0
	bl = gR
	bm = gS
	bn = gT
	bo = gU
	bp = gV
	goto j
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k = c
	j = bA
	goto c
z:
	g = cY
	h = 99
	goto b
bb:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto Y
	}
	h3 = m.G13
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, cT, h4)
	a = m.M
	if h5 != 0 {
		goto bR
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU
	g = cU
	h = 99
	goto b
Y:
	bz = Fn6128(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	if bz != 0 {
		az = bz
		goto bd
	}
	cY = 0
	goto z
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bj:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto Z
	}
	h8 = m.G13
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, c1, h9)
	a = m.M
	if ia != 0 {
		goto bS
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c2
	g = c2
	h = 101
	goto b
Z:
	bC = Fn6128(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bC
	if bC != 0 {
		aB = bC
		goto bl
	}
	g = a1
	h = 101
	goto b
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bs:
	iw = m.Env.PyObject_GetAttr(m, C, do)
	a = m.M
	q = iw
	goto bt
D:
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iu = m.G26
	if it != iu {
		goto bT
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		aE = c
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dq + 1
	aE = c
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aE
	if aE != 0 {
		goto bU
	}
	g = 0
	h = 102
	goto b
bm:
	ih = m.Env.PyObject_GetAttr(m, B, c6)
	a = m.M
	o = ih
	goto bn
bo:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	db = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < db {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = db + 1
bV:
	dc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dc {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dc + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	dd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dd {
		goto ab
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = de
	if de != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	df = b + 80
	aD = a2
	bF = bE
	dg = 2
	goto bp
bq:
	dj = 0
	dk = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dj <= dk {
		dl = dk
		goto br
	}
	hd = dj
	he = 0
	hf = aC
	goto r
bT:
	iv = m.Env.PyObject_Str(m, c)
	a = m.M
	aE = iv
	goto aa
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k = c
	j = aE
	goto c
bu:
	iC = m.Env.PyObject_GetAttr(m, D, dt)
	a = m.M
	v = iC
	goto bv
g:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	d = aF
	goto bx
ac:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	aF = dK
	goto g
K:
	dG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dG {
		goto ad
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dH
	if dH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	dI = *(*int32)(unsafe.Add(a, uint32(q)))
	if dI <= 1073741823 {
		goto bX
	}
	aF = c
	goto g
bw:
	iH = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[76])))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if dD == 0 {
		goto bY
	}
	iJ = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	af = iJ
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	if af != 0 {
		goto b0
	}
	g = 0
	h = 105
	goto b
bY:
	iK = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	af = iK
	goto bZ
b0:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		aF = af
		goto g
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF == 0 {
		dK = af
		dL = c
		goto ac
	}
	aF = af
	goto g
bX:
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dJ
	if dJ != 0 {
		aF = c
		goto g
	}
	dK = c
	dL = q
	goto ac
ae:
	hc = 0
	bj = d
	bk = g8
	bl = g9
	bm = hc
	bn = ha
	bo = hb
	bp = hc
	goto j
d:
	g8 = 0
	g9 = N
	ha = O
	hb = P
	goto ae
a:
	N = 0
	O = e
	P = f
	goto d
by:
	iS = m.Env.PyObject_GetAttr(m, E, dN)
	a = m.M
	w = iS
	goto bz
bA:
	bG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dR {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dR + 1
b1:
	dS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dS {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dS + 1
b2:
	dT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	dV = b + 80
	aG = bG
	bI = bH
	dW = 2
	goto bB
f:
	g7 = 0
	N = g7
	O = g7
	P = aT
	goto d
bE:
	a5 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < d0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d0 + 1
b3:
	d1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < d1 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = d1 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	d2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d2 {
		goto ag
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d3
	if d3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	d4 = b + 80
	aH = a5
	bK = bJ
	d5 = 2
	goto bF
bG:
	ec = 0
	ed = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if ed < ec {
		e = ec
		f = ag
		goto a
	}
	ee = ed
	goto bH
S:
	g8 = g4
	g9 = 0
	ha = g5
	hb = g6
	goto ae
ah:
	g3 = 0
	bj = d
	bk = g3
	bl = gZ
	bm = g3
	bn = g0
	bo = g1
	bp = g2
	goto j
ai:
	gZ = 0
	g0 = gW
	g1 = gX
	g2 = gY
	goto ah
bI:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[63])))
	G = Fn6117(m, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	bP = 110
	if G == 0 {
		e = V
		f = bP
		goto a
	}
	jo = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[65])))
	jp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if eJ == 0 {
		goto b5
	}
	jq = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, G, eI)
	a = m.M
	W = jq
b6:
	if W == 0 {
		e = V
		f = bP
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eK {
		goto aj
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eL
	if eL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eM
	eN = m.Env.PyObject_IsInstance(m, d, W)
	a = m.M
	if eN == -1 {
		gW = eM
		gX = bP
		gY = W
		goto ai
	}
	eO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eO {
		goto ak
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eP
	if eP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ak:
	if eN == 0 {
		goto b7
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a8
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[61])))
	H = Fn6117(m, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	X = 111
	if H == a8 {
		e = a8
		f = X
		goto a
	}
	ju = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[77])))
	jv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if eR == 0 {
		goto b8
	}
	jw = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, H, eQ)
	a = m.M
	bQ = jw
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bQ
	if bQ == 0 {
		e = a8
		f = X
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eS {
		goto al
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eT
	if eT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
al:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[67])))
	I = Fn6117(m, jz)
	a = m.M
	if I != 0 {
		goto ca
	}
	N = bR
	O = 0
	P = X
	goto d
bJ:
	i9 = m.Env.PyObject_GetAttr(m, F, ej)
	a = m.M
	x = i9
	goto bK
bL:
	bL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	en = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < en {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = en + 1
cb:
	eo = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eo {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eo + 1
cc:
	ep = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ep {
		goto am
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eq
	if eq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	er = b + 80
	aI = bL
	bN = bM
	es = 2
	goto bM
bP:
	eG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eG {
		goto an
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eH
	if eH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ac = d
	ad = bO
	ae = aK
	goto i
b5:
	jr = m.Env.PyObject_GetAttr(m, G, eI)
	a = m.M
	W = jr
	goto b6
ao:
	fw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fw {
		goto ap
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fx
	if fx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	if fv == 0 {
		goto cd
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[78])))
	fy = Fn6128(m, j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fy
	an = 112
	if fy == aO {
		e = aO
		f = an
		goto a
	}
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[67])))
	J = Fn6117(m, j3)
	a = m.M
	if J == 0 {
		e = aO
		f = an
		goto a
	}
	j4 = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[70])))
	j5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if fA == 0 {
		goto ce
	}
	j6 = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, J, fz)
	a = m.M
	z = j6
cf:
	if z == 0 {
		N = J
		O = aO
		P = an
		goto d
	}
	fB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fB {
		goto aq
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fC
	if fC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aq:
	j8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j9 = m.G27
	if j8 == j9 {
		goto cg
	}
	fH = b + 84
	aP = z
	bZ = 0
	fI = -2147483647
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	fJ = Fn6131(m, aP, fH, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fJ
	Fn6104(m, bZ)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fK {
		ao = fJ
		goto ci
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fL
	if fL != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cj:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ao = ka
ci:
	if ao == 0 {
		aT = an
		goto f
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[71])))
	ap = Fn6131(m, kc, b+84, -2147483646)
	a = m.M
	Fn6104(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fN {
		goto ar
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fO
	if fO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fP {
		goto as
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fQ
	if fQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
as:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	if ap == be {
		e = be
		f = an
		goto a
	}
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[72])))
	aQ = m.Env.PyUnicode_Join(m, ke, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	if aQ == 0 {
		gW = be
		gX = an
		gY = ap
		goto ai
	}
	b0 = b + 116
	fR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fR {
		bh = b0
		L = aQ
		goto m
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fS
	if fS != 0 {
		bh = b0
		L = aQ
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bh = b0
	L = aQ
m:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = gd
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6255(m, at, b+112, b+108, b+104)
	a = m.M
	ku = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[79])))
	kv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if gf == gd {
		goto ck
	}
	kw = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, d, ge)
	a = m.M
	i = kw
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	bi = 0
	if i == bi {
		b9 = bi
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ky = m.G26
	if b5 != ky {
		goto cm
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		gh = b6
		goto cn
	}
	gg = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = gg
	gh = gg
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	b7 = gh
	gi = i
co:
	if 1073741823 < b7 {
		goto at
	}
	gj = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gj
	if gj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	kL = m.G5
	if L != kL {
		l = L
		goto cp
	}
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[73])))
	l = kN
cp:
	gk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gk {
		aa = gi
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gk + 1
	kO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aa = kO
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	gl = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kQ
	gm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	kR = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	kS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b8 = 2
	gn = 25
	gp = 31
	gq = 7
	gr = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	gs = Fn6244(m, b+80, 4, kR+kS+b8, gm<<(uint(gn)%32)>>(uint(gp)%32)+int32(uint32(gm)>>(uint(b8)%32))&gq|(gr<<(uint(gn)%32)>>(uint(gp)%32)+int32(uint32(gr)>>(uint(b8)%32))&gq))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gs
	if gs == 0 {
		b9 = l
		goto n
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gt {
		goto au
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gu
	if gu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gv {
		goto av
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gw
	if gw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gx
	kT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gx
	kU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6256(m, at, kU, kV, kW)
	a = m.M
	ac = d
	ad = kT
	ae = L
	goto i
b7:
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(fj)+84))
	if -1 < jO {
		goto cr
	}
	jP = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[79])))
	fl = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if fl == 0 {
		goto cs
	}
	jQ = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, d, fk)
	a = m.M
	bb = jQ
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb
	if bb != 0 {
		goto cu
	}
	fm = 0
	N = fm
	O = fm
	P = 120
	goto d
b8:
	jx = m.Env.PyObject_GetAttr(m, H, eQ)
	a = m.M
	bQ = jx
	goto b9
ca:
	jA = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[68])))
	jB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if eV == 0 {
		goto cv
	}
	jC = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, I, eU)
	a = m.M
	y = jC
cw:
	if y == 0 {
		N = bR
		O = I
		P = X
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eW {
		goto aw
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eX
	if eX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aw:
	jE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jF = m.G27
	if jE == jF {
		goto cx
	}
	e2 = b + 84
	aL = y
	bU = 0
	e3 = -2147483647
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	e4 = Fn6131(m, aL, e2, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e4
	Fn6104(m, bU)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e5 {
		ak = e4
		goto cz
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e6
	if e6 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cA:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ak = jG
cz:
	if ak == 0 {
		aT = X
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	jI = m.G27
	if jH == jI {
		goto cB
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aM = Y
	bV = jJ
	fb = b + 84
	fc = -2147483647
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	t = Fn6131(m, aM, fb, fc)
	a = m.M
	Fn6104(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fd {
		goto ax
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fe
	if fe != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ff {
		goto ay
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fg
	if fg != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ay:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	if t == al {
		e = al
		f = X
		goto a
	}
	jK = m.G22
	if t == jK {
		goto az
	}
	jL = m.G21
	if t == jL {
		goto az
	}
	jM = m.G5
	if t != jM {
		goto cD
	}
az:
	jN = m.G22
	fv = base.B2i32(t == jN)
	goto ao
cv:
	jD = m.Env.PyObject_GetAttr(m, I, eU)
	a = m.M
	y = jD
	goto cw
cx:
	bS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eY {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eY + 1
cE:
	eZ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eZ {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eZ + 1
cF:
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		goto aA
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e1
	if e1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	e2 = b + 80
	aL = bS
	bU = bT
	e3 = 2
	goto cy
cB:
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e7 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = e7 + 1
cG:
	e8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e8 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = e8 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	e9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e9 {
		goto aB
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fa
	if fa != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	aM = ba
	bV = a9
	fb = b + 80
	fc = 2
	goto cC
cD:
	fh = 0
	fi = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if fh <= fi {
		fv = fi
		goto ao
	}
	gZ = fh
	g0 = 0
	g1 = X
	g2 = t
	goto ah
cr:
	Z = m.Env.PyObject_Repr(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	aN = 0
	bc = 122
	if Z == aN {
		e = aN
		f = bc
		goto a
	}
	jS = m.G5
	if Z != jS {
		goto cI
	}
	fn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fn + 67444
	jT = m.G4
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_Format(m, jU, fn+122409, b)
	a = m.M
	N = 0
	O = aN
	P = bc
	goto d
cs:
	jR = m.Env.PyObject_GetAttr(m, d, fk)
	a = m.M
	bb = jR
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	k = d
	j = bb
	goto c
cI:
	fo = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[81])))
	jX = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[82])))
	am = m.Env.PyUnicode_Replace(m, Z, jW, jX, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	if am == 0 {
		e = aN
		f = bc
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fp {
		goto aC
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fq
	if fq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aC:
	fr = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[83])))
	jZ = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[82])))
	bW = m.Env.PyUnicode_Replace(m, am, jY, jZ, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	if bW == 0 {
		e = aN
		f = bc
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fs {
		goto aD
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ft
	if ft != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aD:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fu
	k = d
	j = bW
	goto c
cd:
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[69])))
	fT = Fn6117(m, kg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fT
	aq = 114
	if fT == 0 {
		e = al
		f = aq
		goto a
	}
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[67])))
	K = Fn6117(m, ki)
	a = m.M
	if K == 0 {
		e = al
		f = aq
		goto a
	}
	kj = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[70])))
	kk = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if fV == 0 {
		goto cJ
	}
	kl = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, K, fU)
	a = m.M
	A = kl
cK:
	if A == 0 {
		g4 = K
		g5 = al
		g6 = aq
		goto S
	}
	fW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fW {
		goto aE
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fX
	if fX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aE:
	kn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ko = m.G27
	if kn == ko {
		goto cL
	}
	f2 = b + 84
	aR = A
	b3 = 0
	f3 = -2147483647
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b3
	f4 = Fn6131(m, aR, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f4
	Fn6104(m, b3)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f5 {
		ar = f4
		goto cN
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = f6
	if f6 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cO:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ar = kp
cN:
	if ar == 0 {
		aT = aq
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	bf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[71])))
	as = Fn6131(m, kr, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	f7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < f7 {
		goto aF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f8
	if f8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f9 {
		goto aG
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ga
	if ga != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aG:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	if as == bg {
		e = bg
		f = aq
		goto a
	}
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[72])))
	b4 = m.Env.PyUnicode_Join(m, kt, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	if b4 == 0 {
		e = bg
		f = aq
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gb {
		goto aH
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gc
	if gc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bh = b + 120
	L = b4
	goto m
ce:
	j7 = m.Env.PyObject_GetAttr(m, J, fz)
	a = m.M
	z = j7
	goto cf
cg:
	bX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fD {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fD + 1
cP:
	fE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fE {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fE + 1
cQ:
	fF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fF {
		goto aI
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fG
	if fG != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	fH = b + 80
	aP = bX
	bZ = bY
	fI = 2
	goto ch
cJ:
	km = m.Env.PyObject_GetAttr(m, K, fU)
	a = m.M
	A = km
	goto cK
cL:
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fY {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fY + 1
cR:
	fZ = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fZ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fZ + 1
cS:
	f0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f0 {
		goto aJ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f1
	if f1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	f2 = b + 80
	aR = b1
	b3 = b2
	f3 = 2
	goto cM
ck:
	kx = m.Env.PyObject_GetAttr(m, d, ge)
	a = m.M
	i = kx
	goto cl
n:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn6104(m, kX)
	a = m.M
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ca
	Fn6104(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	kY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6104(m, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ca
	kZ = m.G4
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = Fn6257(m, at, k0)
	a = m.M
	if k1 != 0 {
		goto cT
	}
	gQ = 116
cU:
	ce = 0
	cf = gQ
	cg = bi
aK:
	lb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	lc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ld = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6256(m, at, lb, lc, ld)
	a = m.M
	gR = ce
	gS = L
	gT = 0
	gU = cf
	gV = cg
	goto bQ
cm:
	kz = m.G24
	if b5 != kz {
		goto cV
	}
	kA = m.G24
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+44))
	kC = m.T0[kB].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aS = kC
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	if aS != 0 {
		goto cW
	}
	b9 = i
	goto n
cV:
	kD = m.G25
	if b5 == kD {
		kE = m.G25
		kF = *(*int32)(unsafe.Add(a, uint32(kE)+44))
		kG = m.T0[kF].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aS = kG
		goto aL
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[84])))
	kJ = m.Env.PyObject_Format(m, i, kI)
	a = m.M
	aS = kJ
	goto aL
cW:
	kK = *(*int32)(unsafe.Add(a, uint32(i)))
	b7 = kK
	gi = aS
	goto co
cT:
	gy = m.G1
	gz = 116
	Fn6125(m, gy+60732, gz, gy+2338)
	a = m.M
	Fn6241(m, at, b+124, b+120, b+gz)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k3 = m.G26
	if k2 != k3 {
		goto cX
	}
	gA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gA {
		ab = d
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gA + 1
	ab = d
aM:
	gC = 118
	gD = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[81])))
	k5 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[82])))
	au = m.Env.PyUnicode_Replace(m, ab, k4, k5, int32(-1))
	a = m.M
	if au != 0 {
		goto cY
	}
	ce = 0
	cf = gC
	cg = ab
	goto aK
cX:
	gB = m.Env.PyObject_Str(m, d)
	a = m.M
	if gB != 0 {
		ab = gB
		goto aM
	}
	gQ = 118
	goto cU
cY:
	gE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gE {
		goto aN
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gF
	if gF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	gG = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[83])))
	k7 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[82])))
	gH = m.Env.PyUnicode_Replace(m, au, k6, k7, int32(-1))
	a = m.M
	if gH == 0 {
		ce = au
		cf = gC
		cg = bi
		goto aK
	}
	gI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gI {
		goto aO
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gJ
	if gJ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aO:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gK {
		goto aP
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gL
	if gL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gM = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gM {
		goto aQ
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = gN
	if gN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gO = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gO {
		goto aR
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gP
	if gP != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	la = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6256(m, at, k8, k9, la)
	a = m.M
	ac = d
	ad = gH
	ae = L
	goto i
}
func Fn7129(m *base.Module) int32 {
	a := m.M
	var fh, b, aL, fi, fj, bL, aM, fk, fl, bM, bN, fm, bO, bP, bQ, fn int32
	var bR, bS, fo, bT, bU, fp, bV, aN, fq, fr, bW, aO, fs, ft, bX, aP int32
	var fu, fv, bY, bZ, fw, b0, b1, aQ, fx, fy, b2, aR, fz, fA, b3, c int32
	var fB, fC, fD, fE, fF, b4, aS, fG, fH, b5, b6, fI, b7, fJ, fK, b8 int32
	var b9, fL, ca, d, fM, fN, fO, cb, e, fP, fQ, fR, cc, aT, fS, cd int32
	var ce, f, fT, fU, fV, cf, aU, fW, cg, ch, aV, ci, fX, cj, g, fY int32
	var fZ, f0, ck, cl, aW, cm, h, f1, f2, f3, cn, aX, co, f4, cp, i int32
	var f5, f6, f7, cq, aY, f8, cr, cs, j, f9, ga, gb, ct, aZ, gc, cu int32
	var k, gd, ge, gf, cv, l, gg, gh, gi, cw, n, gj, gk, gl, cx, o int32
	var gm, gn, gp, cy, p, gq, gr, gs, cz, q, gt, gu, gv, cA, a0, cB int32
	var gw, cC, a1, gx, cD, cE, r, gy, gz, gA, cF, cG, a2, cH, a3, cI int32
	var gB, cJ, s, gC, gD, gE, cK, a4, cL, gF, cM, t, gG, gH, gI, cN int32
	var u, gJ, gK, gL, cO, v, gM, gN, gO, cP, a5, gP, cQ, cR, w, gQ int32
	var gR, gS, cS, a6, cT, gT, cU, x, gU, gV, gW, cV, a7, gX, cW, cX int32
	var y, gY, gZ, g0, cY, z, g1, g2, g3, cZ, A, g4, g5, g6, c0, B int32
	var g7, g8, g9, c1, c2, a8, c3, C, ha, hb, hc, c4, a9, hd, c5, c6 int32
	var D, he, hf, hg, c7, ba, c8, hh, c9, bb, da, hi, db, dc, bc, dd int32
	var bd, de, hj, df, E, hk, hl, hm, dg, F, hn, ho, hp, dh, di, be int32
	var dj, bf, dk, hq, dl, G, hr, hs, ht, dm, bg, dn, hu, do, H, hv int32
	var hw, hx, dp, bh, hy, dq, dr, I, hz, hA, hB, ds, bi, dt, hC, du int32
	var J, hD, hE, hF, dv, bj, dw, hG, dx, K, hH, hI, hJ, dy, L, hK int32
	var hL, hM, dz, N, hN, hO, hP, dA, O, hQ, hR, hS, dB, bk, hT, dC int32
	var dD, bl, hU, dE, dF, bm, dG, hV, dH, dI, bn, dJ, bo, dK, hW, dL int32
	var P, hX, hY, hZ, dM, Q, h0, h1, h2, dN, R, h3, h4, h5, dO, S int32
	var h6, h7, h8, dP, T, h9, ia, ib, dQ, U, ic, id, ie, dR, bp, dS int32
	var ig, dT, bq, dU, ih, dV, br, dW, ii, dX, V, ij, ik, il, dY, bs int32
	var im, dZ, d0, W, in, io, ip, d1, bt, d2, iq, d3, X, ir, is, it int32
	var d4, Y, iu, iv, iw, d5, Z, ix, iy, iz, d6, aa, iA, iB, iC, d7 int32
	var ab, iD, iE, iF, d8, ac, iG, iH, iI, d9, ad, iJ, iK, iL, ea, bu int32
	var eb, iM, ec, ae, iN, iO, iP, ed, af, iQ, iR, iS, ee, ag, iT, iU int32
	var iV, ef, ah, iW, iX, iY, eg, bv, eh, iZ, ei, ai, i0, i1, i2, ej int32
	var bw, ek, i3, el, aj, i4, i5, i6, em, ak, i7, i8, i9, en, al, ja int32
	var jb, jc, eo, am, jd, je, jf, ep, an, jg, jh, ji, eq, bx, er, jj int32
	var es, by, jk, et, eu, ao, jl, jm, jn, ev, ap, jo, jp, jq, ew, aq int32
	var jr, js, jt, ex, ar, ju, jv, jw, ey, as, jx, jy, jz, ez, bz, eA int32
	var jA, eB, at, jB, jC, jD, eC, bA, eD, jE, eE, bB, jF, eF, eG, bC int32
	var jG, eH, eI, au, jH, jI, jJ, eJ, av, jK, jL, jM, eK, aw, jN, jO int32
	var jP, eL, ax, jQ, jR, jS, eM, ay, jT, jU, jV, eN, az, jW, jX, jY int32
	var eO, aA, jZ, j0, j1, eP, eQ, bD, eR, aB, j2, j3, j4, eS, aC, j5 int32
	var j6, j7, eT, aD, j8, j9, ka, eU, bE, kb, eV, eW, aE, kc, kd, ke int32
	var eX, aF, kf, kg, kh, eY, aG, ki, kj, kk, eZ, bF, kl, e0, e1, bG int32
	var e2, km, e3, aH, kn, ko, kp, e4, aI, kq, kr, ks, e5, bH, e6, kt int32
	var e7, aJ, ku, kv, kw, e8, e9, bI, fa, fb, bJ, fc, bK, fd, kx, fe int32
	var aK, ky, kz, kA, ff, fg int32
	var kB int64
	fh = m.G0
	b = fh - 32
	m.G0 = b
	aL = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fj
	bL = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[87]))) = bL
	if bL == 0 {
		goto a
	}
	aM = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fl
	bM = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[90]))) = bM
	if bM == 0 {
		goto a
	}
	bN = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[91])))
	bO = m.G5
	bP = m.Env.PySlice_New(m, bO, fm, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[92]))) = bP
	if bP == 0 {
		goto a
	}
	bQ = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	bR = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[94]))) = bR
	if bR == 0 {
		goto a
	}
	bS = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fo
	bT = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[96]))) = bT
	if bT == 0 {
		goto a
	}
	bU = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fp
	bV = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[98]))) = bV
	if bV == 0 {
		goto a
	}
	aN = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fr
	bW = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[100]))) = bW
	if bW == 0 {
		goto a
	}
	aO = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ft
	bX = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[102]))) = bX
	if bX == 0 {
		goto a
	}
	aP = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fv
	bY = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[104]))) = bY
	if bY == 0 {
		goto a
	}
	bZ = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[105])))
	b0 = m.G5
	b1 = m.Env.PySlice_New(m, b0, fw, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[106]))) = b1
	if b1 == 0 {
		goto a
	}
	aQ = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fy
	b2 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[108]))) = b2
	if b2 == 0 {
		goto a
	}
	aR = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fA
	b3 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[110]))) = b3
	if b3 == 0 {
		goto a
	}
	c = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fF
	b4 = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115]))) = b4
	if b4 == 0 {
		goto a
	}
	aS = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fH
	b5 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[118]))) = b5
	if b5 == 0 {
		goto a
	}
	b6 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI
	b7 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[120]))) = b7
	if b7 == 0 {
		goto a
	}
	fJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = fJ
	fK = m.G1
	b8 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[121]))) = b8
	if b8 == 0 {
		goto a
	}
	b9 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fL
	ca = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[123]))) = ca
	if ca == 0 {
		goto a
	}
	d = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fO
	cb = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126]))) = cb
	if cb == 0 {
		goto a
	}
	e = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fR
	cc = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130]))) = cc
	if cc == 0 {
		goto a
	}
	aT = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fS
	cd = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[132]))) = ce
	if ce == 0 {
		goto a
	}
	f = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fV
	cf = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))) = cf
	if cf == 0 {
		goto a
	}
	aU = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fW
	cg = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	ch = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[136]))) = ch
	if ch == 0 {
		goto a
	}
	aV = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(b))) = ci
	fX = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fX
	cj = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[139]))) = cj
	if cj == 0 {
		goto a
	}
	g = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f0
	ck = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142]))) = ck
	if ck == 0 {
		goto a
	}
	cl = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	cm = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[143]))) = cm
	if cm == 0 {
		goto a
	}
	h = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f3
	cn = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145]))) = cn
	if cn == 0 {
		goto a
	}
	aX = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	f4 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f4
	cp = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[146]))) = cp
	if cp == 0 {
		goto a
	}
	i = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f7
	cq = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150]))) = cq
	if cq == 0 {
		goto a
	}
	aY = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f8
	cr = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	cs = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[153]))) = cs
	if cs == 0 {
		goto a
	}
	j = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gb
	ct = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157]))) = ct
	if ct == 0 {
		goto a
	}
	aZ = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gc
	kB = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = kB
	cu = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[160]))) = cu
	if cu == 0 {
		goto a
	}
	k = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gf
	cv = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161]))) = cv
	if cv == 0 {
		goto a
	}
	l = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gi
	cw = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165]))) = cw
	if cw == 0 {
		goto a
	}
	n = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gl
	cx = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[167]))) = cx
	if cx == 0 {
		goto a
	}
	o = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gp
	cy = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171]))) = cy
	if cy == 0 {
		goto a
	}
	p = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gs
	cz = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[172]))) = cz
	if cz == 0 {
		goto a
	}
	q = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gv
	cA = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[175]))) = cA
	if cA == 0 {
		goto a
	}
	a0 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(b))) = cB
	gw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gw
	cC = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[177]))) = cC
	if cC == 0 {
		goto a
	}
	a1 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gx
	cD = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	cE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[178]))) = cE
	if cE == 0 {
		goto a
	}
	r = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gA
	cF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[181]))) = cF
	if cF == 0 {
		goto a
	}
	cG = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	cH = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[183]))) = cH
	if cH == 0 {
		goto a
	}
	a3 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	gB = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gB
	cJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[184]))) = cJ
	if cJ == 0 {
		goto a
	}
	s = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gE
	cK = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[188]))) = cK
	if cK == 0 {
		goto a
	}
	a4 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cL
	gF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gF
	cM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[189]))) = cM
	if cM == 0 {
		goto a
	}
	t = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gI
	cN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192]))) = cN
	if cN == 0 {
		goto a
	}
	u = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gL
	cO = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[194]))) = cO
	if cO == 0 {
		goto a
	}
	v = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gO
	cP = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[198]))) = cP
	if cP == 0 {
		goto a
	}
	a5 = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gP
	cQ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	cR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[199]))) = cR
	if cR == 0 {
		goto a
	}
	w = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gS
	cS = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[203]))) = cS
	if cS == 0 {
		goto a
	}
	a6 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT
	gT = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gT
	cU = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[206]))) = cU
	if cU == 0 {
		goto a
	}
	x = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gW
	cV = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[209]))) = cV
	if cV == 0 {
		goto a
	}
	a7 = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gX
	cW = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	cX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[211]))) = cX
	if cX == 0 {
		goto a
	}
	y = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g0
	cY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[214]))) = cY
	if cY == 0 {
		goto a
	}
	z = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g3
	cZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[217]))) = cZ
	if cZ == 0 {
		goto a
	}
	A = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g6
	c0 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[219]))) = c0
	if c0 == 0 {
		goto a
	}
	B = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g9
	c1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[221]))) = c1
	if c1 == 0 {
		goto a
	}
	c2 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	c3 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[222]))) = c3
	if c3 == 0 {
		goto a
	}
	C = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hc
	c4 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[224]))) = c4
	if c4 == 0 {
		goto a
	}
	a9 = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hd
	c5 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c5
	c6 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[227]))) = c6
	if c6 == 0 {
		goto a
	}
	D = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = he
	hf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hg
	c7 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[228]))) = c7
	if c7 == 0 {
		goto a
	}
	ba = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c8
	hh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hh
	c9 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[229]))) = c9
	if c9 == 0 {
		goto a
	}
	bb = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = da
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = da
	hi = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hi
	db = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[230]))) = db
	if db == 0 {
		goto a
	}
	dc = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	dd = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[231]))) = dd
	if dd == 0 {
		goto a
	}
	bd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(b))) = de
	hj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hj
	df = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[232]))) = df
	if df == 0 {
		goto a
	}
	E = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hm
	dg = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[233]))) = dg
	if dg == 0 {
		goto a
	}
	F = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hp
	dh = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[236]))) = dh
	if dh == 0 {
		goto a
	}
	di = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	dj = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[238]))) = dj
	if dj == 0 {
		goto a
	}
	bf = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	hq = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hq
	dl = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[239]))) = dl
	if dl == 0 {
		goto a
	}
	G = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ht
	dm = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[241]))) = dm
	if dm == 0 {
		goto a
	}
	bg = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dn
	hu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hu
	do = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[242]))) = do
	if do == 0 {
		goto a
	}
	H = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hx
	dp = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[244]))) = dp
	if dp == 0 {
		goto a
	}
	bh = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hy
	dq = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dq
	dr = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[246]))) = dr
	if dr == 0 {
		goto a
	}
	I = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hB
	ds = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[249]))) = ds
	if ds == 0 {
		goto a
	}
	bi = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(b))) = dt
	hC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hC
	du = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[250]))) = du
	if du == 0 {
		goto a
	}
	J = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hF
	dv = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[252]))) = dv
	if dv == 0 {
		goto a
	}
	bj = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(b))) = dw
	hG = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hG
	dx = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[253]))) = dx
	if dx == 0 {
		goto a
	}
	K = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hJ
	dy = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[254]))) = dy
	if dy == 0 {
		goto a
	}
	L = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hM
	dz = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[257]))) = dz
	if dz == 0 {
		goto a
	}
	N = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hP
	dA = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[258]))) = dA
	if dA == 0 {
		goto a
	}
	O = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hS
	dB = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[260]))) = dB
	if dB == 0 {
		goto a
	}
	bk = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hT
	dC = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dC
	dD = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[261]))) = dD
	if dD == 0 {
		goto a
	}
	bl = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hU
	dE = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	dF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[263]))) = dF
	if dF == 0 {
		goto a
	}
	bm = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(b))) = dG
	hV = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hV
	dH = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[264]))) = dH
	if dH == 0 {
		goto a
	}
	dI = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	dJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[265]))) = dJ
	if dJ == 0 {
		goto a
	}
	bo = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dK
	hW = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hW
	dL = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[267]))) = dL
	if dL == 0 {
		goto a
	}
	P = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hZ
	dM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[270]))) = dM
	if dM == 0 {
		goto a
	}
	Q = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h2
	dN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[272]))) = dN
	if dN == 0 {
		goto a
	}
	R = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h5
	dO = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[274]))) = dO
	if dO == 0 {
		goto a
	}
	S = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h8
	dP = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[275]))) = dP
	if dP == 0 {
		goto a
	}
	T = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ib
	dQ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[278]))) = dQ
	if dQ == 0 {
		goto a
	}
	U = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ic
	id = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ie
	dR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[280]))) = dR
	if dR == 0 {
		goto a
	}
	bp = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	ig = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ig
	dT = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[281]))) = dT
	if dT == 0 {
		goto a
	}
	bq = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU
	ih = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ih
	dV = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[282]))) = dV
	if dV == 0 {
		goto a
	}
	br = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dW
	ii = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ii
	dX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[283]))) = dX
	if dX == 0 {
		goto a
	}
	V = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = il
	dY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[284]))) = dY
	if dY == 0 {
		goto a
	}
	bs = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b))) = im
	dZ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dZ
	d0 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[285]))) = d0
	if d0 == 0 {
		goto a
	}
	W = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b))) = in
	io = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ip
	d1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[287]))) = d1
	if d1 == 0 {
		goto a
	}
	bt = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(b))) = d2
	iq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iq
	d3 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[288]))) = d3
	if d3 == 0 {
		goto a
	}
	X = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ir
	is = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = is
	it = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = it
	d4 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[290]))) = d4
	if d4 == 0 {
		goto a
	}
	Y = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iw
	d5 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[293]))) = d5
	if d5 == 0 {
		goto a
	}
	Z = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iz
	d6 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[296]))) = d6
	if d6 == 0 {
		goto a
	}
	aa = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iC
	d7 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[299]))) = d7
	if d7 == 0 {
		goto a
	}
	ab = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iF
	d8 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[301]))) = d8
	if d8 == 0 {
		goto a
	}
	ac = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iI
	d9 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[302]))) = d9
	if d9 == 0 {
		goto a
	}
	ad = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iL
	ea = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[306]))) = ea
	if ea == 0 {
		goto a
	}
	bu = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(b))) = eb
	iM = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iM
	ec = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[308]))) = ec
	if ec == 0 {
		goto a
	}
	ae = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iP
	ed = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[309]))) = ed
	if ed == 0 {
		goto a
	}
	af = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iS
	ee = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[311]))) = ee
	if ee == 0 {
		goto a
	}
	ag = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iV
	ef = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[313]))) = ef
	if ef == 0 {
		goto a
	}
	ah = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iY
	eg = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[314]))) = eg
	if eg == 0 {
		goto a
	}
	bv = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(b))) = eh
	iZ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iZ
	ei = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[315]))) = ei
	if ei == 0 {
		goto a
	}
	ai = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i2
	ej = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[317]))) = ej
	if ej == 0 {
		goto a
	}
	bw = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(b))) = ek
	i3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i3
	el = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[318]))) = el
	if el == 0 {
		goto a
	}
	aj = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i6
	em = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[321]))) = em
	if em == 0 {
		goto a
	}
	ak = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i9
	en = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[322]))) = en
	if en == 0 {
		goto a
	}
	al = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jc
	eo = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[324]))) = eo
	if eo == 0 {
		goto a
	}
	am = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jd
	je = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jf
	ep = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[326]))) = ep
	if ep == 0 {
		goto a
	}
	an = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ji
	eq = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[328]))) = eq
	if eq == 0 {
		goto a
	}
	bx = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b))) = er
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = er
	jj = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jj
	es = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[331]))) = es
	if es == 0 {
		goto a
	}
	by = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jk
	et = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = et
	eu = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[333]))) = eu
	if eu == 0 {
		goto a
	}
	ao = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jn
	ev = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[334]))) = ev
	if ev == 0 {
		goto a
	}
	ap = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jq
	ew = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[337]))) = ew
	if ew == 0 {
		goto a
	}
	aq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jr
	js = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jt
	ex = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[339]))) = ex
	if ex == 0 {
		goto a
	}
	ar = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jw
	ey = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[341]))) = ey
	if ey == 0 {
		goto a
	}
	as = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jz
	ez = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[344]))) = ez
	if ez == 0 {
		goto a
	}
	bz = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eA
	jA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jA
	eB = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[346]))) = eB
	if eB == 0 {
		goto a
	}
	at = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jD
	eC = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[347]))) = eC
	if eC == 0 {
		goto a
	}
	bA = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eD
	jE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jE
	eE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[348]))) = eE
	if eE == 0 {
		goto a
	}
	bB = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jF
	eF = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eF
	eG = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[349]))) = eG
	if eG == 0 {
		goto a
	}
	bC = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jG
	eH = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eH
	eI = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[350]))) = eI
	if eI == 0 {
		goto a
	}
	au = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jJ
	eJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[352]))) = eJ
	if eJ == 0 {
		goto a
	}
	av = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jM
	eK = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[354]))) = eK
	if eK == 0 {
		goto a
	}
	aw = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jP
	eL = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[356]))) = eL
	if eL == 0 {
		goto a
	}
	ax = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jS
	eM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[360]))) = eM
	if eM == 0 {
		goto a
	}
	ay = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jV
	eN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[363]))) = eN
	if eN == 0 {
		goto a
	}
	az = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jY
	eO = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[364]))) = eO
	if eO == 0 {
		goto a
	}
	aA = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j1
	eP = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[367]))) = eP
	if eP == 0 {
		goto a
	}
	eQ = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	eR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[368]))) = eR
	if eR == 0 {
		goto a
	}
	aB = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j4
	eS = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[369]))) = eS
	if eS == 0 {
		goto a
	}
	aC = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j7
	eT = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[372]))) = eT
	if eT == 0 {
		goto a
	}
	aD = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ka
	eU = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[373]))) = eU
	if eU == 0 {
		goto a
	}
	bE = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kb
	eV = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eV
	eW = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[374]))) = eW
	if eW == 0 {
		goto a
	}
	aE = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ke
	eX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[375]))) = eX
	if eX == 0 {
		goto a
	}
	aF = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kh
	eY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[377]))) = eY
	if eY == 0 {
		goto a
	}
	aG = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kk
	eZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[378]))) = eZ
	if eZ == 0 {
		goto a
	}
	bF = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kl
	e0 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e0
	e1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[379]))) = e1
	if e1 == 0 {
		goto a
	}
	bG = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e2
	km = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = km
	e3 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[380]))) = e3
	if e3 == 0 {
		goto a
	}
	aH = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kp
	e4 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[383]))) = e4
	if e4 == 0 {
		goto a
	}
	aI = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ks
	e5 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[386]))) = e5
	if e5 == 0 {
		goto a
	}
	bH = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e6
	kt = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kt
	e7 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[387]))) = e7
	if e7 == 0 {
		goto a
	}
	aJ = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kw
	e8 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[388]))) = e8
	if e8 == 0 {
		goto a
	}
	e9 = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	fa = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[389]))) = fa
	if fa == 0 {
		goto a
	}
	fb = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	fc = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[390]))) = fc
	if fc == 0 {
		goto a
	}
	bK = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fd
	*(*int32)(unsafe.Add(a, uint32(b))) = fd
	kx = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kx
	fe = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[391]))) = fe
	if fe == 0 {
		goto a
	}
	aK = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kA
	ff = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[392]))) = ff
	if ff != 0 {
		fg = 0
		goto b
	}
a:
	fg = -1
b:
	m.G0 = b + 32
	return fg
}
func Fn8267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g8, b, cw, g9, aX, cx, bD, cy, bE, cz, ha, hb, bF, cA, bG, cB int32
	var aY, hc, hd, he, hf, hg, cC, bH, bI, cD, hh, cE, cF, bJ, ag, ah int32
	var hi, hj, hk, hl, cG, c, d, J, hm, cH, hn, cI, ho, hp, E, cJ int32
	var ai, hq, cK, hr, cL, hs, ht, cM, hu, hv, hw, hx, cN, cO, bK, cP int32
	var g, cQ, cR, cS, cT, as, cU, hy, hz, cV, hA, hB, hC, s, aZ, a0 int32
	var hD, cW, hE, hF, hG, at, cX, hH, hI, cY, hJ, cZ, c0, c1, c2, P int32
	var Q, c3, hK, hL, bL, bM, c4, c5, hM, a1, a2, au, bN, bO, aj, c6 int32
	var c7, c8, c9, bP, a3, K, L, hN, R, da, db, F, dc, dd, de, hO int32
	var hP, B, df, dg, dh, di, hQ, hR, hS, hT, dj, dk, dl, dm, dn, do int32
	var hU, hV, bQ, dp, dq, dr, ds, C, dt, du, av, hW, bR, hX, hY, dv int32
	var dw, dx, dy, hZ, dz, h, h0, dA, h1, h2, S, dB, dC, h3, h4, dD int32
	var dE, dF, dG, dH, dI, bS, ak, dJ, h5, h6, al, dK, dL, dM, dN, bT int32
	var h7, h8, am, dO, dP, dQ, dR, a4, dS, h9, dT, dU, dV, dW, ia, ib int32
	var dX, f, dY, dZ, a5, a6, d0, ic, id, N, ie, ig, aw, ax, d1, d2 int32
	var bU, bV, d3, d4, T, a7, ay, a8, e, d5, d6, a9, ba, bb, d7, ih int32
	var d8, ii, d9, ij, ik, w, az, ea, eb, bW, ec, il, im, bX, U, ed int32
	var bY, ee, ef, eg, eh, in, io, x, ip, iq, G, ir, is, bc, bZ, ei int32
	var ej, ek, el, aA, em, b0, en, aB, eo, ep, eq, er, es, et, eu, bd int32
	var ev, it, iu, i, ew, ex, iv, b1, ey, b2, b3, b4, aC, H, ez, eA int32
	var eB, eC, iw, ix, iy, iz, iA, b5, eD, eE, iB, b6, iC, iD, iE, eF int32
	var be, iF, iG, iH, iI, iJ, aD, eG, eH, eI, eJ, eK, eL, eM, b7, iK int32
	var iL, iM, b8, b9, iN, iO, eN, eO, iP, iQ, eP, iR, iS, iT, V, ca int32
	var iU, iV, O, iW, eQ, iX, eR, iY, iZ, D, eS, eT, i0, i1, an, ao int32
	var eU, eV, cb, cc, eW, eX, W, aE, bf, bg, eY, ap, eZ, e0, cd, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, i2, i3, fb, i4, i5, i6, X int32
	var fc, i7, i8, ce, fd, fe, ff, fg, cf, fh, fi, fj, y, fk, fl, i9 int32
	var ja, fm, aq, fn, fo, fp, fq, fr, jb, jc, fs, ft, fu, fv, fw, jd int32
	var je, jf, fx, fy, jg, jh, ji, jj, fz, fA, jk, jl, fB, ar, fC, fD int32
	var fE, fF, fG, jm, jn, fH, fI, fJ, fK, fL, jo, jp, jq, fM, fN, jr int32
	var js, jt, ju, fO, fP, jv, jw, jx, fQ, jy, jz, jA, jB, fR, fS, fT int32
	var jC, jD, jE, fU, jF, fV, jG, jH, fW, jI, fX, cg, jJ, aF, fY, jK int32
	var jL, z, fZ, f0, f1, f2, jM, f3, f4, jN, jO, A, f5, ch, f6, f7 int32
	var f8, jP, jQ, jR, f9, ga, jS, jT, jU, jV, jW, jX, jY, jZ, gb, j0 int32
	var j1, j2, j3, j4, gc, gd, I, aG, aH, j5, j6, aI, ge, gf, gg, gh int32
	var ci, gi, gj, gk, aJ, gl, gm, t, u, v, aK, aL, gn, gp, gq, cj int32
	var ck, aM, bh, cl, cm, cn, bi, bj, bk, gr, gs, Y, bl, gt, gu, gv int32
	var gw, gx, gy, gz, co, aN, cp, cq, cr, cs, ct, cu, gA, gB, aO, aP int32
	var aQ, aR, aS, aT, aU, j, k, r, l, n, o, p, q, bm, gC, gD int32
	var bn, gE, gF, bo, gG, gH, bp, gI, gJ, gK, cv, bq, br, bs, bt, bu int32
	var bv, bw, bx, gL, gM, Z, aa, ab, ac, ad, ae, af, gN, gO, gP, gQ int32
	var gR, gS, gT, gU, gV, gW, gX, gY, by, gZ, g0, bz, g1, g2, aV, bA int32
	var j7, j8, j9, bB, g3, g4, bC, g5, g6, g7, aW int32
	var ka int64
	_, _, _, _, _, _, _ = he, hG, jf, jq, jx, jE, j9
	g8 = m.G0
	b = g8 - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	cw = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g9
	ka = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ka
	if l3 == 0 {
		goto P
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto f
	}
	if aX == 0 {
		goto P
	}
	cx = l1 + l2<<2
	switch l2 {
	case 0:
		goto aY
	case 1:
		goto Q
	case 2:
		goto aZ
	default:
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY + 75295
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY + 27185
	hc = m.G10
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, aY+122245, b+80)
	a = m.M
g:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bC == 0 {
		goto p
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g5 {
		goto p
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g6
	if g6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
p:
	g7 = m.G1
	Fn8000(m, g7+75255, 1604, g7+3548)
	a = m.M
	aW = 0
h:
	m.G0 = b + 192
	return aW
f:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bB == 0 {
		goto g
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < g3 {
		goto g
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = g4
	if g4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bA + 75295
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA + 27185
	j7 = m.G10
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_Format(m, j8, bA+122245, b+112)
	a = m.M
	goto f
a1:
	aV = ag + 2
	goto c
a2:
	aV = ag + 3
	goto c
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d = *(*int32)(unsafe.Add(a, uint32(b)+140))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = J
	hm = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[395])))
	hn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if cI == J {
		goto a3
	}
	ho = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, d, cH)
	a = m.M
	E = ho
a4:
	cJ = 0
	if E != 0 {
		goto a5
	}
	ai = 0
	j = ai
	k = ai
	r = 1613
	l = ai
	n = ai
	o = cJ
	p = ai
	q = ai
a:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bm == 0 {
		goto q
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gC {
		goto q
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gD
	if gD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
q:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bn == 0 {
		goto r
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gE {
		goto r
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gF
	if gF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
r:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bo == 0 {
		goto s
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gG {
		goto s
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gH
	if gH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
s:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bp == 0 {
		goto t
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gI {
		goto t
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gJ
	if gJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
t:
	gK = m.G1
	Fn8000(m, gK+75255, r, gK+3548)
	a = m.M
	cv = 0
	if l == cv {
		Z = j
		aa = k
		ab = n
		ac = o
		ad = p
		ae = q
		af = cv
		goto u
	}
	bq = j
	br = k
	bs = l
	bt = n
	bu = o
	bv = p
	bw = q
	bx = cv
a6:
	gL = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gL {
		Z = bq
		aa = br
		ab = bt
		ac = bu
		ad = bv
		ae = bw
		af = bx
		goto u
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gM
	if gM != 0 {
		Z = bq
		aa = br
		ab = bt
		ac = bu
		ad = bv
		ae = bw
		af = bx
		goto u
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	Z = bq
	aa = br
	ab = bt
	ac = bu
	ad = bv
	ae = bw
	af = bx
u:
	if ab == 0 {
		goto v
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gN {
		goto v
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gO
	if gO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if aa == 0 {
		goto w
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gP {
		goto w
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gQ
	if gQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
w:
	if ad == 0 {
		goto x
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gR {
		goto x
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gS
	if gS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	if Z == 0 {
		goto y
	}
	gT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gT {
		goto y
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gU
	if gU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	if ac == 0 {
		goto z
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gV {
		goto z
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gW
	if gW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	if ae == 0 {
		goto A
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gX {
		goto A
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gY
	if gY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	by = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if by == 0 {
		goto B
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gZ {
		goto B
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = g0
	if g0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
B:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bz == 0 {
		aW = af
		goto h
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g1 {
		aW = af
		goto h
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = g2
	if g2 != 0 {
		aW = af
		goto h
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	aW = af
	goto h
R:
	cC = (2 - l2) & 3
	if cC == 0 {
		bJ = l2
		goto a7
	}
	bH = l2
	bI = b + 136 + l2<<2
	cD = cC
a8:
	hh = *(*int32)(unsafe.Add(a, uint32(bI)))
	if hh == 0 {
		aV = bH
		goto c
	}
	cE = bH + 1
	cF = cD + -1
	if cF != 0 {
		bH = cE
		bI = bI + 4
		cD = cF
		goto a8
	}
	bJ = cE
a7:
	if uint32(l2+1) < 3 {
		goto i
	}
	ag = bJ
	ah = b + 136 + bJ<<2
a9:
	hi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if hi == 0 {
		aV = ag
		goto c
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if hj != 0 {
		goto ba
	}
	aV = ag + 1
	goto c
aY:
	hf = m.G1
	hg = Fn8137(m, l3, cx, b+144, b+136, l2, aX, hf+75295)
	a = m.M
	if hg < 0 {
		goto f
	}
	goto R
P:
	if l2 != 2 {
		goto a0
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cA {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cA + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cB {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cB + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bG
	goto i
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cz {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cz + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bE
	ha = m.G1
	hb = Fn8137(m, l3, cx, b+144, b+136, l2, aX, ha+75295)
	a = m.M
	if hb < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto R
aZ:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cy {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cy + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
	goto Q
ba:
	hk = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if hk == 0 {
		goto a1
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if hl == 0 {
		goto a2
	}
	cG = ag + 4
	if cG != 2 {
		ag = cG
		ah = ah + 16
		goto a9
	}
	goto i
a3:
	hp = m.Env.PyObject_GetAttr(m, d, cH)
	a = m.M
	E = hp
	goto a4
a5:
	hq = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[396])))
	hr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(hr)+64))
	if cL == 0 {
		goto bf
	}
	hs = m.G1
	ht = m.Env.Py_EnterRecursiveCall(m, hs+12537)
	a = m.M
	if ht != 0 {
		goto S
	}
	cM = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, E, cK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cM != 0 {
		g = cM
		goto T
	}
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu != 0 {
		goto S
	}
	hv = m.G1
	hw = m.G16
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	m.Env.PyErr_SetString(m, hx, hv+50997)
	a = m.M
S:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cN
	cP = cN
bg:
	gw = E
	gx = 1613
	gy = 0
	gz = cP
bh:
	co = 0
	aN = gw
	cp = co
	cq = gx
	cr = gy
	cs = co
	ct = gz
	cu = co
U:
	gA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gA {
		goto V
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gB
	if gB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
V:
	aO = cp
	aP = cq
	aQ = ct
	aR = cr
	aS = cJ
	aT = cs
	aU = cu
j:
	j = aU
	k = aO
	r = aP
	l = aQ
	n = aR
	o = aS
	p = aT
	q = 0
	goto a
T:
	cQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cQ {
		goto W
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cR
	if cR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	cS = 0
	cT = m.Env.PyList_New(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cT
	if cT != 0 {
		goto bi
	}
	as = 0
	j = as
	k = as
	r = 1614
	l = g
	n = cS
	o = as
	p = as
	q = as
	goto a
bf:
	cO = 0
	bK = m.Env.PyObject_Call(m, E, cK, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bK
	if bK != 0 {
		g = bK
		goto T
	}
	cP = cO
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hy = m.G9
	hz = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[397])))
	if cU == hy {
		goto bj
	}
	hA = m.G33
	if cU != hA {
		goto bk
	}
bj:
	hB = Fn8158(m, d, cV)
	a = m.M
	s = hB
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	aZ = 1616
	a0 = 0
	if s == a0 {
		cj = aZ
		ck = a0
		goto C
	}
	hD = m.G5
	if s != hD {
		goto bm
	}
	cW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cW + 19817
	hE = m.G4
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, cW+122409, b)
	a = m.M
	at = 0
	j = at
	k = at
	r = aZ
	l = g
	n = a0
	o = at
	p = at
	q = at
	goto a
bk:
	hC = m.Env.PyObject_GetItem(m, d, cV)
	a = m.M
	s = hC
	goto bl
k:
	gt = 0
	if Y == gt {
		goto D
	}
	gu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gu {
		goto D
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gv
	if gv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	gw = aj
	gx = bl
	gy = gt
	gz = g
	goto bh
X:
	gr = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gr {
		Y = bi
		bl = bj
		goto k
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gs
	if gs != 0 {
		Y = bi
		bl = bj
		goto k
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	Y = bi
	bl = bj
	goto k
Y:
	if cn == 0 {
		Y = cl
		bl = cm
		goto k
	}
	bi = cl
	bj = cm
	bk = cn
	goto X
l:
	cl = R
	cm = bh
	cn = F
	goto Y
C:
	aM = 0
	j = aM
	k = aM
	r = cj
	l = g
	n = ck
	o = aM
	p = aM
	q = aM
	goto a
bm:
	cX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hH = m.G9
	hI = m.G1
	if cX == hH {
		goto bn
	}
	cY = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[398])))
	hJ = m.G33
	if cX != hJ {
		goto bo
	}
bn:
	cZ = m.Env.PyDict_Size(m, s)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c0 <= 1073741823 {
		goto bp
	}
	au = s
	bN = 1
	bO = cZ
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = au
	if au == 0 {
		cj = aZ
		ck = a0
		goto C
	}
	aj = au
	c6 = bN
	c7 = bO
bq:
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto aa
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c9
	if c9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	bP = b + 148
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a3
	K = a3
	L = a3
ab:
	hN = Fn8157(m, aj, c7, b+184, b+176, b+180, c6)
	a = m.M
	switch hN + 1 {
	case 0:
		cl = K
		cm = 1616
		cn = L
		goto Y
	case 1:
		goto br
	default:
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if K == 0 {
		goto E
	}
	da = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < da {
		goto E
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = db
	if db != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	F = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if L == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dc {
		goto F
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dd
	if dd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = de + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	B = m.Env.PyObject_VectorcallMethod(m, hP, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dh
	di = 1617
	if B == dh {
		bh = di
		goto l
	}
	hQ = m.G22
	if B == hQ {
		goto ad
	}
	hR = m.G21
	if B == hR {
		goto ad
	}
	hS = m.G5
	if B != hS {
		goto bt
	}
ad:
	hT = m.G22
	dk = base.B2i32(B == hT)
bu:
	dl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dl {
		goto ae
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dm
	if dm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dn
	if dk == dn {
		K = R
		L = F
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = do + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	bQ = m.Env.PyObject_VectorcallMethod(m, hV, b+144, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bQ
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto af
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dq
	if dq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dr
	ds = 1615
	if bQ == dr {
		bh = ds
		goto l
	}
	C = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = C
	if C == 0 {
		bh = ds
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dt {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dt + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = R
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = du + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+188))
	hW = *(*int32)(unsafe.Add(a, uint32(av)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if hW <= bR {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bR + 1
	hX = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(hX+bR<<2))) = C
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	K = R
	L = F
	goto ab
ag:
	aj = P
	c6 = c2
	c7 = 0
	goto bq
bo:
	if cY == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	c2 = 0
	P = m.Env.PyObject_VectorcallMethod(m, cY, b+144, int32(-2147483647), c2)
	a = m.M
	if P != 0 {
		goto bB
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Q
	j = Q
	k = Q
	r = aZ
	l = g
	n = Q
	o = Q
	p = Q
	q = Q
	goto a
bp:
	c1 = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = c0 + c1
	au = s
	bN = c1
	bO = cZ
	goto Z
m:
	au = a1
	bN = 0
	bO = a2
	goto Z
bA:
	hM = m.Env.PyObject_GetIter(m, s)
	a = m.M
	a1 = hM
	a2 = 0
	goto m
bB:
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hK = m.G29
	if c3 == hK {
		goto ag
	}
	hL = m.G28
	if c3 == hL {
		goto ag
	}
	bL = m.Env.PyObject_GetIter(m, P)
	a = m.M
	bM = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c4 {
		a1 = bL
		a2 = bM
		goto m
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c5
	if c5 != 0 {
		a1 = bL
		a2 = bM
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	a1 = bL
	a2 = bM
	goto m
br:
	dx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dx {
		goto ah
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dy
	if dy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ah:
	Fn7968(m, L)
	a = m.M
	Fn7968(m, K)
	a = m.M
	hZ = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[401])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+188))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dA == 0 {
		goto bC
	}
	h1 = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, c, dz)
	a = m.M
	S = h1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = S
	dB = 1619
	if S == 0 {
		cj = dB
		ck = h
		goto C
	}
	dC = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[402])))
	dD = Fn8163(m, S, h4)
	a = m.M
	if dD < dC {
		a9 = dC
		ba = dB
		goto n
	}
	dE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dE {
		goto ai
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dF
	if dF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dG
	if dD == dG {
		goto G
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dH + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dI {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dI + 1
bF:
	bS = 0
	ak = m.Env.PyList_New(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	if ak == bS {
		gp = bS
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
	dJ = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	al = m.Env.PyObject_VectorcallMethod(m, h6, b+144, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = al
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto ak
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	if dL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dM {
		goto al
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
al:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	if al == bT {
		gp = bT
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	am = m.Env.PyObject_VectorcallMethod(m, h8, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = am
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto am
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	dQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a4
	dS = 1620
	if am == a4 {
		a9 = a4
		ba = dS
		goto n
	}
	h9 = m.Env.PyList_Extend(m, h, am)
	a = m.M
	if h9 == -1 {
		a9 = a4
		ba = dS
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dT {
		goto G
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dU
	if dU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
G:
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dV {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dV + 1
bG:
	dW = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	dX = 0
	f = m.Env.PyObject_VectorcallMethod(m, ib, b+144, int32(-2147483646), dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dY {
		goto ao
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dZ
	if dZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	if f != 0 {
		goto bH
	}
	a5 = 0
	j = a5
	k = a5
	r = 1621
	l = g
	n = h
	o = a5
	p = dX
	q = a5
	goto a
bt:
	dj = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if dj < 0 {
		bh = di
		goto l
	}
	dk = dj
	goto bu
by:
	hY = m.Env.PyList_Append(m, av, C)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dv {
		goto ap
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dw
	if dw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	if hY == 0 {
		goto bz
	}
	bi = R
	bj = 1614
	bk = F
	goto X
bC:
	h2 = m.Env.PyObject_GetAttr(m, c, dz)
	a = m.M
	S = h2
	goto bD
aj:
	gq = 0
	aN = c
	cp = gp
	cq = 1620
	cr = h
	cs = gq
	ct = g
	cu = gq
	goto U
bI:
	ec = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ec {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ec + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	bX = 0
	U = m.Env.PyObject_VectorcallMethod(m, im, b+144, int32(-2147483646), bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = U
	ed = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ed {
		goto H
	}
	bY = ed + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bY
	if bY != 0 {
		ef = bY
		goto bK
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ee {
		goto H
	}
	ef = ee
bK:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eg
	if eg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eh
	if U == eh {
		goto o
	}
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[407])))
	x = Fn8268(m, U, io)
	a = m.M
	if x == 0 {
		goto o
	}
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[408])))
	G = Fn8268(m, U, iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	if G == 0 {
		goto aq
	}
	ir = *(*int32)(unsafe.Add(a, uint32(G)+4))
	is = m.G27
	if ir == is {
		goto bL
	}
	aA = G
	em = bP
	b0 = 0
	en = -2147483648
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b0
	aB = Fn7993(m, aA, em, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aB
	Fn7968(m, b0)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eo {
		goto ar
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ep
	if ep != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ar:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eq
	if aB == eq {
		goto aq
	}
	er = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < er {
		goto as
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = es
	if es != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
as:
	et = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < et {
		goto at
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eu
	if eu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	bd = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8175(m, bd, b+168, b+164, b+160)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ev + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	i = m.Env.PyObject_VectorcallMethod(m, iu, b+144, int32(-2147483646), int32(0))
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto au
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	if i != 0 {
		goto bO
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn7968(m, iv)
	a = m.M
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b1
	ey = m.G1
	Fn8000(m, ey+75255, 1624, ey+3548)
	a = m.M
	Fn8152(m, bd, b+188, b+176, b+172)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b4
	aC = m.Env.PyTuple_FromArray(m, b+144, int32(3))
	a = m.M
	if aC == b1 {
		goto I
	}
	H = Fn8036(m, x, aC)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ez {
		goto av
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eA
	if eA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	eB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eB {
		goto aw
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eC
	if eC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aw:
	if H == 0 {
		goto I
	}
	iw = m.G22
	if H == iw {
		goto ax
	}
	ix = m.G21
	if H == ix {
		goto ax
	}
	iy = m.G5
	if H != iy {
		goto bP
	}
ax:
	iz = m.G22
	b5 = base.B2i32(H == iz)
bQ:
	eD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eD {
		goto ay
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eE
	if eE != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ay:
	if b5 < 0 {
		goto I
	}
	if b5 != 0 {
		goto bR
	}
	iB = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8025(m, iB, b2, b3, b4)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
I:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	iD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn8173(m, bd, iC, iD, iE)
	a = m.M
	eF = 0
	j = b1
	k = f
	r = az
	l = g
	n = h
	o = eF
	p = e
	q = eF
	goto a
az:
	bW = 0
	j = bW
	k = f
	r = ea
	l = g
	n = h
	o = bW
	p = eb
	q = bW
	goto a
bS:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d7
	ih = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[410])))
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if d9 == d7 {
		goto bT
	}
	ij = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, c, d8)
	a = m.M
	w = ij
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = w
	az = 1623
	if w != 0 {
		goto bI
	}
	ea = az
	eb = e
	goto az
n:
	bb = 0
	j = bb
	k = a9
	r = ba
	l = g
	n = h
	o = bb
	p = bb
	q = bb
	goto a
bH:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6
	d0 = 1622
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[411])))
	N = Fn7987(m, id)
	a = m.M
	if N == a6 {
		ea = d0
		eb = a6
		goto az
	}
	ie = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ig = m.G27
	if ie == ig {
		goto bV
	}
	T = N
	a7 = -2147483647
	ay = 0
	a8 = bP
J:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	e = Fn7993(m, T, a8, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	Fn7968(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d5 {
		goto aA
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d6
	if d6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aA:
	if e != 0 {
		goto bS
	}
	a9 = f
	ba = d0
	goto n
bV:
	aw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = d1 + 1
bW:
	d2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d2 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = d2 + 1
bX:
	bU = 2
	bV = b + 144
	d3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d3 {
		T = aw
		a7 = bU
		ay = ax
		a8 = bV
		goto J
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d4
	if d4 != 0 {
		T = aw
		a7 = bU
		ay = ax
		a8 = bV
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	T = aw
	a7 = bU
	ay = ax
	a8 = bV
	goto J
bT:
	ik = m.Env.PyObject_GetAttr(m, c, d8)
	a = m.M
	w = ik
	goto bU
o:
	gn = 0
	j = bX
	k = f
	r = az
	l = g
	n = h
	o = gn
	p = e
	q = gn
	goto a
d:
	j = i
	k = f
	r = aK
	l = g
	n = h
	o = 0
	p = e
	q = aL
	goto a
aB:
	b8 = 0
	b9 = 1632
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[412])))
	eN = m.Env.PySequence_Contains(m, d, iO)
	a = m.M
	if eN < b8 {
		aK = b9
		aL = b8
		goto d
	}
	if eN != 1 {
		goto aC
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iP = m.G9
	iQ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[412])))
	if eO == iP {
		goto bY
	}
	iR = m.G33
	if eO != iR {
		goto bZ
	}
bY:
	iS = Fn8158(m, d, eP)
	a = m.M
	V = iS
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	if V == 0 {
		aK = b9
		aL = b8
		goto d
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ca
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[413])))
	O = Fn7987(m, iV)
	a = m.M
	if O == ca {
		aK = b9
		aL = ca
		goto d
	}
	iW = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[414])))
	iX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if eR == 0 {
		goto b1
	}
	iY = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, O, eQ)
	a = m.M
	D = iY
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	if D != 0 {
		goto b3
	}
	aN = O
	cp = f
	cq = 1632
	cr = h
	cs = e
	ct = g
	cu = i
	goto U
bR:
	Fn7968(m, b2)
	a = m.M
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b7
	Fn7968(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	Fn7968(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b7
	iK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	iL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn8173(m, bd, iK, iL, iM)
	a = m.M
	goto aB
aq:
	eK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eK {
		goto o
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eL
	if eL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	eM = 0
	j = bX
	k = f
	r = az
	l = g
	n = h
	o = eM
	p = e
	q = eM
	goto a
bL:
	bc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ei {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ei + 1
b4:
	ej = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ej {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ej + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bc
	ek = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ek {
		goto aD
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = el
	if el != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aD:
	aA = bc
	em = b + 144
	b0 = bZ
	en = 1
	goto bM
bO:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = be
	iF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn7968(m, iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = be
	iG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn7968(m, iG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = be
	iH = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn7968(m, iH)
	a = m.M
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[415])))
	aD = Fn8036(m, x, iJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aD
	eG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eG {
		goto aE
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eH
	if eH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	if aD == 0 {
		aK = az
		aL = be
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eI {
		goto aF
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eJ
	if eJ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	goto aB
bP:
	iA = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	b5 = iA
	goto bQ
K:
	fk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fk {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fk + 1
b6:
	fl = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	fm = 0
	aq = m.Env.PyObject_VectorcallMethod(m, ja, b+144, int32(-2147483646), fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aq
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fn {
		goto aG
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fo
	if fo != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fp
	fq = 1637
	if aq == fp {
		t = f
		u = fq
		v = fm
		goto b
	}
	fr = 0
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[417])))
	fs = Fn8163(m, aq, jc)
	a = m.M
	if fs < fr {
		t = f
		u = fq
		v = fr
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ft {
		goto aH
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fu
	if fu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aH:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fv
	if fs == fv {
		goto b7
	}
	if i != 0 {
		goto b8
	}
	fw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fw + 78533
	jd = m.G41
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, fw+8717, b+64)
	a = m.M
	fx = 0
	j = fx
	k = f
	r = 1638
	l = g
	n = h
	o = y
	p = e
	q = fx
	goto a
aC:
	fh = m.G22
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < fi {
		y = fh
		goto K
	}
	fj = m.G22
	*(*int32)(unsafe.Add(a, uint32(fj))) = fi + 1
	y = fj
	goto K
bZ:
	iT = m.Env.PyObject_GetItem(m, d, eP)
	a = m.M
	V = iT
	goto b0
b1:
	iZ = m.Env.PyObject_GetAttr(m, O, eQ)
	a = m.M
	D = iZ
	goto b2
b3:
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto aI
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aI:
	i0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i1 = m.G27
	if i0 == i1 {
		goto b9
	}
	W = D
	aE = 0
	bf = -2147483648
	bg = bP
L:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
	ap = Fn7993(m, W, bg, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn7968(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eZ {
		goto aJ
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e0
	if e0 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aJ:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cd
	e1 = 1632
	if ap == cd {
		aO = f
		aP = e1
		aQ = g
		aR = h
		aS = cd
		aT = e
		aU = i
		goto j
	}
	e2 = 0
	e3 = Fn8187(m, V, ap)
	a = m.M
	if e3 < e2 {
		aO = f
		aP = e1
		aQ = g
		aR = h
		aS = e2
		aT = e
		aU = i
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e4 {
		goto aK
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e5
	if e5 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e6 {
		goto aL
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e7
	if e7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aL:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e8
	if e3 == e8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e9 + 1
ca:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i2 = m.G9
	i3 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[412])))
	if fa == i2 {
		goto cb
	}
	i4 = m.G33
	if fa != i4 {
		goto cc
	}
cb:
	i5 = Fn8158(m, d, fb)
	a = m.M
	X = i5
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = X
	fc = 1633
	if X != 0 {
		goto ce
	}
	aO = f
	aP = fc
	aQ = g
	aR = h
	aS = 0
	aT = e
	aU = i
	goto j
b9:
	an = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eU {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eU + 1
cf:
	eV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eV + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ao
	cb = 1
	cc = b + 144
	eW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eW {
		W = ao
		aE = an
		bf = cb
		bg = cc
		goto L
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eX
	if eX != 0 {
		W = ao
		aE = an
		bf = cb
		bg = cc
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	W = ao
	aE = an
	bf = cb
	bg = cc
	goto L
cc:
	i6 = m.Env.PyObject_GetItem(m, d, fb)
	a = m.M
	X = i6
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	ce = m.Env.PyObject_VectorcallMethod(m, i8, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ce
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fd {
		goto aM
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fe
	if fe != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cf
	if ce == cf {
		aK = fc
		aL = cf
		goto d
	}
	y = ce
	goto K
b:
	j = i
	k = t
	r = u
	l = g
	n = h
	o = y
	p = e
	q = v
	goto a
M:
	ju = m.G5
	if f == ju {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	fO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fO {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fO + 1
ci:
	if i != 0 {
		goto cj
	}
	fP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fP + 78533
	jv = m.G41
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, fP+8717, b+32)
	a = m.M
	fQ = 0
	j = fQ
	k = f
	r = 1645
	l = g
	n = h
	o = y
	p = e
	q = fQ
	goto a
b7:
	fz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fz {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fz + 1
ck:
	fA = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	fB = 0
	ar = m.Env.PyObject_VectorcallMethod(m, jl, b+144, int32(-2147483646), fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fC {
		goto aO
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fD
	if fD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fE
	fF = 1639
	if ar == fE {
		t = f
		u = fF
		v = fB
		goto b
	}
	fG = 0
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[419])))
	fH = Fn8163(m, ar, jn)
	a = m.M
	if fH < fG {
		t = f
		u = fF
		v = fG
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fI {
		goto aP
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fJ
	if fJ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aP:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fK
	if fH == fK {
		goto M
	}
	if i != 0 {
		goto cl
	}
	fL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fL + 78533
	jo = m.G41
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_Format(m, jp, fL+8717, b+48)
	a = m.M
	fM = 0
	j = fM
	k = f
	r = 1640
	l = g
	n = h
	o = y
	p = e
	q = fM
	goto a
b8:
	fy = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[420])))
	ji = m.G21
	jj = m.Env.PyObject_SetItem(m, i, jh, ji)
	a = m.M
	if fy <= jj {
		goto M
	}
	t = f
	u = 1638
	v = fy
	goto b
cl:
	fN = 0
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[420])))
	jt = m.Env.PyObject_SetItem(m, i, js, y)
	a = m.M
	if fN <= jt {
		goto M
	}
	t = f
	u = 1640
	v = fN
	goto b
aQ:
	t = f
	u = 1645
	v = gm
	goto b
e:
	gl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gl {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gl + 1
cm:
	bq = i
	br = f
	bs = g
	bt = h
	bu = y
	bv = e
	bw = aJ
	bx = i
	goto a6
aR:
	if gc == 0 {
		goto cn
	}
	gd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gd {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gd + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	aH = e
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	aI = m.Env.PyObject_VectorcallMethod(m, j6, b+144, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aI
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ge {
		goto aS
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gf
	if gf != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gg {
		goto aT
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gh
	if gh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aT:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ci
	if aI == ci {
		gm = ci
		goto aQ
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gi {
		goto aU
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gj
	if gj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aU:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gk
	aJ = gk
	goto e
ch:
	if i != 0 {
		goto cq
	}
	fT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fT + 78533
	jC = m.G41
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_Format(m, jD, fT+8717, b+16)
	a = m.M
	fU = 0
	jF = m.G5
	j = fU
	k = jF
	r = 1646
	l = g
	n = h
	o = y
	p = e
	q = fU
	goto a
cj:
	jy = m.G22
	if e == jy {
		goto aV
	}
	jz = m.G21
	if e == jz {
		goto aV
	}
	jA = m.G5
	if e != jA {
		goto cr
	}
aV:
	jB = m.G22
	gc = base.B2i32(e == jB)
	goto aR
cr:
	fR = 0
	fS = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fR <= fS {
		gc = fS
		goto aR
	}
	gm = fR
	goto aQ
cq:
	fV = 0
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[420])))
	fW = m.Env.PySequence_Contains(m, i, jH)
	a = m.M
	jI = m.G5
	if !(fV <= fW) {
		t = jI
		u = 1646
		v = fV
		goto b
	}
	if fW != 0 {
		aJ = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	fX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fX {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fX + 1
cs:
	cg = 1647
	jJ = m.G5
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		t = jJ
		u = cg
		v = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	fY = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	z = m.Env.PyObject_VectorcallMethod(m, jL, b+144, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	fZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fZ {
		goto aW
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f0
	if f0 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f1 {
		goto aX
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f2
	if f2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aX:
	jM = m.G5
	if z == 0 {
		t = jM
		u = cg
		v = 0
		goto b
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f3 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = f3 + 1
ct:
	f4 = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = z
	A = m.Env.PyObject_VectorcallMethod(m, jO, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	f5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if f5 < 1073741824 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	jP = m.G5
	if A != 0 {
		goto cv
	}
	aO = jP
	aP = cg
	aQ = g
	aR = h
	aS = y
	aT = e
	aU = i
	goto j
cu:
	ch = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	f7 = ch
cx:
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f8
	if f8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto N
cw:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f6 {
		goto N
	}
	f7 = f6
	goto cx
cv:
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[417])))
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f9
	ga = Fn8163(m, A, jR)
	a = m.M
	jS = m.G5
	if !(f9 <= ga) {
		t = jS
		u = 1648
		v = A
		goto b
	}
	if ga == 0 {
		goto cy
	}
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[420])))
	jV = m.G21
	jW = m.Env.PyObject_SetItem(m, i, jU, jV)
	a = m.M
	jX = m.G5
	if 0 <= jW {
		aJ = A
		goto e
	}
	t = jX
	u = 1649
	v = A
	goto b
cy:
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[419])))
	gb = Fn8163(m, A, jZ)
	a = m.M
	j0 = m.G5
	if !(0 <= gb) {
		t = j0
		u = 1650
		v = A
		goto b
	}
	if gb == 0 {
		aJ = A
		goto e
	}
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[420])))
	j3 = m.Env.PyObject_SetItem(m, i, j2, y)
	a = m.M
	j4 = m.G5
	if 0 <= j3 {
		aJ = A
		goto e
	}
	t = j4
	u = 1651
	v = A
	goto b
cn:
	I = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = I
	if I == 0 {
		t = f
		u = 1645
		v = 0
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if aG < 1073741824 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
O:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	aH = I
	goto cp
cz:
	*(*int32)(unsafe.Add(a, uint32(I))) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	if aG == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aG
	if aG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto O
}
func Fn11346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, g3, b, c, g4, g5, cg, bg, g6, g7, g8, g9, ha, hb, ch, bh int32
	var hc, ci, hd, he, ai, cj, ck, hf, cl, cm, hg, bi, hh, am, cn, co int32
	var hi, hj, hk, cp, D, hl, cq, hm, cr, hn, ho, u, bj, cs, ct, hp int32
	var cu, bk, hq, cv, hr, hs, aj, ht, hu, aQ, bl, cw, cx, cy, cz, cA int32
	var an, cB, cC, hv, cD, cE, aR, cF, cG, cH, cI, cJ, cK, bm, cL, cM int32
	var hw, hx, hy, cN, bn, hz, cO, hA, hB, ak, cP, cQ, hC, cR, hD, bo int32
	var hE, ao, cS, cT, hF, hG, hH, cU, E, hI, cV, hJ, cW, hK, hL, v int32
	var cX, cY, hM, cZ, bp, hN, c0, hO, hP, W, bq, hQ, hR, aS, br, c1 int32
	var c2, c3, c4, X, ap, c5, c6, hS, hT, hU, P, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, bs, bt, di, dj, Y, dk, hV, hW, hX, hY int32
	var Q, dl, hZ, h0, bu, dm, dn, do, dp, h1, aq, h2, h3, h4, h5, dq int32
	var dr, ds, dt, h6, h7, h8, du, ar, h9, ia, ib, ic, dv, dw, dx, as int32
	var id, ie, ig, ih, dy, dz, dA, at, ii, ij, ik, il, dB, dC, dD, au int32
	var im, in, io, ip, dE, dF, dG, iq, dH, bv, ir, dI, is, it, w, dJ int32
	var dK, bw, iu, iv, av, dL, dM, dN, dO, dP, dQ, bx, dR, dS, dT, dU int32
	var iw, ix, iy, by, dV, iz, iA, R, iB, iC, bz, bA, dW, dX, dY, dZ int32
	var d0, aw, d1, bB, iD, iE, d2, bC, d3, d4, d5, d6, d7, bD, iF, iG int32
	var iH, iI, F, d8, iJ, iK, aT, bE, d9, ea, eb, ec, ed, bF, ax, ee int32
	var iL, iM, bG, ef, eg, aU, eh, ei, ej, bH, ek, iN, el, bI, iO, em int32
	var iP, iQ, S, iR, en, iS, iT, iU, eo, iV, iW, bJ, ep, eq, er, e int32
	var G, iX, iY, iZ, aV, i0, es, et, aW, i1, eu, ev, ew, ex, i2, ey int32
	var i3, ez, ay, i4, i5, i6, i7, eA, eB, eC, i8, i9, az, ja, jb, jc int32
	var jd, eD, eE, eF, eG, eH, eI, je, eJ, jf, eK, bK, jg, eL, jh, ji int32
	var o, eM, eN, jj, jk, jl, bL, eO, bM, eP, eQ, eR, aX, eS, eT, jm int32
	var jn, jo, jp, jq, eU, jr, eV, p, eW, eX, bN, js, jt, eY, eZ, Z int32
	var aA, e0, e1, e2, ju, bO, jv, aB, e3, e4, jw, jx, jy, e5, bP, aa int32
	var jz, jA, jB, jC, e6, e7, d, e8, e9, aC, jD, f, fa, jE, jF, bQ int32
	var fb, jG, fc, H, jH, jI, jJ, jK, jL, aY, fd, fe, jM, ff, jN, aZ int32
	var bR, fg, fh, fi, fj, fk, aD, fl, fm, bS, bT, bU, jO, jP, fn, fo int32
	var jQ, bV, fp, jR, fq, I, jS, jT, jU, jV, jW, a0, fr, fs, jX, jY int32
	var jZ, j0, j1, ft, j2, bW, j3, j4, j5, bX, fu, j6, j7, bY, j8, j9 int32
	var fv, ka, bZ, kb, kc, fw, fx, kd, a1, ke, fy, kf, fz, kg, b0, kh int32
	var ki, kj, J, kk, kl, km, kn, ko, a2, fA, fB, b1, b2, T, fC, kp int32
	var kq, g, fD, fE, aE, kr, ks, kt, ku, fF, fG, fH, kv, fI, b3, kw int32
	var fJ, kx, ky, ab, fK, fL, kz, fM, fN, fO, kA, fP, b4, kB, fQ, kC int32
	var kD, x, a3, b5, b6, fR, fS, fT, fU, kE, kF, kG, kH, y, fV, fW int32
	var kI, fX, kJ, fY, kK, kL, b7, fZ, f0, a4, f1, f2, f3, b8, f4, kM int32
	var f5, a5, f6, f7, f8, aF, kN, kO, kP, kQ, f9, ga, gb, aG, kR, kS int32
	var kT, kU, gc, gd, ge, aH, kV, kW, kX, kY, gf, gg, gh, ac, gi, aI int32
	var kZ, k0, k1, k2, gj, gk, gl, K, a6, gm, k3, k4, k5, gn, q, gp int32
	var gq, aJ, L, aK, k6, k7, k8, k9, gr, gs, gt, U, a7, la, lb, lc int32
	var ld, gu, N, gv, gw, aL, z, le, lf, lg, lh, li, ad, gx, lj, lk int32
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, b9, gH, gI, a8, ca, gJ, ll int32
	var gK, cb, gL, lm, gM, ln, lo, lp, a9, gN, gO, gP, gQ, cc, gR, r int32
	var s, t, h, i, j, k, gS, gT, aM, ba, l, n, A, B, C, bb int32
	var gU, gV, bc, bd, be, gW, gX, ae, af, gY, gZ, V, O, ag, bf, g0 int32
	var g1, lq, g2, ah, al, cd, lr, ce, cf int32
	var ls, lt, aN, aO float64
	var lu int64
	_ = iU
	aP = 0
	g3 = m.G0
	b = g3 - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch g4 {
	case 0:
		goto a5
	case 1:
		goto a6
	case 2:
		goto a7
	default:
		ce = b
		cf = aP
	}
K:
	m.G0 = ce + 80
	return cf
L:
	lr = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	ce = cd
	cf = lr
	goto K
j:
	*(*int32)(unsafe.Add(a, uint32(ah)+56)) = -1
	Fn11132(m, ah)
	a = m.M
	cd = al
	goto L
g:
	bf = *(*int32)(unsafe.Add(a, uint32(O)+68))
	if bf == 0 {
		goto w
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g0 {
		goto w
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g1
	if g1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
w:
	lq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if lq == 0 {
		ah = V
		al = O
		goto j
	}
	g2 = m.G1
	Fn11292(m)
	a = m.M
	Fn11121(m, g2+40486, ag, g2+2982)
	a = m.M
	ah = V
	al = O
	goto j
p:
	if ae == 0 {
		V = l0
		O = b
		ag = af
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gY {
		V = l0
		O = b
		ag = af
		goto g
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gZ
	if gZ != 0 {
		V = l0
		O = b
		ag = af
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	V = l0
	O = b
	ag = af
	goto g
M:
	gW = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gW {
		ae = bc
		af = bd
		goto p
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gX
	if gX != 0 {
		ae = bc
		af = bd
		goto p
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	ae = bc
	af = bd
	goto p
f:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb == 0 {
		goto x
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gU {
		goto x
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gV
	if gV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
x:
	if C == 0 {
		ae = A
		af = B
		goto p
	}
	bc = A
	bd = B
	be = C
	goto M
c:
	A = 0
	B = l
	C = n
	goto f
N:
	l = 858
	n = 0
	goto c
q:
	l = ba
	n = 0
	goto c
O:
	l = 861
	n = 0
	goto c
m:
	l = 866
	n = aM
	goto c
d:
	if k == 0 {
		A = h
		B = i
		C = j
		goto f
	}
	gS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gS {
		A = h
		B = i
		C = j
		goto f
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gT
	if gT != 0 {
		A = h
		B = i
		C = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	A = h
	B = i
	C = j
	goto f
e:
	h = r
	i = s
	j = 0
	k = t
	goto d
P:
	G = 0
y:
	iX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iZ = Fn11264(m, e, iX, b+64, b+68, b+72, iY)
	a = m.M
	switch iZ + 1 {
	case 0:
		h = 0
		i = 874
		j = G
		k = e
		goto d
	case 1:
		goto a8
	default:
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i0
	if aV == 0 {
		goto z
	}
	es = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < es {
		goto z
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = et
	if et != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
z:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i1
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eu
	if aW == eu {
		goto A
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ev {
		goto A
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ew
	if ew != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i2 = m.G5
	if ex == i2 {
		goto a9
	}
	ey = 0
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ez = m.Env.PySequence_Contains(m, ex, i3)
	a = m.M
	if ez < ey {
		gR = ey
		goto Q
	}
	if ez == 0 {
		goto y
	}
a9:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i4 = m.G22
	if ay == i4 {
		goto R
	}
	i5 = m.G21
	if ay == i5 {
		goto R
	}
	i6 = m.G5
	if ay != i6 {
		goto ba
	}
R:
	i7 = m.G22
	eC = base.B2i32(ay == i7)
bb:
	if eC == 0 {
		goto bc
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i9 = m.G5
	if i8 == i9 {
		goto y
	}
bc:
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ja = m.G22
	if az == ja {
		goto S
	}
	jb = m.G21
	if az == jb {
		goto S
	}
	jc = m.G5
	if az != jc {
		goto bd
	}
S:
	jd = m.G22
	eJ = base.B2i32(az == jd)
be:
	if eJ == 0 {
		goto B
	}
	jf = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[424])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jg = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if eL == 0 {
		goto bf
	}
	jh = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, bK, eK)
	a = m.M
	o = jh
bg:
	eM = 879
	if o != 0 {
		goto bh
	}
	h = 0
	i = eM
	j = G
	k = e
	goto d
k:
	ix = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iy = m.G5
	if ix == iy {
		goto bi
	}
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	dV = 871
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[425])))
	R = Fn11106(m, iA)
	a = m.M
	if R == by {
		l = dV
		n = by
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iC = m.G27
	if iB == iC {
		goto bj
	}
	d0 = -2147483646
	aw = R
	d1 = b + 20
	bB = 0
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB
	iD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iE
	d2 = 0
	bC = Fn11107(m, aw, d1, d0, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	Fn11087(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d3 {
		goto T
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d4
	if d4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	if bC == 0 {
		ba = dV
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bD = bC
U:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bD
	iF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iG = m.G5
	if iF == iG {
		goto bl
	}
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[425])))
	F = Fn11106(m, iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	d8 = 872
	if F == 0 {
		ba = d8
		goto q
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iK = m.G27
	if iJ == iK {
		goto bm
	}
	ed = -2147483646
	bF = 0
	ax = F
	ee = b + 20
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	iL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iM
	bG = Fn11107(m, ax, ee, ed, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	Fn11087(m, bF)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ef {
		goto V
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eg
	if eg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
V:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	if bG == aU {
		A = aU
		B = d8
		C = aU
		goto f
	}
	bH = bG
W:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bH
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ek
	iN = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[426])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iO = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	em = *(*int32)(unsafe.Add(a, uint32(iO)+72))
	if em == ek {
		goto bo
	}
	iP = m.T0[em].(func(*base.Module, int32, int32) int32)(m, bI, el)
	a = m.M
	S = iP
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	if S != 0 {
		goto bq
	}
	V = l0
	O = b
	ag = 874
	goto g
r:
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < dU {
		ah = l0
		al = b
		goto j
	}
	iw = m.G5
	*(*int32)(unsafe.Add(a, uint32(iw))) = dU + 1
	ah = l0
	al = b
	goto j
br:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dR {
		goto r
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = dS
	if dS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	goto r
bs:
	Fn11143(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	cd = b
	goto L
X:
	l = 868
	n = 0
	goto c
Y:
	if du != 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h9 = m.G22
	if ar == h9 {
		goto Z
	}
	ia = m.G21
	if ar == ia {
		goto Z
	}
	ib = m.G5
	if ar != ib {
		goto bt
	}
Z:
	ic = m.G22
	dx = base.B2i32(ar == ic)
bu:
	if dx != 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	id = m.G22
	if as == id {
		goto aa
	}
	ie = m.G21
	if as == ie {
		goto aa
	}
	ig = m.G5
	if as != ig {
		goto bv
	}
aa:
	ih = m.G22
	dA = base.B2i32(as == ih)
bw:
	if dA != 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ii = m.G22
	if at == ii {
		goto ab
	}
	ij = m.G21
	if at == ij {
		goto ab
	}
	ik = m.G5
	if at != ik {
		goto bx
	}
ab:
	il = m.G22
	dD = base.B2i32(at == il)
by:
	if dD != 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	im = m.G22
	if au == im {
		goto ac
	}
	in = m.G21
	if au == in {
		goto ac
	}
	io = m.G5
	if au != io {
		goto bz
	}
ac:
	ip = m.G22
	dG = base.B2i32(au == ip)
bA:
	if dG != 0 {
		goto k
	}
	iq = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[426])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ir = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if dI == 0 {
		goto bB
	}
	is = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, bv, dH)
	a = m.M
	w = is
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	dJ = 868
	if w == 0 {
		V = l0
		O = b
		ag = dJ
		goto g
	}
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dK {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dK + 1
bD:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[427])))
	av = m.Env.PyObject_VectorcallMethod(m, iv, b+16, int32(-2147483647), bw)
	a = m.M
	Fn11087(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	dL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dL {
		goto ad
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dM
	if dM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	if av == dN {
		V = l0
		O = b
		ag = dJ
		goto g
	}
	dO = Fn11343(m, l0, av, b+76)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dP {
		goto ae
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dQ
	if dQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ae:
	if dO == 1 {
		goto bs
	}
	if dO == 0 {
		goto br
	}
	goto X
a7:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dt
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h8
	if l2 != 0 {
		e = ds
		goto P
	}
	r = dt
	s = 899
	t = ds
	goto e
a6:
	if l2 == 0 {
		goto X
	}
	goto r
a5:
	g5 = m.G5
	if l2 == g5 {
		goto bE
	}
	cg = 845
	bg = 0
	if l2 == bg {
		l = cg
		n = bg
		goto c
	}
	g6 = m.G1
	g7 = m.G10
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetString(m, g8, g6+36199)
	a = m.M
	l = cg
	n = bg
	goto c
bE:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ha = m.G5
	if g9 != ha {
		goto af
	}
	hb = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[428])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hc = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if ci == 0 {
		goto bF
	}
	hd = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, bh, ch)
	a = m.M
	ai = hd
bG:
	if ai != 0 {
		goto bH
	}
	l = 857
	n = 0
	goto c
s:
	hw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hx = m.G5
	if hw != hx {
		goto ag
	}
	hy = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[429])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hz = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(hz)+72))
	if cO == 0 {
		goto bI
	}
	hA = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, bn, cN)
	a = m.M
	ak = hA
bJ:
	if ak != 0 {
		goto bK
	}
	l = 860
	n = 0
	goto c
af:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
	cm = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[430])))
	bi = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[425])))
	hh = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hg, bi, hh)
	a = m.M
	if am == cl {
		goto bL
	}
	cn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cn {
		D = am
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cn + 1
	D = am
ah:
	hl = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[431])))
	hm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if cr == 0 {
		goto bM
	}
	hn = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, D, cq)
	a = m.M
	u = hn
bN:
	bj = 858
	if u == 0 {
		l = bj
		n = D
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto ai
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ct
	if ct != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	hp = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[428])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hq = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if cv == 0 {
		goto bO
	}
	hr = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, bk, cu)
	a = m.M
	aj = hr
bP:
	if aj != 0 {
		goto bQ
	}
	A = u
	B = bj
	C = 0
	goto f
bF:
	he = m.Env.PyObject_GetAttr(m, bh, ch)
	a = m.M
	ai = he
	goto bG
bH:
	cj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cj {
		goto aj
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ck
	if ck != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aj:
	hf = m.G5
	if ai == hf {
		goto s
	}
	goto af
bL:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bR
	}
	hi = m.G13
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_GivenExceptionMatches(m, co, hj)
	a = m.M
	if hk == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	cp = Fn11124(m, bi)
	a = m.M
	if cp == 0 {
		goto N
	}
	D = cp
	goto ah
bM:
	ho = m.Env.PyObject_GetAttr(m, D, cq)
	a = m.M
	u = ho
	goto bN
bO:
	hs = m.Env.PyObject_GetAttr(m, bk, cu)
	a = m.M
	aj = hs
	goto bP
bQ:
	ht = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hu = m.G27
	if ht == hu {
		goto bS
	}
	cA = b + 20
	an = u
	cB = 0
	cC = -2147483646
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cB
	hv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hv
	cD = 0
	cE = Fn11107(m, an, cA, cC, cD)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aR == cD {
		goto C
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cF {
		goto C
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cG
	if cG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cH {
		goto ak
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cI
	if cI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ak:
	cJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cJ {
		goto al
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cK
	if cK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
al:
	if cE == 0 {
		ba = bj
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cE
	cL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cL {
		goto s
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = cM
	if cM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto s
bS:
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	bl = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cw {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cw + 1
bU:
	cx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cx {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cx + 1
bV:
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cy {
		goto am
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cz
	if cz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	cA = b + 16
	an = bl
	cB = aQ
	cC = 3
	goto bT
t:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	dk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dk {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dk + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	hV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hX
	hY = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	if Q == 0 {
		goto bX
	}
	dl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dl {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dl + 1
bY:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[433])))
	bu = m.Env.PyObject_VectorcallMethod(m, h0, b+16, int32(-2147483647), Q)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dm {
		goto an
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn
	if dn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < do {
		goto ao
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dp
	if dp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if bu != 0 {
		goto bZ
	}
bX:
	l = 863
	n = 0
	goto c
ag:
	cR = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[430])))
	bo = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[425])))
	hE = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hD, bo, hE)
	a = m.M
	if ao == 0 {
		goto b0
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cS {
		E = ao
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cS + 1
	E = ao
ap:
	hI = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[431])))
	hJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if cW == 0 {
		goto b1
	}
	hK = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, E, cV)
	a = m.M
	v = hK
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	if v != 0 {
		goto b3
	}
	bc = 0
	bd = 861
	be = E
	goto M
bI:
	hB = m.Env.PyObject_GetAttr(m, bn, cN)
	a = m.M
	ak = hB
	goto bJ
bK:
	cP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cP {
		goto aq
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ
	if cQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aq:
	hC = m.G5
	if ak == hC {
		goto t
	}
	goto ag
b0:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto b4
	}
	hF = m.G13
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, cT, hG)
	a = m.M
	if hH == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	cU = Fn11124(m, bo)
	a = m.M
	if cU == 0 {
		goto O
	}
	E = cU
	goto ap
b1:
	hL = m.Env.PyObject_GetAttr(m, E, cV)
	a = m.M
	v = hL
	goto b2
b3:
	cX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cX {
		goto ar
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cY
	if cY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	hM = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[429])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hN = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if c0 == 0 {
		goto b5
	}
	hO = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, bp, cZ)
	a = m.M
	W = hO
b6:
	bq = 861
	if W == 0 {
		ba = bq
		goto q
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hR = m.G27
	if hQ == hR {
		goto b7
	}
	X = 0
	ap = v
	c5 = b + 16 | 4
	c6 = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	hS = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hT
	hU = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	if P == 0 {
		A = X
		B = bq
		C = W
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c7 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = c7 + 1
b9:
	c8 = m.Env.PyObject_Vectorcall(m, ap, c5, c6, P)
	a = m.M
	if X == 0 {
		goto D
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c9 {
		goto D
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = da
	if da != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	db = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < db {
		goto as
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dc
	if dc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	dd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dd {
		goto at
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = de
	if de != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dg {
		goto au
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dh
	if dh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	if c8 == bs {
		A = df
		B = bq
		C = bs
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c8
	di = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < di {
		goto t
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dj
	if dj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto t
b5:
	hP = m.Env.PyObject_GetAttr(m, bp, cZ)
	a = m.M
	W = hP
	goto b6
b7:
	aS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c1 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c1 + 1
ca:
	c2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c2 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c2 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto av
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
av:
	X = br
	ap = aS
	c5 = b + 16
	c6 = 3
	goto b8
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bu
	h1 = m.G5
	if bu != h1 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h2 = m.G22
	if aq == h2 {
		goto aw
	}
	h3 = m.G21
	if aq == h3 {
		goto aw
	}
	h4 = m.G5
	if aq != h4 {
		goto cc
	}
aw:
	h5 = m.G22
	du = base.B2i32(aq == h5)
	goto Y
cc:
	dq = 0
	dr = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if dq <= dr {
		du = dr
		goto Y
	}
	aM = dq
	goto m
bt:
	dv = 0
	dw = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	if dw < dv {
		aM = dv
		goto m
	}
	dx = dw
	goto bu
bv:
	dy = 0
	dz = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if dz < dy {
		aM = dy
		goto m
	}
	dA = dz
	goto bw
bx:
	dB = 0
	dC = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	if dC < dB {
		aM = dB
		goto m
	}
	dD = dC
	goto by
bz:
	dE = 0
	dF = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	if dF < dE {
		aM = dE
		goto m
	}
	dG = dF
	goto bA
bB:
	it = m.Env.PyObject_GetAttr(m, bv, dH)
	a = m.M
	w = it
	goto bC
bi:
	d5 = m.G5
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < d6 {
		bD = d5
		goto U
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = d6 + 1
	bD = d7
	goto U
bj:
	bz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dW {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dW + 1
cd:
	dX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dX {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dX + 1
ce:
	dY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dY {
		goto ax
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dZ
	if dZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ax:
	d0 = 3
	aw = bz
	d1 = b + 16
	bB = bA
	goto bk
bl:
	eh = m.G5
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ei {
		bH = eh
		goto W
	}
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(ej))) = ei + 1
	bH = ej
	goto W
bm:
	aT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d9 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d9 + 1
cf:
	ea = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ea {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ea + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	eb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eb {
		goto ay
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ec
	if ec != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ay:
	ed = 3
	bF = bE
	ax = aT
	ee = b + 16
	goto bn
bo:
	iQ = m.Env.PyObject_GetAttr(m, bI, el)
	a = m.M
	S = iQ
	goto bp
bq:
	iR = m.G5
	if S == iR {
		en = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = en + 19817
		iS = m.G4
		iT = *(*int32)(unsafe.Add(a, uint32(iS)))
		iU = m.Env.PyErr_Format(m, iT, en+122409, b)
		a = m.M
		l = 874
		n = 0
		goto c
	}
	eo = 0
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[427])))
	bJ = Fn11267(m, S, eo, iW, b+60, b+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	if bJ == 0 {
		l = 874
		n = eo
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto az
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eq
	if eq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
az:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = er
	e = bJ
	goto P
Q:
	r = gR
	s = 875
	t = e
	goto e
B:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kr = m.G22
	if aE == kr {
		goto aA
	}
	ks = m.G21
	if aE == ks {
		goto aA
	}
	kt = m.G5
	if aE != kt {
		goto ch
	}
aA:
	ku = m.G22
	fH = base.B2i32(aE == ku)
ci:
	if fH == 0 {
		goto aB
	}
	kv = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[424])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kw = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if fJ == 0 {
		goto cj
	}
	kx = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, b3, fI)
	a = m.M
	ab = kx
ck:
	fK = 883
	if ab != 0 {
		goto cl
	}
	h = 0
	i = fK
	j = G
	k = e
	goto d
aC:
	h = 0
	i = 880
	j = G
	k = e
	goto d
cm:
	h = 0
	i = 880
	j = d
	k = e
	goto d
a8:
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eF {
		goto aD
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eG
	if eG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		ah = l0
		al = b
		goto j
	}
	je = m.G5
	*(*int32)(unsafe.Add(a, uint32(je))) = eI + 1
	ah = l0
	al = b
	goto j
ba:
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if eB < eA {
		gR = eA
		goto Q
	}
	eC = eB
	goto bb
bd:
	eD = 0
	eE = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	if eD <= eE {
		eJ = eE
		goto be
	}
	r = eD
	s = 878
	t = e
	goto e
bf:
	ji = m.Env.PyObject_GetAttr(m, bK, eK)
	a = m.M
	o = ji
	goto bg
bh:
	eN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eN {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eN + 1
cn:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jj
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	bL = m.Env.PyObject_VectorcallMethod(m, jl, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	eO = *(*int32)(unsafe.Add(a, uint32(o)))
	if eO < 1073741824 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
E:
	if bL != 0 {
		goto cp
	}
	h = 0
	i = eM
	j = G
	k = e
	goto d
co:
	bM = eO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM == 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eQ = bM
cr:
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eR
	if eR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto E
cq:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eP {
		goto E
	}
	eQ = eP
	goto cr
cp:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bL
	if aX == 0 {
		goto F
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eS {
		goto F
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eT
	if eT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
F:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jo = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[436])))
	jp = m.Env.PyObject_GetOptionalAttr(m, jn, jo, b+16)
	a = m.M
	if jp != 0 {
		goto cs
	}
	jq = m.G22
	eU = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < eU {
		goto ct
	}
	jr = m.G22
	*(*int32)(unsafe.Add(a, uint32(jr))) = eU + 1
ct:
	eV = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eV
	Z = eV
	aA = 1
u:
	e0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e0 {
		goto aE
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e1
	if e1 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if aA != 0 {
		goto B
	}
	e2 = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[430])))
	bO = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[437])))
	jv = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, ju, bO, jv)
	a = m.M
	if aB == 0 {
		goto cu
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e3 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = e3 + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	aa = aB
cw:
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jB = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[438])))
	jC = m.Env.PyObject_GetOptionalAttr(m, jA, jB, b+16)
	a = m.M
	if jC != 0 {
		goto cx
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e6 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = e6 + 1
cy:
	d = aa
cz:
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e8 {
		goto aF
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e9
	if e9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jD = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aC != jD {
		goto cA
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jE = m.G25
	if fa != jE {
		goto cB
	}
	ls = *(*float64)(unsafe.Add(a, uint32(d)+8))
	lt = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(ls, lt) != 0 {
		goto a
	}
	g = 1
b:
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fD {
		goto aG
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fE
	if fE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	if g != 0 {
		goto y
	}
	goto B
cs:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	eW = 880
	if p == 0 {
		h = 0
		i = eW
		j = G
		k = e
		goto d
	}
	eX = m.G22
	bN = base.B2i32(p == eX)
	if p == eX {
		Z = p
		aA = bN
		goto u
	}
	js = m.G21
	if p == js {
		Z = p
		aA = bN
		goto u
	}
	jt = m.G5
	if p == jt {
		Z = p
		aA = bN
		goto u
	}
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if eZ < eY {
		r = eY
		s = eW
		t = e
		goto e
	}
	Z = p
	aA = eZ
	goto u
cu:
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 == 0 {
		goto aH
	}
	jw = m.G13
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = m.Env.PyErr_GivenExceptionMatches(m, e4, jx)
	a = m.M
	if jy != 0 {
		goto cC
	}
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e5
	r = e5
	s = 880
	t = e
	goto e
aH:
	bP = Fn11124(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	if bP == 0 {
		goto aC
	}
	aa = bP
	goto cw
cC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
cx:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e7 == 0 {
		goto aC
	}
	d = e7
	goto cz
G:
	goto cm
cD:
	kp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = base.B2i32(kp-kq == 0)
	goto b
h:
	fC = 0
	if fC <= T {
		g = T
		goto b
	}
	h = fC
	i = 880
	j = d
	k = e
	goto d
H:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	T = b2
	goto h
l:
	J = m.Env.PyObject_RichCompare(m, d, f, int32(2))
	a = m.M
	if J == 0 {
		goto G
	}
	kk = m.G22
	if J == kk {
		goto aI
	}
	kl = m.G21
	if J == kl {
		goto aI
	}
	km = m.G5
	if J != km {
		goto cE
	}
aI:
	kn = m.G22
	a2 = base.B2i32(J == kn)
cF:
	fA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fA {
		T = a2
		goto h
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fB
	if fB != 0 {
		T = a2
		goto h
	}
	b1 = J
	b2 = a2
	goto H
cG:
	ki = m.G30
	if fx != ki {
		goto l
	}
	kj = Fn11347(m, d, f)
	a = m.M
	g = kj
	goto b
a:
	g = 0
	goto b
cA:
	jM = m.G24
	if aC != jM {
		goto cH
	}
	if d == f {
		g = 1
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jN = m.G24
	if ff != jN {
		goto cI
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aZ != bR {
		goto cJ
	}
	aD = int32(uint32(aZ) >> 3)
cK:
	if aD == 0 {
		g = 1
		goto b
	}
	if aD == 1 {
		goto cD
	}
	fl = aD << 2
	fm = 8
	bS = aD
	bT = f + fl + fm
	bU = d + fl + fm
cL:
	jO = *(*int32)(unsafe.Add(a, uint32(bU)))
	jP = *(*int32)(unsafe.Add(a, uint32(bT)))
	fn = jO - jP
	if uint32(bS) < 2 {
		goto cM
	}
	fo = -4
	if fn == 0 {
		bS = bS + -1
		bT = bT + fo
		bU = bU + fo
		goto cL
	}
cM:
	g = base.B2i32(fn == 0)
	goto b
cB:
	jF = m.G24
	if fa != jF {
		goto l
	}
	aN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(bQ) {
		goto cN
	}
	fb = 1
	jG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_ne(aN, base.F64_convert_i32_s(jG*(fb-bQ&3))) != 0 {
		goto a
	}
	g = fb
	goto b
cN:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aN)<<1) {
		goto a
	}
	fc = bQ & 3
	if base.F64_ge(aN, float64(0)) == 0 {
		goto cO
	}
	if 1 < uint32(fc) {
		goto a
	}
	if base.F64_lt(aN, float64(1.073741824e+09)) != 0 {
		goto a
	}
cP:
	H = m.Env.PyObject_RichCompare(m, d, f, int32(2))
	a = m.M
	if H == 0 {
		goto G
	}
	jH = m.G22
	if H == jH {
		goto aJ
	}
	jI = m.G21
	if H == jI {
		goto aJ
	}
	jJ = m.G5
	if H != jJ {
		goto cQ
	}
aJ:
	jK = m.G22
	aY = base.B2i32(H == jK)
cR:
	fd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fd {
		T = aY
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fe
	if fe == 0 {
		b1 = H
		b2 = aY
		goto H
	}
	T = aY
	goto h
cO:
	if fc == 0 {
		goto a
	}
	if base.F64_gt(aN, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto cP
cQ:
	jL = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	aY = jL
	goto cR
cH:
	jX = m.G26
	if aC != jX {
		goto cS
	}
	if d != f {
		goto cT
	}
	g = 1
	goto b
cI:
	jQ = m.G25
	if ff != jQ {
		goto l
	}
	aO = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bV) {
		goto cU
	}
	fp = 1
	jR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(aO, base.F64_convert_i32_s(jR*(fp-bV&3))) != 0 {
		goto a
	}
	g = fp
	goto b
cJ:
	fg = 3
	fh = aZ & fg
	if fh != bR&fg {
		g = 0
		goto b
	}
	fi = 0
	fj = 3
	fk = int32(uint32(aZ) >> (uint(fj) % 32))
	if base.B2i32(fk-int32(uint32(bR)>>(uint(fj)%32)) != fi)&base.B2i32(fh != 1) != 0 {
		g = fi
		goto b
	}
	aD = fk
	goto cK
cU:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aO)<<1) {
		goto a
	}
	fq = bV & 3
	if base.F64_ge(aO, float64(0)) == 0 {
		goto cV
	}
	if 1 < uint32(fq) {
		goto a
	}
	if base.F64_lt(aO, float64(1.073741824e+09)) != 0 {
		goto a
	}
cW:
	I = m.Env.PyObject_RichCompare(m, d, f, int32(2))
	a = m.M
	if I == 0 {
		goto G
	}
	jS = m.G22
	if I == jS {
		goto aK
	}
	jT = m.G21
	if I == jT {
		goto aK
	}
	jU = m.G5
	if I != jU {
		goto cX
	}
aK:
	jV = m.G22
	a0 = base.B2i32(I == jV)
cY:
	fr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fr {
		T = a0
		goto h
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fs
	if fs == 0 {
		b1 = I
		b2 = a0
		goto H
	}
	T = a0
	goto h
cV:
	if fq == 0 {
		goto a
	}
	if base.F64_gt(aO, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto cW
cX:
	jW = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	a0 = jW
	goto cY
cS:
	j1 = m.G30
	if aC != j1 {
		goto cZ
	}
	if d != f {
		goto c0
	}
	g = 1
	goto b
cT:
	jY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jZ = m.G26
	if jY != jZ {
		goto l
	}
	j0 = m.Env.PyUnicode_Equal(m, d, f)
	a = m.M
	g = base.B2i32(j0 != 0)
	goto b
cZ:
	kc = m.G31
	if aC != kc {
		goto l
	}
	fw = 1
	if d == f {
		g = fw
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kd = m.G31
	if fx != kd {
		goto cG
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ke = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a1 != ke {
		goto a
	}
	if a1 == 0 {
		g = fw
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	fz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	if kf != kg {
		goto a
	}
	b0 = 1
	if a1 == b0 {
		g = b0
		goto b
	}
	kh = m.Env.Memcmp(m, fy, fz, a1)
	a = m.M
	if kh == 0 {
		g = b0
		goto b
	}
	goto a
c0:
	ft = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j2 = m.G30
	if ft != j2 {
		goto c1
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bW != j3 {
		goto a
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if j4 != j5 {
		goto a
	}
	bX = 1
	if bW == bX {
		g = bX
		goto b
	}
	fu = 16
	j6 = m.Env.Memcmp(m, d+fu, f+fu, bW)
	a = m.M
	if j6 != 0 {
		goto a
	}
	g = bX
	goto b
c1:
	j7 = m.G31
	if ft != j7 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bY != j8 {
		goto a
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	fv = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	if j9 != ka {
		goto a
	}
	bZ = 1
	if bY == bZ {
		g = bZ
		goto b
	}
	kb = m.Env.Memcmp(m, d+16, fv, bY)
	a = m.M
	if kb != 0 {
		goto a
	}
	g = bZ
	goto b
cE:
	ko = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	a2 = ko
	goto cF
ch:
	fF = 0
	fG = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	if fF <= fG {
		fH = fG
		goto ci
	}
	r = fF
	s = 883
	t = e
	goto e
i:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kN = m.G22
	if aF == kN {
		goto aL
	}
	kO = m.G21
	if aF == kO {
		goto aL
	}
	kP = m.G5
	if aF != kP {
		goto c2
	}
aL:
	kQ = m.G22
	gb = base.B2i32(aF == kQ)
c3:
	if gb != 0 {
		goto aM
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kR = m.G22
	if aG == kR {
		goto aN
	}
	kS = m.G21
	if aG == kS {
		goto aN
	}
	kT = m.G5
	if aG != kT {
		goto c4
	}
aN:
	kU = m.G22
	ge = base.B2i32(aG == kU)
c5:
	if ge != 0 {
		goto aM
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kV = m.G22
	if aH == kV {
		goto aO
	}
	kW = m.G21
	if aH == kW {
		goto aO
	}
	kX = m.G5
	if aH != kX {
		goto c6
	}
aO:
	kY = m.G22
	gh = base.B2i32(aH == kY)
c7:
	if gh == 0 {
		goto v
	}
aM:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	gi = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gi {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gi + 1
c8:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kZ = m.G22
	if aI == kZ {
		goto aP
	}
	k0 = m.G21
	if aI == k0 {
		goto aP
	}
	k1 = m.G5
	if aI != k1 {
		goto c9
	}
aP:
	k2 = m.G22
	gl = base.B2i32(aI == k2)
da:
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if gl != 0 {
		goto db
	}
	if a6 <= 1073741823 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = K
n:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	k6 = m.G22
	if aK == k6 {
		goto aQ
	}
	k7 = m.G21
	if aK == k7 {
		goto aQ
	}
	k8 = m.G5
	if aK != k8 {
		goto dd
	}
aQ:
	k9 = m.G22
	gt = base.B2i32(aK == k9)
de:
	U = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if gt != 0 {
		goto df
	}
	if a7 <= 1073741823 {
		goto dg
	}
	z = U
o:
	le = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lg
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = le
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	lu = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = base.I64_rotl(lu, int64(32))
	lh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lh
	li = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[439])))
	if ad != 0 {
		goto dh
	}
	h = z
	i = 889
	j = G
	k = e
	goto d
aR:
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
	goto i
aB:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f4 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < f4 {
		f5 = b8
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = f4 + 1
	kM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f5 = kM
di:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f5
	if a5 == 0 {
		goto i
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f6 {
		goto i
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f7
	if f7 != 0 {
		goto i
	}
	f8 = a5
	goto aR
cj:
	ky = m.Env.PyObject_GetAttr(m, b3, fI)
	a = m.M
	ab = ky
	goto ck
cl:
	fL = 0
	kz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fM = m.Env.PySequence_Contains(m, ab, kz)
	a = m.M
	if !(fL <= fM) {
		h = fL
		i = fK
		j = ab
		k = e
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fN {
		goto aS
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fO
	if fO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aS:
	if fM != 1 {
		goto aB
	}
	kA = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[424])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kB = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if fQ == 0 {
		goto dj
	}
	kC = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, b4, fP)
	a = m.M
	x = kC
dk:
	a3 = 0
	b5 = 884
	if x == a3 {
		r = a3
		s = b5
		t = e
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+52))
	fT = *(*int32)(unsafe.Add(a, uint32(fR)+56))
	if fT == 0 {
		goto aT
	}
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	if fU == 0 {
		goto aT
	}
	kE = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, x, b6)
	a = m.M
	y = kE
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if y != 0 {
		goto dl
	}
	h = a3
	i = b5
	j = x
	k = e
	goto d
dj:
	kD = m.Env.PyObject_GetAttr(m, b4, fP)
	a = m.M
	x = kD
	goto dk
aT:
	if fS == 0 {
		goto dm
	}
	kF = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	if kF != 0 {
		kG = Fn11310(m, x, b6)
		a = m.M
		y = kG
		goto aU
	}
dm:
	kH = Fn11311(m, x, b6)
	a = m.M
	y = kH
	goto aU
dl:
	fV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fV {
		goto aV
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fW
	if fW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aV:
	kI = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[440])))
	kJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if fY == 0 {
		goto dn
	}
	kK = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, y, fX)
	a = m.M
	b7 = kK
do:
	if b7 == 0 {
		r = a3
		s = b5
		t = e
		goto e
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fZ {
		goto aW
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f0
	if f0 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b7
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f1
	if a4 == f1 {
		goto i
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f2 {
		goto i
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f3
	if f3 != 0 {
		goto i
	}
	f8 = a4
	goto aR
dn:
	kL = m.Env.PyObject_GetAttr(m, y, fX)
	a = m.M
	b7 = kL
	goto do
I:
	r = cc
	s = 888
	t = e
	goto e
c2:
	f9 = 0
	ga = m.Env.PyObject_IsTrue(m, aF)
	a = m.M
	if ga < f9 {
		cc = f9
		goto I
	}
	gb = ga
	goto c3
aX:
	r = gQ
	s = 893
	t = e
	goto e
aY:
	r = gP
	s = 894
	t = e
	goto e
v:
	a8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a8 != 0 {
		goto dp
	}
	h = 0
	i = 899
	j = G
	k = e
	goto d
c4:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, aG)
	a = m.M
	if gd < gc {
		cc = gc
		goto I
	}
	ge = gd
	goto c5
c6:
	gf = 0
	gg = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	if gg < gf {
		cc = gf
		goto I
	}
	gh = gg
	goto c7
c9:
	gj = 0
	gk = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	if gk < gj {
		gQ = gj
		goto aX
	}
	gl = gk
	goto da
db:
	if 1073741823 < a6 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a6 + 1
dq:
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k3
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	gn = 0
	q = m.Env.PyObject_VectorcallMethod(m, k5, b+16, int32(-2147483646), gn)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gp {
		goto aZ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gq
	if gq != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aZ:
	if q == 0 {
		gQ = gn
		goto aX
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aJ < 1073741824 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	L = q
	goto n
dc:
	*(*int32)(unsafe.Add(a, uint32(K))) = a6 + 1
	gm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gm
	L = gm
	goto n
dr:
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	if aJ == 1073741823 {
		L = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		L = q
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	L = q
	goto n
dd:
	gr = 0
	gs = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if gs < gr {
		gP = gr
		goto aY
	}
	gt = gs
	goto de
df:
	if 1073741823 < a7 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a7 + 1
ds:
	lb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lb
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	gu = 0
	N = m.Env.PyObject_VectorcallMethod(m, ld, b+16, int32(-2147483646), gu)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gv {
		goto a0
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gw
	if gw != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a0:
	if N == 0 {
		gP = gu
		goto aY
	}
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aL {
		z = N
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL + 1
	if aL == 1073741823 {
		z = N
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL
	if aL != 0 {
		z = N
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	z = N
	goto o
dg:
	*(*int32)(unsafe.Add(a, uint32(U))) = a7 + 1
	la = *(*int32)(unsafe.Add(a, uint32(c)+60))
	z = la
	goto o
dh:
	gx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gx {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gx + 1
dt:
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[442])))
	gy = m.Env.PyObject_VectorcallMethod(m, lk, b+16, int32(-2147483646), ad)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gz {
		goto a1
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gA
	if gA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gB {
		goto a2
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gC
	if gC != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gD {
		goto a3
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gE
	if gE != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a3:
	gF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gF {
		goto a4
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gG
	if gG != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a4:
	if gy == 0 {
		h = 0
		i = 889
		j = G
		k = e
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gy
	gH = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gH {
		goto v
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gI
	if gI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	goto v
dp:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gJ {
		gK = ca
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gJ + 1
	ll = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gK = ll
du:
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = gK
	cb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gL = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gL {
		gM = cb
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gL + 1
	lm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gM = lm
dv:
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = gM
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e
	ln = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ln
	lo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lp
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a9 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gN {
		goto J
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gO
	if gO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ce = b
	cf = a8
	goto K
}
