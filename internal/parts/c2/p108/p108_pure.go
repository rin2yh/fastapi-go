//go:build !arm64 && !amd64

package p108

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p107"
	"unsafe"
)

func Fn412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, by, b, bz, L, N, af, bA, bB, w, O, ag, P, ah, q, bC int32
	var ai, aj, bD, bE, bF, ak, al, Q, am, D, R, E, an, bG, S, bH int32
	var x, ao, ap, bI, bJ, bK, aq, j, bL, ar, bM, as, bN, bO, k, at int32
	var au, bP, av, bQ, aw, bR, bS, f, ax, ay, bT, bU, bV, bW, az, aA int32
	var aB, aC, aD, T, bX, bY, g, aE, aF, bZ, U, b0, y, aG, aH, b1 int32
	var b2, b3, aI, r, V, b4, b5, b6, F, aJ, aK, aL, aM, aN, aO, e int32
	var aP, b7, W, b8, z, aQ, aR, b9, ca, cb, aS, l, cc, aT, cd, aU int32
	var ce, cf, i, aV, aW, aX, cg, aY, ch, aZ, ci, cj, h, G, a0, ck int32
	var cl, cm, cn, a1, a2, a3, a4, a5, a6, co, X, a7, cp, cq, a8, cr int32
	var Y, cs, A, a9, ba, ct, cu, cv, bb, n, cw, cx, Z, aa, bc, bd int32
	var be, bf, bg, B, s, bh, bi, bj, bk, bl, bm, bn, H, I, J, bo int32
	var bp, t, u, v, bq, br, ab, ac, ad, c, d, bs, o, p, bt, bu int32
	var K, bv, bw, bx, C int32
	var cy int64
	_ = bF
	ae = 0
	by = m.G0
	b = by - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	bz = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	if l3 == ae {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L <= -1 {
		goto b
	}
	if L == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 55907
	bC = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	if -1 < l2 {
		goto K
	}
	ai = q + 7219
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if -1 < l2 {
		goto M
	}
	aj = q + 27635
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, q+124861, b)
	a = m.M
b:
	bx = m.G1
	Fn249(m, bx+55900, 639, bx+3523)
	a = m.M
	C = 0
c:
	m.G0 = b + 48
	return C
l:
	an = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	bH = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bG, S, bH)
	a = m.M
	if x == 0 {
		goto O
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		j = x
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
	j = x
m:
	bL = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[3])))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if as == 0 {
		goto P
	}
	bN = m.T0[as].(func(*base.Module, int32, int32) int32)(m, j, ar)
	a = m.M
	k = bN
Q:
	if k != 0 {
		goto R
	}
	t = 0
	u = j
	v = 641
e:
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		c = t
		d = v
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br != 0 {
		c = t
		d = v
		goto a
	}
	ab = t
	ac = u
	ad = v
n:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	c = ab
	d = ad
a:
	bs = m.G1
	Fn249(m, bs+55900, d, bs+3523)
	a = m.M
	o = c
	p = 0
f:
	if o == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		C = p
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		C = p
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	if bw != 0 {
		C = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	C = p
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
	E = D
	goto d
S:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741824 <= am {
		E = Q
		goto d
	}
	D = Q
	R = am
	goto h
T:
	if w == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
j:
	switch l2 {
	case 0:
		goto U
	case 1:
		goto S
	default:
		goto J
	}
k:
	bA = m.G1
	bB = Fn346(m, l3, l1+l2<<2, b+32, b+28, l2, L, bA+55907)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bB < 0 {
		goto T
	}
	if w != 0 {
		goto l
	}
	O = m.G18
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if ag < 1073741824 {
		D = O
		R = ag
		goto h
	}
	E = O
	goto d
I:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	goto k
U:
	P = m.G18
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if ah < 1073741824 {
		D = P
		R = ah
		goto h
	}
	E = P
	goto d
K:
	ai = q + 6745
	goto L
M:
	aj = q + 125320
	goto N
o:
	c = 0
	d = 641
	goto a
O:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto W
	}
	bI = m.G22
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ap, bJ)
	a = m.M
	if bK == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aq = Fn269(m, S)
	a = m.M
	if aq == 0 {
		goto o
	}
	j = aq
	goto m
P:
	bO = m.Env.PyObject_GetAttr(m, j, ar)
	a = m.M
	k = bO
	goto Q
R:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	bP = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[4])))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aw == 0 {
		goto X
	}
	bR = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, k, av)
	a = m.M
	f = bR
Y:
	if f != 0 {
		goto Z
	}
	H = 0
	I = k
	J = 641
aa:
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		c = H
		d = J
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp == 0 {
		ab = H
		ac = I
		ad = J
		goto n
	}
	c = H
	d = J
	goto a
X:
	bS = m.Env.PyObject_GetAttr(m, k, av)
	a = m.M
	f = bS
	goto Y
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bT = m.G18
	if f == bT {
		goto r
	}
	bU = m.G17
	if f == bU {
		goto r
	}
	bV = m.G5
	if f != bV {
		goto ab
	}
r:
	bW = m.G18
	aB = base.B2i32(f == bW)
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if aB != 0 {
		goto ad
	}
	e = 0
ae:
	aP = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[1])))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[2])))
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b7, W, b8)
	a = m.M
	if z == 0 {
		goto af
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		l = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ + 1
	l = z
t:
	cc = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[3])))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aU == 0 {
		goto ag
	}
	ce = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l, aT)
	a = m.M
	i = ce
ah:
	aV = 646
	if i != 0 {
		goto ai
	}
	t = e
	u = l
	v = aV
	goto e
ab:
	az = 0
	aA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if az <= aA {
		aB = aA
		goto ac
	}
	t = az
	u = f
	v = 641
	goto e
u:
	H = g
	I = g
	J = 645
	goto aa
ad:
	T = 0
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[5])))
	g = Fn242(m, bY, T, T)
	a = m.M
	if g == 0 {
		c = T
		d = 642
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aE + 1
aj:
	aF = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[1])))
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[6])))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, U, b0)
	a = m.M
	if y == 0 {
		goto ak
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		r = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aG + 1
	r = y
v:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	V = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	F = m.Env.PyObject_VectorcallMethod(m, b6, b+32, int32(-2147483644), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if F != 0 {
		goto al
	}
	c = g
	d = 643
	goto a
ak:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto am
	}
	b1 = m.G22
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aH, b2)
	a = m.M
	if b3 == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aI = Fn269(m, U)
	a = m.M
	if aI == 0 {
		goto u
	}
	r = aI
	goto v
al:
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	e = g
	goto ae
af:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto z
	}
	b9 = m.G22
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aR, ca)
	a = m.M
	if cb != 0 {
		goto an
	}
	c = e
	d = 646
	goto a
z:
	aS = Fn269(m, W)
	a = m.M
	if aS != 0 {
		l = aS
		goto t
	}
	c = e
	d = 646
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ag:
	cf = m.Env.PyObject_GetAttr(m, l, aT)
	a = m.M
	i = cf
	goto ah
ai:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	cg = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[10])))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aZ == 0 {
		goto ao
	}
	ci = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, i, aY)
	a = m.M
	h = ci
ap:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if h == 0 {
		goto aq
	}
	if 1073741823 < G {
		goto B
	}
	a0 = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	ck = m.G18
	if h == ck {
		goto C
	}
	cl = m.G17
	if h == cl {
		goto C
	}
	cm = m.G5
	if h != cm {
		goto ar
	}
C:
	cn = m.G18
	a4 = base.B2i32(h == cn)
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if a4 == 0 {
		goto at
	}
	co = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[11])))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a7 {
		o = e
		p = X
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a7 + 1
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[11])))
	o = e
	p = cq
	goto f
ao:
	cj = m.Env.PyObject_GetAttr(m, i, aY)
	a = m.M
	h = cj
	goto ap
aq:
	if G <= 1073741823 {
		goto au
	}
	c = e
	d = 646
	goto a
ar:
	a1 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a1 {
		a4 = a1
		goto as
	}
	t = e
	u = h
	v = aV
	goto e
au:
	a2 = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	a3 = 646
	if a2 != 0 {
		c = e
		d = a3
		goto a
	}
	ab = e
	ac = i
	ad = a3
	goto n
at:
	a8 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[1])))
	Y = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[12])))
	cs = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cr, Y, cs)
	a = m.M
	if A == 0 {
		goto av
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		n = A
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a9 + 1
	n = A
E:
	cw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cx = m.G12
	if cw == cx {
		goto aw
	}
	bg = b + 36
	B = n
	s = 0
	bh = -2147483648
ax:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	bj = Fn253(m, B, bg, bh)
	a = m.M
	if s == bi {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if bj != 0 {
		o = e
		p = bj
		goto f
	}
	c = e
	d = 648
	goto a
av:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto G
	}
	ct = m.G22
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, ba, cu)
	a = m.M
	if cv != 0 {
		goto ay
	}
	c = e
	d = 648
	goto a
G:
	bb = Fn269(m, Y)
	a = m.M
	if bb != 0 {
		n = bb
		goto E
	}
	c = e
	d = 648
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aw:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bc {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bc + 1
az:
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bd {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bd + 1
aA:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	bg = b + 32
	B = Z
	s = aa
	bh = 1
	goto ax
}
func Fn1438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, bz, b, H, I, J, aa, K, ab, L, ac, N, ad, O, ae, bA int32
	var af, bB, ag, bC, ah, bD, ai, o, aj, bE, ak, bF, al, p, am, bG int32
	var an, bH, ao, q, bI, P, bJ, Q, r, ap, aq, s, ar, as, at, t int32
	var au, R, S, T, U, av, V, aw, bK, ax, bL, ay, W, bM, az, bN int32
	var aA, X, bO, aB, bP, aC, l, bQ, aD, aE, bR, bS, bT, g, h, i int32
	var e, bU, bV, bW, c, aF, aG, aH, aI, u, Y, bX, bY, bZ, aJ, aK int32
	var b0, b1, d, aL, aM, aN, aO, aP, b2, b3, v, aQ, Z, aR, aS, aT int32
	var aU, aV, b4, aW, b5, aX, b6, b7, aY, b8, aZ, b9, a0, ca, cb, a1 int32
	var cc, a2, cd, a3, ce, cf, a4, cg, a5, ch, a6, ci, cj, a7, a8, a9 int32
	var ba, f, bb, j, w, bc, bd, x, be, bf, y, bg, bh, z, bi, bj int32
	var A, bk, bl, bm, B, ck, cl, cm, C, bn, bo, D, bp, bq, E, br int32
	var bs, F, bt, bu, G, bv, bw, bx, n int32
	var by, cn, co, cp int64
	_, _, _ = bQ, bT, cm
	k = 0
	bz = m.G0
	b = bz - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	H = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	if l3 == k {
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
		goto s
	case 4:
		goto t
	case 5:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	bQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto E
	}
	aD = l + 6745
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 2 {
		goto G
	}
	aE = 5
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, l+124861, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	bx = m.G1
	Fn1387(m, bx+91514, 146, bx+4222)
	a = m.M
	n = 0
d:
	m.G0 = b + 128
	return n
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27635
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, B+124861, b+32)
	a = m.M
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto I
	}
	bU = m.G1
	bV = m.G6
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	m.Env.PyErr_SetString(m, bW, bU+51400)
	a = m.M
	f = 153
a:
	bb = m.G1
	Fn1387(m, bb+91514, f, bb+4222)
	a = m.M
	j = 0
v:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		n = j
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		n = j
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		n = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	n = j
	goto d
o:
	Q = 0
	switch l2 + -2 {
	case 0:
		R = Q
		S = k
		T = Q
		goto w
	case 1:
		as = k
		at = Q
		goto x
	case 2:
		aq = k
		goto y
	case 3:
		goto J
	default:
		goto D
	}
p:
	bA = m.G1
	af = 0
	bB = Fn1433(m, l3, l1+l2<<2, b+64, b+96, l2, I, bA+94045, af)
	a = m.M
	if bB < af {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag != 0 {
		o = ag
		goto K
	}
	bC = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ah {
		goto L
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ah + 1
L:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	o = ai
K:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj != 0 {
		p = aj
		goto M
	}
	bE = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ak {
		goto N
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = ak + 1
N:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	p = al
M:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am != 0 {
		q = am
		goto O
	}
	bG = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < an {
		goto P
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = an + 1
P:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	q = ao
O:
	if 1 < uint32(l2) {
		g = p
		h = q
		i = o
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bI == 0 {
		bm = l2
		goto u
	}
	P = l2 + 1
	if P == 2 {
		g = p
		h = q
		i = o
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if bJ == 0 {
		bm = P
		goto u
	}
	g = p
	h = q
	i = o
	goto b
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	goto r
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	goto s
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	goto t
w:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if T != 0 {
		W = T
		goto X
	}
	bK = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ax {
		goto Y
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ax + 1
Y:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	W = ay
X:
	if R != 0 {
		X = R
		goto Z
	}
	bM = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < az {
		goto aa
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = az + 1
aa:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	X = aA
Z:
	if S != 0 {
		g = X
		h = S
		i = W
		goto b
	}
	bO = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aB {
		goto ab
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aB + 1
ab:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	g = X
	h = aC
	i = W
	goto b
x:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	R = at
	S = as
	T = t
	goto w
y:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	as = aq
	at = s
	goto x
J:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	aq = r
	goto y
E:
	aD = l + 7219
	goto F
G:
	aE = 2
	goto H
I:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aF + 1
af:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aH = b + 68
	aI = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[16])))
	Y = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[17])))
	if Y != bX {
		goto ag
	}
	aJ = 24
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(u+aJ)))
	if aK == 0 {
		goto z
	}
	b0 = m.T0[aK].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, aH, -2147483646, 0)
	a = m.M
	d = b0
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aN = 153
	if d == 0 {
		f = aN
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
aj:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	v = m.Env.PyObject_VectorcallMethod(m, b3, b+64, int32(-2147483647), aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto n
	}
	Z = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		aS = Z
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR
ak:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if v == 0 {
		f = aN
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	b4 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[19])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b5)+76))
	if aX == 0 {
		goto al
	}
	b6 = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, aG)
	a = m.M
	aY = b6
am:
	if 0 <= aY {
		goto an
	}
	f = 154
	goto a
z:
	b1 = m.Env.PyObject_VectorcallDict(m, u, aH, int32(-2147483646), int32(0))
	a = m.M
	d = b1
	goto ai
ag:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+85)))
	if bY&8 == 0 {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	aJ = bZ
	goto ah
al:
	b7 = m.Env.PyObject_SetAttr(m, c, aW, aG)
	a = m.M
	aY = b7
	goto am
an:
	b8 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[20])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if a0 == 0 {
		goto ao
	}
	ca = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, c, aZ, i)
	a = m.M
	a1 = ca
ap:
	if 0 <= a1 {
		goto aq
	}
	f = 155
	goto a
ao:
	cb = m.Env.PyObject_SetAttr(m, c, aZ, i)
	a = m.M
	a1 = cb
	goto ap
aq:
	cc = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[21])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if a3 == 0 {
		goto ar
	}
	ce = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, c, a2, g)
	a = m.M
	a4 = ce
as:
	if 0 <= a4 {
		goto at
	}
	f = 156
	goto a
ar:
	cf = m.Env.PyObject_SetAttr(m, c, a2, g)
	a = m.M
	a4 = cf
	goto as
at:
	cg = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[22])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if a6 == 0 {
		goto au
	}
	ci = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, h)
	a = m.M
	a7 = ci
av:
	if 0 <= a7 {
		goto aw
	}
	f = 157
	goto a
au:
	cj = m.Env.PyObject_SetAttr(m, c, a5, h)
	a = m.M
	a7 = cj
	goto av
aw:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		j = a8
		goto v
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	j = ba
	goto v
}
func Fn1586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, bG, b, N, O, P, ak, Q, al, R, am, S, an, T, ao, bH int32
	var ap, bI, aq, bJ, o, ar, U, as, bK, at, bL, au, V, av, bM, aw int32
	var bN, ax, W, ay, bO, az, bP, aA, X, bQ, p, bR, bS, bT, q, aB int32
	var aC, g, r, aD, aE, s, aF, aG, aH, t, aI, aJ, aK, aL, u, aM int32
	var Y, Z, aa, ab, ac, aN, bU, v, aO, ad, bV, aP, bW, aQ, ae, bX int32
	var aR, bY, aS, af, bZ, aT, b0, aU, w, x, e, y, b1, aV, b2, aW int32
	var b3, ag, b4, j, aX, h, b5, aY, aZ, a0, b6, b7, b8, z, a1, a2 int32
	var A, a3, a4, B, a5, a6, C, a7, a8, a9, ba, b9, ca, cb, cc, cd int32
	var bb, d, ce, cf, ah, ai, bc, bd, be, bf, k, i, bg, bh, aj, D int32
	var bi, bj, bk, bl, cg, ch, bm, ci, bn, cj, c, bo, ck, cl, bp, bq int32
	var br, E, F, bs, l, G, bt, bu, H, bv, bw, I, bx, by, J, bz int32
	var bA, K, bB, bC, L, bD, bE, n int32
	var bF, cm, cn, co int64
	_, _, _ = bT, b5, b8
	f = 0
	bG = m.G0
	b = bG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	N = m.G1
	cm = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == f {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 41166
	b5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	aY = h + 6745
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 1 {
		goto K
	}
	aZ = 5
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	if l2 < 1 {
		goto M
	}
	a0 = h + 27635
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, h+124861, b)
	a = m.M
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a9 = m.G1
	Fn1491(m, a9+41134, 983, a9+4270)
	a = m.M
	n = 0
b:
	m.G0 = b + 128
	return n
w:
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto x
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		n = l
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		n = l
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		n = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = l
	goto b
c:
	bs = m.G1
	Fn1491(m, bs+41134, E, bs+4270)
	a = m.M
	l = 0
	G = F
	goto w
d:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bp = m.Env.PyObject_VectorcallMethod(m, cl, b+64, int32(-2147483643), int32(0))
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if bp == 0 {
		goto P
	}
	l = bp
	G = c
	goto w
o:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = m.G12
	if ce == cf {
		goto Q
	}
	k = d
	i = 0
	bg = b + 68
	bh = -2147483648
R:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	D = Fn1483(m, k, bg, bh, aj)
	a = m.M
	if i == aj {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	cg = m.G5
	if D != 0 {
		goto S
	}
	E = 998
	F = cg
	goto c
T:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto A
	}
	b9 = m.G22
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.G5
	cc = m.Env.PyErr_GivenExceptionMatches(m, ba, ca)
	a = m.M
	if cc != 0 {
		goto U
	}
	E = 998
	F = cb
	goto c
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aV + 1
V:
	b2 = m.G5
	if e != b2 {
		c = e
		goto d
	}
	aW = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[28])))
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[29])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, b3, ag, b4)
	a = m.M
	if j == 0 {
		goto T
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		d = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
	d = j
	goto o
q:
	g = 0
	switch l2 + -1 {
	case 0:
		Y = g
		Z = f
		aa = g
		ab = g
		goto B
	case 1:
		aJ = f
		aK = g
		aL = g
		goto C
	case 2:
		aG = f
		aH = g
		goto D
	case 3:
		aE = f
		goto E
	case 4:
		goto W
	default:
		goto H
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
r:
	bH = m.G1
	ap = 0
	bI = Fn1540(m, l3, l1+l2<<2, b+64, b+96, l2, O, bH+41166, ap)
	a = m.M
	if bI < ap {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq != 0 {
		U = aq
		goto X
	}
	bJ = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[26])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	U = o
X:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as != 0 {
		V = as
		goto Z
	}
	bK = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < at {
		goto aa
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = at + 1
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	V = au
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av != 0 {
		W = av
		goto ab
	}
	bM = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aw {
		goto ac
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = aw + 1
ac:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	W = ax
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay != 0 {
		X = ay
		goto ad
	}
	bO = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < az {
		goto ae
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = az + 1
ae:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	X = aA
ad:
	if l2 != 0 {
		w = U
		x = X
		e = V
		y = W
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bQ != 0 {
		w = U
		x = X
		e = V
		y = W
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 41166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, p+124861, b+32)
	a = m.M
	goto f
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	goto r
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto s
u:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto t
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto u
G:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	goto v
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	if Y != 0 {
		ad = Y
		goto al
	}
	bU = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[26])))
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aO + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	ad = v
al:
	if aa != 0 {
		ae = aa
		goto an
	}
	bV = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aP {
		goto ao
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = aP + 1
ao:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	ae = aQ
an:
	if ab != 0 {
		af = ab
		goto ap
	}
	bX = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aR {
		goto aq
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aR + 1
aq:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	af = aS
ap:
	if Z != 0 {
		w = ad
		x = Z
		e = ae
		y = af
		goto e
	}
	bZ = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aT {
		goto ar
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aT + 1
ar:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	w = ad
	x = aU
	e = ae
	y = af
	goto e
C:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aM + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	Y = u
	Z = aJ
	aa = aL
	ab = aK
	goto B
D:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aI + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aJ = aG
	aK = aH
	aL = t
	goto C
E:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aF + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	aG = aE
	aH = s
	goto D
W:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	aE = r
	goto E
I:
	aY = h + 7219
	goto J
K:
	aZ = 1
	goto L
M:
	a0 = h + 125320
	goto N
A:
	cd = m.G5
	bb = Fn1493(m, ag)
	a = m.M
	if bb != 0 {
		d = bb
		goto o
	}
	E = 998
	F = cd
	goto c
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bc {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bc + 1
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd + 1
ax:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	k = ah
	i = ai
	bg = b + 64
	bh = 1
	goto R
S:
	ch = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < bm {
		c = D
		goto d
	}
	ci = m.G5
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = bn
	if bn != 0 {
		c = D
		goto d
	}
	cj = m.G5
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	c = D
	goto d
P:
	E = 999
	F = c
	goto c
}
func Fn1611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, l, d, e, f, g, h, i, j, k int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		c = l1 << 2
		if c == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(b)+12))
			base.MemoryCopy(m, l, l0, c)
		}
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
		}
		if l1 == 1 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			g = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
			}
			if l1 == 2 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				i = *(*int32)(unsafe.Add(a, uint32(h)))
				if 1073741823 < i {
				} else {
					*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
				}
				if l1 == 3 {
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					k = *(*int32)(unsafe.Add(a, uint32(j)))
					if 1073741823 < k {
					} else {
						*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
					}
				}
			}
		}
	}
	return b
}
func Fn1971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, S, bK, ar, T, U, as, V, at, W, au, X, av, bL, bM int32
	var aw, bN, ax, bO, ay, u, az, v, aA, w, bP, Y, bQ, Z, x, aB int32
	var aC, y, aD, aa, ab, ac, aE, ad, aF, bR, aG, bS, aH, ae, z, aI int32
	var l, bT, aJ, aK, bU, bV, bW, g, n, bX, af, aL, bY, aM, bZ, aN int32
	var b0, b1, c, aO, b2, b3, aP, aQ, aR, o, b4, aS, b5, ag, A, B int32
	var C, aT, D, d, p, e, h, i, b6, b7, aU, b8, ah, aV, ai, aW int32
	var aX, aj, ak, aY, aZ, b9, ca, cb, a0, a1, a2, f, E, a3, a4, a5 int32
	var cc, j, a6, cd, ce, F, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var G, al, am, k, q, an, bh, bi, bj, bk, ao, ap, aq, bl, H, r int32
	var s, bm, bn, bo, bp, I, bq, br, J, bs, bt, K, bu, bv, L, bw int32
	var bx, by, N, cf, cg, ch, O, bz, bA, P, bB, bC, Q, bD, bE, R int32
	var bF, bG, bH, t int32
	var bI, ci, cj int64
	_, _, _ = bT, bW, ch
	bJ = m.G0
	b = bJ - 112
	m.G0 = b
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	S = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	ci = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
	}
	if T == 0 {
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
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 13311
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	bT = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto M
	}
	aJ = l + 6745
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l2 < 2 {
		goto O
	}
	aK = 4
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, l+124861, b)
	a = m.M
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if P == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bF {
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	bH = m.G1
	Fn1920(m, bH+13160, 25, bH+3383)
	a = m.M
	t = 0
c:
	m.G0 = b + 112
	return t
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 13311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 27635
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, N+124861, b+32)
	a = m.M
	goto e
a:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aL + 1
Q:
	bY = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[33])))
	bZ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aN == 0 {
		goto R
	}
	b0 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, af, aM)
	a = m.M
	c = b0
S:
	if c != 0 {
		goto T
	}
	ao = g
	ap = 0
	aq = 38
w:
	bl = m.G1
	Fn1920(m, bl+13160, aq, bl+3383)
	a = m.M
	H = ao
	r = ap
	s = 0
U:
	if r == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if J == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L == 0 {
		t = s
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		t = s
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	t = s
	goto c
q:
	Z = 0
	switch l2 + -2 {
	case 0:
		aa = Z
		ab = Z
		goto y
	case 1:
		aC = Z
		goto z
	case 2:
		goto V
	default:
		goto L
	}
r:
	bL = m.G1
	bM = Fn1966(m, l3, l1+l2<<2, b+64, b+96, l2, T, bL+13311)
	a = m.M
	if bM < 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw != 0 {
		u = aw
		goto W
	}
	bN = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ax {
		goto X
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = ax + 1
X:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	u = ay
W:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az != 0 {
		w = az
		goto Y
	}
	v = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	w = v
Y:
	if 1 < uint32(l2) {
		g = u
		n = w
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bP == 0 {
		by = l2
		goto v
	}
	Y = l2 + 1
	if Y == 2 {
		g = u
		n = w
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b+96+Y<<2)))
	if bQ == 0 {
		by = Y
		goto v
	}
	g = u
	n = w
	goto a
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	goto r
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto s
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto t
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto u
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aE {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aE + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	if aa != 0 {
		ae = aa
		goto ag
	}
	bR = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aG {
		goto ah
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aG + 1
ah:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	ae = aH
ag:
	if ab != 0 {
		g = ae
		n = ab
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aI + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	g = ae
	n = z
	goto a
z:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	aa = y
	ab = aC
	goto y
V:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aB + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	aC = x
	goto z
M:
	aJ = l + 7219
	goto N
O:
	aK = 2
	goto P
R:
	b1 = m.Env.PyObject_GetAttr(m, af, aM)
	a = m.M
	c = b1
	goto S
T:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = m.G14
	if aO == b2 {
		goto al
	}
	b3 = m.G13
	if aO != b3 {
		goto am
	}
al:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP <= 1073741823 {
		goto an
	}
	D = 0
	d = c
	p = 0
m:
	e = g
	h = 0
	i = D
n:
	if p != 0 {
		goto ao
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = m.G14
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b6 != b7 {
		goto ap
	}
	if aU <= i {
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(b8+i<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aV < 1073741824 {
		aX = aV
		aj = ah
		goto A
	}
	ak = ah
B:
	f = ak
	E = i + 1
aq:
	if h == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a5 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	cc = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[34])))
	if j != 0 {
		goto as
	}
	bb = f
at:
	al = e
	am = f
	k = bb
	q = d
	an = 39
C:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	if k == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ao = al
	ap = am
	aq = an
	goto w
E:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	bg = 38
	G = 0
	if o == G {
		ao = g
		ap = G
		aq = bg
		goto w
	}
	al = g
	am = G
	k = G
	q = o
	an = bg
	goto C
G:
	if 1073741823 < ag {
		D = A
		d = B
		p = C
		goto m
	}
	aT = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		D = A
		d = B
		p = C
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = A
	d = B
	p = C
	goto m
am:
	o = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if o == 0 {
		goto E
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b4)+112))
	if aS == 0 {
		goto E
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = b5
	A = -1
	B = o
	C = aS
	goto G
an:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	aR = 0
	ag = aQ
	A = aR
	B = c
	C = aR
	goto G
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto H
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
au:
	H = e
	r = h
	s = e
	goto U
ao:
	aY = m.T0[p].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aY != 0 {
		f = aY
		E = i
		goto aq
	}
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto d
	}
	b9 = m.G25
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = Fn1972(m, aZ, ca)
	a = m.M
	if cb != 0 {
		goto av
	}
	al = e
	am = h
	k = 0
	q = d
	an = 38
	goto C
A:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aX + 1
	ak = aj
	goto B
ap:
	if aU <= i {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aW {
		ak = ai
		goto B
	}
	aX = aW
	aj = ai
	goto A
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		e = F
		h = f
		i = E
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		e = F
		h = f
		i = E
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	e = F
	h = f
	i = E
	goto n
as:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a6 + 1
ax:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[35])))
	F = m.Env.PyObject_VectorcallMethod(m, ce, b+64, int32(-2147483645), j)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	if F != 0 {
		goto aw
	}
	bb = 0
	goto at
}
func Fn2216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, br, b, bs, L, N, X, O, bt, bu, k, E, bv, bw, bx, F int32
	var Y, c, by, Z, bz, aa, bA, G, bB, bC, bD, ab, ac, bE, f, bF int32
	var bG, bH, bI, ad, ae, af, ag, bJ, ah, bK, ai, bL, bM, P, aj, bN int32
	var Q, bO, v, ak, al, bP, bQ, bR, am, g, bS, bT, bU, bV, an, ao int32
	var ap, aq, ar, bW, R, bX, w, as, at, bY, bZ, b0, au, b1, av, b2 int32
	var aw, b3, b4, S, h, b5, ax, b6, ay, b7, b8, e, az, aA, aB, b9 int32
	var aC, ca, aD, cb, cc, i, aE, cd, aF, ce, aG, cf, cg, j, aH, ch int32
	var aI, ci, aJ, cj, ck, l, cl, aK, cm, aL, cn, co, s, cp, cq, T int32
	var U, aM, aN, aO, aP, aQ, x, t, aR, n, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, cr, a4, cs, a5, ct, cu, a6, a7, a8, cv int32
	var a9, cw, ba, cx, cy, V, y, u, z, A, bb, bc, H, I, J, bd int32
	var be, o, p, q, bf, bg, bh, bi, B, C, bj, bk, bl, bm, d, bn int32
	var r, K, bo, bp, bq, D int32
	var cz int64
	_, _ = bx, bD
	W = 0
	br = m.G0
	b = br - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	bs = m.G1
	cz = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	if l3 == W {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 44868
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 125320
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, G+124861, b)
	a = m.M
b:
	bq = m.G1
	Fn2093(m, bq+44836, 445, bq+4405)
	a = m.M
	D = 0
c:
	m.G0 = b + 96
	return D
m:
	if f != 0 {
		goto H
	}
	d = 447
a:
	bn = m.G1
	Fn2093(m, bn+44836, d, bn+4405)
	a = m.M
	r = 0
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		D = r
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		D = r
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		D = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = r
	goto c
I:
	bE = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	f = bE
	goto m
J:
	if k == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
e:
	by = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[37])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if aa == 0 {
		goto I
	}
	bA = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	f = bA
	goto m
k:
	if l2 != 1 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	c = F
	goto e
l:
	O = 0
	bt = m.G1
	bu = Fn2196(m, l3, l1+l2<<2, b+64, O, b+60, l2, L, bt+44868, O)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bu < O {
		goto J
	}
	if l2 != 0 {
		c = k
		goto e
	}
	if k != 0 {
		c = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 44868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 125320
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, E+124861, b+32)
	a = m.M
	goto b
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto l
H:
	bF = m.G18
	if f == bF {
		goto n
	}
	bG = m.G17
	if f == bG {
		goto n
	}
	bH = m.G5
	if f != bH {
		goto M
	}
n:
	bI = m.G18
	ae = base.B2i32(f == bI)
N:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if ae == 0 {
		goto O
	}
	bJ = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[37])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ai == 0 {
		goto P
	}
	bL = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	P = bL
Q:
	if P != 0 {
		r = P
		goto d
	}
	d = 448
	goto a
p:
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	d = bl
	goto a
f:
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		d = B
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		d = B
		goto a
	}
	bl = B
	bm = C
	goto p
M:
	ad = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ad {
		ae = ad
		goto N
	}
	B = 447
	C = f
	goto f
O:
	aj = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[38])))
	Q = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[39])))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bN, Q, bO)
	a = m.M
	if v == 0 {
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		g = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ak + 1
	g = v
q:
	bS = m.G18
	if g == bS {
		goto r
	}
	bT = m.G17
	if g == bT {
		goto r
	}
	bU = m.G5
	if g != bU {
		goto S
	}
r:
	bV = m.G18
	ao = base.B2i32(g == bV)
T:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if ao == 0 {
		goto U
	}
	ar = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[38])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[39])))
	bX = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bW, R, bX)
	a = m.M
	if w == 0 {
		goto V
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		h = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
	h = w
t:
	b5 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[41])))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if ay == 0 {
		goto W
	}
	b7 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, h, ax)
	a = m.M
	e = b7
X:
	if e != 0 {
		goto Y
	}
	az = 0
	y = 451
	u = h
	z = az
	A = az
g:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto u
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if e == 0 {
		o = y
		p = z
		q = A
		goto h
	}
	H = y
	I = z
	J = A
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		o = H
		p = I
		q = J
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		o = H
		p = I
		q = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = H
	p = I
	q = J
h:
	if q == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if p == 0 {
		d = o
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		d = o
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi == 0 {
		bl = o
		bm = p
		goto p
	}
	d = o
	goto a
P:
	bM = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	P = bM
	goto Q
R:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto v
	}
	bP = m.G22
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, al, bQ)
	a = m.M
	if bR != 0 {
		goto aa
	}
	d = 450
	goto a
v:
	am = Fn2096(m, Q)
	a = m.M
	if am != 0 {
		g = am
		goto q
	}
	d = 450
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
S:
	an = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= an {
		ao = an
		goto T
	}
	B = 450
	C = g
	goto f
U:
	b1 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[40])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aw == 0 {
		goto ab
	}
	b3 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	S = b3
ac:
	if S != 0 {
		r = S
		goto d
	}
	d = 458
	goto a
V:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bY = m.G22
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, at, bZ)
	a = m.M
	if b0 != 0 {
		goto ad
	}
	d = 451
	goto a
w:
	au = Fn2096(m, R)
	a = m.M
	if au != 0 {
		h = au
		goto t
	}
	d = 451
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ab:
	b4 = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	S = b4
	goto ac
W:
	b8 = m.Env.PyObject_GetAttr(m, h, ax)
	a = m.M
	e = b8
	goto X
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	b9 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[42])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aD == 0 {
		goto ae
	}
	cb = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	i = cb
af:
	if i != 0 {
		goto ag
	}
	aE = 0
	H = 452
	I = aE
	J = aE
	goto Z
ae:
	cc = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	i = cc
	goto af
ag:
	cd = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[43])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aG == 0 {
		goto ah
	}
	cf = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	j = cf
ai:
	aH = 0
	if j != 0 {
		goto aj
	}
	y = 453
	u = i
	z = aH
	A = 0
	goto g
ah:
	cg = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	j = cg
	goto ai
aj:
	ch = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[44])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aJ == 0 {
		goto ak
	}
	cj = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	l = cj
al:
	if l != 0 {
		goto am
	}
	y = 454
	u = i
	z = aH
	A = j
	goto g
ak:
	ck = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	l = ck
	goto al
am:
	cl = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[45])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aL == 0 {
		goto an
	}
	cn = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	s = cn
ao:
	if s != 0 {
		goto ap
	}
	y = 455
	u = i
	z = l
	A = j
	goto g
an:
	co = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	s = co
	goto ao
ap:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cq = m.G12
	if cp == cq {
		goto aq
	}
	aQ = b + 64 | 4
	x = e
	t = 0
	aR = -2147483644
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	n = Fn2079(m, x, aQ, aR)
	a = m.M
	if t == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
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
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	if n != 0 {
		goto as
	}
	d = 451
	goto a
aq:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
at:
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aN {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + 1
au:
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
	aQ = b + 64
	x = T
	t = U
	aR = 5
	goto ar
as:
	cr = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[37])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if a5 == 0 {
		goto av
	}
	ct = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, n)
	a = m.M
	a6 = ct
aw:
	if 0 <= a6 {
		goto ax
	}
	B = 451
	C = n
	goto f
av:
	cu = m.Env.PyObject_SetAttr(m, c, a4, n)
	a = m.M
	a6 = cu
	goto aw
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	cv = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[37])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if ba == 0 {
		goto ay
	}
	cx = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	V = cx
az:
	if V != 0 {
		r = V
		goto d
	}
	d = 457
	goto a
ay:
	cy = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	V = cy
	goto az
}
func Fn2219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, bA, b, c, bB, bC, N, af, bD, bE, bF, bG, ag, O, bH, ah int32
	var bI, bJ, f, bK, ai, bL, aj, bM, bN, d, ak, al, bO, i, am, bP int32
	var an, bQ, bR, P, bS, bT, bU, bV, Q, q, e, r, s, x, ao, R int32
	var S, T, y, g, ap, aq, ar, as, bW, bX, bY, bZ, at, au, av, aw int32
	var ax, ay, b0, az, b1, aA, b2, b3, U, aB, aC, b4, V, b5, b6, aD int32
	var b7, b8, b9, ca, t, aE, aF, aG, aH, aI, aJ, aK, h, aL, aM, aN int32
	var aO, W, cb, aP, aQ, j, cc, aR, aS, aT, u, cd, aU, aV, k, aW int32
	var aX, aY, D, ce, aZ, l, cf, E, X, a0, a1, a2, a3, z, v, a4 int32
	var a5, a6, w, a7, a8, a9, ba, bb, bc, bd, cg, Y, n, ch, be, Z int32
	var bf, aa, bg, ci, bh, bi, bj, bk, cj, bl, F, bm, bn, ck, cl, ab int32
	var ac, bo, bp, cm, cn, A, o, p, G, bq, br, H, I, bs, bt, B int32
	var J, bu, bv, K, bw, bx, ad, co, by, L, ae int32
	var bz int64
	C = 0
	bA = m.G0
	b = bA - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bB {
	case 0:
		goto I
	case 1:
		goto J
	default:
		ae = C
	}
s:
	m.G0 = b + 32
	return ae
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2106(m, l0)
	a = m.M
	ae = L
	goto s
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J == 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if K == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	ad = 0
	co = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if co == ad {
		L = ad
		goto e
	}
	by = m.G1
	Fn2223(m)
	a = m.M
	Fn2093(m, by+50390, B, by+4405)
	a = m.M
	L = ad
	goto e
t:
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		B = H
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		B = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	B = H
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if G == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	if p == 0 {
		B = o
		goto b
	}
	H = o
	I = p
	goto t
c:
	o = 465
	p = A
	goto a
i:
	A = 0
	goto c
u:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	cb = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[46])))
	j = m.Env.X_PyType_Lookup(m, aP, aQ)
	a = m.M
	if j == W {
		goto K
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cc)+136))
	if aR != 0 {
		goto L
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		u = j
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aS + 1
	u = j
x:
	cd = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[47])))
	k = m.Env.X_PyType_Lookup(m, aU, aV)
	a = m.M
	if k == 0 {
		goto M
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+136))
	if aX != 0 {
		goto N
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aY + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	aZ = aW
	l = k
P:
	cf = m.G12
	if aZ == cf {
		goto Q
	}
	z = l
	v = 0
	a4 = b + 12
	a5 = -2147483648
R:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = Fn2079(m, z, a4, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if v == a6 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	if w == bb {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = cg
S:
	n = *(*int32)(unsafe.Add(a, uint32(Y)))
	if n == 0 {
		goto T
	}
	ch = m.G5
	if n != ch {
		goto U
	}
T:
	be = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if be != 0 {
		Y = be
		goto S
	}
	Z = 0
	bh = Z
	bi = Z
	bj = Z
V:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		bl = w
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bk + 1
	cj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bl = cj
W:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ae = bl
	goto s
J:
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bz
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bz
	if l2 != 0 {
		goto X
	}
	x = 0
	Fn2064(m, x)
	a = m.M
	Fn2064(m, x)
	a = m.M
	Fn2064(m, x)
	a = m.M
	ao = m.G1
	Fn2093(m, ao+50256, 466, ao+4405)
	a = m.M
	Fn2221(m, l1, b+20, b+24, b+28)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	y = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if y == x {
		goto m
	}
	g = Fn2128(m, e, y, 0)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto A
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		goto B
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = as
	if as != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	if g == 0 {
		goto m
	}
	bW = m.G18
	if g == bW {
		goto C
	}
	bX = m.G17
	if g == bX {
		goto C
	}
	bY = m.G5
	if g != bY {
		goto Y
	}
C:
	bZ = m.G18
	U = base.B2i32(g == bZ)
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto D
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if U < 0 {
		goto m
	}
	if U != 0 {
		goto aa
	}
	b4 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2118(m, b4, R, S, T)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
m:
	Fn2222(m, l1, q, s, r)
	a = m.M
	A = x
	goto c
I:
	bC = m.G5
	if l2 == bC {
		goto ab
	}
	N = 0
	af = 463
	if l2 == N {
		o = af
		p = N
		goto a
	}
	bD = m.G1
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+36591)
	a = m.M
	o = af
	p = N
	goto a
ab:
	bG = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[48])))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ah == 0 {
		goto ac
	}
	bI = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, O, ag)
	a = m.M
	f = bI
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f != 0 {
		goto ae
	}
	B = 465
	goto b
ac:
	bJ = m.Env.PyObject_GetAttr(m, O, ag)
	a = m.M
	f = bJ
	goto ad
ae:
	bK = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[49])))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aj == 0 {
		goto af
	}
	bM = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	d = bM
ag:
	if d == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto E
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = m.Env.PyDict_Copy(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i != 0 {
		goto ah
	}
	H = 465
	I = d
	goto t
af:
	bN = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	d = bN
	goto ag
ah:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bP)+64))
	if an == 0 {
		goto ai
	}
	bQ = m.G1
	bR = m.Env.Py_EnterRecursiveCall(m, bQ+12782)
	a = m.M
	if bR != 0 {
		goto n
	}
	P = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, d, am, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	h = P
	goto u
ai:
	Q = m.Env.PyObject_Call(m, d, am, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	if Q != 0 {
		h = Q
		goto u
	}
	A = d
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	A = d
	goto c
aj:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS != 0 {
		goto n
	}
	bT = m.G1
	bU = m.G20
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	m.Env.PyErr_SetString(m, bV, bT+51519)
	a = m.M
	goto n
d:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		L = aI
		goto e
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	L = aK
	goto e
aa:
	Fn2064(m, R)
	a = m.M
	Fn2064(m, S)
	a = m.M
	Fn2064(m, T)
	a = m.M
	Fn2222(m, l1, q, s, r)
	a = m.M
	goto d
o:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto F
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if t == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
ak:
	b5 = m.G1
	b6 = m.Env.Py_EnterRecursiveCall(m, b5+12782)
	a = m.M
	if b6 != 0 {
		goto G
	}
	aD = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, e, az, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aD != 0 {
		t = aD
		goto o
	}
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 != 0 {
		goto G
	}
	b8 = m.G1
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetString(m, ca, b8+51519)
	a = m.M
G:
	t = 0
	goto o
Y:
	b3 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	U = b3
	goto Z
X:
	if q == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if s == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	if r == 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if e == 0 {
		goto d
	}
	b0 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[50])))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b1)+64))
	if aA != 0 {
		goto ak
	}
	b2 = m.Env.PyObject_Call(m, e, az, int32(0))
	a = m.M
	t = b2
	goto o
