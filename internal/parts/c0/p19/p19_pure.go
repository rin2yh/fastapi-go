//go:build !arm64 && !amd64

package p19

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p18"
	"unsafe"
)

func Fn2383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, b, K, bv, u, ad, L, ae, N, af, O, ag, P, ah, Q, bw int32
	var bx, R, ai, S, aj, T, ak, U, al, v, by, bz, bA, V, bB, bC int32
	var am, an, W, ao, X, bD, ap, aq, Y, j, k, bE, bF, bG, bH, ar int32
	var as, at, bI, bJ, bK, w, bL, Z, bM, q, au, av, bN, bO, bP, aw int32
	var f, bQ, ax, bR, ay, bS, bT, g, x, az, bU, bV, aa, ab, aA, aB int32
	var aC, aD, l, r, aE, aF, aG, c, aH, aI, aJ, aK, bW, aL, bX, aM int32
	var bY, bZ, e, b0, b1, b2, b3, aN, aO, aP, aQ, aR, aS, aT, b4, aU int32
	var b5, aV, b6, b7, i, b8, aW, aX, b9, aY, ca, aZ, cb, cc, d, cd int32
	var ce, a0, y, a1, cf, cg, ch, ci, z, a2, a3, a4, a5, a6, a7, n int32
	var o, a8, a9, p, ba, cj, A, ac, bb, h, B, bc, bd, C, be, bf int32
	var D, bg, bh, E, bi, bj, s, F, ck, cl, cm, G, bk, bl, H, bm int32
	var bn, I, bo, bp, J, bq, br, bs, t int32
	var bt, cn, co int64
	_, _ = bA, cm
	bu = m.G0
	b = bu - 112
	m.G0 = b
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	K = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	cn = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	if l3 == 0 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto s
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 40594
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24710
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, v+98279, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	bs = m.G1
	Fn1958(m, bs+40560, 851, bs+1003)
	a = m.M
	t = 0
e:
	m.G0 = b + 112
	return t
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 40594
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 24710
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, F+98279, b+32)
	a = m.M
	goto c
L:
	s = k + 2
	goto a
M:
	s = k + 3
	goto a
f:
	at = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bL = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[3])))
	Z = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[4])))
	bM = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bL, Z, bM)
	a = m.M
	if q == 0 {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		f = q
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = au + 1
	f = q
w:
	bQ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[5])))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ay == 0 {
		goto O
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	g = bS
P:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto Q
	}
	if 1073741823 < x {
		goto x
	}
	az = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bV = m.G43
	if bU == bV {
		goto R
	}
	l = 0
	r = g
	aE = b + 80 | 4
	aF = -2147483644
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	aG = 0
	c = Fn1968(m, r, aE, aF, aG)
	a = m.M
	if l == aG {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if c == 0 {
		goto o
	}
	bW = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[6])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aM == 0 {
		goto T
	}
	bY = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	e = bY
U:
	if e != 0 {
		goto V
	}
	p = 853
b:
	ba = m.G1
	Fn1958(m, ba+40560, p, ba+1003)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	A = 0
	ac = cj
W:
	if 1073741823 < ac {
		h = A
		goto g
	}
	bb = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		h = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = A
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		t = h
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		t = h
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		t = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = h
	goto e
z:
	am = 0
	an = (am - l2) & 3
	if an == am {
		Y = l2
		goto X
	}
	W = b + 64 + l2<<2
	ao = an
	X = l2
Y:
	bD = *(*int32)(unsafe.Add(a, uint32(W)))
	if bD == 0 {
		s = X
		goto a
	}
	ap = X + 1
	aq = ao + -1
	if aq != 0 {
		W = W + 4
		ao = aq
		X = ap
		goto Y
	}
	Y = ap
X:
	if uint32(l2+-1) < 3 {
		goto f
	}
	j = b + 64 + Y<<2
	k = Y
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if bE == 0 {
		s = k
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bF != 0 {
		goto aa
	}
	s = k + 1
	goto a
I:
	V = 0
	bB = m.G1
	bC = Fn2256(m, l3, ad, b+80, V, b+64, l2, u, bB+40594, V)
	a = m.M
	if bC < V {
		goto c
	}
	goto z
s:
	if l2 != 4 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto f
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = 0
	bw = m.G1
	bx = Fn2256(m, l3, ad, b+80, Q, b+64, l2, u, bw+40594, Q)
	a = m.M
	if bx < Q {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto z
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	goto t
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	goto u
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto v
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bG == 0 {
		goto L
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bH == 0 {
		goto M
	}
	ar = 4
	as = k + ar
	if as != ar {
		j = j + 16
		k = as
		goto Z
	}
	goto f
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		p = o
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = o
	goto b
A:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if aR == 0 {
		goto i
	}
	b4 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[6])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aV == 0 {
		goto aj
	}
	b6 = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	i = b6
ak:
	if i != 0 {
		goto al
	}
	p = 854
	goto b
C:
	h = 0
	goto g
o:
	aQ = m.G1
	Fn1958(m, aQ+40560, 852, aQ+1003)
	a = m.M
	goto C
N:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto am
	}
	bN = m.G11
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, av, bO)
	a = m.M
	if bP == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aw = Fn1978(m, Z)
	a = m.M
	if aw == 0 {
		goto o
	}
	f = aw
	goto w
O:
	bT = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	g = bT
	goto P
Q:
	if 1073741823 < x {
		goto D
	}
	aO = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	aP = m.G1
	Fn1958(m, aP+40560, 852, aP+1003)
	a = m.M
	goto C
R:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
an:
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
ao:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto E
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	l = ab
	r = aa
	aE = b + 80
	aF = 5
	goto S
T:
	bZ = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	e = bZ
	goto U
V:
	b0 = m.G31
	if e == b0 {
		goto F
	}
	b1 = m.G30
	if e == b1 {
		goto F
	}
	b2 = m.G5
	if e != b2 {
		goto ap
	}
F:
	b3 = m.G31
	aR = base.B2i32(e == b3)
	goto A
ap:
	aN = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aN {
		aR = aN
		goto A
	}
	n = e
	o = 853
	goto h
i:
	b9 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[7])))
	ca = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aZ == 0 {
		goto aq
	}
	cb = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, w, aY)
	a = m.M
	d = cb
ar:
	if d != 0 {
		goto as
	}
	p = 855
	goto b
aj:
	b7 = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	i = b7
	goto ak
al:
	b8 = Fn2336(m, i)
	a = m.M
	if !(0 <= b8) {
		n = i
		o = 854
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto i
aq:
	cc = m.Env.PyObject_GetAttr(m, w, aY)
	a = m.M
	d = cc
	goto ar
as:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G20
	if cd != ce {
		goto at
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a0 <= y {
		goto G
	}
	if y <= a0>>1 {
		goto G
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y + 1
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cf+y<<2))) = c
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6 <= 1073741823 {
		goto av
	}
	h = c
	goto g
at:
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	z = m.Env.PyObject_VectorcallMethod(m, ci, b+80, int32(-2147483646), int32(0))
	a = m.M
	if z != 0 {
		goto aw
	}
	n = d
	o = 855
	goto h
G:
	cg = m.Env.PyList_Append(m, d, c)
	a = m.M
	if 0 <= cg {
		goto j
	}
	n = d
	o = 855
	goto h
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto j
av:
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	A = c
	ac = a7
	goto W
}
func Fn3000(m *base.Module, l0 int32) int32 {
	a := m.M
	var m6, k, m7, ed, m8, m9, na, ee, ef, cD, cX, eg, eh, ei, ej, ek int32
	var el, cY, nb, nc, nd, ne, cZ, em, c0, en, nf, eo, c1, ng, ep, nh int32
	var eq, er, es, et, eu, ev, ew, c2, ai, bI, ex, ey, c3, ni, nj, bv int32
	var cE, bg, nk, nl, ez, eA, nm, eB, eC, c4, bJ, nn, no, c5, cF, c6 int32
	var c7, cG, cH, c8, c9, cI, da, np, nq, eD, eE, cJ, nr, cK, eF, eG int32
	var ns, eH, eI, db, cL, eJ, nt, eK, eL, dc, dd, eM, eN, eO, eP, eQ int32
	var de, df, nu, nv, nw, eR, bK, nx, eS, ny, eT, eU, nz, eV, nA, eW int32
	var bL, eX, eY, eZ, e0, nB, nC, dg, nD, nE, nF, e1, e2, e3, e4, e5 int32
	var e6, e7, nG, nH, nI, dh, nJ, e8, nK, nL, nM, di, nN, nO, nP, nQ int32
	var dj, nR, nS, e9, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4 int32
	var n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, bh, dk, og, oh, oi int32
	var oj, bM, ok, ol, bw, fa, om, on, oo, fb, fc, fd, bx, op, oq, by int32
	var fe, or, os, ot, ff, fg, fh, dl, ou, ov, fi, ow, bi, fj, ox, fk int32
	var bz, fl, oy, oz, oA, fm, fn, fo, fp, dm, oB, oC, fq, oD, bj, fr int32
	var oE, fs, bA, ft, oF, oG, oH, fu, fv, fw, fx, dn, do, oI, fy, oJ int32
	var X, fz, bN, oK, fA, oL, oM, oN, ax, oO, oP, oQ, oR, fB, oS, oT int32
	var fC, fD, fE, fF, fG, dp, bO, oU, oV, oW, oX, ay, oY, oZ, o0, o1 int32
	var fH, o2, o3, fI, fJ, fK, fL, fM, o4, o5, fN, o6, bk, o7, fO, fP int32
	var o8, o9, pa, fQ, fR, fS, fT, pb, pc, az, dq, dr, pd, pe, aA, fU int32
	var pf, fV, pg, fW, ph, pi, bl, fX, fY, Y, fZ, f0, f1, f2, f3, u int32
	var f4, f5, f6, bB, ds, z, dt, f7, pj, pk, n, f8, pl, pm, f9, ga int32
	var gb, E, du, bP, pn, po, pp, pq, aB, pr, ps, pt, pu, gc, pv, pw int32
	var gd, ge, gf, dv, bQ, px, py, pz, pA, ao, pB, pC, pD, pE, pF, gg int32
	var pG, pH, gh, gi, gj, dw, bR, pI, pJ, pK, pL, aC, pM, pN, pO, pP int32
	var gk, pQ, pR, gl, gm, gn, gp, bS, pS, pT, pU, pV, aD, pW, pX, pY int32
	var pZ, gq, p0, p1, gr, gs, gt, dx, bT, p2, p3, p4, p5, aE, p6, p7 int32
	var p8, p9, gu, qa, qb, gv, gw, gx, dy, bU, qc, qd, qe, qf, aF, qg int32
	var qh, qi, qj, gy, qk, ql, gz, gA, gB, qm, qn, aG, qo, gC, gD, gE int32
	var gF, qp, qq, qr, gG, gH, gI, gJ, gK, gL, gM, gN, qs, qt, aH, qu int32
	var gO, qv, gP, qw, qx, bm, gQ, gR, Z, gS, gT, gU, gV, cM, v, gW int32
	var gX, gY, dz, A, dA, gZ, qy, qz, o, g0, qA, qB, g1, g2, g3, F int32
	var g4, bV, dB, qC, qD, qE, qF, aI, qG, qH, qI, qJ, g5, qK, qL, g6 int32
	var g7, g8, g9, cN, bW, qM, qN, qO, qP, ap, qQ, qR, qS, qT, qU, ha int32
	var qV, qW, hb, hc, hd, he, cO, bX, qX, qY, qZ, q0, aJ, q1, q2, q3 int32
	var q4, hf, q5, q6, hg, hh, hi, hj, cP, bY, q7, q8, q9, ra, aK, rb int32
	var rc, rd, re, hk, rf, rg, hl, hm, hn, ho, cQ, bZ, rh, ri, rj, rk int32
	var aL, rl, rm, rn, ro, hp, rp, rq, hq, hr, hs, ht, dC, b0, rr, rs int32
	var rt, ru, aM, rv, rw, rx, ry, hu, rz, rA, hv, hw, hx, rB, rC, aN int32
	var rD, hy, hz, hA, rE, rF, rG, hB, hC, hD, hE, hF, hG, hH, hI, rH int32
	var rI, aO, rJ, rK, aP, rL, hJ, rM, hK, rN, rO, bn, hL, hM, aa, hN int32
	var hO, hP, hQ, hR, dD, t, hS, hT, x, dE, hU, rP, rQ, i, rR, rS int32
	var hV, hW, hX, C, b1, hY, rT, rU, rV, rW, aq, rX, rY, dF, hZ, rZ int32
	var r0, r1, h0, r2, r3, h1, h2, h3, b2, h4, r4, r5, r6, r7, ar, r8 int32
	var r9, sa, sb, sc, h5, sd, se, h6, h7, h8, b3, sf, sg, sh, si, aQ int32
	var sj, sk, sl, sm, h9, sn, so, ia, ib, ic, b4, sp, sq, sr, ss, aR int32
	var st, su, sv, sw, id, sx, sy, ie, ig, ih, b5, ii, sz, sA, sB, sC int32
	var as, sD, sE, dG, ij, sF, sG, sH, ik, sI, sJ, il, im, in, b6, io int32
	var sK, sL, sM, sN, aS, sO, sP, sQ, sR, ip, sS, sT, iq, ir, is, b7 int32
	var it, sU, sV, sW, sX, aT, sY, sZ, s0, s1, iu, s2, s3, iv, iw, ix int32
	var s4, s5, aU, s6, iy, iz, iA, iB, s7, s8, s9, iC, iD, iE, iF, iG int32
	var iH, iI, iJ, ta, tb, aV, iK, tc, td, aW, te, iL, tf, iM, tg, th int32
	var bo, iN, iO, iP, ab, iQ, iR, iS, iT, iU, iV, iW, w, iX, iY, B int32
	var dH, iZ, ti, tj, p, i0, tk, tl, i1, i2, dI, dJ, G, dK, b8, tm int32
	var tn, to, tp, at, tq, tr, dL, i3, ts, tt, tu, i4, tv, tw, i5, i6 int32
	var i7, dM, b9, tx, ty, tz, tA, au, tB, tC, tD, tE, tF, i8, tG, tH int32
	var i9, ja, jb, dN, ca, tI, tJ, tK, tL, aX, tM, tN, tO, tP, jc, tQ int32
	var tR, jd, je, jf, jg, cb, tS, tT, tU, tV, aY, tW, tX, tY, tZ, jh int32
	var t0, t1, ji, jj, jk, dO, cc, t2, t3, t4, t5, aZ, t6, t7, t8, t9 int32
	var jl, ua, ub, jm, jn, jo, dP, cd, uc, ud, ue, uf, a0, ug, uh, ui int32
	var uj, jp, uk, ul, jq, jr, js, um, un, a1, uo, jt, ju, jv, jw, up int32
	var uq, ur, jx, jy, jz, jA, jB, jC, jD, jE, us, ut, bC, ac, jF, jG int32
	var jH, S, jI, jJ, jK, bD, dQ, ag, dR, jL, uu, uv, D, jM, uw, ux int32
	var jN, jO, jP, aj, dS, ce, uy, uz, uA, uB, an, uC, uD, uE, dT, jQ int32
	var uF, uG, uH, jR, uI, uJ, jS, jT, jU, dU, cf, uK, uL, uM, uN, av int32
	var uO, uP, uQ, uR, uS, jV, uT, uU, jW, jX, jY, uV, uW, a2, uX, jZ int32
	var j0, j1, j2, uY, uZ, u0, j3, j4, j5, j6, j7, j8, j9, ka, u1, u2 int32
	var a3, u3, kb, u4, kc, u5, u6, bp, kd, ke, ad, kf, kg, kh, cR, ae int32
	var ki, kj, kk, ah, kl, dV, km, kn, u7, y, ko, u8, u9, kp, kq, va int32
	var vb, kr, ks, kt, vc, vd, ku, ve, vf, kv, kw, kx, vg, vh, ky, vi int32
	var vj, kz, kA, kB, vk, vl, kC, vm, vn, kD, kE, kF, vo, vp, kG, vq int32
	var vr, bq, vs, kH, kI, vt, vu, vv, kJ, kK, kL, kM, kN, kO, kP, kQ int32
	var vw, vx, a4, vy, kR, vz, kS, vA, vB, br, kT, kU, kV, af, kW, kX int32
	var kY, dW, j, kZ, k0, l, dX, k1, vC, vD, h, k2, vE, vF, k3, k4 int32
	var dY, k5, q, dZ, cg, vG, vH, vI, vJ, a5, vK, vL, vM, vN, k6, vO int32
	var vP, k7, k8, k9, d0, ch, vQ, vR, vS, vT, aw, vU, vV, vW, vX, vY int32
	var la, vZ, v0, lb, lc, ld, le, ci, v1, v2, v3, v4, a6, v5, v6, v7 int32
	var v8, lf, v9, wa, lg, lh, li, lj, cj, wb, wc, wd, we, a7, wf, wg int32
	var wh, wi, lk, wj, wk, ll, lm, ln, lo, ck, wl, wm, wn, wo, a8, wp int32
	var wq, wr, ws, lp, wt, wu, lq, lr, ls, lt, cl, wv, ww, wx, wy, a9 int32
	var wz, wA, wB, wC, lu, wD, wE, lv, lw, lx, ly, cm, wF, wG, wH, wI int32
	var ba, wJ, wK, wL, wM, lz, wN, wO, lA, lB, lC, lD, cn, wP, wQ, wR int32
	var wS, bb, wT, wU, wV, wW, lE, wX, wY, lF, lG, lH, d1, co, wZ, w0 int32
	var w1, w2, bc, w3, w4, w5, w6, lI, w7, w8, lJ, lK, lL, lM, cp, w9 int32
	var xa, xb, xc, bd, xd, xe, xf, xg, lN, xh, xi, lO, lP, lQ, lR, cq int32
	var xj, xk, xl, xm, be, xn, xo, xp, xq, lS, xr, xs, lT, lU, lV, d2 int32
	var cr, xt, xu, xv, xw, bE, xx, lW, xy, xz, bs, lX, lY, xA, xB, xC int32
	var lZ, xD, xE, l1, l2, l3, d3, cs, xF, xG, xH, xI, bF, xJ, l4, xK int32
	var xL, bt, l5, l6, xM, xN, xO, l7, xP, xQ, l8, l9, ma, d4, ct, xR int32
	var xS, xT, xU, bG, xV, mb, xW, xX, bu, mc, md, xY, xZ, x0, me, x1 int32
	var x2, mf, mg, mh, x3, x4, bf, x5, mi, mj, mk, ml, x6, x7, x8, mm int32
	var mn, mo, mp, mq, mr, ms, mt, bH, mu, x9, ya, yb, mv, mw, mx, my int32
	var mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, cS, cT, d5, d6, d7 int32
	var d8, mK, H, I, J, K, L, c, b, d, e, f, g, mL, mM, N int32
	var O, P, Q, R, mN, mO, cu, cv, cw, cx, T, U, V, W, mP, mQ int32
	var cy, cz, cA, ak, al, am, mR, mS, cB, cC, cU, cV, mT, mU, mV, yc int32
	var yd, ye, d9, ea, mW, mX, mY, mZ, m0, r, s, yf, m1, yg, yh, eb int32
	var m2, cW, yi, m3, m4, yj, yk, yl, ym, yn, yo, m5, ec int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nf, oO, oY, o7, pr, pB, pC, pM, pW, p6, qg, qo, qG, qQ, qR, q1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rb, rl, rv, rD, rX, r8, r9, sj, st, sD, sO, sY, s6, tq, tB, tC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tM, tW, t6, ug, uo, uC, uD, uO, uP, uX, vs, vK, vU, vV, v5, wf
	_, _, _, _, _, _, _, _, _, _, _ = wp, wz, wJ, wT, w3, xd, xn, xx, xJ, xV, x5
	m6 = m.G0
	k = m6 - 256
	m.G0 = k
	m7 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[9])))
	if ed == 0 {
		goto bC
	}
	if ed != l0 {
		goto bD
	}
	ec = 0
n:
	m.G0 = k + 256
	return ec
bC:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ee {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ee + 1
bE:
	ef = m.G1
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[9]))) = l0
	cD = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[10]))) = cD
	cX = 0
	if cD != 0 {
		goto bF
	}
	r = cX
	s = 1
b:
	yf = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[9])))
	if m1 == 0 {
		goto bG
	}
	yg = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[10])))
	if r^1|base.B2i32(yh == 0) != 0 {
		cW = m1
		goto bH
	}
	eb = m.G1
	Fn3033(m, eb+21708, s, eb+1449)
	a = m.M
	m2 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[9])))
	if m2 == 0 {
		goto g
	}
	cW = m2
bH:
	yi = m.G1
	*(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[9]))) = 0
	m3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < m3 {
		goto g
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = m4
	if m4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
g:
	yn = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[9])))
	if yo != 0 {
		goto bI
	}
	m5 = -1
bJ:
	ec = m5
	goto n
bD:
	m8 = m.G1
	m9 = m.G6
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	m.Env.PyErr_SetString(m, na, m8+95276)
	a = m.M
	ec = -1
	goto n
bF:
	eg = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < eg {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = eg + 1
bK:
	eh = m.G1
	ei = m.Env.PyImport_AddModuleRef(m, eh+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[11]))) = ei
	if ei == 0 {
		r = cX
		s = 1
		goto b
	}
	ej = m.G1
	ek = m.Env.PyImport_AddModuleRef(m, ej+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[12]))) = ek
	if ek == 0 {
		r = cX
		s = 1
		goto b
	}
	el = 0
	cY = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[9])))
	nc = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[11])))
	nd = m.Env.PyObject_SetAttrString(m, nb, cY+83040, nc)
	a = m.M
	if !(el <= nd) {
		r = el
		s = 1
		goto b
	}
	ne = m.G7
	cZ = *(*int32)(unsafe.Add(a, uint32(ne)))
	if cZ&-65536 == 51314688 {
		goto bL
	}
	em = 16
	*(*int32)(unsafe.Add(a, uint32(k+32))) = int32(uint32(cZ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+36))) = int32(uint32(cZ)>>(uint(em)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 64424509443
	c0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = c0 + 21713
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = c0 + 50801
	en = k + 48
	nf = m.Env.PyOS_snprintf(m, en, int32(200), c0+74492, k+em)
	a = m.M
	eo = 1
	c1 = 0
	ng = m.Env.PyErr_WarnEx(m, c1, en, eo)
	a = m.M
	if ng < c1 {
		r = c1
		s = eo
		goto b
	}
bL:
	ep = 0
	nh = m.G1
	eq = m.Env.PyTuple_New(m, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[13]))) = eq
	if eq == 0 {
		r = ep
		s = 1
		goto b
	}
	er = 0
	es = m.G1
	et = m.Env.PyBytes_FromStringAndSize(m, es+98896, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[14]))) = et
	if et == 0 {
		r = er
		s = 1
		goto b
	}
	eu = 0
	ev = m.G1
	ew = m.Env.PyUnicode_FromStringAndSize(m, ev+98896, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[15]))) = ew
	if ew == 0 {
		r = eu
		s = 1
		goto b
	}
	c2 = 0
	ai = m.Env.PyBytes_FromStringAndSize(m, c2, int32(6248))
	a = m.M
	if ai == c2 {
		r = c2
		s = 1
		goto b
	}
	bI = ai + 16
	ex = 0
	ey = ex
	c3 = ex
bM:
	ni = m.G1
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(ni+303152+c3))))
	bv = ey
	cE = nj | 65280
	bg = c3 + 1
bN:
	if cE&1 == 0 {
		goto bO
	}
	nk = m.G1
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(nk+303152+bg))))
	*(*uint8)(unsafe.Add(a, uint32(bI+bv))) = uint8(nl)
	ez = 1
	cG = bv + ez
	cH = bg + ez
bP:
	if 6248 <= uint32(cG) {
		goto bQ
	}
	if cE&512 == 0 {
		ey = cG
		c3 = cH
		goto bM
	}
	bv = cG
	cE = int32(uint32(cE) >> 1)
	bg = cH
	goto bN
bQ:
	if cH != 3557 {
		goto bR
	}
	c8 = 0
	c9 = c8
	cI = c8
	da = c8
bS:
	np = m.G1
	nq = int32(*(*uint16)(unsafe.Add(a, uint32(np+302240+cI))))
	eD = nq & 2047
	eE = 0
	cJ = m.Env.PyUnicode_DecodeUTF8(m, bI+c9, eD, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = cJ
	if cJ == eE {
		cK = cJ
		goto o
	}
	if uint32(da) < 29 {
		cK = cJ
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, k+48)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(k)+48))
	cK = nr
o:
	if cK != 0 {
		goto bT
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eF {
		goto p
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eG
	if eG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	m0 = 1
bU:
	r = 0
	s = m0
	goto b
bO:
	eA = bg + 2
	nm = m.G1
	eB = nm + 303152 + bg
	eC = int32(*(*int8)(unsafe.Add(a, uint32(eB))))
	c4 = eC & 255
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(eB+1))))
	if eC <= -1 {
		goto bV
	}
	c5 = eA
	cF = bJ
	c6 = c4
q:
	c7 = cF + 3
	if c7 == 0 {
		goto bW
	}
	base.MemoryCopy(m, bI+bv, bI+(bv-(c6+cF))+-3, c7)
bW:
	cG = c7 + bv
	cH = c5
	goto bP
bV:
	if !(base.I32_extend8_s(bJ) < 0) {
		c5 = eA
		cF = bJ & 31
		c6 = bJ<<2&384 + c4
		goto q
	}
	nn = m.G1
	no = int32(*(*uint8)(unsafe.Add(a, uint32(nn+303152+bg+2))))
	c5 = bg + 3
	cF = no
	c6 = bJ<<7&16256 + c4
	goto q
r:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	r = mY
	s = mZ
	goto b
bR:
	yc = m.G1
	yd = m.G6
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	m.Env.PyErr_SetString(m, ye, yc+73750)
	a = m.M
	d9 = 1
	ea = 0
	mW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < mW {
		r = ea
		s = d9
		goto b
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = mX
	if mX != 0 {
		r = ea
		s = d9
		goto b
	}
	mY = ea
	mZ = d9
	goto r
bX:
	db = eH
	cL = -128
bY:
	eJ = m.G1
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(eJ+303024+cL+128))))
	eK = nt & 127
	eL = m.Env.PyBytes_FromStringAndSize(m, bI+db, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ+797476+cL+1328))) = eL
	if eL != 0 {
		goto bZ
	}
	dc = 1
	dd = 0
	eM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eM {
		r = dd
		s = dc
		goto b
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eN
	if eN == 0 {
		mY = dd
		mZ = dc
		goto r
	}
	r = dd
	s = dc
	goto b
bT:
	ns = m.G1
	*(*int32)(unsafe.Add(a, uint32(ns+797476+cI+428))) = cK
	eH = c9 + eD
	eI = da + 1
	if eI != 193 {
		c9 = eH
		cI = cI + 4
		da = eI
		goto bS
	}
	goto bX
b0:
	eP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eP {
		goto s
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eQ
	if eQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	de = 428
b1:
	df = 1
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu+797476+de)))
	nw = m.Env.PyObject_Hash(m, nv)
	a = m.M
	if nw == -1 {
		m0 = df
		goto bU
	}
	eR = de + 4
	if eR != 1328 {
		de = eR
		goto b1
	}
	bK = 0
	nx = m.G1
	eS = m.Env.PyLong_FromLong(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[16]))) = eS
	if eS == bK {
		r = bK
		s = df
		goto b
	}
	ny = m.G1
	eT = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[17]))) = eT
	if eT == 0 {
		r = bK
		s = df
		goto b
	}
	eU = 1
	nz = m.G1
	eV = m.Env.PyLong_FromLong(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[18]))) = eV
	if eV == 0 {
		r = bK
		s = eU
		goto b
	}
	nA = m.G8
	*(*int32)(unsafe.Add(a, uint32(k))) = nA
	eW = 1
	bL = m.Env.PyTuple_Pack(m, eW, k)
	a = m.M
	if bL == 0 {
		goto b2
	}
	eX = m.G1
	eY = Fn3001(m, 0, eX+659840, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[19]))) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eZ {
		dg = eY
		goto b3
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = e0
	if e0 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
b4:
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[19])))
	dg = nC
b3:
	if dg != 0 {
		e1 = dg
		goto t
	}
b2:
	nD = m.Env.PyErr_Occurred(m)
	a = m.M
	if nD == 0 {
		goto b5
	}
	r = eW
	s = 1
	goto b
bZ:
	eO = cL + 4
	if eO != 0 {
		db = db + eK
		cL = eO
		goto bY
	}
	goto b0
t:
	e2 = m.G1
	e3 = 0
	e4 = Fn3001(m, e1, e2+659928, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[20]))) = e4
	if e4 == e3 {
		goto b6
	}
	e5 = m.G1
	e6 = 0
	e7 = Fn3001(m, e6, e5+659948, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[21]))) = e7
	if e7 != 0 {
		goto b7
	}
b6:
	nG = m.Env.PyErr_Occurred(m)
	a = m.M
	if nG != 0 {
		goto c
	}
b7:
	nH = m.Env.PyErr_Occurred(m)
	a = m.M
	if nH != 0 {
		goto c
	}
	nI = m.Env.PyErr_Occurred(m)
	a = m.M
	if nI != 0 {
		goto c
	}
	dh = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[19])))
	e8 = Fn3001(m, nJ, dh+660512, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[22]))) = e8
	if e8 != 0 {
		goto b8
	}
	nK = m.Env.PyErr_Occurred(m)
	a = m.M
	if nK != 0 {
		goto c
	}
b8:
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[23])))
	if nM == 0 {
		goto b9
	}
	di = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[9])))
	nO = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[24])))
	nP = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[25])))
	nQ = m.Env.PyObject_SetAttr(m, nN, nO, nP)
	a = m.M
	if nQ < 0 {
		goto c
	}
b9:
	dj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dj == 0 {
		goto c
	}
	nR = m.G1
	nS = m.Env.PyDict_GetItemString(m, dj, nR+21713)
	a = m.M
	if nS != 0 {
		goto ca
	}
	e9 = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[9])))
	nU = m.Env.PyDict_SetItemString(m, dj, e9+21713, nT)
	a = m.M
	if nU < 0 {
		goto c
	}
ca:
	nV = Fn3002(m)
	a = m.M
	if nV < 0 {
		goto c
	}
	nW = Fn3003(m)
	a = m.M
	if nW < 0 {
		goto c
	}
	nX = Fn3004(m)
	a = m.M
	if nX < 0 {
		goto c
	}
	nY = Fn3005(m)
	a = m.M
	if nY < 0 {
		goto c
	}
	nZ = Fn3006(m)
	a = m.M
	if nZ < 0 {
		goto c
	}
	n0 = Fn3007(m)
	a = m.M
	if n0 < 0 {
		goto c
	}
	n1 = Fn3008(m)
	a = m.M
	if n1 < 0 {
		goto c
	}
	n2 = Fn3009(m)
	a = m.M
	if n2 < 0 {
		goto c
	}
	n3 = Fn3010(m)
	a = m.M
	if n3 < 0 {
		goto c
	}
	n4 = Fn3011(m)
	a = m.M
	if n4 < 0 {
		goto c
	}
	n5 = Fn3012(m)
	a = m.M
	if n5 < 0 {
		goto c
	}
	n6 = Fn3013(m)
	a = m.M
	if n6 < 0 {
		goto c
	}
	n7 = Fn3014(m)
	a = m.M
	if n7 < 0 {
		goto c
	}
	n8 = Fn3015(m)
	a = m.M
	if n8 < 0 {
		goto c
	}
	n9 = Fn3016(m)
	a = m.M
	if n9 < 0 {
		goto c
	}
	oa = Fn3017(m)
	a = m.M
	if oa < 0 {
		goto c
	}
	ob = Fn3018(m)
	a = m.M
	if ob < 0 {
		goto c
	}
	oc = Fn3019(m)
	a = m.M
	if oc < 0 {
		goto c
	}
	od = Fn3020(m)
	a = m.M
	if od < 0 {
		goto c
	}
	oe = Fn3021(m)
	a = m.M
	if oe < 0 {
		goto c
	}
	of = Fn3022(m)
	a = m.M
	if of < 0 {
		goto c
	}
	bh = 1
	dk = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[10])))
	oh = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[26])))
	oi = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[27])))
	oj = m.Env.PyDict_SetItem(m, og, oh, oi)
	a = m.M
	if 0 <= oj {
		goto cb
	}
	r = bh
	s = 3
	goto b
b5:
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[19])))
	e1 = nF
	goto t
c:
	mV = 1
	r = mV
	s = mV
	goto b
cb:
	bM = 0
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[28])))
	bw = Fn3023(m, ol, bM, bM, bM, bM)
	a = m.M
	if bw == 0 {
		r = bh
		s = 6
		goto b
	}
	fa = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[10])))
	on = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[28])))
	oo = m.Env.PyDict_SetItem(m, om, on, bw)
	a = m.M
	if 0 <= oo {
		goto cc
	}
	fb = 0
	H = 6
	I = bw
	J = bM
	K = fb
	L = fb
d:
	c = H
	b = I
	d = J
	e = K
	f = L
	g = 0
a:
	mL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mL {
		goto u
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = mM
	if mM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	if d == 0 {
		cu = c
		cv = e
		cw = f
		cx = g
		goto j
	}
	N = c
	O = d
	P = e
	Q = f
	R = g
e:
	mN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mN {
		cu = N
		cv = P
		cw = Q
		cx = R
		goto j
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mO
	if mO != 0 {
		cu = N
		cv = P
		cw = Q
		cx = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	cu = N
	cv = P
	cw = Q
	cx = R
j:
	if cv == 0 {
		cy = cu
		cz = cw
		cA = cx
		goto k
	}
	T = cu
	U = cv
	V = cw
	W = cx
f:
	mP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mP {
		cy = T
		cz = V
		cA = W
		goto k
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = mQ
	if mQ != 0 {
		cy = T
		cz = V
		cA = W
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	cy = T
	cz = V
	cA = W
k:
	if cz == 0 {
		cB = cy
		cC = cA
		goto l
	}
	ak = cy
	al = cz
	am = cA
h:
	mR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < mR {
		cB = ak
		cC = am
		goto l
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = mS
	if mS != 0 {
		cB = ak
		cC = am
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	cB = ak
	cC = am
l:
	if cC == 0 {
		r = bh
		s = cB
		goto b
	}
	cU = cB
	cV = cC
cd:
	mT = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < mT {
		r = bh
		s = cU
		goto b
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = mU
	if mU != 0 {
		r = bh
		s = cU
		goto b
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	r = bh
	s = cU
	goto b
cc:
	fc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fc {
		goto v
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fd
	if fd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
v:
	bx = 0
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[29])))
	by = Fn3023(m, oq, bx, bx, bx, bx)
	a = m.M
	if by == 0 {
		r = bh
		s = 7
		goto b
	}
	fe = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[10])))
	os = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[29])))
	ot = m.Env.PyDict_SetItem(m, or, os, by)
	a = m.M
	if !(0 <= ot) {
		ff = 0
		H = 7
		I = by
		J = bx
		K = ff
		L = ff
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fg {
		goto w
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fh
	if fh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
w:
	dl = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[31])))
	fi = 1
	ow = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[32])))
	bi = Fn3023(m, ov, k+48, fi, ow, fi)
	a = m.M
	if bi == 0 {
		r = 1
		s = 9
		goto b
	}
	fj = 9
	ox = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[30])))
	bz = Fn3024(m, bi, fk)
	a = m.M
	if bz == 0 {
		d6 = fj
		d7 = bi
		d8 = bx
		goto m
	}
	fl = 0
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[10])))
	oA = m.Env.PyDict_SetItem(m, oz, fk, bz)
	a = m.M
	if fl <= oA {
		goto ce
	}
	H = fj
	I = bi
	J = bz
	K = fl
	L = 0
	goto d
m:
	mK = 0
	H = d6
	I = d7
	J = d8
	K = mK
	L = mK
	goto d