K:
	cm = m.G4
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetObject(m, cn, aQ)
	a = m.M
	A = W
	goto c
L:
	aT = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, j, h, aP)
	a = m.M
	if aT == 0 {
		goto i
	}
	u = aT
	goto x
k:
	ab = 0
	ac = 465
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		o = ac
		p = ab
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		o = ac
		p = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = ac
	p = ab
	goto a
M:
	ck = m.G4
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	m.Env.PyErr_SetObject(m, cl, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto k
N:
	D = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, k, h, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	if D == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aZ = ce
	l = D
	goto P
Q:
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a0 + 1
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a1 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto H
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	z = E
	v = X
	a4 = b + 8
	a5 = 1
	goto R
U:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bf + 1
an:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bg + 1
ao:
	ci = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	bh = n
	bi = aa
	bj = ci
	goto V
}
func Fn2227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, bG, b, K, L, N, ai, O, aj, P, ak, Q, al, R, am, S int32
	var bH, bI, an, bJ, ao, bK, ap, T, aq, bL, ar, bM, as, U, at, bN int32
	var au, bO, av, V, aw, bP, ax, bQ, ay, W, bR, o, bS, bT, bU, p int32
	var az, aA, g, q, aB, aC, r, aD, aE, aF, s, aG, aH, aI, aJ, t int32
	var aK, X, Y, Z, aa, ab, aL, bV, aM, bW, aN, ac, bX, aO, bY, aP int32
	var ad, bZ, aQ, b0, aR, ae, b1, aS, b2, aT, u, v, e, w, b3, aU int32
	var b4, aV, b5, af, b6, j, aW, h, b7, aX, aY, aZ, b8, b9, ca, x int32
	var a0, a1, y, a2, a3, z, a4, a5, A, a6, a7, a8, a9, cb, cc, cd int32
	var ce, cf, ba, d, cg, ch, ag, ah, bb, bc, bd, be, k, i, bf, bg int32
	var bh, B, bi, bj, bk, bl, ci, cj, bm, ck, bn, cl, c, bo, cm, cn int32
	var bp, bq, br, C, D, bs, l, E, bt, bu, F, bv, bw, G, bx, by int32
	var H, bz, bA, I, bB, bC, J, bD, bE, n int32
	var bF, co, cp, cq int64
	_, _, _ = bU, b7, ca
	f = 0
	bG = m.G0
	b = bG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	K = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	if l3 == f {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto f
	}
	if L == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 44825
	b7 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	aX = h + 6745
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	if l2 < 1 {
		goto K
	}
	aY = 5
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	if l2 < 1 {
		goto M
	}
	aZ = h + 27635
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, h+124861, b)
	a = m.M
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a8 = m.G1
	Fn2093(m, a8+44805, 552, a8+4405)
	a = m.M
	n = 0
b:
	m.G0 = b + 128
	return n
w:
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto x
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	if bu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		n = l
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		n = l
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		n = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	n = l
	goto b
c:
	bs = m.G1
	Fn2093(m, bs+44805, C, bs+4405)
	a = m.M
	l = 0
	E = D
	goto w
d:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bp = m.Env.PyObject_VectorcallMethod(m, cn, b+64, int32(-2147483643), int32(0))
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if bp == 0 {
		goto P
	}
	l = bp
	E = c
	goto w
o:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = m.G12
	if cg == ch {
		goto Q
	}
	k = d
	i = 0
	bf = b + 68
	bg = -2147483648
R:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	B = Fn2079(m, k, bf, bg)
	a = m.M
	if i == bh {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	ci = m.G5
	if B != 0 {
		goto S
	}
	C = 567
	D = ci
	goto c
T:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto A
	}
	cb = m.G22
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.G5
	ce = m.Env.PyErr_GivenExceptionMatches(m, a9, cc)
	a = m.M
	if ce != 0 {
		goto U
	}
	C = 567
	D = cd
	goto c
e:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aU + 1
V:
	b4 = m.G5
	if e != b4 {
		c = e
		goto d
	}
	aV = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[38])))
	af = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[54])))
	b6 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, b5, af, b6)
	a = m.M
	if j == 0 {
		goto T
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		d = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aW + 1
	d = j
	goto o
q:
	g = 0
	switch l2 + -1 {
	case 0:
		X = g
		Y = f
		Z = g
		aa = g
		goto B
	case 1:
		aH = f
		aI = g
		aJ = g
		goto C
	case 2:
		aE = f
		aF = g
		goto D
	case 3:
		aC = f
		goto E
	case 4:
		goto W
	default:
		goto H
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
r:
	S = 0
	bH = m.G1
	bI = Fn2196(m, l3, l1+l2<<2, b+64, S, b+96, l2, L, bH+44825, S)
	a = m.M
	if bI < S {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if an != 0 {
		T = an
		goto X
	}
	bJ = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ao {
		goto Y
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ao + 1
Y:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	T = ap
X:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq != 0 {
		U = aq
		goto Z
	}
	bL = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ar {
		goto aa
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = ar + 1
aa:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	U = as
Z:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at != 0 {
		V = at
		goto ab
	}
	bN = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < au {
		goto ac
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = au + 1
ac:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	V = av
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aw != 0 {
		W = aw
		goto ad
	}
	bP = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ax {
		goto ae
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ax + 1
ae:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	W = ay
ad:
	if l2 != 0 {
		u = T
		v = W
		e = U
		w = V
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bR != 0 {
		u = T
		v = W
		e = U
		w = V
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 44825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125320
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, o+124861, b+32)
	a = m.M
	goto f
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto r
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto t
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto u
G:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto v
B:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aL {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aL + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	if X != 0 {
		ac = X
		goto al
	}
	bV = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aM {
		goto am
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = aM + 1
am:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	ac = aN
al:
	if Z != 0 {
		ad = Z
		goto an
	}
	bX = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aO {
		goto ao
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aO + 1
ao:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	ad = aP
an:
	if aa != 0 {
		ae = aa
		goto ap
	}
	bZ = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aQ {
		goto aq
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aQ + 1
aq:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	ae = aR
ap:
	if Y != 0 {
		u = ac
		v = Y
		e = ad
		w = ae
		goto e
	}
	b1 = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aS {
		goto ar
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = aS + 1
ar:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	u = ac
	v = aT
	e = ad
	w = ae
	goto e
C:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aK + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	X = t
	Y = aH
	Z = aJ
	aa = aI
	goto B
D:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aG + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	aH = aE
	aI = aF
	aJ = s
	goto C
E:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	aE = aC
	aF = r
	goto D
W:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aB + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	aC = q
	goto E
I:
	aX = h + 7219
	goto J
K:
	aY = 1
	goto L
M:
	aZ = h + 125320
	goto N
A:
	cf = m.G5
	ba = Fn2096(m, af)
	a = m.M
	if ba != 0 {
		d = ba
		goto o
	}
	C = 567
	D = cf
	goto c
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bb + 1
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bc {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bc + 1
ax:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	k = ag
	i = ah
	bf = b + 64
	bg = 1
	goto R
S:
	cj = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < bm {
		c = B
		goto d
	}
	ck = m.G5
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = bn
	if bn != 0 {
		c = B
		goto d
	}
	cl = m.G5
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	c = B
	goto d
P:
	C = 568
	D = c
	goto c
}
func Fn2572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bu, b, bv, T, U, ak, bw, bx, k, G, by, bz, bA, H, al int32
	var w, I, x, c, J, bB, bC, bD, am, an, ao, bE, ap, bF, aq, bG int32
	var bH, d, K, bI, ar, bJ, bK, bL, as, bM, bN, at, bO, au, av, aw int32
	var ax, l, ay, V, az, bP, bQ, W, X, aA, aB, bR, L, N, y, Y int32
	var Z, aC, s, aD, aE, aF, aG, O, g, h, bS, e, aH, aI, aJ, f int32
	var aK, aL, aa, bT, aM, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var z, aN, aO, aP, aQ, aR, aS, b5, b6, aT, ab, aU, aV, n, ac, b7 int32
	var aW, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, A, o, ad, cj int32
	var ck, cl, aX, cm, cn, aY, aZ, a0, a1, a2, p, a3, a4, a5, a6, co int32
	var ae, cp, cq, a7, a8, q, B, C, a9, ba, D, bb, bc, bd, t, u int32
	var be, bf, E, bg, bh, r, i, v, P, bi, bj, Q, bk, bl, bm, bn int32
	var bo, af, bp, ag, cr, R, ah, ai, bq, j, S, br, bs, bt, F int32
	var cs int64
	_, _, _ = bA, bD, bL
	aj = 0
	bu = m.G0
	b = bu - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	bv = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cs
	if l3 == aj {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto a
	}
	if T == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J + 125320
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, J+124861, b+16)
	a = m.M
a:
	bt = m.G1
	Fn2451(m, bt+98884, 280, bt+3214)
	a = m.M
	F = 0
d:
	m.G0 = b + 112
	return F
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		F = j
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		F = j
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		F = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	F = j
	goto d
s:
	if 1073741823 < ah {
		j = R
		goto c
	}
	bq = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bq
	if bq != 0 {
		j = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	j = R
	goto c
t:
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	R = bp
	ah = cr
	ai = ag
	goto s
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Q == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	if i == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	bo = m.G1
	Fn2451(m, bo+98884, v, bo+3214)
	a = m.M
	af = 0
	if r == af {
		j = af
		goto c
	}
	bp = af
	ag = r
	goto t
L:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	bE = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[56])))
	bF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aq == ao {
		goto M
	}
	bG = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, w, ap)
	a = m.M
	d = bG
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	K = 0
	if d == K {
		V = K
		goto u
	}
	bI = m.G5
	if d != bI {
		goto O
	}
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 20102
	bJ = m.G4
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, ar+125025, b)
	a = m.M
	V = K
u:
	t = 0
	u = V
v:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	E = 0
	if t == E {
		r = E
		i = u
		v = x
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		r = E
		i = u
		v = x
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		r = E
		i = u
		v = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	r = E
	i = u
	v = x
	goto b
P:
	if k == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	x = 281
	c = m.Env.PyList_New(m, I)
	a = m.M
	if c != 0 {
		goto L
	}
	r = 0
	i = I
	v = x
	goto b
q:
	if l2 != 1 {
		goto K
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	w = H
	goto j
r:
	bw = m.G1
	bx = Fn2537(m, l3, l1+l2<<2, b+80, b+76, l2, T, bw+99445)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bx < 0 {
		goto P
	}
	if l2 != 0 {
		w = k
		goto j
	}
	if k != 0 {
		w = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 125320
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, G+124861, b+48)
	a = m.M
	goto a
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto r
M:
	bH = m.Env.PyObject_GetAttr(m, w, ap)
	a = m.M
	d = bH
	goto N
x:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	g = O
	h = O
z:
	bS = Fn2573(m, s, aD, b+108, b+100, b+104, aE)
	a = m.M
	switch bS + 1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if g == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if h == aJ {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bT = m.G27
	if aa != bT {
		goto U
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	n = e
W:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b7 = m.G27
	if ac != b7 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aW + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	o = f
Z:
	ad = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	aX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	cm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aZ = 25
	a0 = 31
	a1 = 2
	a2 = 7
	p = Fn2441(m, b+80, 5, cm+cn+14, aY<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(aY)>>(uint(a1)%32))&a2|(aX<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(aX)>>(uint(a1)%32))&a2))
	a = m.M
	if p != 0 {
		goto aa
	}
	q = e
	B = f
	C = 0
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	D = B
	bb = C
ab:
	if D == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	t = s
	u = bb
	goto v
B:
	s = l
	aD = 0
	aE = ax
	goto x
n:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	aC = 0
	if y == aC {
		t = aC
		u = K
		goto v
	}
	s = y
	aD = Y
	aE = Z
	goto x
f:
	y = L
	Y = N
	Z = 0
	goto n
ac:
	bR = m.Env.PyObject_GetIter(m, d)
	a = m.M
	L = bR
	N = 0
	goto f
ad:
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bP = m.G13
	if az == bP {
		goto B
	}
	bQ = m.G14
	if az == bQ {
		goto B
	}
	W = m.Env.PyObject_GetIter(m, l)
	a = m.M
	X = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		L = W
		N = X
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		L = W
		N = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	L = W
	N = X
	goto f
O:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = m.G16
	bN = m.G1
	if as == bM {
		goto ae
	}
	at = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[60])))
	bO = m.G35
	if as != bO {
		goto af
	}
ae:
	au = m.Env.PyDict_Size(m, d)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av <= 1073741823 {
		goto ag
	}
	y = d
	Y = au
	Z = 1
	goto n
af:
	if at == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ax = 0
	l = m.Env.PyObject_VectorcallMethod(m, at, b+80, int32(-2147483647), ax)
	a = m.M
	if l != 0 {
		goto ad
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	V = ay
	goto u
ag:
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = av + aw
	y = d
	Y = au
	Z = aw
	goto n
C:
	q = e
	B = f
	C = p
	goto e
ah:
	aV = m.Env.PyObject_Str(m, c)
	a = m.M
	if aV != 0 {
		bp = aV
		ag = c
		goto t
	}
	r = c
	i = 0
	v = 282
	goto b
ai:
	aU = aT + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	R = c
	ah = aU
	ai = c
	goto s
S:
	ab = 0
	if g == ab {
		D = h
		bb = ab
		goto ab
	}
	q = g
	B = h
	C = ab
	goto e
T:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto D
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if g == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G27
	if b5 != b6 {
		goto ah
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT <= 1073741823 {
		goto ai
	}
	j = c
	goto c
U:
	bU = m.G26
	if aa != bU {
		goto aj
	}
	bV = m.G26
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+44))
	bX = m.T0[bW].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	z = bX
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	if z != 0 {
		n = z
		goto W
	}
	q = e
	B = f
	C = 0
	goto e
aj:
	bY = m.G10
	if aa == bY {
		bZ = m.G10
		b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+44))
		b1 = m.T0[b0].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		z = b1
		goto E
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[61])))
	b4 = m.Env.PyObject_Format(m, e, b3)
	a = m.M
	z = b4
	goto E
X:
	b8 = m.G26
	if ac != b8 {
		goto ak
	}
	b9 = m.G26
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	A = cb
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	if A != 0 {
		o = A
		goto Z
	}
	q = e
	B = f
	C = 0
	goto e
ak:
	cc = m.G10
	if ac == cc {
		cd = m.G10
		ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
		cf = m.T0[ce].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		A = cf
		goto F
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[61])))
	ci = m.Env.PyObject_Format(m, f, ch)
	a = m.M
	A = ci
	goto F
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(co <= ae) {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae + 1
		cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(cp+ae<<2))) = p
		g = e
		h = f
		goto z
	}
	cq = m.Env.PyList_Append(m, c, p)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	if cq == 0 {
		g = e
		h = f
		goto z
	}
	goto C
	goto C
}
func Fn4241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, aa, br, v, ab, I, ac, J, ad, bs, bt, K, ae, L, af int32
	var w, bu, bv, bw, bx, by, ag, N, O, ah, bz, ai, aj, P, n, o int32
	var bA, bB, bC, bD, ak, bE, al, i, d, bF, am, bG, bH, e, bI, bJ int32
	var bK, bL, an, ao, ap, aq, ar, bM, as, bN, at, bO, bP, f, au, av int32
	var bQ, bR, aw, c, ax, Q, ay, az, aA, bS, bT, bU, bV, aB, aC, bW int32
	var bX, aD, aE, aF, aG, aH, bY, aI, aJ, bZ, b0, b1, b2, aK, R, b3 int32
	var aL, b4, aM, b5, b6, b7, b8, aN, aO, b9, ca, aP, aQ, aR, aS, aT int32
	var p, aU, aV, aW, S, cb, cc, j, cd, ce, T, U, aX, aY, aZ, a0 int32
	var V, a1, r, a2, cf, cg, s, a3, a4, W, a5, a6, a7, a8, a9, x int32
	var y, z, ba, bb, bc, bd, be, k, l, g, h, bf, A, X, ch, Y int32
	var Z, B, bg, C, q, D, bh, bi, E, bj, bk, t, F, ci, cj, ck int32
	var G, bl, bm, H, bn, bo, bp, u int32
	var cl int64
	var cm float64
	_, _ = bw, ck
	bq = m.G0
	b = bq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	cl = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto m
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto n
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 72650
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27635
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, w+124861, b)
	a = m.M
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	bp = m.G1
	Fn4121(m, bp+72633, 284, bp+3506)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 72650
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27635
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, F+124861, b+32)
	a = m.M
	goto d
G:
	t = n + 2
	goto c
H:
	t = n + 3
	goto c
g:
	bE = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[64])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if am == 0 {
		goto I
	}
	bG = m.T0[am].(func(*base.Module, int32, int32) int32)(m, d, al)
	a = m.M
	e = bG
J:
	if e != 0 {
		goto K
	}
	g = 0
	h = 285
a:
	bf = m.G1
	Fn4121(m, bf+72633, h, bf+3506)
	a = m.M
	A = g
	X = 0
L:
	if A == 0 {
		C = X
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	Y = A
	Z = ch
	B = X
M:
	if 1073741823 < Z {
		C = B
		goto i
	}
	bg = Z + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bg
	if bg != 0 {
		C = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	C = B
i:
	q = C
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		u = q
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		u = q
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = q
	goto f
p:
	ag = (2 - l2) & 3
	if ag == 0 {
		P = l2
		goto N
	}
	N = l2
	O = b + 72 + l2<<2
	ah = ag
O:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if bz == 0 {
		t = N
		goto c
	}
	ai = N + 1
	aj = ah + -1
	if aj != 0 {
		N = ai
		O = O + 4
		ah = aj
		goto O
	}
	P = ai
N:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = P
	o = b + 72 + P<<2
P:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if bA == 0 {
		t = n
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bB != 0 {
		goto Q
	}
	t = n + 1
	goto c
D:
	bx = m.G1
	by = Fn4214(m, l3, ab, b+56, b+72, l2, v, bx+72650)
	a = m.M
	if by < 0 {
		goto d
	}
	goto p
m:
	if l2 != 2 {
		goto F
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	bs = m.G1
	bt = Fn4214(m, l3, ab, b+56, b+72, l2, v, bs+72650)
	a = m.M
	if bt < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
E:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto n
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bC == 0 {
		goto G
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bD == 0 {
		goto H
	}
	ak = n + 4
	if ak != 2 {
		n = ak
		o = o + 16
		goto P
	}
	goto g
I:
	bH = m.Env.PyObject_GetAttr(m, d, al)
	a = m.M
	e = bH
	goto J
K:
	bI = m.G18
	if e == bI {
		goto q
	}
	bJ = m.G17
	if e == bJ {
		goto q
	}
	bK = m.G5
	if e != bK {
		goto V
	}
q:
	bL = m.G18
	ap = base.B2i32(e == bL)
W:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if ap == 0 {
		goto X
	}
	bM = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[64])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if at == 0 {
		goto Y
	}
	bO = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	f = bO
Z:
	au = 286
	if f != 0 {
		goto aa
	}
	g = 0
	h = au
	goto a
b:
	g = k
	h = l
	goto a
s:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	k = bc
	l = be
	goto b
t:
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		k = x
		l = z
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		g = x
		h = z
		goto a
	}
	bc = x
	bd = y
	be = z
	goto s
V:
	an = 0
	ao = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if an <= ao {
		ap = ao
		goto W
	}
	x = an
	y = e
	z = 285
	goto t
k:
	aS = 290
	aT = m.Env.PyObject_Size(m, c)
	a = m.M
	if aT == -1 {
		k = c
		l = aS
		goto b
	}
	p = m.Env.PyLong_FromSsize_t(m, aT)
	a = m.M
	if p == 0 {
		k = c
		l = aS
		goto b
	}
	aU = Fn4242(m, p, i)
	a = m.M
	if 0 <= aU {
		goto ab
	}
	x = c
	y = p
	z = 290
	goto t
u:
	g = c
	h = 287
	goto a
v:
	if aH != 0 {
		goto k
	}
	bY = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[65])))
	if i == aI {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bZ = m.G26
	if aJ != bZ {
		goto ac
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = (b0 ^ -1) & 1
w:
	if R == 0 {
		goto k
	}
	b3 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[64])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if aM == 0 {
		goto ad
	}
	b5 = m.G5
	b6 = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, d, aL, b5)
	a = m.M
	aN = b6
ae:
	if 0 <= aN {
		goto af
	}
	g = c
	h = 288
	goto a
X:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aD = 0
	aE = m.Env.PyObject_VectorcallMethod(m, bX, b+56, int32(-2147483646), aD)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if aE != 0 {
		q = aE
		goto o
	}
	g = aD
	h = 295
	goto a
Y:
	bP = m.Env.PyObject_GetAttr(m, d, as)
	a = m.M
	f = bP
	goto Z
aa:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = av + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aw = 0
	c = m.Env.PyObject_VectorcallMethod(m, bR, b+56, int32(-2147483646), aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto l
	}
	Q = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		az = Q
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto l
	}
	az = ay