ce:
	fm = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fm {
		goto x
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fn
	if fn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
x:
	fo = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fo {
		goto y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fp
	if fp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
y:
	dm = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = oB
	oC = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[31])))
	fq = 1
	oD = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[32])))
	bj = Fn3023(m, oC, k+48, fq, oD, fq)
	a = m.M
	if bj == 0 {
		r = 1
		s = 10
		goto b
	}
	fr = 10
	oE = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[33])))
	bA = Fn3024(m, bj, fs)
	a = m.M
	if bA == 0 {
		cS = fr
		cT = bj
		goto i
	}
	ft = 0
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[10])))
	oH = m.Env.PyDict_SetItem(m, oG, fs, bA)
	a = m.M
	if oH < ft {
		mG = fr
		mH = bj
		mI = bA
		mJ = ft
		goto z
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fu {
		goto A
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fv
	if fv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
A:
	fw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fw {
		goto B
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fx
	if fx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
B:
	dn = 0
	do = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[13])))
	fy = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[34])))
	oJ = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[35])))
	X = Fn3025(m, dn, oI, fy, fy, oJ, dn)
	a = m.M
	if X != 0 {
		goto cf
	}
	r = 1
	s = 12
	goto b
i:
	d5 = 0
	H = cS
	I = cT
	J = d5
	K = d5
	L = d5
	goto d
z:
	H = mG
	I = mH
	J = mI
	K = mJ
	L = 0
	goto d
cf:
	fz = 13
	bN = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[36])))
	fA = 0
	oL = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[35])))
	oM = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[10])))
	oN = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[37])))
	ax = Fn3026(m, bN+659152, 8, oK, fA, oL, oM, oN)
	a = m.M
	if ax == fA {
		d6 = fz
		d7 = X
		d8 = dn
		goto m
	}
	oO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	oQ = m.G9
	oR = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[38])))
	if oP != oQ {
		goto cg
	}
	oS = m.Env.PyDict_SetItem(m, X, fB, ax)
	a = m.M
	fC = oS
ch:
	fD = 0
	if fD <= fC {
		goto ci
	}
	H = fz
	I = X
	J = ax
	K = fD
	L = 0
	goto d
cg:
	oT = m.Env.PyObject_SetItem(m, X, fB, ax)
	a = m.M
	fC = oT
	goto ch
ci:
	fE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fE {
		goto C
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fF
	if fF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
C:
	fG = 19
	dp = 0
	bO = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[39])))
	oV = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[35])))
	oW = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[10])))
	oX = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[40])))
	ay = Fn3026(m, bO+659168, 8, oU, dp, oV, oW, oX)
	a = m.M
	if ay == dp {
		d6 = fG
		d7 = X
		d8 = dp
		goto m
	}
	oY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	oZ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	o0 = m.G9
	o1 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[41])))
	if oZ != o0 {
		goto cj
	}
	o2 = m.Env.PyDict_SetItem(m, X, fH, ay)
	a = m.M
	fI = o2
ck:
	fJ = 0
	if fJ <= fI {
		goto cl
	}
	H = fG
	I = X
	J = ay
	K = fJ
	L = 0
	goto d
cj:
	o3 = m.Env.PyObject_SetItem(m, X, fH, ay)
	a = m.M
	fI = o3
	goto ck
cl:
	fK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fK {
		goto D
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fL
	if fL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	fM = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[13])))
	o5 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[34])))
	fN = 12
	o6 = m.G8
	bk = Fn3027(m, o6, o5, o4, X)
	a = m.M
	if bk == 0 {
		cS = fN
		cT = X
		goto i
	}
	o7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	fO = 0
	fP = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[10])))
	o9 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[34])))
	pa = m.Env.PyDict_SetItem(m, o8, o9, bk)
	a = m.M
	if pa < fO {
		mG = fN
		mH = X
		mI = bk
		mJ = fO
		goto z
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fQ {
		goto E
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fR
	if fR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
E:
	fS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fS {
		goto F
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fT
	if fT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[34])))
	az = Fn3028(m, pc)
	a = m.M
	if az == 0 {
		r = 1
		s = 23
		goto b
	}
	dq = 23
	dr = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[33])))
	aA = Fn3028(m, pe)
	a = m.M
	if aA == 0 {
		fU = 0
		H = dq
		I = az
		J = fU
		K = fU
		L = dr
		goto d
	}
	pf = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[42])))
	pg = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(pg)+72))
	if fW == 0 {
		goto cm
	}
	ph = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, aA, fV)
	a = m.M
	bl = ph
cn:
	if bl == 0 {
		mC = dq
		mD = az
		mE = aA
		mF = dr
		goto G
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fX {
		goto H
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fY
	if fY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = bl
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = az
	Y = m.Env.PyTuple_FromArray(m, k+48, int32(2))
	a = m.M
	if Y != 0 {
		goto co
	}
	H = dq
	I = az
	J = 0
	K = bl
	L = dr
	goto d
cm:
	pi = m.Env.PyObject_GetAttr(m, aA, fV)
	a = m.M
	bl = pi
	goto cn
G:
	H = mC
	I = mD
	J = mE
	K = 0
	L = mF
	goto d
co:
	fZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fZ {
		goto I
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = f0
	if f0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
I:
	f1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f1 {
		goto J
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f2
	if f2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
J:
	f3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f3 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = f3 + 1
cp:
	u = Fn3029(m, Y)
	a = m.M
	if u == 0 {
		f4 = 0
		N = 23
		O = Y
		P = Y
		Q = f4
		R = f4
		goto e
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f5 {
		goto K
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f6
	if f6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	bB = 23
	ds = 0
	z = Fn3030(m, u)
	a = m.M
	if z == ds {
		mx = bB
		my = u
		mz = Y
		mA = ds
		goto L
	}
	dt = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[43])))
	pj = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[35])))
	pk = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[44])))
	n = Fn3025(m, z, u, f7, f7, pj, pk)
	a = m.M
	if n != 0 {
		goto cq
	}
	c = bB
	b = u
	d = Y
	e = z
	f = 0
	g = ds
	goto a
L:
	mB = 0
	c = mx
	b = my
	d = mz
	e = mB
	f = mB
	g = mA
	goto a
cq:
	if u == Y {
		goto cr
	}
	f8 = 0
	pl = m.G1
	pm = m.Env.PyDict_SetItemString(m, n, pl+83216, Y)
	a = m.M
	if pm < f8 {
		c = bB
		b = u
		d = Y
		e = z
		f = n
		g = f8
		goto a
	}
cr:
	f9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f9 {
		goto M
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ga
	if ga != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	gb = 0
	E = m.Env.PyList_New(m, gb)
	a = m.M
	if E == 0 {
		c = bB
		b = u
		d = 0
		e = z
		f = n
		g = gb
		goto a
	}
	du = 0
	bP = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[45])))
	po = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[35])))
	pp = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[10])))
	pq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[46])))
	aB = Fn3026(m, bP+659184, du, pn, du, po, pp, pq)
	a = m.M
	if aB == 0 {
		c = 75
		b = u
		d = E
		e = z
		f = n
		g = du
		goto a
	}
	pr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	ps = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pt = m.G9
	pu = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[47])))
	if ps != pt {
		goto cs
	}
	pv = m.Env.PyDict_SetItem(m, n, gc, aB)
	a = m.M
	gd = pv
ct:
	if 0 <= gd {
		goto cu
	}
	c = 75
	b = u
	d = E
	e = z
	f = n
	g = aB
	goto a
cs:
	pw = m.Env.PyObject_SetItem(m, n, gc, aB)
	a = m.M
	gd = pw
	goto ct
cu:
	ge = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ge {
		goto N
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gf
	if gf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
N:
	dv = 0
	bQ = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[48])))
	py = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[35])))
	pz = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[10])))
	pA = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[49])))
	ao = Fn3026(m, bQ+659200, dv, px, dv, py, pz, pA)
	a = m.M
	if ao == 0 {
		c = 79
		b = u
		d = E
		e = z
		f = n
		g = dv
		goto a
	}
	pB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	pC = m.Env.PyList_Append(m, E, ao)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pE = m.G9
	pF = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[50])))
	if pD != pE {
		goto cv
	}
	pG = m.Env.PyDict_SetItem(m, n, gg, ao)
	a = m.M
	gh = pG
cw:
	if 0 <= gh {
		goto cx
	}
	c = 79
	b = u
	d = E
	e = z
	f = n
	g = ao
	goto a
cv:
	pH = m.Env.PyObject_SetItem(m, n, gg, ao)
	a = m.M
	gh = pH
	goto cw
cx:
	gi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gi {
		goto O
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gj
	if gj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
O:
	dw = 0
	bR = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[51])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[35])))
	pK = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[10])))
	pL = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[52])))
	aC = Fn3026(m, bR+659216, dw, pI, dw, pJ, pK, pL)
	a = m.M
	if aC == 0 {
		c = 86
		b = u
		d = E
		e = z
		f = n
		g = dw
		goto a
	}
	pM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pO = m.G9
	pP = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[53])))
	if pN != pO {
		goto cy
	}
	pQ = m.Env.PyDict_SetItem(m, n, gk, aC)
	a = m.M
	gl = pQ
cz:
	if 0 <= gl {
		goto cA
	}
	c = 86
	b = u
	d = E
	e = z
	f = n
	g = aC
	goto a
cy:
	pR = m.Env.PyObject_SetItem(m, n, gk, aC)
	a = m.M
	gl = pR
	goto cz
cA:
	gm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gm {
		goto P
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gn
	if gn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
P:
	gp = 0
	bS = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[54])))
	pT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[35])))
	pU = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[10])))
	pV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[55])))
	aD = Fn3026(m, bS+659232, 8, pS, gp, pT, pU, pV)
	a = m.M
	if aD == 0 {
		c = 90
		b = u
		d = E
		e = z
		f = n
		g = gp
		goto a
	}
	pW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	pX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pY = m.G9
	pZ = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[56])))
	if pX != pY {
		goto cB
	}
	p0 = m.Env.PyDict_SetItem(m, n, gq, aD)
	a = m.M
	gr = p0
cC:
	if 0 <= gr {
		goto cD
	}
	c = 90
	b = u
	d = E
	e = z
	f = n
	g = aD
	goto a
cB:
	p1 = m.Env.PyObject_SetItem(m, n, gq, aD)
	a = m.M
	gr = p1
	goto cC
cD:
	gs = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gs {
		goto Q
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gt
	if gt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	dx = 0
	bT = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[57])))
	p3 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[35])))
	p4 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[10])))
	p5 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[58])))
	aE = Fn3026(m, bT+659248, dx, p2, dx, p3, p4, p5)
	a = m.M
	if aE == 0 {
		c = 127
		b = u
		d = E
		e = z
		f = n
		g = dx
		goto a
	}
	p6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	p7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p8 = m.G9
	p9 = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[59])))
	if p7 != p8 {
		goto cE
	}
	qa = m.Env.PyDict_SetItem(m, n, gu, aE)
	a = m.M
	gv = qa
cF:
	if 0 <= gv {
		goto cG
	}
	c = 127
	b = u
	d = E
	e = z
	f = n
	g = aE
	goto a
cE:
	qb = m.Env.PyObject_SetItem(m, n, gu, aE)
	a = m.M
	gv = qb
	goto cF
cG:
	gw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gw {
		goto R
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gx
	if gx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
R:
	dy = 0
	bU = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[60])))
	qd = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[35])))
	qe = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[10])))
	qf = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[61])))
	aF = Fn3026(m, bU+659264, dy, qc, dy, qd, qe, qf)
	a = m.M
	if aF == 0 {
		c = 144
		b = u
		d = E
		e = z
		f = n
		g = dy
		goto a
	}
	qg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	qh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qi = m.G9
	qj = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[62])))
	if qh != qi {
		goto cH
	}
	qk = m.Env.PyDict_SetItem(m, n, gy, aF)
	a = m.M
	gz = qk
cI:
	if 0 <= gz {
		goto cJ
	}
	c = 144
	b = u
	d = E
	e = z
	f = n
	g = aF
	goto a
cH:
	ql = m.Env.PyObject_SetItem(m, n, gy, aF)
	a = m.M
	gz = ql
	goto cI
cJ:
	gA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gA {
		goto S
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gB
	if gB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
S:
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[43])))
	aG = Fn3027(m, z, qn, u, n)
	a = m.M
	if aG == 0 {
		H = bB
		I = u
		J = E
		K = z
		L = n
		goto d
	}
	qo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	Fn3031(m, E, aG)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gC {
		goto T
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gD
	if gD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	gE = 0
	gF = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[10])))
	qq = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[43])))
	qr = m.Env.PyDict_SetItem(m, qp, qq, aG)
	a = m.M
	if qr < gE {
		c = bB
		b = u
		d = gE
		e = z
		f = n
		g = aG
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gG {
		goto U
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gH
	if gH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
U:
	gI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gI {
		goto V
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gJ
	if gJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	gK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gK {
		goto W
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gL
	if gL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	gM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gM {
		goto X
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gN
	if gN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[33])))
	aH = Fn3028(m, qt)
	a = m.M
	if aH == 0 {
		r = 1
		s = 158
		goto b
	}
	qu = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[42])))
	qv = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(qv)+72))
	if gP == 0 {
		goto cK
	}
	qw = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, aH, gO)
	a = m.M
	bm = qw
cL:
	if bm != 0 {
		goto cM
	}
	cS = 158
	cT = aH
	goto i
cK:
	qx = m.Env.PyObject_GetAttr(m, aH, gO)
	a = m.M
	bm = qx
	goto cL
cM:
	gQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gQ {
		goto Y
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gR
	if gR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = bm
	Z = m.Env.PyTuple_FromArray(m, k+48, int32(1))
	a = m.M
	if Z == 0 {
		gS = 0
		T = 158
		U = bm
		V = gS
		W = gS
		goto f
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gT {
		goto Z
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gU
	if gU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
Z:
	gV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gV {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gV + 1
cN:
	cM = 158
	v = Fn3029(m, Z)
	a = m.M
	if v == 0 {
		gW = 0
		H = cM
		I = Z
		J = gW
		K = Z
		L = gW
		goto d
	}
	gX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gX {
		goto aa
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gY
	if gY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aa:
	dz = 0
	A = Fn3030(m, v)
	a = m.M
	if A == dz {
		mC = cM
		mD = Z
		mE = dz
		mF = v
		goto G
	}
	dA = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[63])))
	qy = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[35])))
	qz = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[64])))
	o = Fn3025(m, A, v, gZ, gZ, qy, qz)
	a = m.M
	if o == 0 {
		H = cM
		I = Z
		J = dz
		K = A
		L = v
		goto d
	}
	if v == Z {
		goto cO
	}
	g0 = 0
	qA = m.G1
	qB = m.Env.PyDict_SetItemString(m, o, qA+83216, Z)
	a = m.M
	if qB < g0 {
		c = cM
		b = Z
		d = g0
		e = A
		f = v
		g = o
		goto a
	}
cO:
	g1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g1 {
		goto ab
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g2
	if g2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ab:
	g3 = 0
	F = m.Env.PyList_New(m, g3)
	a = m.M
	if F == 0 {
		T = 158
		U = A
		V = v
		W = o
		goto f
	}
	g4 = 167
	bV = m.G1
	dB = 0
	qC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[65])))
	qD = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[35])))
	qE = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[10])))
	qF = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[66])))
	aI = Fn3026(m, bV+659280, dB, qC, dB, qD, qE, qF)
	a = m.M
	if aI == dB {
		c = g4
		b = F
		d = g3
		e = A
		f = v
		g = o
		goto a
	}
	qG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	qI = m.G9
	qJ = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[47])))
	if qH != qI {
		goto cP
	}
	qK = m.Env.PyDict_SetItem(m, o, g5, aI)
	a = m.M
	g6 = qK
cQ:
	if 0 <= g6 {
		goto cR
	}
	c = g4
	b = F
	d = aI
	e = A
	f = v
	g = o
	goto a
cP:
	qL = m.Env.PyObject_SetItem(m, o, g5, aI)
	a = m.M
	g6 = qL
	goto cQ
cR:
	g7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g7 {
		goto ac
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g8
	if g8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ac:
	g9 = 171
	cN = 0
	bW = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[67])))
	qN = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[35])))
	qO = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[10])))
	qP = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[68])))
	ap = Fn3026(m, bW+659296, cN, qM, cN, qN, qO, qP)
	a = m.M
	if ap == cN {
		c = g9
		b = F
		d = cN
		e = A
		f = v
		g = o
		goto a
	}
	qQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	qR = m.Env.PyList_Append(m, F, ap)
	a = m.M
	qS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	qT = m.G9
	qU = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[50])))
	if qS != qT {
		goto cS
	}
	qV = m.Env.PyDict_SetItem(m, o, ha, ap)
	a = m.M
	hb = qV
cT:
	if 0 <= hb {
		goto cU
	}
	c = g9
	b = F
	d = ap
	e = A
	f = v
	g = o
	goto a
cS:
	qW = m.Env.PyObject_SetItem(m, o, ha, ap)
	a = m.M
	hb = qW
	goto cT
cU:
	hc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hc {
		goto ad
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hd
	if hd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ad:
	he = 178
	cO = 0
	bX = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[69])))
	qY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[35])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[10])))
	q0 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[70])))
	aJ = Fn3026(m, bX+659312, cO, qX, cO, qY, qZ, q0)
	a = m.M
	if aJ == cO {
		c = he
		b = F
		d = cO
		e = A
		f = v
		g = o
		goto a
	}
	q1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	q2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	q3 = m.G9
	q4 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[71])))
	if q2 != q3 {
		goto cV
	}
	q5 = m.Env.PyDict_SetItem(m, o, hf, aJ)
	a = m.M
	hg = q5
cW:
	if 0 <= hg {
		goto cX
	}
	c = he
	b = F
	d = aJ
	e = A
	f = v
	g = o
	goto a
cV:
	q6 = m.Env.PyObject_SetItem(m, o, hf, aJ)
	a = m.M
	hg = q6
	goto cW
cX:
	hh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hh {
		goto ae
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hi
	if hi != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ae:
	hj = 182
	cP = 0
	bY = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[72])))
	q8 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[35])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[10])))
	ra = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[73])))
	aK = Fn3026(m, bY+659328, cP, q7, cP, q8, q9, ra)
	a = m.M
	if aK == cP {
		c = hj
		b = F
		d = cP
		e = A
		f = v
		g = o
		goto a
	}
	rb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	rc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	rd = m.G9
	re = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[74])))
	if rc != rd {
		goto cY
	}
	rf = m.Env.PyDict_SetItem(m, o, hk, aK)
	a = m.M
	hl = rf
cZ:
	if 0 <= hl {
		goto c0
	}
	c = hj
	b = F
	d = aK
	e = A
	f = v
	g = o
	goto a
cY:
	rg = m.Env.PyObject_SetItem(m, o, hk, aK)
	a = m.M
	hl = rg
	goto cZ
c0:
	hm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hm {
		goto af
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hn
	if hn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
af:
	ho = 194
	cQ = 0
	bZ = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[75])))
	ri = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[35])))
	rj = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[10])))
	rk = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[76])))
	aL = Fn3026(m, bZ+659344, cQ, rh, cQ, ri, rj, rk)
	a = m.M
	if aL == cQ {
		c = ho
		b = F
		d = cQ
		e = A
		f = v
		g = o
		goto a
	}
	rl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	rm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	rn = m.G9
	ro = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[77])))
	if rm != rn {
		goto c1
	}
	rp = m.Env.PyDict_SetItem(m, o, hp, aL)
	a = m.M
	hq = rp
c2:
	if 0 <= hq {
		goto c3
	}
	c = ho
	b = F
	d = aL
	e = A
	f = v
	g = o
	goto a
c1:
	rq = m.Env.PyObject_SetItem(m, o, hp, aL)
	a = m.M
	hq = rq
	goto c2
c3:
	hr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hr {
		goto ag
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hs
	if hs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ag:
	ht = 200
	dC = 0
	b0 = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[78])))
	rs = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[35])))
	rt = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[10])))
	ru = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[79])))
	aM = Fn3026(m, b0+659360, 8, rr, dC, rs, rt, ru)
	a = m.M
	if aM == dC {
		c = ht
		b = F
		d = dC
		e = A
		f = v
		g = o
		goto a
	}
	rv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	rw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	rx = m.G9
	ry = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[80])))
	if rw != rx {
		goto c4
	}
	rz = m.Env.PyDict_SetItem(m, o, hu, aM)
	a = m.M
	hv = rz
c5:
	if 0 <= hv {
		goto c6
	}
	c = ht
	b = F
	d = aM
	e = A
	f = v
	g = o
	goto a
c4:
	rA = m.Env.PyObject_SetItem(m, o, hu, aM)
	a = m.M
	hv = rA
	goto c5
c6:
	hw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hw {
		goto ah
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hx
	if hx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ah:
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[63])))
	aN = Fn3027(m, A, rC, v, o)
	a = m.M
	if aN == 0 {
		c = 158
		b = F
		d = 0
		e = A
		f = v
		g = o
		goto a
	}
	rD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	Fn3031(m, F, aN)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hy {
		goto ai
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hz
	if hz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	hA = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[10])))
	rF = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[63])))
	rG = m.Env.PyDict_SetItem(m, rE, rF, aN)
	a = m.M
	if !(0 <= rG) {
		N = 158
		O = aN
		P = A
		Q = v
		R = o
		goto e
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hB {
		goto aj
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hC
	if hC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aj:
	hD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hD {
		goto ak
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hE
	if hE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	hF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hF {
		goto al
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hG
	if hG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	hH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hH {
		goto am
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hI
	if hI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[34])))
	aO = Fn3028(m, rI)
	a = m.M
	if aO == 0 {
		r = 1
		s = 219
		goto b
	}
	rJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[33])))
	aP = Fn3028(m, rK)
	a = m.M
	if aP == 0 {
		ak = 219
		al = aO
		am = 0
		goto h
	}
	rL = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[42])))
	rM = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(rM)+72))
	if hK == 0 {
		goto c7
	}
	rN = m.T0[hK].(func(*base.Module, int32, int32) int32)(m, aP, hJ)
	a = m.M
	bn = rN
c8:
	if bn != 0 {
		goto c9
	}
	T = 219
	U = aP
	V = aO
	W = 0
	goto f
c7:
	rO = m.Env.PyObject_GetAttr(m, aP, hJ)
	a = m.M
	bn = rO
	goto c8
c9:
	hL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hL {
		goto an
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hM
	if hM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = bn
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = aO
	aa = m.Env.PyTuple_FromArray(m, k+48, int32(2))
	a = m.M
	if aa == 0 {
		ak = 219
		al = aO
		am = bn
		goto h
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hN {
		goto ao
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hO
	if hO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ao:
	hP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hP {
		goto ap
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hQ
	if hQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ap:
	hR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hR {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = hR + 1
da:
	dD = 219
	t = Fn3029(m, aa)
	a = m.M
	if t == 0 {
		T = dD
		U = aa
		V = 0
		W = aa
		goto f
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hS {
		goto aq
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hT
	if hT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	x = Fn3030(m, t)
	a = m.M
	if x == 0 {
		T = dD
		U = aa
		V = t
		W = 0
		goto f
	}
	dE = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[81])))
	rP = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[35])))
	rQ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[82])))
	i = Fn3025(m, x, t, hU, hU, rP, rQ)
	a = m.M
	if i == 0 {
		T = dD
		U = aa
		V = t
		W = x
		goto f
	}
	if t == aa {
		goto db
	}
	rR = m.G1
	rS = m.Env.PyDict_SetItemString(m, i, rR+83216, aa)
	a = m.M
	if !(0 <= rS) {
		N = 219
		O = i
		P = aa
		Q = t
		R = x
		goto e
	}
db:
	hV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hV {
		goto ar
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hW
	if hW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ar:
	hX = 219
	C = m.Env.PyList_New(m, int32(0))
	a = m.M
	if C == 0 {
		N = hX
		O = i
		P = 0
		Q = t
		R = x
		goto e
	}
	b1 = m.G1
	hY = 0
	rT = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[83])))
	rU = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[35])))
	rV = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[10])))
	rW = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[84])))
	aq = Fn3026(m, b1+659376, hY, rT, hY, rU, rV, rW)
	a = m.M
	if aq == 0 {
		N = 229
		O = i
		P = C
		Q = t
		R = x
		goto e
	}
	rX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	rY = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = dF
	hZ = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < hZ {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = hZ + 1
dc:
	rZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r0 = m.G9
	r1 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[47])))
	if rZ != r0 {
		goto dd
	}
	r2 = m.Env.PyDict_SetItem(m, i, h0, aq)
	a = m.M
	h1 = r2
de:
	if 0 <= h1 {
		goto df
	}
	c = 229
	b = aq
	d = i
	e = C
	f = t
	g = x
	goto a
dd:
	r3 = m.Env.PyObject_SetItem(m, i, h0, aq)
	a = m.M
	h1 = r3
	goto de
df:
	h2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < h2 {
		goto as
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = h3
	if h3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
as:
	b2 = m.G1
	h4 = 0
	r4 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[86])))
	r5 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[35])))
	r6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[10])))
	r7 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[87])))
	ar = Fn3026(m, b2+659392, h4, r4, h4, r5, r6, r7)
	a = m.M
	if ar == 0 {
		N = 241
		O = i
		P = C
		Q = t
		R = x
		goto e
	}
	r8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	r9 = m.Env.PyList_Append(m, C, ar)
	a = m.M
	sa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sb = m.G9
	sc = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[50])))
	if sa != sb {
		goto dg
	}
	sd = m.Env.PyDict_SetItem(m, i, h5, ar)
	a = m.M
	h6 = sd
dh:
	if 0 <= h6 {
		goto di
	}
	c = 241
	b = ar
	d = i
	e = C
	f = t
	g = x
	goto a
dg:
	se = m.Env.PyObject_SetItem(m, i, h5, ar)
	a = m.M
	h6 = se
	goto dh
di:
	h7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h7 {
		goto at
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h8
	if h8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	b3 = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[88])))
	sg = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[35])))
	sh = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[10])))
	si = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[89])))
	aQ = Fn3026(m, b3+659408, 8, sf, 0, sg, sh, si)
	a = m.M
	if aQ == 0 {
		N = 248
		O = i
		P = C
		Q = t
		R = x
		goto e
	}
	sj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	sk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sl = m.G9
	sm = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[80])))
	if sk != sl {
		goto dj
	}
	sn = m.Env.PyDict_SetItem(m, i, h9, aQ)
	a = m.M
	ia = sn
dk:
	if 0 <= ia {
		goto dl
	}
	c = 248
	b = aQ
	d = i
	e = C
	f = t
	g = x
	goto a
dj:
	so = m.Env.PyObject_SetItem(m, i, h9, aQ)
	a = m.M
	ia = so
	goto dk
dl:
	ib = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ib {
		goto au
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ic
	if ic != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
au:
	b4 = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[90])))
	sq = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[35])))
	sr = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[10])))
	ss = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[91])))
	aR = Fn3026(m, b4+659424, 8, sp, 0, sq, sr, ss)
	a = m.M
	if aR == 0 {
		N = 303
		O = i
		P = C
		Q = t
		R = x
		goto e
	}
	st = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	su = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sv = m.G9
	sw = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[92])))
	if su != sv {
		goto dm
	}
	sx = m.Env.PyDict_SetItem(m, i, id, aR)
	a = m.M
	ie = sx
dn:
	if 0 <= ie {
		goto do
	}
	c = 303
	b = aR
	d = i
	e = C
	f = t
	g = x
	goto a
dm:
	sy = m.Env.PyObject_SetItem(m, i, id, aR)
	a = m.M
	ie = sy
	goto dn
do:
	ig = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ig {
		goto av
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ih
	if ih != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
av:
	b5 = m.G1
	ii = 0
	sz = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[93])))
	sA = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[35])))
	sB = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[10])))
	sC = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[94])))
	as = Fn3026(m, b5+659440, ii, sz, ii, sA, sB, sC)
	a = m.M
	if as == 0 {
		N = 317
		O = i
		P = C
		Q = t
		R = x
		goto e
	}
	sD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	sE = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = dG
	ij = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < ij {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = ij + 1
dp:
	sF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sG = m.G9
	sH = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[96])))
	if sF != sG {
		goto dq
	}
	sI = m.Env.PyDict_SetItem(m, i, ik, as)
	a = m.M
	il = sI
dr:
	if 0 <= il {
		goto ds
	}
	c = 317
	b = as
	d = i
	e = C
	f = t
	g = x
	goto a
dq:
	sJ = m.Env.PyObject_SetItem(m, i, ik, as)
	a = m.M
	il = sJ
	goto dr
ds:
	im = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < im {
		goto aw
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = in
	if in != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aw:
	b6 = m.G1
	io = 0
	sK = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[97])))
	sL = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[35])))
	sM = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[10])))
	sN = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[98])))
	aS = Fn3026(m, b6+659456, io, sK, io, sL, sM, sN)
	a = m.M
	if aS == 0 {
		N = 333
		O = i
		P = C
		Q = t
		R = x
		goto e
	}
	sO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	sP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sQ = m.G9
	sR = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[99])))
	if sP != sQ {
		goto dt
	}
	sS = m.Env.PyDict_SetItem(m, i, ip, aS)
	a = m.M
	iq = sS
du:
	if 0 <= iq {
		goto dv
	}
	c = 333
	b = aS
	d = i
	e = C
	f = t
	g = x
	goto a
dt:
	sT = m.Env.PyObject_SetItem(m, i, ip, aS)
	a = m.M
	iq = sT
	goto du
dv:
	ir = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ir {
		goto ax
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = is
	if is != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ax:
	b7 = m.G1
	it = 0
	sU = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[100])))
	sV = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[35])))
	sW = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[10])))
	sX = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[101])))
	aT = Fn3026(m, b7+659472, it, sU, it, sV, sW, sX)
	a = m.M
	if aT == 0 {
		N = 343
		O = i
		P = C
		Q = t
		R = x
		goto e
	}
	sY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	sZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s0 = m.G9
	s1 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[102])))
	if sZ != s0 {
		goto dw
	}
	s2 = m.Env.PyDict_SetItem(m, i, iu, aT)
	a = m.M
	iv = s2
dx:
	if 0 <= iv {
		goto dy
	}
	c = 343
	b = aT
	d = i
	e = C
	f = t
	g = x
	goto a
dw:
	s3 = m.Env.PyObject_SetItem(m, i, iu, aT)
	a = m.M
	iv = s3
	goto dx
dy:
	iw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iw {
		goto ay
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ix
	if ix != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ay:
	s4 = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[81])))
	aU = Fn3027(m, x, s5, t, i)
	a = m.M
	if aU == 0 {
		N = hX
		O = i
		P = C
		Q = t
		R = x
		goto e
	}
	s6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	Fn3031(m, C, aU)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iy {
		goto az
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iz
	if iz != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
az:
	iA = 0
	iB = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[10])))
	s8 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[81])))
	s9 = m.Env.PyDict_SetItem(m, s7, s8, aU)
	a = m.M
	if !(iA <= s9) {
		c = 219
		b = aU
		d = i
		e = iA
		f = t
		g = x
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iC {
		goto aA
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iD
	if iD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aA:
	iE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iE {
		goto aB
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iF
	if iF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	iG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iG {
		goto aC
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iH
	if iH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	iI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iI {
		goto aD
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iJ
	if iJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[34])))
	aV = Fn3028(m, tb)
	a = m.M
	if aV == 0 {
		r = 1
		s = 352
		goto b
	}
	iK = 352
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[33])))
	aW = Fn3028(m, td)
	a = m.M
	if aW == 0 {
		ak = iK
		al = aV
		am = 0
		goto h
	}
	te = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[42])))
	tf = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(tf)+72))
	if iM == 0 {
		goto dz
	}
	tg = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, aW, iL)
	a = m.M
	bo = tg
dA:
	if bo == 0 {
		ak = iK
		al = aV
		am = aW
		goto h
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iN {
		goto aE
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iO
	if iO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = bo
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = aV
	iP = 352
	ab = m.Env.PyTuple_FromArray(m, k+48, int32(2))
	a = m.M
	if ab != 0 {
		goto dB
	}
	iQ = 0
	N = iP
	O = bo
	P = iQ
	Q = aV
	R = iQ
	goto e
dz:
	th = m.Env.PyObject_GetAttr(m, aW, iL)
	a = m.M
	bo = th
	goto dA
dB:
	iR = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iR {
		goto aF
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iS
	if iS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aF:
	iT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iT {
		goto aG
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = iU
	if iU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aG:
	iV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iV {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = iV + 1
dC:
	iW = 0
	w = Fn3029(m, ab)
	a = m.M
	if w == 0 {
		N = iP
		O = ab
		P = iW
		Q = 0
		R = ab
		goto e
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iX {
		goto aH
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iY
	if iY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aH:
	B = Fn3030(m, w)
	a = m.M
	if B == 0 {
		ak = 352
		al = w
		am = ab
		goto h
	}
	dH = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[103])))
	ti = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[35])))
	tj = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[104])))
	p = Fn3025(m, B, w, iZ, iZ, ti, tj)
	a = m.M
	if p == 0 {
		N = 352
		O = B
		P = iW
		Q = w
		R = ab
		goto e
	}
	if w == ab {
		goto dD
	}
	i0 = 0
	tk = m.G1
	tl = m.Env.PyDict_SetItemString(m, p, tk+83216, ab)
	a = m.M
	if !(i0 <= tl) {
		c = 352
		b = p
		d = B
		e = i0
		f = w
		g = ab
		goto a
	}
dD:
	i1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < i1 {
		goto aI
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = i2
	if i2 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aI:
	dI = 352
	dJ = 0
	G = m.Env.PyList_New(m, dJ)
	a = m.M
	if G == dJ {
		H = dI
		I = p
		J = B
		K = dJ
		L = w
		goto d
	}
	dK = 0
	b8 = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[105])))
	tn = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[35])))
	to = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[10])))
	tp = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[106])))
	at = Fn3026(m, b8+659488, dK, tm, dK, tn, to, tp)
	a = m.M
	if at == 0 {
		c = 367
		b = p
		d = B
		e = dK
		f = w
		g = G
		goto a
	}
	tq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	tr = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = dL
	i3 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < i3 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = i3 + 1
dE:
	ts = *(*int32)(unsafe.Add(a, uint32(p)+4))
	tt = m.G9
	tu = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[47])))
	if ts != tt {
		goto dF
	}
	tv = m.Env.PyDict_SetItem(m, p, i4, at)
	a = m.M
	i5 = tv
dG:
	if 0 <= i5 {
		goto dH
	}
	c = 367
	b = p
	d = B
	e = at
	f = w
	g = G
	goto a
dF:
	tw = m.Env.PyObject_SetItem(m, p, i4, at)
	a = m.M
	i5 = tw
	goto dG
dH:
	i6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i6 {
		goto aJ
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i7
	if i7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aJ:
	dM = 0
	b9 = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[107])))
	ty = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[35])))
	tz = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[10])))
	tA = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[108])))
	au = Fn3026(m, b9+659504, dM, tx, dM, ty, tz, tA)
	a = m.M
	if au == 0 {
		c = 373
		b = p
		d = B
		e = dM
		f = w
		g = G
		goto a
	}
	tB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	tC = m.Env.PyList_Append(m, G, au)
	a = m.M
	tD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	tE = m.G9
	tF = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[50])))
	if tD != tE {
		goto dI
	}
	tG = m.Env.PyDict_SetItem(m, p, i8, au)
	a = m.M
	i9 = tG
dJ:
	if 0 <= i9 {
		goto dK
	}
	c = 373
	b = p
	d = B
	e = au
	f = w
	g = G
	goto a
dI:
	tH = m.Env.PyObject_SetItem(m, p, i8, au)
	a = m.M
	i9 = tH
	goto dJ
dK:
	ja = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ja {
		goto aK
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jb
	if jb != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aK:
	dN = 0
	ca = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[109])))
	tJ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[35])))
	tK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[10])))
	tL = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[110])))
	aX = Fn3026(m, ca+659520, dN, tI, dN, tJ, tK, tL)
	a = m.M
	if aX == 0 {
		c = 380
		b = p
		d = B
		e = dN
		f = w
		g = G
		goto a
	}
	tM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	tN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	tO = m.G9
	tP = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[53])))
	if tN != tO {
		goto dL
	}
	tQ = m.Env.PyDict_SetItem(m, p, jc, aX)
	a = m.M
	jd = tQ