ai:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if c == 0 {
		g = aw
		h = au
		goto a
	}
	bS = m.G18
	if c == bS {
		goto y
	}
	bT = m.G17
	if c == bT {
		goto y
	}
	bU = m.G5
	if c != bU {
		goto aj
	}
y:
	bV = m.G18
	aH = base.B2i32(c == bV)
	goto v
aj:
	aB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aB {
		aH = aB
		goto v
	}
	goto u
ac:
	b1 = m.G10
	if aJ == b1 {
		cm = *(*float64)(unsafe.Add(a, uint32(i)+8))
		R = base.F64_ne(cm, float64(0))
		goto w
	}
	b2 = m.Env.PyObject_RichCompare(m, i, aI, int32(3))
	a = m.M
	aK = Fn4224(m, b2)
	a = m.M
	if aK < 0 {
		goto u
	}
	R = aK
	goto w
ad:
	b7 = m.G5
	b8 = m.Env.PyObject_SetAttr(m, d, aL, b7)
	a = m.M
	aN = b8
	goto ae
af:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aP = m.Env.PyObject_VectorcallMethod(m, ca, b+56, int32(-2147483646), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if aP != 0 {
		A = c
		X = aP
		goto L
	}
	g = c
	h = 289
	goto a
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if aU == 0 {
		goto al
	}
	S = 291
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[69])))
	j = Fn4118(m, cc)
	a = m.M
	if j == 0 {
		k = c
		l = S
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ce = m.G12
	if cd == ce {
		goto am
	}
	V = 0
	a1 = b + 60
	r = j
	a2 = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cg
	s = Fn4130(m, r, a1, a2)
	a = m.M
	Fn4106(m, V)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if s == 0 {
		k = c
		l = S
		goto b
	}
	W = 0
	Fn4169(m, s, W, W, W)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		k = c
		l = S
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	a7 = 291
	if a6 != 0 {
		g = c
		h = a7
		goto a
	}
	bc = c
	bd = s
	be = a7
	goto s
al:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		q = c
		goto o
	}
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	Y = c
	Z = a9
	B = c
	goto M
am:
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aX + 1
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aY + 1
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	V = U
	a1 = b + 56
	r = T
	a2 = 2
	goto an
}
func Fn4414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, by, b, bz, Z, aa, an, bA, bB, i, J, bC, bD, bE, K, ao int32
	var c, ap, aq, bF, bG, j, ar, as, at, au, L, bH, bI, bJ, av, aw int32
	var ab, d, ax, ay, N, bK, ac, k, bL, az, ad, aA, ae, aB, bM, s int32
	var t, u, bN, aC, bO, aD, bP, bQ, f, x, aE, aF, aG, aH, bR, bS int32
	var bT, bU, e, aI, aJ, aK, bV, bW, aL, O, aM, bX, bY, bZ, b0, P int32
	var af, aN, b1, b2, b3, b4, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, ag, b5, a4, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, Q, l, ch, ci, ah, a5, a6, cj, ck, g, cl, cm int32
	var ai, aj, a7, a8, a9, ba, y, ak, bb, bc, z, bd, be, A, cn, bf int32
	var bg, R, B, C, D, bh, S, T, U, V, bi, bj, n, o, p, W int32
	var bk, bl, E, v, h, w, X, bm, bn, bo, bp, bq, al, F, G, H int32
	var br, bs, q, r, bt, bu, Y, bv, bw, bx, I int32
	var co int64
	_, _ = bE, bJ
	am = 0
	by = m.G0
	b = by - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	bz = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	if l3 == am {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 11609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 125320
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, L+124861, b)
	a = m.M
a:
	bx = m.G1
	Fn4121(m, bx+11591, 1759, bx+3506)
	a = m.M
	I = 0
c:
	m.G0 = b + 80
	return I
d:
	if r == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		I = q
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bv {
		I = q
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bw
	if bw != 0 {
		I = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	I = q
	goto c
h:
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		q = F
		r = G
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bs
	if bs != 0 {
		q = F
		r = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	q = F
	r = G
	goto d
b:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	bq = m.G1
	Fn4121(m, bq+11591, E, bq+3506)
	a = m.M
	al = 0
	if w == al {
		q = al
		r = v
		goto d
	}
	F = al
	G = v
	H = w
	goto h
I:
	ab = 0
	d = Fn4131(m, j, ab, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	if d != 0 {
		goto J
	}
	S = 1760
	T = j
	U = ab
	V = 0
K:
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		n = S
		o = U
		p = V
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bj
	if bj != 0 {
		n = S
		o = U
		p = V
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	n = S
	o = U
	p = V
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if W == 0 {
		E = n
		v = o
		h = p
		w = d
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bk {
		E = n
		v = o
		h = p
		w = d
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bl
	if bl != 0 {
		E = n
		v = o
		h = p
		w = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	E = n
	v = o
	h = p
	w = d
	goto b
L:
	if i == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
M:
	aq = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bG, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	if j != 0 {
		goto I
	}
	au = 0
	E = 1760
	v = au
	h = at
	w = au
	goto b
r:
	if l2 != 1 {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	c = K
	goto l
s:
	bA = m.G1
	bB = Fn4214(m, l3, l1+l2<<2, b+72, b+56, l2, Z, bA+11609)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bB < 0 {
		goto L
	}
	if l2 != 0 {
		c = i
		goto l
	}
	if i != 0 {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 11609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 125320
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, J+124861, b+32)
	a = m.M
	goto a
G:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = an + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	goto s
J:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ac = bK
P:
	k = *(*int32)(unsafe.Add(a, uint32(ac)))
	if k == 0 {
		goto Q
	}
	bL = m.G5
	if k != bL {
		goto R
	}
Q:
	az = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if az != 0 {
		ac = az
		goto P
	}
	ad = 0
	s = ad
	t = ad
	u = ad
S:
	bN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[73])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aD == 0 {
		goto T
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	f = bP
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	x = 0
	if f == x {
		af = x
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	if aG == 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH == 0 {
		goto v
	}
	bR = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	e = bR
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aI = 0
	if e == aI {
		af = aI
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G14
	if bV != bW {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aL <= O {
		goto y
	}
	if O <= aL>>1 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O + 1
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bX+O<<2))) = e
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	if t == aS {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	if s == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if u == 0 {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto p
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	aZ = 0
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		F = a0
		G = aZ
		H = d
		goto h
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	F = a2
	G = aZ
	H = d
	goto h
R:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
X:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
Y:
	bM = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	s = k
	t = ae
	u = bM
	goto S
T:
	bQ = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	f = bQ
	goto U
f:
	Fn4123(m, N, t, s, u)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bh == 0 {
		n = B
		o = C
		p = D
		goto k
	}
	S = B
	T = bh
	U = C
	V = D
	goto K
Z:
	a3 = m.G1
	Fn4121(m, a3+11591, 1762, a3+3506)
	a = m.M
	Fn4122(m, N, b+68, b+64, b+60)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = m.G27
	if ag != b5 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		l = d
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
	l = d
A:
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[74])))
	ah = m.Env.PyUnicode_Concat(m, ci, l)
	a = m.M
	if ah != 0 {
		goto ab
	}
	B = 1764
	C = x
	D = l
	goto f
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aP
	if aP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
m:
	Fn4106(m, af)
	a = m.M
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn4106(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	b2 = m.G36
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = Fn4120(m, N, b3)
	a = m.M
	if b4 != 0 {
		goto Z
	}
	B = 1762
	C = x
	D = 0
	goto f
v:
	if aF == 0 {
		goto ad
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if bS != 0 {
		bT = Fn4259(m, f, d)
		a = m.M
		e = bT
		goto w
	}
ad:
	bU = Fn4260(m, f, d)
	a = m.M
	e = bU
	goto w
B:
	af = e
	goto m
V:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	P = m.Env.PyObject_VectorcallMethod(m, b0, b+72, int32(-2147483646), int32(0))
	a = m.M
	if P != 0 {
		goto ac
	}
	goto B
y:
	bY = m.Env.PyList_Append(m, c, e)
	a = m.M
	if bY < 0 {
		goto B
	}
	goto e
aa:
	b6 = m.G26
	if ag != b6 {
		goto ae
	}
	b7 = m.G26
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+44))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	Q = b9
C:
	if Q != 0 {
		l = Q
		goto A
	}
	B = 1764
	C = x
	D = 0
	goto f
ae:
	ca = m.G10
	if ag == ca {
		cb = m.G10
		cc = *(*int32)(unsafe.Add(a, uint32(cb)+44))
		cd = m.T0[cc].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		Q = cd
		goto C
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[76])))
	cg = m.Env.PyObject_Format(m, d, cf)
	a = m.M
	Q = cg
	goto C
ab:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[69])))
	g = Fn4118(m, ck)
	a = m.M
	if g == 0 {
		goto af
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cm = m.G12
	if cl == cm {
		goto ag
	}
	y = g
	ak = 0
	bb = -2147483647
	bc = b + 76
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	z = Fn4130(m, y, bc, bb)
	a = m.M
	Fn4106(m, ak)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if z != 0 {
		goto ai
	}
af:
	R = 0
q:
	B = 1765
	C = ah
	D = R
	goto f
ai:
	A = 0
	cn = m.G5
	Fn4169(m, z, A, A, cn)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		R = A
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		R = A
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	R = A
	goto q
ag:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a7 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a7 + 1
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a8 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a8 + 1
ak:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	y = ai
	ak = aj
	bb = 2
	bc = b + 72
	goto ah
}
func Fn5129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, bz, b, ag, L, N, ah, O, ai, P, aj, bA, bB, ak, bC, al int32
	var bD, am, s, bE, Q, bF, t, an, R, S, ao, u, ap, bG, aq, bH int32
	var ar, n, bI, as, at, bJ, bK, bL, v, bM, e, o, p, T, k, bN int32
	var U, i, bO, au, V, av, W, aw, bP, w, c, d, bQ, ax, bR, ay int32
	var bS, bT, f, az, bU, bV, q, aA, X, aB, aC, aD, aE, x, aF, aG int32
	var aH, aI, aJ, aK, y, aL, bW, z, j, h, bX, aM, bY, bZ, b0, b1 int32
	var b2, Y, aN, Z, aO, b3, aP, aa, aQ, b4, b5, ab, ac, aR, b6, aS int32
	var b7, b8, l, r, aT, A, aU, aV, aW, aX, aY, aZ, B, a0, a1, C int32
	var a2, a3, D, a4, a5, a6, ad, a7, a8, ae, a9, ba, af, bb, bc, bd int32
	var E, be, bf, bg, bh, bi, bj, bk, g, bl, bm, bn, bo, bp, bq, br int32
	var F, b9, ca, cb, G, bs, bt, H, bu, bv, I, bw, bx, by, J int32
	var cc, cd int64
	_, _, _ = bI, bL, cb
	K = 0
	bz = m.G0
	b = bz - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ag = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	if l3 == K {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto f
	}
	if L == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94621
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	bI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto M
	}
	as = n + 6745
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 2 {
		goto O
	}
	at = 3
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+124861, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto g
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	if bv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I == 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto h
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	by = m.G1
	Fn5020(m, by+94340, 190, by+1555)
	a = m.M
	J = 0
i:
	m.G0 = b + 112
	return J
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 94621
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27635
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, F+124861, b+32)
	a = m.M
	goto f
C:
	p = *(*int32)(unsafe.Add(a, uint32(b)+92))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(k)+92))
	U = bN
Q:
	i = *(*int32)(unsafe.Add(a, uint32(U)))
	if i == 0 {
		goto R
	}
	bO = m.G5
	if i != bO {
		goto S
	}
R:
	au = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if au != 0 {
		U = au
		goto Q
	}
	V = 0
	w = V
	c = V
	d = V
T:
	bQ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[79])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ay == 0 {
		goto U
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, ax)
	a = m.M
	f = bS
V:
	if f == 0 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	q = m.Env.PyObject_VectorcallMethod(m, bV, b+64, int32(-2147483645), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto j
	}
	X = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aC = X
Y:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if q == 0 {
		goto D
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = w
	if x == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if c == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if d == 0 {
		g = q
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		g = q
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK == 0 {
		bk = q
		goto E
	}
	g = q
a:
	if e == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if p == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		J = g
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		J = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	J = g
	goto i
c:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = bM
	o = v
	goto C
x:
	switch l2 + -2 {
	case 0:
		R = K
		goto F
	case 1:
		goto Z
	default:
		goto L
	}
y:
	bA = m.G1
	bB = Fn5123(m, l3, l1+l2<<2, b+64, b+88, l2, L, bA+94621)
	a = m.M
	if bB < 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ak != 0 {
		s = ak
		goto aa
	}
	bC = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < al {
		goto ab
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = al + 1
ab:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	s = am
aa:
	if 1 < uint32(l2) {
		v = s
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if bE == 0 {
		br = l2
		goto B
	}
	Q = l2 + 1
	if Q == 2 {
		v = s
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+88+Q<<2)))
	if bF == 0 {
		br = Q
		goto B
	}
	v = s
	goto c
z:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto y
A:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	goto z
K:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto A
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	if R != 0 {
		e = u
		o = R
		goto C
	}
	bG = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aq {
		goto ah
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aq + 1
ah:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	v = ar
	goto c
Z:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	R = t
	goto F
M:
	as = n + 7219
	goto N
O:
	at = 2
	goto P
S:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
aj:
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
ak:
	bP = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	w = i
	c = W
	d = bP
	goto T
U:
	bT = m.Env.PyObject_GetAttr(m, e, ax)
	a = m.M
	f = bT
	goto V
E:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = bk
	goto a
D:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	aL = *(*int32)(unsafe.Add(a, uint32(k)+88))
	bW = m.G4
	z = 192
	if aL == y {
		r = z
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	h = *(*int32)(unsafe.Add(a, uint32(bW)))
	if j == h {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bX)+84))
	if aM&67108864 == 0 {
		goto al
	}
	bY = Fn5130(m, j, h)
	a = m.M
	ab = bY
G:
	if ab == 0 {
		r = z
		goto d
	}
o:
	ac = m.G1
	Fn5020(m, ac+94340, 192, ac+1555)
	a = m.M
	Fn5131(m, k, b+108, b+100, b+104)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[79])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aS == 0 {
		goto am
	}
	b7 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, e, aR)
	a = m.M
	l = b7
an:
	if l != 0 {
		goto ao
	}
	r = 195
d:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = w
	if A == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	if c == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	a6 = m.G1
	Fn5020(m, a6+94340, r, a6+1555)
	a = m.M
	g = 0
	goto a
X:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB
	goto Y
ao:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
H:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
J:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+92))
	E = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = w
	if E == 0 {
		goto v
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto v
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	if c == 0 {
		goto w
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto w
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if d == 0 {
		g = l
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		g = l
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		g = l
		goto a
	}
	bk = l
	goto E
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+84))
	if -1 < b0 {
		goto e
	}
	if -1 < aM {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if b1&1073741824 == 0 {
		goto e
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if b2&64 == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if Y == 0 {
		goto ap
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aN < 1 {
		r = z
		goto d
	}
	Z = Y + 16
	aO = aN
aq:
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b3 == h {
		goto o
	}
	aP = aO + -1
	if aP == 0 {
		r = z
		goto d
	}
	Z = Z + 4
	aO = aP
	goto aq
e:
	b5 = m.Env.PyErr_GivenExceptionMatches(m, j, h)
	a = m.M
	ab = b5
	goto G
ap:
	aa = j
ar:
	if aa == 0 {
		goto as
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aQ != h {
		aa = aQ
		goto ar
	}
	goto o
as:
	b4 = m.G24
	ab = base.B2i32(h == b4)
	goto G
am:
	b8 = m.Env.PyObject_GetAttr(m, e, aR)
	a = m.M
	l = b8
	goto an
}
func Fn6050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, b, ak, by, z, al, P, am, Q, an, bz, bA, R, ao, S, ap int32
	var A, bB, bC, bD, bE, bF, aq, T, U, ar, bG, as, at, V, j, k int32
	var bH, bI, bJ, bK, au, av, l, aw, bL, bM, f, ax, ay, bN, bO, bP int32
	var bQ, az, aA, aB, aC, aD, bR, W, bS, r, aE, aF, bT, bU, bV, aG int32
	var n, aH, bW, X, bX, s, aI, aJ, bY, bZ, b0, aK, aL, aM, aN, b1 int32
	var b2, h, b3, b4, Y, Z, aO, aP, aQ, aR, t, aS, aa, aT, e, aU int32
	var aV, ab, b5, aW, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, B int32
	var C, ac, u, aX, o, D, aY, aZ, ad, a0, a1, a2, a3, g, a4, ch int32
	var ci, cj, a5, v, a6, a7, ck, cl, w, a8, a9, ba, ae, bb, bc, bd int32
	var E, F, af, be, bf, ag, bg, G, H, I, bh, bi, ah, ai, aj, c int32
	var d, bj, p, q, bk, bl, bm, bn, i, J, bo, bp, K, bq, br, x int32
	var L, cm, cn, co, N, bs, bt, O, bu, bv, bw, y int32
	var cp int64
	_, _ = bD, co
	bx = m.G0
	b = bx - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ak = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	cp = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	if l3 == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto l
	}
	al = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto m
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 4581
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27635
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, A+124861, b)
	a = m.M
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	bw = m.G1
	Fn5700(m, bw+4530, 1135, bw+3818)
	a = m.M
	y = 0
e:
	m.G0 = b + 96
	return y
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 4581
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27635
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, L+124861, b+32)
	a = m.M
	goto c
J:
	x = j + 2
	goto b
K:
	x = j + 3
	goto b
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aw + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	f = m.Env.PyObject_VectorcallMethod(m, bM, b+80, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if f == 0 {
		goto M
	}
	bN = m.G18
	if f == bN {
		goto o
	}
	bO = m.G17
	if f == bO {
		goto o
	}
	bP = m.G5
	if f != bP {
		goto N
	}
o:
	bQ = m.G18
	aC = base.B2i32(f == bQ)
O:
	if aC != 0 {
		goto P
	}
	aD = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[84])))
	W = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[85])))
	bS = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bR, W, bS)
	a = m.M
	if r == 0 {
		goto Q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		n = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aE + 1
	n = r
p:
	aH = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[84])))
	X = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[85])))
	bX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bW, X, bX)
	a = m.M
	if s == 0 {
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		E = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
	E = s
q:
	F = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if F == 0 {
		af = E
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = n
	p = F
	q = 0
s:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if q == 0 {
		i = p
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		i = p
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		i = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = p
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		goto i
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		y = i
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		y = i
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		y = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = i
	goto e
u:
	aq = (2 - l2) & 3
	if aq == 0 {
		V = l2
		goto S
	}
	T = l2
	U = b + 64 + l2<<2
	ar = aq
T:
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	if bG == 0 {
		x = T
		goto b
	}
	as = T + 1
	at = ar + -1
	if at != 0 {
		T = as
		U = U + 4
		ar = at
		goto T
	}
	V = as
S:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = V
	k = b + 64 + V<<2
U:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if bH == 0 {
		x = j
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bI != 0 {
		goto V
	}
	x = j + 1
	goto b
G:
	bE = m.G1
	bF = Fn5903(m, l3, al, b+80, b+64, l2, z, bE+4581)
	a = m.M
	if bF < 0 {
		goto c
	}
	goto u
l:
	if l2 != 2 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	goto f
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bz = m.G1
	bA = Fn5903(m, l3, al, b+80, b+64, l2, z, bz+4581)
	a = m.M
	if bA < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
H:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto m
V:
	bJ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bJ == 0 {
		goto J
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bK == 0 {
		goto K
	}
	au = j + 4
	if au != 2 {
		j = au
		k = k + 16
		goto U
	}
	goto f
a:
	bj = m.G1
	Fn5700(m, bj+4530, d, bj+3818)
	a = m.M
	p = 0
	q = c
	goto s
M:
	aB = m.G1
	Fn5700(m, aB+4530, 1136, aB+3818)
	a = m.M
	i = 0
	goto g
N:
	az = 0
	aA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if az <= aA {
		aC = aA
		goto O
	}
	c = az
	d = 1137
	goto a
v:
	c = 0
	d = 1138
	goto a
j:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	c = ai
	d = aj
	goto a
w:
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		c = H
		d = I
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		c = H
		d = I
		goto a
	}
	ah = G
	ai = H
	aj = I
	goto j
r:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	ag = 0
	bg = 1138
	if af == ag {
		c = ag
		d = bg
		goto a
	}
	G = af
	H = ag
	I = bg
	goto w
y:
	af = 0
	goto r
P:
	aL = 0
	aM = m.Env.PyObject_Size(m, f)
	a = m.M
	if aM != -1 {
		goto aa
	}
	c = aL
	d = 1139
	goto a
Q:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ab
	}
	bT = m.G22
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aF, bU)
	a = m.M
	if bV == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aG = Fn5703(m, W)
	a = m.M
	if aG == 0 {
		goto v
	}
	n = aG
	goto p
R:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto ac
	}
	bY = m.G22
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aJ, bZ)
	a = m.M
	if b0 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aK = Fn5703(m, X)
	a = m.M
	if aK != 0 {
		E = aK
		goto q
	}
	goto y
aa:
	if 1 < aM {
		goto ad
	}
	aN = 1140
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[86])))
	h = Fn5681(m, b2)
	a = m.M
	if h == 0 {
		c = aL
		d = aN
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b4 = m.G12
	if b3 == b4 {
		goto ae
	}
	t = h
	aS = b + 84
	aa = 0
	aT = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	e = Fn5687(m, t, aS, aT)
	a = m.M
	Fn5650(m, aa)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if e != 0 {
		goto ag
	}
	c = 0
	d = aN
	goto a
k:
	a4 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = Fn5912(m, b+80, 3, cj+39, a5<<25>>31+int32(uint32(a5)>>2)&7)
	a = m.M
	if v != 0 {
		goto ah
	}
	G = g
	H = e
	I = 1141
	goto w
ad:
	C = 0
	ac = 1142
	u = Fn5898(m, f, C, C)
	a = m.M
	if u == C {
		c = C
		d = ac
		goto a
	}
	aX = 0
	o = Fn5898(m, f, 1, aX)
	a = m.M
	if o == aX {
		goto A
	}
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = u
	p = D
	q = 0
	goto s
ae:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
aj:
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
	t = Y
	aS = b + 80
	aa = Z
	aT = 2
	goto af
ag:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = m.G27
	if ab != b5 {
		goto ak
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		g = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aW + 1
	g = e
	goto k
ak:
	b6 = m.G26
	if ab != b6 {
		goto al
	}
	b7 = m.G26
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+44))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = b9
C:
	if B != 0 {
		g = B
		goto k
	}
	c = e
	d = 1141
	goto a
al:
	ca = m.G10
	if ab == ca {
		cb = m.G10
		cc = *(*int32)(unsafe.Add(a, uint32(cb)+44))
		cd = m.T0[cc].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		B = cd
		goto C
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[89])))
	cg = m.Env.PyObject_Format(m, e, cf)
	a = m.M
	B = cg
	goto C
A:
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	ad = 0
	if o == ad {
		c = ad
		d = ac
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		c = ad
		d = ac
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	a2 = 0
	a3 = 1142
	if a1 != 0 {
		c = a2
		d = a3
		goto a
	}
	ah = o
	ai = a2
	aj = a3
	goto j
ah:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	w = Fn5687(m, cl, b+76, -2147483647)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	ba = 1141
	if w == 0 {
		c = e
		d = ba
		goto a
	}
	ae = 0
	Fn5735(m, w, ae, ae, ae)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		c = e
		d = ba
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bc
	bd = 1141
	if bc == 0 {
		ah = w
		ai = e
		aj = bd
		goto j
	}
	c = e
	d = bd
	goto a
}
func Fn6080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, bQ, b, bR, L, ay, ab, az, bS, bT, bU, bV, bW, N, bX, bY int32
	var bZ, ac, aA, ad, b0, b1, aB, b2, q, aC, O, b3, b4, b5, b6, b7 int32
	var e, aD, w, aE, aF, c, ae, P, x, b8, b9, ca, cb, af, j, cc int32
	var aG, cd, ce, cf, aH, aI, aJ, cg, ag, ch, y, aK, aL, ci, cj, ck int32
	var aM, f, cl, aN, cm, aO, cn, co, d, aP, aQ, aR, aS, cp, ah, cq int32
	var z, aT, aU, cr, cs, ct, aV, g, cu, aW, cv, aX, cw, cx, h, aY int32
	var aZ, a0, cy, cz, ai, aj, a1, a2, a3, a4, a5, A, r, a6, a7, s int32
	var a8, a9, ba, bb, cA, cB, ak, al, bc, bd, be, bf, t, bg, k, bh int32
	var cC, l, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, am, bs, bt, bu int32
	var an, bv, u, Q, R, S, bw, bx, ao, ap, aq, ar, as, T, U, V int32
	var W, X, by, bz, B, C, n, D, bA, bB, at, au, av, E, F, Y int32
	var G, bC, bD, bE, bF, v, H, bG, aw, I, J, bH, bI, o, p, bJ int32
	var bK, i, Z, bL, bM, aa, bN, bO, bP, K int32
	var cD int64
	_, _ = bZ, b5
	ax = 0
	bQ = m.G0
	b = bQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	bR = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == ax {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto m
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 79206
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 125320
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, O+124861, b)
	a = m.M
a:
	bP = m.G1
	Fn5700(m, bP+79155, 1843, bP+3818)
	a = m.M
	K = 0
c:
	m.G0 = b + 80
	return K
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aa == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bN {
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bO
	if bO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto a
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		K = i
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bL {
		K = i
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bM
	if bM != 0 {
		K = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	K = i
	goto c
K:
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[91])))
	e = Fn5680(m, q, b7)
	a = m.M
	if e != 0 {
		goto L
	}
	aD = 0
	u = q
	Q = aD
	R = aD
	S = 1845
e:
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	ao = 0
	ap = Q
	aq = 0
	ar = R
	as = S
M:
	if ap == 0 {
		B = ao
		C = aq
		n = ar
		D = as
		goto f
	}
	T = ao
	U = ap
	V = aq
	W = ar
	X = as
N:
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		B = T
		C = V
		n = W
		D = X
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		B = T
		C = V
		n = W
		D = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	B = T
	C = V
	n = W
	D = X
f:
	if n == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if C == 0 {
		v = B
		H = D
		goto d
	}
	at = B
	au = C
	av = D
p:
	E = at
	F = 0
	Y = au
	G = av
O:
	bC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	if F == 0 {
		v = E
		H = G
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		v = E
		H = G
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		v = E
		H = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = E
	H = G
d:
	bG = m.G1
	Fn5700(m, bG+79155, H, bG+3818)
	a = m.M
	aw = 0
	if e == aw {
		o = v
		p = aw
		goto h
	}
	I = v
	J = aw
r:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		o = I
		p = J
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		o = I
		p = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = I
	p = J
h:
	if o == 0 {
		i = p
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		i = p
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		i = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = p
	goto b
i:
	ad = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[92])))
	aB = 1
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[93])))
	q = Fn5679(m, b1, b+64, aB, b2, aB)
	a = m.M
	if q != 0 {
		goto K
	}
	aC = m.G1
	Fn5700(m, aC+79155, 1845, aC+3818)
	a = m.M
	i = 0
	goto b
m:
	if l2 != 1 {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto i
H:
	bU = m.G1
	bV = Fn5903(m, l3, ay, b+64, b+60, l2, L, bU+79206)
	a = m.M
	if bV < 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bW != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 79206
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 125320
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, N+124861, b+32)
	a = m.M
	goto a
I:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bS = m.G1
	bT = Fn5903(m, l3, ay, b+64, b+60, l2, L, bS+79206)
	a = m.M
	if 0 <= bT {
		goto i
	}
	goto n
L:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto R
	}
	an = 1847
t:
	bv = m.G1
	Fn5700(m, bv+79155, an, bv+3818)
	a = m.M
	I = c
	J = 0
	goto r
R:
	ae = 1847
	P = 0
	x = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[94])))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[95])))
	ca = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[84])))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[96])))
	af = Fn5688(m, x+858280, P, b8, P, b9, ca, cb)
	a = m.M
	if af == 0 {
		u = c
		Q = 0
		R = P
		S = ae
		goto e
	}
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		u = c
		Q = af
		R = P
		S = ae
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cc))) = af
	aG = 0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[97])))
	cf = m.Env.PyDict_SetItem(m, c, ce, j)
	a = m.M
	if !(aG <= cf) {
		u = c
		Q = aG
		R = j
		S = ae
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aJ = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[84])))
	ag = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[98])))
	ch = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ag, ch)
	a = m.M
	if y == 0 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		f = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	f = y
v:
	cl = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[99])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aO == 0 {
		goto T
	}
	cn = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, f, aN)
	a = m.M
	d = cn
U:
	if d != 0 {
		goto V
	}
	aP = 0
	T = c
	U = f
	V = aP
	W = aP
	X = 1848
	goto N
S:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto w
	}
	ci = m.G22
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aL, cj)
	a = m.M
	if ck != 0 {
		goto W
	}
	an = 1848
	goto t
w:
	aM = Fn5703(m, ag)
	a = m.M
	if aM != 0 {
		f = aM
		goto v
	}
	an = 1848
	goto t
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
T:
	co = m.Env.PyObject_GetAttr(m, f, aN)
	a = m.M
	d = co
	goto U
V:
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
	aS = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[84])))
	ah = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[98])))
	cq = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ah, cq)
	a = m.M
	if z == 0 {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		g = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aT + 1
	g = z
y:
	cu = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[100])))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aX == 0 {
		goto Y
	}
	cw = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, g, aW)
	a = m.M
	h = cw
Z:
	aY = 1850
	if h == 0 {
		E = c
		F = g
		Y = d
		G = aY
		goto O
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cz = m.G12
	if cy == cz {
		goto aa
	}
	a5 = b + 68
	A = h
	r = 0
	a6 = -2147483648
ab:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	s = Fn5687(m, A, a5, a6)
	a = m.M
	if r == a7 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if s == 0 {
		at = c
		au = d
		av = aY
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = m.G12
	if cA == cB {
		goto ac
	}
	t = d
	bg = b + 64 | 4
	k = 0
	bh = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	cC = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[101])))
	if l == 0 {
		bs = s
		bt = t
		bu = k
		goto ae
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bi + 1
af:
	bj = m.Env.PyObject_Vectorcall(m, t, bg, bh, l)
	a = m.M
	if k == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if bj != 0 {
		I = c
		J = bj
		goto r
	}
	am = 0
	bs = am
	bt = am
	bu = am
ae:
	ao = c
	ap = bs
	aq = bt
	ar = bu
	as = 1848
	goto M
E:
	at = c
	au = d
	av = 1850
	goto p
X:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto ag
	}
	cr = m.G22
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aU, cs)
	a = m.M
	if ct == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aV = Fn5703(m, ah)
	a = m.M
	if aV == 0 {
		goto E
	}
	g = aV
	goto y
Y:
	cx = m.Env.PyObject_GetAttr(m, g, aW)
	a = m.M
	h = cx
	goto Z
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a1 + 1
ah:
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a2 + 1
ai:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	a5 = b + 64
	A = ai
	r = aj
	a6 = 1
	goto ab
ac:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bc {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bc + 1
aj:
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bd {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bd + 1
ak:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	t = ak
	bg = b + 64
	k = al
	bh = 2
	goto ad
}
func Fn7328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bs, b, bt, U, V, am, bu, bv, l, G, bw, bx, by, H, an int32
	var j, ao, bz, W, bA, x, ap, I, bB, bC, bD, aq, ar, as, bE, bF int32
	var bG, at, g, au, av, bH, bI, r, aw, bJ, ax, bK, ay, bL, bM, s int32
	var bN, bO, X, Y, az, aA, aB, aC, aD, y, t, aE, Z, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, bP, bQ, aa, aN, bR, bS, J, bT, aO, bU, aP int32
	var bV, c, ab, bW, aQ, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var K, aR, aS, h, b8, aT, b9, aU, ca, cb, d, aV, aW, ac, cc, aX int32
	var aY, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, L, co, ad, N int32
	var aZ, f, cp, cq, ae, e, af, cr, a0, a1, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, O, cD, P, ag, a2, i, a3, cE, cF, a4, cG int32
	var cH, cI, Q, a5, ah, ai, aj, a6, R, a7, a8, a9, ba, bb, bc, u int32
	var v, w, bd, be, bf, z, A, B, C, D, bg, bh, E, n, S, o int32
	var bi, bj, bk, bl, bm, ak, p, q, bn, bo, k, T, bp, bq, br, F int32
	var cJ int64
	_, _ = by, bD
	al = 0
	bs = m.G0
	b = bs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	bt = m.G1
	cJ = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	if l3 == al {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto a
	}
	if U == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 57717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 125320
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, I+124861, b)
	a = m.M
a:
	br = m.G1
	Fn7263(m, br+57687, 105, br+2193)
	a = m.M
	F = 0
d:
	m.G0 = b + 96
	return F
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		F = k
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		F = k
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bq
	if bq != 0 {
		F = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	F = k
	goto d
c:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		k = q
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		k = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = q
	goto b
e:
	if n == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if o == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	bm = m.G1
	Fn7263(m, bm+57687, S, bm+2193)
	a = m.M
	ak = 0
	if E == ak {
		k = ak
		goto b
	}
	p = E
	q = ak
	goto c
i:
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		E = z
		n = A
		S = C
		o = D
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		E = z
		n = A
		S = C
		o = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	E = z
	n = A
	S = C
	o = D
	goto e
j:
	b8 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[106])))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aU == 0 {
		goto H
	}
	ca = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, j, aT)
	a = m.M
	d = ca
I:
	aV = 0
	if d != 0 {
		goto J
	}
	aW = 0
	u = aW
	v = aW
	w = aV
f:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto t
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	bf = 112
	if v == 0 {
		E = c
		n = u
		S = bf
		o = w
		goto e
	}
	z = c
	A = u
	B = v
	C = bf
	D = w
	goto i
k:
	aS = m.G1
	Fn7263(m, aS+57687, 108, aS+2193)
	a = m.M
	k = 0
	goto b
l:
	au = 108
	av = 0
	bH = m.G5
	bI = m.G27
	r = m.Env.PyNumber_Or(m, bI, bH)
	a = m.M
	if r != 0 {
		goto K
	}
	aw = 0
	z = aw
	A = aw
	B = g
	C = au
	D = av
	goto i
L:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto M
	}
	bE = m.G22
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, as, bF)
	a = m.M
	if bG == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	at = Fn7265(m, W)
	a = m.M
	if at == 0 {
		goto k
	}
	g = at
	goto l
N:
	if l == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
m:
	ao = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[103])))
	W = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[104])))
	bA = *(*int32)(unsafe.Add(a, uint32(W)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bz, W, bA)
	a = m.M
	if x == 0 {
		goto L
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		g = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ap + 1
	g = x
	goto l
r:
	if l2 != 1 {
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = an + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	j = H
	goto m
s:
	bu = m.G1
	bv = Fn7309(m, l3, l1+l2<<2, b+64, b+60, l2, U, bu+57717)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bv < 0 {
		goto N
	}
	if l2 != 0 {
		j = l
		goto m
	}
	if l != 0 {
		j = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 57717
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 125320
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, G+124861, b+32)
	a = m.M
	goto a
F:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = am + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto s
K:
	bJ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[105])))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ay == 0 {
		goto Q
	}
	bL = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, j, ax)
	a = m.M
	s = bL
R:
	if s != 0 {
		goto S
	}
	z = 0
	A = r
	B = g
	C = au
	D = av
	goto i
Q:
	bM = m.Env.PyObject_GetAttr(m, j, ax)
	a = m.M
	s = bM
	goto R
S:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bO = m.G12
	if bN == bO {
		goto T
	}
	aD = b + 68
	y = g
	t = 0
	aE = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	Z = Fn7260(m, y, aD, aE)
	a = m.M
	if t == 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if Z == 0 {
		goto k
	}
	bP = m.G5
	if Z != bP {
		c = Z
		goto o
	}
	bQ = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[107])))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aN {
		J = aa
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aN + 1
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[107])))
	J = bS
V:
	bT = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aO {
		c = J
		goto o
	}
	bU = m.G5
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = aP
	if aP != 0 {
		c = J
		goto o
	}
	bV = m.G5
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	c = J
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G27
	if ab != bW {
		goto W
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		h = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
	h = c
	goto j
T:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
X:
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
Y:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aD = b + 64
	y = X
	t = Y
	aE = 3
	goto U
W:
	bX = m.G26
	if ab != bX {
		goto Z
	}
	bY = m.G26
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+44))
	b0 = m.T0[bZ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = b0
y:
	if K != 0 {
		h = K
		goto j
	}
	aR = m.G1
	Fn7263(m, aR+57687, 112, aR+2193)
	a = m.M
	p = c
	q = 0
	goto c
Z:
	b1 = m.G10
	if ab == b1 {
		b2 = m.G10
		b3 = *(*int32)(unsafe.Add(a, uint32(b2)+44))
		b4 = m.T0[b3].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		K = b4
		goto y
	}
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[108])))
	b7 = m.Env.PyObject_Format(m, c, b6)
	a = m.M
	K = b7
	goto y
H:
	cb = m.Env.PyObject_GetAttr(m, j, aT)
	a = m.M
	d = cb
	goto I
J:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G27
	if ac != cc {
		goto aa
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX <= 1073741823 {
		goto ab
	}
	f = d
p:
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	e = Fn7260(m, cq, b+68, -2147483647)
	a = m.M
	if e != 0 {
		goto ac
	}
	u = 0
	v = ae
	w = f
	goto f
z:
	if 1073741823 < ad {
		f = N
		goto p
	}
	aZ = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		f = N
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = N
	goto p
aa:
	cd = m.G26
	if ac != cd {
		goto ad
	}
	ce = m.G26
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+44))
	cg = m.T0[cf].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	L = cg
A:
	if L != 0 {
		goto ae
	}
	u = 0
	v = d
	w = aV
	goto f
ab:
	aY = aX + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	ad = aY
	N = d
	goto z
ad:
	ch = m.G10
	if ac == ch {
		ci = m.G10
		cj = *(*int32)(unsafe.Add(a, uint32(ci)+44))
		ck = m.T0[cj].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		L = ck
		goto A
	}
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[108])))
	cn = m.Env.PyObject_Format(m, d, cm)
	a = m.M
	L = cn
	goto A
ae:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = co
	N = L
	goto z
ac:
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = m.G27
	if af != cr {
		goto af
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a0 <= 1073741823 {
		goto ag
	}
	i = e
q:
	a3 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	cG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = 25
	ai = 31
	aj = 7
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	R = Fn7311(m, b+64, 5, cG+cH+cI+Q, a5<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(a5)>>(uint(Q)%32))&aj|(a4<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(a4)>>(uint(Q)%32))&aj)|(a6<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(a6)>>(uint(Q)%32))&aj))
	a = m.M
	if R != 0 {
		goto ah
	}
	u = i
	v = ae
	w = f
	goto f
B:
	if 1073741823 < ag {
		i = P
		goto q
	}
	a2 = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		i = P
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = P
	goto q
af:
	cs = m.G26
	if af != cs {
		goto ai
	}
	ct = m.G26
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+44))
	cv = m.T0[cu].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	O = cv
C:
	if O != 0 {
		goto aj
	}
	u = 0
	v = e
	w = f
	goto f
ag:
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	P = e
	ag = a1
	goto B
ai:
	cw = m.G10
	if af == cw {
		cx = m.G10
		cy = *(*int32)(unsafe.Add(a, uint32(cx)+44))
		cz = m.T0[cy].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		O = cz
		goto C
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[108])))
	cC = m.Env.PyObject_Format(m, e, cB)
	a = m.M
	O = cC
	goto C
aj:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	P = O
	ag = cD
	goto B
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		p = c
		q = R
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		p = c
		q = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = c
	q = R
	goto c
}
func Fn7814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, ae, br, B, af, T, ag, U, ah, bs, bt, V, ai, W, aj int32
	var C, bu, bv, bw, bx, by, ak, X, Y, al, bz, am, an, Z, l, n int32
	var bA, bB, bC, bD, ao, c, ap, aa, o, ab, bE, aq, bF, bG, ar, bH int32
	var bI, d, as, at, au, av, aw, ax, ay, bJ, ac, bK, s, az, aA, bL int32
	var bM, bN, aB, t, aC, bO, ad, bP, u, aD, aE, bQ, bR, bS, aF, D int32
	var f, bT, aG, bU, bV, aH, bW, bX, g, aI, aJ, aK, aL, aM, p, bY int32
	var aN, bZ, b0, aO, b1, b2, q, aP, aQ, aR, aS, v, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, E, F, G, H, w, a4, a5, I, J int32
	var K, L, a6, a7, h, x, N, a8, a9, ba, y, i, j, r, k, bb int32
	var bc, bd, be, bf, bg, e, O, bh, bi, P, bj, bk, z, Q, b3, b4 int32
	var b5, R, bl, bm, S, bn, bo, bp, A int32
	var b6 int64
	_, _ = bw, b5
	bq = m.G0
	b = bq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ae = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	b6 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	if l3 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto m
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto n
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 24223
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 27635
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+124861, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bn {
		goto g
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bo
	if bo != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	bp = m.G1
	Fn7750(m, bp+24191, 126, bp+2309)
	a = m.M
	A = 0
e:
	m.G0 = b + 80
	return A
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bm
	if bm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 24223
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27635
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, Q+124861, b+32)
	a = m.M
	goto c
G:
	z = l + 2
	goto a
H:
	z = l + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
I:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if o != 0 {
		goto J
	}
	ab = 0
	E = ab
	F = ab
	G = ab
	H = 132
	w = c
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if E == 0 {
		h = F
		x = G
		N = H
		goto h
	}
	I = E
	J = F
	K = G
	L = H
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		h = J
		x = K
		N = L
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		h = J
		x = K
		N = L
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	h = J
	x = K
	N = L
h:
	if h == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ba = m.G1
	Fn7750(m, ba+24191, N, ba+2309)
	a = m.M
	y = 0
	if x == y {
		e = y
		goto b
	}
	i = y
	j = y
	r = x
	k = y