dM:
	if 0 <= jd {
		goto dN
	}
	c = 380
	b = p
	d = B
	e = aX
	f = w
	g = G
	goto a
dL:
	tR = m.Env.PyObject_SetItem(m, p, jc, aX)
	a = m.M
	jd = tR
	goto dM
dN:
	je = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < je {
		goto aL
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jf
	if jf != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aL:
	jg = 0
	cb = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[111])))
	tT = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[35])))
	tU = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[10])))
	tV = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[112])))
	aY = Fn3026(m, cb+659536, 8, tS, jg, tT, tU, tV)
	a = m.M
	if aY == 0 {
		c = 386
		b = p
		d = B
		e = jg
		f = w
		g = G
		goto a
	}
	tW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	tY = m.G9
	tZ = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[56])))
	if tX != tY {
		goto dO
	}
	t0 = m.Env.PyDict_SetItem(m, p, jh, aY)
	a = m.M
	ji = t0
dP:
	if 0 <= ji {
		goto dQ
	}
	c = 386
	b = p
	d = B
	e = aY
	f = w
	g = G
	goto a
dO:
	t1 = m.Env.PyObject_SetItem(m, p, jh, aY)
	a = m.M
	ji = t1
	goto dP
dQ:
	jj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jj {
		goto aM
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jk
	if jk != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aM:
	dO = 0
	cc = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[113])))
	t3 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[35])))
	t4 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[10])))
	t5 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[114])))
	aZ = Fn3026(m, cc+659552, dO, t2, dO, t3, t4, t5)
	a = m.M
	if aZ == 0 {
		c = 428
		b = p
		d = B
		e = dO
		f = w
		g = G
		goto a
	}
	t6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	t7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	t8 = m.G9
	t9 = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[59])))
	if t7 != t8 {
		goto dR
	}
	ua = m.Env.PyDict_SetItem(m, p, jl, aZ)
	a = m.M
	jm = ua
dS:
	if 0 <= jm {
		goto dT
	}
	c = 428
	b = p
	d = B
	e = aZ
	f = w
	g = G
	goto a
dR:
	ub = m.Env.PyObject_SetItem(m, p, jl, aZ)
	a = m.M
	jm = ub
	goto dS
dT:
	jn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jn {
		goto aN
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jo
	if jo != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aN:
	dP = 0
	cd = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[115])))
	ud = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[35])))
	ue = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[10])))
	uf = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[116])))
	a0 = Fn3026(m, cd+659568, dP, uc, dP, ud, ue, uf)
	a = m.M
	if a0 == 0 {
		c = 437
		b = p
		d = B
		e = dP
		f = w
		g = G
		goto a
	}
	ug = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	uh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ui = m.G9
	uj = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[117])))
	if uh != ui {
		goto dU
	}
	uk = m.Env.PyDict_SetItem(m, p, jp, a0)
	a = m.M
	jq = uk
dV:
	if 0 <= jq {
		goto dW
	}
	c = 437
	b = p
	d = B
	e = a0
	f = w
	g = G
	goto a
dU:
	ul = m.Env.PyObject_SetItem(m, p, jp, a0)
	a = m.M
	jq = ul
	goto dV
dW:
	jr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jr {
		goto aO
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = js
	if js != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aO:
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[103])))
	a1 = Fn3027(m, B, un, w, p)
	a = m.M
	if a1 == 0 {
		c = dI
		b = p
		d = B
		e = 0
		f = w
		g = G
		goto a
	}
	uo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	Fn3031(m, G, a1)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jt {
		goto aP
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ju
	if ju != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aP:
	jv = 0
	jw = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[10])))
	uq = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[103])))
	ur = m.Env.PyDict_SetItem(m, up, uq, a1)
	a = m.M
	if ur < jv {
		c = dI
		b = p
		d = B
		e = a1
		f = w
		g = jv
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jx {
		goto aQ
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jy
	if jy != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aQ:
	jz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jz {
		goto aR
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jA
	if jA != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aR:
	jB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jB {
		goto aS
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jC
	if jC != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aS:
	jD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jD {
		goto aT
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jE
	if jE != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aT:
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[103])))
	bC = Fn3028(m, ut)
	a = m.M
	if bC == 0 {
		r = 1
		s = 451
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = bC
	ac = m.Env.PyTuple_FromArray(m, k+48, int32(1))
	a = m.M
	if ac == 0 {
		ak = 451
		al = bC
		am = 0
		goto h
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jF {
		goto aU
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jG
	if jG != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aU:
	jH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jH {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = jH + 1
dX:
	S = Fn3029(m, ac)
	a = m.M
	if S == 0 {
		jI = 0
		N = 451
		O = ac
		P = jI
		Q = ac
		R = jI
		goto e
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jJ {
		goto aV
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jK
	if jK != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aV:
	bD = 451
	dQ = 0
	ag = Fn3030(m, S)
	a = m.M
	if ag == dQ {
		mx = bD
		my = S
		mz = ac
		mA = dQ
		goto L
	}
	dR = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[118])))
	uu = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[35])))
	uv = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[119])))
	D = Fn3025(m, ag, S, jL, jL, uu, uv)
	a = m.M
	if D == 0 {
		c = bD
		b = S
		d = ac
		e = 0
		f = ag
		g = dQ
		goto a
	}
	if S == ac {
		goto dY
	}
	jM = 0
	uw = m.G1
	ux = m.Env.PyDict_SetItemString(m, D, uw+83216, ac)
	a = m.M
	if ux < jM {
		c = bD
		b = S
		d = ac
		e = D
		f = ag
		g = jM
		goto a
	}
dY:
	jN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jN {
		goto aW
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jO
	if jO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aW:
	jP = 0
	aj = m.Env.PyList_New(m, jP)
	a = m.M
	if aj == 0 {
		c = bD
		b = S
		d = 0
		e = D
		f = ag
		g = jP
		goto a
	}
	dS = 0
	ce = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[120])))
	uz = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[35])))
	uA = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[10])))
	uB = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[121])))
	an = Fn3026(m, ce+659584, dS, uy, dS, uz, uA, uB)
	a = m.M
	if an == 0 {
		c = 458
		b = S
		d = aj
		e = D
		f = ag
		g = dS
		goto a
	}
	uC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	uD = m.Env.PyList_Append(m, aj, an)
	a = m.M
	uE = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = dT
	jQ = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < jQ {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = jQ + 1
dZ:
	uF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	uG = m.G9
	uH = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[47])))
	if uF != uG {
		goto d0
	}
	uI = m.Env.PyDict_SetItem(m, D, jR, an)
	a = m.M
	jS = uI
d1:
	if 0 <= jS {
		goto d2
	}
	c = 458
	b = S
	d = aj
	e = D
	f = ag
	g = an
	goto a
d0:
	uJ = m.Env.PyObject_SetItem(m, D, jR, an)
	a = m.M
	jS = uJ
	goto d1
d2:
	jT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jT {
		goto aX
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jU
	if jU != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aX:
	dU = 0
	cf = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[122])))
	uL = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[35])))
	uM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[10])))
	uN = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[123])))
	av = Fn3026(m, cf+659600, dU, uK, dU, uL, uM, uN)
	a = m.M
	if av == 0 {
		c = 462
		b = S
		d = aj
		e = D
		f = ag
		g = dU
		goto a
	}
	uO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	uP = m.Env.PyList_Append(m, aj, av)
	a = m.M
	uQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	uR = m.G9
	uS = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[59])))
	if uQ != uR {
		goto d3
	}
	uT = m.Env.PyDict_SetItem(m, D, jV, av)
	a = m.M
	jW = uT
d4:
	if 0 <= jW {
		goto d5
	}
	c = 462
	b = S
	d = aj
	e = D
	f = ag
	g = av
	goto a
d3:
	uU = m.Env.PyObject_SetItem(m, D, jV, av)
	a = m.M
	jW = uU
	goto d4
d5:
	jX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jX {
		goto aY
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jY
	if jY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aY:
	uV = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[118])))
	a2 = Fn3027(m, ag, uW, S, D)
	a = m.M
	if a2 == 0 {
		H = bD
		I = S
		J = aj
		K = D
		L = ag
		goto d
	}
	uX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	Fn3031(m, aj, a2)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jZ {
		goto aZ
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = j0
	if j0 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aZ:
	j1 = 0
	j2 = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[10])))
	uZ = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[118])))
	u0 = m.Env.PyDict_SetItem(m, uY, uZ, a2)
	a = m.M
	if u0 < j1 {
		c = bD
		b = S
		d = j1
		e = D
		f = ag
		g = a2
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < j3 {
		goto a0
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = j4
	if j4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a0:
	j5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < j5 {
		goto a1
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = j6
	if j6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a1:
	j7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < j7 {
		goto a2
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = j8
	if j8 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a2:
	j9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < j9 {
		goto a3
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ka
	if ka != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a3:
	u1 = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[29])))
	a3 = Fn3028(m, u2)
	a = m.M
	if a3 == 0 {
		r = 1
		s = 469
		goto b
	}
	u3 = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[124])))
	u4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(u4)+72))
	if kc == 0 {
		goto d6
	}
	u5 = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, a3, kb)
	a = m.M
	bp = u5
d7:
	if bp != 0 {
		goto d8
	}
	cS = 469
	cT = a3
	goto i
d6:
	u6 = m.Env.PyObject_GetAttr(m, a3, kb)
	a = m.M
	bp = u6
	goto d7
d8:
	kd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kd {
		goto a4
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ke
	if ke != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = bp
	ad = m.Env.PyTuple_FromArray(m, k+48, int32(1))
	a = m.M
	if ad == 0 {
		ak = 469
		al = bp
		am = 0
		goto h
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kf {
		goto a5
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = kg
	if kg != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a5:
	kh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kh {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = kh + 1
d9:
	cR = 469
	ae = Fn3029(m, ad)
	a = m.M
	if ae == 0 {
		ki = 0
		H = cR
		I = ad
		J = ki
		K = ki
		L = ad
		goto d
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kj {
		goto a6
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kk
	if kk != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a6:
	ah = Fn3030(m, ae)
	a = m.M
	if ah == 0 {
		kl = 0
		H = cR
		I = ad
		J = kl
		K = ae
		L = kl
		goto d
	}
	dV = 0
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[125])))
	u7 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[35])))
	y = Fn3025(m, ah, ae, kn, kn, u7, dV)
	a = m.M
	if y == dV {
		H = cR
		I = ad
		J = dV
		K = ae
		L = ah
		goto d
	}
	if ae == ad {
		goto ea
	}
	ko = 0
	u8 = m.G1
	u9 = m.Env.PyDict_SetItemString(m, y, u8+83216, ad)
	a = m.M
	if u9 < ko {
		c = cR
		b = ad
		d = ko
		e = ae
		f = ah
		g = y
		goto a
	}
ea:
	kp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kp {
		goto a7
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kq
	if kq != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a7:
	va = *(*int32)(unsafe.Add(a, uint32(y)+4))
	vb = m.G9
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[126])))
	kt = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[127])))
	if va != vb {
		goto eb
	}
	vc = m.Env.PyDict_SetItem(m, y, kt, ks)
	a = m.M
	ku = vc
ec:
	if 0 <= ku {
		goto ed
	}
	T = 470
	U = ae
	V = ah
	W = y
	goto f
eb:
	vd = m.Env.PyObject_SetItem(m, y, kt, ks)
	a = m.M
	ku = vd
	goto ec
ed:
	ve = *(*int32)(unsafe.Add(a, uint32(y)+4))
	vf = m.G9
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[128])))
	kx = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[129])))
	if ve != vf {
		goto ee
	}
	vg = m.Env.PyDict_SetItem(m, y, kx, kw)
	a = m.M
	ky = vg
ef:
	if 0 <= ky {
		goto eg
	}
	T = 471
	U = ae
	V = ah
	W = y
	goto f
ee:
	vh = m.Env.PyObject_SetItem(m, y, kx, kw)
	a = m.M
	ky = vh
	goto ef
eg:
	vi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	vj = m.G9
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[130])))
	kB = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[131])))
	if vi != vj {
		goto eh
	}
	vk = m.Env.PyDict_SetItem(m, y, kB, kA)
	a = m.M
	kC = vk
ei:
	if 0 <= kC {
		goto ej
	}
	T = 472
	U = ae
	V = ah
	W = y
	goto f
eh:
	vl = m.Env.PyObject_SetItem(m, y, kB, kA)
	a = m.M
	kC = vl
	goto ei
ej:
	vm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	vn = m.G9
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[132])))
	kF = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[133])))
	if vm != vn {
		goto ek
	}
	vo = m.Env.PyDict_SetItem(m, y, kF, kE)
	a = m.M
	kG = vo
el:
	if 0 <= kG {
		goto em
	}
	T = 473
	U = ae
	V = ah
	W = y
	goto f
ek:
	vp = m.Env.PyObject_SetItem(m, y, kF, kE)
	a = m.M
	kG = vp
	goto el
em:
	vq = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[125])))
	bq = Fn3027(m, ah, vr, ae, y)
	a = m.M
	if bq == 0 {
		T = 469
		U = ae
		V = ah
		W = y
		goto f
	}
	vs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	kH = 0
	kI = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[10])))
	vu = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[125])))
	vv = m.Env.PyDict_SetItem(m, vt, vu, bq)
	a = m.M
	if !(kH <= vv) {
		c = 469
		b = bq
		d = kH
		e = ae
		f = ah
		g = y
		goto a
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kJ {
		goto a8
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = kK
	if kK != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a8:
	kL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kL {
		goto a9
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kM
	if kM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a9:
	kN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kN {
		goto ba
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kO
	if kO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ba:
	kP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kP {
		goto bb
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kQ
	if kQ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bb:
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[33])))
	a4 = Fn3028(m, vx)
	a = m.M
	if a4 == 0 {
		r = 1
		s = 476
		goto b
	}
	vy = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[42])))
	vz = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(vz)+72))
	if kS == 0 {
		goto en
	}
	vA = m.T0[kS].(func(*base.Module, int32, int32) int32)(m, a4, kR)
	a = m.M
	br = vA
eo:
	if br != 0 {
		goto ep
	}
	kT = 0
	T = 476
	U = a4
	V = kT
	W = kT
	goto f
en:
	vB = m.Env.PyObject_GetAttr(m, a4, kR)
	a = m.M
	br = vB
	goto eo
ep:
	kU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kU {
		goto bc
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kV
	if kV != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = br
	af = m.Env.PyTuple_FromArray(m, k+48, int32(1))
	a = m.M
	if af == 0 {
		ak = 476
		al = br
		am = 0
		goto h
	}
	kW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kW {
		goto bd
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kX
	if kX != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bd:
	kY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kY {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = kY + 1
eq:
	dW = 476
	j = Fn3029(m, af)
	a = m.M
	if j == 0 {
		T = dW
		U = af
		V = af
		W = 0
		goto f
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kZ {
		goto be
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = k0
	if k0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
be:
	l = Fn3030(m, j)
	a = m.M
	if l == 0 {
		T = dW
		U = af
		V = 0
		W = j
		goto f
	}
	dX = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[134])))
	vC = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[35])))
	vD = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[135])))
	h = Fn3025(m, l, j, k1, k1, vC, vD)
	a = m.M
	if h == 0 {
		T = dW
		U = af
		V = l
		W = j
		goto f
	}
	if j == af {
		goto er
	}
	k2 = 0
	vE = m.G1
	vF = m.Env.PyDict_SetItemString(m, h, vE+83216, af)
	a = m.M
	if !(k2 <= vF) {
		c = 476
		b = h
		d = k2
		e = af
		f = l
		g = j
		goto a
	}
er:
	k3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < k3 {
		goto bf
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = k4
	if k4 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bf:
	dY = 476
	k5 = 0
	q = m.Env.PyList_New(m, k5)
	a = m.M
	if q == 0 {
		c = dY
		b = h
		d = k5
		e = 0
		f = l
		g = j
		goto a
	}
	dZ = 0
	cg = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[136])))
	vH = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[35])))
	vI = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[10])))
	vJ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[137])))
	a5 = Fn3026(m, cg+659616, dZ, vG, dZ, vH, vI, vJ)
	a = m.M
	if a5 == 0 {
		c = 485
		b = h
		d = dZ
		e = q
		f = l
		g = j
		goto a
	}
	vK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	vL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	vM = m.G9
	vN = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[47])))
	if vL != vM {
		goto es
	}
	vO = m.Env.PyDict_SetItem(m, h, k6, a5)
	a = m.M
	k7 = vO
et:
	if 0 <= k7 {
		goto eu
	}
	c = 485
	b = h
	d = a5
	e = q
	f = l
	g = j
	goto a
es:
	vP = m.Env.PyObject_SetItem(m, h, k6, a5)
	a = m.M
	k7 = vP
	goto et
eu:
	k8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < k8 {
		goto bg
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = k9
	if k9 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bg:
	d0 = 0
	ch = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[138])))
	vR = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[35])))
	vS = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[10])))
	vT = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[139])))
	aw = Fn3026(m, ch+659632, d0, vQ, d0, vR, vS, vT)
	a = m.M
	if aw == 0 {
		c = 496
		b = h
		d = d0
		e = q
		f = l
		g = j
		goto a
	}
	vU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	vV = m.Env.PyList_Append(m, q, aw)
	a = m.M
	vW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	vX = m.G9
	vY = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[50])))
	if vW != vX {
		goto ev
	}
	vZ = m.Env.PyDict_SetItem(m, h, la, aw)
	a = m.M
	lb = vZ
ew:
	if 0 <= lb {
		goto ex
	}
	c = 496
	b = h
	d = aw
	e = q
	f = l
	g = j
	goto a
ev:
	v0 = m.Env.PyObject_SetItem(m, h, la, aw)
	a = m.M
	lb = v0
	goto ew
ex:
	lc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lc {
		goto bh
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ld
	if ld != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bh:
	le = 0
	ci = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[140])))
	v2 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[35])))
	v3 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[10])))
	v4 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[141])))
	a6 = Fn3026(m, ci+659648, 8, v1, le, v2, v3, v4)
	a = m.M
	if a6 == 0 {
		c = 503
		b = h
		d = le
		e = q
		f = l
		g = j
		goto a
	}
	v5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	v6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v7 = m.G9
	v8 = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[38])))
	if v6 != v7 {
		goto ey
	}
	v9 = m.Env.PyDict_SetItem(m, h, lf, a6)
	a = m.M
	lg = v9
ez:
	if 0 <= lg {
		goto eA
	}
	c = 503
	b = h
	d = a6
	e = q
	f = l
	g = j
	goto a
ey:
	wa = m.Env.PyObject_SetItem(m, h, lf, a6)
	a = m.M
	lg = wa
	goto ez
eA:
	lh = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lh {
		goto bi
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = li
	if li != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bi:
	lj = 0
	cj = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[142])))
	wc = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[35])))
	wd = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[10])))
	we = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[143])))
	a7 = Fn3026(m, cj+659664, 8, wb, lj, wc, wd, we)
	a = m.M
	if a7 == 0 {
		c = 508
		b = h
		d = lj
		e = q
		f = l
		g = j
		goto a
	}
	wf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	wg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wh = m.G9
	wi = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[41])))
	if wg != wh {
		goto eB
	}
	wj = m.Env.PyDict_SetItem(m, h, lk, a7)
	a = m.M
	ll = wj
eC:
	if 0 <= ll {
		goto eD
	}
	c = 508
	b = h
	d = a7
	e = q
	f = l
	g = j
	goto a
eB:
	wk = m.Env.PyObject_SetItem(m, h, lk, a7)
	a = m.M
	ll = wk
	goto eC
eD:
	lm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lm {
		goto bj
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ln
	if ln != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bj:
	lo = 0
	ck = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[144])))
	wm = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[35])))
	wn = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[10])))
	wo = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[145])))
	a8 = Fn3026(m, ck+659680, 8, wl, lo, wm, wn, wo)
	a = m.M
	if a8 == 0 {
		c = 511
		b = h
		d = lo
		e = q
		f = l
		g = j
		goto a
	}
	wp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	wq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wr = m.G9
	ws = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[80])))
	if wq != wr {
		goto eE
	}
	wt = m.Env.PyDict_SetItem(m, h, lp, a8)
	a = m.M
	lq = wt
eF:
	if 0 <= lq {
		goto eG
	}
	c = 511
	b = h
	d = a8
	e = q
	f = l
	g = j
	goto a
eE:
	wu = m.Env.PyObject_SetItem(m, h, lp, a8)
	a = m.M
	lq = wu
	goto eF
eG:
	lr = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lr {
		goto bk
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ls
	if ls != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bk:
	lt = 0
	cl = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[146])))
	ww = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[35])))
	wx = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[10])))
	wy = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[147])))
	a9 = Fn3026(m, cl+659696, 8, wv, lt, ww, wx, wy)
	a = m.M
	if a9 == 0 {
		c = 534
		b = h
		d = lt
		e = q
		f = l
		g = j
		goto a
	}
	wz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	wA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wB = m.G9
	wC = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[148])))
	if wA != wB {
		goto eH
	}
	wD = m.Env.PyDict_SetItem(m, h, lu, a9)
	a = m.M
	lv = wD
eI:
	if 0 <= lv {
		goto eJ
	}
	c = 534
	b = h
	d = a9
	e = q
	f = l
	g = j
	goto a
eH:
	wE = m.Env.PyObject_SetItem(m, h, lu, a9)
	a = m.M
	lv = wE
	goto eI
eJ:
	lw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lw {
		goto bl
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lx
	if lx != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bl:
	ly = 0
	cm = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[149])))
	wG = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[35])))
	wH = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[10])))
	wI = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[150])))
	ba = Fn3026(m, cm+659712, 8, wF, ly, wG, wH, wI)
	a = m.M
	if ba == 0 {
		c = 550
		b = h
		d = ly
		e = q
		f = l
		g = j
		goto a
	}
	wJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	wK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wL = m.G9
	wM = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[151])))
	if wK != wL {
		goto eK
	}
	wN = m.Env.PyDict_SetItem(m, h, lz, ba)
	a = m.M
	lA = wN
eL:
	if 0 <= lA {
		goto eM
	}
	c = 550
	b = h
	d = ba
	e = q
	f = l
	g = j
	goto a
eK:
	wO = m.Env.PyObject_SetItem(m, h, lz, ba)
	a = m.M
	lA = wO
	goto eL
eM:
	lB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lB {
		goto bm
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lC
	if lC != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bm:
	lD = 0
	cn = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[152])))
	wQ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[35])))
	wR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[10])))
	wS = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[153])))
	bb = Fn3026(m, cn+659728, 8, wP, lD, wQ, wR, wS)
	a = m.M
	if bb == 0 {
		c = 558
		b = h
		d = lD
		e = q
		f = l
		g = j
		goto a
	}
	wT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	wU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wV = m.G9
	wW = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[154])))
	if wU != wV {
		goto eN
	}
	wX = m.Env.PyDict_SetItem(m, h, lE, bb)
	a = m.M
	lF = wX
eO:
	if 0 <= lF {
		goto eP
	}
	c = 558
	b = h
	d = bb
	e = q
	f = l
	g = j
	goto a
eN:
	wY = m.Env.PyObject_SetItem(m, h, lE, bb)
	a = m.M
	lF = wY
	goto eO
eP:
	lG = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lG {
		goto bn
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lH
	if lH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bn:
	d1 = 0
	co = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[155])))
	w0 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[35])))
	w1 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[10])))
	w2 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[156])))
	bc = Fn3026(m, co+659744, d1, wZ, d1, w0, w1, w2)
	a = m.M
	if bc == 0 {
		c = 569
		b = h
		d = d1
		e = q
		f = l
		g = j
		goto a
	}
	w3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	w4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w5 = m.G9
	w6 = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[157])))
	if w4 != w5 {
		goto eQ
	}
	w7 = m.Env.PyDict_SetItem(m, h, lI, bc)
	a = m.M
	lJ = w7
eR:
	if 0 <= lJ {
		goto eS
	}
	c = 569
	b = h
	d = bc
	e = q
	f = l
	g = j
	goto a
eQ:
	w8 = m.Env.PyObject_SetItem(m, h, lI, bc)
	a = m.M
	lJ = w8
	goto eR
eS:
	lK = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lK {
		goto bo
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lL
	if lL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bo:
	lM = 0
	cp = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[158])))
	xa = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[35])))
	xb = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[10])))
	xc = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[159])))
	bd = Fn3026(m, cp+659760, 8, w9, lM, xa, xb, xc)
	a = m.M
	if bd == 0 {
		c = 577
		b = h
		d = lM
		e = q
		f = l
		g = j
		goto a
	}
	xd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	xe = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xf = m.G9
	xg = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[160])))
	if xe != xf {
		goto eT
	}
	xh = m.Env.PyDict_SetItem(m, h, lN, bd)
	a = m.M
	lO = xh
eU:
	if 0 <= lO {
		goto eV
	}
	c = 577
	b = h
	d = bd
	e = q
	f = l
	g = j
	goto a
eT:
	xi = m.Env.PyObject_SetItem(m, h, lN, bd)
	a = m.M
	lO = xi
	goto eU
eV:
	lP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lP {
		goto bp
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lQ
	if lQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bp:
	lR = 0
	cq = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[161])))
	xk = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[35])))
	xl = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[10])))
	xm = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[162])))
	be = Fn3026(m, cq+659776, 8, xj, lR, xk, xl, xm)
	a = m.M
	if be == 0 {
		c = 592
		b = h
		d = lR
		e = q
		f = l
		g = j
		goto a
	}
	xn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	xo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xp = m.G9
	xq = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[163])))
	if xo != xp {
		goto eW
	}
	xr = m.Env.PyDict_SetItem(m, h, lS, be)
	a = m.M
	lT = xr
eX:
	if 0 <= lT {
		goto eY
	}
	c = 592
	b = h
	d = be
	e = q
	f = l
	g = j
	goto a
eW:
	xs = m.Env.PyObject_SetItem(m, h, lS, be)
	a = m.M
	lT = xs
	goto eX
eY:
	lU = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lU {
		goto bq
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lV
	if lV != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bq:
	d2 = 0
	cr = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[164])))
	xu = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[35])))
	xv = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[10])))
	xw = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[165])))
	bE = Fn3026(m, cr+659792, d2, xt, d2, xu, xv, xw)
	a = m.M
	if bE == 0 {
		c = 602
		b = h
		d = d2
		e = q
		f = l
		g = j
		goto a
	}
	xx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = bE
	lW = 0
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = lW
	xy = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[166])))
	bs = Fn3032(m, xz, k+52, -2147483647)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < lX {
		goto br
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = lY
	if lY != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
br:
	if bs == 0 {
		c = 602
		b = h
		d = lW
		e = q
		f = l
		g = j
		goto a
	}
	xA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xB = m.G9
	xC = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[167])))
	if xA != xB {
		goto eZ
	}
	xD = m.Env.PyDict_SetItem(m, h, lZ, bs)
	a = m.M
	l1 = xD
e0:
	if 0 <= l1 {
		goto e1
	}
	c = 602
	b = h
	d = bs
	e = q
	f = l
	g = j
	goto a
eZ:
	xE = m.Env.PyObject_SetItem(m, h, lZ, bs)
	a = m.M
	l1 = xE
	goto e0
e1:
	l2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < l2 {
		goto bs
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = l3
	if l3 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bs:
	d3 = 0
	cs = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[168])))
	xG = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[35])))
	xH = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[10])))
	xI = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[169])))
	bF = Fn3026(m, cs+659808, d3, xF, d3, xG, xH, xI)
	a = m.M
	if bF == 0 {
		c = 607
		b = h
		d = d3
		e = q
		f = l
		g = j
		goto a
	}
	xJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = bF
	l4 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = l4
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[166])))
	bt = Fn3032(m, xL, k+52, -2147483647)
	a = m.M
	l5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < l5 {
		goto bt
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = l6
	if l6 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bt:
	if bt == 0 {
		c = 607
		b = h
		d = l4
		e = q
		f = l
		g = j
		goto a
	}
	xM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xN = m.G9
	xO = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[170])))
	if xM != xN {
		goto e2
	}
	xP = m.Env.PyDict_SetItem(m, h, l7, bt)
	a = m.M
	l8 = xP
e3:
	if 0 <= l8 {
		goto e4
	}
	c = 607
	b = h
	d = bt
	e = q
	f = l
	g = j
	goto a
e2:
	xQ = m.Env.PyObject_SetItem(m, h, l7, bt)
	a = m.M
	l8 = xQ
	goto e3
e4:
	l9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < l9 {
		goto bu
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ma
	if ma != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bu:
	d4 = 0
	ct = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[171])))
	xS = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[35])))
	xT = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[10])))
	xU = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[172])))
	bG = Fn3026(m, ct+659824, d4, xR, d4, xS, xT, xU)
	a = m.M
	if bG == 0 {
		c = 614
		b = h
		d = d4
		e = q
		f = l
		g = j
		goto a
	}
	xV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = bG
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = mb
	xW = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[166])))
	bu = Fn3032(m, xX, k+52, -2147483647)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < mc {
		goto bv
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = md
	if md != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bv:
	if bu == 0 {
		c = 614
		b = h
		d = mb
		e = q
		f = l
		g = j
		goto a
	}
	xY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xZ = m.G9
	x0 = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[132])))
	if xY != xZ {
		goto e5
	}
	x1 = m.Env.PyDict_SetItem(m, h, me, bu)
	a = m.M
	mf = x1
e6:
	if 0 <= mf {
		goto e7
	}
	c = 614
	b = h
	d = bu
	e = q
	f = l
	g = j
	goto a
e5:
	x2 = m.Env.PyObject_SetItem(m, h, me, bu)
	a = m.M
	mf = x2
	goto e6
e7:
	mg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mg {
		goto bw
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mh
	if mh != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bw:
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[134])))
	bf = Fn3027(m, l, x4, j, h)
	a = m.M
	if bf == 0 {
		c = dY
		b = h
		d = 0
		e = q
		f = l
		g = j
		goto a
	}
	x5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	Fn3031(m, q, bf)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mi {
		goto bx
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mj
	if mj != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bx:
	mk = 0
	ml = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[10])))
	x7 = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[134])))
	x8 = m.Env.PyDict_SetItem(m, x6, x7, bf)
	a = m.M
	if x8 < mk {
		c = dY
		b = h
		d = bf
		e = mk
		f = l
		g = j
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mm {
		goto by
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mn
	if mn != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
by:
	mo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mo {
		goto bz
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = mp
	if mp != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bz:
	mq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mq {
		goto bA
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mr
	if mr != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bA:
	ms = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ms {
		goto bB
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mt
	if mt != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bB:
	bH = m.Env.PyDict_New(m)
	a = m.M
	if bH == 0 {
		goto c
	}
	mu = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[10])))
	ya = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[173])))
	yb = m.Env.PyDict_SetItem(m, x9, ya, bH)
	a = m.M
	if !(0 <= yb) {
		cU = 1
		cV = bH
		goto cd
	}
	mv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < mv {
		goto g
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = mw
	if mw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	goto g
bG:
	yj = m.Env.PyErr_Occurred(m)
	a = m.M
	if yj != 0 {
		goto g
	}
	yk = m.G1
	yl = m.G3
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	m.Env.PyErr_SetString(m, ym, yk+21708)
	a = m.M
	goto g
bI:
	m5 = 0
	goto bJ
}
func Fn8303(m *base.Module, l0 int32) int32 {
	a := m.M
	var rV, b, gm, gn, gp, rW, el, rX, b1, gq, gr, rY, rZ, r0, gs, em int32
	var a3, r1, r2, c8, c9, gt, gu, gv, gw, b2, bA, gx, gy, gz, c, gA int32
	var gB, gC, gD, gE, en, a4, ak, da, d, n, j, o, r3, r4, r5, r6 int32
	var gF, gG, gH, db, t, gI, gJ, r7, gK, r8, r9, sa, sb, b3, eo, gL int32
	var gM, sc, gN, sd, se, sf, sg, sh, gO, si, gP, sj, b4, gQ, sk, gR int32
	var b5, gS, gT, gU, a5, sl, ep, bh, sm, gV, eq, gW, er, gX, sn, bi int32
	var F, H, gY, gZ, so, es, sp, b6, g0, g1, sq, sr, ss, g2, et, dc int32
	var g3, g4, st, eu, a6, su, sv, dd, de, g5, g6, g7, g8, b7, g9, bB int32
	var ha, x, hb, hc, hd, he, b8, df, hf, sw, sx, hg, hh, dg, hi, sy int32
	var hj, ev, hk, hl, b9, sz, sA, sB, sC, ew, hm, hn, sD, sE, sF, ca int32
	var ho, ex, hp, ey, hq, hr, I, hs, ht, ez, sG, eA, bC, hu, hv, hw int32
	var hx, hy, sH, hz, hA, sI, sJ, sK, sL, sM, hB, hC, G, hD, hE, cb int32
	var hF, hG, sN, sO, hH, dh, hI, sP, hJ, sQ, sR, sS, eB, di, hK, hL int32
	var hM, hN, hO, hP, hQ, hR, hS, cc, h, al, a7, f, dj, hT, hU, hV int32
	var hW, dk, hX, hY, dl, hZ, h0, a8, eC, h1, bD, h2, bE, h3, ay, p int32
	var h4, sT, eD, sU, cd, h5, h6, sV, sW, sX, h7, az, sY, h8, sZ, h9 int32
	var s0, s1, u, ia, ib, ic, s2, s3, s4, s5, id, s6, ie, eE, ig, eF int32
	var eG, ih, ii, eH, ij, s7, ce, ik, eI, eJ, il, s8, im, eK, bF, s9 int32
	var ta, tb, dm, eL, in, eM, io, tc, ip, eN, iq, td, ir, cf, eO, te int32
	var dn, is, it, tf, tg, do, iu, iv, iw, ix, iy, iz, cg, iA, th, iB int32
	var ti, iC, iD, tj, bG, dp, a9, iE, tk, eP, tl, ch, iF, iG, tm, tn int32
	var to, tp, tq, iH, bj, iI, iJ, tr, iK, iL, iM, iN, iO, iP, ts, eQ int32
	var tt, ci, iQ, iR, tu, tv, tw, tx, ty, iS, aA, tz, tA, eR, eS, iT int32
	var iU, iV, iW, iX, cj, bH, iY, k, iZ, i0, i1, i2, tB, bk, ba, i3 int32
	var tC, tD, i4, i5, dq, i6, tE, i7, eT, i8, i9, ck, tF, tG, tH, tI int32
	var tJ, eU, tK, ja, jb, tL, tM, tN, tO, dr, jc, eV, jd, eW, je, jf int32
	var cl, cm, jg, jh, tP, J, ji, jj, tQ, eX, bb, cn, jk, tR, tS, tT int32
	var jl, jm, jn, jo, jp, q, e, tU, jq, tV, jr, tW, js, jt, tX, tY int32
	var tZ, t0, ju, jv, t1, bl, jw, v, jx, t2, jy, t3, t4, t5, t6, co int32
	var eY, jz, jA, t7, jB, t8, t9, ua, ub, uc, jC, ud, jD, ue, cp, jE int32
	var uf, jF, ug, cq, jG, jH, uh, jI, ui, jJ, uj, uk, y, ul, cr, jK int32
	var um, eZ, un, cs, jL, jM, uo, up, uq, ur, us, jN, aB, ut, jO, uu int32
	var jP, uv, uw, aC, ux, jQ, jR, uy, uz, e0, e1, jS, jT, jU, jV, bI int32
	var ct, jW, jX, uA, uB, am, jY, jZ, j0, j1, uC, j2, uD, uE, j3, ds int32
	var j4, uF, j5, uG, uH, uI, uJ, j6, dt, uK, j7, j8, j9, ka, kb, kc int32
	var kd, ke, uL, kf, kg, kh, uM, e2, uN, cu, ki, kj, uO, uP, uQ, uR int32
	var uS, kk, aD, uT, uU, e3, e4, kl, km, kn, ko, cv, bJ, kp, kq, uV int32
	var uW, l, kr, ks, kt, ku, uX, bm, bn, kv, uY, uZ, kw, kx, du, ky int32
	var u0, kz, e5, kA, kB, cw, u1, u2, u3, u4, u5, e6, u6, kC, kD, u7 int32
	var u8, u9, va, dv, kE, e7, kF, kG, e8, kH, cx, cy, kI, kJ, vb, K int32
	var kK, kL, vc, e9, bo, cz, kM, vd, ve, vf, kN, kO, kP, kQ, kR, aE int32
	var D, kS, kT, kU, kV, vg, vh, kW, dw, kX, vi, kY, vj, vk, vl, vm int32
	var fa, dx, vn, kZ, k0, vo, k1, vp, k2, vq, vr, E, vs, fb, k3, vt int32
	var fc, vu, cA, k4, k5, vv, vw, vx, vy, vz, k6, aF, vA, k7, vB, k8 int32
	var vC, vD, aG, vE, k9, la, vF, vG, fd, fe, lb, lc, ld, le, bK, cB int32
	var lf, lg, vH, vI, an, lh, li, lj, lk, vJ, ll, vK, vL, lm, dy, ln int32
	var vM, lo, vN, vO, vP, vQ, lp, dz, vR, lq, lr, ls, lt, lu, lv, lw int32
	var lx, vS, ly, lz, lA, ff, fg, fh, lB, lC, lD, lE, lF, lG, lH, lI int32
	var lJ, lK, lL, lM, lN, lO, lP, lQ, vT, vU, lR, lS, vV, vW, vX, vY int32
	var lT, lU, lV, lW, lX, lY, dA, lZ, bp, vZ, l1, l2, l3, l4, l5, l6 int32
	var v0, v1, l7, dB, l8, v2, l9, v3, v4, v5, fi, dC, ma, mb, v6, mc int32
	var v7, md, v8, v9, z, cC, me, wa, fj, wb, cD, mf, mg, wc, wd, we int32
	var mh, aH, wf, mi, wg, mj, wh, wi, aI, mk, ml, wj, wk, fk, fl, mm int32
	var mn, mo, mp, cE, bL, mq, mr, wl, wm, ao, ms, mt, mu, mv, mw, wn int32
	var wo, mx, dD, my, wp, mz, wq, wr, ws, mA, dE, mB, mC, mD, mE, mF int32
	var mG, mH, mI, mJ, wt, fm, wu, cF, mK, mL, wv, ww, wx, mM, aJ, wy int32
	var wz, fn, fo, mN, mO, mP, mQ, bM, cG, mR, mS, wA, wB, A, mT, mU int32
	var mV, mW, bc, cH, mX, mY, mZ, wC, wD, m0, m1, dF, m2, wE, m3, fp int32
	var m4, m5, cI, wF, wG, wH, wI, fq, m6, m7, wJ, wK, wL, dG, m8, fr int32
	var m9, fs, na, nb, cJ, cK, nc, nd, L, dH, ne, nf, ng, wM, ft, bd int32
	var cL, nh, wN, wO, ni, nj, nk, nl, nm, Z, r, nn, no, np, nq, wP int32
	var fu, be, nr, wQ, ns, nt, nu, wR, wS, wT, wU, wV, nv, wW, wX, wY int32
	var nw, nx, wZ, w0, ny, dI, nz, w1, nA, w2, w3, w4, fv, dJ, nB, nC int32
	var w5, nD, w6, nE, w7, w8, aa, bN, nF, w9, fw, xa, cM, nG, nH, xb int32
	var xc, xd, nI, aK, xe, nJ, xf, nK, xg, xh, aL, nL, nM, nN, xi, xj int32
	var fx, fy, nO, nP, nQ, nR, cN, bO, nS, nT, xk, xl, bP, nU, nV, nW int32
	var nX, fz, xm, nY, nZ, n0, n1, n2, dK, dL, dM, dN, N, O, P, dO int32
	var n3, n4, n5, dP, n6, n7, n8, dQ, n9, oa, ob, dR, oc, od, oe, of int32
	var og, oh, oi, dS, dT, dU, oj, ok, ol, om, on, oo, op, oq, or, os int32
	var fA, ot, ou, ov, fB, xn, ow, ox, xo, xp, xq, oy, dV, dW, dX, dY int32
	var oz, oA, fC, fD, cO, cP, cQ, oB, oC, oD, oE, oF, oG, dZ, d0, d1 int32
	var d2, d3, d4, oH, oI, oJ, xr, fE, xs, fF, oK, oL, xt, xu, xv, fG int32
	var xw, fH, fI, fJ, fK, bq, br, bs, bt, bu, oM, oN, bQ, bR, bS, bT int32
	var fL, bU, bV, bW, fM, fN, fO, fP, oO, oP, oQ, oR, oS, oT, aM, aN int32
	var aO, aP, aQ, aR, aS, ab, ac, ad, ae, af, ag, ah, ai, aj, oU, d5 int32
	var oV, oW, oX, oY, oZ, o0, o1, o2, o3, s, i, Q, xx, xy, xz, xA int32
	var o4, o5, o6, cR, bv, o7, xB, o8, o9, pa, pb, pc, pd, B, pe, pf int32
	var pg, ph, pi, pj, xC, pk, xD, xE, pl, fQ, pm, pn, xF, fR, xG, cS int32
	var po, pp, xH, xI, xJ, pq, fS, bf, xK, xL, d6, d7, pr, ps, pt, pu int32
	var pv, cT, bX, pw, xM, xN, C, px, py, pz, pA, cU, bg, pB, xO, xP int32
	var pC, pD, d8, pE, xQ, pF, fT, pG, pH, cV, xR, xS, xT, xU, fU, pI int32
	var pJ, xV, xW, xX, cW, pK, fV, pL, fW, pM, pN, R, pO, pP, fX, xY int32
	var fY, bY, pQ, pR, pS, pT, pU, xZ, pV, pW, x0, x1, x2, pX, x3, x4 int32
	var fZ, pY, pZ, bw, p0, p1, f0, p2, p3, p4, x5, x6, cX, p5, p6, bZ int32
	var p7, p8, x7, p9, x8, qa, x9, ya, f1, bx, qb, qc, yb, f2, yc, cY int32
	var qd, qe, yd, ye, yf, qf, aT, yg, qg, yh, qh, yi, yj, aU, f3, qi int32
	var qj, yk, yl, d9, f4, qk, ql, qm, qn, qo, qp, cZ, qq, ym, yn, yo int32
	var ea, qr, qs, qt, qu, aV, ap, yp, yq, qv, eb, qw, yr, qx, ys, yt int32
	var yu, f5, ec, qy, qz, qA, qB, qC, qD, by, bz, ed, aq, ar, ee, qE int32
	var qF, qG, qH, qI, qJ, f6, f7, qK, qL, qM, f8, qN, qO, qP, qQ, qR int32
	var qS, qT, g, S, T, yv, yw, yx, yy, qU, qV, qW, b0, w, qX, qY int32
	var yz, qZ, yA, yB, yC, yD, c0, f9, q0, q1, yE, q2, yF, yG, yH, yI int32
	var yJ, q3, yK, q4, yL, c1, q5, yM, q6, ef, q7, q8, q9, ra, yN, ga int32
	var yO, c2, rb, rc, yP, yQ, yR, rd, gb, aW, yS, yT, re, eg, rf, yU int32
	var rg, yV, yW, yX, gc, eh, rh, ri, rj, rk, rl, rm, rn, ro, yY, yZ int32
	var y0, y1, y2, rp, y3, y4, gd, rq, rr, rs, as, at, au, av, aw, ax int32
	var ge, gf, gg, gh, gi, gj, gk, gl, aX, U, V, aY, aZ, W, X, Y int32
	var a0, a1, a2, ei, rt, ru, ej, rv, rw, ek, rx, ry, rz, rA, rB, rC int32
	var rD, rE, rF, rG, rH, rI, rJ, c3, rK, c4, c5, c6, c7, rL, rM, rN int32
	var rO, rP, rQ, rR, rS, rT, rU int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sC, sF, sK, tg, tI, tN, u4, u9, vX, wI, wL, wV, xq, xv, xU, xX
	_, _ = x2, y2
	rV = m.G0
	b = rV - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gm {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gm + 1
db:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gn
	gp = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[174])))
	el = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[175])))
	rX = *(*int32)(unsafe.Add(a, uint32(el)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, rW, el, rX)
	a = m.M
	if b1 == gn {
		goto dc
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gq {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = gq + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b1
	a3 = b1
de:
	r1 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	r2 = m.G43
	if r1 == r2 {
		goto df
	}
	b2 = a3
	bA = 0
	gx = -2147483648
	gy = b + 268
dg:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bA
	c = Fn7958(m, b2, gy, gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = c
	if bA == gz {
		goto M
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gA {
		goto M
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gB
	if gB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
M:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gD {
		goto aT
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gE
	if gE != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	if c != 0 {
		goto dh
	}
	en = gC
aU:
	a4 = 0
	aX = l0
	U = a4
	V = en
	aY = a4
	aZ = 1893
	W = a4
	X = a4
	Y = a4
	a0 = a4
	a1 = a4
	a2 = a4
d:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if ei == 0 {
		goto N
	}
	rt = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < rt {
		goto N
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = ru
	if ru != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
N:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ej == 0 {
		goto O
	}
	rv = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < rv {
		goto O
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = rw
	if rw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
O:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ek == 0 {
		goto P
	}
	rx = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < rx {
		goto P
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = ry
	if ry != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
P:
	if U == 0 {
		goto Q
	}
	rz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < rz {
		goto Q
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = rA
	if rA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	if Y == 0 {
		goto R
	}
	rB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < rB {
		goto R
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = rC
	if rC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
R:
	if X == 0 {
		goto S
	}
	rD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < rD {
		goto S
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = rE
	if rE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
S:
	if W == 0 {
		goto T
	}
	rF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < rF {
		goto T
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = rG
	if rG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	if V == 0 {
		goto U
	}
	rH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < rH {
		goto U
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = rI
	if rI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	rJ = m.G1
	Fn7966(m, rJ+6657, aZ, rJ+1698)
	a = m.M
	c3 = aX
	rK = 0
	c4 = aY
	c5 = a0
	c6 = a1
	c7 = a2
di:
	if c4 == 0 {
		goto V
	}
	rL = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < rL {
		goto V
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = rM
	if rM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
V:
	if c7 == 0 {
		goto W
	}
	rN = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < rN {
		goto W
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = rO
	if rO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
W:
	if c6 == 0 {
		goto X
	}
	rP = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < rP {
		goto X
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = rQ
	if rQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
X:
	if c5 == 0 {
		goto Y
	}
	rR = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < rR {
		goto Y
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = rS
	if rS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
Y:
	if c3 == 0 {
		goto Z
	}
	rT = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < rT {
		goto Z
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = rU
	if rU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
Z:
	m.G0 = b + 288
	return rK
dh:
	ak = b + 268
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = da
	d = l0
	n = da
	j = da
	o = da
aa:
	r3 = m.G31
	if d == r3 {
		goto aV
	}
	r4 = m.G30
	if d == r4 {
		goto aV
	}
	r5 = m.G5
	if d != r5 {
		goto dj
	}
aV:
	r6 = m.G31
	gH = base.B2i32(d == r6)
dk:
	if gH == 0 {
		goto aW
	}
	db = 0
	t = Fn8133(m, d, db, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = t
	gI = 1894
	if t == db {
		as = d
		at = db
		au = gI
		av = n
		aw = j
		ax = o
		goto a
	}
	gJ = 0
	r7 = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[176])))
	if t == gK {
		b5 = gJ
		goto r
	}
	r8 = m.G5
	if t != r8 {
		goto dl
	}
	b5 = 1
r:
	gS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gS {
		goto aX
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gT
	if gT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aX:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gU
	if b5 == gU {
		goto aW
	}
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	sl = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	ep = sl
dm:
	bh = *(*int32)(unsafe.Add(a, uint32(ep)))
	if bh == 0 {
		goto dn
	}
	sm = m.G5
	if bh != sm {
		goto do
	}
dn:
	gV = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	if gV != 0 {
		ep = gV
		goto dm
	}
	eq = 0
	bi = eq
	F = eq
	H = eq
dp:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gY
	gZ = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[174])))
	es = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[177])))
	sp = *(*int32)(unsafe.Add(a, uint32(es)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, so, es, sp)
	a = m.M
	if b6 == gY {
		goto dq
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g0 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = g0 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b6
	a6 = b6
ds:
	su = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	sv = m.G43
	if su == sv {
		goto dt
	}
	b7 = a6
	g9 = -2147483647
	bB = 0
	ha = ak
du:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bB
	x = Fn7958(m, b7, ha, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = x
	if bB == 0 {
		goto ab
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hb {
		goto ab
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hc
	if hc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	hd = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hd {
		goto aY
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = he
	if he != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aY:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b8
	df = 1896
	if x == b8 {
		cc = b8
		goto m
	}
	hf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sw = m.G21
	if hf == sw {
		goto dv
	}
	sx = m.G20
	if hf != sx {
		goto dw
	}
	hg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if hg != 2 {
		b9 = hg
		goto aZ
	}
	hh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hi {
		hj = hh
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hi + 1
	sy = *(*int32)(unsafe.Add(a, uint32(x)+12))
	hj = sy
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dg
	ev = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < hk {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = hk + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ev
	ey = dg
a0:
	hq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hq {
		goto a1
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hr
	if hr != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	G = ey
ac:
	if o == 0 {
		goto ad
	}
	hD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hD {
		goto ad
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hE
	if hE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(b)+276))
	hF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hF {
		goto a2
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hG
	if hG != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	sN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sO = m.G20
	if sN != sO {
		goto dz
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hH <= dh {
		goto a3
	}
	if dh <= hH>>1 {
		goto a3
	}
	hI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hI {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hI + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dh + 1
	sP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sP+dh<<2))) = G
s:
	if F == 0 {
		goto ae
	}
	hM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hM {
		goto ae
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hN
	if hN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	if bi == 0 {
		goto af
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hO {
		goto af
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hP
	if hP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
af:
	if H == 0 {
		s = cb
		i = j
		Q = G
		goto h
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hQ {
		s = cb
		i = j
		Q = G
		goto h
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hR
	if hR != 0 {
		s = cb
		i = j
		Q = G
		goto h
	}
	o1 = cb
	o2 = j
	o3 = G
dB:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	s = o1
	i = o2
	Q = o3
h:
	xx = m.G31
	if s == xx {
		goto a4
	}
	xy = m.G30
	if s == xy {
		goto a4
	}
	xz = m.G5
	if s != xz {
		goto dC
	}
a4:
	xA = m.G31
	o6 = base.B2i32(s == xA)
dD:
	if o6 == 0 {
		goto a5
	}
	cR = 0
	bv = Fn8133(m, s, cR, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bv
	o7 = 1923
	if bv == cR {
		f6 = cR
		f7 = o7
		goto a6
	}
	xB = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[178])))
	if bv != o8 {
		goto dE
	}
	pb = 1
dF:
	pc = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pc {
		goto a7
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = pd
	if pd != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if pb != 0 {
		goto a5
	}
	B = Fn8133(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = B
	if B != 0 {
		goto dG
	}
	f6 = cR
	f7 = 1926
a6:
	qK = f6
	qL = f7
	qM = 0
dH:
	f8 = 0
	qN = f8
	qO = qK
	qP = qL
	qQ = qM
	qR = f8
	qS = f8
	qT = n
dI:
	aX = s
	U = qN
	V = qO
	aY = c
	aZ = qP
	W = qQ
	X = qR
	Y = qS
	a0 = qT
	a1 = i
	a2 = Q
	goto d
dc:
	gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if gr == 0 {
		goto a8
	}
	rY = m.G11
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	r0 = m.Env.PyErr_GivenExceptionMatches(m, gr, rZ)
	a = m.M
	if r0 != 0 {
		goto dJ
	}
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gs
	en = gs
	goto aU
a8:
	em = Fn7969(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = em
	if em != 0 {
		a3 = em
		goto de
	}
	en = 0
	goto aU
dJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
df:
	c8 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gt {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gt + 1
dK:
	gu = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gu {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gu + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c9
	gv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gv {
		goto a9
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gw
	if gw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a9:
	b2 = c9
	bA = c8
	gx = 1
	gy = b + 264
	goto dg
ag:
	gl = 0
	aX = ge
	U = gl
	V = gf
	aY = c
	aZ = gg
	W = gh
	X = gl
	Y = gl
	a0 = gi
	a1 = gj
	a2 = gk
	goto d
a:
	ge = as
	gf = at
	gg = au
	gh = 0
	gi = av
	gj = aw
	gk = ax
	goto ag
dM:
	ge = g
	gf = 0
	gg = 1933
	gh = rs
	gi = S
	gj = i
	gk = T
	goto ag
dj:
	gF = 0
	gG = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if gF <= gG {
		gH = gG
		goto dk
	}
	as = d
	at = gF
	au = 1894
	av = n
	aw = j
	ax = o
	goto a
f:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if dj == 0 {
		goto ah
	}
	hT = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < hT {
		goto ah
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = hU
	if hU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
ah:
	if al == 0 {
		goto ai
	}
	hV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hV {
		goto ai
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hW
	if hW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ai:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dk == 0 {
		goto aj
	}
	hX = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < hX {
		goto aj
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = hY
	if hY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
aj:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dl == 0 {
		goto ak
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hZ {
		goto ak
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = h0
	if h0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+88)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a8
	if a8 != 0 {
		goto dN
	}
	h1 = 0
	ay = h1
	p = h1
al:
	h4 = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[174])))
	eD = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[179])))
	sU = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, sT, eD, sU)
	a = m.M
	if cd == 0 {
		goto dO
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < h5 {
		az = cd
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = h5 + 1
	az = cd
ba:
	sY = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[180])))
	sZ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(sZ)+72))
	if h9 == 0 {
		goto dP
	}
	s0 = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, az, h8)
	a = m.M
	u = s0
dQ:
	if u != 0 {
		goto dR
	}
	ia = 0
	bq = az
	br = ia
	bs = 1898
	bt = ia
	bu = j
i:
	oM = 0
	aM = bq
	aN = br
	aO = bs
	aP = bt
	aQ = oM
	aR = oM
	aS = bu
e:
	ab = h
	ac = aM
	ad = aN
	ae = aO
	af = aP
	ag = aQ
	ah = aR
	ai = aS
	aj = f
g:
	oU = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	d5 = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = bi
	if d5 == 0 {
		goto am
	}
	oV = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < oV {
		goto am
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = oW
	if oW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
am:
	if F == 0 {
		goto an
	}
	oX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < oX {
		goto an
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = oY
	if oY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	if H == 0 {
		aX = ab
		U = ac
		V = ad
		aY = c
		aZ = ae
		W = af
		X = ag
		Y = ah
		a0 = n
		a1 = ai
		a2 = aj
		goto d
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < oZ {
		aX = ab
		U = ac
		V = ad
		aY = c
		aZ = ae
		W = af
		X = ag
		Y = ah
		a0 = n
		a1 = ai
		a2 = aj
		goto d
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = o0
	if o0 != 0 {
		aX = ab
		U = ac
		V = ad
		aY = c
		aZ = ae
		W = af
		X = ag
		Y = ah
		a0 = n
		a1 = ai
		a2 = aj
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	aX = ab
	U = ac
	V = ad
	aY = c
	aZ = ae
	W = af
	X = ag
	Y = ah
	a0 = n
	a1 = ai
	a2 = aj
	goto d
aW:
	dc = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dc
	if dc != 0 {
		goto dS
	}
	as = d
	at = 0
	au = 1935
	av = n
	aw = j
	ax = o
	goto a
dl:
	r9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	sa = m.G17
	if r9 != sa {
		goto dT
	}
	sb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if sb != 1 {
		goto dU
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eo = b3 & 32
	gL = int32(uint32(b3)>>2) & 7
	if gL == 1 {
		goto dV
	}
	if gL != 2 {
		goto dW
	}
	if eo == 0 {
		goto dX
	}
	if b3&64 != 0 {
		goto dY
	}
	gM = 28
dZ:
	sc = int32(*(*uint16)(unsafe.Add(a, uint32(t+gM))))
	b4 = sc
t:
	if b4 == 59 {
		b5 = gJ
		goto r
	}
dU:
	b5 = 1
	goto r
dT:
	gQ = 0
	sk = m.Env.PyObject_RichCompare(m, t, gK, int32(3))
	a = m.M
	gR = Fn8148(m, sk)
	a = m.M
	if gR < gQ {
		as = d
		at = gQ
		au = gI
		av = n
		aw = j
		ax = o
		goto a
	}
	b5 = gR
	goto r
dW:
	if eo == 0 {
		goto d0
	}
	if b3&64 != 0 {
		goto d1
	}
	gO = 28
d2:
	gP = t + gO
d3:
	sj = *(*int32)(unsafe.Add(a, uint32(gP)))
	b4 = sj
	goto t
dX:
	sg = *(*int32)(unsafe.Add(a, uint32(t)+28))
	sh = int32(*(*uint16)(unsafe.Add(a, uint32(sg))))
	b4 = sh
	goto t
dV:
	if eo == 0 {
		goto d4
	}
	if b3&64 != 0 {
		goto d5
	}
	gN = 28
d6:
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(t+gN))))
	b4 = sd
	goto t
dY:
	gM = 20
	goto dZ
d4:
	se = *(*int32)(unsafe.Add(a, uint32(t)+28))
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(se))))
	b4 = sf
	goto t
d5:
	gN = 20
	goto d6
d0:
	si = *(*int32)(unsafe.Add(a, uint32(t)+28))
	gP = si
	goto d3
d1:
	gO = 20
	goto d2
do:
	gW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gW {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gW + 1
d7:
	er = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < gX {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = gX + 1
d8:
	sn = m.Env.PyException_GetTraceback(m, bh)
	a = m.M
	bi = bh
	F = er
	H = sn
	goto dp
dq:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto bb
	}
	sq = m.G11
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = m.Env.PyErr_GivenExceptionMatches(m, g1, sr)
	a = m.M
	if ss != 0 {
		goto d9
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g2
	h = d
	al = g2
	a7 = 1896
	f = o
	goto f
bb:
	et = Fn7969(m, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = et
	if et != 0 {
		a6 = et
		goto ds
	}
	h = d
	al = 0
	a7 = 1896
	f = o
	goto f
d9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
dS:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g3 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g3 + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(dc)+16)) = c
	g4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g4 {
		eu = dc
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g4 + 1
	st = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eu = st
eb:
	*(*int32)(unsafe.Add(a, uint32(eu)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	c3 = d
	rK = eu
	c4 = c
	c5 = n
	c6 = j
	c7 = o
	goto di
dt:
	dd = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < g5 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = g5 + 1
ec:
	g6 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < g6 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = g6 + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = de
	g7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < g7 {
		goto bc
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = g8
	if g8 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bc:
	b7 = de
	g9 = 2
	bB = dd
	ha = b + 264
	goto du
m:
	h = d
	al = cc
	a7 = df
	f = o
	goto f
dw:
	I = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if I == 0 {
		cc = b8
		goto m
	}
	hs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hs {
		goto bd
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ht
	if ht != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bd:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ez
	sG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(sG)+112))
	bC = m.T0[eA].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bC
	if bC == ez {
		hv = ez
		goto ee
	}
	hu = m.T0[eA].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hu
	if hu != 0 {
		goto ef
	}
	hv = 1
ee:
	hw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hw {
		goto be
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hx
	if hx != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
be:
	hy = 0
	sH = Fn8220(m)
	a = m.M
	if sH != 0 {
		cc = hy
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hv
	hz = m.G1
	if bC != 0 {
		goto eg
	}
	hA = 24710
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hz + hA
	sI = m.G25
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_Format(m, sJ, hz+49421, b+256)
	a = m.M
	h = d
	al = hy
	a7 = df
	f = o
	goto f
ei:
	ca = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ca
	ho = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ho {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ho + 1
ej:
	ex = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ex
	hp = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < hp {
		ey = ca
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = hp + 1
	ey = ca
	goto a0
aZ:
	if b9 < 3 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 2
	sz = m.G1
	sA = m.G25
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	sC = m.Env.PyErr_Format(m, sB, sz+98363, b+224)
	a = m.M
	h = d
	al = b8
	a7 = df
	f = o
	goto f
dv:
	hl = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if hl == 2 {
		goto ei
	}
	b9 = hl
	goto aZ
ek:
	ew = 0
	if b9 < ew {
		cc = ew
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b9
	hm = m.G1
	if b9 == 1 {
		goto el
	}
	hn = 24710
em:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hm + hn
	sD = m.G25
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_Format(m, sE, hm+49421, b+240)
	a = m.M
	cc = ew
	goto m
el:
	hn = 98896
	goto em
ef:
	sL = m.T0[eA].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	sM = Fn8223(m, sL, 2)
	a = m.M
	if 0 <= sM {
		goto en
	}
	h = d
	al = I
	a7 = df
	f = o
	goto f
eg:
	hA = 98896
	goto eh
en:
	hB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hB {
		G = bC
		goto ac
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hC
	if hC != 0 {
		G = bC
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	G = bC
	goto ac
bf:
	h = cb
	al = hS
	a7 = 1897
	f = G
	goto f
dz:
	sR = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	eB = 0
	di = m.Env.PyObject_VectorcallMethod(m, sS, b+264, int32(-2147483646), eB)
	a = m.M
	if di == eB {
		hS = eB
		goto bf
	}
	hK = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hK {
		goto s
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = hL
	if hL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	goto s
a3:
	hJ = 0
	sQ = m.Env.PyList_Append(m, c, G)
	a = m.M
	if hJ <= sQ {
		goto s
	}
	hS = hJ
	goto bf
dN:
	bD = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bD
	h2 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < h2 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = h2 + 1
eo:
	bE = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bE
	if bE == 0 {
		ay = 0
		p = bD
		goto al
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < h3 {
		ay = bE
		p = bD
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = h3 + 1
	ay = bE
	p = bD
	goto al
bg:
	oT = 0
	aM = oT
	aN = oO
	aO = oP
	aP = oQ
	aQ = oR
	aR = oT
	aS = oS
	goto e
ao:
	oO = fM
	oP = fN
	oQ = fO
	oR = 0
	oS = fP
	goto bg
j:
	fM = bU
	fN = bV
	fO = 0
	fP = bW
	goto ao
bh:
	bU = 0
	bV = 1898
	bW = j
	goto j
dO:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 == 0 {
		goto ep
	}
	sV = m.G11
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = m.Env.PyErr_GivenExceptionMatches(m, h6, sW)
	a = m.M
	if sX == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ep:
	h7 = Fn7969(m, eD)
	a = m.M
	if h7 == 0 {
		goto bh
	}
	az = h7
	goto ba
dP:
	s1 = m.Env.PyObject_GetAttr(m, az, h8)
	a = m.M
	u = s1
	goto dQ
k:
	fL = 0
	aM = fL
	aN = bQ
	aO = bR
	aP = fL
	aQ = fL
	aR = bS
	aS = bT
	goto e
bi:
	bU = 0
	bV = 1901
	bW = oN
	goto j
dR:
	ib = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ib {
		goto bj
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ic
	if ic != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bj:
	if p == u {
		dn = 1
		goto ap
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+84))
	if -1 < s3 {
		goto aq
	}
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if s4&64 == 0 {
		goto aq
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	id = *(*int32)(unsafe.Add(a, uint32(s5)+84))
	if -1 < id {
		goto bk
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if s6&64 == 0 {
		goto bk
	}
	ie = 1
	if p == u {
		ce = ie
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if eE == 0 {
		goto eq
	}
	ig = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	if 1 <= ig {
		goto er
	}
	ik = 0
es:
	dn = ik
ap:
	is = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < is {
		goto bl
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = it
	if it != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bl:
	if a8 == 0 {
		goto bm
	}
	tf = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if tf == ay {
		goto bm
	}
	tg = m.Env.PyException_SetTraceback(m, a8, ay)
	a = m.M
bm:
	do = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	*(*int32)(unsafe.Add(a, uint32(a5)+88)) = a8
	if do == 0 {
		goto ar
	}
	iu = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < iu {
		goto ar
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = iv
	if iv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ar:
	if p == 0 {
		goto as
	}
	iw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iw {
		goto as
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ix
	if ix != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
as:
	if ay == 0 {
		goto at
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iy {
		goto at
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iz
	if iz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cg
	if dn == cg {
		bU = cg
		bV = a7
		bW = j
		goto j
	}
	iA = m.G1
	Fn7966(m, iA+6657, a7, iA+1698)
	a = m.M
	Fn8126(m, a5, b+280, b+276, b+284)
	a = m.M
	th = m.G5
	iB = *(*int32)(unsafe.Add(a, uint32(th)))
	if 1073741823 < iB {
		goto et
	}
	ti = m.G5
	*(*int32)(unsafe.Add(a, uint32(ti))) = iB + 1
et:
	if j == 0 {
		goto au
	}
	iC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iC {
		goto au
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iD
	if iD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
au:
	tj = m.G5
	bG = 0
	dp = 1900
	a9 = Fn8133(m, h, bG, bG)
	a = m.M
	if a9 == bG {
		bU = bG
		bV = dp
		bW = tj
		goto j
	}
	iE = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[174])))
	eP = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[182])))
	tl = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, tk, eP, tl)
	a = m.M
	if ch == 0 {
		goto eu
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iF {
		bj = ch
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = iF + 1
	bj = ch
bn:
	iI = 0
	iJ = m.Env.PySequence_Contains(m, bj, a9)
	a = m.M
	tr = m.G5
	if iI <= iJ {
		goto ev
	}
	iK = 0
	aM = bj
	aN = iI
	aO = dp
	aP = iK
	aQ = iK
	aR = a9
	aS = tr
	goto e
aq:
	te = m.Env.PyErr_GivenExceptionMatches(m, p, u)
	a = m.M
	dn = te
	goto ap
bk:
	if id&67108864 == 0 {
		goto aq
	}
	eI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= eI {
		goto ew
	}
	eO = 0
bo:
	dn = eO
	goto ap
n:
	ik = ce
	goto es
eq:
	eH = p
ex:
	if eH == 0 {
		goto ey
	}
	ij = *(*int32)(unsafe.Add(a, uint32(eH)+128))
	if ij != u {
		eH = ij
		goto ex
	}
	ce = ie
	goto n
er:
	eF = eE + 16
	eG = ig + -1
ez:
	ih = *(*int32)(unsafe.Add(a, uint32(eF)))
	ii = base.B2i32(ih == u)
	if ih == u {
		ce = ii
		goto n
	}
	if eG != 0 {
		eF = eF + 4
		eG = eG + -1
		goto ez
	}
	ce = ii
	goto n
ey:
	s7 = m.G14
	ce = base.B2i32(u == s7)
	goto n
ew:
	eJ = u + 16
	il = eI
eA:
	s8 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if p == s8 {
		goto eB
	}
	im = il + -1
	if im != 0 {
		eJ = eJ + 4
		il = im
		goto eA
	}
	eK = 0
eC:
	bF = *(*int32)(unsafe.Add(a, uint32(u+16+eK<<2)))
	s9 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+84))
	if -1 < ta {
		goto o
	}
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+87)))
	if tb&64 == 0 {
		goto o
	}
	dm = 1
	if p == bF {
		cf = dm
		goto p
	}
	eL = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if eL == 0 {
		goto eD
	}
	in = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	if in < 1 {
		goto o
	}
	eM = eL + 16
	io = in
eE:
	tc = *(*int32)(unsafe.Add(a, uint32(eM)))
	if tc == bF {
		cf = dm
		goto p
	}
	ip = io + -1
	if ip == 0 {
		goto o
	}
	eM = eM + 4
	io = ip
	goto eE
eB:
	eO = 1
	goto bo
p:
	eO = cf
	goto bo
eF:
	cf = 0
	goto p
o:
	ir = eK + 1
	if ir != eI {
		eK = ir
		goto eC
	}
	goto eF
eD:
	eN = p
eG:
	if eN == 0 {
		goto eH
	}
	iq = *(*int32)(unsafe.Add(a, uint32(eN)+128))
	if iq != bF {
		eN = iq
		goto eG
	}
	cf = dm
	goto p
eH:
	td = m.G14
	if bF == td {
		cf = dm
		goto p
	}
	goto o
eu:
	iG = m.Env.PyErr_Occurred(m)
	a = m.M
	if iG == 0 {
		goto eI
	}
	tm = m.G11
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = m.G5
	tp = m.Env.PyErr_GivenExceptionMatches(m, iG, tn)
	a = m.M
	if tp == 0 {
		bQ = bG
		bR = dp
		bS = a9
		bT = to
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eI:
	tq = m.G5
	iH = Fn7969(m, eP)
	a = m.M
	if iH == 0 {
		bQ = bG
		bR = dp
		bS = a9
		bT = tq
		goto k
	}
	bj = iH
	goto bn
ev:
	iL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iL {
		goto bp
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iM
	if iM != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bp:
	iN = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iN {
		goto bq
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iO
	if iO != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bq:
	if iJ != 1 {
		goto eJ
	}
	iP = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[174])))
	eQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[183])))
	tt = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, ts, eQ, tt)
	a = m.M
	if ci == 0 {
		goto eK
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iQ {
		aA = ci
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = iQ + 1
	aA = ci
br:
	tz = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	tA = m.G43
	if tz == tA {
		goto eL
	}
	iX = -2147483647
	cj = aA
	bH = 0
	iY = ak
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bH
	k = Fn7958(m, cj, iY, iX)
	a = m.M
	if bH == 0 {
		goto av
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iZ {
		goto av
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = i0
	if i0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
av:
	i1 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < i1 {
		goto bs
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = i2
	if i2 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bs:
	tB = m.G5
	bk = 0
	ba = 1901
	if k == bk {
		bU = bk
		bV = ba
		bW = tB
		goto j
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	tC = m.G21
	if i3 == tC {
		goto eN
	}
	tD = m.G20
	if i3 != tD {
		goto eO
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if i4 != 2 {
		ck = i4
		goto bt
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < i6 {
		i7 = i5
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = i6 + 1
	tE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	i7 = tE
eP:
	eT = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if i8 <= 1073741823 {
		eW = eT
		je = i8
		jf = dq
		goto bu
	}
	cl = eT
	cm = dq
bv:
	jg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jg {
		q = cl
		e = cm
		goto u
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jh
	if jh == 0 {
		jn = k
		jo = cl
		jp = cm
		goto bw
	}
	q = cl
	e = cm
u:
	tU = m.G5
	jq = *(*int32)(unsafe.Add(a, uint32(tU)))
	if 1073741823 < jq {
		goto bx
	}
	tV = m.G5
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(tV))) = jr
	if jr != 0 {
		goto bx
	}
	tW = m.G5
	m.Env.X_Py_Dealloc(m, tW)
	a = m.M
bx:
	js = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < js {
		goto by
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jt
	if jt != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
by:
	tX = m.G31
	if q == tX {
		goto bz
	}
	tY = m.G30
	if q == tY {
		goto bz
	}
	tZ = m.G5
	if q != tZ {
		goto eQ
	}
bz:
	t0 = m.G31
	lY = base.B2i32(q == t0)
eR:
	if lY == 0 {
		goto eS
	}
	dA = 0
	lZ = 1902
	bp = Fn8133(m, q, dA, dA)
	a = m.M
	if bp == dA {
		fC = lZ
		fD = dA
		goto aw
	}
	vZ = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[178])))
	if bp != l1 {
		goto eT
	}
	l4 = 0
eU:
	l5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < l5 {
		goto bA
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = l6
	if l6 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bA:
	if l4 != 0 {
		goto eV
	}
eS:
	v0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v1 = m.G20
	if v0 != v1 {
		goto eW
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l7 <= dB {
		goto bB
	}
	if dB <= l7>>1 {
		goto bB
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l8 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l8 + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dB + 1
	v2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(v2+dB<<2))) = e
v:
	v6 = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[184])))
	v7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	md = *(*int32)(unsafe.Add(a, uint32(v7)+72))
	if md == 0 {
		goto eY
	}
	v8 = m.T0[md].(func(*base.Module, int32, int32) int32)(m, c, mc)
	a = m.M
	z = v8
eZ:
	cC = 1904
	if z == 0 {
		mX = bk
		mY = cC
		goto bC
	}
	me = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[174])))
	fj = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[179])))
	wb = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, wa, fj, wb)
	a = m.M
	if cD == 0 {
		goto e0
	}
	mf = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < mf {
		aH = cD
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = mf + 1
	aH = cD
bD:
	wf = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[185])))
	wg = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(wg)+72))
	if mj == 0 {
		goto e1
	}
	wh = m.T0[mj].(func(*base.Module, int32, int32) int32)(m, aH, mi)
	a = m.M
	aI = wh
e2:
	if aI == 0 {
		dV = z
		dW = bk
		dX = cC
		dY = aH
		goto ax
	}
	mk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mk {
		goto bE
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ml
	if ml != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bE:
	wj = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	wk = m.G43
	if wj == wk {
		goto e3
	}
	cE = aI
	bL = 0
	mq = ak
	mr = -2147483647
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bL
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = wm
	ao = Fn7958(m, cE, mq, mr)
	a = m.M
	if bL == 0 {
		goto ay
	}
	ms = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ms {
		goto ay
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = mt
	if mt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ay:
	mu = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < mu {
		goto bF
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = mv
	if mv != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bF:
	if ao != 0 {
		goto e5
	}
	mw = 0
	dV = z
	dW = mw
	dX = cC
	dY = mw
ax:
	oz = 0
	dZ = dV
	d0 = dW
	d1 = dX
	d2 = dY
	d3 = oz
	d4 = oz
az:
	ab = q
	ac = dZ
	ad = d0
	ae = d1
	af = d2
	ag = d3
	ah = d4
	ai = e
	aj = f
	goto g
aA:
	bq = fH
	br = fI
	bs = fJ
	bt = 0
	bu = fK
	goto i
bG:
	oI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < oI {
		goto bH
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = oJ
	if oJ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bH:
	xr = m.G5
	fE = 0
	xs = Fn8220(m)
	a = m.M
	if xs == fE {
		goto e6
	}
	fF = 0
	aM = fF
	aN = fE
	aO = ba
	aP = fF
	aQ = bb
	aR = fF
	aS = xr
	goto e
bI:
	dZ = 0
	d0 = oC
	d1 = oD
	d2 = oE
	d3 = oF
	d4 = oG
	goto az
q:
	oB = 0
	oC = cO
	oD = cP
	oE = cQ
	oF = oB
	oG = oB
	goto bI
aw:
	cO = 0
	cP = fC
	cQ = fD
	goto q
bJ:
	fC = 1903
	fD = oA
	goto aw
bK:
	dV = z
	dW = bk
	dX = cC
	dY = 0
	goto ax
bL:
	oy = 0
	cO = oy
	cP = 1907
	cQ = oy
	goto q
bM:
	ou = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ou {
		goto bN
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ov
	if ov != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bN:
	fB = 0
	xn = Fn8220(m)
	a = m.M
	if xn == fB {
		goto e7
	}
	cO = bd
	cP = cH
	cQ = fB
	goto q
bO:
	fA = 0
	ab = Z
	ac = fA
	ad = oq
	ae = or
	af = os
	ag = fA
	ah = fA
	ai = e
	aj = r
	goto g
bP:
	oq = bc
	or = op
	os = 0
	goto bO
bQ:
	oq = 0
	or = 1910
	os = oo
	goto bO
bR:
	on = 0
	ab = Z
	ac = on
	ad = oj
	ae = ok
	af = ol
	ag = on
	ah = om
	ai = e
	aj = r
	goto g
w:
	oj = dS
	ok = dT
	ol = 0
	om = dU
	goto bR
b:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dO == 0 {
		goto aB
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < n3 {
		goto aB
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = n4
	if n4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
aB:
	n5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = n5
	dP = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dP == n5 {
		goto aC
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < n6 {
		goto aC
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = n7
	if n7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
aC:
	n8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = n8
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if dQ == n8 {
		goto aD
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < n9 {
		goto aD
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = oa
	if oa != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aD:
	ob = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	dR = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = bi
	oc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = oc
	if dR == oc {
		goto aE
	}
	od = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < od {
		goto aE
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = oe
	if oe != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aE:
	if F == 0 {
		goto aF
	}
	of = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < of {
		goto aF
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = og
	if og != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	if H == 0 {
		s = N
		i = O
		Q = P
		goto h
	}
	oh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < oh {
		s = N
		i = O
		Q = P
		goto h
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = oi
	if oi == 0 {
		o1 = N
		o2 = O
		o3 = P
		goto dB
	}
	s = N
	i = O
	Q = P
	goto h
x:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	N = dK
	O = dL
	P = dM
	goto b
eJ:
	t1 = m.G5
	bl = 0
	jw = 1913
	v = Fn8133(m, h, bl, bl)
	a = m.M
	if v == bl {
		lW = jw
		lX = t1
		goto bS
	}
	jx = 1
	t2 = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[187])))
	if v == jy {
		cq = jx
		goto y
	}
	t3 = m.G5
	if v != t3 {
		goto e8
	}
	cq = 0
y:
	jG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jG {
		goto bT
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jH
	if jH != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bT:
	if cq == 0 {
		goto e9
	}
	uh = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[184])))
	ui = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(ui)+72))
	if jJ == 0 {
		goto fa
	}
	uj = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, c, jI)
	a = m.M
	y = uj
fb:
	ul = m.G5
	cr = 1914
	if y == 0 {
		lW = cr
		lX = ul
		goto bS
	}
	jK = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[174])))
	eZ = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[179])))
	un = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, um, eZ, un)
	a = m.M
	if cs == 0 {
		goto fc
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jL {
		aB = cs
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = jL + 1
	aB = cs
bU:
	ut = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[185])))
	uu = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(uu)+72))
	if jP == 0 {
		goto fd
	}
	uv = m.T0[jP].(func(*base.Module, int32, int32) int32)(m, aB, jO)
	a = m.M
	aC = uv
fe:
	ux = m.G5
	if aC == 0 {
		bq = y
		br = aB
		bs = cr
		bt = bl
		bu = ux
		goto i
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jQ {
		goto bV
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jR
	if jR != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bV:
	uy = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	uz = m.G43
	if uy == uz {
		goto ff
	}
	bI = 0
	ct = aC
	jW = ak
	jX = -2147483647
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bI
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = uB
	am = Fn7958(m, ct, jW, jX)
	a = m.M
	if bI == 0 {
		goto aG
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jY {
		goto aG
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jZ
	if jZ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aG:
	j0 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < j0 {
		goto bW
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = j1
	if j1 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bW:
	uC = m.G5
	if am != 0 {
		goto fh
	}
	j2 = 0
	bq = y
	br = j2
	bs = cr
	bt = j2
	bu = uC
	goto i
eK:
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR == 0 {
		goto fi
	}
	tu = m.G11
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	tw = m.G5
	tx = m.Env.PyErr_GivenExceptionMatches(m, iR, tv)
	a = m.M
	if tx == 0 {
		oN = tw
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fi:
	ty = m.G5
	iS = Fn7969(m, eQ)
	a = m.M
	if iS == 0 {
		oN = ty
		goto bi
	}
	aA = iS
	goto br
eL:
	eR = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < iT {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = iT + 1
fj:
	iU = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < iU {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = iU + 1
fk:
	iV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iV {
		goto bX
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iW
	if iW != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bX:
	iX = 2
	cj = eR
	bH = eS
	iY = b + 264
	goto eM
bw:
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
	q = jo
	e = jp
	goto u
eO:
	tP = m.G5
	J = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if J == 0 {
		fH = k
		fI = bk
		fJ = ba
		fK = tP
		goto aA
	}
	ji = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ji {
		goto bY
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jj
	if jj != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bY:
	tQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(tQ)+112))
	bb = m.T0[eX].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bb != 0 {
		goto fl
	}
	oH = 0
	goto bG
bu:
	*(*int32)(unsafe.Add(a, uint32(eW))) = je + 1
	cl = eW
	cm = jf
	goto bv
fm:
	dr = *(*int32)(unsafe.Add(a, uint32(k)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < jc {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = jc + 1
fn:
	eV = *(*int32)(unsafe.Add(a, uint32(k)+20))
	jd = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741824 <= jd {
		cl = eV
		cm = dr
		goto bv
	}
	eW = eV
	je = jd
	jf = dr
	goto bu
bt:
	if ck < 3 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	tF = m.G1
	tG = m.G25
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	tI = m.Env.PyErr_Format(m, tH, tF+98363, b+128)
	a = m.M
	tJ = m.G5
	bq = k
	br = bk
	bs = ba
	bt = 0
	bu = tJ
	goto i
eN:
	i9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if i9 == 2 {
		goto fm
	}
	ck = i9
	goto bt
fo:
	eU = 0
	tK = m.G5
	if ck < eU {
		fH = k
		fI = eU
		fJ = ba
		fK = tK
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ck
	ja = m.G1
	if ck == 1 {
		goto fp
	}
	jb = 24710
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ja + jb
	tL = m.G25
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	tN = m.Env.PyErr_Format(m, tM, ja+49421, b+144)
	a = m.M
	tO = m.G5
	bq = k
	br = eU
	bs = ba
	bt = 0
	bu = tO
	goto i
fp:
	jb = 98896
	goto fq
fl:
	cn = m.T0[eX].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if cn == 0 {
		oH = 1
		goto bG
	}
	jk = 0
	tR = m.T0[eX].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	tS = Fn8223(m, tR, 2)
	a = m.M
	tT = m.G5
	if !(jk <= tS) {
		aM = jk
		aN = 0
		aO = ba
		aP = J
		aQ = bb
		aR = cn
		aS = tT
		goto e
	}
	jl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jl {
		q = cn
		e = bb
		goto u
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jm
	if jm != 0 {
		q = cn
		e = bb
		goto u
	}
	jn = J
	jo = cn
	jp = bb
	goto bw
eQ:
	ju = 0
	jv = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if ju <= jv {
		lY = jv
		goto eR
	}
	fC = 1902
	fD = ju
	goto aw
bS:
	fM = 0
	fN = lW
	fO = bl
	fP = lX
	goto ao
e8:
	t4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	t5 = m.G17
	if t4 != t5 {
		goto fr
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if t6 != 1 {
		goto fs
	}
	co = *(*int32)(unsafe.Add(a, uint32(v)+16))
	eY = co & 32
	jz = int32(uint32(co)>>2) & 7
	if jz == 1 {
		goto ft
	}
	if jz != 2 {
		goto fu
	}
	if eY == 0 {
		goto fv
	}
	if co&64 != 0 {
		goto fw
	}
	jA = 28
fx:
	t7 = int32(*(*uint16)(unsafe.Add(a, uint32(v+jA))))
	cp = t7
z:
	if cp == 44 {
		cq = jx
		goto y
	}
fs:
	cq = 0
	goto y
fr:
	jE = 0
	uf = m.Env.PyObject_RichCompare(m, v, jy, int32(2))
	a = m.M
	jF = Fn8148(m, uf)
	a = m.M
	ug = m.G5
	if jF < jE {
		fH = v
		fI = jE
		fJ = jw
		fK = ug
		goto aA
	}
	cq = jF
	goto y
fu:
	if eY == 0 {
		goto fy
	}
	if co&64 != 0 {
		goto fz
	}
	jC = 28
fA:
	jD = v + jC
fB:
	ue = *(*int32)(unsafe.Add(a, uint32(jD)))
	cp = ue
	goto z
fv:
	ub = *(*int32)(unsafe.Add(a, uint32(v)+28))
	uc = int32(*(*uint16)(unsafe.Add(a, uint32(ub))))
	cp = uc
	goto z
ft:
	if eY == 0 {
		goto fC
	}
	if co&64 != 0 {
		goto fD
	}
	jB = 28
fE:
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(v+jB))))
	cp = t8
	goto z
fw:
	jA = 20
	goto fx
fC:
	t9 = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(t9))))
	cp = ua
	goto z
fD:
	jB = 20
	goto fE
fy:
	ud = *(*int32)(unsafe.Add(a, uint32(v)+28))
	jD = ud
	goto fB
fz:
	jC = 20
	goto fA
bZ:
	bq = y
	br = 0
	bs = cr
	bt = bl
	bu = lV
	goto i
e9:
	kh = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[174])))
	e2 = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[188])))
	uN = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, uM, e2, uN)
	a = m.M
	if cu == 0 {
		goto fF
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ki {
		aD = cu
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ki + 1
	aD = cu
b0:
	uT = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	uU = m.G43
	if uT == uU {
		goto fG
	}
	cv = aD
	bJ = 0
	kp = -2147483646
	kq = ak
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bJ
	uV = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = uW
	l = Fn7958(m, cv, kq, kp)
	a = m.M
	if bJ == 0 {
		goto aH
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kr {
		goto aH
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ks
	if ks != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aH:
	kt = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kt {
		goto b1
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = ku
	if ku != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
b1:
	uX = m.G5
	bm = 0
	bn = 1917
	if l == bm {
		bU = bm
		bV = bn
		bW = uX
		goto j
	}
	kv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	uY = m.G21
	if kv == uY {
		goto fI
	}
	uZ = m.G20
	if kv != uZ {
		goto fJ
	}
	kw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if kw != 2 {
		cw = kw
		goto b2
	}
	kx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	du = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < ky {
		kz = kx
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = ky + 1
	u0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	kz = u0
fK:
	e5 = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(e5)))
	if kA <= 1073741823 {
		kG = kA
		e8 = e5
		kH = du
		goto b3
	}
	cx = e5
	cy = du
b4:
	kI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kI {
		aE = cx
		D = cy
		goto A
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kJ
	if kJ == 0 {
		kP = cx
		kQ = l
		kR = cy
		goto b5
	}
	aE = cx
	D = cy
A:
	if f == 0 {
		goto aI
	}
	kS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kS {
		goto aI
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kT
	if kT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aI:
	kU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kU {
		goto b6
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kV
	if kV != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b6:
	vg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vh = m.G20
	if vg != vh {
		goto fL
	}
	kW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kW <= dw {
		goto b7
	}
	if dw <= kW>>1 {
		goto b7
	}
	kX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kX {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = kX + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dw + 1
	vi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(vi+dw<<2))) = D
B:
	vo = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[184])))
	vp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(vp)+72))
	if k2 == 0 {
		goto fN
	}
	vq = m.T0[k2].(func(*base.Module, int32, int32) int32)(m, c, k1)
	a = m.M
	E = vq
fO:
	vs = m.G5
	fb = 1921
	if E != 0 {
		goto fP
	}
	lD = bm
	lE = fb
	lF = 0
	lG = vs
fQ:
	lH = 0
	lI = lD
	lJ = lE
	lK = lF
	lL = lH
	lM = lH
	lN = lG
fR:
	ab = aE
	ac = 0
	ad = lI
	ae = lJ
	af = lK
	ag = lL
	ah = lM
	ai = lN
	aj = D
	goto g
fa:
	uk = m.Env.PyObject_GetAttr(m, c, jI)
	a = m.M
	y = uk
	goto fb
fc:
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM == 0 {
		goto fS
	}
	uo = m.G11
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	uq = m.G5
	ur = m.Env.PyErr_GivenExceptionMatches(m, jM, up)
	a = m.M
	if ur == 0 {
		lV = uq
		goto bZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fS:
	us = m.G5
	jN = Fn7969(m, eZ)
	a = m.M
	if jN == 0 {
		lV = us
		goto bZ
	}
	aB = jN
	goto bU
fd:
	uw = m.Env.PyObject_GetAttr(m, aB, jO)
	a = m.M
	aC = uw
	goto fe
ff:
	e0 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	jS = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < jS {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = jS + 1
fT:
	jT = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < jT {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = jT + 1
fU:
	jU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jU {
		goto b8
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jV
	if jV != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b8:
	bI = e1
	ct = e0
	jW = b + 264
	jX = 2
	goto fg
fh:
	uD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	uE = m.G20
	if uD != uE {
		goto fV
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if j3 <= ds {
		goto b9
	}
	if ds <= j3>>1 {
		goto b9
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < j4 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = j4 + 1
fW:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ds + 1
	uF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(uF+ds<<2))) = am
C:
	kc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kc {
		goto ca
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kd
	if kd != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ca:
	ke = *(*int32)(unsafe.Add(a, uint32(am)))
	uL = m.G5
	if ke <= 1073741823 {
		goto fX
	}
	N = h
	O = uL
	P = f
	goto b
fY:
	ka = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ka {
		goto C
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = kb
	if kb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	goto C
cb:
	j9 = 0
	aM = y
	aN = j7
	aO = cr
	aP = j9
	aQ = j9
	aR = am
	aS = j8
	goto e
fV:
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = y
	j6 = 0
	dt = m.Env.PyObject_VectorcallMethod(m, uJ, b+264, int32(-2147483646), j6)
	a = m.M
	uK = m.G5
	if dt != 0 {
		goto fY
	}
	j7 = j6
	j8 = uK
	goto cb
b9:
	j5 = 0
	uG = m.Env.PyList_Append(m, y, am)
	a = m.M
	uH = m.G5
	if uG < j5 {
		j7 = j5
		j8 = uH
		goto cb
	}
	goto C
fX:
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kf
	kg = m.G5
	if kf == 0 {
		dK = h
		dL = kg
		dM = f
		dN = am
		goto x
	}
	N = h
	O = kg
	P = f
	goto b
cc:
	fM = 0
	fN = 1917
	fO = bl
	fP = lU
	goto ao
fF:
	kj = m.Env.PyErr_Occurred(m)
	a = m.M
	if kj == 0 {
		goto fZ
	}
	uO = m.G11
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = m.G5
	uR = m.Env.PyErr_GivenExceptionMatches(m, kj, uP)
	a = m.M
	if uR == 0 {
		lU = uQ
		goto cc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fZ:
	uS = m.G5
	kk = Fn7969(m, e2)
	a = m.M
	if kk == 0 {
		lU = uS
		goto cc
	}
	aD = kk
	goto b0
fG:
	e3 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < kl {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = kl + 1
f0:
	km = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < km {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = km + 1
f1:
	kn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kn {
		goto cd
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ko
	if ko != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cd:
	cv = e3
	bJ = e4
	kp = 3
	kq = b + 264
	goto fH
ce:
	lP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lP {
		goto cf
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lQ
	if lQ != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cf:
	vT = m.G5
	vU = Fn8220(m)
	a = m.M
	if vU != 0 {
		lT = vT
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = lO
	lR = m.G1
	if bo != 0 {
		goto f3
	}
	lS = 24710
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lR + lS
	vV = m.G25
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	vX = m.Env.PyErr_Format(m, vW, lR+49421, b+208)
	a = m.M
	vY = m.G5
	lT = vY
f2:
	oO = 0
	oP = bn
	oQ = 0
	oR = bo
	oS = lT
	goto bg
b5:
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
	aE = kP
	D = kR
	goto A
fJ:
	vb = m.G5
	K = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if K == 0 {
		bQ = bm
		bR = bn
		bS = l
		bT = vb
		goto k
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kK {
		goto cg
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kL
	if kL != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
cg:
	vc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(vc)+112))
	bo = m.T0[e9].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if bo != 0 {
		goto f5
	}
	lO = 0
	goto ce
b3:
	*(*int32)(unsafe.Add(a, uint32(e8))) = kG + 1
	cx = e8
	cy = kH
	goto b4
f6:
	dv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	kE = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < kE {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = kE + 1
f7:
	e7 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	kF = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741824 <= kF {
		cx = e7
		cy = dv
		goto b4
	}
	kG = kF
	e8 = e7
	kH = dv
	goto b3
b2:
	if cw < 3 {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	u1 = m.G1
	u2 = m.G25
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = m.Env.PyErr_Format(m, u3, u1+98363, b+176)
	a = m.M
	u5 = m.G5
	bQ = bm
	bR = bn
	bS = l
	bT = u5
	goto k
fI:
	kB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if kB == 2 {
		goto f6
	}
	cw = kB
	goto b2
f8:
	e6 = 0
	u6 = m.G5
	if cw < e6 {
		bQ = e6
		bR = bn
		bS = l
		bT = u6
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cw
	kC = m.G1
	if cw == 1 {
		goto f9
	}
	kD = 24710
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kC + kD
	u7 = m.G25
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	u9 = m.Env.PyErr_Format(m, u8, kC+49421, b+192)
	a = m.M
	va = m.G5
	bQ = e6
	bR = bn
	bS = l
	bT = va
	goto k
f9:
	kD = 98896
	goto ga
f5:
	cz = m.T0[e9].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if cz == 0 {
		lO = 1
		goto ce
	}
	kM = 0
	vd = m.T0[e9].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	ve = Fn8223(m, vd, 2)
	a = m.M
	vf = m.G5
	if !(kM <= ve) {
		aM = cz
		aN = 0
		aO = bn
		aP = K
		aQ = bo
		aR = kM
		aS = vf
		goto e
	}
	kN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kN {
		aE = cz
		D = bo
		goto A
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kO
	if kO != 0 {
		aE = cz
		D = bo
		goto A
	}
	kP = cz
	kQ = K
	kR = bo
	goto b5
ch:
	lD = 0
	lE = 1920
	lF = lB
	lG = lC
	goto fQ
fL:
	vl = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	fa = 0
	dx = m.Env.PyObject_VectorcallMethod(m, vm, b+264, int32(-2147483646), fa)
	a = m.M
	vn = m.G5
	if dx == fa {
		lB = fa
		lC = vn
		goto ch
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < kZ {
		goto B
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = k0
	if k0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	goto B
b7:
	kY = 0
	vj = m.Env.PyList_Append(m, c, D)
	a = m.M
	vk = m.G5
	if kY <= vj {
		goto B
	}
	lB = kY
	lC = vk
	goto ch
fN:
	vr = m.Env.PyObject_GetAttr(m, c, k1)
	a = m.M
	E = vr
	goto fO
fP:
	k3 = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[174])))
	fc = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[179])))
	vu = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	cA = m.Env.X_PyDict_GetItem_KnownHash(m, vt, fc, vu)
	a = m.M
	if cA == 0 {
		goto gb
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < k4 {
		aF = cA
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = k4 + 1
	aF = cA
ci:
	vA = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[189])))
	vB = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(vB)+72))
	if k8 == 0 {
		goto gc
	}
	vC = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, aF, k7)
	a = m.M
	aG = vC
gd:
	vE = m.G5
	if aG == 0 {
		ff = bm
		fg = aF
		fh = vE
		goto cj
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < k9 {
		goto ck
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = la
	if la != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ck:
	vF = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	vG = m.G43
	if vF == vG {
		goto ge
	}
	bK = 0
	cB = aG
	lf = -2147483647
	lg = ak
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bK
	vH = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = vI
	an = Fn7958(m, cB, lg, lf)
	a = m.M
	if bK == 0 {
		goto aJ
	}
	lh = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < lh {
		goto aJ
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = li
	if li != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aJ:
	lj = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < lj {
		goto cl
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = lk
	if lk != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cl:
	vJ = m.G5
	if an != 0 {
		goto gg
	}
	ll = 0
	ff = ll
	fg = ll
	fh = vJ
cj:
	lI = ff
	lJ = fb
	lK = fg
	lL = 0
	lM = E
	lN = fh
	goto fR
cm:
	ff = bm
	fg = 0
	fh = lA
	goto cj
gb:
	k5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k5 == 0 {
		goto gh
	}
	vv = m.G11
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	vx = m.G5
	vy = m.Env.PyErr_GivenExceptionMatches(m, k5, vw)
	a = m.M
	if vy == 0 {
		lA = vx
		goto cm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gh:
	vz = m.G5
	k6 = Fn7969(m, fc)
	a = m.M
	if k6 == 0 {
		lA = vz
		goto cm
	}
	aF = k6
	goto ci
gc:
	vD = m.Env.PyObject_GetAttr(m, aF, k7)
	a = m.M
	aG = vD
	goto gd
ge:
	fd = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < lb {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = lb + 1
gi:
	lc = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < lc {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = lc + 1
gj:
	ld = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ld {
		goto cn
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = le
	if le != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cn:
	bK = fe
	cB = fd
	lf = 2
	lg = b + 264
	goto gf
gg:
	vK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	vL = m.G20
	if vK != vL {
		goto gk
	}
	lm = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if lm <= dy {
		goto co
	}
	if dy <= lm>>1 {
		goto co
	}
	ln = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ln {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ln + 1
gl:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = dy + 1
	vM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(vM+dy<<2))) = an
D:
	lv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lv {
		goto cp
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lw
	if lw != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cp:
	lx = *(*int32)(unsafe.Add(a, uint32(an)))
	vS = m.G5
	if lx <= 1073741823 {
		goto gm
	}
	N = aE
	O = vS
	P = D
	goto b
gn:
	lt = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < lt {
		goto D
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = lu
	if lu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	goto D
cq:
	ls = 0
	ab = aE
	ac = an
	ad = lq
	ae = fb
	af = ls
	ag = ls
	ah = E
	ai = lr
	aj = D
	goto g
gk:
	vP = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = E
	lp = 0
	dz = m.Env.PyObject_VectorcallMethod(m, vQ, b+264, int32(-2147483646), lp)
	a = m.M
	vR = m.G5
	if dz != 0 {
		goto gn
	}
	lq = lp
	lr = vR
	goto cq
co:
	lo = 0
	vN = m.Env.PyList_Append(m, E, an)
	a = m.M
	vO = m.G5
	if vN < lo {
		lq = lo
		lr = vO
		goto cq
	}
	goto D
gm:
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ly
	lz = m.G5
	if ly != 0 {
		N = aE
		O = lz
		P = D
		goto b
	}
	dK = aE
	dL = lz
	dM = D
	dN = an
	goto x
f3:
	lS = 98896
	goto f4
gp:
	mZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	wC = m.G21
	if mZ == wC {
		goto gq
	}
	wD = m.G20
	if mZ != wD {
		goto gr
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if m0 != 2 {
		cI = m0
		goto cr
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(m1)))
	m2 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < m2 {
		m3 = m1
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = m2 + 1
	wE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m3 = wE
gs:
	fp = *(*int32)(unsafe.Add(a, uint32(m3)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if m4 <= 1073741823 {
		fs = fp
		na = m4
		nb = dF
		goto cs
	}
	cJ = fp
	cK = dF
ct:
	nc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nc {
		Z = cJ
		r = cK
		goto E
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = nd
	if nd == 0 {
		nk = cJ
		nl = A
		nm = cK
		goto cu
	}
	Z = cJ
	r = cK
E:
	if f == 0 {
		goto aK
	}
	nn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < nn {
		goto aK
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = no
	if no != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aK:
	np = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < np {
		goto cv
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = nq
	if nq != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cv:
	wP = m.G5
	if e == wP {
		goto F
	}
	fu = 1909
	be = m.Env.PyList_New(m, int32(1))
	a = m.M
	if be == 0 {
		op = fu
		goto bP
	}
	nr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nr {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = nr + 1
gt:
	wQ = *(*int32)(unsafe.Add(a, uint32(be)+12))
	*(*int32)(unsafe.Add(a, uint32(wQ))) = e
	ns = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+56))
	if nt == 0 {
		goto gu
	}
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+8))
	if nu != 0 {
		goto gv
	}
gu:
	wR = *(*int32)(unsafe.Add(a, uint32(ns)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wR
	wS = m.G1
	wT = m.G10
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	wV = m.Env.PyErr_Format(m, wU, wS+11081, b+64)
	a = m.M
	dS = bc
	dT = fu
	dU = be
	goto w
bC:
	cO = mX
	cP = mY
	cQ = 0
	goto q
eV:
	mJ = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[174])))
	fm = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[188])))
	wu = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, wt, fm, wu)
	a = m.M
	if cF == 0 {
		goto gw
	}
	mK = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < mK {
		aJ = cF
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = mK + 1
	aJ = cF
cw:
	wy = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	wz = m.G43
	if wy == wz {
		goto gx
	}
	bM = 0
	cG = aJ
	mR = -2147483646
	mS = ak
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bM
	wA = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = wB
	A = Fn7958(m, cG, mS, mR)
	a = m.M
	if bM == 0 {
		goto aL
	}
	mT = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < mT {
		goto aL
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = mU
	if mU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aL:
	mV = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < mV {
		goto cx
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mW
	if mW != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cx:
	bc = 0
	cH = 1907
	if A != 0 {
		goto gp
	}
	mX = bc
	mY = cH
	goto bC
eT:
	l2 = 0
	l3 = m.Env.PyUnicode_Contains(m, l1, bp)
	a = m.M
	if !(l2 <= l3) {
		dV = bp
		dW = 0
		dX = lZ
		dY = l2
		goto ax
	}
	l4 = base.B2i32(l3 != 1)
	goto eU
eW:
	v4 = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	fi = 0
	dC = m.Env.PyObject_VectorcallMethod(m, v5, b+264, int32(-2147483646), fi)
	a = m.M
	if dC == fi {
		oA = fi
		goto bJ
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ma {
		goto v
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = mb
	if mb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	goto v
bB:
	l9 = 0
	v3 = m.Env.PyList_Append(m, c, e)
	a = m.M
	if l9 <= v3 {
		goto v
	}
	oA = l9
	goto bJ
eY:
	v9 = m.Env.PyObject_GetAttr(m, c, mc)
	a = m.M
	z = v9
	goto eZ
e0:
	mg = m.Env.PyErr_Occurred(m)
	a = m.M
	if mg == 0 {
		goto gz
	}
	wc = m.G11
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	we = m.Env.PyErr_GivenExceptionMatches(m, mg, wd)
	a = m.M
	if we == 0 {
		goto bK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gz:
	mh = Fn7969(m, fj)
	a = m.M
	if mh == 0 {
		goto bK
	}
	aH = mh
	goto bD
e1:
	wi = m.Env.PyObject_GetAttr(m, aH, mi)
	a = m.M
	aI = wi
	goto e2
e3:
	fk = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	mm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mm {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = mm + 1
gA:
	mn = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < mn {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = mn + 1
gB:
	mo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mo {
		goto cy
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mp
	if mp != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cy:
	cE = fk
	bL = fl
	mq = b + 264
	mr = 2
	goto e4
e5:
	wn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	wo = m.G20
	if wn != wo {
		goto gC
	}
	mx = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if mx <= dD {
		goto cz
	}
	if dD <= mx>>1 {
		goto cz
	}
	my = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < my {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = my + 1
gD:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = dD + 1
	wp = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(wp+dD<<2))) = ao
G:
	mF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mF {
		goto cA
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mG
	if mG != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cA:
	mH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < mH {
		N = q
		O = e
		P = f
		goto b
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = mI
	if mI == 0 {
		dK = q
		dL = e
		dM = f
		dN = ao
		goto x
	}
	N = q
	O = e
	P = f
	goto b
gE:
	mD = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < mD {
		goto G
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = mE
	if mE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	goto G
cB:
	mC = 0
	dZ = z
	d0 = mB
	d1 = cC
	d2 = mC
	d3 = mC
	d4 = ao
	goto az
gC:
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = z
	mA = 0
	dE = m.Env.PyObject_VectorcallMethod(m, ws, b+264, int32(-2147483646), mA)
	a = m.M
	if dE != 0 {
		goto gE
	}
	mB = mA
	goto cB
cz:
	mz = 0
	wq = m.Env.PyList_Append(m, z, ao)
	a = m.M
	if wq < mz {
		mB = mz
		goto cB
	}
	goto G
gw:
	mL = m.Env.PyErr_Occurred(m)
	a = m.M
	if mL == 0 {
		goto gF
	}
	wv = m.G11
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	wx = m.Env.PyErr_GivenExceptionMatches(m, mL, ww)
	a = m.M
	if wx == 0 {
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gF:
	mM = Fn7969(m, fm)
	a = m.M
	if mM == 0 {
		goto bL
	}
	aJ = mM
	goto cw
gx:
	fn = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	mN = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mN {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = mN + 1
gG:
	mO = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < mO {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = mO + 1
gH:
	mP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mP {
		goto cC
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mQ
	if mQ != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cC:
	bM = fo
	cG = fn
	mR = 3
	mS = b + 264
	goto gy
cu:
	m.Env.X_Py_Dealloc(m, nl)
	a = m.M
	Z = nk
	r = nm
	goto E
gI:
	nf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nf {
		goto cD
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ng
	if ng != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cD:
	wM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(wM)+112))
	bd = m.T0[ft].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if bd != 0 {
		goto gJ
	}
	ot = 0
	goto bM
H:
	ne = 0
	oC = dH
	oD = cH
	oE = ne
	oF = ne
	oG = A
	goto bI
gr:
	L = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if L != 0 {
		goto gI
	}
	dH = bc
	goto H
cs:
	*(*int32)(unsafe.Add(a, uint32(fs))) = na + 1
	cJ = fs
	cK = nb
	goto ct
gK:
	dG = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m8 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < m8 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = m8 + 1
gL:
	fr = *(*int32)(unsafe.Add(a, uint32(A)+20))
	m9 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741824 <= m9 {
		cJ = fr
		cK = dG
		goto ct
	}
	fs = fr
	na = m9
	nb = dG
	goto cs
cr:
	if cI < 3 {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	wF = m.G1
	wG = m.G25
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	wI = m.Env.PyErr_Format(m, wH, wF+98363, b+80)
	a = m.M
	dH = bc
	goto H
gq:
	m5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if m5 == 2 {
		goto gK
	}
	cI = m5
	goto cr
gM:
	fq = 0
	if cI < fq {
		dH = fq
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	m6 = m.G1
	if cI == 1 {
		goto gN
	}
	m7 = 24710
gO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m6 + m7
	wJ = m.G25
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wL = m.Env.PyErr_Format(m, wK, m6+49421, b+96)
	a = m.M
	dH = fq
	goto H
gN:
	m7 = 98896
	goto gO
gJ:
	cL = m.T0[ft].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if cL == 0 {
		ot = 1
		goto bM
	}
	nh = 0
	wN = m.T0[ft].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	wO = Fn8223(m, wN, 2)
	a = m.M
	if !(nh <= wO) {
		dZ = cL
		d0 = bd
		d1 = cH
		d2 = nh
		d3 = L
		d4 = 0
		goto az
	}
	ni = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ni {
		Z = cL
		r = bd
		goto E
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nj
	if nj != 0 {
		Z = cL
		r = bd
		goto E
	}
	nk = cL
	nl = L
	nm = bd
	goto cu
F:
	wZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w0 = m.G20
	if wZ != w0 {
		goto gP
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ny <= dI {
		goto cE
	}
	if dI <= ny>>1 {
		goto cE
	}
	nz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < nz {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = nz + 1
gQ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dI + 1
	w1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(w1+dI<<2))) = r
I:
	w5 = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[184])))
	w6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(w6)+72))
	if nE == 0 {
		goto gR
	}
	w7 = m.T0[nE].(func(*base.Module, int32, int32) int32)(m, c, nD)
	a = m.M
	aa = w7
gS:
	bN = 1911
	if aa == 0 {
		op = bN
		goto bP
	}
	nF = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[174])))
	fw = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[179])))
	xa = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, w9, fw, xa)
	a = m.M
	if cM == 0 {
		goto gT
	}
	nG = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < nG {
		aK = cM
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = nG + 1
	aK = cM
cF:
	xe = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[189])))
	xf = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(xf)+72))
	if nK == 0 {
		goto gU
	}
	xg = m.T0[nK].(func(*base.Module, int32, int32) int32)(m, aK, nJ)
	a = m.M
	aL = xg
gV:
	if aL != 0 {
		goto gW
	}
	nL = 0
	ab = Z
	ac = nL
	ad = bc
	ae = bN
	af = nL
	ag = aK
	ah = aa
	ai = e
	aj = r
	goto g
gv:
	nv = 0
	wW = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[191])))
	wY = m.T0[nu].(func(*base.Module, int32, int32, int32) int32)(m, r, wX, be)
	a = m.M
	if !(nv <= wY) {
		oj = 0
		ok = fu
		ol = nv
		om = be
		goto bR
	}
	nw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nw {
		goto F
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nx
	if nx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto F
gP:
	w3 = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	fv = 0
	dJ = m.Env.PyObject_VectorcallMethod(m, w4, b+264, int32(-2147483646), fv)
	a = m.M
	if dJ == fv {
		oo = fv
		goto bQ
	}
	nB = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nB {
		goto I
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = nC
	if nC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	goto I
cE:
	nA = 0
	w2 = m.Env.PyList_Append(m, c, r)
	a = m.M
	if nA <= w2 {
		goto I
	}
	oo = nA
	goto bQ
gR:
	w8 = m.Env.PyObject_GetAttr(m, c, nD)
	a = m.M
	aa = w8
	goto gS
gT:
	nH = m.Env.PyErr_Occurred(m)
	a = m.M
	if nH == 0 {
		goto gX
	}
	xb = m.G11
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	xd = m.Env.PyErr_GivenExceptionMatches(m, nH, xc)
	a = m.M
	if xd == 0 {
		dS = bc
		dT = bN
		dU = aa
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gX:
	nI = Fn7969(m, fw)
	a = m.M
	if nI == 0 {
		dS = bc
		dT = bN
		dU = aa
		goto w
	}
	aK = nI
	goto cF
gU:
	xh = m.Env.PyObject_GetAttr(m, aK, nJ)
	a = m.M
	aL = xh
	goto gV
gW:
	nM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < nM {
		goto cG
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = nN
	if nN != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cG:
	xi = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	xj = m.G43
	if xi == xj {
		goto gY
	}
	cN = aL
	bO = 0
	nS = -2147483647
	nT = ak
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bO
	xk = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = xl
	bP = Fn7958(m, cN, nT, nS)
	a = m.M
	if bO == 0 {
		goto aM
	}
	nU = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < nU {
		goto aM
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = nV
	if nV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aM:
	nW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < nW {
		goto cH
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = nX
	if nX != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cH:
	fz = 0
	if bP == fz {
		dS = fz
		dT = bN
		dU = aa
		goto w
	}
	xm = Fn8211(m, aa, bP)
	a = m.M
	if xm != -1 {
		goto g0
	}
	nY = 0
	ab = Z
	ac = bP
	ad = fz
	ae = bN
	af = nY
	ag = nY
	ah = aa
	ai = e
	aj = r
	goto g
gY:
	fx = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	nO = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < nO {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = nO + 1
g1:
	nP = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < nP {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = nP + 1
g2:
	nQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nQ {
		goto cI
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nR
	if nR != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cI:
	cN = fx
	bO = fy
	nS = 2
	nT = b + 264
	goto gZ
g0:
	nZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nZ {
		goto cJ
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = n0
	if n0 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cJ:
	n1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if !(n1 <= 1073741823) {
		N = Z
		O = e
		P = r
		goto b
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = n2
	if n2 != 0 {
		N = Z
		O = e
		P = r
		goto b
	}
	dK = Z
	dL = e
	dM = r
	dN = bP
	goto x
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ot
	ow = m.G1
	if bd != 0 {
		goto g3
	}
	ox = 24710
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ow + ox
	xo = m.G25
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	xq = m.Env.PyErr_Format(m, xp, ow+49421, b+112)
	a = m.M
	cO = bd
	cP = cH
	cQ = fB
	goto q
g3:
	ox = 98896
	goto g4
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = oH
	oK = m.G1
	if bb != 0 {
		goto g5
	}
	oL = 24710
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oK + oL
	xt = m.G25
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	xv = m.Env.PyErr_Format(m, xu, oK+49421, b+160)
	a = m.M
	fG = 0
	xw = m.G5
	aM = fG
	aN = fE
	aO = ba
	aP = fG
	aQ = bb
	aR = fG
	aS = xw
	goto e
g5:
	oL = 98896
	goto g6
cK:
	yv = m.G31
	if g == yv {
		goto cL
	}
	yw = m.G30
	if g == yw {
		goto cL
	}
	yx = m.G5
	if g != yx {
		goto g7
	}
cL:
	yy = m.G31
	qW = base.B2i32(g == yy)
g8:
	if qW == 0 {
		d = g
		n = S
		j = i
		o = T
		goto aa
	}
	b0 = 0
	w = Fn8133(m, g, b0, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = w
	qX = 1932
	if w == b0 {
		as = g
		at = b0
		au = qX
		av = S
		aw = i
		ax = T
		goto a
	}
	qY = 1
	yz = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[187])))
	if w == qZ {
		ef = qY
		goto aN
	}
	yA = m.G5
	if w == yA {
		goto cM
	}
	yB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	yC = m.G17
	if yB != yC {
		goto g9
	}
	yD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if yD != 1 {
		goto cM
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	f9 = c0 & 32
	q0 = int32(uint32(c0)>>2) & 7
	if q0 == 1 {
		goto ha
	}
	if q0 != 2 {
		goto hb
	}
	if f9 == 0 {
		goto hc
	}
	if c0&64 != 0 {
		goto hd
	}
	q1 = 28
he:
	yE = int32(*(*uint16)(unsafe.Add(a, uint32(w+q1))))
	c1 = yE
J:
	if c1 == 44 {
		ef = qY
		goto aN
	}
cM:
	ef = 0
aN:
	q7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < q7 {
		goto cN
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = q8
	if q8 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cN:
	q9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = q9
	if ef == q9 {
		d = g
		n = S
		j = i
		o = T
		goto aa
	}
	ra = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[174])))
	ga = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[192])))
	yO = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	c2 = m.Env.X_PyDict_GetItem_KnownHash(m, yN, ga, yO)
	a = m.M
	if c2 == 0 {
		goto hf
	}
	rb = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < rb {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = rb + 1
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c2
	aW = c2
hh:
	yS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yT = m.G20
	if yS != yT {
		goto hi
	}
	re = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if re <= eg {
		goto cO
	}
	if eg <= re>>1 {
		goto cO
	}
	rf = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < rf {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = rf + 1
hj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eg + 1
	yU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(yU+eg<<2))) = aW
K:
	rj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < rj {
		goto cP
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = rk
	if rk != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cP:
	rl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rl
	rm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(rm)+56))
	if rn == rl {
		goto hk
	}
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+4))
	if ro != 0 {
		goto hl
	}
hk:
	yY = *(*int32)(unsafe.Add(a, uint32(rm)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = yY
	yZ = m.G1
	y0 = m.G10
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	y2 = m.Env.PyErr_Format(m, y1, yZ+67404, b)
	a = m.M
	rp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rp
	as = g
	at = rp
	au = 1934
	av = S
	aw = i
	ax = T
	goto a
a5:
	g = s
	S = n
	T = Q
	goto cK
dC:
	o4 = 0
	o5 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if o4 <= o5 {
		o6 = o5
		goto dD
	}
	f6 = o4
	f7 = 1923
	goto a6
dE:
	o9 = 0
	pa = m.Env.PyUnicode_Contains(m, o8, bv)
	a = m.M
	if !(o9 <= pa) {
		qK = 0
		qL = o7
		qM = o9
		goto dH
	}
	pb = base.B2i32(pa != 0)
	goto dF
dG:
	if n == 0 {
		goto aO
	}
	pe = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < pe {
		goto aO
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = pf
	if pf != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aO:
	pg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = pg
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[193])))
	pj = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[194])))
	xC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(xC)+76))
	if pk == pg {
		goto hm
	}
	xD = m.T0[pk].(func(*base.Module, int32, int32, int32) int32)(m, B, pj, pi)
	a = m.M
	pl = xD
hn:
	fQ = 0
	if fQ <= pl {
		goto ho
	}
	aq = fQ
	ar = 1927
c:
	ee = 0
	qE = ee
	qF = aq
	qG = ar
	qH = ee
	qI = ee
	qJ = ee
hp:
	qN = qE
	qO = qF
	qP = qG
	qQ = qH
	qR = qI
	qS = qJ
	qT = B
	goto dI
hm:
	xE = m.Env.PyObject_SetAttr(m, B, pj, pi)
	a = m.M
	pl = xE
	goto hn
ho:
	pm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = pm
	pn = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[174])))
	fR = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[188])))
	xG = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, xF, fR, xG)
	a = m.M
	if cS == pm {
		goto hq
	}
	po = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < po {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = po + 1
hr:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cS
	bf = cS
hs:
	xK = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	xL = m.G43
	if xK == xL {
		goto ht
	}
	pv = -2147483646
	cT = bf
	bX = 0
	pw = ak
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bX
	xM = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = xN
	C = Fn7958(m, cT, pw, pv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = C
	if bX == 0 {
		goto aP
	}
	px = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < px {
		goto aP
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = py
	if py != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	pz = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < pz {
		goto cQ
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = pA
	if pA != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
cQ:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cU
	bg = 1928
	if C == cU {
		aq = cU
		ar = bg
		goto c
	}
	pB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	xO = m.G21
	if pB == xO {
		goto hv
	}
	xP = m.G20
	if pB != xP {
		goto hw
	}
	pC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if pC != 2 {
		cV = pC
		goto cR
	}
	pD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < pE {
		pF = pD
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = pE + 1
	xQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	pF = xQ
hx:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d8
	fT = *(*int32)(unsafe.Add(a, uint32(pF)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < pG {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = pG + 1
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fT
	fW = d8
cS:
	pM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < pM {
		goto cT
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = pN
	if pN != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	bw = fW
aQ:
	if Q == 0 {
		goto aR
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < p0 {
		goto aR
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = p1
	if p1 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	p2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < p2 {
		goto cU
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = p3
	if p3 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = B
	p4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < p4 {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = p4 + 1
hz:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bw
	x5 = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = B
	cX = m.Env.PyObject_VectorcallMethod(m, x6, b+264, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cX
	p5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < p5 {
		goto cV
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = p6
	if p6 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cV:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bZ
	if cX != 0 {
		goto hA
	}
	by = bZ
	bz = 1929
l:
	ed = 0
	aX = f0
	U = ed
	V = by
	aY = c
	aZ = bz
	W = ed
	X = ed
	Y = ed
	a0 = B
	a1 = i
	a2 = bw
	goto d
hq:
	pp = m.Env.PyErr_Occurred(m)
	a = m.M
	if pp == 0 {
		goto cW
	}
	xH = m.G11
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	xJ = m.Env.PyErr_GivenExceptionMatches(m, pp, xI)
	a = m.M
	if xJ != 0 {
		goto hB
	}
	pq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = pq
	aq = pq
	ar = 1928
	goto c
cW:
	fS = Fn7969(m, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fS
	if fS != 0 {
		bf = fS
		goto hs
	}
	aq = fQ
	ar = 1928
	goto c
hB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cW
ht:
	d6 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	pr = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < pr {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = pr + 1
hC:
	ps = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < ps {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = ps + 1
hD:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d7
	pt = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pt {
		goto cX
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pu
	if pu != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cX:
	pv = 3
	cT = d7
	bX = d6
	pw = b + 264
	goto hu
hw:
	R = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if R == 0 {
		aq = cU
		ar = bg
		goto c
	}
	pO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < pO {
		goto cY
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = pP
	if pP != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cY:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fX
	xY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(xY)+112))
	bY = m.T0[fY].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bY
	if bY == fX {
		pR = fX
		goto hE
	}
	pQ = m.T0[fY].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = pQ
	if pQ != 0 {
		goto hF
	}
	pR = 1
hE:
	pS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pS {
		goto cZ
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = pT
	if pT != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cZ:
	pU = 0
	xZ = Fn8220(m)
	a = m.M
	if xZ != 0 {
		aq = pU
		ar = bg
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pR
	pV = m.G1
	if bY != 0 {
		goto hG
	}
	pW = 24710
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pV + pW
	x0 = m.G25
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	x2 = m.Env.PyErr_Format(m, x1, pV+49421, b+48)
	a = m.M
	aq = pU
	ar = bg
	goto c
hI:
	cW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cW
	pK = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < pK {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = pK + 1
hJ:
	fV = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fV
	pL = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < pL {
		fW = cW
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = pL + 1
	fW = cW
	goto cS
cR:
	if cV < 3 {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	xR = m.G1
	xS = m.G25
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	xU = m.Env.PyErr_Format(m, xT, xR+98363, b+16)
	a = m.M
	aq = cU
	ar = bg
	goto c
hv:
	pH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if pH == 2 {
		goto hI
	}
	cV = pH
	goto cR
hK:
	fU = 0
	if cV < fU {
		aq = fU
		ar = bg
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
	pI = m.G1
	if cV == 1 {
		goto hL
	}
	pJ = 24710
hM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pI + pJ
	xV = m.G25
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = m.Env.PyErr_Format(m, xW, pI+49421, b+32)
	a = m.M
	aq = fU
	ar = bg
	goto c
hL:
	pJ = 98896
	goto hM
hF:
	pX = 0
	x3 = m.T0[fY].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	x4 = Fn8223(m, x3, 2)
	a = m.M
	if pX <= x4 {
		goto hN
	}
	fZ = 0
	qE = R
	qF = pX
	qG = bg
	qH = fZ
	qI = fZ
	qJ = fZ
	goto hp
hG:
	pW = 98896
	goto hH
hN:
	pY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pY {
		bw = bY
		goto aQ
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = pZ
	if pZ != 0 {
		bw = bY
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	bw = bY
	goto aQ
hA:
	p7 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < p7 {
		goto c0
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = p8
	if p8 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
c0:
	x7 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[184])))
	x8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qa = *(*int32)(unsafe.Add(a, uint32(x8)+72))
	if qa == 0 {
		goto hO
	}
	x9 = m.T0[qa].(func(*base.Module, int32, int32) int32)(m, c, p9)
	a = m.M
	f1 = x9
hP:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f1
	bx = 1930
	if f1 == 0 {
		by = bZ
		bz = bx
		goto l
	}
	qb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = qb
	qc = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[174])))
	f2 = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[179])))
	yc = *(*int32)(unsafe.Add(a, uint32(f2)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, yb, f2, yc)
	a = m.M
	if cY == qb {
		goto hQ
	}
	qd = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < qd {
		aT = cY
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = qd + 1
	aT = cY
c1:
	yg = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[189])))
	yh = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(yh)+72))
	if qh == 0 {
		goto hR
	}
	yi = m.T0[qh].(func(*base.Module, int32, int32) int32)(m, aT, qg)
	a = m.M
	aU = yi
hS:
	if aU != 0 {
		goto hT
	}
	f3 = 0
	aX = f0
	U = aT
	V = bZ
	aY = c
	aZ = bx
	W = f3
	X = f3
	Y = f3
	a0 = B
	a1 = i
	a2 = bw
	goto d
hO:
	ya = m.Env.PyObject_GetAttr(m, c, p9)
	a = m.M
	f1 = ya
	goto hP
hQ:
	qe = m.Env.PyErr_Occurred(m)
	a = m.M
	if qe == 0 {
		goto hU
	}
	yd = m.G11
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	yf = m.Env.PyErr_GivenExceptionMatches(m, qe, ye)
	a = m.M
	if yf == 0 {
		by = bZ
		bz = bx
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hU:
	qf = Fn7969(m, f2)
	a = m.M
	if qf == 0 {
		by = bZ
		bz = bx
		goto l
	}
	aT = qf
	goto c1
hR:
	yj = m.Env.PyObject_GetAttr(m, aT, qg)
	a = m.M
	aU = yj
	goto hS
hT:
	qi = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < qi {
		goto c2
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = qj
	if qj != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
c2:
	yk = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	yl = m.G43
	if yk == yl {
		goto hV
	}
	qo = 0
	qp = -2147483647
	cZ = aU
	qq = ak
hW:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = qo
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = yn
	yo = Fn7958(m, cZ, qq, qp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = yo
	ea = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ea == 0 {
		goto aS
	}
	qr = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < qr {
		goto aS
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = qs
	if qs != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	qt = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qt {
		goto c3
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qu
	if qu != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
c3:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aV != 0 {
		goto hX
	}
	by = 0
	bz = bx
	goto l
hV:
	d9 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d9
	f4 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	qk = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < qk {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = qk + 1
hY:
	ql = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < ql {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = ql + 1
hZ:
	qm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < qm {
		goto c4
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = qn
	if qn != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
c4:
	qo = d9
	qp = 2
	cZ = f4
	qq = b + 264
	goto hW
hX:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+284))
	yp = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	yq = m.G20
	if yp != yq {
		goto h0
	}
	qv = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if qv <= eb {
		goto c5
	}
	if eb <= qv>>1 {
		goto c5
	}
	qw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < qw {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = qw + 1
h1:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = eb + 1
	yr = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(yr+eb<<2))) = aV
L:
	qA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < qA {
		goto c6
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = qB
	if qB != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	qC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < qC {
		goto c7
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = qD
	if qD != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	g = f0
	S = B
	T = bw
	goto cK
h0:
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ap
	f5 = 0
	ec = m.Env.PyObject_VectorcallMethod(m, yu, b+264, int32(-2147483646), f5)
	a = m.M
	if ec == f5 {
		by = f5
		bz = bx
		goto l
	}
	qy = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < qy {
		goto L
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = qz
	if qz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	goto L
c5:
	qx = 0
	ys = m.Env.PyList_Append(m, ap, aV)
	a = m.M
	if ys < qx {
		by = qx
		bz = bx
		goto l
	}
	goto L
g7:
	qU = 0
	qV = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if qU <= qV {
		qW = qV
		goto g8
	}
	as = g
	at = qU
	au = 1932
	av = S
	aw = i
	ax = T
	goto a
g9:
	q5 = 0
	yM = m.Env.PyObject_RichCompare(m, w, qZ, int32(2))
	a = m.M
	q6 = Fn8148(m, yM)
	a = m.M
	if q5 <= q6 {
		ef = q6
		goto aN
	}
	ge = g
	gf = 0
	gg = qX
	gh = q5
	gi = S
	gj = i
	gk = T
	goto ag
hb:
	if f9 == 0 {
		goto h2
	}
	if c0&64 != 0 {
		goto h3
	}
	q3 = 28
h4:
	q4 = w + q3
h5:
	yL = *(*int32)(unsafe.Add(a, uint32(q4)))
	c1 = yL
	goto J
hc:
	yI = *(*int32)(unsafe.Add(a, uint32(w)+28))
	yJ = int32(*(*uint16)(unsafe.Add(a, uint32(yI))))
	c1 = yJ
	goto J
ha:
	if f9 == 0 {
		goto h6
	}
	if c0&64 != 0 {
		goto h7
	}
	q2 = 28
h8:
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(w+q2))))
	c1 = yF
	goto J
hd:
	q1 = 20
	goto he
h6:
	yG = *(*int32)(unsafe.Add(a, uint32(w)+28))
	yH = int32(*(*uint8)(unsafe.Add(a, uint32(yG))))
	c1 = yH
	goto J
h7:
	q2 = 20
	goto h8
h2:
	yK = *(*int32)(unsafe.Add(a, uint32(w)+28))
	q4 = yK
	goto h5
h3:
	q3 = 20
	goto h4
hf:
	rc = m.Env.PyErr_Occurred(m)
	a = m.M
	if rc == 0 {
		goto c8
	}
	yP = m.G11
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	yR = m.Env.PyErr_GivenExceptionMatches(m, rc, yQ)
	a = m.M
	if yR != 0 {
		goto h9
	}
	rd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rd
	as = g
	at = rd
	au = 1933
	av = S
	aw = i
	ax = T
	goto a
c8:
	gb = Fn7969(m, ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gb
	if gb != 0 {
		aW = gb
		goto hh
	}
	as = g
	at = b0
	au = 1933
	av = S
	aw = i
	ax = T
	goto a
h9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c8
c9:
	goto dM
hi:
	yW = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	gc = 0
	eh = m.Env.PyObject_VectorcallMethod(m, yX, b+264, int32(-2147483646), gc)
	a = m.M
	if eh == gc {
		rs = gc
		goto c9
	}
	rh = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < rh {
		goto K
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ri
	if ri != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	goto K
cO:
	rg = 0
	yV = m.Env.PyList_Append(m, c, aW)
	a = m.M
	if rg <= yV {
		goto K
	}
	rs = rg
	goto c9
hl:
	y3 = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[196])))
	gd = m.T0[ro].(func(*base.Module, int32, int32) int32)(m, g, y4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gd
	if gd == 0 {
		as = g
		at = b0
		au = 1934
		av = S
		aw = i
		ax = T
		goto a
	}
	rq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < rq {
		goto da
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = rr
	if rr != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
da:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	d = gd
	n = S
	j = i
	o = T
	goto aa
}
func Fn9013(m *base.Module, l0 int32) int32 {
	a := m.M
	var o8, b, o9, e0, pa, pb, pc, e1, e2, c9, dH, e3, e4, e5, e6, e7 int32
	var e8, dI, pd, pe, pf, pg, dJ, e9, dK, fa, ph, fb, dL, pi, fc, pj int32
	var fd, fe, ff, fg, fh, fi, fj, dM, ad, cG, fk, fl, dN, pk, pl, ce int32
	var da, bN, pm, pn, fm, fn, po, fo, fp, dO, cH, pp, pq, dP, db, dQ int32
	var dR, dc, dd, dS, de, dT, dU, pr, ps, fq, fr, df, pt, dg, fs, ft int32
	var pu, fu, fv, pv, dh, fw, pw, fx, px, fy, py, fz, fA, fB, dV, pz int32
	var pA, pB, fC, pC, fD, cI, fE, fF, fG, fH, pD, pE, fI, pF, pG, pH int32
	var pI, dW, pJ, pK, pL, pM, dX, pN, pO, fJ, pP, pQ, pR, pS, fK, pT int32
	var fL, pU, pV, pW, pX, bO, G, fM, di, ae, fN, fO, dY, aL, dZ, fP int32
	var pY, pZ, ba, fQ, p0, p1, fR, fS, p2, p3, bP, p4, fT, fU, p5, p6 int32
	var p7, fV, fW, fX, fY, fZ, f0, f1, f2, p8, p9, cf, H, f3, f4, f5 int32
	var f6, d0, af, f7, f8, f9, aM, d1, ga, qa, qb, bb, gb, qc, qd, gc int32
	var gd, ge, qe, qf, bQ, qg, gf, gg, qh, qi, qj, gh, gi, gj, gk, gl int32
	var gm, gn, gp, qk, ql, cg, w, gq, gr, gs, ag, gt, gu, cJ, d2, aN int32
	var d3, gv, qm, qn, bc, gw, qo, qp, gx, gy, qq, qr, bR, qs, gz, gA int32
	var qt, qu, qv, gB, gC, gD, gE, gF, gG, gH, gI, qw, qx, ch, gJ, d4 int32
	var x, gK, gL, gM, ah, gN, gO, aO, gP, dj, d5, gQ, qy, qz, bd, gR int32
	var qA, qB, gS, gT, qC, qD, bS, qE, gU, gV, qF, qG, qH, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, qI, qJ, ci, qK, qL, I, g4, g5, g6, dk, ai int32
	var g7, g8, d6, aP, d7, g9, qM, qN, be, ha, qO, qP, hb, hc, qQ, qR int32
	var bT, qS, hd, he, qT, qU, qV, hf, hg, hh, hi, hj, hk, hl, hm, qW int32
	var qX, cj, J, hn, ho, hp, hq, d8, aj, hr, hs, ht, aQ, d9, hu, qY int32
	var qZ, bf, hv, q0, q1, hw, hx, hy, q2, q3, bU, q4, hz, hA, q5, q6 int32
	var q7, hB, hC, hD, hE, hF, hG, hH, hI, q8, q9, ck, y, hJ, hK, hL int32
	var ak, hM, hN, cK, ea, aR, eb, hO, ra, rb, bg, hP, rc, rd, hQ, hR int32
	var re, rf, bV, rg, hS, hT, rh, ri, rj, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, rk, rl, z, h2, dl, K, ec, h3, h4, ed, al, ee, h5, rm, rn int32
	var aa, h6, ro, rp, h7, h8, h9, bh, ia, cL, rq, rr, rs, rt, aS, ru int32
	var rv, rw, ef, ib, rx, ry, rz, ic, rA, rB, id, ie, ig, rC, rD, bC int32
	var rE, ih, ii, ij, rF, rG, rH, ik, il, im, in, io, ip, iq, ir, rI int32
	var rJ, cl, is, eg, L, it, iu, iv, am, iw, ix, aT, dm, eh, iy, rK int32
	var rL, bi, rM, rN, iz, iA, rO, rP, bW, rQ, iB, rR, rS, rT, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, rU, rV, cm, N, iK, iL, iM, iN, dn, an int32
	var iO, iP, aU, ei, iQ, rW, rX, bj, rY, rZ, iR, iS, r0, r1, bX, r2 int32
	var iT, r3, r4, r5, iU, iV, iW, iX, iY, iZ, i0, i1, r6, r7, cn, O int32
	var i2, i3, i4, ej, ao, i5, i6, aV, ek, i7, r8, r9, bk, sa, sb, i8 int32
	var i9, ja, sc, sd, bY, se, jb, sf, sg, sh, jc, jd, je, jf, jg, jh int32
	var ji, jj, si, sj, co, jk, A, jl, jm, jn, ap, jo, jp, cM, aW, el int32
	var jq, sk, sl, bl, sm, sn, jr, js, so, sp, bZ, sq, jt, sr, ss, st int32
	var ju, jv, jw, jx, jy, jz, jA, jB, su, sv, cp, jC, em, P, jD, jE int32
	var jF, aq, jG, jH, aX, do, en, jI, sw, sx, bm, sy, sz, jJ, jK, sA int32
	var sB, b0, sC, jL, sD, sE, sF, jM, jN, jO, jP, jQ, jR, jS, jT, sG int32
	var sH, cq, Q, jU, jV, jW, jX, dp, ar, jY, jZ, aY, eo, j0, sI, sJ int32
	var bn, sK, sL, j1, j2, sM, sN, b1, sO, j3, sP, sQ, sR, j4, j5, j6 int32
	var j7, j8, j9, ka, kb, sS, sT, cr, kc, sU, sV, sW, kd, ke, sX, sY int32
	var cs, R, kf, kg, kh, ep, as, ki, kj, aZ, eq, kk, sZ, s0, bo, s1 int32
	var s2, kl, km, kn, s3, s4, b2, s5, ko, s6, s7, s8, kp, kq, kr, ks int32
	var kt, ku, kv, kw, s9, ta, ct, kx, B, ky, kz, kA, at, kB, kC, cN int32
	var a0, er, kD, tb, tc, bp, td, te, kE, kF, tf, tg, b3, th, kG, ti int32
	var tj, tk, kH, kI, kJ, kK, kL, kM, kN, kO, tl, tm, cu, kP, es, S int32
	var kQ, kR, kS, au, kT, kU, a1, dq, et, kV, tn, to, bq, tp, tq, kW int32
	var kX, tr, ts, b4, tt, kY, tu, tv, tw, kZ, k0, k1, k2, k3, k4, k5 int32
	var k6, tx, ty, cv, T, k7, k8, k9, la, dr, av, lb, lc, a2, eu, ld int32
	var tz, tA, br, tB, tC, le, lf, tD, tE, b5, tF, lg, tG, tH, tI, lh int32
	var li, lj, lk, ll, lm, ln, lo, tJ, tK, cw, U, lp, lq, lr, ev, aw int32
	var ls, lt, a3, ew, lu, tL, tM, bs, tN, tO, lv, lw, lx, tP, tQ, b6 int32
	var tR, ly, tS, tT, tU, lz, lA, lB, lC, lD, lE, lF, lG, tV, tW, cx int32
	var lH, C, lI, lJ, lK, ax, lL, lM, cO, a4, ex, lN, tX, tY, bt, tZ int32
	var t0, lO, lP, t1, t2, b7, t3, lQ, t4, t5, t6, lR, lS, lT, lU, lV int32
	var lW, lX, lY, t7, t8, cy, lZ, ey, V, l1, l2, l3, W, l4, l5, ay int32
	var ds, ez, l6, t9, ua, ab, ub, uc, l7, l8, bu, cP, ud, ue, uf, ug int32
	var bv, uh, ui, uj, uk, ul, l9, um, un, ma, mb, mc, uo, up, bD, uq int32
	var md, me, mf, mg, ur, us, ut, mh, mi, mj, mk, ml, mm, mn, mo, uu int32
	var uv, cz, X, mp, mq, mr, ms, eA, az, mt, mu, mv, a5, eB, mw, uw int32
	var ux, bw, mx, uy, uz, my, mz, mA, uA, uB, b8, uC, mB, mC, uD, uE int32
	var uF, mD, mE, mF, mG, mH, mI, mJ, mK, uG, uH, cA, D, mL, mM, mN int32
	var aA, mO, mP, cQ, eC, a6, eD, mQ, uI, uJ, bx, mR, uK, uL, mS, mT int32
	var uM, uN, b9, uO, mU, mV, uP, uQ, uR, mW, mX, mY, mZ, m0, m1, m2 int32
	var m3, uS, uT, cB, m4, eE, E, m5, m6, m7, v, m8, m9, ac, cR, eF int32
	var na, uU, uV, u, nb, uW, uX, nc, nd, eG, aH, cS, uY, uZ, u0, u1 int32
	var by, u2, u3, u4, u5, u6, ne, u7, u8, nf, ng, nh, cT, u9, va, vb int32
	var vc, bE, vd, ve, vf, vg, ni, vh, vi, nj, nk, nl, vj, vk, bF, vl int32
	var nm, nn, no, np, vm, vn, vo, nq, nr, ns, nt, nu, nv, nw, nx, vp int32
	var vq, cC, Y, ny, nz, nA, dt, aB, nB, nC, eH, a7, eI, nD, vr, vs int32
	var bz, nE, vt, vu, nF, nG, vv, vw, ca, vx, nH, nI, vy, vz, vA, nJ int32
	var nK, nL, nM, nN, nO, nP, nQ, vB, vC, cD, Z, nR, nS, nT, nU, eJ int32
	var aC, nV, nW, nX, a8, eK, nY, vD, vE, bA, nZ, vF, vG, n0, n1, n2 int32
	var vH, vI, cb, vJ, n3, n4, vK, vL, vM, n5, n6, n7, n8, n9, oa, ob int32
	var oc, vN, vO, cE, F, od, oe, of, aD, og, oh, cU, eL, a9, eM, oi int32
	var vP, vQ, bB, oj, vR, vS, ok, ol, vT, vU, cc, vV, om, on, vW, vX int32
	var vY, oo, op, oq, or, os, ot, ou, ov, cF, ow, ox, vZ, v0, v1, oy int32
	var oz, eN, eO, eP, eQ, oA, bG, bH, bI, bJ, oB, eR, du, dv, cV, dw int32
	var aI, aJ, aK, oC, oD, oE, eS, oF, oG, oH, dx, dy, dz, dA, oI, cW int32
	var cX, cY, cZ, oJ, cd, bK, oK, dB, eT, dC, dD, dE, dF, oL, h, i int32
	var j, k, l, n, oM, oN, c, d, e, f, g, oO, oP, c0, c1, c2 int32
	var c3, q, r, s, t, oQ, oR, c4, c5, c6, aE, aF, aG, oS, oT, c7 int32
	var c8, bL, bM, oU, oV, oW, eU, eV, oX, oY, v2, v3, v4, eW, eX, oZ int32
	var o0, o1, o2, o, p, v5, o3, v6, v7, eY, o4, dG, v8, o5, o6, v9 int32
	var wa, wb, wc, wd, we, o7, eZ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ph, p4, qg, qs, qE, qS, q4, rg, ru, rv, rE, rQ, r2, se, sq, sC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sO, s5, th, tt, tF, tR, t3, uh, ui, uq, uC, uO, u2, u3, vd, vl
	_, _, _ = vx, vJ, vV
	o8 = m.G0
	b = o8 - 256
	m.G0 = b
	o9 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[197])))
	if e0 == 0 {
		goto cZ
	}
	if e0 != l0 {
		goto c0
	}
	eZ = 0
x:
	m.G0 = b + 256
	return eZ
cZ:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e1 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e1 + 1
c1:
	e2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[197]))) = l0
	c9 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[198]))) = c9
	dH = 0
	if c9 != 0 {
		goto c2
	}
	o = dH
	p = 1
c:
	v5 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[197])))
	if o3 == 0 {
		goto c3
	}
	v6 = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[198])))
	if o^1|base.B2i32(v7 == 0) != 0 {
		dG = o3
		goto c4
	}
	eY = m.G1
	Fn9025(m, eY+19501, p, eY+1150)
	a = m.M
	o4 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[197])))
	if o4 == 0 {
		goto g
	}
	dG = o4
c4:
	v8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[197]))) = 0
	o5 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < o5 {
		goto g
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = o6
	if o6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
g:
	wd = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[197])))
	if we != 0 {
		goto c5
	}
	o7 = -1
c6:
	eZ = o7
	goto x
c0:
	pa = m.G1
	pb = m.G6
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	m.Env.PyErr_SetString(m, pc, pa+94298)
	a = m.M
	eZ = -1
	goto x
c2:
	e3 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < e3 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = e3 + 1
c7:
	e4 = m.G1
	e5 = m.Env.PyImport_AddModuleRef(m, e4+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[199]))) = e5
	if e5 == 0 {
		o = dH
		p = 1
		goto c
	}
	e6 = m.G1
	e7 = m.Env.PyImport_AddModuleRef(m, e6+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[200]))) = e7
	if e7 == 0 {
		o = dH
		p = 1
		goto c
	}
	e8 = 0
	dI = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[197])))
	pe = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[199])))
	pf = m.Env.PyObject_SetAttrString(m, pd, dI+83040, pe)
	a = m.M
	if !(e8 <= pf) {
		o = e8
		p = 1
		goto c
	}
	pg = m.G7
	dJ = *(*int32)(unsafe.Add(a, uint32(pg)))
	if dJ&-65536 == 51314688 {
		goto c8
	}
	e9 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dJ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dJ)>>(uint(e9)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dK + 19506
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dK + 50801
	fa = b + 48
	ph = m.Env.PyOS_snprintf(m, fa, int32(200), dK+74492, b+e9)
	a = m.M
	fb = 1
	dL = 0
	pi = m.Env.PyErr_WarnEx(m, dL, fa, fb)
	a = m.M
	if pi < dL {
		o = dL
		p = fb
		goto c
	}
c8:
	fc = 0
	pj = m.G1
	fd = m.Env.PyTuple_New(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[201]))) = fd
	if fd == 0 {
		o = fc
		p = 1
		goto c
	}
	fe = 0
	ff = m.G1
	fg = m.Env.PyBytes_FromStringAndSize(m, ff+98896, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[202]))) = fg
	if fg == 0 {
		o = fe
		p = 1
		goto c
	}
	fh = 0
	fi = m.G1
	fj = m.Env.PyUnicode_FromStringAndSize(m, fi+98896, fh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[203]))) = fj
	if fj == 0 {
		o = fh
		p = 1
		goto c
	}
	dM = 0
	ad = m.Env.PyBytes_FromStringAndSize(m, dM, int32(2473))
	a = m.M
	if ad == dM {
		o = dM
		p = 1
		goto c
	}
	cG = ad + 16
	fk = 0
	fl = fk
	dN = fk
c9:
	pk = m.G1
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(pk+558480+dN))))
	ce = fl
	da = pl | 65280
	bN = dN + 1
da:
	if da&1 == 0 {
		goto db
	}
	pm = m.G1
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(pm+558480+bN))))
	*(*uint8)(unsafe.Add(a, uint32(cG+ce))) = uint8(pn)
	fm = 1
	dc = ce + fm
	dd = bN + fm
dc:
	if 2473 <= uint32(dc) {
		goto dd
	}
	if da&512 == 0 {
		fl = dc
		dN = dd
		goto c9
	}
	ce = dc
	da = int32(uint32(da) >> 1)
	bN = dd
	goto da
dd:
	if dd != 1598 {
		goto de
	}
	dS = 0
	de = dS
	dT = dS
	dU = dS
df:
	pr = m.G1
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(pr+558112+de))))
	fq = ps & 127
	fr = 0
	df = m.Env.PyUnicode_DecodeUTF8(m, cG+dT, fq, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = df
	if df == fr {
		dg = df
		goto y
	}
	if uint32(dU) < 30 {
		dg = df
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	pt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dg = pt
y:
	if dg != 0 {
		goto dg
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fs {
		goto q
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ft
	if ft != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	o = 0
	p = 1
	goto c
db:
	fn = bN + 2
	po = m.G1
	fo = po + 558480 + bN
	fp = int32(*(*int8)(unsafe.Add(a, uint32(fo))))
	dO = fp & 255
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(fo+1))))
	if fp <= -1 {
		goto dh
	}
	dP = fn
	db = cH
	dQ = dO
z:
	dR = db + 3
	if dR == 0 {
		goto di
	}
	base.MemoryCopy(m, cG+ce, cG+(ce-(dQ+db))+-3, dR)
di:
	dc = dR + ce
	dd = dP
	goto dc
dh:
	if !(base.I32_extend8_s(cH) < 0) {
		dP = fn
		db = cH & 31
		dQ = cH<<2&384 + dO
		goto z
	}
	pp = m.G1
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(pp+558480+bN+2))))
	dP = bN + 3
	db = pq
	dQ = cH<<7&16256 + dO
	goto z
A:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	o = o1
	p = o2
	goto c
de:
	v2 = m.G1
	v3 = m.G6
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	m.Env.PyErr_SetString(m, v4, v2+73750)
	a = m.M
	eW = 1
	eX = 0
	oZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < oZ {
		o = eX
		p = eW
		goto c
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = o0
	if o0 != 0 {
		o = eX
		p = eW
		goto c
	}
	o1 = eX
	o2 = eW
	goto A
dj:
	pv = m.G1
	dh = cG + fu
	fw = m.Env.PyBytes_FromStringAndSize(m, dh, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[204]))) = fw
	if fw == 0 {
		goto m
	}
	pw = m.G1
	fx = m.Env.PyBytes_FromStringAndSize(m, dh+21, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[205]))) = fx
	if fx == 0 {
		goto m
	}
	px = m.G1
	fy = m.Env.PyBytes_FromStringAndSize(m, dh+36, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[206]))) = fy
	if fy == 0 {
		goto m
	}
	py = m.G1
	fz = m.Env.PyBytes_FromStringAndSize(m, dh+52, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[207]))) = fz
	if fz == 0 {
		goto m
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fA {
		goto B
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fB
	if fB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	dV = 104
dk:
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz+846708+dV)))
	pB = m.Env.PyObject_Hash(m, pA)
	a = m.M
	if pB == -1 {
		goto q
	}
	fC = dV + 4
	if fC != 484 {
		dV = fC
		goto dk
	}
	pC = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = pC
	fD = 1
	cI = m.Env.PyTuple_Pack(m, fD, b)
	a = m.M
	if cI == 0 {
		goto dl
	}
	fE = m.G1
	fF = Fn9014(m, 0, fE+753600, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[208]))) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fG {
		fI = fF
		goto dm
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = fH
	if fH != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
dn:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[208])))
	fI = pE