j:
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto q
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bc
	if bc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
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
		e = k
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		e = k
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		e = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = k
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		A = e
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bj {
		A = e
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bk
	if bk != 0 {
		A = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	A = e
	goto e
r:
	ak = (2 - l2) & 3
	if ak == 0 {
		Z = l2
		goto L
	}
	X = l2
	Y = b + 56 + l2<<2
	al = ak
M:
	bz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bz == 0 {
		z = X
		goto a
	}
	am = X + 1
	an = al + -1
	if an != 0 {
		X = am
		Y = Y + 4
		al = an
		goto M
	}
	Z = am
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = Z
	n = b + 56 + Z<<2
N:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if bA == 0 {
		z = l
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bB != 0 {
		goto O
	}
	z = l + 1
	goto a
D:
	bx = m.G1
	by = Fn7790(m, l3, af, b+64, b+56, l2, B, bx+24223)
	a = m.M
	if by < 0 {
		goto c
	}
	goto r
m:
	if l2 != 2 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
n:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	bs = m.G1
	bt = Fn7790(m, l3, af, b+64, b+56, l2, B, bs+24223)
	a = m.M
	if bt < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
E:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto n
O:
	bC = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bC == 0 {
		goto G
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bD == 0 {
		goto H
	}
	ao = l + 4
	if ao != 2 {
		l = ao
		n = n + 16
		goto N
	}
	goto f
J:
	bE = m.G27
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto T
	}
	bF = m.G27
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
T:
	bG = m.G27
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	ar = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483644), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if d == 0 {
		aw = m.G1
		Fn7750(m, aw+24191, 132, aw+2309)
		a = m.M
		e = 0
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
U:
	ay = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[116])))
	ac = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[117])))
	bK = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, ac, bK)
	a = m.M
	if s == 0 {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		t = s
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	t = s
u:
	aC = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[116])))
	ad = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[118])))
	bP = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bO, ad, bP)
	a = m.M
	if u == 0 {
		goto W
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		D = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aD + 1
	D = u
v:
	f = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if f != 0 {
		goto X
	}
	E = c
	F = D
	G = d
	H = 133
	w = t
	goto o
w:
	I = c
	J = 0
	K = d
	L = 133
	goto K
V:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto Y
	}
	bL = m.G22
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, aA, bM)
	a = m.M
	if bN == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aB = Fn7756(m, ac)
	a = m.M
	if aB == 0 {
		goto w
	}
	t = aB
	goto u
x:
	E = c
	F = 0
	G = d
	H = 133
	w = t
	goto o
W:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto Z
	}
	bQ = m.G22
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aE, bR)
	a = m.M
	if bS == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aF = Fn7756(m, ad)
	a = m.M
	if aF == 0 {
		goto x
	}
	D = aF
	goto v
X:
	bT = m.G27
	aG = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aG {
		goto aa
	}
	bU = m.G27
	*(*int32)(unsafe.Add(a, uint32(bU))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	bV = m.G27
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aH = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bX, b+64, int32(-2147483644), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if g != 0 {
		goto ab
	}
	a0 = 133
ac:
	a1 = 0
	a2 = a0
ad:
	a3 = m.G1
	Fn7750(m, a3+24191, a2, a3+2309)
	a = m.M
	i = a1
	j = g
	r = d
	k = 0
	goto j
ab:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
ae:
	p = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if p == 0 {
		goto af
	}
	bY = m.G27
	aN = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aN {
		goto ag
	}
	bZ = m.G27
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aN + 1
ag:
	b0 = m.G27
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	aO = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, b2, b+64, int32(-2147483644), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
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
	if q != 0 {
		goto ah
	}
	a0 = 134
	goto ac
af:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aY = m.G1
	Fn7750(m, aY+24191, 134, aY+2309)
	a = m.M
	aZ = 0
	i = aZ
	j = g
	r = d
	k = aZ
	goto j
ah:
	v = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if v == 0 {
		a1 = q
		a2 = 136
		goto ad
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aU + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aV + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	i = q
	j = g
	r = d
	k = v
	goto j
}
func Fn8082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, X, a7, x, Y, F, Z, G, aa, a8, a9, H, ab, I, ac int32
	var y, ba, bb, bc, bd, be, ad, J, K, ae, bf, af, ag, L, i, j int32
	var bg, bh, bi, bj, ah, ai, g, k, bk, N, bl, o, aj, ak, bm, bn int32
	var bo, al, h, am, an, ao, ap, aq, ar, as, at, bp, bq, d, au, av int32
	var aw, O, br, bs, c, ax, ay, p, bt, az, bu, bv, bw, P, bx, by int32
	var aA, bz, bA, aB, bB, z, Q, aC, aD, aE, aF, q, bC, aG, R, S int32
	var T, bD, bE, U, aH, bF, V, bG, bH, aI, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, aJ, bQ, bR, aK, bS, bT, bU, bV, bW, bX, aL, bY, bZ, b0 int32
	var b1, b2, b3, aM, W, b4, b5, l, aN, e, aO, aP, aQ, aR, r, n int32
	var s, aS, aT, aU, aV, aW, f, A, aX, aY, B, aZ, a0, t, C, b6 int32
	var b7, b8, D, a1, a2, E, a3, a4, a5, u int32
	var b9 int64
	var ca, cb, v, w float64
	_, _ = bc, b8
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	b9 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto g
	}
	if x == 0 {
		goto p
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27635
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, y+124861, b)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	a5 = m.G1
	Fn7921(m, a5+100657, 252, a5+2740)
	a = m.M
	u = 0
i:
	m.G0 = b + 80
	return u
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27635
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, C+124861, b+32)
	a = m.M
	goto g
D:
	t = i + 2
	goto f
E:
	t = i + 3
	goto f
j:
	ai = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[123])))
	N = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[124])))
	bl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bk, N, bl)
	a = m.M
	if o == 0 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		h = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aj + 1
	h = o
r:
	am = m.Env.PyObject_IsInstance(m, g, h)
	a = m.M
	if am != -1 {
		goto G
	}
	n = 0
	s = h
s:
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto t
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if n == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	aW = m.G1
	Fn7921(m, aW+100657, 253, aW+2740)
	a = m.M
	f = 0
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		u = f
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		u = f
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		u = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = f
	goto i
u:
	ad = (2 - l2) & 3
	if ad == 0 {
		L = l2
		goto H
	}
	J = l2
	K = b + 72 + l2<<2
	ae = ad
I:
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if bf == 0 {
		t = J
		goto f
	}
	af = J + 1
	ag = ae + -1
	if ag != 0 {
		J = af
		K = K + 4
		ae = ag
		goto I
	}
	L = af
H:
	if uint32(l2+1) < 3 {
		goto j
	}
	i = L
	j = b + 72 + L<<2
J:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if bg == 0 {
		t = i
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bh != 0 {
		goto K
	}
	t = i + 1
	goto f
A:
	bd = m.G1
	be = Fn8050(m, l3, Y, b+56, b+72, l2, x, bd+100969)
	a = m.M
	if be < 0 {
		goto g
	}
	goto u
p:
	if l2 != 2 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto j
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	a8 = m.G1
	a9 = Fn8050(m, l3, Y, b+56, b+72, l2, x, a8+100969)
	a = m.M
	if a9 < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto u
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto q
K:
	bi = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bi == 0 {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bj == 0 {
		goto E
	}
	ah = i + 4
	if ah != 2 {
		i = ah
		j = j + 16
		goto J
	}
	goto j
F:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto P
	}
	bm = m.G22
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ak, bn)
	a = m.M
	if bo == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	al = Fn7926(m, N)
	a = m.M
	if al == 0 {
		goto d
	}
	h = al
	goto r
G:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if am != 0 {
		goto Q
	}
	ap = m.G17
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		f = ap
		goto e
	}
	ar = m.G17
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	f = ar
	goto e
Q:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = as + 1
R:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	d = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483647), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if d == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
S:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = m.Env.PyObject_VectorcallMethod(m, bs, b+56, int32(-2147483647), O)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if c == 0 {
		n = O
		s = d
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = m.G10
	if p != bt {
		goto T
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G10
	if az != bu {
		goto U
	}
	ca = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cb = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bv = m.G18
	if base.F64_ne(cb, ca) != 0 {
		goto b
	}
	e = bv
a:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	if r == 1073741823 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		f = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	goto e
m:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		e = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aN + 1
	e = l
	goto a
n:
	b5 = m.G17
	l = b5
	goto m
o:
	b4 = m.G18
	if W == 0 {
		l = b4
		goto m
	}
	goto n
c:
	aM = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aM != 0 {
		e = aM
		goto a
	}
	n = c
	s = d
	goto s
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = b2 - b3
	goto o
W:
	bJ = m.G27
	if p != bJ {
		goto X
	}
	bK = m.G18
	if d == c {
		e = bK
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G27
	if bL != bM {
		goto c
	}
	bN = m.G17
	bO = m.G18
	bP = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bP != 0 {
		goto Y
	}
	aJ = bN
Z:
	e = aJ
	goto a
b:
	bI = m.G17
	e = bI
	goto a
T:
	bz = m.G26
	if p != bz {
		goto W
	}
	bA = m.G18
	if d == c {
		e = bA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G26
	if aB != bB {
		goto aa
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != Q {
		goto ab
	}
	q = int32(uint32(z) >> 3)
ac:
	bC = m.G18
	if q == 0 {
		l = bC
		goto m
	}
	if q == 1 {
		goto V
	}
	aG = q<<2 + 8
	R = d + aG
	S = q
	T = c + aG
ad:
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bD - bE
	if uint32(S) < 2 {
		W = U
		goto o
	}
	aH = -4
	if U == 0 {
		R = R + aH
		S = S + -1
		T = T + aH
		goto ad
	}
	W = U
	goto o
U:
	bw = m.G26
	if az != bw {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(P) {
		goto ae
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = m.G18
	if base.F64_ne(v, base.F64_convert_i32_s(bx*(1-P&3))) != 0 {
		goto b
	}
	e = by
	goto a
ae:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(v)<<1) {
		goto b
	}
	aA = P & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto af
	}
	if 1 < uint32(aA) {
		goto b
	}
	if base.F64_lt(v, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
af:
	if aA == 0 {
		goto b
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aa:
	bF = m.G10
	if aB != bF {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(V) {
		goto ag
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bH = m.G18
	if base.F64_ne(w, base.F64_convert_i32_s(bG*(1-V&3))) != 0 {
		goto b
	}
	e = bH
	goto a
ab:
	aC = 3
	aD = z & aC
	if aD != Q&aC {
		goto n
	}
	aE = 3
	aF = int32(uint32(z) >> (uint(aE) % 32))
	if base.B2i32(aF-int32(uint32(Q)>>(uint(aE)%32)) != 0)&base.B2i32(aD != 1) != 0 {
		goto n
	}
	q = aF
	goto ac
ag:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(w)<<1) {
		goto b
	}
	aI = V & 3
	if base.F64_ge(w, float64(0)) == 0 {
		goto ah
	}
	if 1 < uint32(aI) {
		goto b
	}
	if base.F64_lt(w, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ah:
	if aI == 0 {
		goto b
	}
	if base.F64_gt(w, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
X:
	bQ = m.G31
	if p != bQ {
		goto ai
	}
	bR = m.G18
	if d == c {
		e = bR
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = m.G31
	if aK != bS {
		goto aj
	}
	bT = Fn8083(m, d, c)
	a = m.M
	e = bT
	goto a
Y:
	aJ = bO
	goto Z
ai:
	bW = m.G32
	if p != bW {
		goto c
	}
	bX = m.G18
	if d == c {
		e = bX
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G32
	if aL != bY {
		goto ak
	}
	bZ = Fn8085(m, d, c)
	a = m.M
	e = bZ
	goto a
aj:
	bU = m.G32
	if aK != bU {
		goto c
	}
	bV = Fn8084(m, d, c)
	a = m.M
	e = bV
	goto a
ak:
	b0 = m.G31
	if aL != b0 {
		goto c
	}
	b1 = Fn8086(m, d, c)
	a = m.M
	e = b1
	goto a
}
func Fn9044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, b, ac, bu, D, ad, Q, ae, R, af, bv, bw, S, ag, T, ah int32
	var E, bx, by, bz, bA, bB, ai, U, V, aj, bC, ak, al, W, p, q int32
	var bD, bE, bF, bG, am, s, an, l, ao, ap, bH, bI, aq, ar, as, n int32
	var d, at, i, au, bJ, bK, av, bL, bM, bN, c, aw, ax, ay, az, bO int32
	var X, bP, t, aA, aB, bQ, bR, bS, aC, aD, j, bT, bU, Y, Z, aE int32
	var aF, aG, aH, u, aI, r, aJ, v, aK, aL, aM, aN, bV, bW, k, aO int32
	var aP, aQ, aR, aS, aT, bX, aa, bY, aU, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, F, ca, aV, aW, aX, cb, cc, aY, o, cd, ce, cf int32
	var w, aZ, a0, cg, ch, x, a1, a2, a3, ci, ab, a4, cj, a5, a6, a7 int32
	var G, H, I, a8, a9, ba, bb, bc, e, f, g, h, bd, J, y, z int32
	var A, be, bf, bg, bh, bi, bj, K, bk, bl, L, bm, bn, B, N, ck int32
	var cl, cm, O, bo, bp, P, bq, br, bs, C int32
	var cn int64
	_, _ = bz, cm
	bt = m.G0
	b = bt - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	cn = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	if l3 == 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto q
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto r
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 82298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27635
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, E+124861, b)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	if br != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	bs = m.G1
	Fn8765(m, bs+82258, 1856, bs+3787)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bo {
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bp
	if bp != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 82298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 27635
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, N+124861, b+32)
	a = m.M
	goto c
H:
	B = p + 2
	goto b
I:
	B = p + 3
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
J:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ao = 0
	ap = 1868
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[128])))
	aq = m.Env.PySequence_Contains(m, s, bI)
	a = m.M
	if ao <= aq {
		goto K
	}
	ar = 0
	e = s
	f = ar
	g = ar
	h = ap
a:
	bd = m.G1
	Fn8765(m, bd+82258, h, bd+3787)
	a = m.M
	J = e
	y = f
	z = g
	A = ao
L:
	if y == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	if z == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		C = A
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		C = A
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	if bn != 0 {
		C = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	C = A
	goto e
t:
	ai = (2 - l2) & 3
	if ai == 0 {
		W = l2
		goto M
	}
	U = l2
	V = b + 72 + l2<<2
	aj = ai
N:
	bC = *(*int32)(unsafe.Add(a, uint32(V)))
	if bC == 0 {
		B = U
		goto b
	}
	ak = U + 1
	al = aj + -1
	if al != 0 {
		U = ak
		V = V + 4
		aj = al
		goto N
	}
	W = ak
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = W
	q = b + 72 + W<<2
O:
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if bD == 0 {
		B = p
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bE != 0 {
		goto P
	}
	B = p + 1
	goto b
E:
	bA = m.G1
	bB = Fn8903(m, l3, ad, b+56, b+72, l2, D, bA+82298)
	a = m.M
	if bB < 0 {
		goto c
	}
	goto t
q:
	if l2 != 2 {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto f
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	bv = m.G1
	bw = Fn8903(m, l3, ad, b+56, b+72, l2, D, bv+82298)
	a = m.M
	if bw < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto r
P:
	bF = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bF == 0 {
		goto H
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bG == 0 {
		goto I
	}
	am = p + 4
	if am != 2 {
		p = am
		q = q + 16
		goto O
	}
	goto f
K:
	as = 0
	n = as
	d = s
	at = aq
	i = as
U:
	if at != 1 {
		goto V
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G16
	bK = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[128])))
	if au == bJ {
		goto W
	}
	bL = m.G35
	if au != bL {
		goto X
	}
W:
	bM = Fn8924(m, d, av)
	a = m.M
	c = bM
Y:
	if c != 0 {
		goto Z
	}
	e = d
	f = n
	g = i
	h = 1869
	goto a
u:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	e = d
	f = c
	g = bb
	h = bc
	goto a
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		e = d
		f = c
		g = H
		h = I
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		e = d
		f = c
		g = H
		h = I
		goto a
	}
	ba = G
	bb = H
	bc = I
	goto u
k:
	G = l
	H = i
	I = 1870
	goto v
l:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[129])))
	cf = m.G5
	w = m.Env.PyUnicode_Concat(m, ce, o)
	a = m.M
	if w != 0 {
		goto aa
	}
	G = o
	H = cf
	I = 1872
	goto v
ab:
	e = k
	f = c
	g = k
	h = ap
	goto a
m:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = m.G12
	if bT == bU {
		goto ac
	}
	u = j
	aI = -2147483647
	r = 0
	aJ = b + 60
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	v = Fn8758(m, u, aJ, aI)
	a = m.M
	if r == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if v == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	k = m.Env.PyObject_VectorcallMethod(m, bW, b+56, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if k != 0 {
		goto ae
	}
	e = d
	f = c
	g = i
	h = 1870
	goto a
V:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
af:
	J = d
	y = n
	z = i
	A = d
	goto L
X:
	bN = m.Env.PyObject_GetItem(m, d, av)
	a = m.M
	c = bN
	goto Y
Z:
	if n == 0 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ay + 1
ag:
	az = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[131])))
	X = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[132])))
	bP = *(*int32)(unsafe.Add(a, uint32(X)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bO, X, bP)
	a = m.M
	if t == 0 {
		goto ah
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		j = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
	j = t
	goto m
ah:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ai
	}
	bQ = m.G22
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aB, bR)
	a = m.M
	if bS == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aC = Fn8768(m, X)
	a = m.M
	if aC != 0 {
		j = aC
		goto m
	}
	goto k
ac:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
aj:
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ak:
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
	u = Y
	aI = 2
	r = Z
	aJ = b + 56
	goto ad
ae:
	if i == 0 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	bX = m.G5
	if k != bX {
		goto al
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G27
	if aa != bY {
		goto am
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		o = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
	o = c
	goto l
al:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aV + 1
an:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[128])))
	aY = m.Env.PySequence_Contains(m, k, cc)
	a = m.M
	if 0 <= aY {
		n = c
		d = k
		at = aY
		i = k
		goto U
	}
	goto ab
am:
	bZ = m.G26
	if aa != bZ {
		goto ao
	}
	b0 = m.G26
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+44))
	b2 = m.T0[b1].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = b2
B:
	ca = m.G5
	if F != 0 {
		o = F
		goto l
	}
	e = d
	f = c
	g = ca
	h = 1872
	goto a
ao:
	b3 = m.G10
	if aa == b3 {
		b4 = m.G10
		b5 = *(*int32)(unsafe.Add(a, uint32(b4)+44))
		b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		F = b6
		goto B
	}
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[133])))
	b9 = m.Env.PyObject_Format(m, c, b8)
	a = m.M
	F = b9
	goto B
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	cg = m.G6
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	x = Fn8758(m, ch, b+60, -2147483647)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	a3 = 1872
	ci = m.G5
	if x == 0 {
		e = d
		f = c
		g = ci
		h = a3
		goto a
	}
	ab = 0
	Fn8800(m, x, ab, ab, ab)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	cj = m.G5
	if 1073741823 < a4 {
		e = d
		f = c
		g = cj
		h = a3
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	a6 = 1872
	a7 = m.G5
	if a5 != 0 {
		e = d
		f = c
		g = a7
		h = a6
		goto a
	}
	ba = x
	bb = a7
	bc = a6
	goto u
}
func Fn9298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, Y, br, w, Z, H, aa, I, ab, bs, bt, J, ac, K, ad int32
	var x, bu, bv, bw, bx, by, ae, L, N, af, bz, ag, ah, O, k, l int32
	var bA, bB, bC, bD, ai, P, c, aj, g, ak, bE, bF, bG, al, f, am int32
	var an, ao, ap, aq, ar, bH, Q, bI, q, as, at, bJ, bK, bL, au, h int32
	var av, aw, ax, bM, bN, ay, az, aA, bO, R, y, aB, i, aC, bP, bQ int32
	var S, T, aD, aE, aF, aG, aH, aI, n, r, o, aJ, aK, aL, aM, d int32
	var aN, bR, bS, bT, aO, aP, aQ, bU, bV, aR, e, aS, aT, bW, aU, bX int32
	var aV, bY, bZ, aW, aX, aY, b0, b1, b2, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, U, p, a7, a8, a9, ba, z, bb, bc, bd, be, s, t, bf, A int32
	var V, b3, W, B, X, bg, j, C, bh, bi, D, bj, bk, u, E, b4 int32
	var b5, b6, F, bl, bm, G, bn, bo, bp, v int32
	var b7 int64
	_, _, _, _, _ = bw, bG, bT, b2, b6
	bq = m.G0
	b = bq - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	Y = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	b7 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b7
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto m
	}
	Z = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 52065
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 27635
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, x+124861, b+48)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if G == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bp = m.G1
	Fn9155(m, bp+51935, 576, bp+2093)
	a = m.M
	v = 0
d:
	m.G0 = b + 128
	return v
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if F == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E + 52065
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E + 27635
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, E+124861, b+80)
	a = m.M
	goto b
F:
	u = k + 2
	goto a
G:
	u = k + 3
	goto a
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
H:
	g = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if g != 0 {
		goto I
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 67547
	bE = m.G11
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, ak+62705, b)
	a = m.M
	s = c
	t = 577
f:
	bf = m.G1
	Fn9155(m, bf+51935, t, bf+2093)
	a = m.M
	A = s
	V = 0
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	W = A
	B = V
	X = b3