dm:
	if fI != 0 {
		goto C
	}
dl:
	pF = m.Env.PyErr_Occurred(m)
	a = m.M
	if pF == 0 {
		goto C
	}
	o = fD
	p = 1
	goto c
dg:
	pu = m.G1
	*(*int32)(unsafe.Add(a, uint32(pu+846708+de+104))) = dg
	fu = dT + fq
	fv = dU + 1
	if fv != 91 {
		de = de + 4
		dT = fu
		dU = fv
		goto df
	}
	goto dj
m:
	eU = 1
	eV = 0
	oX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < oX {
		o = eV
		p = eU
		goto c
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = oY
	if oY == 0 {
		o1 = eV
		o2 = eU
		goto A
	}
	o = eV
	p = eU
	goto c
C:
	pG = m.Env.PyErr_Occurred(m)
	a = m.M
	if pG != 0 {
		goto h
	}
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[209])))
	if pI == 0 {
		goto do
	}
	dW = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[197])))
	pK = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[210])))
	pL = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[211])))
	pM = m.Env.PyObject_SetAttr(m, pJ, pK, pL)
	a = m.M
	if pM < 0 {
		goto h
	}
do:
	dX = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dX == 0 {
		goto h
	}
	pN = m.G1
	pO = m.Env.PyDict_GetItemString(m, dX, pN+19506)
	a = m.M
	if pO != 0 {
		goto dp
	}
	fJ = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[197])))
	pQ = m.Env.PyDict_SetItemString(m, dX, fJ+19506, pP)
	a = m.M
	if pQ < 0 {
		goto h
	}
dp:
	pR = Fn9015(m)
	a = m.M
	if pR < 0 {
		goto h
	}
	pS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pS
	fK = 1
	pT = m.G1
	fL = m.Env.PyTuple_FromArray(m, b+48, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[212]))) = fL
	if fL != 0 {
		goto dq
	}
	o = fK
	p = 1
	goto c
h:
	oW = 1
	o = oW
	p = oW
	goto c
dq:
	pU = Fn9016(m)
	a = m.M
	if pU < 0 {
		goto h
	}
	pV = Fn9017(m)
	a = m.M
	if pV < 0 {
		goto h
	}
	pW = m.G11
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pX
	bO = 1
	G = m.Env.PyTuple_FromArray(m, b+48, bO)
	a = m.M
	if G == 0 {
		o = bO
		p = 8
		goto c
	}
	fM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fM {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fM + 1
dr:
	di = 8
	ae = Fn9018(m, G)
	a = m.M
	if ae == 0 {
		dB = G
		eT = di
		goto r
	}
	fN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fN {
		goto D
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fO
	if fO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	dY = 0
	aL = Fn9019(m, ae)
	a = m.M
	if aL == dY {
		bG = G
		bH = di
		bI = ae
		bJ = dY
		goto i
	}
	dZ = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[213])))
	pY = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[214])))
	pZ = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[215])))
	ba = Fn9020(m, aL, ae, fP, fP, pY, pZ)
	a = m.M
	if ba != 0 {
		goto ds
	}
	h = G
	i = di
	j = aL
	k = ae
	l = 0
	n = dY
b:
	oM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < oM {
		goto E
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = oN
	if oN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if j == 0 {
		c0 = i
		c1 = k
		c2 = l
		c3 = n
		goto s
	}
	c = i
	d = j
	e = k
	f = l
	g = n
a:
	oO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oO {
		c0 = c
		c1 = e
		c2 = f
		c3 = g
		goto s
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oP
	if oP != 0 {
		c0 = c
		c1 = e
		c2 = f
		c3 = g
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c0 = c
	c1 = e
	c2 = f
	c3 = g
s:
	if c1 == 0 {
		c4 = c0
		c5 = c2
		c6 = c3
		goto t
	}
	q = c0
	r = c1
	s = c2
	t = c3
d:
	oQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < oQ {
		c4 = q
		c5 = s
		c6 = t
		goto t
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = oR
	if oR != 0 {
		c4 = q
		c5 = s
		c6 = t
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c4 = q
	c5 = s
	c6 = t
t:
	if c5 == 0 {
		c7 = c4
		c8 = c6
		goto u
	}
	aE = c4
	aF = c5
	aG = c6
f:
	oS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < oS {
		c7 = aE
		c8 = aG
		goto u
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = oT
	if oT != 0 {
		c7 = aE
		c8 = aG
		goto u
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	c7 = aE
	c8 = aG
u:
	if c8 == 0 {
		o = bO
		p = c7
		goto c
	}
	bL = c7
	bM = c8
k:
	oU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < oU {
		o = bO
		p = bL
		goto c
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = oV
	if oV != 0 {
		o = bO
		p = bL
		goto c
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	o = bO
	p = bL
	goto c
n:
	oL = 0
	h = dC
	i = dD
	j = dE
	k = dF
	l = oL
	n = oL
	goto b
r:
	dC = dB
	dD = eT
	dE = dB
	dF = 0
	goto n
j:
	oK = 0
	c = cd
	d = bK
	e = bK
	f = oK
	g = oK
	goto a
l:
	oJ = 0
	h = cW
	i = cX
	j = oJ
	k = cY
	l = cZ
	n = oJ
	goto b
o:
	oI = 0
	h = dx
	i = dy
	j = dz
	k = oI
	l = dA
	n = oI
	goto b
F:
	dC = oF
	dD = oG
	dE = 0
	dF = oH
	goto n
G:
	eS = 0
	c = oD
	d = oE
	e = eS
	f = eS
	g = eS
	goto a
e:
	oC = 0
	c = aI
	d = aJ
	e = oC
	f = oC
	g = aK
	goto a
p:
	c = dv
	d = cV
	e = 0
	f = cV
	g = dw
	goto a
v:
	q = eR
	r = du
	s = 0
	t = du
	goto d
i:
	oB = 0
	h = bG
	i = bH
	j = oB
	k = bI
	l = oB
	n = bJ
	goto b
ds:
	if ae == G {
		goto dt
	}
	fQ = 0
	p0 = m.G1
	p1 = m.Env.PyDict_SetItemString(m, ba, p0+83216, G)
	a = m.M
	if p1 < fQ {
		h = G
		i = di
		j = aL
		k = ae
		l = ba
		n = fQ
		goto b
	}
dt:
	fR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fR {
		goto H
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fS
	if fS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[213])))
	bP = Fn9021(m, aL, p3, ae, ba)
	a = m.M
	if bP == 0 {
		c = 8
		d = aL
		e = ae
		f = ba
		g = 0
		goto a
	}
	p4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	fT = 0
	fU = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[198])))
	p6 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[213])))
	p7 = m.Env.PyDict_SetItem(m, p5, p6, bP)
	a = m.M
	if !(fT <= p7) {
		h = bP
		i = 8
		j = aL
		k = ae
		l = ba
		n = fT
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fV {
		goto I
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fW
	if fW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
I:
	fX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fX {
		goto J
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fY
	if fY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
J:
	fZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fZ {
		goto K
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f0
	if f0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
K:
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f1 {
		goto L
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f2
	if f2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[213])))
	cf = Fn9022(m, p9)
	a = m.M
	if cf == 0 {
		o = bO
		p = 12
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cf
	H = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if H == 0 {
		f3 = 0
		q = 12
		r = cf
		s = f3
		t = f3
		goto d
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < f4 {
		goto M
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = f5
	if f5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
M:
	f6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f6 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = f6 + 1
du:
	d0 = 12
	af = Fn9018(m, H)
	a = m.M
	if af == 0 {
		cd = d0
		bK = H
		goto j
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f7 {
		goto N
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f8
	if f8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	f9 = 0
	aM = Fn9019(m, af)
	a = m.M
	if aM == 0 {
		c = d0
		d = H
		e = 0
		f = af
		g = f9
		goto a
	}
	d1 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[216])))
	qa = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[214])))
	qb = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[217])))
	bb = Fn9020(m, aM, af, ga, ga, qa, qb)
	a = m.M
	if bb == 0 {
		c = d0
		d = H
		e = aM
		f = af
		g = f9
		goto a
	}
	if af == H {
		goto dv
	}
	gb = 0
	qc = m.G1
	qd = m.Env.PyDict_SetItemString(m, bb, qc+83216, H)
	a = m.M
	if !(gb <= qd) {
		h = bb
		i = 12
		j = H
		k = aM
		l = af
		n = gb
		goto b
	}
dv:
	gc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gc {
		goto O
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gd
	if gd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	ge = 12
	qe = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[216])))
	bQ = Fn9021(m, aM, qf, af, bb)
	a = m.M
	if bQ == 0 {
		cW = bb
		cX = ge
		cY = aM
		cZ = af
		goto l
	}
	qg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	gf = 0
	gg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[198])))
	qi = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[216])))
	qj = m.Env.PyDict_SetItem(m, qh, qi, bQ)
	a = m.M
	if qj < gf {
		h = bb
		i = ge
		j = bQ
		k = aM
		l = af
		n = gf
		goto b
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gh {
		goto P
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gi
	if gi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
P:
	gj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gj {
		goto Q
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gk
	if gk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
Q:
	gl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gl {
		goto R
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gm
	if gm != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
R:
	gn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gn {
		goto S
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gp
	if gp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
S:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[216])))
	cg = Fn9022(m, ql)
	a = m.M
	if cg == 0 {
		o = 1
		p = 16
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cg
	w = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if w == 0 {
		aE = 16
		aF = cg
		aG = 0
		goto f
	}
	gq = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gq {
		goto T
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gr
	if gr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
T:
	gs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gs {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gs + 1
dw:
	ag = Fn9018(m, w)
	a = m.M
	if ag == 0 {
		q = 16
		r = w
		s = w
		t = 0
		goto d
	}
	gt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gt {
		goto U
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gu
	if gu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	cJ = 16
	d2 = 0
	aN = Fn9019(m, ag)
	a = m.M
	if aN == d2 {
		bG = ag
		bH = cJ
		bI = w
		bJ = d2
		goto i
	}
	d3 = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[218])))
	qm = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[214])))
	qn = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[219])))
	bc = Fn9020(m, aN, ag, gv, gv, qm, qn)
	a = m.M
	if bc == 0 {
		h = ag
		i = cJ
		j = 0
		k = w
		l = aN
		n = d2
		goto b
	}
	if ag == w {
		goto dx
	}
	gw = 0
	qo = m.G1
	qp = m.Env.PyDict_SetItemString(m, bc, qo+83216, w)
	a = m.M
	if qp < gw {
		h = ag
		i = cJ
		j = bc
		k = w
		l = aN
		n = gw
		goto b
	}
dx:
	gx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gx {
		goto V
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gy
	if gy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[218])))
	bR = Fn9021(m, aN, qr, ag, bc)
	a = m.M
	if bR == 0 {
		dx = ag
		dy = cJ
		dz = bc
		dA = aN
		goto o
	}
	qs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	gz = 0
	gA = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[198])))
	qu = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[218])))
	qv = m.Env.PyDict_SetItem(m, qt, qu, bR)
	a = m.M
	if qv < gz {
		h = ag
		i = cJ
		j = bc
		k = bR
		l = aN
		n = gz
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gB {
		goto W
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gC
	if gC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
W:
	gD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gD {
		goto X
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gE
	if gE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
X:
	gF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gF {
		goto Y
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gG
	if gG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Y:
	gH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gH {
		goto Z
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gI
	if gI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Z:
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[216])))
	ch = Fn9022(m, qx)
	a = m.M
	if ch == 0 {
		o = 1
		p = 20
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ch
	gJ = 20
	d4 = 0
	x = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if x == d4 {
		oF = ch
		oG = gJ
		oH = d4
		goto F
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gK {
		goto aa
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = gL
	if gL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aa:
	gM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gM {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gM + 1
dy:
	ah = Fn9018(m, x)
	a = m.M
	if ah == 0 {
		cW = x
		cX = gJ
		cY = d4
		cZ = x
		goto l
	}
	gN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gN {
		goto ab
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gO
	if gO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	aO = Fn9019(m, ah)
	a = m.M
	if aO == 0 {
		gP = 0
		c = 20
		d = ah
		e = gP
		f = x
		g = gP
		goto a
	}
	dj = 20
	d5 = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[220])))
	qy = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[214])))
	qz = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[221])))
	bd = Fn9020(m, aO, ah, gQ, gQ, qy, qz)
	a = m.M
	if bd == 0 {
		dx = aO
		dy = dj
		dz = ah
		dA = x
		goto o
	}
	if ah == x {
		goto dz
	}
	gR = 0
	qA = m.G1
	qB = m.Env.PyDict_SetItemString(m, bd, qA+83216, x)
	a = m.M
	if qB < gR {
		h = aO
		i = dj
		j = ah
		k = bd
		l = x
		n = gR
		goto b
	}
dz:
	gS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gS {
		goto ac
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gT
	if gT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[220])))
	bS = Fn9021(m, aO, qD, ah, bd)
	a = m.M
	if bS == 0 {
		dC = aO
		dD = dj
		dE = ah
		dF = bd
		goto n
	}
	qE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	gU = 0
	gV = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[198])))
	qG = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[220])))
	qH = m.Env.PyDict_SetItem(m, qF, qG, bS)
	a = m.M
	if qH < gU {
		h = aO
		i = dj
		j = ah
		k = bd
		l = bS
		n = gU
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gW {
		goto ad
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gX
	if gX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ad:
	gY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gY {
		goto ae
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gZ
	if gZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ae:
	g0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < g0 {
		goto af
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = g1
	if g1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
af:
	g2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g2 {
		goto ag
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g3
	if g3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ag:
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[213])))
	ci = Fn9022(m, qJ)
	a = m.M
	if ci == 0 {
		o = 1
		p = 24
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ci
	qK = m.G10
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qL
	I = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if I == 0 {
		oD = 24
		oE = ci
		goto G
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < g4 {
		goto ah
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = g5
	if g5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ah:
	g6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < g6 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = g6 + 1
dA:
	dk = 24
	ai = Fn9018(m, I)
	a = m.M
	if ai == 0 {
		dB = I
		eT = dk
		goto r
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < g7 {
		goto ai
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = g8
	if g8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	d6 = 0
	aP = Fn9019(m, ai)
	a = m.M
	if aP == d6 {
		bG = I
		bH = dk
		bI = ai
		bJ = d6
		goto i
	}
	d7 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[222])))
	qM = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[214])))
	qN = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[223])))
	be = Fn9020(m, aP, ai, g9, g9, qM, qN)
	a = m.M
	if be == 0 {
		h = I
		i = dk
		j = aP
		k = ai
		l = 0
		n = d6
		goto b
	}
	if ai == I {
		goto dB
	}
	ha = 0
	qO = m.G1
	qP = m.Env.PyDict_SetItemString(m, be, qO+83216, I)
	a = m.M
	if qP < ha {
		h = I
		i = dk
		j = aP
		k = ai
		l = be
		n = ha
		goto b
	}
dB:
	hb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hb {
		goto aj
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hc
	if hc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aj:
	qQ = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[222])))
	bT = Fn9021(m, aP, qR, ai, be)
	a = m.M
	if bT == 0 {
		c = 24
		d = aP
		e = ai
		f = be
		g = 0
		goto a
	}
	qS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	hd = 0
	he = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[198])))
	qU = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[222])))
	qV = m.Env.PyDict_SetItem(m, qT, qU, bT)
	a = m.M
	if !(hd <= qV) {
		h = bT
		i = 24
		j = aP
		k = ai
		l = be
		n = hd
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hf {
		goto ak
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hg
	if hg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ak:
	hh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hh {
		goto al
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hi
	if hi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
al:
	hj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hj {
		goto am
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hk
	if hk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
am:
	hl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hl {
		goto an
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hm
	if hm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
an:
	qW = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[213])))
	cj = Fn9022(m, qX)
	a = m.M
	if cj == 0 {
		o = 1
		p = 28
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	J = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if J == 0 {
		hn = 0
		q = 28
		r = cj
		s = hn
		t = hn
		goto d
	}
	ho = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ho {
		goto ao
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = hp
	if hp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
ao:
	hq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hq {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = hq + 1
dC:
	d8 = 28
	aj = Fn9018(m, J)
	a = m.M
	if aj == 0 {
		cd = d8
		bK = J
		goto j
	}
	hr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hr {
		goto ap
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hs
	if hs != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ap:
	ht = 0
	aQ = Fn9019(m, aj)
	a = m.M
	if aQ == 0 {
		c = d8
		d = J
		e = 0
		f = aj
		g = ht
		goto a
	}
	d9 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[224])))
	qY = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[214])))
	qZ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[225])))
	bf = Fn9020(m, aQ, aj, hu, hu, qY, qZ)
	a = m.M
	if bf == 0 {
		c = d8
		d = J
		e = aQ
		f = aj
		g = ht
		goto a
	}
	if aj == J {
		goto dD
	}
	hv = 0
	q0 = m.G1
	q1 = m.Env.PyDict_SetItemString(m, bf, q0+83216, J)
	a = m.M
	if !(hv <= q1) {
		h = bf
		i = 28
		j = J
		k = aQ
		l = aj
		n = hv
		goto b
	}
dD:
	hw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hw {
		goto aq
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hx
	if hx != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aq:
	hy = 28
	q2 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[224])))
	bU = Fn9021(m, aQ, q3, aj, bf)
	a = m.M
	if bU == 0 {
		cW = bf
		cX = hy
		cY = aQ
		cZ = aj
		goto l
	}
	q4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	hz = 0
	hA = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[198])))
	q6 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[224])))
	q7 = m.Env.PyDict_SetItem(m, q5, q6, bU)
	a = m.M
	if q7 < hz {
		h = bf
		i = hy
		j = bU
		k = aQ
		l = aj
		n = hz
		goto b
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hB {
		goto ar
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hC
	if hC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ar:
	hD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hD {
		goto as
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hE
	if hE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
as:
	hF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hF {
		goto at
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hG
	if hG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
at:
	hH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hH {
		goto au
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hI
	if hI != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
au:
	q8 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[213])))
	ck = Fn9022(m, q9)
	a = m.M
	if ck == 0 {
		o = 1
		p = 32
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ck
	y = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if y == 0 {
		aE = 32
		aF = ck
		aG = 0
		goto f
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hJ {
		goto av
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hK
	if hK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
av:
	hL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hL {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hL + 1
dE:
	ak = Fn9018(m, y)
	a = m.M
	if ak == 0 {
		q = 32
		r = y
		s = y
		t = 0
		goto d
	}
	hM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hM {
		goto aw
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hN
	if hN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	cK = 32
	ea = 0
	aR = Fn9019(m, ak)
	a = m.M
	if aR == ea {
		bG = ak
		bH = cK
		bI = y
		bJ = ea
		goto i
	}
	eb = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[226])))
	ra = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[214])))
	rb = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[227])))
	bg = Fn9020(m, aR, ak, hO, hO, ra, rb)
	a = m.M
	if bg == 0 {
		h = ak
		i = cK
		j = 0
		k = y
		l = aR
		n = ea
		goto b
	}
	if ak == y {
		goto dF
	}
	hP = 0
	rc = m.G1
	rd = m.Env.PyDict_SetItemString(m, bg, rc+83216, y)
	a = m.M
	if rd < hP {
		h = ak
		i = cK
		j = bg
		k = y
		l = aR
		n = hP
		goto b
	}
dF:
	hQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hQ {
		goto ax
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hR
	if hR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[226])))
	bV = Fn9021(m, aR, rf, ak, bg)
	a = m.M
	if bV == 0 {
		dx = ak
		dy = cK
		dz = bg
		dA = aR
		goto o
	}
	rg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	hS = 0
	hT = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[198])))
	ri = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[226])))
	rj = m.Env.PyDict_SetItem(m, rh, ri, bV)
	a = m.M
	if rj < hS {
		h = ak
		i = cK
		j = bg
		k = bV
		l = aR
		n = hS
		goto b
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hU {
		goto ay
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hV
	if hV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ay:
	hW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hW {
		goto az
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hX
	if hX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
az:
	hY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hY {
		goto aA
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hZ
	if hZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aA:
	h0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < h0 {
		goto aB
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h1
	if h1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aB:
	rk = m.G25
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rl
	z = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if z == 0 {
		o = 1
		p = 37
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h2 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = h2 + 1
dG:
	dl = 37
	K = Fn9018(m, z)
	a = m.M
	if K == 0 {
		ec = 0
		h = z
		i = dl
		j = ec
		k = ec
		l = z
		n = ec
		goto b
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h3 {
		goto aC
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h4
	if h4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aC:
	ed = 0
	al = Fn9019(m, K)
	a = m.M
	if al == ed {
		eN = z
		eO = dl
		eP = K
		eQ = ed
		goto w
	}
	ee = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[228])))
	rm = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[214])))
	rn = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[229])))
	aa = Fn9020(m, al, K, h5, h5, rm, rn)
	a = m.M
	if aa != 0 {
		goto dH
	}
	h = z
	i = dl
	j = K
	k = 0
	l = al
	n = ed
	goto b
w:
	oA = 0
	h = eN
	i = eO
	j = eP
	k = oA
	l = oA
	n = eQ
	goto b
dH:
	if K == z {
		goto dI
	}
	h6 = 0
	ro = m.G1
	rp = m.Env.PyDict_SetItemString(m, aa, ro+83216, z)
	a = m.M
	if rp < h6 {
		h = z
		i = dl
		j = K
		k = aa
		l = al
		n = h6
		goto b
	}
dI:
	h7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h7 {
		goto aD
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h8
	if h8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	h9 = 0
	bh = m.Env.PyList_New(m, h9)
	a = m.M
	if bh == 0 {
		c = 37
		d = K
		e = aa
		f = al
		g = h9
		goto a
	}
	ia = 40
	cL = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[230])))
	rr = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[214])))
	rs = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[198])))
	rt = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[231])))
	aS = Fn9023(m, cL+753536, rq, rr, rs, rt)
	a = m.M
	if aS == 0 {
		h = bh
		i = ia
		j = K
		k = aa
		l = al
		n = 0
		goto b
	}
	ru = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	rv = m.Env.PyList_Append(m, bh, aS)
	a = m.M
	rw = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(aS)+64)) = ef
	ib = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < ib {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = ib + 1
dJ:
	rx = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ry = m.G9
	rz = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[232])))
	if rx != ry {
		goto dK
	}
	rA = m.Env.PyDict_SetItem(m, aa, ic, aS)
	a = m.M
	id = rA
dL:
	if id < 0 {
		h = bh
		i = ia
		j = K
		k = aa
		l = al
		n = aS
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ie {
		goto aE
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ig
	if ig != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aE:
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[228])))
	bC = Fn9021(m, al, rD, K, aa)
	a = m.M
	if bC != 0 {
		goto dM
	}
	h = bh
	i = 37
	j = K
	k = aa
	l = al
	n = 0
	goto b
dK:
	rB = m.Env.PyObject_SetItem(m, aa, ic, aS)
	a = m.M
	id = rB
	goto dL
dM:
	rE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	Fn9024(m, bh, bC)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ih {
		goto aF
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ii
	if ii != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aF:
	ij = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[198])))
	rG = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[228])))
	rH = m.Env.PyDict_SetItem(m, rF, rG, bC)
	a = m.M
	if !(0 <= rH) {
		c = 37
		d = K
		e = aa
		f = al
		g = bC
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ik {
		goto aG
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = il
	if il != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aG:
	im = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < im {
		goto aH
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = in
	if in != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aH:
	io = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < io {
		goto aI
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ip
	if ip != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aI:
	iq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iq {
		goto aJ
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ir
	if ir != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aJ:
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[228])))
	cl = Fn9022(m, rJ)
	a = m.M
	if cl == 0 {
		o = 1
		p = 45
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cl
	is = 45
	eg = 0
	L = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if L == eg {
		aI = is
		aJ = cl
		aK = eg
		goto e
	}
	it = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < it {
		goto aK
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iu
	if iu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aK:
	iv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iv {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = iv + 1
dN:
	am = Fn9018(m, L)
	a = m.M
	if am == 0 {
		dv = is
		cV = L
		dw = eg
		goto p
	}
	iw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iw {
		goto aL
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ix
	if ix != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	aT = Fn9019(m, am)
	a = m.M
	if aT == 0 {
		q = 45
		r = am
		s = L
		t = 0
		goto d
	}
	dm = 45
	eh = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[233])))
	rK = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[214])))
	rL = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[234])))
	bi = Fn9020(m, aT, am, iy, iy, rK, rL)
	a = m.M
	if bi == 0 {
		c = dm
		d = aT
		e = am
		f = L
		g = 0
		goto a
	}
	if am == L {
		goto dO
	}
	rM = m.G1
	rN = m.Env.PyDict_SetItemString(m, bi, rM+83216, L)
	a = m.M
	if rN < 0 {
		c = dm
		d = aT
		e = am
		f = L
		g = bi
		goto a
	}
dO:
	iz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iz {
		goto aM
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iA
	if iA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aM:
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[233])))
	bW = Fn9021(m, aT, rP, am, bi)
	a = m.M
	if bW == 0 {
		c = dm
		d = aT
		e = am
		f = 0
		g = bi
		goto a
	}
	rQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	iB = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[198])))
	rS = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[233])))
	rT = m.Env.PyDict_SetItem(m, rR, rS, bW)
	a = m.M
	if rT < 0 {
		c = dm
		d = aT
		e = am
		f = bW
		g = bi
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iC {
		goto aN
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iD
	if iD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aN:
	iE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iE {
		goto aO
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iF
	if iF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aO:
	iG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iG {
		goto aP
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iH
	if iH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aP:
	iI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iI {
		goto aQ
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iJ
	if iJ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aQ:
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[228])))
	cm = Fn9022(m, rV)
	a = m.M
	if cm == 0 {
		o = 1
		p = 48
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cm
	N = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if N == 0 {
		iK = 0
		q = 48
		r = cm
		s = iK
		t = iK
		goto d
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iL {
		goto aR
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iM
	if iM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aR:
	iN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iN {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = iN + 1
dP:
	dn = 48
	an = Fn9018(m, N)
	a = m.M
	if an == 0 {
		cd = dn
		bK = N
		goto j
	}
	iO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iO {
		goto aS
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iP
	if iP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	aU = Fn9019(m, an)
	a = m.M
	if aU == 0 {
		aI = dn
		aJ = N
		aK = an
		goto e
	}
	ei = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[235])))
	rW = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[214])))
	rX = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[236])))
	bj = Fn9020(m, aU, an, iQ, iQ, rW, rX)
	a = m.M
	if bj == 0 {
		c = dn
		d = N
		e = aU
		f = 0
		g = an
		goto a
	}
	if an == N {
		goto dQ
	}
	rY = m.G1
	rZ = m.Env.PyDict_SetItemString(m, bj, rY+83216, N)
	a = m.M
	if rZ < 0 {
		c = dn
		d = N
		e = aU
		f = bj
		g = an
		goto a
	}
dQ:
	iR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iR {
		goto aT
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iS
	if iS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aT:
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[235])))
	bX = Fn9021(m, aU, r1, an, bj)
	a = m.M
	if bX == 0 {
		q = 48
		r = aU
		s = bj
		t = an
		goto d
	}
	r2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	iT = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[198])))
	r4 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[235])))
	r5 = m.Env.PyDict_SetItem(m, r3, r4, bX)
	a = m.M
	if !(0 <= r5) {
		c = 48
		d = bX
		e = aU
		f = bj
		g = an
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iU {
		goto aU
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iV
	if iV != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aU:
	iW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iW {
		goto aV
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iX
	if iX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aV:
	iY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iY {
		goto aW
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iZ
	if iZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aW:
	i0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < i0 {
		goto aX
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = i1
	if i1 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aX:
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[228])))
	cn = Fn9022(m, r7)
	a = m.M
	if cn == 0 {
		o = 1
		p = 51
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	O = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if O == 0 {
		bL = 51
		bM = cn
		goto k
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < i2 {
		goto aY
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = i3
	if i3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aY:
	i4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i4 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = i4 + 1
dR:
	ej = 51
	ao = Fn9018(m, O)
	a = m.M
	if ao == 0 {
		eR = ej
		du = O
		goto v
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i5 {
		goto aZ
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i6
	if i6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aZ:
	aV = Fn9019(m, ao)
	a = m.M
	if aV == 0 {
		q = ej
		r = O
		s = ao
		t = 0
		goto d
	}
	ek = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[237])))
	r8 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[214])))
	r9 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[238])))
	bk = Fn9020(m, aV, ao, i7, i7, r8, r9)
	a = m.M
	if bk == 0 {
		q = ej
		r = O
		s = ao
		t = aV
		goto d
	}
	if ao == O {
		goto dS
	}
	sa = m.G1
	sb = m.Env.PyDict_SetItemString(m, bk, sa+83216, O)
	a = m.M
	if !(0 <= sb) {
		c = 51
		d = bk
		e = O
		f = ao
		g = aV
		goto a
	}
dS:
	i8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i8 {
		goto a0
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i9
	if i9 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a0:
	ja = 51
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[237])))
	bY = Fn9021(m, aV, sd, ao, bk)
	a = m.M
	if bY == 0 {
		c = ja
		d = bk
		e = 0
		f = ao
		g = aV
		goto a
	}
	se = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	jb = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[198])))
	sg = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[237])))
	sh = m.Env.PyDict_SetItem(m, sf, sg, bY)
	a = m.M
	if sh < 0 {
		c = ja
		d = bk
		e = bY
		f = ao
		g = aV
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jc {
		goto a1
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jd
	if jd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
a1:
	je = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < je {
		goto a2
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jf
	if jf != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a2:
	jg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jg {
		goto a3
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jh
	if jh != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a3:
	ji = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ji {
		goto a4
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jj
	if jj != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a4:
	si = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[228])))
	co = Fn9022(m, sj)
	a = m.M
	if co == 0 {
		o = 1
		p = 54
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	jk = 54
	A = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if A == 0 {
		aE = jk
		aF = co
		aG = 0
		goto f
	}
	jl = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jl {
		goto a5
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jm
	if jm != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
a5:
	jn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jn {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jn + 1
dT:
	ap = Fn9018(m, A)
	a = m.M
	if ap == 0 {
		aE = jk
		aF = A
		aG = A
		goto f
	}
	jo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jo {
		goto a6
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jp
	if jp != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a6:
	cM = 54
	aW = Fn9019(m, ap)
	a = m.M
	if aW == 0 {
		aI = cM
		aJ = ap
		aK = A
		goto e
	}
	el = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[239])))
	sk = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[214])))
	sl = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[240])))
	bl = Fn9020(m, aW, ap, jq, jq, sk, sl)
	a = m.M
	if bl == 0 {
		c = cM
		d = ap
		e = 0
		f = aW
		g = A
		goto a
	}
	if ap == A {
		goto dU
	}
	sm = m.G1
	sn = m.Env.PyDict_SetItemString(m, bl, sm+83216, A)
	a = m.M
	if sn < 0 {
		c = cM
		d = ap
		e = bl
		f = aW
		g = A
		goto a
	}
dU:
	jr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jr {
		goto a7
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = js
	if js != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a7:
	so = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[239])))
	bZ = Fn9021(m, aW, sp, ap, bl)
	a = m.M
	if bZ == 0 {
		c = cM
		d = ap
		e = bl
		f = aW
		g = 0
		goto a
	}
	sq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	jt = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[198])))
	ss = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[239])))
	st = m.Env.PyDict_SetItem(m, sr, ss, bZ)
	a = m.M
	if st < 0 {
		c = cM
		d = ap
		e = bl
		f = aW
		g = bZ
		goto a
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ju {
		goto a8
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jv
	if jv != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
a8:
	jw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jw {
		goto a9
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jx
	if jx != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
a9:
	jy = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jy {
		goto ba
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jz
	if jz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ba:
	jA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jA {
		goto bb
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jB
	if jB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bb:
	su = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[228])))
	cp = Fn9022(m, sv)
	a = m.M
	if cp == 0 {
		o = 1
		p = 57
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cp
	jC = 57
	em = 0
	P = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if P == em {
		aI = jC
		aJ = cp
		aK = em
		goto e
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jD {
		goto bc
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jE
	if jE != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bc:
	jF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jF {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = jF + 1
dV:
	aq = Fn9018(m, P)
	a = m.M
	if aq == 0 {
		dv = jC
		cV = P
		dw = em
		goto p
	}
	jG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jG {
		goto bd
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jH
	if jH != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bd:
	aX = Fn9019(m, aq)
	a = m.M
	if aX == 0 {
		q = 57
		r = aq
		s = P
		t = 0
		goto d
	}
	do = 57
	en = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[241])))
	sw = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[214])))
	sx = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[242])))
	bm = Fn9020(m, aX, aq, jI, jI, sw, sx)
	a = m.M
	if bm == 0 {
		c = do
		d = aX
		e = aq
		f = P
		g = 0
		goto a
	}
	if aq == P {
		goto dW
	}
	sy = m.G1
	sz = m.Env.PyDict_SetItemString(m, bm, sy+83216, P)
	a = m.M
	if sz < 0 {
		c = do
		d = aX
		e = aq
		f = P
		g = bm
		goto a
	}