J:
	if 1073741823 < X {
		j = B
		goto i
	}
	bg = X + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bg
	if bg != 0 {
		j = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	j = B
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if C == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if D == 0 {
		v = j
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		v = j
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		v = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = j
	goto d
p:
	ae = (2 - l2) & 3
	if ae == 0 {
		O = l2
		goto K
	}
	L = l2
	N = b + 120 + l2<<2
	af = ae
L:
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if bz == 0 {
		u = L
		goto a
	}
	ag = L + 1
	ah = af + -1
	if ah != 0 {
		L = ag
		N = N + 4
		af = ah
		goto L
	}
	O = ag
K:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = O
	l = b + 120 + O<<2
M:
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if bA == 0 {
		u = k
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bB != 0 {
		goto N
	}
	u = k + 1
	goto a
C:
	bx = m.G1
	by = Fn9212(m, l3, Z, b+104, b+120, l2, w, bx+52065)
	a = m.M
	if by < 0 {
		goto b
	}
	goto p
m:
	if l2 != 2 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	goto e
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	bs = m.G1
	bt = Fn9212(m, l3, Z, b+104, b+120, l2, w, bs+52065)
	a = m.M
	if bt < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	goto n
N:
	bC = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bC == 0 {
		goto F
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bD == 0 {
		goto G
	}
	ai = k + 4
	if ai != 2 {
		k = ai
		l = l + 16
		goto M
	}
	goto e
I:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
S:
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	am = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	if am != -1 {
		goto T
	}
	z = g
	bb = 577
U:
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	be = m.G1
	Fn9155(m, be+51935, bb, be+2093)
	a = m.M
	A = c
	V = 0
	goto o
T:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if am == 0 {
		goto V
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap <= 1073741823 {
		goto W
	}
	j = c
	goto i
V:
	ar = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[136])))
	Q = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[137])))
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bH, Q, bI)
	a = m.M
	if q == 0 {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		h = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	h = q
s:
	av = m.Env.PyObject_IsInstance(m, c, h)
	a = m.M
	if av != -1 {
		goto Y
	}
	z = h
	bb = 579
	goto U
W:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	W = c
	B = c
	X = aq
	goto J
X:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto t
	}
	bJ = m.G22
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, at, bK)
	a = m.M
	if bL != 0 {
		goto Z
	}
	s = c
	t = 579
	goto f
t:
	au = Fn9158(m, Q)
	a = m.M
	if au != 0 {
		h = au
		goto s
	}
	s = c
	t = 579
	goto f
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if av != 0 {
		goto aa
	}
	i = c
g:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bQ = m.G12
	if bP == bQ {
		goto ac
	}
	aH = -2147483647
	aI = b + 108
	n = 0
	r = f
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	o = Fn9148(m, r, aI, aH)
	a = m.M
	if n == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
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
	if o != 0 {
		goto ae
	}
	s = i
	t = 581
	goto f
aa:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G27
	if bM != bN {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay <= 1073741823 {
		goto ag
	}
	i = c
	goto g
w:
	if 1073741823 < R {
		i = y
		goto g
	}
	aB = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		i = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = y
	goto g
af:
	aA = m.Env.PyObject_Str(m, c)
	a = m.M
	if aA != 0 {
		goto ah
	}
	s = c
	t = 580
	goto f
ag:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	R = az
	y = c
	goto w
ah:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	R = bO
	y = aA
	goto w
ac:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aD + 1
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
aj:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aH = 2
	aI = b + 104
	n = T
	r = S
	goto ad
ae:
	d = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if d != 0 {
		goto ak
	}
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 67547
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aN+62705, b+16)
	a = m.M
	a2 = 0
al:
	a3 = 582
	a4 = a2
am:
	a5 = m.G1
	Fn9155(m, a5+51935, a3, a5+2093)
	a = m.M
	a6 = a4
an:
	U = 0
	p = a6
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if p == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	A = i
	V = U
	goto o
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		aQ = d
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
	aP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aP == 0 {
		goto ap
	}
	aQ = aP
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aR = 0
	e = m.Env.PyObject_VectorcallMethod(m, bV, b+104, int32(-2147483646), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if e == 0 {
		a2 = aR
		goto al
	}
	bW = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[139])))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(bX)+76))
	if aV == 0 {
		goto aq
	}
	bY = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, e, aU, o)
	a = m.M
	aW = bY
ar:
	if 0 <= aW {
		goto as
	}
	a3 = 583
	a4 = e
	goto am
ap:
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY + 67547
	b0 = m.G11
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, aY+62705, b+32)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	a1 = m.G1
	Fn9155(m, a1+51935, 582, a1+2093)
	a = m.M
	a6 = 0
	goto an
aq:
	bZ = m.Env.PyObject_SetAttr(m, e, aU, o)
	a = m.M
	aW = bZ
	goto ar
as:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(aX <= 1073741823) {
		U = e
		p = e
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aX + 1
	U = e
	p = e
	goto y
}
func Fn9908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bx, b, ag, x, ah, J, ai, K, aj, L, ak, by, bz, N, al int32
	var O, am, P, an, y, bA, bB, bC, bD, bE, ao, ap, Q, R, bF, S int32
	var T, k, l, bG, bH, bI, bJ, aq, e, ar, bK, U, bL, bM, V, W int32
	var as, at, au, av, n, p, aw, ax, c, ay, az, aA, aB, aC, bN, X int32
	var bO, q, aD, aE, bP, bQ, bR, aF, d, aG, r, aH, bS, bT, s, aI int32
	var aJ, aK, aL, t, aM, aN, Y, aO, aP, aQ, Z, aR, bU, bV, aa, ab int32
	var aS, aT, aU, aV, aW, u, o, aX, bW, bX, f, aY, aZ, a0, a1, a2 int32
	var a3, bY, a4, bZ, a5, b0, b1, g, a6, b2, b3, b4, z, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, h, i, bg, b5, ac, ad, ae, bh, A, B int32
	var bi, bj, j, C, bk, bl, D, bm, bn, E, bo, bp, v, F, b6, b7 int32
	var b8, G, bq, br, H, bs, bt, I, bu, bv, bw, w int32
	var b9, ca int64
	_, _ = bC, b8
	af = 0
	bx = m.G0
	b = bx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ag = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	if l3 == af {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto o
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27635
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, y+124861, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bw = m.G1
	Fn9657(m, bw+109177, 3016, bw+2429)
	a = m.M
	w = 0
e:
	m.G0 = b + 96
	return w
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27635
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, F+124861, b+32)
	a = m.M
	goto c
H:
	v = l + 2
	goto b
I:
	v = l + 3
	goto b
J:
	v = l2 + R
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
K:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = m.G12
	if bL == bM {
		goto L
	}
	n = 0
	p = e
	aw = b + 68
	ax = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	c = Fn9643(m, p, aw, ax)
	a = m.M
	if n == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if c == 0 {
		goto N
	}
	aC = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[142])))
	X = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[143])))
	bO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bN, X, bO)
	a = m.M
	if q == 0 {
		goto O
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		d = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
	d = q
s:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
P:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		t = c
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	aH = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bT, b+64, int32(-2147483645), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if s != 0 {
		goto R
	}
	t = 0
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	Y = 0
	aO = 3018
	if t == Y {
		h = Y
		i = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		h = Y
		i = aO
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	Z = 0
	aR = 3018
	if aQ == Z {
		bc = Z
		bd = aR
		be = t
		goto w
	}
	h = Z
	i = aR
a:
	bg = m.G1
	Fn9657(m, bg+109177, i, bg+2429)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = h
	ad = 0
	ae = b5
S:
	if 1073741823 < ae {
		goto x
	}
	bh = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if ac == 0 {
		j = ad
		goto g
	}
	A = ac
	B = ad
T:
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		j = B
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		j = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	j = B
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		w = j
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		w = j
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		w = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	w = j
	goto e
y:
	ao = 3
	ap = l2 & ao
	if ap == ao {
		T = l2
		goto U
	}
	Q = b + 80 + l2<<2
	R = 0
V:
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bF == 0 {
		goto J
	}
	S = R + 1
	if ap^S != 3 {
		Q = Q + 4
		R = S
		goto V
	}
	T = l2 + S
U:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 80 + T<<2
	l = T
W:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if bG == 0 {
		v = l
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bH != 0 {
		goto X
	}
	v = l + 1
	goto b
E:
	bD = m.G1
	bE = Fn9762(m, l3, ah, b+64, b+80, l2, x, bD+109833)
	a = m.M
	if bE < 0 {
		goto c
	}
	goto y
o:
	if l2 != 3 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto f
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	by = m.G1
	bz = Fn9762(m, l3, ah, b+64, b+80, l2, x, by+109833)
	a = m.M
	if bz < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto y
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto p
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto q
X:
	bI = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bI == 0 {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bJ == 0 {
		goto I
	}
	aq = l + 4
	if aq != 3 {
		k = k + 16
		l = aq
		goto W
	}
	goto f
L:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ae:
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
af:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	n = W
	p = V
	aw = b + 64
	ax = 2
	goto M
m:
	h = 0
	i = 3018
	goto a
N:
	bf = m.G1
	Fn9657(m, bf+109177, 3017, bf+2429)
	a = m.M
	j = 0
	goto g
O:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ag
	}
	bP = m.G22
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aE, bQ)
	a = m.M
	if bR == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aF = Fn9660(m, X)
	a = m.M
	if aF == 0 {
		goto m
	}
	d = aF
	goto s
w:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	h = bc
	i = bd
	goto a
R:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G12
	if bU == bV {
		goto ah
	}
	aW = b + 68
	u = d
	o = 0
	aX = -2147483646
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	f = Fn9643(m, u, aW, aX)
	a = m.M
	if o == 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	if f == 0 {
		goto m
	}
	bY = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[147])))
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if a5 == 0 {
		goto aj
	}
	b0 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, U, a4)
	a = m.M
	g = b0
ak:
	a6 = 3019
	if g == 0 {
		h = f
		i = a6
		goto a
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[148])))
	b4 = m.Env.PyObject_SetItem(m, f, b3, g)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if b4 < 0 {
		goto al
	}
	if 1073741823 < z {
		goto C
	}
	a7 = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a8 <= 1073741823 {
		goto am
	}
	A = f
	B = c
	goto T
ah:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
an:
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aT + 1
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	aW = b + 64
	u = aa
	o = ab
	aX = 3
	goto ai
aj:
	b1 = m.Env.PyObject_GetAttr(m, U, a4)
	a = m.M
	g = b1
	goto ak
al:
	if 1073741823 < z {
		h = f
		i = a6
		goto a
	}
	ba = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	bb = 3019
	if ba != 0 {
		h = f
		i = bb
		goto a
	}
	bc = f
	bd = bb
	be = g
	goto w
am:
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	ac = f
	ad = c
	ae = a9
	goto S
}
func Fn9912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bu, b, y, U, V, bv, bw, bx, by, j, bz, H, l, bA, W, I int32
	var X, J, Y, bB, z, d, e, n, Z, bC, bD, bE, aa, bF, bG, t int32
	var ab, ac, ad, A, ae, af, ag, ah, ai, aj, ak, al, bH, bI, bJ, bK int32
	var am, bL, K, bM, u, an, ao, bN, bO, bP, ap, aq, ar, as, f, at int32
	var bQ, L, bR, v, au, av, bS, bT, bU, aw, g, bV, ax, bW, ay, bX int32
	var bY, q, az, aA, bZ, b0, N, O, aB, aC, aD, aE, w, aF, aG, r int32
	var h, aH, aI, aJ, aK, aL, aM, aN, b1, b2, aO, b3, b4, b5, s, B int32
	var aP, o, aQ, b6, b7, b8, aR, b9, ca, aS, aT, aU, aV, C, aW, aX int32
	var aY, aZ, x, a0, a1, a2, a3, a4, P, cb, p, k, cc, a5, cd, ce int32
	var cf, cg, ch, Q, a6, R, a7, ci, a8, S, a9, cj, ck, T, ba, bb int32
	var D, bc, bd, cl, be, cm, bf, E, bg, bh, bi, bj, cn, bk, co, bl int32
	var cp, cq, bm, F, bn, bo, bp, bq, G, br, bs, i, bt, c int32
	_, _, _, _ = bx, bE, bJ, b8
	bu = m.G0
	b = bu - 64
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	U = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if U != 0 {
		goto E
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 42771
	bv = m.G11
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, V+62705, b)
	a = m.M
	i = 3127
b:
	bt = m.G1
	Fn9657(m, bt+57442, i, bt+2429)
	a = m.M
n:
	c = 0
a:
	m.G0 = b + 64
	return c
E:
	by = m.G5
	if U == by {
		goto F
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(j)+92))
	H = bz
G:
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	if l == 0 {
		goto H
	}
	bA = m.G5
	if l != bA {
		goto I
	}
H:
	W = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if W != 0 {
		H = W
		goto G
	}
	I = 0
	z = I
	d = I
	e = I
J:
	n = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if n != 0 {
		goto K
	}
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z + 42771
	bC = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, Z+62705, b+48)
	a = m.M
L:
	P = *(*int32)(unsafe.Add(a, uint32(j)+88))
	cb = m.G66
	if P == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(P)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cb)))
	if p != k {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = 0
	D = P
N:
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	cl = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < be {
		goto O
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = be + 1
O:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+92))
	E = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = z
	if E == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	if d == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	cn = m.G5
	if e == 0 {
		c = cn
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	co = m.G5
	if 1073741823 < bk {
		c = co
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	cp = m.G5
	if bl != 0 {
		c = cp
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	cq = m.G5
	c = cq
	goto a
F:
	ak = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ak != 0 {
		goto P
	}
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + 19280
	bH = m.G11
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, al+62705, b+16)
	a = m.M
	i = 3132
	goto b
I:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
R:
	bB = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	z = l
	d = J
	e = bB
	goto J
K:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	t = m.Env.PyObject_VectorcallMethod(m, bG, b+52, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if t == 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+92))
	A = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = z
	if A == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		c = t
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		c = t
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = t
	goto a
P:
	bK = m.G5
	if ak == bK {
		goto T
	}
	am = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[142])))
	K = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[143])))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bL, K, bM)
	a = m.M
	if u == 0 {
		goto U
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		f = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
	f = u
p:
	at = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[142])))
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[150])))
	bR = *(*int32)(unsafe.Add(a, uint32(L)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, L, bR)
	a = m.M
	if v == 0 {
		goto V
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		g = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
	g = v
q:
	bV = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[151])))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ay == 0 {
		goto W
	}
	bX = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	q = bX
X:
	if q == 0 {
		x = g
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b0 = m.G12
	if bZ == b0 {
		goto Y
	}
	w = f
	aF = -2147483646
	aG = b + 56
	r = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	h = Fn9643(m, w, aG, aF)
	a = m.M
	if r == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if h != 0 {
		goto aa
	}
	i = 3133
	goto b
T:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		c = aq
		goto a
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	c = as
	goto a
U:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto v
	}
	bN = m.G22
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, ao, bO)
	a = m.M
	if bP != 0 {
		goto ab
	}
	i = 3133
	goto b
v:
	ap = Fn9660(m, K)
	a = m.M
	if ap != 0 {
		f = ap
		goto p
	}
	i = 3133
	goto b
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if x == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	a4 = m.G1
	Fn9657(m, a4+57442, 3133, a4+2429)
	a = m.M
	goto n
x:
	x = 0
	goto r
V:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ac
	}
	bS = m.G22
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, av, bT)
	a = m.M
	if bU == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aw = Fn9660(m, L)
	a = m.M
	if aw == 0 {
		goto x
	}
	g = aw
	goto q
W:
	bY = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	q = bY
	goto X
Y:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aC + 1
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	w = N
	aF = 3
	aG = b + 52
	r = O
	goto Z
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b1 = m.G16
	b2 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[152])))
	if aN == b1 {
		goto af
	}
	b3 = m.G35
	if aN != b3 {
		goto ag
	}
af:
	b4 = Fn9790(m, h, aO)
	a = m.M
	s = b4
ah:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if s == 0 {
		goto ai
	}
	if 1073741823 < B {
		goto z
	}
	aP = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	o = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if o != 0 {
		goto aj
	}
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ + 19280
	b6 = m.G11
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aQ+62705, b+32)
	a = m.M
ak:
	aV = m.G1
	Fn9657(m, aV+57442, 3134, aV+2429)
	a = m.M
	C = 0
al:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		c = C
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aX
	if aX != 0 {
		c = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = C
	goto a
ag:
	b5 = m.Env.PyObject_GetItem(m, h, aO)
	a = m.M
	s = b5
	goto ah
ai:
	if 1073741823 < B {
		goto A
	}
	aY = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aZ = m.G1
	Fn9657(m, aZ+57442, 3133, aZ+2429)
	a = m.M
	goto n
aj:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	aS = m.Env.PyObject_VectorcallMethod(m, ca, b+52, int32(-2147483646), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if aS != 0 {
		C = aS
		goto al
	}
	goto ak
c:
	bm = *(*int32)(unsafe.Add(a, uint32(j)+92))
	F = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = z
	if F == 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	G = 3129
	if e == 0 {
		i = G
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		i = G
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		i = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = G
	goto b
M:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cc)+84))
	if a5&67108864 == 0 {
		goto an
	}
	cd = Fn9856(m, p, k)
	a = m.M
	T = cd
C:
	if T == 0 {
		goto c
	}
D:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+88))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = bb
	if ba == bb {
		goto e
	}
	D = ba
	goto N
an:
	ce = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+84))
	if -1 < cf {
		goto d
	}
	if -1 < a5 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if cg&1073741824 == 0 {
		goto d
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if ch&64 == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if Q == 0 {
		goto ao
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if a6 < 1 {
		goto c
	}
	R = Q + 16
	a7 = a6
ap:
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if ci == k {
		goto D
	}
	a8 = a7 + -1
	if a8 == 0 {
		goto c
	}
	R = R + 4
	a7 = a8
	goto ap
d:
	ck = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	T = ck
	goto C
ao:
	S = p
aq:
	if S == 0 {
		goto ar
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if a9 != k {
		S = a9
		goto aq
	}
	goto D
ar:
	cj = m.G24
	T = base.B2i32(k == cj)
	goto C
}
func Fn10448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, X, a7, x, Y, F, Z, G, aa, a8, a9, H, ab, I, ac int32
	var y, ba, bb, bc, bd, be, ad, J, K, ae, bf, af, ag, L, i, j int32
	var bg, bh, bi, bj, ah, ai, g, k, bk, N, bl, o, aj, ak, bm, bn int32
	var bo, al, h, am, an, ao, ap, aq, ar, as, at, bp, bq, d, au, av int32
	var aw, O, br, bs, c, ax, ay, p, bt, az, bu, bv, bw, P, bx, by int32
	var aA, bz, bA, aB, bB, z, Q, aC, aD, aE, aF, q, bC, aG, R, S int32
	var T, bD, bE, U, aH, bF, V, bG, bH, aI, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, aJ, bQ, bR, aK, bS, bT, bU, bV, bW, bX, aL, bY, bZ, b0 int32
	var b1, b2, b3, aM, W, b4, b5, l, aN, e, aO, aP, aQ, aR, r, n int32
	var s, aS, aT, aU, aV, aW, f, A, aX, aY, B, aZ, a0, t, C, b6 int32
	var b7, b8, D, a1, a2, E, a3, a4, a5, u int32
	var b9 int64
	var ca, cb, v, w float64
	_, _ = bc, b8
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	b9 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto g
	}
	if x == 0 {
		goto p
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27635
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, y+124861, b)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	a5 = m.G1
	Fn10282(m, a5+100685, 201, a5+2765)
	a = m.M
	u = 0
i:
	m.G0 = b + 80
	return u
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27635
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, C+124861, b+32)
	a = m.M
	goto g
D:
	t = i + 2
	goto f
E:
	t = i + 3
	goto f
j:
	ai = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[156])))
	N = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[157])))
	bl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bk, N, bl)
	a = m.M
	if o == 0 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		h = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aj + 1
	h = o
r:
	am = m.Env.PyObject_IsInstance(m, g, h)
	a = m.M
	if am != -1 {
		goto G
	}
	n = 0
	s = h
s:
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto t
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if n == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	aW = m.G1
	Fn10282(m, aW+100685, 202, aW+2765)
	a = m.M
	f = 0
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		u = f
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		u = f
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		u = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = f
	goto i
u:
	ad = (2 - l2) & 3
	if ad == 0 {
		L = l2
		goto H
	}
	J = l2
	K = b + 72 + l2<<2
	ae = ad
I:
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if bf == 0 {
		t = J
		goto f
	}
	af = J + 1
	ag = ae + -1
	if ag != 0 {
		J = af
		K = K + 4
		ae = ag
		goto I
	}
	L = af
H:
	if uint32(l2+1) < 3 {
		goto j
	}
	i = L
	j = b + 72 + L<<2
J:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if bg == 0 {
		t = i
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bh != 0 {
		goto K
	}
	t = i + 1
	goto f
A:
	bd = m.G1
	be = Fn10416(m, l3, Y, b+56, b+72, l2, x, bd+100969)
	a = m.M
	if be < 0 {
		goto g
	}
	goto u
p:
	if l2 != 2 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto j
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	a8 = m.G1
	a9 = Fn10416(m, l3, Y, b+56, b+72, l2, x, a8+100969)
	a = m.M
	if a9 < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto u
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto q
K:
	bi = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bi == 0 {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bj == 0 {
		goto E
	}
	ah = i + 4
	if ah != 2 {
		i = ah
		j = j + 16
		goto J
	}
	goto j
F:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto P
	}
	bm = m.G22
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ak, bn)
	a = m.M
	if bo == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	al = Fn10285(m, N)
	a = m.M
	if al == 0 {
		goto d
	}
	h = al
	goto r
G:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if am != 0 {
		goto Q
	}
	ap = m.G17
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		f = ap
		goto e
	}
	ar = m.G17
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	f = ar
	goto e
Q:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = as + 1
R:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	d = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483647), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if d == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
S:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = m.Env.PyObject_VectorcallMethod(m, bs, b+56, int32(-2147483647), O)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if c == 0 {
		n = O
		s = d
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = m.G10
	if p != bt {
		goto T
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G10
	if az != bu {
		goto U
	}
	ca = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cb = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bv = m.G18
	if base.F64_ne(cb, ca) != 0 {
		goto b
	}
	e = bv
a:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	if r == 1073741823 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		f = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	goto e
m:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		e = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aN + 1
	e = l
	goto a
n:
	b5 = m.G17
	l = b5
	goto m
o:
	b4 = m.G18
	if W == 0 {
		l = b4
		goto m
	}
	goto n
c:
	aM = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aM != 0 {
		e = aM
		goto a
	}
	n = c
	s = d
	goto s
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = b2 - b3
	goto o
W:
	bJ = m.G27
	if p != bJ {
		goto X
	}
	bK = m.G18
	if d == c {
		e = bK
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G27
	if bL != bM {
		goto c
	}
	bN = m.G17
	bO = m.G18
	bP = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bP != 0 {
		goto Y
	}
	aJ = bN
Z:
	e = aJ
	goto a
b:
	bI = m.G17
	e = bI
	goto a
T:
	bz = m.G26
	if p != bz {
		goto W
	}
	bA = m.G18
	if d == c {
		e = bA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G26
	if aB != bB {
		goto aa
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != Q {
		goto ab
	}
	q = int32(uint32(z) >> 3)
ac:
	bC = m.G18
	if q == 0 {
		l = bC
		goto m
	}
	if q == 1 {
		goto V
	}
	aG = q<<2 + 8
	R = d + aG
	S = q
	T = c + aG
ad:
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bD - bE
	if uint32(S) < 2 {
		W = U
		goto o
	}
	aH = -4
	if U == 0 {
		R = R + aH
		S = S + -1
		T = T + aH
		goto ad
	}
	W = U
	goto o
U:
	bw = m.G26
	if az != bw {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(P) {
		goto ae
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = m.G18
	if base.F64_ne(v, base.F64_convert_i32_s(bx*(1-P&3))) != 0 {
		goto b
	}
	e = by
	goto a
ae:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(v)<<1) {
		goto b
	}
	aA = P & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto af
	}
	if 1 < uint32(aA) {
		goto b
	}
	if base.F64_lt(v, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
af:
	if aA == 0 {
		goto b
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aa:
	bF = m.G10
	if aB != bF {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(V) {
		goto ag
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bH = m.G18
	if base.F64_ne(w, base.F64_convert_i32_s(bG*(1-V&3))) != 0 {
		goto b
	}
	e = bH
	goto a
ab:
	aC = 3
	aD = z & aC
	if aD != Q&aC {
		goto n
	}
	aE = 3
	aF = int32(uint32(z) >> (uint(aE) % 32))
	if base.B2i32(aF-int32(uint32(Q)>>(uint(aE)%32)) != 0)&base.B2i32(aD != 1) != 0 {
		goto n
	}
	q = aF
	goto ac
ag:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(w)<<1) {
		goto b
	}
	aI = V & 3
	if base.F64_ge(w, float64(0)) == 0 {
		goto ah
	}
	if 1 < uint32(aI) {
		goto b
	}
	if base.F64_lt(w, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ah:
	if aI == 0 {
		goto b
	}
	if base.F64_gt(w, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
X:
	bQ = m.G31
	if p != bQ {
		goto ai
	}
	bR = m.G18
	if d == c {
		e = bR
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = m.G31
	if aK != bS {
		goto aj
	}
	bT = Fn10449(m, d, c)
	a = m.M
	e = bT
	goto a
Y:
	aJ = bO
	goto Z
ai:
	bW = m.G32
	if p != bW {
		goto c
	}
	bX = m.G18
	if d == c {
		e = bX
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G32
	if aL != bY {
		goto ak
	}
	bZ = Fn10451(m, d, c)
	a = m.M
	e = bZ
	goto a
aj:
	bU = m.G32
	if aK != bU {
		goto c
	}
	bV = Fn10450(m, d, c)
	a = m.M
	e = bV
	goto a
ak:
	b0 = m.G31
	if aL != b0 {
		goto c
	}
	b1 = Fn10452(m, d, c)
	a = m.M
	e = b1
	goto a
}
func Fn11020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, Y, bo, z, Z, J, aa, K, ab, L, bp, bq, N, ac, O int32
	var ad, A, br, bs, bt, P, bu, bv, ae, Q, R, af, bw, ag, ah, S int32
	var l, n, bx, by, bz, bA, ai, bB, o, aj, bC, bD, bE, d, bF, bG int32
	var bH, bI, ak, al, bJ, am, bK, an, T, ao, ap, U, aq, ar, as, at int32
	var bL, j, au, bM, av, bN, p, aw, ax, bO, bP, bQ, bR, bS, ay, V int32
	var bT, bU, t, az, aA, aB, aC, B, W, bV, bW, bX, aD, aE, bY, bZ int32
	var k, aF, aG, aH, aI, b0, b1, g, C, aJ, b2, b3, b4, e, aK, b5 int32
	var b6, b7, f, aL, aM, b8, b9, aN, ca, cb, aO, aP, aQ, aR, aS, u int32
	var aT, aU, aV, aW, aX, cc, cd, v, aY, aZ, D, a0, a1, a2, X, a3 int32
	var a4, q, r, s, a5, a6, h, c, a7, a8, a9, w, ba, bb, bc, bd int32
	var i, E, be, bf, F, bg, bh, x, G, ce, cf, cg, H, bi, bj, I int32
	var bk, bl, bm, y int32
	var ch int64
	_, _, _, _, _ = bt, bE, bN, bS, cg
	bn = m.G0
	b = bn - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	Y = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	ch = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	if l3 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 21704
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27635
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+124861, b+32)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bm = m.G1
	Fn10905(m, bm+21632, 234, bm+2645)
	a = m.M
	y = 0
f:
	m.G0 = b + 128
	return y
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G + 21704
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G + 27635
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, G+124861, b+64)
	a = m.M
	goto d
C:
	x = l + 2
	goto c
D:
	x = l + 3
	goto c
g:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 21619
	bC = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, aj+62705, b)
	a = m.M
F:
	bc = 236
G:
	bd = m.G1
	Fn10905(m, bd+21632, bc, bd+2645)
	a = m.M
	i = 0
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		y = i
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		y = i
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		y = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = i
	goto f
o:
	ae = (2 - l2) & 3
	if ae == 0 {
		S = l2
		goto H
	}
	Q = l2
	R = b + 96 + l2<<2
	af = ae
I:
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	if bw == 0 {
		x = Q
		goto c
	}
	ag = Q + 1
	ah = af + -1
	if ah != 0 {
		Q = ag
		R = R + 4
		af = ah
		goto I
	}
	S = ag
H:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = S
	n = b + 96 + S<<2
J:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if bx == 0 {
		x = l
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if by != 0 {
		goto K
	}
	x = l + 1
	goto c
z:
	P = 0
	bu = m.G1
	bv = Fn10971(m, l3, Z, b+112, P, b+96, l2, z, bu+21704, P)
	a = m.M
	if bv < P {
		goto d
	}
	goto o
m:
	if l2 != 2 {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	goto g
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = 0
	bp = m.G1
	bq = Fn10971(m, l3, Z, b+112, L, b+96, l2, z, bp+21704, L)
	a = m.M
	if bq < L {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	goto n
K:
	bz = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bz == 0 {
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bA == 0 {
		goto D
	}
	ai = l + 4
	if ai != 2 {
		l = ai
		n = n + 16
		goto J
	}
	goto g
E:
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bF = m.G18
	if o == bF {
		goto p
	}
	bG = m.G17
	if o == bG {
		goto p
	}
	bH = m.G5
	if o != bH {
		goto P
	}
p:
	bI = m.G18
	al = base.B2i32(o == bI)
Q:
	bJ = m.G5
	if d == bJ {
		goto R
	}
	if al == 0 {
		goto S
	}
R:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		i = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
	i = d
	goto b
P:
	ak = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if ak < 0 {
		goto F
	}
	al = ak
	goto Q
S:
	bK = m.Env.PyObject_Size(m, d)
	a = m.M
	switch bK + 1 {
	case 0:
		bc = 239
		goto G
	default:
	case 2:
		goto T
	}
	ap = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[161])))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		j = U
		goto q
	}
	ar = aq
	as = U
	at = ap + 1058712
U:
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	bL = *(*int32)(unsafe.Add(a, uint32(at)))
	j = bL
q:
	au = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[162])))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[163])))
	bN = m.Env.PyObject_GetOptionalAttr(m, bM, av, b+112)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p != 0 {
		goto V
	}
	aw = 0
	ax = 240
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO != 0 {
		h = ax
		c = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	bP = m.G1
	bQ = m.G11
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, bP+71504, b+16)
	a = m.M
	h = ax
	c = aw
a:
	a7 = m.G1
	Fn10905(m, a7+21632, h, a7+2645)
	a = m.M
	if j == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	w = 0
	if c == w {
		i = w
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		i = w
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		i = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = w
	goto b
T:
	an = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[164])))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741824 <= ao {
		j = T
		goto q
	}
	ar = ao
	as = T
	at = an + 1058012
	goto U
V:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
W:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bU, b+112, int32(-2147483647), V)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if t != 0 {
		goto X
	}
	q = 240
	r = p
	s = V
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		h = q
		c = s
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		h = q
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = q
	c = s
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	aB = b + 116
	aC = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[166])))
	W = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[167])))
	if W != bV {
		goto Y
	}
	aD = 24
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(B+aD)))
	if aE == 0 {
		goto s
	}
	bY = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, aB, -2147483646, 0)
	a = m.M
	k = bY
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if k == 0 {
		goto h
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[168])))
	g = m.Env.PyUnicode_Join(m, b1, k)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 0 {
		goto ab
	}
	if 1073741823 < C {
		goto v
	}
	aJ = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	b2 = m.G5
	if j != b2 {
		e = j
		goto ac
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[169])))
	e = b4
ac:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
ad:
	b5 = m.G5
	if g != b5 {
		f = g
		goto ae
	}
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[169])))
	f = b7
ae:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
af:
	aM = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = 25
	aQ = 31
	aR = 2
	aS = 7
	u = Fn10985(m, b+112, 4, ca+cb+29, aO<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(aO)>>(uint(aR)%32))&aS|(aN<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(aN)>>(uint(aR)%32))&aS))
	a = m.M
	if u == 0 {
		goto ag
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	v = Fn10902(m, cd, b+108, -2147483647, aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	D = 241
	if v == 0 {
		h = D
		c = g
		goto a
	}
	Fn10986(m, v, 0)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		h = D
		c = g
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		h = D
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = D
	c = g
	goto a
s:
	bZ = m.Env.PyObject_VectorcallDict(m, B, aB, int32(-2147483646), int32(0))
	a = m.M
	k = bZ
	goto aa
Y:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(W)+85)))
	if bW&8 == 0 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(W)+28))
	aD = bX
	goto Z
ag:
	X = 241
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		q = X
		r = e
		s = g
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		q = X
		r = e
		s = g
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = X
	r = e
	s = g
	goto l
h:
	h = 240
	c = 0
	goto a
ab:
	if 1073741823 < C {
		goto h
	}
	a2 = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto h
}
func Fn11362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bK, b, bL, k, ap, e, f, aq, bM, bN, bO, bP, ar, bQ, bR, bS int32
	var as, bT, bU, at, bV, au, av, aw, u, p, ax, bW, bX, Q, R, ay int32
	var az, bY, F, G, H, S, T, I, c, aA, aB, bZ, b0, b1, b2, b3 int32
	var U, V, aC, b4, W, X, aD, aE, b5, aF, b6, Y, b7, Z, aG, b8 int32
	var aa, b9, ca, ab, aH, aI, ac, aJ, cb, aK, aL, x, y, J, aM, aN int32
	var d, cc, cd, aO, z, aP, A, aQ, aR, aS, ad, l, aT, aU, aV, ce int32
	var ae, q, B, aW, cf, aX, aY, cg, ch, ci, K, aZ, a0, cj, ck, cl int32
	var cm, af, a1, a2, cn, co, cp, L, a3, a4, a5, a6, a7, a8, a9, ba int32
	var v, w, N, bb, bc, O, bd, be, r, ag, cq, bf, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, C, n, s, ah, cD, bg, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, D, bh, o, bi, cQ, cR int32
	var bj, cS, cT, bk, bl, bm, bn, bo, t, bp, bq, br, bs, cU, ai, cV int32
	var aj, bt, bu, P, ak, al, am, bv, bw, an, bx, g, h, i, j, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, ao, cW, bI, E, bJ int32
	_, _, _, _ = bO, bS, ci, cm
	bK = m.G0
	b = bK - 96
	m.G0 = b
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bL != 0 {
		bJ = 0
		goto I
	}
	if l2 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = 0
	e = m.Env.PyList_New(m, ap)
	a = m.M
	if e == ap {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if f != 0 {
		goto J
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 117444
	bM = m.G41
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, aq+9038, b)
	a = m.M
t:
	I = 0
	g = I
	h = I
	i = I
	j = I
a:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if h == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if i == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if g == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if j == 0 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
b:
	ao = 0
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cW == ao {
		E = ao
		goto e
	}
	bI = m.G1
	Fn11358(m)
	a = m.M
	Fn11235(m, bI+35888, 94, bI+1772)
	a = m.M
	E = ao
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11249(m, l0)
	a = m.M
	bJ = E
I:
	m.G0 = b + 96
	return bJ
j:
	if aB == 0 {
		goto K
	}
	bZ = m.Env.PyDict_Size(m, c)
	a = m.M
	if aA == bZ {
		goto L
	}
	b0 = m.G1
	b1 = m.G6
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	m.Env.PyErr_SetString(m, b2, b0+48711)
	a = m.M
	aK = 0
	aL = -1
M:
	x = 0
	y = aK
	J = aL
k:
	switch J + 1 {
	case 0:
		g = x
		h = c
		i = y
		j = 0
		goto a
	case 1:
		goto l
	default:
		v = x
		w = y
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	if N == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	if O == 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	r = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cq = m.G27
	if ag != cq {
		goto N
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		n = r
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bf + 1
	cr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	C = cr
o:
	if C != 0 {
		n = C
		goto v
	}
	an = 0
w:
	bx = 0
	g = bx
	h = c
	i = an
	j = bx
	goto a
x:
	c = p
	aA = 0
	aB = 0
	goto j
J:
	bP = m.G5
	if f == bP {
		ar = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar + 20102
		bQ = m.G4
		bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
		bS = m.Env.PyErr_Format(m, bR, ar+125025, b+16)
		a = m.M
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = m.G16
	bU = m.G1
	if as == bT {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[172])))
	bV = m.G35
	if as != bV {
		goto P
	}
O:
	au = m.Env.PyDict_Size(m, f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		H = f
		S = au
		T = 1
		goto y
	}
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = av + aw
	H = f
	S = au
	T = aw
y:
	if H != 0 {
		c = H
		aA = S
		aB = T
		goto j
	}
	goto t
P:
	if at == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	u = 0
	p = m.Env.PyObject_VectorcallMethod(m, at, b+64, int32(-2147483647), u)
	a = m.M
	if p == u {
		g = u
		h = u
		i = u
		j = u
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bW = m.G13
	if ax == bW {
		goto x
	}
	bX = m.G14
	if ax == bX {
		goto x
	}
	Q = m.Env.PyObject_GetIter(m, p)
	a = m.M
	R = 0
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		F = Q
		G = R
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		F = Q
		G = R
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	F = Q
	G = R
p:
	H = F
	S = G
	T = 0
	goto y
Q:
	bY = m.Env.PyObject_GetIter(m, f)
	a = m.M
	F = bY
	G = 0
	goto p
z:
	bw = 0
	g = bw
	h = c
	i = bw
	j = bv
	goto a
q:
	Fn11215(m, l)
	a = m.M
	Fn11215(m, al)
	a = m.M
	Fn11215(m, ak)
	a = m.M
	Fn11215(m, am)
	a = m.M
	bv = 0
	goto z
A:
	ak = B
	al = q
	am = 0
	goto q
f:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+87)))
	if cd&4 == 0 {
		goto R
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aO != 2 {
		goto S
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aP + 1
T:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ + 1
U:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		v = A
		w = z
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS == 0 {
		a8 = A
		a9 = z
		ba = d
		goto B
	}
	v = A
	w = z
	goto c
l:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		E = e
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		E = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	E = e
	goto e
K:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G13
	if aF != b6 {
		goto V
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b7 <= Y {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c+16+Y<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aG < 1073741824 {
		aI = aG
		ac = Z
		goto C
	}
	d = Z
	goto f
L:
	b3 = m.Env.PyDict_Next(m, c, b+84, b+92, b+88)
	a = m.M
	if b3 == 0 {
		U = 0
		x = U
		y = U
		J = U
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		W = V
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aC + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	W = b4
W:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		x = X
		y = W
		J = 1
		goto k
	}
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + aE
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	x = b5
	y = W
	J = aE
	goto k
X:
	aJ = m.Env.PyIter_Next(m, c)
	a = m.M
	if aJ != 0 {
		d = aJ
		goto f
	}
	cb = Fn11363(m)
	a = m.M
	aK = 0
	aL = cb
	goto M
C:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
	d = ac
	goto f
V:
	b8 = m.G14
	if aF != b8 {
		goto X
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b9 <= aa {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa + 1
	ca = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(ca+aa<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741824 <= aH {
		d = ab
		goto f
	}
	aI = aH
	ac = ab
	goto C
B:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	v = a8
	w = a9
	goto c
R:
	l = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if l != 0 {
		goto Y
	}
	aT = 0
	ak = aT
	al = aT
	am = d
	goto q
S:
	ad = 0
	if aO < ad {
		an = ad
		goto w
	}
	Fn11364(m, d)
	a = m.M
	an = ad
	goto w
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	ce = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ce)+112))
	q = m.T0[ae].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if q != 0 {
		goto Z
	}
	aW = 0
aa:
	cf = Fn11363(m)
	a = m.M
	if cf != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = m.G1
	if q != 0 {
		goto ac
	}
	aY = 27635
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + aY
	cg = m.G9
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, aX+53039, b+32)
	a = m.M
ab:
	ak = 0
	al = q
	am = 0
	goto q
ae:
	K = m.T0[ae].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if K == 0 {
		goto af
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aZ {
		goto E
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a0
	if a0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	cj = m.G1
	ck = m.G9
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, cj+124945, b+48)
	a = m.M
	goto A
Z:
	B = m.T0[ae].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if B != 0 {
		goto ae
	}
	aW = 1
	goto aa
ac:
	aY = 125320
	goto ad
af:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(af)+88))
	if a1 == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto d
	}
	cn = m.G25
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = Fn11262(m, a2, co)
	a = m.M
	if cp == 0 {
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(af)+88))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(af)+88)) = a3
	if L == a3 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a4 {
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a5
	if a5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		v = B
		w = q
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		v = B
		w = q
		goto c
	}
	a8 = B
	a9 = q
	ba = l
	goto B
v:
	s = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cD = m.G27
	if ah != cD {
		goto ag
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		o = s
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bg + 1
	cE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	D = cE
r:
	if D != 0 {
		o = D
		goto F
	}
	bh = 0
	g = n
	h = c
	i = bh
	j = bh
	goto a
N:
	cs = m.G26
	if ag == cs {
		ct = m.G26
		cu = *(*int32)(unsafe.Add(a, uint32(ct)+44))
		cv = m.T0[cu].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		C = cv
		goto o
	}
	cw = m.G10
	if ag == cw {
		cx = m.G10
		cy = *(*int32)(unsafe.Add(a, uint32(cx)+44))
		cz = m.T0[cy].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		C = cz
		goto o
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[173])))
	cC = m.Env.PyObject_Format(m, r, cB)
	a = m.M
	C = cC
	goto o
F:
	bi = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bj = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	cS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bl = 25
	bm = 31
	bn = 2
	bo = 7
	t = Fn11352(m, b+64, 4, cS+cT+3, bk<<(uint(bl)%32)>>(uint(bm)%32)+int32(uint32(bk)>>(uint(bn)%32))&bo|(bj<<(uint(bl)%32)>>(uint(bm)%32)+int32(uint32(bj)>>(uint(bn)%32))&bo))
	a = m.M
	if t != 0 {
		goto ah
	}
	g = n
	h = c
	i = o
	j = 0
	goto a
ag:
	cF = m.G26
	if ah == cF {
		cG = m.G26
		cH = *(*int32)(unsafe.Add(a, uint32(cG)+44))
		cI = m.T0[cH].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		D = cI
		goto r
	}
	cJ = m.G10
	if ah == cJ {
		cK = m.G10
		cL = *(*int32)(unsafe.Add(a, uint32(cK)+44))
		cM = m.T0[cL].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		D = cM
		goto r
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[173])))
	cP = m.Env.PyObject_Format(m, s, cO)
	a = m.M
	D = cP
	goto r
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cU <= ai {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai + 1
	cV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cV+ai<<2))) = t
	P = 0
s:
	if P == 0 {
		goto j
	}
	bv = t
	goto z
ai:
	aj = m.Env.PyList_Append(m, e, t)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		P = aj
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	if bu != 0 {
		P = aj
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	P = aj
	goto s
}