dW:
	jJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jJ {
		goto be
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jK
	if jK != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
be:
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[241])))
	b0 = Fn9021(m, aX, sB, aq, bm)
	a = m.M
	if b0 == 0 {
		c = do
		d = aX
		e = aq
		f = 0
		g = bm
		goto a
	}
	sC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	jL = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[198])))
	sE = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[241])))
	sF = m.Env.PyDict_SetItem(m, sD, sE, b0)
	a = m.M
	if sF < 0 {
		c = do
		d = aX
		e = aq
		f = b0
		g = bm
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jM {
		goto bf
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jN
	if jN != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bf:
	jO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jO {
		goto bg
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jP
	if jP != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bg:
	jQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jQ {
		goto bh
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jR
	if jR != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bh:
	jS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jS {
		goto bi
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jT
	if jT != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bi:
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[228])))
	cq = Fn9022(m, sH)
	a = m.M
	if cq == 0 {
		o = 1
		p = 60
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cq
	Q = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Q == 0 {
		jU = 0
		q = 60
		r = cq
		s = jU
		t = jU
		goto d
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jV {
		goto bj
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jW
	if jW != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bj:
	jX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jX {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = jX + 1
dX:
	dp = 60
	ar = Fn9018(m, Q)
	a = m.M
	if ar == 0 {
		cd = dp
		bK = Q
		goto j
	}
	jY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jY {
		goto bk
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jZ
	if jZ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bk:
	aY = Fn9019(m, ar)
	a = m.M
	if aY == 0 {
		aI = dp
		aJ = Q
		aK = ar
		goto e
	}
	eo = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[243])))
	sI = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[214])))
	sJ = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[244])))
	bn = Fn9020(m, aY, ar, j0, j0, sI, sJ)
	a = m.M
	if bn == 0 {
		c = dp
		d = Q
		e = aY
		f = 0
		g = ar
		goto a
	}
	if ar == Q {
		goto dY
	}
	sK = m.G1
	sL = m.Env.PyDict_SetItemString(m, bn, sK+83216, Q)
	a = m.M
	if sL < 0 {
		c = dp
		d = Q
		e = aY
		f = bn
		g = ar
		goto a
	}
dY:
	j1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < j1 {
		goto bl
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = j2
	if j2 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bl:
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[243])))
	b1 = Fn9021(m, aY, sN, ar, bn)
	a = m.M
	if b1 == 0 {
		q = 60
		r = aY
		s = bn
		t = ar
		goto d
	}
	sO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	j3 = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[198])))
	sQ = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[243])))
	sR = m.Env.PyDict_SetItem(m, sP, sQ, b1)
	a = m.M
	if !(0 <= sR) {
		c = 60
		d = b1
		e = aY
		f = bn
		g = ar
		goto a
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < j4 {
		goto bm
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = j5
	if j5 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bm:
	j6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < j6 {
		goto bn
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = j7
	if j7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bn:
	j8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < j8 {
		goto bo
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = j9
	if j9 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bo:
	ka = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ka {
		goto bp
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kb
	if kb != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bp:
	sS = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[243])))
	cr = Fn9022(m, sT)
	a = m.M
	if cr == 0 {
		o = 1
		p = 63
		goto c
	}
	kc = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[198])))
	sV = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[245])))
	sW = m.Env.PyDict_SetItem(m, sU, sV, cr)
	a = m.M
	if !(0 <= sW) {
		bL = 63
		bM = cr
		goto k
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kd {
		goto bq
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ke
	if ke != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bq:
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[228])))
	cs = Fn9022(m, sY)
	a = m.M
	if cs == 0 {
		o = 1
		p = 65
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs
	R = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if R == 0 {
		bL = 65
		bM = cs
		goto k
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kf {
		goto br
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kg
	if kg != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
br:
	kh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kh {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = kh + 1
dZ:
	ep = 65
	as = Fn9018(m, R)
	a = m.M
	if as == 0 {
		eR = ep
		du = R
		goto v
	}
	ki = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ki {
		goto bs
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kj
	if kj != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bs:
	aZ = Fn9019(m, as)
	a = m.M
	if aZ == 0 {
		q = ep
		r = R
		s = as
		t = 0
		goto d
	}
	eq = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[246])))
	sZ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[214])))
	s0 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[247])))
	bo = Fn9020(m, aZ, as, kk, kk, sZ, s0)
	a = m.M
	if bo == 0 {
		q = ep
		r = R
		s = as
		t = aZ
		goto d
	}
	if as == R {
		goto d0
	}
	s1 = m.G1
	s2 = m.Env.PyDict_SetItemString(m, bo, s1+83216, R)
	a = m.M
	if !(0 <= s2) {
		c = 65
		d = bo
		e = R
		f = as
		g = aZ
		goto a
	}
d0:
	kl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kl {
		goto bt
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = km
	if km != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bt:
	kn = 65
	s3 = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[246])))
	b2 = Fn9021(m, aZ, s4, as, bo)
	a = m.M
	if b2 == 0 {
		c = kn
		d = bo
		e = 0
		f = as
		g = aZ
		goto a
	}
	s5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	ko = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[198])))
	s7 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[246])))
	s8 = m.Env.PyDict_SetItem(m, s6, s7, b2)
	a = m.M
	if s8 < 0 {
		c = kn
		d = bo
		e = b2
		f = as
		g = aZ
		goto a
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kp {
		goto bu
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kq
	if kq != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bu:
	kr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kr {
		goto bv
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ks
	if ks != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bv:
	kt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kt {
		goto bw
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ku
	if ku != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bw:
	kv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kv {
		goto bx
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kw
	if kw != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bx:
	s9 = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[228])))
	ct = Fn9022(m, ta)
	a = m.M
	if ct == 0 {
		o = 1
		p = 68
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ct
	kx = 68
	B = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if B == 0 {
		aE = kx
		aF = ct
		aG = 0
		goto f
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ky {
		goto by
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kz
	if kz != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
by:
	kA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kA {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = kA + 1
d1:
	at = Fn9018(m, B)
	a = m.M
	if at == 0 {
		aE = kx
		aF = B
		aG = B
		goto f
	}
	kB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kB {
		goto bz
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kC
	if kC != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bz:
	cN = 68
	a0 = Fn9019(m, at)
	a = m.M
	if a0 == 0 {
		aI = cN
		aJ = at
		aK = B
		goto e
	}
	er = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[248])))
	tb = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[214])))
	tc = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[249])))
	bp = Fn9020(m, a0, at, kD, kD, tb, tc)
	a = m.M
	if bp == 0 {
		c = cN
		d = at
		e = 0
		f = a0
		g = B
		goto a
	}
	if at == B {
		goto d2
	}
	td = m.G1
	te = m.Env.PyDict_SetItemString(m, bp, td+83216, B)
	a = m.M
	if te < 0 {
		c = cN
		d = at
		e = bp
		f = a0
		g = B
		goto a
	}
d2:
	kE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kE {
		goto bA
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kF
	if kF != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bA:
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[248])))
	b3 = Fn9021(m, a0, tg, at, bp)
	a = m.M
	if b3 == 0 {
		c = cN
		d = at
		e = bp
		f = a0
		g = 0
		goto a
	}
	th = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	kG = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[198])))
	tj = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[248])))
	tk = m.Env.PyDict_SetItem(m, ti, tj, b3)
	a = m.M
	if tk < 0 {
		c = cN
		d = at
		e = bp
		f = a0
		g = b3
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kH {
		goto bB
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = kI
	if kI != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bB:
	kJ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kJ {
		goto bC
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = kK
	if kK != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bC:
	kL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kL {
		goto bD
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kM
	if kM != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bD:
	kN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kN {
		goto bE
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kO
	if kO != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bE:
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[228])))
	cu = Fn9022(m, tm)
	a = m.M
	if cu == 0 {
		o = 1
		p = 71
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cu
	kP = 71
	es = 0
	S = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if S == es {
		aI = kP
		aJ = cu
		aK = es
		goto e
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kQ {
		goto bF
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kR
	if kR != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bF:
	kS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kS {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = kS + 1
d3:
	au = Fn9018(m, S)
	a = m.M
	if au == 0 {
		dv = kP
		cV = S
		dw = es
		goto p
	}
	kT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kT {
		goto bG
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = kU
	if kU != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bG:
	a1 = Fn9019(m, au)
	a = m.M
	if a1 == 0 {
		q = 71
		r = au
		s = S
		t = 0
		goto d
	}
	dq = 71
	et = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[250])))
	tn = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[214])))
	to = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[251])))
	bq = Fn9020(m, a1, au, kV, kV, tn, to)
	a = m.M
	if bq == 0 {
		c = dq
		d = a1
		e = au
		f = S
		g = 0
		goto a
	}
	if au == S {
		goto d4
	}
	tp = m.G1
	tq = m.Env.PyDict_SetItemString(m, bq, tp+83216, S)
	a = m.M
	if tq < 0 {
		c = dq
		d = a1
		e = au
		f = S
		g = bq
		goto a
	}
d4:
	kW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kW {
		goto bH
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = kX
	if kX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bH:
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[250])))
	b4 = Fn9021(m, a1, ts, au, bq)
	a = m.M
	if b4 == 0 {
		c = dq
		d = a1
		e = au
		f = 0
		g = bq
		goto a
	}
	tt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	kY = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[198])))
	tv = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[250])))
	tw = m.Env.PyDict_SetItem(m, tu, tv, b4)
	a = m.M
	if tw < 0 {
		c = dq
		d = a1
		e = au
		f = b4
		g = bq
		goto a
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < kZ {
		goto bI
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = k0
	if k0 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bI:
	k1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < k1 {
		goto bJ
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = k2
	if k2 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bJ:
	k3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < k3 {
		goto bK
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = k4
	if k4 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bK:
	k5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < k5 {
		goto bL
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = k6
	if k6 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bL:
	tx = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[228])))
	cv = Fn9022(m, ty)
	a = m.M
	if cv == 0 {
		o = 1
		p = 74
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cv
	T = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if T == 0 {
		k7 = 0
		q = 74
		r = cv
		s = k7
		t = k7
		goto d
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < k8 {
		goto bM
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = k9
	if k9 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bM:
	la = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < la {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = la + 1
d5:
	dr = 74
	av = Fn9018(m, T)
	a = m.M
	if av == 0 {
		cd = dr
		bK = T
		goto j
	}
	lb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < lb {
		goto bN
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = lc
	if lc != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bN:
	a2 = Fn9019(m, av)
	a = m.M
	if a2 == 0 {
		aI = dr
		aJ = T
		aK = av
		goto e
	}
	eu = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[252])))
	tz = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[214])))
	tA = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[253])))
	br = Fn9020(m, a2, av, ld, ld, tz, tA)
	a = m.M
	if br == 0 {
		c = dr
		d = T
		e = a2
		f = 0
		g = av
		goto a
	}
	if av == T {
		goto d6
	}
	tB = m.G1
	tC = m.Env.PyDict_SetItemString(m, br, tB+83216, T)
	a = m.M
	if tC < 0 {
		c = dr
		d = T
		e = a2
		f = br
		g = av
		goto a
	}
d6:
	le = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < le {
		goto bO
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = lf
	if lf != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bO:
	tD = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[252])))
	b5 = Fn9021(m, a2, tE, av, br)
	a = m.M
	if b5 == 0 {
		q = 74
		r = a2
		s = br
		t = av
		goto d
	}
	tF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	lg = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[198])))
	tH = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[252])))
	tI = m.Env.PyDict_SetItem(m, tG, tH, b5)
	a = m.M
	if !(0 <= tI) {
		c = 74
		d = b5
		e = a2
		f = br
		g = av
		goto a
	}
	lh = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < lh {
		goto bP
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = li
	if li != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bP:
	lj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lj {
		goto bQ
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = lk
	if lk != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bQ:
	ll = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ll {
		goto bR
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lm
	if lm != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bR:
	ln = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ln {
		goto bS
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = lo
	if lo != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bS:
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[228])))
	cw = Fn9022(m, tK)
	a = m.M
	if cw == 0 {
		o = 1
		p = 77
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cw
	U = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if U == 0 {
		bL = 77
		bM = cw
		goto k
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lp {
		goto bT
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lq
	if lq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bT:
	lr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lr {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = lr + 1
d7:
	ev = 77
	aw = Fn9018(m, U)
	a = m.M
	if aw == 0 {
		eR = ev
		du = U
		goto v
	}
	ls = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ls {
		goto bU
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lt
	if lt != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bU:
	a3 = Fn9019(m, aw)
	a = m.M
	if a3 == 0 {
		q = ev
		r = U
		s = aw
		t = 0
		goto d
	}
	ew = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[254])))
	tL = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[214])))
	tM = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[255])))
	bs = Fn9020(m, a3, aw, lu, lu, tL, tM)
	a = m.M
	if bs == 0 {
		q = ev
		r = U
		s = aw
		t = a3
		goto d
	}
	if aw == U {
		goto d8
	}
	tN = m.G1
	tO = m.Env.PyDict_SetItemString(m, bs, tN+83216, U)
	a = m.M
	if !(0 <= tO) {
		c = 77
		d = bs
		e = U
		f = aw
		g = a3
		goto a
	}
d8:
	lv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lv {
		goto bV
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lw
	if lw != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bV:
	lx = 77
	tP = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[254])))
	b6 = Fn9021(m, a3, tQ, aw, bs)
	a = m.M
	if b6 == 0 {
		c = lx
		d = bs
		e = 0
		f = aw
		g = a3
		goto a
	}
	tR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	ly = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[198])))
	tT = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[254])))
	tU = m.Env.PyDict_SetItem(m, tS, tT, b6)
	a = m.M
	if tU < 0 {
		c = lx
		d = bs
		e = b6
		f = aw
		g = a3
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < lz {
		goto bW
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = lA
	if lA != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bW:
	lB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lB {
		goto bX
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = lC
	if lC != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bX:
	lD = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lD {
		goto bY
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lE
	if lE != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bY:
	lF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lF {
		goto bZ
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lG
	if lG != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bZ:
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[228])))
	cx = Fn9022(m, tW)
	a = m.M
	if cx == 0 {
		o = 1
		p = 80
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	lH = 80
	C = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if C == 0 {
		aE = lH
		aF = cx
		aG = 0
		goto f
	}
	lI = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lI {
		goto b0
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = lJ
	if lJ != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
b0:
	lK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lK {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = lK + 1
d9:
	ax = Fn9018(m, C)
	a = m.M
	if ax == 0 {
		aE = lH
		aF = C
		aG = C
		goto f
	}
	lL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lL {
		goto b1
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lM
	if lM != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
b1:
	cO = 80
	a4 = Fn9019(m, ax)
	a = m.M
	if a4 == 0 {
		aI = cO
		aJ = ax
		aK = C
		goto e
	}
	ex = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[256])))
	tX = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[214])))
	tY = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[257])))
	bt = Fn9020(m, a4, ax, lN, lN, tX, tY)
	a = m.M
	if bt == 0 {
		c = cO
		d = ax
		e = 0
		f = a4
		g = C
		goto a
	}
	if ax == C {
		goto ea
	}
	tZ = m.G1
	t0 = m.Env.PyDict_SetItemString(m, bt, tZ+83216, C)
	a = m.M
	if t0 < 0 {
		c = cO
		d = ax
		e = bt
		f = a4
		g = C
		goto a
	}
ea:
	lO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lO {
		goto b2
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lP
	if lP != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
b2:
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[256])))
	b7 = Fn9021(m, a4, t2, ax, bt)
	a = m.M
	if b7 == 0 {
		c = cO
		d = ax
		e = bt
		f = a4
		g = 0
		goto a
	}
	t3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	lQ = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[198])))
	t5 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[256])))
	t6 = m.Env.PyDict_SetItem(m, t4, t5, b7)
	a = m.M
	if t6 < 0 {
		c = cO
		d = ax
		e = bt
		f = a4
		g = b7
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lR {
		goto b3
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lS
	if lS != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
b3:
	lT = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < lT {
		goto b4
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lU
	if lU != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
b4:
	lV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lV {
		goto b5
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lW
	if lW != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
b5:
	lX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lX {
		goto b6
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lY
	if lY != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
b6:
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[228])))
	cy = Fn9022(m, t8)
	a = m.M
	if cy == 0 {
		o = 1
		p = 85
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy
	lZ = 85
	ey = 0
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == ey {
		aI = lZ
		aJ = cy
		aK = ey
		goto e
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < l1 {
		goto b7
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = l2
	if l2 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
b7:
	l3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < l3 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = l3 + 1
eb:
	W = Fn9018(m, V)
	a = m.M
	if W == 0 {
		dv = lZ
		cV = V
		dw = ey
		goto p
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < l4 {
		goto b8
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = l5
	if l5 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b8:
	ay = Fn9019(m, W)
	a = m.M
	if ay == 0 {
		q = 85
		r = W
		s = V
		t = 0
		goto d
	}
	ds = 85
	ez = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[258])))
	t9 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[214])))
	ua = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[259])))
	ab = Fn9020(m, ay, W, l6, l6, t9, ua)
	a = m.M
	if ab == 0 {
		c = ds
		d = ay
		e = W
		f = V
		g = 0
		goto a
	}
	if W == V {
		goto ec
	}
	ub = m.G1
	uc = m.Env.PyDict_SetItemString(m, ab, ub+83216, V)
	a = m.M
	if uc < 0 {
		c = ds
		d = ay
		e = W
		f = V
		g = ab
		goto a
	}
ec:
	l7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < l7 {
		goto b9
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = l8
	if l8 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b9:
	bu = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bu == 0 {
		c = ds
		d = ay
		e = W
		f = 0
		g = ab
		goto a
	}
	cP = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[260])))
	ue = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[214])))
	uf = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[198])))
	ug = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[261])))
	bv = Fn9023(m, cP+753552, ud, ue, uf, ug)
	a = m.M
	if bv == 0 {
		c = 88
		d = ay
		e = W
		f = bu
		g = ab
		goto a
	}
	uh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	ui = m.Env.PyList_Append(m, bu, bv)
	a = m.M
	uj = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	uk = m.G9
	ul = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[232])))
	if uj != uk {
		goto ed
	}
	um = m.Env.PyDict_SetItem(m, ab, l9, bv)
	a = m.M
	ma = um
ee:
	if 0 <= ma {
		goto ef
	}
	h = bv
	i = 88
	j = ay
	k = W
	l = bu
	n = ab
	goto b
ed:
	un = m.Env.PyObject_SetItem(m, ab, l9, bv)
	a = m.M
	ma = un
	goto ee
ef:
	mb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mb {
		goto ca
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mc
	if mc != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ca:
	uo = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[258])))
	bD = Fn9021(m, ay, up, W, ab)
	a = m.M
	if bD == 0 {
		c = ds
		d = ay
		e = W
		f = bu
		g = ab
		goto a
	}
	uq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	Fn9024(m, bu, bD)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < md {
		goto cb
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = me
	if me != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cb:
	mf = 0
	mg = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[198])))
	us = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[258])))
	ut = m.Env.PyDict_SetItem(m, ur, us, bD)
	a = m.M
	if !(mf <= ut) {
		h = bD
		i = 85
		j = ay
		k = W
		l = mf
		n = ab
		goto b
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mh {
		goto cc
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = mi
	if mi != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cc:
	mj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mj {
		goto cd
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mk
	if mk != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cd:
	ml = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ml {
		goto ce
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mm
	if mm != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ce:
	mn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < mn {
		goto cf
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = mo
	if mo != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cf:
	uu = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[258])))
	cz = Fn9022(m, uv)
	a = m.M
	if cz == 0 {
		o = 1
		p = 91
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cz
	X = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if X == 0 {
		mp = 0
		q = 91
		r = cz
		s = mp
		t = mp
		goto d
	}
	mq = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mq {
		goto cg
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mr
	if mr != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cg:
	ms = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ms {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ms + 1
eg:
	eA = 91
	az = Fn9018(m, X)
	a = m.M
	if az == 0 {
		cd = eA
		bK = X
		goto j
	}
	mt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < mt {
		goto ch
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = mu
	if mu != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ch:
	mv = 0
	a5 = Fn9019(m, az)
	a = m.M
	if a5 == 0 {
		c = eA
		d = X
		e = 0
		f = mv
		g = az
		goto a
	}
	eB = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[262])))
	uw = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[214])))
	ux = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[263])))
	bw = Fn9020(m, a5, az, mw, mw, uw, ux)
	a = m.M
	if bw == 0 {
		c = eA
		d = X
		e = a5
		f = mv
		g = az
		goto a
	}
	if az == X {
		goto eh
	}
	mx = 0
	uy = m.G1
	uz = m.Env.PyDict_SetItemString(m, bw, uy+83216, X)
	a = m.M
	if !(mx <= uz) {
		h = bw
		i = 91
		j = X
		k = a5
		l = mx
		n = az
		goto b
	}
eh:
	my = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < my {
		goto ci
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = mz
	if mz != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ci:
	mA = 91
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[262])))
	b8 = Fn9021(m, a5, uB, az, bw)
	a = m.M
	if b8 == 0 {
		bG = bw
		bH = mA
		bI = a5
		bJ = az
		goto i
	}
	uC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	mB = 0
	mC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[198])))
	uE = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[262])))
	uF = m.Env.PyDict_SetItem(m, uD, uE, b8)
	a = m.M
	if uF < mB {
		h = bw
		i = mA
		j = b8
		k = a5
		l = mB
		n = az
		goto b
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < mD {
		goto cj
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = mE
	if mE != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cj:
	mF = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mF {
		goto ck
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = mG
	if mG != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ck:
	mH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < mH {
		goto cl
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mI
	if mI != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cl:
	mJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < mJ {
		goto cm
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mK
	if mK != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cm:
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[258])))
	cA = Fn9022(m, uH)
	a = m.M
	if cA == 0 {
		o = 1
		p = 94
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA
	D = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if D == 0 {
		bL = 94
		bM = cA
		goto k
	}
	mL = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mL {
		goto cn
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mM
	if mM != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cn:
	mN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < mN {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = mN + 1
ei:
	aA = Fn9018(m, D)
	a = m.M
	if aA == 0 {
		q = 94
		r = D
		s = 0
		t = D
		goto d
	}
	mO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < mO {
		goto co
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = mP
	if mP != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
co:
	cQ = 94
	eC = 0
	a6 = Fn9019(m, aA)
	a = m.M
	if a6 == eC {
		cW = aA
		cX = cQ
		cY = D
		cZ = eC
		goto l
	}
	eD = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[264])))
	uI = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[214])))
	uJ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[265])))
	bx = Fn9020(m, a6, aA, mQ, mQ, uI, uJ)
	a = m.M
	if bx == 0 {
		h = aA
		i = cQ
		j = 0
		k = D
		l = eC
		n = a6
		goto b
	}
	if aA == D {
		goto ej
	}
	mR = 0
	uK = m.G1
	uL = m.Env.PyDict_SetItemString(m, bx, uK+83216, D)
	a = m.M
	if uL < mR {
		h = aA
		i = cQ
		j = bx
		k = D
		l = mR
		n = a6
		goto b
	}
ej:
	mS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < mS {
		goto cp
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = mT
	if mT != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cp:
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[264])))
	b9 = Fn9021(m, a6, uN, aA, bx)
	a = m.M
	if b9 == 0 {
		eN = aA
		eO = cQ
		eP = bx
		eQ = a6
		goto w
	}
	uO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	mU = 0
	mV = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[198])))
	uQ = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[264])))
	uR = m.Env.PyDict_SetItem(m, uP, uQ, b9)
	a = m.M
	if uR < mU {
		h = aA
		i = cQ
		j = bx
		k = b9
		l = mU
		n = a6
		goto b
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < mW {
		goto cq
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = mX
	if mX != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cq:
	mY = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mY {
		goto cr
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = mZ
	if mZ != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cr:
	m0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < m0 {
		goto cs
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = m1
	if m1 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cs:
	m2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < m2 {
		goto ct
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = m3
	if m3 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ct:
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[258])))
	cB = Fn9022(m, uT)
	a = m.M
	if cB == 0 {
		o = 1
		p = 97
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cB
	m4 = 97
	eE = 0
	E = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if E == eE {
		oF = cB
		oG = m4
		oH = eE
		goto F
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < m5 {
		goto cu
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = m6
	if m6 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cu:
	m7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < m7 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = m7 + 1
ek:
	v = Fn9018(m, E)
	a = m.M
	if v == 0 {
		bG = E
		bH = m4
		bI = eE
		bJ = E
		goto i
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < m8 {
		goto cv
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = m9
	if m9 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cv:
	ac = Fn9019(m, v)
	a = m.M
	if ac == 0 {
		aI = 97
		aJ = v
		aK = E
		goto e
	}
	cR = 97
	eF = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[266])))
	uU = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[214])))
	uV = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[267])))
	u = Fn9020(m, ac, v, na, na, uU, uV)
	a = m.M
	if u == 0 {
		eN = ac
		eO = cR
		eP = v
		eQ = E
		goto w
	}
	if v == E {
		goto el
	}
	nb = 0
	uW = m.G1
	uX = m.Env.PyDict_SetItemString(m, u, uW+83216, E)
	a = m.M
	if uX < nb {
		h = ac
		i = cR
		j = v
		k = u
		l = nb
		n = E
		goto b
	}
el:
	nc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < nc {
		goto cw
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = nd
	if nd != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cw:
	eG = 0
	aH = m.Env.PyList_New(m, eG)
	a = m.M
	if aH == 0 {
		h = ac
		i = cR
		j = v
		k = u
		l = eG
		n = 0
		goto b
	}
	cS = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[268])))
	uZ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[214])))
	u0 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[198])))
	u1 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[269])))
	by = Fn9023(m, cS+753568, uY, uZ, u0, u1)
	a = m.M
	if by == 0 {
		h = ac
		i = 100
		j = v
		k = u
		l = eG
		n = aH
		goto b
	}
	u2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	u3 = m.Env.PyList_Append(m, aH, by)
	a = m.M
	u4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	u5 = m.G9
	u6 = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[232])))
	if u4 != u5 {
		goto em
	}
	u7 = m.Env.PyDict_SetItem(m, u, ne, by)
	a = m.M
	nf = u7
en:
	if 0 <= nf {
		goto eo
	}
	h = ac
	i = 100
	j = v
	k = u
	l = by
	n = aH
	goto b
em:
	u8 = m.Env.PyObject_SetItem(m, u, ne, by)
	a = m.M
	nf = u8
	goto en
eo:
	ng = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ng {
		goto cx
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = nh
	if nh != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cx:
	cT = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[270])))
	va = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[214])))
	vb = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[198])))
	vc = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[271])))
	bE = Fn9023(m, cT+753584, u9, va, vb, vc)
	a = m.M
	if bE == 0 {
		h = ac
		i = 104
		j = v
		k = u
		l = 0
		n = aH
		goto b
	}
	vd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	ve = *(*int32)(unsafe.Add(a, uint32(u)+4))
	vf = m.G9
	vg = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[272])))
	if ve != vf {
		goto ep
	}
	vh = m.Env.PyDict_SetItem(m, u, ni, bE)
	a = m.M
	nj = vh
eq:
	if 0 <= nj {
		goto er
	}
	h = ac
	i = 104
	j = v
	k = u
	l = bE
	n = aH
	goto b
ep:
	vi = m.Env.PyObject_SetItem(m, u, ni, bE)
	a = m.M
	nj = vi
	goto eq
er:
	nk = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < nk {
		goto cy
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = nl
	if nl != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cy:
	vj = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[266])))
	bF = Fn9021(m, ac, vk, v, u)
	a = m.M
	if bF == 0 {
		h = ac
		i = cR
		j = v
		k = u
		l = 0
		n = aH
		goto b
	}
	vl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	Fn9024(m, aH, bF)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < nm {
		goto cz
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = nn
	if nn != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cz:
	no = 0
	np = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[198])))
	vn = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[266])))
	vo = m.Env.PyDict_SetItem(m, vm, vn, bF)
	a = m.M
	if vo < no {
		h = ac
		i = cR
		j = v
		k = u
		l = bF
		n = no
		goto b
	}
	nq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < nq {
		goto cA
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nr
	if nr != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cA:
	ns = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ns {
		goto cB
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = nt
	if nt != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cB:
	nu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < nu {
		goto cC
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = nv
	if nv != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cC:
	nw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < nw {
		goto cD
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = nx
	if nx != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cD:
	vp = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[258])))
	cC = Fn9022(m, vq)
	a = m.M
	if cC == 0 {
		o = 1
		p = 108
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cC
	Y = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Y == 0 {
		oD = 108
		oE = cC
		goto G
	}
	ny = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ny {
		goto cE
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = nz
	if nz != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cE:
	nA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nA {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = nA + 1
es:
	dt = 108
	aB = Fn9018(m, Y)
	a = m.M
	if aB == 0 {
		dB = Y
		eT = dt
		goto r
	}
	nB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nB {
		goto cF
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nC
	if nC != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cF:
	eH = 0
	a7 = Fn9019(m, aB)
	a = m.M
	if a7 == eH {
		bG = Y
		bH = dt
		bI = aB
		bJ = eH
		goto i
	}
	eI = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[273])))
	vr = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[214])))
	vs = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[274])))
	bz = Fn9020(m, a7, aB, nD, nD, vr, vs)
	a = m.M
	if bz == 0 {
		h = Y
		i = dt
		j = a7
		k = aB
		l = 0
		n = eH
		goto b
	}
	if aB == Y {
		goto et
	}
	nE = 0
	vt = m.G1
	vu = m.Env.PyDict_SetItemString(m, bz, vt+83216, Y)
	a = m.M
	if vu < nE {
		h = Y
		i = dt
		j = a7
		k = aB
		l = bz
		n = nE
		goto b
	}
et:
	nF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nF {
		goto cG
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nG
	if nG != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cG:
	vv = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[273])))
	ca = Fn9021(m, a7, vw, aB, bz)
	a = m.M
	if ca == 0 {
		c = 108
		d = a7
		e = aB
		f = bz
		g = 0
		goto a
	}
	vx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	nH = 0
	nI = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[198])))
	vz = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[273])))
	vA = m.Env.PyDict_SetItem(m, vy, vz, ca)
	a = m.M
	if !(nH <= vA) {
		h = ca
		i = 108
		j = a7
		k = aB
		l = bz
		n = nH
		goto b
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < nJ {
		goto cH
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = nK
	if nK != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cH:
	nL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nL {
		goto cI
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = nM
	if nM != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cI:
	nN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < nN {
		goto cJ
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = nO
	if nO != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cJ:
	nP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < nP {
		goto cK
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = nQ
	if nQ != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cK:
	vB = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[258])))
	cD = Fn9022(m, vC)
	a = m.M
	if cD == 0 {
		o = 1
		p = 111
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cD
	Z = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Z == 0 {
		nR = 0
		q = 111
		r = cD
		s = nR
		t = nR
		goto d
	}
	nS = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < nS {
		goto cL
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = nT
	if nT != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cL:
	nU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nU {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = nU + 1
eu:
	eJ = 111
	aC = Fn9018(m, Z)
	a = m.M
	if aC == 0 {
		cd = eJ
		bK = Z
		goto j
	}
	nV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nV {
		goto cM
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = nW
	if nW != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cM:
	nX = 0
	a8 = Fn9019(m, aC)
	a = m.M
	if a8 == 0 {
		c = eJ
		d = Z
		e = 0
		f = aC
		g = nX
		goto a
	}
	eK = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[275])))
	vD = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[214])))
	vE = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[276])))
	bA = Fn9020(m, a8, aC, nY, nY, vD, vE)
	a = m.M
	if bA == 0 {
		c = eJ
		d = Z
		e = a8
		f = aC
		g = nX
		goto a
	}
	if aC == Z {
		goto ev
	}
	nZ = 0
	vF = m.G1
	vG = m.Env.PyDict_SetItemString(m, bA, vF+83216, Z)
	a = m.M
	if !(nZ <= vG) {
		h = bA
		i = 111
		j = Z
		k = a8
		l = aC
		n = nZ
		goto b
	}
ev:
	n0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < n0 {
		goto cN
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = n1
	if n1 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cN:
	n2 = 111
	vH = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[275])))
	cb = Fn9021(m, a8, vI, aC, bA)
	a = m.M
	if cb == 0 {
		cW = bA
		cX = n2
		cY = a8
		cZ = aC
		goto l
	}
	vJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	n3 = 0
	n4 = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[198])))
	vL = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[275])))
	vM = m.Env.PyDict_SetItem(m, vK, vL, cb)
	a = m.M
	if vM < n3 {
		h = bA
		i = n2
		j = cb
		k = a8
		l = aC
		n = n3
		goto b
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < n5 {
		goto cO
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = n6
	if n6 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cO:
	n7 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < n7 {
		goto cP
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = n8
	if n8 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cP:
	n9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < n9 {
		goto cQ
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = oa
	if oa != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cQ:
	ob = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ob {
		goto cR
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = oc
	if oc != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cR:
	vN = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[258])))
	cE = Fn9022(m, vO)
	a = m.M
	if cE == 0 {
		o = 1
		p = 116
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cE
	F = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if F == 0 {
		aE = 116
		aF = cE
		aG = 0
		goto f
	}
	od = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < od {
		goto cS
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = oe
	if oe != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cS:
	of = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < of {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = of + 1
ew:
	aD = Fn9018(m, F)
	a = m.M
	if aD == 0 {
		q = 116
		r = F
		s = F
		t = 0
		goto d
	}
	og = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < og {
		goto cT
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = oh
	if oh != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cT:
	cU = 116
	eL = 0
	a9 = Fn9019(m, aD)
	a = m.M
	if a9 == eL {
		bG = aD
		bH = cU
		bI = F
		bJ = eL
		goto i
	}
	eM = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[277])))
	vP = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[214])))
	vQ = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[278])))
	bB = Fn9020(m, a9, aD, oi, oi, vP, vQ)
	a = m.M
	if bB == 0 {
		h = aD
		i = cU
		j = 0
		k = F
		l = a9
		n = eL
		goto b
	}
	if aD == F {
		goto ex
	}
	oj = 0
	vR = m.G1
	vS = m.Env.PyDict_SetItemString(m, bB, vR+83216, F)
	a = m.M
	if vS < oj {
		h = aD
		i = cU
		j = bB
		k = F
		l = a9
		n = oj
		goto b
	}
ex:
	ok = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ok {
		goto cU
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ol
	if ol != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cU:
	vT = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[277])))
	cc = Fn9021(m, a9, vU, aD, bB)
	a = m.M
	if cc == 0 {
		dx = aD
		dy = cU
		dz = bB
		dA = a9
		goto o
	}
	vV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
	a = m.M
	om = 0
	on = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[198])))
	vX = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[277])))
	vY = m.Env.PyDict_SetItem(m, vW, vX, cc)
	a = m.M
	if vY < om {
		h = aD
		i = cU
		j = bB
		k = cc
		l = a9
		n = om
		goto b
	}
	oo = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < oo {
		goto cV
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = op
	if op != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cV:
	oq = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < oq {
		goto cW
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = or
	if or != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cW:
	os = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < os {
		goto cX
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ot
	if ot != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cX:
	ou = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ou {
		goto cY
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ov
	if ov != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cY:
	cF = m.Env.PyDict_New(m)
	a = m.M
	if cF == 0 {
		goto h
	}
	ow = 0
	ox = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[198])))
	v0 = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[279])))
	v1 = m.Env.PyDict_SetItem(m, vZ, v0, cF)
	a = m.M
	if !(ow <= v1) {
		dC = cF
		dD = 1
		dE = ow
		dF = 0
		goto n
	}
	oy = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < oy {
		goto g
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = oz
	if oz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	goto g
c3:
	v9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if v9 != 0 {
		goto g
	}
	wa = m.G1
	wb = m.G3
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	m.Env.PyErr_SetString(m, wc, wa+19501)
	a = m.M
	goto g
c5:
	o7 = 0
	goto c6
}
