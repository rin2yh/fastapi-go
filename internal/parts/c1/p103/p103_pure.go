//go:build !arm64 && !amd64

package p103

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p102"
	"unsafe"
)

func Fn477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, by, b, H, I, J, ad, K, ae, L, af, N, ag, O, ah, P int32
	var bz, bA, ai, bB, aj, bC, ak, Q, al, bD, am, bE, an, R, ao, bF int32
	var ap, bG, aq, S, ar, bH, as, bI, at, T, bJ, r, bK, bL, bM, s int32
	var au, av, i, t, aw, ax, u, ay, az, aA, v, aB, aC, aD, aE, w int32
	var aF, U, V, W, X, Y, aG, bN, aH, bO, aI, Z, bP, aJ, bQ, aK int32
	var aa, bR, aL, bS, aM, ab, bT, aN, bU, aO, l, c, n, o, bV, aP int32
	var d, bW, aQ, bX, j, bY, aR, aS, aT, bZ, b0, b1, x, aU, aV, y int32
	var aW, aX, z, aY, aZ, A, a0, a1, a2, b2, a3, a4, b3, a5, b4, a6 int32
	var b5, b6, a7, b7, a8, b8, a9, b9, ca, ba, cb, cc, cd, ce, bb, bc int32
	var bd, f, p, e, cf, be, cg, bf, ch, ci, bg, B, bh, bi, bj, bk int32
	var ac, bl, g, bm, k, C, bn, bo, D, bp, bq, E, br, bs, F, bt int32
	var bu, G, bv, bw, q int32
	var bx, cj, ck, cl int64
	_, _, _ = bM, bY, b1
	h = 0
	by = m.G0
	b = by - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	H = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	if l3 == h {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto f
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 86993
	bY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	aR = j + 7696
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 1 {
		goto G
	}
	aS = 5
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	if l2 < 1 {
		goto I
	}
	aT = j + 29060
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, j+106516, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a2 = m.G1
	Fn277(m, a2+84136, 557, a2+2009)
	a = m.M
	q = 0
d:
	m.G0 = b + 128
	return q
u:
	a4 = 0
	if a4 <= a3 {
		goto K
	}
	g = 558
a:
	bm = m.G1
	Fn277(m, bm+84136, g, bm+2009)
	a = m.M
	k = a4
v:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		q = k
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		q = k
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		q = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = k
	goto d
L:
	b2 = m.Env.PyObject_SetAttr(m, d, aP, n)
	a = m.M
	a3 = b2
	goto u
e:
	bV = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[3])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if aQ == 0 {
		goto L
	}
	bX = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, d, aP, n)
	a = m.M
	a3 = bX
	goto u
o:
	i = 0
	switch l2 + -1 {
	case 0:
		U = i
		V = h
		W = i
		X = i
		goto w
	case 1:
		aC = h
		aD = i
		aE = i
		goto x
	case 2:
		az = h
		aA = i
		goto y
	case 3:
		ax = h
		goto z
	case 4:
		goto M
	default:
		goto D
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
p:
	P = 0
	bz = m.G1
	bA = Fn411(m, l3, l1+l2<<2, b+64, P, b+96, l2, I, bz+86993, P)
	a = m.M
	if bA < P {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ai != 0 {
		Q = ai
		goto N
	}
	bB = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aj {
		goto O
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = aj + 1
O:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	Q = ak
N:
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al != 0 {
		R = al
		goto P
	}
	bD = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < am {
		goto Q
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = am + 1
Q:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	R = an
P:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ao != 0 {
		S = ao
		goto R
	}
	bF = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ap {
		goto S
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = ap + 1
S:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	S = aq
R:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar != 0 {
		T = ar
		goto T
	}
	bH = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < as {
		goto U
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = as + 1
U:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	T = at
T:
	if l2 != 0 {
		l = R
		c = T
		n = Q
		o = S
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bJ != 0 {
		l = R
		c = T
		n = Q
		o = S
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107136
	bK = m.G16
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, r+106516, b+32)
	a = m.M
	goto f
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	goto r
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	goto s
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	goto t
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	if W != 0 {
		Z = W
		goto ab
	}
	bN = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aH {
		goto ac
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aH + 1
ac:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	Z = aI
ab:
	if U != 0 {
		aa = U
		goto ad
	}
	bP = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aJ {
		goto ae
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aJ + 1
ae:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	aa = aK
ad:
	if X != 0 {
		ab = X
		goto af
	}
	bR = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aL {
		goto ag
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aL + 1
ag:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	ab = aM
af:
	if V != 0 {
		l = aa
		c = V
		n = Z
		o = ab
		goto e
	}
	bT = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aN {
		goto ah
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = aN + 1
ah:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	l = aa
	c = aO
	n = Z
	o = ab
	goto e
x:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	U = aE
	V = aC
	W = w
	X = aD
	goto w
y:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	aC = az
	aD = aA
	aE = v
	goto x
z:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ay + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	az = ax
	aA = u
	goto y
M:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aw + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	ax = t
	goto z
E:
	aR = j + 8377
	goto F
G:
	aS = 1
	goto H
I:
	aT = j + 107136
	goto J
K:
	b3 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[4])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if a6 == 0 {
		goto am
	}
	b5 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, d, a5, l)
	a = m.M
	a7 = b5
an:
	if 0 <= a7 {
		goto ao
	}
	g = 559
	goto a
am:
	b6 = m.Env.PyObject_SetAttr(m, d, a5, l)
	a = m.M
	a7 = b6
	goto an
ao:
	b7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[5])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(b8)+76))
	if a9 == 0 {
		goto ap
	}
	b9 = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, d, a8, o)
	a = m.M
	ba = b9
aq:
	if 0 <= ba {
		goto ar
	}
	g = 560
	goto a
ap:
	ca = m.Env.PyObject_SetAttr(m, d, a8, o)
	a = m.M
	ba = ca
	goto aq
ar:
	cb = m.G26
	if c == cb {
		goto A
	}
	cc = m.G14
	if c == cc {
		goto A
	}
	cd = m.G5
	if c != cd {
		goto as
	}
A:
	ce = m.G26
	bc = base.B2i32(c == ce)
at:
	if bc == 0 {
		goto au
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
	e = c
b:
	cf = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[6])))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if bf == 0 {
		goto av
	}
	ch = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, d, be, e)
	a = m.M
	bg = ch
aw:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg < 0 {
		goto ax
	}
	if 1073741823 < B {
		goto B
	}
	bh = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	bi = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
		k = bi
		goto v
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj + 1
	k = bk
	goto v
as:
	bb = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bb {
		bc = bb
		goto at
	}
	g = 561
	goto a
au:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		g = 561
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	if p == 1073741823 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		e = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = f
	goto b
av:
	ci = m.Env.PyObject_SetAttr(m, d, be, e)
	a = m.M
	bg = ci
	goto aw
ax:
	ac = 561
	if 1073741823 < B {
		g = ac
		goto a
	}
	bl = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		g = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = ac
	goto a
}
func Fn1283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, c, X, b2, E, Y, N, Z, O, aa, b3, b4, P, ab, Q, ac int32
	var F, b5, b6, b7, b8, b9, ad, R, S, ae, ca, af, ag, T, v, w int32
	var cb, cc, cd, ce, ah, ai, aj, ak, al, b, cf, am, cg, ch, an, U int32
	var ao, ap, aq, ci, ar, cj, ck, as, at, au, av, cl, aw, cm, cn, ax int32
	var ay, az, aA, co, aB, cp, cq, aC, cr, aD, cs, aE, ct, cu, i, cv int32
	var aF, cw, aG, cx, cy, k, aH, aI, l, aJ, aK, aL, aM, cz, aN, cA int32
	var aO, cB, cC, aP, aQ, aR, cD, aS, cE, aT, cF, cG, j, cH, aU, cI int32
	var aV, cJ, cK, n, o, aW, aX, aY, aZ, cL, a0, cM, a1, cN, cO, p int32
	var a2, a3, q, a4, a5, a6, a7, cP, a8, cQ, a9, cR, cS, ba, bb, bc int32
	var cT, bd, cU, be, cV, cW, f, cX, bf, cY, bg, cZ, c0, e, bh, bi int32
	var c1, bj, c2, bk, V, c3, c4, W, bl, c5, c6, c7, c8, bm, bn, r int32
	var bo, bp, c9, bq, da, br, db, dc, bs, bt, bu, dd, bv, de, bw, df int32
	var dg, bx, s, dh, by, di, bz, dj, dk, bA, bB, bC, bD, bE, bF, bG int32
	var bH, G, H, z, bI, bJ, bK, bL, t, x, y, bM, bN, g, h, bO int32
	var bP, d, bQ, bR, A, B, bS, bT, u, I, bU, bV, C, J, dl, dm int32
	var dn, K, bW, bX, L, bY, bZ, b0, D int32
	var do int64
	_, _ = b7, dn
	b1 = m.G0
	c = b1 - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	X = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b2
	do = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = do
	if l3 == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
		goto l
	}
	Y = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 86993
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F + 29060
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, F+106516, c)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if L == 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bY {
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bZ
	if bZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	b0 = m.G1
	Fn1193(m, b0+83695, 225, b0+2429)
	a = m.M
	D = 0
g:
	m.G0 = c + 80
	return D
e:
	K = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if K == 0 {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bW {
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bX
	if bX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J + 86993
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = J + 29060
	dl = m.G16
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, J+106516, c+32)
	a = m.M
	goto e
J:
	C = v + 2
	goto c
K:
	C = v + 3
	goto c
h:
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[9])))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[10])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+76))
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if am == 0 {
		goto L
	}
	cg = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, b, ak, aj)
	a = m.M
	an = cg
M:
	U = 0
	if U <= an {
		goto N
	}
	d = 231
a:
	bQ = m.G1
	Fn1193(m, bQ+83695, d, bQ+2429)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bR == 0 {
		u = U
		goto j
	}
	A = U
	B = bR
n:
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bS {
		u = A
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bT
	if bT != 0 {
		u = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = A
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if I == 0 {
		D = u
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		D = u
		goto g
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bV
	if bV != 0 {
		D = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	D = u
	goto g
o:
	ad = (2 - l2) & 3
	if ad == 0 {
		T = l2
		goto O
	}
	R = l2
	S = c + 72 + l2<<2
	ae = ad
P:
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if ca == 0 {
		C = R
		goto c
	}
	af = R + 1
	ag = ae + -1
	if ag != 0 {
		R = af
		S = S + 4
		ae = ag
		goto P
	}
	T = af
O:
	if uint32(l2+1) < 3 {
		goto h
	}
	v = T
	w = c + 72 + T<<2
Q:
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if cb == 0 {
		C = v
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cc != 0 {
		goto R
	}
	C = v + 1
	goto c
G:
	b8 = m.G1
	b9 = Fn1234(m, l3, Y, c+56, c+72, l2, E, b8+86993)
	a = m.M
	if b9 < 0 {
		goto e
	}
	goto o
l:
	if l2 != 2 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Q
	goto h
m:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = O
	b3 = m.G1
	b4 = Fn1234(m, l3, Y, c+56, c+72, l2, E, b3+86993)
	a = m.M
	if b4 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto o
H:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = N
	goto m
R:
	cd = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cd == 0 {
		goto J
	}
	ce = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if ce == 0 {
		goto K
	}
	ah = v + 4
	if ah != 2 {
		v = ah
		w = w + 16
		goto Q
	}
	goto h
L:
	ch = m.Env.PyObject_SetAttr(m, b, ak, aj)
	a = m.M
	an = ch
	goto M
N:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[11])))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[12])))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if ar == 0 {
		goto W
	}
	cj = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, b, aq, ap)
	a = m.M
	as = cj
X:
	if 0 <= as {
		goto Y
	}
	d = 232
	goto a
W:
	ck = m.Env.PyObject_SetAttr(m, b, aq, ap)
	a = m.M
	as = ck
	goto X
Y:
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[13])))
	av = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[14])))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if aw == 0 {
		goto Z
	}
	cm = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, b, av, au)
	a = m.M
	ax = cm
aa:
	if 0 <= ax {
		goto ab
	}
	d = 233
	goto a
Z:
	cn = m.Env.PyObject_SetAttr(m, b, av, au)
	a = m.M
	ax = cn
	goto aa
ab:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[15])))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[16])))
	co = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(co)+76))
	if aB == 0 {
		goto ac
	}
	cp = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, b, aA, az)
	a = m.M
	aC = cp
ad:
	if 0 <= aC {
		goto ae
	}
	d = 234
	goto a
ac:
	cq = m.Env.PyObject_SetAttr(m, b, aA, az)
	a = m.M
	aC = cq
	goto ad
ae:
	cr = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[14])))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aE == 0 {
		goto af
	}
	ct = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, b, aD)
	a = m.M
	i = ct
ag:
	if i != 0 {
		goto ah
	}
	d = 235
	goto a
af:
	cu = m.Env.PyObject_GetAttr(m, b, aD)
	a = m.M
	i = cu
	goto ag
ah:
	cv = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[16])))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aG == 0 {
		goto ai
	}
	cx = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, b, aF)
	a = m.M
	k = cx
aj:
	aH = 235
	if k == 0 {
		bG = aH
		bH = i
		goto p
	}
	aI = 0
	l = Fn1251(m, i, k, aI)
	a = m.M
	if l == aI {
		G = k
		H = aH
		z = i
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	cz = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[17])))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if aO == 0 {
		goto ak
	}
	cB = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, b, aN, l)
	a = m.M
	aP = cB
al:
	if 0 <= aP {
		goto am
	}
	g = 235
	h = l
b:
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		d = g
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = g
	goto a
ai:
	cy = m.Env.PyObject_GetAttr(m, b, aF)
	a = m.M
	k = cy
	goto aj
d:
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if y == 0 {
		d = x
		goto a
	}
	g = x
	h = y
	goto b
t:
	t = bK
	x = bL
	y = 0
	goto d
k:
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if G == 0 {
		d = H
		goto a
	}
	bK = G
	bL = H
	goto t
p:
	G = 0
	H = bG
	z = bH
	goto k
ak:
	cC = m.Env.PyObject_SetAttr(m, b, aN, l)
	a = m.M
	aP = cC
	goto al
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	cD = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[10])))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aT == 0 {
		goto an
	}
	cF = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, b, aS)
	a = m.M
	j = cF
ao:
	if j != 0 {
		goto ap
	}
	d = 236
	goto a
an:
	cG = m.Env.PyObject_GetAttr(m, b, aS)
	a = m.M
	j = cG
	goto ao
ap:
	cH = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[14])))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aV == 0 {
		goto aq
	}
	cJ = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, b, aU)
	a = m.M
	n = cJ
ar:
	if n != 0 {
		goto as
	}
	g = 236
	h = j
	goto b
aq:
	cK = m.Env.PyObject_GetAttr(m, b, aU)
	a = m.M
	n = cK
	goto ar
as:
	o = Fn1251(m, j, n, 0)
	a = m.M
	if o == 0 {
		t = n
		x = 236
		y = j
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	cL = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[16])))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if a1 == 0 {
		goto at
	}
	cN = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, b, a0)
	a = m.M
	p = cN
au:
	a2 = 236
	if p == 0 {
		bG = a2
		bH = o
		goto p
	}
	a3 = 0
	q = Fn1251(m, o, p, a3)
	a = m.M
	if q == a3 {
		G = p
		H = a2
		z = o
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	cP = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[18])))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cQ)+76))
	if a9 == 0 {
		goto av
	}
	cR = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, b, a8, q)
	a = m.M
	ba = cR
aw:
	if 0 <= ba {
		goto ax
	}
	g = 236
	h = q
	goto b
at:
	cO = m.Env.PyObject_GetAttr(m, b, a0)
	a = m.M
	p = cO
	goto au
av:
	cS = m.Env.PyObject_SetAttr(m, b, a8, q)
	a = m.M
	ba = cS
	goto aw
ax:
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	cT = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[18])))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if be == 0 {
		goto ay
	}
	cV = m.T0[be].(func(*base.Module, int32, int32) int32)(m, b, bd)
	a = m.M
	f = cV
az:
	if f != 0 {
		goto aA
	}
	d = 242
	goto a
ay:
	cW = m.Env.PyObject_GetAttr(m, b, bd)
	a = m.M
	f = cW
	goto az
aA:
	cX = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[19])))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if bg == 0 {
		goto aB
	}
	cZ = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, f, bf)
	a = m.M
	e = cZ
aC:
	if e != 0 {
		goto aD
	}
	g = 242
	h = f
	goto b
aB:
	c0 = m.Env.PyObject_GetAttr(m, f, bf)
	a = m.M
	e = c0
	goto aC
aD:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto B
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	c1 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[20])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(c2)+64))
	if bk == 0 {
		goto aE
	}
	V = 242
	c3 = m.G1
	c4 = m.Env.Py_EnterRecursiveCall(m, c3+14034)
	a = m.M
	if c4 != 0 {
		bK = e
		bL = V
		goto t
	}
	W = 0
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, e, bj, W)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bl != 0 {
		r = bl
		goto C
	}
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 != 0 {
		t = e
		x = V
		y = W
		goto d
	}
	c6 = m.G1
	c7 = m.G24
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetString(m, c8, c6+53068)
	a = m.M
	t = e
	x = V
	y = W
	goto d
C:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	c9 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[21])))
	da = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = *(*int32)(unsafe.Add(a, uint32(da)+76))
	if br == 0 {
		goto aF
	}
	db = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, b, bq, r)
	a = m.M
	bs = db
aG:
	if 0 <= bs {
		goto aH
	}
	g = 242
	h = r
	goto b
aE:
	bm = 0
	bn = m.Env.PyObject_Call(m, e, bj, bm)
	a = m.M
	if bn != 0 {
		r = bn
		goto C
	}
	t = e
	x = 242
	y = bm
	goto d
aF:
	dc = m.Env.PyObject_SetAttr(m, b, bq, r)
	a = m.M
	bs = dc
	goto aG
aH:
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto E
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	dd = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[22])))
	de = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(de)+76))
	if bw == 0 {
		goto aI
	}
	df = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, b, bv, al)
	a = m.M
	bx = df
aJ:
	if 0 <= bx {
		goto aK
	}
	d = 243
	goto a
aI:
	dg = m.Env.PyObject_SetAttr(m, b, bv, al)
	a = m.M
	bx = dg
	goto aJ
aK:
	s = m.Env.PyList_New(m, int32(0))
	a = m.M
	if s == 0 {
		d = 244
		goto a
	}
	dh = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[23])))
	di = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(di)+76))
	if bz == 0 {
		goto aL
	}
	dj = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, b, by, s)
	a = m.M
	bA = dj
aM:
	if 0 <= bA {
		goto aN
	}
	g = 244
	h = s
	goto b
aL:
	dk = m.Env.PyObject_SetAttr(m, b, by, s)
	a = m.M
	bA = dk
	goto aM
aN:
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bB {
		goto F
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bC
	if bC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		A = bD
		B = b
		goto n
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	A = bF
	B = b
	goto n
}
func Fn1764(m *base.Module, l0 int32) int32 {
	a := m.M
	var bF, d, bG, aa, bH, bI, bJ, ab, ac, E, J, ad, ae, af, ag, ah int32
	var ai, K, bK, bL, bM, bN, L, aj, N, ak, bO, al, O, bP, am, bQ int32
	var an, ao, ap, aq, P, ar, as, Q, F, R, S, at, bR, au, av, G int32
	var bS, H, bT, aw, ax, ay, az, l, aA, i, k, bU, aB, bV, aC, bW int32
	var aD, bX, aE, bY, aF, bZ, aG, T, b0, b1, b2, aH, b3, aI, y, aJ int32
	var aK, aL, aM, b4, b5, aN, b6, b7, b8, b9, U, ca, cb, cc, cd, V int32
	var ce, cf, aO, cg, ch, j, W, ci, cj, g, ck, aP, u, X, aQ, cl int32
	var cm, cn, aR, aS, aT, co, cp, n, aU, cq, cr, v, aV, cs, ct, cu int32
	var aW, aX, aY, aZ, a0, cv, cw, o, a1, cx, cy, w, a2, cz, cA, cB int32
	var a3, a4, a5, a6, z, cC, cD, cE, cF, p, cG, a7, a8, cH, cI, cJ int32
	var a9, ba, A, cK, cL, cM, cN, q, cO, bb, bc, cP, cQ, cR, bd, be int32
	var B, cS, cT, cU, cV, r, cW, bf, bg, cX, cY, cZ, bh, bi, C, c0 int32
	var c1, c2, c3, s, c4, bj, bk, c5, c6, c7, bl, bm, D, c8, c9, da int32
	var db, t, dc, bn, bo, dd, de, df, bp, bq, x, br, bs, dg, dh, di int32
	var bt, bu, h, e, f, bv, bw, bx, by, bz, b, c, dj, bA, dk, dl int32
	var Y, bB, I, dm, bC, bD, dn, do, dp, dq, dr, ds, bE, Z int32
	var dt, du int64
	_, _, _, _, _, _ = bO, cG, cO, cW, c4, dc
	bF = m.G0
	d = bF - 256
	m.G0 = d
	bG = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[24])))
	if aa == 0 {
		goto s
	}
	if aa != l0 {
		goto t
	}
	Z = 0
e:
	m.G0 = d + 256
	return Z
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab + 1
u:
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[24]))) = l0
	E = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[25]))) = E
	J = 0
	if E != 0 {
		goto v
	}
	b = J
	c = 1
a:
	dj = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[24])))
	if bA == 0 {
		goto w
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[25])))
	if b^1|base.B2i32(dl == 0) != 0 {
		I = bA
		goto x
	}
	Y = m.G1
	Fn1773(m, Y+19307, c, Y+1457)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[24])))
	if bB == 0 {
		goto c
	}
	I = bB
x:
	dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[24]))) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
c:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[24])))
	if ds != 0 {
		goto y
	}
	bE = -1
z:
	Z = bE
	goto e
t:
	bH = m.G1
	bI = m.G6
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.Env.PyErr_SetString(m, bJ, bH+101424)
	a = m.M
	Z = -1
	goto e
v:
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
A:
	ae = m.G1
	af = m.Env.PyImport_AddModuleRef(m, ae+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[26]))) = af
	if af == 0 {
		b = J
		c = 1
		goto a
	}
	ag = m.G1
	ah = m.Env.PyImport_AddModuleRef(m, ag+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[27]))) = ah
	if ah == 0 {
		b = J
		c = 1
		goto a
	}
	ai = 0
	K = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[24])))
	bL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[26])))
	bM = m.Env.PyObject_SetAttrString(m, bK, K+88284, bL)
	a = m.M
	if !(ai <= bM) {
		b = ai
		c = 1
		goto a
	}
	bN = m.G7
	L = *(*int32)(unsafe.Add(a, uint32(bN)))
	if L&-65536 == 51314688 {
		goto B
	}
	aj = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(L) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(L)>>(uint(aj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N + 19312
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = N + 57881
	ak = d + 48
	bO = m.Env.PyOS_snprintf(m, ak, int32(200), N+79303, d+aj)
	a = m.M
	al = 1
	O = 0
	bP = m.Env.PyErr_WarnEx(m, O, ak, al)
	a = m.M
	if bP < O {
		b = O
		c = al
		goto a
	}
B:
	am = 0
	bQ = m.G1
	an = m.Env.PyTuple_New(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[28]))) = an
	if an == 0 {
		b = am
		c = 1
		goto a
	}
	ao = 0
	ap = m.G1
	aq = m.Env.PyBytes_FromStringAndSize(m, ap+107136, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[29]))) = aq
	if aq == 0 {
		b = ao
		c = 1
		goto a
	}
	P = 0
	ar = m.G1
	as = m.Env.PyUnicode_FromStringAndSize(m, ar+107136, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[30]))) = as
	if as == P {
		b = P
		c = 1
		goto a
	}
	Q = 0
	F = Q
	R = Q
	S = Q
C:
	at = m.G1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(at+197920+F))))
	au = bR & 31
	av = 0
	G = m.Env.PyUnicode_DecodeUTF8(m, at+198112+S, au, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = G
	if G == av {
		H = G
		goto f
	}
	if uint32(R) < 7 {
		H = G
		goto f
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)+48))
	H = bS
f:
	if H != 0 {
		goto D
	}
	b = 0
	c = 1
	goto a
E:
	ay = 1
	az = m.G1
	l = az + 198112 + aw
	aA = m.Env.PyBytes_FromStringAndSize(m, l, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[31]))) = aA
	i = 0
	if aA == i {
		b = i
		c = ay
		goto a
	}
	k = 1
	bU = m.G1
	aB = m.Env.PyBytes_FromStringAndSize(m, l+k, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[32]))) = aB
	if aB == 0 {
		b = i
		c = k
		goto a
	}
	bV = m.G1
	aC = m.Env.PyBytes_FromStringAndSize(m, l+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[33]))) = aC
	if aC == 0 {
		b = i
		c = k
		goto a
	}
	bW = m.G1
	aD = m.Env.PyBytes_FromStringAndSize(m, l+6, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[34]))) = aD
	if aD == 0 {
		b = i
		c = k
		goto a
	}
	bX = m.G1
	aE = m.Env.PyBytes_FromStringAndSize(m, l+34, int32(74))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[35]))) = aE
	if aE == 0 {
		b = i
		c = k
		goto a
	}
	bY = m.G1
	aF = m.Env.PyBytes_FromStringAndSize(m, l+108, int32(51))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[36]))) = aF
	if aF == 0 {
		b = i
		c = k
		goto a
	}
	bZ = m.G1
	aG = m.Env.PyBytes_FromStringAndSize(m, l+159, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[37]))) = aG
	if aG == 0 {
		b = i
		c = k
		goto a
	}
	T = 116
F:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+921604+T)))
	b2 = m.Env.PyObject_Hash(m, b1)
	a = m.M
	if b2 == -1 {
		b = i
		c = k
		goto a
	}
	aH = T + 4
	if aH != 328 {
		T = aH
		goto F
	}
	b3 = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	aI = 1
	y = m.Env.PyTuple_Pack(m, aI, d)
	a = m.M
	if y == 0 {
		goto G
	}
	aJ = m.G1
	aK = Fn1765(m, 0, aJ+728112, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[38]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		aN = aK
		goto H
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[38])))
	aN = b5
H:
	if aN != 0 {
		goto g
	}
G:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto g
	}
	b = 1
	c = aI
	goto a
D:
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(bT+921604+F+116))) = H
	aw = S + au
	ax = R + 1
	if ax != 46 {
		F = F + 4
		R = ax
		S = aw
		goto C
	}
	goto E
g:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 != 0 {
		goto d
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[39])))
	if b9 == 0 {
		goto J
	}
	U = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[24])))
	cb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[40])))
	cc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[41])))
	cd = m.Env.PyObject_SetAttr(m, ca, cb, cc)
	a = m.M
	if cd < 0 {
		goto d
	}
J:
	V = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if V == 0 {
		goto d
	}
	ce = m.G1
	cf = m.Env.PyDict_GetItemString(m, V, ce+19312)
	a = m.M
	if cf != 0 {
		goto K
	}
	aO = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[24])))
	ch = m.Env.PyDict_SetItemString(m, V, aO+19312, cg)
	a = m.M
	if ch < 0 {
		goto d
	}
K:
	j = m.G1
	W = m.G9
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42]))) = W
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43]))) = W
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))) = W
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45]))) = j + 921900
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46]))) = j + 921872
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47]))) = j + 921860
	ci = Fn1766(m)
	a = m.M
	if ci < 0 {
		goto d
	}
	cj = Fn1767(m)
	a = m.M
	if cj < 0 {
		goto d
	}
	g = 1
	ck = Fn1768(m)
	a = m.M
	if 0 <= ck {
		goto L
	}
	b = g
	c = 1
	goto a
d:
	bz = 1
	b = bz
	c = bz
	goto a
L:
	aP = m.G1
	dt = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = du
	u = Fn1769(m, d+48, 4)
	a = m.M
	if u == 0 {
		b = g
		c = 7
		goto a
	}
	X = 0
	aQ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[25])))
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[50])))
	cn = m.Env.PyDict_SetItem(m, cl, cm, u)
	a = m.M
	if X <= cn {
		goto M
	}
	h = u
	e = 7
	f = X
b:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto h
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if f == 0 {
		b = g
		c = e
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		b = g
		c = e
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		b = g
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = g
	c = e
	goto a
M:
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aT = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[52])))
	n = Fn1770(m, cp, d+48)
	a = m.M
	if n == 0 {
		b = g
		c = 15
		goto a
	}
	aU = 15
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[51])))
	v = Fn1771(m, n, cr)
	a = m.M
	if v == 0 {
		h = n
		e = aU
		f = X
		goto b
	}
	aV = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[25])))
	ct = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[53])))
	cu = m.Env.PyDict_SetItem(m, cs, ct, v)
	a = m.M
	if !(0 <= cu) {
		h = n
		e = aU
		f = v
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	a0 = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[55])))
	o = Fn1770(m, cw, d+48)
	a = m.M
	if o == 0 {
		b = g
		c = 16
		goto a
	}
	a1 = 16
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[54])))
	w = Fn1771(m, o, cy)
	a = m.M
	if w == 0 {
		h = o
		e = a1
		f = 0
		goto b
	}
	a2 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[25])))
	cA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[56])))
	cB = m.Env.PyDict_SetItem(m, cz, cA, w)
	a = m.M
	if cB < 0 {
		h = o
		e = a1
		f = w
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	z = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[57])))
	cD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[58])))
	cE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[25])))
	cF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[59])))
	p = Fn1772(m, z+728032, cC, cD, cE, cF)
	a = m.M
	if p == 0 {
		b = g
		c = 19
		goto a
	}
	cG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	a7 = 0
	a8 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[25])))
	cI = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[57])))
	cJ = m.Env.PyDict_SetItem(m, cH, cI, p)
	a = m.M
	if !(a7 <= cJ) {
		h = p
		e = 19
		f = a7
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto n
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	A = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[60])))
	cL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[58])))
	cM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25])))
	cN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[61])))
	q = Fn1772(m, A+728048, cK, cL, cM, cN)
	a = m.M
	if q == 0 {
		b = g
		c = 25
		goto a
	}
	cO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	bb = 0
	bc = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[25])))
	cQ = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[60])))
	cR = m.Env.PyDict_SetItem(m, cP, cQ, q)
	a = m.M
	if !(bb <= cR) {
		h = q
		e = 25
		f = bb
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	B = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[62])))
	cT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[58])))
	cU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[25])))
	cV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[63])))
	r = Fn1772(m, B+728064, cS, cT, cU, cV)
	a = m.M
	if r == 0 {
		b = g
		c = 36
		goto a
	}
	cW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	bf = 0
	bg = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[25])))
	cY = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[62])))
	cZ = m.Env.PyDict_SetItem(m, cX, cY, r)
	a = m.M
	if !(bf <= cZ) {
		h = r
		e = 36
		f = bf
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	C = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[48])))
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[58])))
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[25])))
	c3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[64])))
	s = Fn1772(m, C+728080, c0, c1, c2, c3)
	a = m.M
	if s == 0 {
		b = g
		c = 47
		goto a
	}
	c4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	bj = 0
	bk = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[25])))
	c6 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[48])))
	c7 = m.Env.PyDict_SetItem(m, c5, c6, s)
	a = m.M
	if !(bj <= c7) {
		h = s
		e = 47
		f = bj
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	D = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	da = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[25])))
	db = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[65])))
	t = Fn1772(m, D+728096, c8, c9, da, db)
	a = m.M
	if t == 0 {
		b = g
		c = 64
		goto a
	}
	dc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	bn = 0
	bo = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[25])))
	de = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[49])))
	df = m.Env.PyDict_SetItem(m, dd, de, t)
	a = m.M
	if !(bn <= df) {
		h = t
		e = 64
		f = bn
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		goto d
	}
	br = 0
	bs = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[25])))
	dh = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[66])))
	di = m.Env.PyDict_SetItem(m, dg, dh, x)
	a = m.M
	if !(br <= di) {
		h = x
		e = 1
		f = br
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bt {
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bu
	if bu != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
w:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn != 0 {
		goto c
	}
	do = m.G1
	dp = m.G3
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	m.Env.PyErr_SetString(m, dq, do+19307)
	a = m.M
	goto c
y:
	bE = 0
	goto z
}
func Fn2033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bJ, b, bK, Q, R, af, bL, bM, r, C, bN, bO, bP, D, ag int32
	var c, bQ, ah, bR, ai, bS, E, bT, bU, bV, aj, ak, bW, f, al, am int32
	var an, bX, bY, F, ao, S, ap, aq, ar, as, at, au, av, bZ, b0, G int32
	var aw, ax, ay, az, aA, aB, b1, b2, d, aC, aD, b3, b4, b5, aE, b6 int32
	var aF, b7, b8, g, aG, b9, ca, cb, cc, aH, aI, aJ, aK, T, cd, ce int32
	var aL, U, cf, cg, e, aM, aN, ch, y, ci, cj, V, ck, cl, cm, aO int32
	var n, cn, co, cp, cq, cr, W, aP, aQ, cs, z, aR, aS, aT, X, ct int32
	var cu, l, aU, aV, aW, cv, cw, cx, cy, aX, aY, aZ, a0, cz, a1, cA int32
	var a2, cB, cC, h, cD, cE, cF, cG, a3, a4, a5, a6, H, Y, cH, cI int32
	var o, cJ, a7, cK, a8, cL, cM, p, I, a9, cN, cO, Z, aa, ba, bb int32
	var bc, bd, ab, be, A, bf, s, bg, bh, cP, bi, cQ, bj, cR, cS, i int32
	var bk, bl, cT, cU, J, bm, ac, bn, bo, bp, bq, br, t, bs, bt, bu int32
	var bv, u, v, bw, bx, by, bz, bA, K, j, k, bB, cV, ad, L, N int32
	var bC, w, x, bD, bE, O, bF, q, P, bG, bH, bI, B int32
	var cW int64
	_, _ = bP, bV
	ae = 0
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	bK = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	if l3 == ae {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 65181
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 107136
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, E+106516, b)
	a = m.M
b:
	bI = m.G1
	Fn1914(m, bI+65010, 184, bI+2217)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
q:
	al = 186
	if f == 0 {
		O = al
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
N:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	F = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto k
	}
	S = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		aq = S
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap
O:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if F == 0 {
		O = al
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
P:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483647), av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if G != 0 {
		goto Q
	}
	O = 187
j:
	bF = m.G1
	Fn1914(m, bF+65010, O, bF+2217)
	a = m.M
	q = 0
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		B = q
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		B = q
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bH
	if bH != 0 {
		B = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = q
	goto e
R:
	bW = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	f = bW
	goto q
S:
	if r == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
l:
	bQ = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[68])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ai == 0 {
		goto R
	}
	bS = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	f = bS
	goto q
o:
	if l2 != 1 {
		goto M
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	c = D
	goto l
p:
	bL = m.G1
	bM = Fn2001(m, l3, l1+l2<<2, b+64, b+60, l2, Q, bL+65181)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bM < 0 {
		goto S
	}
	if l2 != 0 {
		c = r
		goto l
	}
	if r != 0 {
		c = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 65181
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 107136
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+106516, b+32)
	a = m.M
	goto b
L:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto p
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
V:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, b2, b+64, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if d == 0 {
		O = 188
		goto j
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[72])))
	if b4 == 0 {
		goto v
	}
	b5 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[73])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aF == 0 {
		goto W
	}
	b7 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	g = b7
X:
	aG = 189
	if g == 0 {
		K = aG
		goto g
	}
	b9 = m.G26
	if g == b9 {
		goto w
	}
	ca = m.G14
	if g == ca {
		goto w
	}
	cb = m.G5
	if g != cb {
		goto Y
	}
w:
	cc = m.G26
	aI = base.B2i32(g == cc)
Z:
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
	if aI == 0 {
		goto v
	}
	T = 0
	cd = m.G12
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	Fn1948(m, ce, T, T)
	a = m.M
	j = T
	k = aG
a:
	bB = m.G1
	Fn1914(m, bB+65010, k, bB+2217)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = cV
	L = 0
	N = j
aa:
	if 1073741823 < ad {
		w = L
		x = N
		goto m
	}
	bC = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		w = L
		x = N
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	w = L
	x = N
m:
	if x == 0 {
		q = w
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		q = w
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		q = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = w
	goto f
g:
	j = 0
	k = K
	goto a
y:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	K = bA
	goto g
c:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		j = bw
		k = v
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		j = bw
		k = v
		goto a
	}
	bz = u
	bA = v
	goto y
v:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
ab:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483647), U)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e != 0 {
		goto ac
	}
	j = U
	k = 191
	goto a
W:
	b8 = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	g = b8
	goto X
Y:
	aH = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto Z
	}
	u = g
	v = 189
	goto c
ac:
	ch = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[75])))
	ci = m.G5
	if y != ci {
		goto ad
	}
	cj = m.G5
	if e != cj {
		goto h
	}
	z = 1
i:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if z != 0 {
		goto ae
	}
	t = 0
d:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs <= 1073741823 {
		goto af
	}
	w = d
	x = t
	goto m
ag:
	cs = m.Env.PyUnicode_Equal(m, e, y)
	a = m.M
	z = base.B2i32(cs != 0)
	goto i
h:
	aO = 191
	n = m.Env.PyObject_RichCompare(m, e, y, int32(2))
	a = m.M
	if n == 0 {
		u = e
		v = aO
		goto c
	}
	cn = m.G26
	if n == cn {
		goto B
	}
	co = m.G14
	if n == co {
		goto B
	}
	cp = m.G5
	if n != cp {
		goto ah
	}
B:
	cq = m.G26
	W = base.B2i32(n == cq)
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if W < 0 {
		u = e
		v = aO
		goto c
	}
	z = W
	goto i
ad:
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = m.G25
	if V == ck {
		goto h
	}
	cl = m.G27
	if V != cl {
		goto aj
	}
	if e != y {
		goto h
	}
	z = 1
	goto i
aj:
	cm = m.G33
	if V != cm {
		goto h
	}
	if e != y {
		goto ag
	}
	z = 1
	goto i
ah:
	cr = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	W = cr
	goto ai
ak:
	if 1073741823 < I {
		j = H
		k = Y
		goto a
	}
	bu = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	bv = 193
	if bu != 0 {
		j = H
		k = bv
		goto a
	}
	bz = o
	bA = bv
	goto y
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
al:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	l = m.Env.PyObject_VectorcallMethod(m, cu, b+64, int32(-2147483647), X)
	a = m.M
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
	aW = 192
	if l == 0 {
		j = X
		k = aW
		goto a
	}
	cv = m.G26
	if l == cv {
		goto E
	}
	cw = m.G14
	if l == cw {
		goto E
	}
	cx = m.G5
	if l != cx {
		goto am
	}
E:
	cy = m.G26
	aY = base.B2i32(l == cy)
an:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	if aY == 0 {
		goto ao
	}
	t = 0
	goto d
am:
	aX = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto an
	}
	u = l
	v = 192
	goto c
ao:
	cz = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[77])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if a2 == 0 {
		goto ap
	}
	cB = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	h = cB
aq:
	if h == 0 {
		K = aW
		goto g
	}
	cD = m.G26
	if h == cD {
		goto G
	}
	cE = m.G14
	if h == cE {
		goto G
	}
	cF = m.G5
	if h != cF {
		goto ar
	}
G:
	cG = m.G26
	a4 = base.B2i32(h == cG)
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if a4 == 0 {
		goto at
	}
	t = 0
	goto d
ap:
	cC = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	h = cC
	goto aq
ar:
	a3 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a3 {
		a4 = a3
		goto as
	}
	u = h
	v = 192
	goto c
at:
	H = 0
	Y = 193
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[78])))
	o = Fn1905(m, cI)
	a = m.M
	if o == H {
		j = H
		k = Y
		goto a
	}
	cJ = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[79])))
	cK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a8 == 0 {
		goto au
	}
	cL = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, o, a7)
	a = m.M
	p = cL
av:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto ak
	}
	if 1073741823 < I {
		goto I
	}
	a9 = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	cN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cO = m.G32
	if cN == cO {
		goto aw
	}
	ab = 0
	be = b + 68
	A = p
	bf = -2147483648
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	s = Fn1906(m, A, be, bf)
	a = m.M
	Fn1893(m, ab)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if s == 0 {
		K = Y
		goto g
	}
	cP = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[80])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bj == 0 {
		goto ay
	}
	cR = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	i = cR
az:
	bk = 194
	if i == 0 {
		j = s
		k = bk
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bl + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	J = m.Env.PyObject_VectorcallMethod(m, cU, b+64, int32(-2147483645), int32(0))
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto n
	}
	ac = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		bo = ac
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn
aB:
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if J == 0 {
		j = s
		k = bk
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		t = s
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		t = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	t = s
	goto d
au:
	cM = m.Env.PyObject_GetAttr(m, o, a7)
	a = m.M
	p = cM
	goto av
aw:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
aC:
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bb {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb + 1
aD:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	ab = aa
	be = b + 64
	A = Z
	bf = 1
	goto ax
ay:
	cS = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	i = cS
	goto az
af:
	bt = bs + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	ad = bt
	L = d
	N = t
	goto aa
}
func Fn2441(m *base.Module, l0 int32) int32 {
	a := m.M
	var bD, d, bE, ac, bF, bG, bH, ad, ae, A, H, af, ag, ah, ai, aj int32
	var ak, I, bI, bJ, bK, bL, J, al, K, am, bM, an, L, bN, ao, bO int32
	var ap, aq, ar, as, N, at, au, O, B, P, Q, av, bP, aw, ax, C int32
	var bQ, D, bR, ay, az, aA, E, aB, o, p, bS, aC, bT, aD, bU, aE int32
	var R, bV, bW, bX, aF, u, bY, aG, S, bZ, aH, b0, aI, b1, aJ, v int32
	var aK, aL, aM, aN, b2, b3, T, b4, b5, b6, aO, aP, aQ, b7, b8, b9 int32
	var ca, U, cb, cc, cd, ce, V, cf, cg, aR, ch, ci, cj, ck, cl, cm int32
	var cn, co, k, cp, W, cq, cr, cs, q, aS, aT, ct, cu, cv, aU, aV int32
	var F, cw, cx, r, aW, cy, cz, cA, aX, aY, aZ, cB, cC, l, a0, cD int32
	var a1, s, cE, cF, cG, a2, a3, a4, a5, w, cH, cI, cJ, cK, n, cL int32
	var a6, a7, cM, cN, cO, a8, a9, x, cP, cQ, cR, cS, h, cT, cU, X int32
	var ba, bb, bc, cV, cW, cX, bd, be, y, cY, cZ, c0, c1, i, c2, c3 int32
	var Y, bf, bg, bh, c4, c5, c6, bi, bj, z, c7, c8, c9, da, j, db int32
	var dc, Z, bk, bl, bm, dd, de, df, bn, bo, t, bp, bq, dg, dh, di int32
	var br, bs, g, e, f, bt, bu, bv, bw, bx, b, c, dj, by, dk, dl int32
	var aa, bz, G, dm, bA, bB, dn, do, dp, dq, dr, ds, bC, ab int32
	_, _, _, _, _ = bM, cL, cT, c2, db
	bD = m.G0
	d = bD - 256
	m.G0 = d
	bE = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[82])))
	if ac == 0 {
		goto q
	}
	if ac != l0 {
		goto r
	}
	ab = 0
e:
	m.G0 = d + 256
	return ab
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ad {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad + 1
s:
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[82]))) = l0
	A = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[83]))) = A
	H = 0
	if A != 0 {
		goto t
	}
	b = H
	c = 1
a:
	dj = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[82])))
	if by == 0 {
		goto u
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[83])))
	if b^1|base.B2i32(dl == 0) != 0 {
		G = by
		goto v
	}
	aa = m.G1
	Fn2454(m, aa+18671, c, aa+1298)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[82])))
	if bz == 0 {
		goto c
	}
	G = bz
v:
	dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[82]))) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
c:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[82])))
	if ds != 0 {
		goto w
	}
	bC = -1
x:
	ab = bC
	goto e
r:
	bF = m.G1
	bG = m.G6
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+101013)
	a = m.M
	ab = -1
	goto e
t:
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = af + 1
y:
	ag = m.G1
	ah = m.Env.PyImport_AddModuleRef(m, ag+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[84]))) = ah
	if ah == 0 {
		b = H
		c = 1
		goto a
	}
	ai = m.G1
	aj = m.Env.PyImport_AddModuleRef(m, ai+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[85]))) = aj
	if aj == 0 {
		b = H
		c = 1
		goto a
	}
	ak = 0
	I = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[82])))
	bJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[84])))
	bK = m.Env.PyObject_SetAttrString(m, bI, I+88284, bJ)
	a = m.M
	if !(ak <= bK) {
		b = ak
		c = 1
		goto a
	}
	bL = m.G7
	J = *(*int32)(unsafe.Add(a, uint32(bL)))
	if J&-65536 == 51314688 {
		goto z
	}
	al = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(J) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(J)>>(uint(al)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K + 18676
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K + 57881
	am = d + 48
	bM = m.Env.PyOS_snprintf(m, am, int32(200), K+79303, d+al)
	a = m.M
	an = 1
	L = 0
	bN = m.Env.PyErr_WarnEx(m, L, am, an)
	a = m.M
	if bN < L {
		b = L
		c = an
		goto a
	}
z:
	ao = 0
	bO = m.G1
	ap = m.Env.PyTuple_New(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[86]))) = ap
	if ap == 0 {
		b = ao
		c = 1
		goto a
	}
	aq = 0
	ar = m.G1
	as = m.Env.PyBytes_FromStringAndSize(m, ar+107136, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[87]))) = as
	if as == 0 {
		b = aq
		c = 1
		goto a
	}
	N = 0
	at = m.G1
	au = m.Env.PyUnicode_FromStringAndSize(m, at+107136, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[88]))) = au
	if au == N {
		b = N
		c = 1
		goto a
	}
	O = 0
	B = O
	P = O
	Q = O
A:
	av = m.G1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(av+227616+B))))
	aw = bP & 31
	ax = 0
	C = m.Env.PyUnicode_DecodeUTF8(m, av+227872+P, aw, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = C
	if C == ax {
		D = C
		goto f
	}
	if uint32(Q) < 10 {
		D = C
		goto f
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	D = bQ
f:
	if D != 0 {
		goto B
	}
	b = 0
	c = 1
	goto a
C:
	aA = m.G1
	E = aA + 227872 + ay
	aB = m.Env.PyBytes_FromStringAndSize(m, E, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[89]))) = aB
	o = 0
	p = 1
	if aB == o {
		b = o
		c = p
		goto a
	}
	bS = m.G1
	aC = m.Env.PyBytes_FromStringAndSize(m, E+2, int32(133))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[90]))) = aC
	if aC == 0 {
		b = o
		c = p
		goto a
	}
	bT = m.G1
	aD = m.Env.PyBytes_FromStringAndSize(m, E+135, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[91]))) = aD
	if aD == 0 {
		b = o
		c = p
		goto a
	}
	bU = m.G1
	aE = m.Env.PyBytes_FromStringAndSize(m, E+140, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[92]))) = aE
	if aE == 0 {
		b = o
		c = p
		goto a
	}
	R = 148
D:
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV+927204+R)))
	bX = m.Env.PyObject_Hash(m, bW)
	a = m.M
	if bX == -1 {
		b = o
		c = p
		goto a
	}
	aF = R + 4
	if aF != 408 {
		R = aF
		goto D
	}
	u = 0
	bY = m.G1
	aG = m.Env.PyLong_FromLong(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[93]))) = aG
	if aG == u {
		b = u
		c = p
		goto a
	}
	S = 1
	bZ = m.G1
	aH = m.Env.PyLong_FromLong(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[94]))) = aH
	if aH == 0 {
		b = u
		c = S
		goto a
	}
	b0 = m.G1
	aI = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[95]))) = aI
	if aI == 0 {
		b = u
		c = S
		goto a
	}
	b1 = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	aJ = 1
	v = m.Env.PyTuple_Pack(m, aJ, d)
	a = m.M
	if v == 0 {
		goto E
	}
	aK = m.G1
	aL = Fn2442(m, 0, aK+737584, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[96]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		T = aL
		goto F
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[96])))
	T = b3
F:
	if T != 0 {
		aO = T
		goto g
	}
E:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto H
	}
	b = 1
	c = aJ
	goto a
B:
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(bR+927204+B+148))) = D
	ay = P + aw
	az = Q + 1
	if az != 61 {
		B = B + 4
		P = ay
		Q = az
		goto A
	}
	goto C
g:
	aP = m.G1
	aQ = Fn2442(m, aO, aP+737672, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[97]))) = aQ
	if aQ != 0 {
		goto I
	}
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 != 0 {
		goto b
	}
I:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 != 0 {
		goto b
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[98])))
	if ca == 0 {
		goto J
	}
	U = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[82])))
	cc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
	cd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[100])))
	ce = m.Env.PyObject_SetAttr(m, cb, cc, cd)
	a = m.M
	if ce < 0 {
		goto b
	}
J:
	V = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if V == 0 {
		goto b
	}
	cf = m.G1
	cg = m.Env.PyDict_GetItemString(m, V, cf+18676)
	a = m.M
	if cg != 0 {
		goto K
	}
	aR = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[82])))
	ci = m.Env.PyDict_SetItemString(m, V, aR+18676, ch)
	a = m.M
	if ci < 0 {
		goto b
	}
K:
	cj = Fn2443(m)
	a = m.M
	if cj < 0 {
		goto b
	}
	ck = Fn2444(m)
	a = m.M
	if ck < 0 {
		goto b
	}
	cl = Fn2445(m)
	a = m.M
	if cl < 0 {
		goto b
	}
	cm = Fn2446(m)
	a = m.M
	if cm < 0 {
		goto b
	}
	cn = Fn2447(m)
	a = m.M
	if cn < 0 {
		goto b
	}
	co = Fn2448(m)
	a = m.M
	if co < 0 {
		goto b
	}
	k = 1
	cp = Fn2449(m)
	a = m.M
	if 0 <= cp {
		goto L
	}
	b = k
	c = 1
	goto a
H:
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[96])))
	aO = b6
	goto g
b:
	bx = 1
	b = bx
	c = bx
	goto a
L:
	W = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cs
	q = Fn2450(m, d+48, 3)
	a = m.M
	if q == 0 {
		b = k
		c = 7
		goto a
	}
	aS = 0
	aT = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[83])))
	cu = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[104])))
	cv = m.Env.PyDict_SetItem(m, ct, cu, q)
	a = m.M
	if aS <= cv {
		goto M
	}
	g = q
	e = 7
	f = aS
d:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		b = k
		c = e
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		b = k
		c = e
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		b = k
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	c = e
	goto a
M:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	F = 0
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[105])))
	r = Fn2451(m, cx, F, F)
	a = m.M
	if r == 0 {
		b = k
		c = 14
		goto a
	}
	aW = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[83])))
	cz = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[105])))
	cA = m.Env.PyDict_SetItem(m, cy, cz, r)
	a = m.M
	if !(0 <= cA) {
		g = r
		e = 14
		f = F
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aZ = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[107])))
	l = Fn2451(m, cC, d+48, 1)
	a = m.M
	if l == 0 {
		b = 1
		c = 15
		goto a
	}
	a0 = 15
	cD = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[106])))
	s = Fn2452(m, l, a1)
	a = m.M
	if s == 0 {
		g = l
		e = a0
		f = F
		goto d
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[83])))
	cG = m.Env.PyDict_SetItem(m, cF, a1, s)
	a = m.M
	if !(0 <= cG) {
		g = l
		e = a0
		f = s
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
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
	w = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[103])))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[108])))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[83])))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[109])))
	n = Fn2453(m, w+737520, cH, cI, cJ, cK)
	a = m.M
	if n == 0 {
		b = 1
		c = 19
		goto a
	}
	cL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	a6 = 0
	a7 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[83])))
	cN = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[103])))
	cO = m.Env.PyDict_SetItem(m, cM, cN, n)
	a = m.M
	if !(a6 <= cO) {
		g = n
		e = 19
		f = a6
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	x = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[108])))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[83])))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[110])))
	h = Fn2453(m, x+737536, cP, cQ, cR, cS)
	a = m.M
	if h == 0 {
		b = 1
		c = 32
		goto a
	}
	cT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h)
	a = m.M
	cU = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = X
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
N:
	bb = 0
	bc = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[83])))
	cW = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[101])))
	cX = m.Env.PyDict_SetItem(m, cV, cW, h)
	a = m.M
	if !(bb <= cX) {
		g = h
		e = 32
		f = bb
		goto d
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
	y = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[102])))
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[108])))
	c0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[83])))
	c1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[112])))
	i = Fn2453(m, y+737552, cY, cZ, c0, c1)
	a = m.M
	if i == 0 {
		b = 1
		c = 43
		goto a
	}
	c2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i)
	a = m.M
	c3 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = Y
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bf {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf + 1
O:
	bg = 0
	bh = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[83])))
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[102])))
	c6 = m.Env.PyDict_SetItem(m, c4, c5, i)
	a = m.M
	if !(bg <= c6) {
		g = i
		e = 43
		f = bg
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	z = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[114])))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[108])))
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[83])))
	da = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
	j = Fn2453(m, z+737568, c7, c8, c9, da)
	a = m.M
	if j == 0 {
		b = 1
		c = 56
		goto a
	}
	db = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j)
	a = m.M
	dc = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = Z
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bk {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 1
P:
	bl = 0
	bm = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[83])))
	de = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[114])))
	df = m.Env.PyDict_SetItem(m, dd, de, j)
	a = m.M
	if !(bl <= df) {
		g = j
		e = 56
		f = bl
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		goto b
	}
	bp = 0
	bq = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[83])))
	dh = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[117])))
	di = m.Env.PyDict_SetItem(m, dg, dh, t)
	a = m.M
	if !(bp <= di) {
		g = t
		e = 1
		f = bp
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bs
	if bs != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
u:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn != 0 {
		goto c
	}
	do = m.G1
	dp = m.G3
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	m.Env.PyErr_SetString(m, dq, do+18671)
	a = m.M
	goto c
w:
	bC = 0
	goto x
}
func Fn2734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, cd, b, at, X, Y, au, Z, av, aa, aw, ab, ce, cf, ax, cg int32
	var ay, ch, az, ac, aA, ci, aB, cj, aC, ad, ck, H, cl, cm, cn, I int32
	var aD, aE, J, aF, aG, K, aH, ae, af, ag, aI, co, aJ, cp, aK, ah int32
	var cq, aL, cr, aM, d, L, N, aN, aO, cs, ct, i, cu, cv, c, r int32
	var aP, aQ, cw, cx, aR, cy, aS, cz, o, cA, aT, aU, aV, cB, cC, cD int32
	var O, aW, aX, P, aY, aZ, a0, cE, ai, cF, a1, cG, cH, a2, a3, aj int32
	var Q, a4, k, a5, cI, ak, cJ, s, a6, a7, cK, cL, cM, a8, g, cN int32
	var cO, al, am, a9, ba, bb, bc, p, t, bd, be, bf, f, bg, bh, bi int32
	var bj, bk, cP, cQ, u, v, bl, bm, an, ao, bn, bo, R, j, h, S int32
	var cR, cS, l, bp, e, bq, br, bs, bt, bu, bv, bw, bx, by, bz, cT int32
	var n, bA, cU, cV, T, bB, bC, bD, bE, bF, w, x, y, z, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, cW, cX, bO, bP, bQ, bR, bS, bT, bU, A int32
	var B, bV, ap, aq, ar, as, bW, bX, C, D, bY, bZ, b0, b1, b2, b3 int32
	var b4, q, E, b5, b6, U, b7, b8, V, b9, ca, W, cb, cc, F int32
	var cY, cZ int64
	_, _, _ = cn, cA, cD
	G = 0
	cd = m.G0
	b = cd - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	at = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	if l3 == G {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto f
	}
	if X == 0 {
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
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 24182
	cA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto S
	}
	aT = o + 7696
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 1 {
		goto U
	}
	aU = 3
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	if l2 < 1 {
		goto W
	}
	aV = o + 29060
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, o+106516, b)
	a = m.M
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	a0 = m.G1
	Fn2591(m, a0+24160, 202, a0+2886)
	a = m.M
	F = 0
c:
	m.G0 = b + 96
	return F
i:
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b7 {
		goto j
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b8
	if b8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b9 {
		goto k
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ca
	if ca != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		F = q
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		F = q
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cc
	if cc != 0 {
		F = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	F = q
	goto c
z:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto A
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if D == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	if C == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	q = bX
	E = bY
	goto i
n:
	bW = m.G1
	Fn2591(m, bW+24160, ap, bW+2886)
	a = m.M
	bX = 0
	C = aq
	D = ar
	bY = as
	goto z
o:
	bV = 0
	ap = 212
	aq = bV
	ar = bV
	as = k
	goto n
a:
	ap = A
	aq = B
	ar = f
	as = k
	goto n
Y:
	A = 215
	B = e
	goto a
Z:
	bU = m.G1
	Fn2591(m, bU+24160, 210, bU+2886)
	a = m.M
	q = 0
	E = d
	goto i
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	bT = m.G1
	Fn2591(m, bT+24160, 210, bT+2886)
	a = m.M
	q = 0
	E = d
	goto i
d:
	a5 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[122])))
	ak = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[123])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cI, ak, cJ)
	a = m.M
	if s == 0 {
		goto ab
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		g = s
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a6 + 1
	g = s
C:
	cN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cO = m.G32
	if cN == cO {
		goto ac
	}
	p = 0
	t = g
	bd = b + 84
	be = -2147483648
ad:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	f = Fn2583(m, t, bd, be)
	a = m.M
	if p == bf {
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto p
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if f == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
ae:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = m.G32
	if cP == cQ {
		goto af
	}
	R = b + 80 | 4
	j = c
	h = 0
	S = -2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	cR = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	cS = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[124])))
	if l == 0 {
		bx = j
		by = h
		goto ag
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bp + 1
ah:
	e = m.Env.PyObject_Vectorcall(m, j, R, S, l)
	a = m.M
	if h == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if e != 0 {
		goto ai
	}
	bw = 0
	bx = bw
	by = bw
ag:
	w = 213
	x = 0
	y = bx
	z = by
aj:
	if y == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if z == 0 {
		A = w
		B = x
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		A = w
		B = x
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		A = w
		B = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	A = w
	B = x
	goto a
G:
	if 1073741823 < aj {
		k = Q
		goto d
	}
	a4 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		k = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = Q
	goto d
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a2 <= 1073741823 {
		goto al
	}
	k = d
	goto d
H:
	cF = m.G5
	if ai != 0 {
		goto am
	}
	a1 = 0
	ap = 211
	aq = a1
	ar = a1
	as = cF
	goto n
an:
	cE = m.Env.PyObject_GetAttr(m, N, aR)
	a = m.M
	ai = cE
	goto H
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
ao:
	aO = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[121])))
	i = Fn2580(m, ct, b+80, 1)
	a = m.M
	if i == 0 {
		goto Z
	}
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[120])))
	c = Fn2581(m, i, cv)
	a = m.M
	if c == 0 {
		goto aa
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	if r == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto I
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	cw = m.G5
	if d != cw {
		goto ak
	}
	cx = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[125])))
	cy = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aS == 0 {
		goto an
	}
	cz = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, N, aR)
	a = m.M
	ai = cz
	goto H
u:
	switch l2 + -1 {
	case 0:
		ae = G
		af = 0
		goto J
	case 1:
		aG = G
		goto K
	case 2:
		goto ap
	default:
		goto R
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
v:
	ab = 0
	ce = m.G1
	cf = Fn2694(m, l3, l1+l2<<2, b+80, ab, b+64, l2, X, ce+24182, ab)
	a = m.M
	if cf < ab {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ax != 0 {
		ac = ax
		goto aq
	}
	cg = m.G14
	ay = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ay {
		goto ar
	}
	ch = m.G14
	*(*int32)(unsafe.Add(a, uint32(ch))) = ay + 1
ar:
	az = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	ac = az
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA != 0 {
		ad = aA
		goto as
	}
	ci = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aB {
		goto at
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = aB + 1
at:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	ad = aC
as:
	if l2 != 0 {
		d = ad
		L = ac
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ck != 0 {
		d = ad
		L = ac
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 24182
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 107136
	cl = m.G16
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, H+106516, b+32)
	a = m.M
	goto f
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aw {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	goto v
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	goto w
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	goto x
J:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	if af != 0 {
		ah = af
		goto ay
	}
	co = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aJ {
		goto az
	}
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(cp))) = aJ + 1
az:
	aK = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	ah = aK
ay:
	if ae != 0 {
		d = ae
		L = ah
		goto e
	}
	cq = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aL {
		goto aA
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aL + 1
aA:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	d = aM
	L = ah
	goto e
K:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aH + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	ae = aG
	af = K
	goto J
ap:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aF + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	aG = J
	goto K
S:
	aT = o + 8377
	goto T
U:
	aU = 1
	goto V
W:
	aV = o + 107136
	goto X
am:
	cG = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aj = cH
	Q = ai
	goto G
al:
	a3 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	aj = a3
	Q = d
	goto G
ab:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aD
	}
	cK = m.G20
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, a7, cL)
	a = m.M
	if cM == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	a8 = Fn2594(m, ak)
	a = m.M
	if a8 == 0 {
		goto o
	}
	g = a8
	goto C
ac:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
aE:
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ba + 1
aF:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	p = am
	t = al
	bd = b + 80
	be = 1
	goto ad
af:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bl {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bl + 1
aG:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bm + 1
aH:
	an = 2
	ao = b + 80
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		R = ao
		j = u
		h = v
		S = an
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		R = ao
		j = u
		h = v
		S = an
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = ao
	j = u
	h = v
	S = an
	goto q
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto M
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
M:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bM + 1
aJ:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	bO = m.Env.PyObject_VectorcallMethod(m, cX, b+80, int32(-2147483647), bN)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if bO == 0 {
		goto Y
	}
	bX = bO
	C = e
	D = f
	bY = k
	goto z
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bz + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	cT = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[127])))
	if n == 0 {
		bF = e
		goto aL
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bA + 1
aM:
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[128])))
	T = m.Env.PyObject_VectorcallMethod(m, cV, b+80, int32(-2147483646), n)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if T != 0 {
		goto aI
	}
	bF = 0
aL:
	w = 214
	x = e
	y = bF
	z = 0
	goto aj
}
func Fn2757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, b, aO, cB, T, aP, ar, aQ, as, aR, at, cC, cD, au, aS, av int32
	var aT, U, cE, cF, cG, aw, cH, cI, aU, ax, ay, aV, cJ, aW, aX, az int32
	var z, A, cK, cL, cM, cN, aY, B, aZ, aA, a0, cO, cP, D, a1, a2 int32
	var a3, cQ, a4, cR, a5, cS, cT, h, a6, aB, a7, cU, cV, a8, a9, ba int32
	var bb, bc, V, bd, cW, be, cX, aC, W, X, Y, bf, c, Z, E, bg int32
	var e, q, f, cY, cZ, bh, c0, aD, bi, aE, bj, bk, aF, aG, bl, bm int32
	var c1, c2, c3, aH, bn, bo, bp, bq, br, d, bs, bt, c4, c5, bu, bv int32
	var aa, bw, c6, bx, aI, by, bz, F, c7, c8, c9, da, bA, bB, bC, db int32
	var dc, dd, ab, bD, aJ, bE, bF, aK, bG, G, H, bH, bI, i, bJ, bK int32
	var de, aL, r, I, df, dg, bL, bM, bN, bO, bP, g, k, bQ, bR, bS int32
	var bT, bU, bV, dh, di, C, bW, bX, aM, bY, bZ, b0, dj, b1, dk, b2 int32
	var dl, b3, dm, dn, aN, b4, b5, b6, do, b7, b8, dp, dq, dr, s, j int32
	var t, u, v, b9, ca, cb, ac, ad, ae, af, ag, ah, ai, J, K, L int32
	var N, O, P, Q, cc, cd, w, aj, ak, al, x, y, ce, cf, cg, ch int32
	var ci, cj, ck, l, n, o, cl, cm, cn, co, cp, cq, p, am, cr, cs int32
	var an, ct, cu, R, ao, ds, dt, du, ap, cv, cw, aq, cx, cy, cz, S int32
	var dv int64
	_, _, _, _, _ = cG, da, dd, dr, du
	cA = m.G0
	b = cA - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aO = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cB
	dv = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dv
	if l3 == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto c
	}
	if T == 0 {
		goto u
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto v
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 88508
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U + 29060
	cE = m.G16
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, U+106516, b+48)
	a = m.M
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aq == 0 {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cx {
		goto k
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cy
	if cy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	cz = m.G1
	Fn2591(m, cz+88432, 463, cz+2886)
	a = m.M
	S = 0
e:
	m.G0 = b + 128
	return S
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ap == 0 {
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cv {
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cw
	if cw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao + 88508
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao + 29060
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ao+106516, b+80)
	a = m.M
	goto c
T:
	R = z + 2
	goto b
U:
	R = z + 3
	goto b
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ + 1
V:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	D = m.Env.PyObject_VectorcallMethod(m, cP, b+104, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if D != 0 {
		goto W
	}
	a3 = m.G1
	Fn2591(m, a3+88432, 464, a3+2886)
	a = m.M
	p = 0
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if am == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if an == 0 {
		S = p
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ct {
		S = p
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cu
	if cu != 0 {
		S = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	S = p
	goto e
x:
	aU = (2 - l2) & 3
	if aU == 0 {
		az = l2
		goto X
	}
	ax = l2
	ay = b + 120 + l2<<2
	aV = aU
Y:
	cJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cJ == 0 {
		R = ax
		goto b
	}
	aW = ax + 1
	aX = aV + -1
	if aX != 0 {
		ax = aW
		ay = ay + 4
		aV = aX
		goto Y
	}
	az = aW
X:
	if uint32(l2+1) < 3 {
		goto f
	}
	z = az
	A = b + 120 + az<<2
Z:
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	if cK == 0 {
		R = z
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cL != 0 {
		goto aa
	}
	R = z + 1
	goto b
Q:
	aw = 0
	cH = m.G1
	cI = Fn2694(m, l3, aP, b+104, aw, b+120, l2, T, cH+88508, aw)
	a = m.M
	if cI < aw {
		goto c
	}
	goto x
u:
	if l2 != 2 {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aS {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aS + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aT {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aT + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	goto f
v:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	at = 0
	cC = m.G1
	cD = Fn2694(m, l3, aP, b+104, at, b+120, l2, T, cC+88508, at)
	a = m.M
	if cD < at {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto x
R:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	goto v
aa:
	cM = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cM == 0 {
		goto T
	}
	cN = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cN == 0 {
		goto U
	}
	aY = z + 4
	if aY != 2 {
		z = aY
		A = A + 16
		goto Z
	}
	goto f
W:
	cQ = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[132])))
	cR = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if a5 == 0 {
		goto af
	}
	cS = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, aA, a4)
	a = m.M
	h = cS
ag:
	if h != 0 {
		goto ah
	}
	a6 = m.G1
	Fn2591(m, a6+88432, 465, a6+2886)
	a = m.M
	aB = 0
	l = aB
	n = aB
	o = aB
h:
	cl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cm
	if cm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if n == 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto m
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if o == 0 {
		p = l
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		p = l
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		p = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = l
	goto g
af:
	cT = m.Env.PyObject_GetAttr(m, aA, a4)
	a = m.M
	h = cT
	goto ag
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cU = m.G11
	if a7 == cU {
		goto ai
	}
	cV = m.G13
	if a7 != cV {
		goto aj
	}
ai:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a8 <= 1073741823 {
		goto ak
	}
	c = h
	Z = 0
	E = 0
n:
	bg = 0
	e = bg
	q = Z
	f = bg
al:
	if E != 0 {
		goto am
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cY != cZ {
		goto an
	}
	if bh <= q {
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c0+q<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bi < 1073741824 {
		bk = bi
		aF = aD
		goto z
	}
	aG = aD
A:
	d = aG
	bs = q + 1
ao:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = m.G13
	if bt == c4 {
		goto ap
	}
	c5 = m.G11
	if bt != c5 {
		goto aq
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bu != 2 {
		F = bu
		goto B
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bw {
		bx = bv
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = c6
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aI)))
	if by <= 1073741823 {
		bF = aa
		aK = aI
		bG = by
		goto C
	}
	G = aa
	H = aI
D:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		g = G
		k = H
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI == 0 {
		bN = G
		bO = d
		bP = H
		goto E
	}
	g = G
	k = H
j:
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
	if f == 0 {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bU + 1
as:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	C = m.Env.PyObject_VectorcallMethod(m, di, b+104, int32(-2147483647), bV)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if C != 0 {
		goto at
	}
	aM = 0
	ac = aM
	ad = c
	ae = 466
	af = g
	ag = k
	ah = aM
	ai = aM
G:
	if ad == 0 {
		w = ac
		aj = ae
		ak = af
		al = ag
		x = ah
		y = ai
		goto q
	}
	J = ac
	K = ad
	L = ae
	N = af
	O = ag
	P = ah
	Q = ai
H:
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		w = J
		aj = L
		ak = N
		al = O
		x = P
		y = Q
		goto q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		w = J
		aj = L
		ak = N
		al = O
		x = P
		y = Q
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	w = J
	aj = L
	ak = N
	al = O
	x = P
	y = Q
q:
	if w == 0 {
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ce {
		goto r
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cf
	if cf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if x == 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cg {
		goto s
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ch
	if ch != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	if y == 0 {
		goto t
	}
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ci {
		goto t
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cj
	if cj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	ck = m.G1
	Fn2591(m, ck+88432, aj, ck+2886)
	a = m.M
	l = 0
	n = ak
	o = al
	goto h
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto I
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	cb = 0
	ac = 0
	ad = s
	ae = t
	af = u
	ag = v
	ah = cb
	ai = cb
	goto G
J:
	if 1073741823 < aC {
		c = W
		Z = X
		E = Y
		goto n
	}
	bf = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		c = W
		Z = X
		E = Y
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = W
	Z = X
	E = Y
	goto n
aj:
	bb = 465
	bc = 0
	V = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if V != 0 {
		goto au
	}
	bd = 0
	s = bd
	j = h
	t = bb
	u = bc
	v = bd
	goto a
ak:
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	ba = 0
	aC = a9
	W = h
	X = ba
	Y = ba
	goto J
au:
	cW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cW)+112))
	if be == 0 {
		s = V
		j = h
		t = bb
		u = bc
		v = 0
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = cX
	W = V
	X = -1
	Y = be
	goto J
K:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		goto L
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	do = Fn2729(m)
	a = m.M
	if do != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4
	b7 = m.G1
	if r != 0 {
		goto aw
	}
	b8 = 29060
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b7 + b8
	dp = m.G34
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, b7+55638, b+32)
	a = m.M
av:
	J = r
	K = c
	L = 465
	N = e
	O = f
	P = 0
	Q = 0
	goto H
ay:
	dj = m.G26
	b1 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < b1 {
		goto az
	}
	dk = m.G26
	*(*int32)(unsafe.Add(a, uint32(dk))) = b1 + 1
az:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	dl = m.G26
	if 1073741823 < b2 {
		aN = dl
		goto M
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	dm = m.G26
	if b3 != 0 {
		aN = dm
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dn = m.G26
	aN = dn
M:
	l = aN
	n = g
	o = k
	goto h
i:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bp = m.G14
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		l = bp
		n = e
		o = f
		goto h
	}
	br = m.G14
	*(*int32)(unsafe.Add(a, uint32(br))) = bq + 1
	l = br
	n = e
	o = f
	goto h
am:
	bl = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bl != 0 {
		d = bl
		bs = q
		goto ao
	}
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto i
	}
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = Fn2615(m, bm, c2)
	a = m.M
	if c3 != 0 {
		goto aA
	}
	aH = 0
	J = aH
	K = c
	L = 465
	N = e
	O = f
	P = aH
	Q = aH
	goto H
z:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bk + 1
	aG = aF
	goto A
an:
	if bh <= q {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bj {
		aG = aE
		goto A
	}
	bk = bj
	aF = aE
	goto z
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
E:
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	g = bN
	k = bP
	goto j
aq:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto aB
	}
	s = c
	j = d
	t = 465
	u = e
	v = f
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bG + 1
	G = bF
	H = aK
	goto D
aC:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bD {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bD + 1
aD:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= bE {
		G = ab
		H = aJ
		goto D
	}
	bF = ab
	aK = aJ
	bG = bE
	goto C
B:
	if F < 3 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	c7 = m.G1
	c8 = m.G34
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, c7+106600, b)
	a = m.M
	s = c
	j = d
	t = 465
	u = e
	v = f
	goto a
ap:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bz == 2 {
		goto aC
	}
	F = bz
	goto B
aE:
	bA = 465
	if F < 0 {
		s = c
		j = d
		t = bA
		u = e
		v = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	bB = m.G1
	if F == 1 {
		goto aF
	}
	bC = 29060
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB + bC
	db = m.G34
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, bB+55638, b+16)
	a = m.M
	s = c
	j = d
	t = bA
	u = e
	v = f
	goto a
aF:
	bC = 107136
	goto aG
aB:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	de = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(de)+112))
	r = m.T0[aL].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if r == 0 {
		b4 = 0
		goto K
	}
	I = m.T0[aL].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if I == 0 {
		b4 = 1
		goto K
	}
	df = m.T0[aL].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	dg = Fn2728(m, df, 2)
	a = m.M
	if !(0 <= dg) {
		ac = r
		ad = c
		ae = 465
		af = e
		ag = f
		ah = I
		ai = i
		goto G
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		g = r
		k = I
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		g = r
		k = I
		goto j
	}
	bN = r
	bO = i
	bP = I
	goto E
at:
	bY = Fn2716(m, D, C)
	a = m.M
	if !(0 <= bY) {
		s = c
		j = C
		t = 466
		u = g
		v = k
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		goto P
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	if bY == 0 {
		e = g
		q = bs
		f = k
		goto al
	}
	goto ay
aw:
	b8 = 107136
	goto ax
}
func Fn3706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, ap, b4, U, aq, b5, b6, i, d, ar, f, V, b7, b8, b9 int32
	var ca, as, cb, cc, at, au, av, aw, D, W, X, cd, ax, Y, g, E int32
	var y, k, ce, cf, ay, cg, Z, az, aa, aA, ab, aB, ac, aC, aD, ch int32
	var ci, cj, ad, aE, aF, aG, aH, z, aI, e, aJ, aK, ck, cl, cm, cn int32
	var ae, co, cp, cq, aL, af, ag, cr, aM, aN, h, cs, aO, ct, aP, cu int32
	var cv, l, F, aQ, cw, aR, cx, aS, cy, cz, aT, cA, cB, cC, cD, aU int32
	var aV, c, aW, aX, aY, cE, G, cF, aZ, cG, a0, cH, a1, a2, cI, a3 int32
	var cJ, cK, a4, a5, a6, a7, a8, cL, a9, cM, ba, cN, bb, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, ah, cY, bc, cZ, bd, be, bf, c0, bg int32
	var bh, bi, c1, bj, c2, bk, bl, bm, c3, bn, c4, bo, bp, c5, bq, br int32
	var bs, c6, bt, c7, bu, c8, bv, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, H, ai, j, dj, aj, I, ak, bw, n, bx, dk, dl, dm, by, bz int32
	var dn, al, do, am, bA, bB, J, bC, K, dp, dq, dr, o, p, q, r int32
	var s, L, N, O, P, Q, bD, bE, t, u, v, w, x, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, A, bP, B, R, bQ, bR, S, bS, bT int32
	var bU, bV, ds, dt, du, dv, dw, bW, bX, T, bY, bZ, b0, C int32
	var dx int64
	var dy, dz, b1, an, dA, b2, ao, dB float64
	_, _, _, _, _ = ca, cW, dh, dr, dw
	b3 = m.G0
	b = b3 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	ap = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	dx = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dx
	if l3 == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
		goto B
	}
	if l2 != 0 {
		goto C
	}
	aq = 0
	b5 = m.G1
	b6 = Fn3650(m, l3, l1+l2<<2, b+104, b+120, aq, U, b5+79404)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b6 < aq {
		goto R
	}
	if i != 0 {
		goto S
	}
	bU = b + 104
T:
	bV = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bU)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bV + 79404
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dt
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, bV+96628, b+48)
	a = m.M
R:
	if i == 0 {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bW {
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bZ
	if bZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	b0 = m.G1
	Fn3552(m, b0+79385, 549, b0+3459)
	a = m.M
	C = 0
h:
	m.G0 = b + 128
	return C
D:
	R = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if R == 0 {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bQ {
		goto n
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bR
	if bR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if S == 0 {
		C = B
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		C = B
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bT
	if bT != 0 {
		C = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	C = B
	goto h
f:
	bP = m.G1
	Fn3552(m, bP+79385, A, bP+3459)
	a = m.M
	B = ar
	goto D
e:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto E
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if v == 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if x == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	if t == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if u == 0 {
		A = w
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		A = w
		goto f
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		A = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	A = w
	goto f
F:
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		t = N
		u = O
		v = g
		w = P
		x = Q
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		t = N
		u = O
		v = g
		w = P
		x = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	t = N
	u = O
	v = g
	w = P
	x = Q
	goto e
c:
	if o == 0 {
		t = p
		u = q
		v = g
		w = r
		x = s
		goto e
	}
	L = o
	N = p
	O = q
	P = r
	Q = s
	goto F
i:
	o = e
	p = l
	q = 0
	r = F
	s = h
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 79404
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 29060
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, K+106516, b+16)
	a = m.M
	goto d
U:
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cb = m.G11
	if as == cb {
		goto V
	}
	cc = m.G13
	if as != cc {
		goto W
	}
V:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if at <= 1073741823 {
		goto X
	}
	Y = 0
	g = i
	E = 0
G:
	y = Y
	k = 0
Y:
	if E != 0 {
		goto Z
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = m.G11
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ce != cf {
		goto aa
	}
	if ay <= y {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(cg+y<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if az < 1073741824 {
		ab = Z
		aB = az
		goto H
	}
	ac = Z
I:
	aI = y + 1
	e = ac
ab:
	if k == 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	ck = m.G5
	if e != ck {
		goto ac
	}
	cl = m.G1
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+67335)
	a = m.M
	ae = 0
	co = m.G5
	L = co
	N = ae
	O = ae
	P = 553
	Q = ae
	goto F
B:
	if l2 != 0 {
		goto C
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 79404
	b7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, V+96628, b)
	a = m.M
	goto d
S:
	d = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d == 0 {
		bU = b + 104 | 4
		goto T
	}
	ar = 0
	f = m.Env.PyList_New(m, ar)
	a = m.M
	if f != 0 {
		goto U
	}
	A = 552
	goto f
W:
	av = 553
	aw = 0
	D = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if D != 0 {
		goto ad
	}
	W = 0
	t = W
	u = W
	v = W
	w = av
	x = aw
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(i))) = at + 1
	au = 0
	Y = au
	g = i
	E = au
	goto G
ad:
	X = 0
	cd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	if ax == X {
		t = X
		u = X
		v = D
		w = av
		x = aw
		goto e
	}
	Y = -1
	g = D
	E = ax
	goto G
ae:
	bC = 0
	o = e
	p = bC
	q = bC
	r = 552
	s = h
	goto c
j:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto J
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if k == 0 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	if z == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	B = f
	goto D
Z:
	aC = m.T0[E].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aC != 0 {
		aI = y
		e = aC
		goto ab
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto j
	}
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = Fn3576(m, aD, ci)
	a = m.M
	if cj != 0 {
		goto af
	}
	ad = 0
	o = k
	p = ad
	q = ad
	r = 553
	s = ad
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
	ac = ab
	goto I
aa:
	if ay <= y {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g+16+y<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		ac = aa
		goto I
	}
	ab = aa
	aB = aA
	goto H
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
ac:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cq = m.G9
	if cp != cq {
		goto ag
	}
	aL = m.Env.PyDict_Copy(m, e)
	a = m.M
	if aL != 0 {
		h = aL
		goto K
	}
	af = 0
	o = e
	p = af
	q = af
	r = 553
	s = af
	goto c
K:
	cs = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[136])))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aP == 0 {
		goto ah
	}
	cu = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, e, aO)
	a = m.M
	l = cu
ai:
	F = 553
	if l != 0 {
		goto aj
	}
	aQ = 0
	o = e
	p = aQ
	q = aQ
	r = F
	s = h
	goto c
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	cr = m.G9
	aM = Fn3548(m, cr, b+108, -2147483647, ag)
	a = m.M
	if aM != 0 {
		h = aM
		goto K
	}
	aN = 0
	o = e
	p = ag
	q = aN
	r = 553
	s = aN
	goto c
ah:
	cv = m.Env.PyObject_GetAttr(m, e, aO)
	a = m.M
	l = cv
	goto ai
aj:
	cw = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[137])))
	cx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cx)+64))
	if aS == 0 {
		goto ak
	}
	cy = m.G1
	cz = m.Env.Py_EnterRecursiveCall(m, cy+14034)
	a = m.M
	if cz != 0 {
		goto i
	}
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, l, aR, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aT != 0 {
		c = aT
		goto L
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA != 0 {
		goto i
	}
	cB = m.G1
	cC = m.G24
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.Env.PyErr_SetString(m, cD, cB+53068)
	a = m.M
	goto i
L:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto M
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G25
	if aY != cE {
		goto al
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = m.G25
	if G != cF {
		goto am
	}
	dy = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aZ = m.Env.PyFloat_FromDouble(m, base.F64_add(dy, dz))
	a = m.M
	if aZ != 0 {
		j = aZ
		goto a
	}
b:
	o = e
	p = 0
	q = c
	r = F
	s = h
	goto c
ak:
	aU = 0
	aV = m.Env.PyObject_Call(m, l, aR, aU)
	a = m.M
	if aV == aU {
		goto i
	}
	c = aV
	goto L
g:
	bx = 0
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[138])))
	dm = m.Env.PyDict_SetItem(m, h, dl, n)
	a = m.M
	if dm < bx {
		o = e
		p = n
		q = bx
		r = F
		s = h
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	dn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dn <= al {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al + 1
	do = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(do+al<<2))) = h
	J = 0
u:
	if J == 0 {
		y = aI
		k = e
		goto Y
	}
	goto ae
O:
	if 1073741823 < ak {
		n = I
		goto g
	}
	bw = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		n = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = I
	goto g
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	I = c
	ak = aj
	goto O
a:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	I = j
	ak = dj
	goto O
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
	j = d
	goto a
w:
	if H != 0 {
		j = H
		goto a
	}
	goto b
al:
	cX = m.G27
	if aY != cX {
		goto ao
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G27
	if ah != cY {
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bc) {
		goto aq
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = cZ * (1 - bc&3)
	if bd != 0 {
		goto ar
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be <= 1073741823 {
		goto as
	}
	n = c
	goto g
am:
	cG = m.G27
	if G != cG {
		goto at
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(a0) {
		goto au
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = cH * (1 - a0&3)
	if a1 != 0 {
		goto av
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a2 < 1073741824 {
		ai = a2
		goto v
	}
	j = d
	goto a
at:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if cJ&1 == 0 {
		goto x
	}
	cK = m.G25
	a4 = *(*int32)(unsafe.Add(a, uint32(cK)+48))
	if a4 == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 == 0 {
		goto x
	}
	a6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if a6 != 0 {
		j = a6
		goto a
	}
	goto b
y:
	dA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a3 = m.Env.PyFloat_FromDouble(m, base.F64_add(an, dA))
	a = m.M
	if a3 != 0 {
		j = a3
		goto a
	}
	goto b
av:
	an = base.F64_convert_i32_s(a1)
	goto y
au:
	b1 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(b1, float64(-1)) != 0 {
		an = b1
		goto y
	}
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		an = float64(-1)
		goto y
	}
	goto b
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+48))
	if a7 == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 == 0 {
		goto k
	}
	cL = m.G39
	a9 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if cL != a9 {
		H = a9
		goto w
	}
	cM = m.G39
	ba = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ba {
		goto k
	}
	cN = m.G39
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = bb
	if bb != 0 {
		goto k
	}
	cO = m.G39
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 43
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cQ
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 104
	cU = m.G16
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, cT+106916, b+64)
	a = m.M
	goto b
ao:
	di = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	H = di
	goto w
z:
	br = *(*int32)(unsafe.Add(a, uint32(ah)+48))
	if br == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == 0 {
		goto l
	}
	c6 = m.G39
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if c6 != bt {
		H = bt
		goto w
	}
	c7 = m.G39
	bu = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < bu {
		goto l
	}
	c8 = m.G39
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = bv
	if bv != 0 {
		goto l
	}
	c9 = m.G39
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 43
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = db
	de = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 104
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, de+106916, b+80)
	a = m.M
	goto b
ap:
	c3 = m.G25
	if ah != c3 {
		goto z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bn) {
		goto aw
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = c4 * (1 - bn&3)
	if bo != 0 {
		goto ax
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp <= 1073741823 {
		goto ay
	}
	n = c
	goto g
Q:
	c2 = m.G27
	bk = *(*int32)(unsafe.Add(a, uint32(c2)+48))
	if bk == 0 {
		goto z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == 0 {
		goto z
	}
	bm = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if bm != 0 {
		j = bm
		goto a
	}
	goto b
aq:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if c1&1 == 0 {
		goto Q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if bj < 1073741824 {
		ai = bj
		goto v
	}
	j = d
	goto a
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bf) {
		goto Q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = c0 * (1 - bf&3)
	if bg != 0 {
		goto az
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bh {
		j = d
		goto a
	}
	ai = bh
	goto v
as:
	aj = be + 1
	goto P
az:
	bi = m.Env.PyLong_FromSsize_t(m, bg+bd)
	a = m.M
	if bi != 0 {
		j = bi
		goto a
	}
	goto b
A:
	dB = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bq = m.Env.PyFloat_FromDouble(m, base.F64_add(ao, dB))
	a = m.M
	if bq != 0 {
		j = bq
		goto a
	}
	goto b
ax:
	ao = base.F64_convert_i32_s(bo)
	goto A
aw:
	b2 = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(b2, float64(-1)) != 0 {
		ao = b2
		goto A
	}
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		ao = float64(-1)
		goto A
	}
	goto b
ay:
	aj = bp + 1
	goto P
an:
	am = m.Env.PyList_Append(m, f, h)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		J = am
		goto u
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		J = am
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	J = am
	goto u
}
func Fn4600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b4, b, ae, b5, Y, af, b6, b7, ag, b8, ah, b9, ai, B, c, aj int32
	var ca, cb, cc, cd, ce, Z, cf, cg, ch, ci, O, ak, al, am, P, an int32
	var cj, ao, ap, C, ck, cl, aq, ar, as, at, au, Q, cm, cn, co, e int32
	var av, cp, aw, cq, ax, aa, ay, az, cr, cs, s, t, aA, ct, cu, u int32
	var k, aB, aC, cv, aD, D, aE, aF, ab, aG, cw, aH, cx, aI, cy, cz int32
	var f, cA, cB, cC, cD, aJ, aK, aL, aM, aN, aO, aP, cE, aQ, cF, aR int32
	var cG, cH, v, aS, aT, cI, aU, aV, aW, aX, cJ, ac, cK, E, aY, aZ int32
	var cL, cM, cN, a0, g, cO, cP, R, o, a1, a2, a3, a4, cQ, a5, ad int32
	var cR, a6, p, F, G, a7, a8, a9, h, ba, bb, bc, bd, be, bf, cS int32
	var cT, cU, cV, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, cW, bq, cX int32
	var br, cY, cZ, q, w, bs, bt, S, bu, bv, d, l, bw, bx, c0, c1 int32
	var by, bz, bA, H, I, bB, bC, bD, bE, bF, J, K, L, bG, bH, bI int32
	var bJ, bK, x, y, bL, i, j, bM, bN, z, A, bO, bP, bQ, bR, bS int32
	var bT, T, U, bU, r, n, bV, bW, V, bX, bY, W, bZ, b0, X, b1 int32
	var b2, b3, N int32
	var c2 int64
	_, _, _, _ = ce, ci, ck, co
	b4 = m.G0
	b = b4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ae = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	c2 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c2
	if l3 == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto c
	}
	if Y == 0 {
		goto o
	}
	if l2 != 0 {
		goto p
	}
	af = 0
	b6 = m.G1
	b7 = Fn4584(m, l3, l1+l2<<2, b+56, b+72, af, Y, b6+25788)
	a = m.M
	if b7 < af {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag != 0 {
		B = ag
		goto P
	}
	b8 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ah {
		goto Q
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = ah + 1
Q:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	B = ai
P:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c != 0 {
		goto R
	}
	aj = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 25788
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb
	cc = m.G16
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, aj+96628, b+48)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b1 {
		goto i
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b2
	if b2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	b3 = m.G1
	Fn4497(m, b3+25760, 104, b3+1938)
	a = m.M
	N = 0
f:
	m.G0 = b + 80
	return N
e:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		N = n
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		N = n
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		N = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	N = n
	goto f
g:
	bU = m.G1
	Fn4497(m, bU+25760, U, bU+1938)
	a = m.M
	r = T
	n = 0
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		aw = B
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
	cp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = cp
S:
	cq = m.G5
	if aw != cq {
		goto h
	}
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax != 0 {
		goto T
	}
	T = e
	U = 108
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 25788
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q + 29060
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, Q+106516, b+16)
	a = m.M
	goto c
R:
	am = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[142])))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[143])))
	if an < 1 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if cj != 12 {
		goto s
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[143]))) = ap
	C = *(*int32)(unsafe.Add(a, uint32(ao+943620+ap<<2)+880))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	ck = m.Env.PyObject_Init(m, C, P)
	a = m.M
	m.Env.PyObject_GC_Track(m, C)
	a = m.M
	e = C
	goto r
O:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
o:
	if l2 != 0 {
		goto p
	}
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 25788
	cf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	cg = m.G16
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, Z+96628, b)
	a = m.M
	goto c
s:
	cl = *(*int32)(unsafe.Add(a, uint32(P)+152))
	aq = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, P, 0)
	a = m.M
	if aq != 0 {
		e = aq
		goto r
	}
	ar = 104
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		T = as
		U = ar
		goto g
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	T = au
	U = ar
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[144])))
	s = Fn4495(m, cs, b+60, -2147483647)
	a = m.M
	if s != 0 {
		goto U
	}
	T = e
	U = 109
	goto g
T:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto h
U:
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = 0
	k = m.Env.PyObject_VectorcallMethod(m, cu, b+56, int32(-2147483646), u)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if k != 0 {
		goto W
	}
	i = 110
	j = u
a:
	bM = m.G1
	Fn4497(m, bM+25760, i, bM+1938)
	a = m.M
	bN = j
X:
	z = 0
	A = bN
u:
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if k == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if A == 0 {
		r = e
		n = z
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		r = e
		n = z
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT != 0 {
		r = e
		n = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = e
	n = z
	goto e
W:
	cv = m.G5
	if k == cv {
		goto w
	}
	aD = 0
	D = Fn4591(m, k, aD, aD)
	a = m.M
	if D != 0 {
		goto Y
	}
	i = 111
	j = 0
	goto a
w:
	cw = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[146])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aI == 0 {
		goto Z
	}
	cy = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	f = cy
aa:
	if f != 0 {
		goto ab
	}
	i = 113
	j = u
	goto a
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if D != c {
		goto w
	}
	ab = 0
	aG = Fn4591(m, k, 1, ab)
	a = m.M
	if aG != 0 {
		z = aG
		A = ab
		goto u
	}
	i = 112
	j = ab
	goto a
Z:
	cz = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	f = cz
	goto aa
ab:
	cA = m.G26
	if f == cA {
		goto y
	}
	cB = m.G14
	if f == cB {
		goto y
	}
	cC = m.G5
	if f != cC {
		goto ac
	}
y:
	cD = m.G26
	aK = base.B2i32(f == cD)
ad:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if aK == 0 {
		goto ae
	}
	aN = m.G26
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		d = aN
		goto b
	}
	aP = m.G26
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	d = aP
b:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto af
	}
	i = 124
	j = d
	goto a
d:
	bL = m.G1
	Fn4497(m, bL+25760, x, bL+1938)
	a = m.M
	bN = y
	goto X
A:
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	x = bI
	y = bK
	goto d
l:
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		x = J
		y = L
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		x = J
		y = L
		goto d
	}
	bI = J
	bJ = K
	bK = L
	goto A
B:
	J = bE
	K = bF
	L = 0
	goto l
ac:
	aJ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aJ {
		aK = aJ
		goto ad
	}
	bE = 113
	bF = f
	goto B
m:
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if bB <= 1073741823 {
		goto ag
	}
	x = H
	y = 0
	goto d
ae:
	cE = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[147])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aR == 0 {
		goto ah
	}
	cG = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	v = cG
ai:
	if v != 0 {
		goto aj
	}
	i = 115
	j = u
	goto a
ah:
	cH = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	v = cH
	goto ai
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	cI = m.G5
	if v == cI {
		goto ak
	}
	aU = m.G26
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		d = aU
		goto b
	}
	aW = m.G26
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	d = aW
	goto b
ak:
	aX = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[148])))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[149])))
	cK = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ac, cK)
	a = m.M
	if E == 0 {
		goto al
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aY {
		g = E
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aY + 1
	g = E
D:
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cP = m.G32
	if cO != cP {
		goto am
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a1 + 1
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a2 + 1
ao:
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	cQ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[150])))
	if a5 == 0 {
		goto ap
	}
	p = a5
	F = R
	G = o
	a7 = b + 56
	a8 = 1
aq:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a9 + 1
ar:
	h = m.Env.PyObject_Vectorcall(m, F, a7, a8, p)
	a = m.M
	if G == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if h != 0 {
		goto as
	}
	x = 117
	y = 0
	goto d
al:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto H
	}
	cL = m.G20
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aZ, cM)
	a = m.M
	if cN != 0 {
		goto at
	}
	i = 117
	j = u
	goto a
H:
	a0 = Fn4500(m, ac)
	a = m.M
	if a0 != 0 {
		g = a0
		goto D
	}
	i = 117
	j = u
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
I:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if bk == 0 {
		goto au
	}
	bn = m.G26
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		d = bn
		goto b
	}
	bp = m.G26
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	d = bp
	goto b
av:
	H = 117
	I = g
	goto m
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	H = 117
	I = R
	goto m
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	cR = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[150])))
	if a6 == ad {
		goto av
	}
	p = a6
	F = g
	G = ad
	a7 = b + 60
	a8 = -2147483648
	goto aq
as:
	cS = m.G26
	if h == cS {
		goto L
	}
	cT = m.G14
	if h == cT {
		goto L
	}
	cU = m.G5
	if h != cU {
		goto aw
	}
L:
	cV = m.G26
	bk = base.B2i32(h == cV)
	goto I
aw:
	bg = 0
	bh = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bg <= bh {
		bk = bh
		goto I
	}
	J = 117
	K = h
	L = bg
	goto l
au:
	cW = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[151])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if br == 0 {
		goto ax
	}
	cY = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	q = cY
ay:
	if q != 0 {
		goto az
	}
	i = 122
	j = 0
	goto a
ax:
	cZ = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	q = cZ
	goto ay
az:
	w = Fn4601(m, e, q)
	a = m.M
	if w == 0 {
		bE = 121
		bF = q
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	S = Fn4602(m, w)
	a = m.M
	if S == 0 {
		H = 121
		I = w
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		d = S
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		d = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = S
	goto b
af:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c1 = m.Env.PyObject_SetItem(m, c0, s, l)
	a = m.M
	if !(0 <= c1) {
		J = 124
		K = l
		L = d
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bA + 1
aC:
	z = d
	A = d
	goto u
ag:
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	bD = 0
	if bC != 0 {
		x = H
		y = bD
		goto d
	}
	bI = H
	bJ = I
	bK = bD
	goto A
}
func Fn5579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bO, b, Z, aa, bP, bQ, bR, ap, bS, y, aq, g, ar, bT, z int32
	var as, h, at, bU, au, bV, av, q, e, i, aw, ax, bW, bX, bY, bZ int32
	var b0, s, ay, az, ab, b1, b2, b3, b4, ac, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, A, B, ch, ci, cj, aA, j, aB, ck, cl int32
	var aC, cm, aD, aE, aF, aG, cn, co, cp, cq, aH, aI, cr, cs, aJ, ad int32
	var aK, aL, ae, ct, aM, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var C, d, af, cF, aN, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var D, f, ag, cR, aO, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var E, k, F, c3, c4, c5, c6, aP, G, c7, c8, c9, aQ, ah, ai, aj int32
	var aR, n, aS, aT, aU, aV, aW, aX, aY, H, aZ, ak, a0, a1, a2, da int32
	var al, db, t, a3, a4, dc, dd, de, a5, a6, a7, l, df, dg, am, an int32
	var a8, a9, ba, bb, bc, r, u, bd, dh, be, bf, bg, bh, bi, v, I int32
	var J, K, bj, bk, L, N, O, bl, bm, o, p, bn, bo, bp, bq, c int32
	var br, w, P, bs, bt, Q, bu, bv, R, bw, bx, S, by, bz, T, bA int32
	var bB, U, bC, bD, V, bE, bF, W, bG, bH, X, bI, bJ, Y, bK, bL int32
	var bM, x int32
	var bN, di, dj, dk int64
	_, _, _ = b0, b4, cj
	ao = 0
	bO = m.G0
	b = bO - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	Z = m.G1
	di = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dk
	if l3 == ao {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto q
	}
	if l2 != 0 {
		goto r
	}
	bP = m.G1
	bQ = Fn5564(m, l3, l1+l2<<2, b+96, b+64, 0, aa, bP+52786)
	a = m.M
	if -1 < bQ {
		goto N
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = bR
O:
	if s == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bF
	if bF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bI {
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Y == 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	if bL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	bM = m.G1
	Fn5524(m, bM+52765, 197, bM+2186)
	a = m.M
	x = 0
c:
	m.G0 = b + 144
	return x
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if P == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if U == 0 {
		x = w
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		x = w
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bD
	if bD != 0 {
		x = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	x = w
	goto c
a:
	br = m.G1
	Fn5524(m, br+52765, c, br+2186)
	a = m.M
	w = 0
	goto s
n:
	aB = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	aC = 0
	cm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aE = Fn5571(m, b+128, 3, cm+208, aD<<25>>31+int32(uint32(aD)>>2)&7)
	a = m.M
	if aE != 0 {
		goto P
	}
	v = j
	I = 0
	J = 264
	K = aC
t:
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto u
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if I == 0 {
		o = J
		p = K
		goto o
	}
	L = I
	N = J
	O = K
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		o = N
		p = O
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bm
	if bm != 0 {
		o = N
		p = O
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	o = N
	p = O
o:
	if p == 0 {
		c = o
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		c = o
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		c = o
		goto a
	}
	bp = o
	bq = p
R:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	c = bp
	goto a
S:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		j = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aA + 1
	j = i
	goto n
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 52786
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 29060
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, B+106516, b+16)
	a = m.M
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b5 = m.G33
	if ac == b5 {
		goto S
	}
	b6 = m.G27
	if ac != b6 {
		goto U
	}
	b7 = m.G27
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+44))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	A = b9
v:
	if A != 0 {
		j = A
		goto n
	}
	c = 268
	goto a
q:
	if l2 != 0 {
		goto r
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 52786
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, ab+96628, b)
	a = m.M
	goto b
N:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap != 0 {
		g = ap
		goto V
	}
	bS = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[158])))
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aq + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	g = y
V:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar != 0 {
		h = ar
		goto X
	}
	bT = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[159])))
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = as + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	h = z
X:
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if at != 0 {
		q = at
		goto Z
	}
	bU = m.G26
	au = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < au {
		goto aa
	}
	bV = m.G26
	*(*int32)(unsafe.Add(a, uint32(bV))) = au + 1
aa:
	av = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	q = av
Z:
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if e != 0 {
		goto ab
	}
	aw = b + 96
ac:
	ax = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aw)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax + 52786
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, ax+96628, b+48)
	a = m.M
	s = e
	goto O
ab:
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if i != 0 {
		goto T
	}
	aw = b + 96 | 4
	goto ac
U:
	ca = m.G25
	if ac == ca {
		cb = m.G25
		cc = *(*int32)(unsafe.Add(a, uint32(cb)+44))
		cd = m.T0[cc].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		A = cd
		goto v
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[160])))
	cg = m.Env.PyObject_Format(m, i, cf)
	a = m.M
	A = cg
	goto v
P:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	cn = m.G26
	if q == cn {
		goto x
	}
	co = m.G14
	if q == co {
		goto x
	}
	cp = m.G5
	if q != cp {
		goto ad
	}
x:
	cq = m.G26
	aI = base.B2i32(q == cq)
ae:
	if aI == 0 {
		goto d
	}
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[161])))
	aJ = Fn5573(m, b+140, cs)
	a = m.M
	if aJ != 0 {
		goto af
	}
	c = 274
	goto a
ad:
	aH = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto ae
	}
	c = 273
	goto a
d:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ct = m.G33
	if ae != ct {
		goto ag
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		d = h
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
	d = h
y:
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = m.G33
	if af != cF {
		goto ah
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		f = e
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aN + 1
	f = e
z:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cR = m.G33
	if ag != cR {
		goto ai
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		k = g
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aO + 1
	k = g
A:
	F = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	G = 7
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = 25
	ai = 31
	aj = 2
	aR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = Fn5571(m, b+96, G, c7+c8+c9+422, aQ<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(aQ)>>(uint(aj)%32))&G|(aP<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(aP)>>(uint(aj)%32))&G)|(aR<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(aR)>>(uint(aj)%32))&G))
	a = m.M
	if n != 0 {
		goto aj
	}
	v = f
	I = d
	J = 277
	K = k
	goto t
af:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto d
ag:
	cu = m.G27
	if ae != cu {
		goto ak
	}
	cv = m.G27
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+44))
	cx = m.T0[cw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	C = cx
B:
	if C != 0 {
		d = C
		goto y
	}
	c = 278
	goto a
ak:
	cy = m.G25
	if ae == cy {
		cz = m.G25
		cA = *(*int32)(unsafe.Add(a, uint32(cz)+44))
		cB = m.T0[cA].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		C = cB
		goto B
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[160])))
	cE = m.Env.PyObject_Format(m, h, cD)
	a = m.M
	C = cE
	goto B
ah:
	cG = m.G27
	if af != cG {
		goto al
	}
	cH = m.G27
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+44))
	cJ = m.T0[cI].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	D = cJ
C:
	if D != 0 {
		f = D
		goto z
	}
	L = d
	N = 293
	O = 0
	goto Q
al:
	cK = m.G25
	if af == cK {
		cL = m.G25
		cM = *(*int32)(unsafe.Add(a, uint32(cL)+44))
		cN = m.T0[cM].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		D = cN
		goto C
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[160])))
	cQ = m.Env.PyObject_Format(m, e, cP)
	a = m.M
	D = cQ
	goto C
ai:
	cS = m.G27
	if ag != cS {
		goto am
	}
	cT = m.G27
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+44))
	cV = m.T0[cU].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	E = cV
D:
	if E != 0 {
		k = E
		goto A
	}
	v = f
	I = d
	J = 294
	K = aC
	goto t
am:
	cW = m.G25
	if ag == cW {
		cX = m.G25
		cY = *(*int32)(unsafe.Add(a, uint32(cX)+44))
		cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		E = cZ
		goto D
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[160])))
	c2 = m.Env.PyObject_Format(m, g, c1)
	a = m.M
	E = c2
	goto D
aj:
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
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	aY = Fn5573(m, b+140, n)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if aY == 0 {
		goto an
	}
	if 1073741823 < H {
		goto H
	}
	aZ = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a0 {
		goto I
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a1
	if a1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
I:
	a2 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[166])))
	al = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[167])))
	db = *(*int32)(unsafe.Add(a, uint32(al)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, da, al, db)
	a = m.M
	if t == 0 {
		goto ao
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		l = t
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a3 + 1
	l = t
J:
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dg = m.G32
	if df == dg {
		goto ap
	}
	bc = -2147483647
	r = 0
	u = l
	bd = b + 92
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	dh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dh
	be = Fn5544(m, u, bd, bc)
	a = m.M
	if r == 0 {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if be != 0 {
		w = be
		goto s
	}
	c = 298
	goto a
an:
	if H <= 1073741823 {
		goto ar
	}
	c = 277
	goto a
ao:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto L
	}
	dc = m.G20
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a4, dd)
	a = m.M
	if de != 0 {
		goto as
	}
	c = 298
	goto a
L:
	a5 = Fn5565(m, al)
	a = m.M
	if a5 != 0 {
		l = a5
		goto J
	}
	c = 298
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
ar:
	a6 = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	a7 = 277
	if a6 != 0 {
		c = a7
		goto a
	}
	bp = a7
	bq = n
	goto R
ap:
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a8 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a8 + 1
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
au:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	bc = 2
	r = an
	u = am
	bd = b + 88
	goto aq
}
func Fn5867(m *base.Module) int32 {
	a := m.M
	var F, b, q, j, g, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, r, h, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, s, c, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, t, i, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, u, d, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, v, e, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, w, f, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, x, k, di, dj, dk, dl, dm, dn, do, y int32
	var l, dp, dq, dr, ds, dt, du, z, A, B, o, C, p, D, E, n int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO, dP, dQ, dR, dS int64
	F = m.G0
	b = F - 224
	m.G0 = b
	q = -1
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		n = q
		goto b
	}
	g = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dw
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	dx = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dx
	r = Fn5883(m, b+72, b+80, ak, aj, ai, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	dy = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dz
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	dA = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	s = Fn5883(m, b+64, b+80, aO, aN, aM, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205]))) = s
	if s == 0 {
		goto a
	}
	c = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dC
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	dD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dD
	t = Fn5883(m, b+56, b+80, bj, bi, bh, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	dE = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dF
	bk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	dG = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dG
	u = Fn5883(m, b+48, b+80, bN, bM, bL, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214]))) = u
	if u == 0 {
		goto a
	}
	d = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bP
	dI = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dI
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cb
	dJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = base.I64_rotl(dJ, int64(32))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	dK = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dK
	v = Fn5883(m, b+40, b+80, ch, cg, cf, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	dL = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	dM = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = dM
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	dN = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dN
	w = Fn5883(m, b+32, b+80, cM, cL, cK, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	dO = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dO
	cN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cN
	dP = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = dP
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = da
	db = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = de
	df = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	dg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	dQ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dQ
	x = Fn5883(m, b+24, b+80, dh, dg, df, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dl
	dR = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dR
	dm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[199])))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[233])))
	do = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[234])))
	y = Fn5883(m, b+16, b+80, dm, dn, do, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[235]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dr
	dS = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dS
	ds = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199])))
	dt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[238])))
	du = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[239])))
	z = Fn5883(m, b+8, b+80, ds, dt, du, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[240]))) = z
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		n = 0
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	o = 0
	if B == o {
		E = o
		goto c
	}
	n = o
b:
	m.G0 = b + 224
	return n
c:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = E
	goto b
a:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		n = q
		goto b
	}
	p = -1
	D = C + p
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		n = p
		goto b
	}
	E = p
	goto c
}
func Fn6950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bI, b, am, B, an, K, ao, L, ap, N, aq, O, bJ, bK, P int32
	var ar, Q, as, R, at, C, bL, bM, bN, S, bO, bP, au, av, T, U int32
	var bQ, V, W, j, k, bR, bS, bT, bU, aw, ax, bV, bW, bX, X, bY int32
	var r, ay, az, bZ, b0, b1, aA, g, b2, b3, Y, Z, aB, aC, aD, aE int32
	var s, l, aF, aG, aH, f, aI, aJ, aK, aL, aM, b4, aa, b5, t, aN int32
	var aO, b6, b7, b8, aP, h, b9, ca, ab, ac, aQ, aR, aS, aT, u, aU int32
	var n, aV, aW, c, aX, aY, aZ, a0, cb, cc, a1, a2, a3, v, cd, a4 int32
	var ce, cf, cg, ad, ch, ci, cj, a5, ck, cl, cm, a6, cn, w, ae, a7 int32
	var af, a8, co, a9, ba, bb, x, bc, ag, ah, ai, cp, cq, aj, bd, cr int32
	var ak, cs, ct, cu, be, cv, cw, cx, cy, cz, bf, cA, cB, cC, bg, cD int32
	var bh, cE, cF, cG, cH, cI, bi, cJ, cK, cL, cM, cN, cO, bj, cP, bk int32
	var y, bl, bm, cQ, cR, o, bn, bo, bp, bq, d, e, br, bs, bt, bu int32
	var i, D, bv, bw, E, bx, by, F, bz, bA, z, G, cS, cT, cU, H int32
	var bB, bC, I, bD, bE, J, bF, bG, bH, A int32
	var cV, cW int64
	var cX, cY, p, q float64
	_, _ = bN, cU
	al = 0
	bI = m.G0
	b = bI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	am = m.G1
	cV = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	if l3 == al {
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto u
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 79599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 29060
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, C+106516, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	bH = m.G1
	Fn6255(m, bH+79573, 3373, bH+2714)
	a = m.M
	A = 0
g:
	m.G0 = b + 96
	return A
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 79599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29060
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, G+106516, b+32)
	a = m.M
	goto e
L:
	z = k + 2
	goto d
M:
	z = k + 3
	goto d
N:
	z = l2 + U
	goto d
h:
	ax = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bX = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[243])))
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[244])))
	bY = *(*int32)(unsafe.Add(a, uint32(X)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bX, X, bY)
	a = m.M
	if r == 0 {
		goto O
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		g = r
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
	g = r
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b3 = m.G32
	if b2 == b3 {
		goto P
	}
	s = g
	l = 0
	aF = b + 68
	aG = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aH = 0
	f = Fn6235(m, s, aF, aG, aH)
	a = m.M
	if l == aH {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if f == 0 {
		goto n
	}
	aM = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[243])))
	aa = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[244])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b4, aa, b5)
	a = m.M
	if t == 0 {
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		h = t
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
	h = t
z:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ca = m.G32
	if b9 == ca {
		goto S
	}
	u = h
	aU = b + 68
	n = 0
	aV = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aW = 0
	c = Fn6235(m, u, aU, aV, aW)
	a = m.M
	if n == aW {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if c == 0 {
		goto p
	}
	cb = m.G5
	if f == cb {
		goto U
	}
	cc = m.G5
	if c != cc {
		goto V
	}
U:
	a1 = m.G14
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		d = a1
		e = c
		goto a
	}
	a3 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	d = a3
	e = c
a:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto B
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if e == 0 {
		i = d
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		i = d
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		i = d
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = d
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto r
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		goto r
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		A = i
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		A = i
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		A = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	A = i
	goto g
C:
	au = 3
	av = l2 & au
	if av == au {
		W = l2
		goto W
	}
	T = b + 80 + l2<<2
	U = 0
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if bQ == 0 {
		goto N
	}
	V = U + 1
	if av^V != 3 {
		T = T + 4
		U = V
		goto X
	}
	W = l2 + V
W:
	if uint32(l2) < 3 {
		goto h
	}
	j = b + 80 + W<<2
	k = W
Y:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if bR == 0 {
		z = k
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bS != 0 {
		goto Z
	}
	z = k + 1
	goto d
I:
	S = 0
	bO = m.G1
	bP = Fn6687(m, l3, an, b+64, S, b+80, l2, B, bO+79599, S)
	a = m.M
	if bP < S {
		goto e
	}
	goto C
u:
	if l2 != 3 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	goto h
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = 0
	bJ = m.G1
	bK = Fn6687(m, l3, an, b+64, O, b+80, l2, B, bJ+79599, O)
	a = m.M
	if bK < O {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto C
w:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto v
J:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto w
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bT == 0 {
		goto L
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bU == 0 {
		goto M
	}
	aw = k + 4
	if aw != 3 {
		j = j + 16
		k = aw
		goto Y
	}
	goto h
D:
	bq = m.G1
	Fn6255(m, bq+79573, bo, bq+2714)
	a = m.M
	d = 0
	e = bp
	goto a
p:
	bo = 3377
	bp = 0
	goto D
s:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		d = o
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bn + 1
	d = o
	e = c
	goto a
j:
	cR = m.G14
	o = cR
	goto s
E:
	cQ = m.G26
	if 0 < bm {
		o = cQ
		goto s
	}
	goto j
t:
	if y == 0 {
		goto j
	}
	if w&2 != 0 {
		goto ag
	}
	bl = y
ah:
	bm = bl
	goto E
F:
	bo = 3380
	bp = c
	goto D
c:
	bk = m.Env.PyObject_RichCompare(m, f, c, int32(4))
	a = m.M
	if bk != 0 {
		d = bk
		e = c
		goto a
	}
	goto F
b:
	cP = m.G14
	d = cP
	e = c
	goto a
n:
	bj = m.G1
	Fn6255(m, bj+79573, 3376, bj+2714)
	a = m.M
	i = 0
	goto i
O:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto ai
	}
	bZ = m.G20
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, az, b0)
	a = m.M
	if b1 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aA = Fn6258(m, X)
	a = m.M
	if aA == 0 {
		goto n
	}
	g = aA
	goto x
P:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC + 1
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto G
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	s = Y
	l = Z
	aF = b + 64
	aG = 2
	goto Q
R:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto al
	}
	b6 = m.G20
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aO, b7)
	a = m.M
	if b8 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aP = Fn6258(m, aa)
	a = m.M
	if aP == 0 {
		goto p
	}
	h = aP
	goto z
S:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
am:
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR + 1
an:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto H
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	u = ab
	aU = b + 64
	n = ac
	aV = 2
	goto T
V:
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cd = m.G25
	if v != cd {
		goto ao
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = m.G25
	if a4 != ce {
		goto ap
	}
	cX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cY = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cf = m.G26
	if base.F64_gt(cY, cX) == 0 {
		goto b
	}
	d = cf
	e = c
	goto a
ao:
	cm = m.G27
	if v != cm {
		goto aq
	}
	if f == c {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = m.G27
	if a6 != cn {
		goto ar
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != ae {
		goto as
	}
	x = int32(uint32(w) >> 3)
at:
	if x == 0 {
		goto j
	}
	if x == 1 {
		goto au
	}
	bc = x<<2 + 8
	ag = x
	ah = f + bc
	ai = c + bc
av:
	cp = *(*int32)(unsafe.Add(a, uint32(ah)))
	cq = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = cp - cq
	if uint32(ag) < 2 {
		y = aj
		goto t
	}
	bd = -4
	if aj == 0 {
		ag = ag + -1
		ah = ah + bd
		ai = ai + bd
		goto av
	}
	y = aj
	goto t
ap:
	cg = m.G27
	if a4 != cg {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ad) {
		goto aw
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = m.G26
	if base.F64_gt(p, base.F64_convert_i32_s(ch*(1-ad&3))) == 0 {
		goto b
	}
	d = ci
	e = c
	goto a
aw:
	if uint64(base.I64_reinterpret_f64(p)<<1) < 18437736874454810624 {
		goto ax
	}
	cj = m.G26
	if base.F64_gt(p, float64(0)) == 0 {
		goto b
	}
	d = cj
	e = c
	goto a
ax:
	a5 = ad & 3
	if base.F64_ge(p, float64(0)) == 0 {
		goto ay
	}
	ck = m.G26
	if 1 < uint32(a5) {
		d = ck
		e = c
		goto a
	}
	if base.F64_lt(p, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
ay:
	if a5 == 0 {
		goto b
	}
	cl = m.G26
	if base.F64_gt(p, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	d = cl
	e = c
	goto a
au:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = cN - cO
	goto t
aq:
	cx = m.G33
	if v != cx {
		goto az
	}
	if f == c {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = m.G33
	if cy != cz {
		goto c
	}
	bf = m.Env.PyUnicode_Compare(m, f, c)
	a = m.M
	if bf != -1 {
		goto aA
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA != 0 {
		goto F
	}
aA:
	cB = m.G14
	cC = m.G26
	if 0 < bf {
		goto aB
	}
	bg = cB
aC:
	d = bg
	e = c
	goto a
ar:
	cr = m.G25
	if a6 != cr {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(ak) {
		goto aD
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ct = m.G26
	if base.F64_lt(q, base.F64_convert_i32_s(cs*(1-ak&3))) == 0 {
		goto b
	}
	d = ct
	e = c
	goto a
as:
	a7 = 3
	af = w & a7
	a8 = ae & a7
	if uint32(a8) < uint32(af) {
		goto j
	}
	co = m.G26
	if uint32(af) < uint32(a8) {
		o = co
		goto s
	}
	a9 = 3
	ba = int32(uint32(w) >> (uint(a9) % 32))
	bb = (ba - int32(uint32(ae)>>(uint(a9)%32))) * (1 - af)
	if bb != 0 {
		bm = bb
		goto E
	}
	x = ba
	goto at
aD:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto aE
	}
	cu = m.G26
	if base.F64_lt(q, float64(0)) == 0 {
		goto b
	}
	d = cu
	e = c
	goto a
aE:
	be = ak & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto aF
	}
	if 1 < uint32(be) {
		goto b
	}
	cv = m.G26
	if base.F64_lt(q, float64(1.073741824e+09)) != 0 {
		d = cv
		e = c
		goto a
	}
	goto c
aF:
	cw = m.G26
	if be == 0 {
		d = cw
		e = c
		goto a
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
az:
	cD = m.G42
	if v != cD {
		goto aG
	}
	if f == c {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = m.G42
	if bh != cE {
		goto aH
	}
	cF = Fn6951(m, f, c)
	a = m.M
	d = cF
	e = c
	goto a
aB:
	bg = cC
	goto aC
aG:
	cI = m.G38
	if v != cI {
		goto c
	}
	if f == c {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G38
	if bi != cJ {
		goto aI
	}
	cK = Fn6953(m, f, c)
	a = m.M
	d = cK
	e = c
	goto a
aH:
	cG = m.G38
	if bh != cG {
		goto c
	}
	cH = Fn6952(m, f, c)
	a = m.M
	d = cH
	e = c
	goto a
aI:
	cL = m.G42
	if bi != cL {
		goto c
	}
	cM = Fn6954(m, f, c)
	a = m.M
	d = cM
	e = c
	goto a
ag:
	bl = 0 - y
	goto ah
}
func Fn9072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, ce, b, aH, aI, ag, ah, aJ, ai, aK, aj, aL, ak, cf, cg, aM int32
	var G, aN, H, ch, al, ci, I, aO, am, an, aP, ao, aQ, J, aR, s int32
	var cj, aS, aT, ck, cl, cm, d, f, cn, K, c, aU, co, ap, cp, t int32
	var aV, aW, aX, cq, cr, cs, aY, L, ct, u, aq, aZ, N, cu, ar, j int32
	var cv, a0, as, a1, at, a2, cw, o, p, q, a3, a4, v, a5, a6, a7 int32
	var a8, a9, ba, bb, cx, cy, cz, cA, cB, bc, cC, cD, cE, au, bd, cF int32
	var O, cG, cH, w, be, cI, bf, bg, x, bh, h, bi, cJ, cK, bj, bk int32
	var bl, P, av, bm, cL, bn, aw, ax, Q, k, g, l, e, cM, cN, bo int32
	var cO, ay, bp, az, bq, br, aA, R, aB, bs, cP, cQ, cR, bt, bu, bv int32
	var S, bw, bx, by, bz, cS, cT, r, y, bA, bB, aC, aD, bC, bD, n int32
	var i, T, U, aE, bE, bF, bG, bH, bI, bJ, cU, z, A, B, V, bK int32
	var bL, aF, aG, bM, bN, bO, W, bP, bQ, X, bR, bS, bT, C, D, E int32
	var bU, bV, bW, bX, bY, bZ, Y, b0, b1, Z, b2, b3, aa, b4, b5, b6 int32
	var ab, cV, cW, cX, ac, b7, b8, ad, b9, ca, ae, cb, cc, cd, F int32
	var cY, cZ int64
	_, _, _, _ = cj, cm, cB, cX
	af = 0
	ce = m.G0
	b = ce - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aH = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == af {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto h
	}
	if ag == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 73638
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29060
	cj = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto R
	}
	aS = s + 7696
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	if l2 < 2 {
		goto T
	}
	aT = 3
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, s+106516, b)
	a = m.M
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ad == 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b9 {
		goto i
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ca
	if ca != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ae == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	cd = m.G1
	Fn8862(m, cd+73628, 237, cd+1770)
	a = m.M
	F = 0
d:
	m.G0 = b + 128
	return F
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac == 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b7 {
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8
	if b8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab + 73638
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab + 29060
	cV = m.G16
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, ab+106516, b+48)
	a = m.M
	goto h
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	c = m.Env.PyObject_GetIter(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if c != 0 {
		goto V
	}
	aF = K
	aG = 251
D:
	bM = 0
	bN = aF
	bO = aG
W:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto l
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	bT = m.G1
	Fn8862(m, bT+73628, bO, bT+1770)
	a = m.M
	C = bM
	D = bN
	E = 0
X:
	if c == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if D == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bX
	if bX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	if C == 0 {
		goto o
	}
	bY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bY {
		goto o
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bZ
	if bZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b0 {
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b2 {
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b3
	if b3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == 0 {
		F = E
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		F = E
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b5
	if b5 != 0 {
		F = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	F = E
	goto d
y:
	switch l2 + -2 {
	case 0:
		am = af
		goto E
	case 1:
		goto Y
	default:
		goto Q
	}
z:
	ak = 0
	cf = m.G1
	cg = Fn9023(m, l3, l1+l2<<2, b+80, ak, b+104, l2, ag, cf+73638, ak)
	a = m.M
	if cg < ak {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aM != 0 {
		H = aM
		goto Z
	}
	G = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aN + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = G
Z:
	if 1 < uint32(l2) {
		d = H
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b+104+l2<<2)))
	if ch == 0 {
		b6 = l2
		goto C
	}
	al = l2 + 1
	if al == 2 {
		d = H
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b+104+al<<2)))
	if ci == 0 {
		b6 = al
		goto C
	}
	d = H
	goto a
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	goto z
B:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	goto A
P:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	goto B
E:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aQ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aQ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	if am != 0 {
		d = am
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aR + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	d = J
	goto a
Y:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aO + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	am = I
	goto E
R:
	aS = s + 8377
	goto S
T:
	aT = 2
	goto U
V:
	aU = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[247])))
	ap = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[248])))
	cp = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, co, ap, cp)
	a = m.M
	if t == 0 {
		goto ai
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if aV < 1073741824 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if d == t {
		goto r
	}
F:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bh + 1
	h = d
b:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G11
	if bi == cJ {
		goto ak
	}
	cK = m.G13
	if bi != cK {
		goto al
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		aw = c
		ax = bj
		Q = bj
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
	bl = 0
	aw = c
	ax = bl
	Q = bl
G:
	k = 0
	g = aw
	l = ax
	e = h
am:
	if Q != 0 {
		goto an
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cN = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cM != cN {
		goto ao
	}
	if bo <= l {
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(cO+l<<2)))
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bp < 1073741824 {
		br = bp
		aA = ay
		goto H
	}
	R = ay
I:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	S = R
	bw = l + 1
ap:
	if k == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bz + 1
aq:
	cS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cT = m.G32
	if cS == cT {
		goto ar
	}
	n = f
	i = 0
	T = -2147483646
	U = b + 84
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	aE = Fn8850(m, n, U, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aE
	if i == 0 {
		goto u
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto u
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	if aE != 0 {
		goto as
	}
	z = S
	A = e
	B = 263
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if V == 0 {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	bM = z
	bN = A
	bO = B
	goto W
r:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ar = cu
at:
	j = *(*int32)(unsafe.Add(a, uint32(ar)))
	if j == 0 {
		goto au
	}
	cv = m.G5
	if j != cv {
		goto av
	}
au:
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if a0 != 0 {
		ar = a0
		goto at
	}
	as = 0
	o = as
	p = as
	q = as
aw:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+112))
	if a4 == 0 {
		goto ax
	}
	v = m.T0[a4].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if v != 0 {
		goto ay
	}
	Fn9073(m)
	a = m.M
az:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = Fn8852(m, N, cD)
	a = m.M
	if cE != 0 {
		goto aA
	}
	x = 255
g:
	Fn8853(m, N, p, o, q)
	a = m.M
	z = bc
	A = 0
	B = x
	goto f
K:
	if 1073741823 < aq {
		goto L
	}
	aZ = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if d != u {
		goto F
	}
	goto r
ai:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto M
	}
	cq = m.G20
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aX, cr)
	a = m.M
	if cs != 0 {
		goto aB
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	aF = aY
	aG = 253
	goto D
aj:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	u = t
	aq = aW
	goto K
M:
	L = Fn8860(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	if L != 0 {
		goto aC
	}
	aF = K
	aG = 253
	goto D
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aC:
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	u = L
	aq = ct
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if d != u {
		goto F
	}
	goto r
av:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a1 + 1
aD:
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a2 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a2 + 1
aE:
	cw = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	o = j
	p = at
	q = cw
	goto aw
ax:
	cx = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = m.G1
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, cy+38511, b+32)
	a = m.M
	goto az
ay:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	if p == a5 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto w
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if q == 0 {
		h = v
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		h = v
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		h = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = v
	goto b
aA:
	au = m.G1
	Fn8862(m, au+73628, 255, au+1770)
	a = m.M
	Fn9074(m, N, b+124, b+120, b+116)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	cF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF
	O = 257
	cG = m.G16
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	w = Fn8850(m, cH, b+84, -2147483647)
	a = m.M
	if w == bd {
		x = O
		goto g
	}
	be = 0
	cI = m.G5
	Fn8895(m, w, be, be, cI)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		x = O
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		x = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = O
	goto g
al:
	P = m.Env.PyObject_GetIter(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	av = 0
	bm = 262
	if P == av {
		z = av
		A = h
		B = bm
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cL)+112))
	if bn == 0 {
		z = av
		A = h
		B = bm
		goto f
	}
	aw = P
	ax = -1
	Q = bn
	goto G
e:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bv + 1
aF:
	C = k
	D = e
	E = e
	goto X
an:
	aB = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	if aB != 0 {
		S = aB
		bw = l
		goto ap
	}
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto e
	}
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = Fn8886(m, bs, cQ)
	a = m.M
	if cR != 0 {
		goto aG
	}
	z = k
	A = e
	B = 262
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(aA))) = br + 1
	R = aA
	goto I
ao:
	if bo <= l {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+l<<2+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bq {
		R = az
		goto I
	}
	br = bq
	aA = az
	goto H
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
ar:
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bA + 1
aH:
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bB + 1
aI:
	aC = 3
	aD = b + 80
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		n = y
		i = r
		T = aC
		U = aD
		goto t
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		n = y
		i = r
		T = aC
		U = aD
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = y
	i = r
	T = aC
	U = aD
	goto t
as:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	k = S
	g = cU
	l = bw
	e = aE
	goto am
}
func Fn9144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bM, b, bN, O, P, ah, Q, bO, bP, n, E, bQ, bR, bS, F int32
	var ai, u, aj, G, ak, bT, al, am, j, bU, H, bV, bW, bX, an, ao int32
	var bY, ap, aq, ar, as, at, au, d, R, bZ, b0, g, S, T, av, aw int32
	var ax, U, b1, b2, ay, az, aA, b3, aB, b4, b5, aC, v, b6, b7, b8 int32
	var b9, aD, V, w, ca, cb, cc, cd, aE, aF, x, ce, cf, cg, ch, W int32
	var ci, X, aG, y, cj, ck, cl, cm, c, aH, I, cn, co, aI, aJ, Y int32
	var cp, cq, cr, cs, ct, aK, aL, cu, aM, cv, cw, aN, cx, aO, aP, cy int32
	var aQ, cz, cA, aR, aS, cB, Z, cC, z, aT, aU, cD, cE, cF, aV, h int32
	var cG, cH, aa, ab, aW, aX, aY, aZ, A, a0, q, a1, cI, o, a2, a3 int32
	var a4, a5, cJ, a6, cK, a7, cL, cM, a8, a9, ba, cN, bb, ac, cO, bc int32
	var cP, cQ, k, cR, bd, cS, be, cT, cU, bf, bg, bh, bi, cV, ad, cW int32
	var B, bj, bk, cX, cY, cZ, bl, i, c0, c1, ae, af, bm, bn, bo, bp int32
	var C, r, bq, br, J, bs, bt, bu, bv, bw, bx, by, bz, K, bA, bB int32
	var bC, e, f, bD, s, t, bE, bF, bG, bH, p, l, bI, bJ, L, bK int32
	var bL, D int32
	var c2, N int64
	_, _, _ = bS, bU, bX
	ag = 0
	bM = m.G0
	b = bM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	bN = m.G1
	c2 = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	if l3 == ag {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 57480
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 107136
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, H+106516, b)
	a = m.M
b:
	au = m.G1
	Fn8862(m, au+57470, 896, au+1770)
	a = m.M
	D = 0
d:
	m.G0 = b + 80
	return D
c:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		D = l
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		D = l
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bL
	if bL != 0 {
		D = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	D = l
	goto d
F:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw != 0 {
		goto G
	}
	e = R
	f = 910
a:
	bD = m.G1
	Fn8862(m, bD+57470, f, bD+1770)
	a = m.M
	s = e
	t = 0
l:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if s == 0 {
		p = d
		l = t
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		p = d
		l = t
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		p = d
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	p = d
	l = t
	goto c
e:
	av = m.G1
	Fn8862(m, av+57470, S, av+1770)
	a = m.M
	p = T
	l = 0
	goto c
n:
	R = 0
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[253])))
	g = Fn8844(m, b0, R, R)
	a = m.M
	if g != 0 {
		goto F
	}
	S = 908
	T = d
	goto e
o:
	bY = *(*int32)(unsafe.Add(a, uint32(G)+152))
	ap = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if ap != 0 {
		d = ap
		goto n
	}
	aq = 896
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		S = aq
		T = ar
		goto e
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	S = aq
	T = at
	goto e
H:
	if n == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
f:
	aj = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[251])))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[252])))
	if ak < 1 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bT != 36 {
		goto o
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[252]))) = am
	j = *(*int32)(unsafe.Add(a, uint32(al+984196+am<<2)+2868))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
	N = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(j))) = N
	bU = m.Env.PyObject_Init(m, j, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	d = j
	goto n
i:
	if l2 != 1 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	u = F
	goto f
j:
	Q = 0
	bO = m.G1
	bP = Fn9023(m, l3, l1+l2<<2, b+64, Q, b+60, l2, O, bO+57480, Q)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bP < Q {
		goto H
	}
	if l2 != 0 {
		u = n
		goto f
	}
	if n != 0 {
		u = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 57480
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 107136
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, E+106516, b+32)
	a = m.M
	goto b
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
K:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ay = m.Env.PyObject_VectorcallMethod(m, b2, b+64, int32(-2147483647), U)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if ay == 0 {
		e = U
		f = 911
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ay
	b3 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aB {
		goto L
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = aB + 1
L:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b5
	aC = 0
	v = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[255])))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[256])))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[247])))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[257])))
	aD = Fn8846(m, v+854632, aC, b6, d, b7, b8, b9)
	a = m.M
	if aD == 0 {
		e = aC
		f = 914
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aD
	V = 0
	w = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[258])))
	cb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[256])))
	cc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[247])))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[259])))
	aE = Fn8846(m, w+854648, V, ca, V, cb, cc, cd)
	a = m.M
	if aE == 0 {
		e = V
		f = 937
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE
	aF = 0
	x = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[260])))
	cf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[256])))
	cg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[247])))
	ch = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[261])))
	W = Fn8846(m, x+854664, aF, ce, d, cf, cg, ch)
	a = m.M
	if W == 0 {
		e = aF
		f = 943
		goto a
	}
	ci = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = X
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aG {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aG + 1
M:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = W
	y = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[263])))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[256])))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[247])))
	cm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[264])))
	c = Fn8846(m, y+854680, 0, cj, d, ck, cl, cm)
	a = m.M
	if c == 0 {
		e = 0
		f = 999
		goto a
	}
	aH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[265])))
	cn = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[266])))
	co = m.Env.PyObject_GetOptionalAttr(m, u, cn, b+64)
	a = m.M
	if co != 0 {
		goto N
	}
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aI {
		Y = I
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aI + 1
	Y = I
q:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[267])))
	cs = m.Env.PyDict_SetItem(m, cq, cr, u)
	a = m.M
	if 0 <= cs {
		goto O
	}
	e = c
	f = 1006
	goto a
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aJ != 0 {
		Y = aJ
		goto q
	}
	e = c
	f = 1005
	goto a
O:
	ct = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[268])))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cu)+76))
	if aM == 0 {
		goto P
	}
	cv = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, aL)
	a = m.M
	aN = cv
Q:
	if 0 <= aN {
		goto R
	}
	e = c
	f = 1007
	goto a
P:
	cw = m.Env.PyObject_SetAttr(m, c, aK, aL)
	a = m.M
	aN = cw
	goto Q
R:
	cx = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[269])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cy)+76))
	if aQ == 0 {
		goto S
	}
	cz = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, aP)
	a = m.M
	aR = cz
T:
	if 0 <= aR {
		goto U
	}
	e = c
	f = 1008
	goto a
S:
	cA = m.Env.PyObject_SetAttr(m, c, aO, aP)
	a = m.M
	aR = cA
	goto T
U:
	aS = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[247])))
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[270])))
	cC = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cB, Z, cC)
	a = m.M
	if z == 0 {
		goto V
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		h = z
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aT + 1
	h = z
r:
	cG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cH = m.G32
	if cG == cH {
		goto W
	}
	A = h
	a0 = b + 68
	q = 0
	a1 = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	cI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	o = Fn8850(m, A, a0, a1)
	a = m.M
	if q == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if o != 0 {
		goto Y
	}
	e = c
	f = 1009
	goto a
V:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto t
	}
	cD = m.G20
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aU, cE)
	a = m.M
	if cF != 0 {
		goto Z
	}
	e = c
	f = 1009
	goto a
t:
	aV = Fn8860(m, Z)
	a = m.M
	if aV != 0 {
		h = aV
		goto r
	}
	e = c
	f = 1009
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
W:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aW {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW + 1
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aX {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX + 1
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	A = aa
	a0 = b + 64
	q = ab
	a1 = 2
	goto X
Y:
	cJ = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[271])))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cK)+76))
	if a7 == 0 {
		goto ac
	}
	cL = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, o)
	a = m.M
	a8 = cL
ad:
	if 0 <= a8 {
		goto ae
	}
	bz = 1009
	K = o
af:
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto v
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	bC = m.G1
	Fn8862(m, bC+57470, bz, bC+1770)
	a = m.M
	s = c
	t = 0
	goto l
ac:
	cM = m.Env.PyObject_SetAttr(m, c, a6, o)
	a = m.M
	a8 = cM
	goto ad
ae:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto w
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	cN = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[272])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bc == 0 {
		goto ag
	}
	cP = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, ac, bb)
	a = m.M
	k = cP
ah:
	if k != 0 {
		goto ai
	}
	e = c
	f = 1010
	goto a
ag:
	cQ = m.Env.PyObject_GetAttr(m, ac, bb)
	a = m.M
	k = cQ
	goto ah
ai:
	cR = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[273])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cS)+76))
	if be == 0 {
		goto aj
	}
	cT = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, k)
	a = m.M
	bf = cT
ak:
	if 0 <= bf {
		goto al
	}
	bz = 1010
	K = k
	goto af
aj:
	cU = m.Env.PyObject_SetAttr(m, c, bd, k)
	a = m.M
	bf = cU
	goto ak
al:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto x
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	bi = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[247])))
	ad = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[274])))
	cW = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cV, ad, cW)
	a = m.M
	if B == 0 {
		goto am
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		i = B
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bj + 1
	i = B
y:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = m.G32
	if c0 == c1 {
		goto an
	}
	C = i
	r = 0
	bq = b + 68
	br = -2147483646
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	J = Fn8850(m, C, bq, br)
	a = m.M
	if r == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto z
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	if J != 0 {
		goto ap
	}
	e = c
	f = 1011
	goto a
am:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto A
	}
	cX = m.G20
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, bk, cY)
	a = m.M
	if cZ != 0 {
		goto aq
	}
	e = c
	f = 1011
	goto a
A:
	bl = Fn8860(m, ad)
	a = m.M
	if bl != 0 {
		i = bl
		goto y
	}
	e = c
	f = 1011
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
an:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bm {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bm + 1
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bn {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bn + 1
as:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto B
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	C = ae
	r = af
	bq = b + 64
	br = 3
	goto ao
ap:
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		goto C
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
at:
	s = c
	t = c
	goto l
}
func Fn10143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, b, aJ, ck, J, aK, af, aL, ag, aM, ah, cl, cm, ai, aN, aj int32
	var aO, K, cn, co, cp, ak, cq, cr, aP, al, am, aQ, cs, aR, aS, an int32
	var v, w, ct, cu, cv, cw, aT, g, L, r, aU, cx, cy, s, aV, aW int32
	var cz, cA, e, ao, aX, aY, aZ, a0, ap, c, cB, a1, cC, cD, cE, a2 int32
	var cF, cG, a3, cH, a4, a5, a6, a7, t, a8, cI, cJ, aq, ar, a9, ba int32
	var cK, N, O, B, as, at, f, bb, bc, bd, o, P, cL, d, be, bf int32
	var bg, bh, au, av, cM, Q, C, bi, D, bj, bk, cN, p, bl, bm, bn int32
	var bo, cO, cP, u, bp, aw, bq, br, bs, bt, bu, bv, bw, ax, bx, by int32
	var bz, cQ, cR, q, bA, bB, cS, cT, n, bC, ay, bD, bE, bF, cU, cV int32
	var cW, cX, bG, bH, bI, bJ, bK, cY, az, aA, aB, R, S, cZ, c0, c1 int32
	var c2, c3, bL, bM, bN, bO, bP, bQ, T, bR, c4, c5, bS, U, V, E int32
	var W, X, Y, bT, bU, h, i, j, k, l, bV, bW, x, y, z, F int32
	var bX, bY, aC, bZ, b0, c6, aD, aE, b1, b2, b3, b4, A, aF, aG, b5 int32
	var b6, aH, aI, b7, Z, G, b8, b9, aa, ca, cb, ab, cc, cd, H, ac int32
	var c7, c8, c9, ad, ce, cf, ae, cg, ch, ci, I int32
	var da int64
	_, _, _, _ = cp, cE, c3, c9
	cj = m.G0
	b = cj - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	aJ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	da = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = da
	if l3 == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto r
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto s
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 19409
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 29060
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, K+106516, b+32)
	a = m.M
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ae == 0 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto j
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	ci = m.G1
	Fn10030(m, ci+19385, 201, ci+1036)
	a = m.M
	I = 0
e:
	m.G0 = b + 128
	return I
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ad == 0 {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ce {
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf
	if cf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac + 19409
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac + 29060
	c7 = m.G16
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, ac+106516, b+64)
	a = m.M
	goto c
T:
	H = v + 2
	goto b
U:
	H = v + 3
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
	if L == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 2
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	s = m.Env.PyObject_VectorcallMethod(m, cy, b+96, int32(-2147483647), aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if s != 0 {
		goto V
	}
	aH = g
	aI = 211
v:
	b7 = m.G1
	Fn10030(m, b7+19385, aI, b7+1036)
	a = m.M
	Z = aH
	G = 0
W:
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
k:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ab == 0 {
		I = G
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		I = G
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		I = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	I = G
	goto e
x:
	aP = (2 - l2) & 3
	if aP == 0 {
		an = l2
		goto X
	}
	al = l2
	am = b + 112 + l2<<2
	aQ = aP
Y:
	cs = *(*int32)(unsafe.Add(a, uint32(am)))
	if cs == 0 {
		H = al
		goto b
	}
	aR = al + 1
	aS = aQ + -1
	if aS != 0 {
		al = aR
		am = am + 4
		aQ = aS
		goto Y
	}
	an = aR
X:
	if uint32(l2+1) < 3 {
		goto f
	}
	v = an
	w = b + 112 + an<<2
Z:
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if ct == 0 {
		H = v
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cu != 0 {
		goto aa
	}
	H = v + 1
	goto b
Q:
	ak = 0
	cq = m.G1
	cr = Fn10131(m, l3, aK, b+96, ak, b+112, l2, J, cq+19409, ak)
	a = m.M
	if cr < ak {
		goto c
	}
	goto x
r:
	if l2 != 2 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aN + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	goto f
s:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = 0
	cl = m.G1
	cm = Fn10131(m, l3, aK, b+96, ah, b+112, l2, J, cl+19409, ah)
	a = m.M
	if cm < ah {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto x
R:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	goto s
aa:
	cv = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cv == 0 {
		goto T
	}
	cw = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cw == 0 {
		goto U
	}
	aT = v + 4
	if aT != 2 {
		v = aT
		w = w + 16
		goto Z
	}
	goto f
V:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[278])))
	e = m.Env.PyNumber_Add(m, s, cA)
	a = m.M
	if e != 0 {
		goto af
	}
	ao = 0
	U = ao
	V = ao
	E = s
	W = ao
	X = g
	Y = 211
y:
	bT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bT {
		goto z
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bU
	if bU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if W == 0 {
		x = U
		y = V
		z = X
		F = Y
		goto g
	}
	h = U
	i = V
	j = W
	k = X
	l = Y
a:
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bV {
		x = h
		y = i
		z = k
		F = l
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		x = h
		y = i
		z = k
		F = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = h
	y = i
	z = k
	F = l
g:
	bX = m.G1
	Fn10030(m, bX+19385, F, bX+1036)
	a = m.M
	if y == 0 {
		goto ag
	}
	aC = y
	bZ = x
	b0 = z
ah:
	c6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = c6
	aE = aC
	b1 = 0
	b2 = bZ
	b3 = b0
ai:
	if 1073741823 < aD {
		goto A
	}
	b4 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	A = b2
	aF = b1
	aG = b3
B:
	if A == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	Z = aG
	G = aF
	goto W
m:
	bY = m.G1
	Fn10030(m, bY+19385, 215, bY+1036)
	a = m.M
	aC = c
	bZ = 0
	b0 = e
	goto ah
af:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	ap = m.Env.PyObject_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	if ap == -1 {
		aH = e
		aI = 212
		goto v
	}
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c == 0 {
		aH = e
		aI = 213
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cB = m.G5
	if r == cB {
		a1 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = a1 + 14704
		cC = m.G4
		cD = *(*int32)(unsafe.Add(a, uint32(cC)))
		cE = m.Env.PyErr_Format(m, cD, a1+106776, b)
		a = m.M
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cF = m.G9
	cG = m.G1
	if a2 == cF {
		goto aj
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[279])))
	cH = m.G10
	if a2 != cH {
		goto ak
	}
aj:
	a4 = m.Env.PyDict_Size(m, r)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		B = r
		as = a4
		at = 1
		goto E
	}
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5 + a6
	B = r
	as = a4
	at = a6
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	if B == 0 {
		goto m
	}
	f = B
	bb = as
	bc = at
al:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	o = bd
	P = 1
n:
	cL = Fn10013(m, f, bb, b+120, b+124, 0, bc)
	a = m.M
	switch cL + 1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if o == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	bh = 216
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if av == bg {
		R = au
		S = bh
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if cM == 0 {
		R = au
		S = bh
		goto h
	}
	Q = 216
	C = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if C == 0 {
		h = d
		i = c
		j = f
		k = e
		l = Q
		goto a
	}
	bi = m.G5
	D = m.Env.PySlice_New(m, bi, C, bi)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	if D == 0 {
		h = d
		i = c
		j = f
		k = e
		l = Q
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(av)+4))
	p = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if p == 0 {
		h = d
		i = c
		j = f
		k = e
		l = Q
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bn + 1
ao:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	u = m.Env.PyObject_VectorcallMethod(m, cP, b+96, int32(-2147483647), bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto p
	}
	aw = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		br = aw
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto p
	}
	br = bq
ap:
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if u == 0 {
		h = d
		i = c
		j = f
		k = e
		l = Q
		goto a
	}
	bt = Fn10144(m, u, e)
	a = m.M
	if 0 <= bt {
		goto aq
	}
	U = d
	V = c
	E = u
	W = f
	X = e
	Y = 216
	goto y
H:
	f = t
	bb = 0
	bc = a7
	goto al
ak:
	if a3 == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	a7 = 0
	t = m.Env.PyObject_VectorcallMethod(m, a3, b+96, int32(-2147483647), a7)
	a = m.M
	if t != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto m
i:
	B = N
	as = O
	at = 0
	goto E
ar:
	cK = m.Env.PyObject_GetIter(m, r)
	a = m.M
	N = cK
	O = 0
	goto i
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cI = m.G13
	if a8 == cI {
		goto H
	}
	cJ = m.G11
	if a8 == cJ {
		goto H
	}
	aq = m.Env.PyObject_GetIter(m, t)
	a = m.M
	ar = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		N = aq
		O = ar
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		N = aq
		O = ar
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	N = aq
	O = ar
	goto i
at:
	bS = 221
	if f != 0 {
		h = d
		i = c
		j = f
		k = e
		l = bS
		goto a
	}
	x = d
	y = c
	z = e
	F = bS
	goto g
I:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bQ <= T {
		goto J
	}
	if T <= bQ>>1 {
		goto J
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
au:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c4+T<<2))) = d
	o = d
	P = 0
	goto n
K:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	bP = 1
	if (P|base.B2i32(bL == bO))&bP != 0 {
		o = d
		P = bP
		goto n
	}
	goto I
h:
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cZ
	c0 = m.G1
	c1 = m.G16
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, c0+71579, b+16)
	a = m.M
	h = d
	i = c
	j = f
	k = e
	l = S
	goto a
M:
	if aA == 0 {
		h = az
		i = c
		j = f
		k = e
		l = aB
		goto a
	}
	U = az
	V = c
	E = aA
	W = f
	X = e
	Y = aB
	goto y
am:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	az = o
	aA = cY
	aB = 215
	goto M
an:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bJ <= 1073741823 {
		goto av
	}
	A = o
	aF = c
	aG = e
	goto B
aq:
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		goto O
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bt != 0 {
		goto I
	}
	bw = 218
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	if bx == 0 {
		R = ax
		S = bw
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if by == 0 {
		R = ax
		S = bw
		goto h
	}
	bz = 218
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[280])))
	q = m.T0[by].(func(*base.Module, int32, int32) int32)(m, d, cR)
	a = m.M
	if q == 0 {
		h = d
		i = c
		j = f
		k = e
		l = bz
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bA + 1
aw:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	n = m.Env.PyObject_VectorcallMethod(m, cT, b+96, int32(-2147483647), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto q
	}
	ay = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		bE = ay
		goto ax
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD
ax:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bF
	if bF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if n == 0 {
		h = d
		i = c
		j = f
		k = e
		l = bz
		goto a
	}
	cU = m.G26
	if n == cU {
		goto P
	}
	cV = m.G14
	if n == cV {
		goto P
	}
	cW = m.G5
	if n != cW {
		goto ay
	}
P:
	cX = m.G26
	bL = base.B2i32(n == cX)
	goto K
ay:
	bG = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bG {
		bL = bG
		goto K
	}
	az = d
	aA = n
	aB = 218
	goto M
av:
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	aD = bK
	aE = c
	b1 = c
	b2 = o
	b3 = e
	goto ai
J:
	c5 = m.Env.PyList_Append(m, c, d)
	a = m.M
	if c5 != -1 {
		o = d
		P = 0
		goto n
	}
	goto at
ag:
	A = x
	aF = 0
	aG = z
	goto B
}
func Fn10675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b3, b, aq, ar, c, b4, V, W, as, at, au, b5, b6, g, av int32
	var aw, ax, ay, az, aA, aB, aC, H, aD, d, I, X, aE, aF, b7, Y int32
	var w, Z, e, f, aG, aH, aI, aJ, b8, b9, x, aK, aL, aa, aM, aN int32
	var aO, ca, ab, cb, y, aP, cc, aQ, aR, cd, ce, cf, aS, J, aT, cg int32
	var ac, z, aU, ch, ci, A, cj, ad, j, ck, aV, ae, aW, af, aX, cl int32
	var k, l, n, aY, cm, ag, cn, B, aZ, a0, co, cp, cq, a1, ah, a2 int32
	var h, cr, a3, cs, a4, ct, cu, i, cv, cw, cx, a5, cy, cz, o, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, K, C, cA int32
	var cB, cC, cD, ai, aj, cE, p, cF, bk, cG, bl, cH, cI, q, bm, bn int32
	var bo, bp, bq, cJ, cK, cL, r, br, cM, cN, D, bs, bt, bu, bv, bw int32
	var E, bx, cO, cP, ak, al, am, by, bz, bA, bB, bC, an, ao, ap, s int32
	var t, L, N, bD, bE, O, bF, bG, P, bH, bI, Q, bJ, bK, bL, bM int32
	var bN, bO, bP, F, u, v, bQ, bR, bS, bT, R, bU, bV, bW, bX, bY int32
	var bZ, S, cQ, cR, cS, T, cT, cU, cV, b0, b1, b2, G int32
	var cW int64
	_, _ = cS, cV
	U = 0
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	aq = 1
	if aq < l2 {
		goto Q
	}
	ar = aq
R:
	c = m.Env.PyTuple_FromArray(m, l1+4, ar+-1)
	a = m.M
	if c == 0 {
		G = U
		goto c
	}
	b4 = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	if l3 == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto a
	}
	if V == 0 {
		goto v
	}
	if l2 == 0 {
		goto S
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
S:
	at = 1
	if l2 < at {
		goto U
	}
	au = at
V:
	b5 = m.G1
	b6 = Fn10676(m, l3, l1+l2<<2, b+56, b+52, au, V, b5+40662)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b6 < 0 {
		goto W
	}
	if 0 < l2 {
		d = g
		goto d
	}
	av = (1 - l2) & 7
	if av == 0 {
		aA = l2
		goto X
	}
	aw = l2
	ax = av
Y:
	if g == 0 {
		goto w
	}
	ay = aw + 1
	az = ax + -1
	if az != 0 {
		aw = ay
		ax = az
		goto Y
	}
	aA = ay
X:
	if uint32(l2+6) < 7 {
		d = g
		goto d
	}
	aB = aA + -1
Z:
	if g == 0 {
		goto w
	}
	aC = aB + 8
	if aC != 0 {
		aB = aC
		goto Z
	}
	d = g
d:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		aF = X
		goto aa
	}
	aE = X + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	aF = aE
aa:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b7 < 1 {
		ak = aF
		al = 0
		am = I
		goto x
	}
	Y = 0
	w = Y
	Z = Y
	e = Y
ab:
	f = *(*int32)(unsafe.Add(a, uint32(c+16+Z<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
ac:
	if w == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	x = m.Env.PyObject_VectorcallMethod(m, b9, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	if x != 0 {
		goto ae
	}
	s = 0
	t = aa
	L = e
	N = 27
f:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	if bK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	if t == 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	if s == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	bP = m.G1
	Fn10620(m, bP+40648, N, bP+3015)
	a = m.M
	F = 0
	u = f
	v = L
A:
	if u == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	if v == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto n
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bV
	if bV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		G = F
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		G = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = F
c:
	m.G0 = b + 80
	return G
Q:
	ar = l2
	goto R
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto B
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	b2 = m.G1
	Fn10620(m, b2+40648, 25, b2+3015)
	a = m.M
	G = U
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 40662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 107136
	cT = m.G16
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, T+106516, b+32)
	a = m.M
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 40662
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 107136
	cQ = m.G16
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, S+106516, b)
	a = m.M
	goto a
W:
	if g == 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
v:
	if l2 < 1 {
		goto af
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	d = H
	goto d
U:
	au = l2
	goto V
o:
	Fn10625(m, A, l, k, n)
	a = m.M
	s = an
	t = ao
	L = e
	N = ap
	goto f
C:
	an = C
	ao = 0
	ap = bC
	goto o
x:
	if 1073741823 < ak {
		goto D
	}
	by = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		F = bz
		u = al
		v = am
		goto A
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	F = bB
	u = al
	v = am
	goto A
ah:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = cP
	al = f
	am = E
	goto x
ae:
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto E
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	aO = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[284])))
	ab = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[285])))
	cb = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ca, ab, cb)
	a = m.M
	if y == 0 {
		goto ai
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if aP < 1073741824 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cc = m.G5
	if y != cc {
		goto p
	}
	E = e
q:
	bx = Z + 1
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx < cO {
		w = f
		Z = bx
		e = E
		goto ab
	}
	goto ah
p:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ad = cj
ak:
	j = *(*int32)(unsafe.Add(a, uint32(ad)))
	if j == 0 {
		goto al
	}
	ck = m.G5
	if j != ck {
		goto am
	}
al:
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if aV != 0 {
		ad = aV
		goto ak
	}
	ae = 0
	k = ae
	l = ae
	n = ae
an:
	aY = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[284])))
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[285])))
	cn = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ag, cn)
	a = m.M
	if B == 0 {
		goto ao
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	h = B
aq:
	cr = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[286])))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a4 == 0 {
		goto ar
	}
	ct = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, f, a3)
	a = m.M
	i = ct
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if i != 0 {
		goto at
	}
	K = h
r:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	Fn10609(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	cA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10609(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	cB = m.G4
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = Fn10619(m, A, cC)
	a = m.M
	if cD != 0 {
		goto au
	}
	bC = 30
	goto C
F:
	if 1073741823 < ac {
		goto G
	}
	aU = ac + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ch = m.G5
	if z != ch {
		goto p
	}
	E = e
	goto q
ai:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto H
	}
	cd = m.G20
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aR, ce)
	a = m.M
	if cf != 0 {
		goto av
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	aT = aS
aw:
	s = 0
	t = aT
	L = e
	N = 28
	goto f
aj:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	ac = aQ
	z = y
	goto F
ax:
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	ac = cg
	z = J
	goto F
H:
	J = Fn10637(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	if J != 0 {
		goto ax
	}
	aT = aa
	goto aw
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ci = m.G5
	if z == ci {
		E = e
		goto q
	}
	goto p
am:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aW + 1
ay:
	af = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aX + 1
az:
	cl = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	k = j
	l = af
	n = cl
	goto an
b:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = br + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	D = m.Env.PyObject_VectorcallMethod(m, cN, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	if D != 0 {
		goto aB
	}
	s = 0
	t = bu
	L = r
	N = 33
	goto f
ao:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto J
	}
	co = m.G20
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, a0, cp)
	a = m.M
	if cq != 0 {
		goto aC
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	K = a1
	goto r
J:
	ah = Fn10637(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	a2 = 0
	if ah == a2 {
		K = a2
		goto r
	}
	h = ah
	goto aq
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ar:
	cu = m.Env.PyObject_GetAttr(m, f, a3)
	a = m.M
	i = cu
	goto as
at:
	cv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+87)))
	if cw&16 == 0 {
		goto K
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a5 == 0 {
		goto K
	}
	cy = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, h, i)
	a = m.M
	o = cy
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	if o != 0 {
		goto aE
	}
	K = h
	goto r
K:
	cz = m.Env.PyObject_GetAttr(m, h, i)
	a = m.M
	o = cz
	goto aD
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto M
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	if e == ba {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	if l == bd {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto u
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if n == 0 {
		r = o
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		r = o
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		r = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	r = o
	goto b
au:
	ai = m.G1
	Fn10620(m, ai+40648, 30, ai+3015)
	a = m.M
	Fn10621(m, A, b+68, b+72, b+76)
	a = m.M
	aj = 32
	cE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[287])))
	p = Fn10622(m, cE)
	a = m.M
	if p == 0 {
		bC = aj
		goto C
	}
	cF = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[286])))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bl == 0 {
		goto aF
	}
	cH = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, f, bk)
	a = m.M
	q = cH
aG:
	if q == 0 {
		an = C
		ao = p
		ap = aj
		goto o
	}
	bm = Fn10677(m, p, q)
	a = m.M
	if bm != 0 {
		goto aH
	}
	an = q
	ao = p
	ap = aj
	goto o
aF:
	cI = m.Env.PyObject_GetAttr(m, f, bk)
	a = m.M
	q = cI
	goto aG
aH:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto O
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	Fn10609(m, e)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10609(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10609(m, cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10609(m, cL)
	a = m.M
	Fn10625(m, A, l, k, n)
	a = m.M
	r = bm
	goto b
aB:
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	E = r
	goto q
}
func Fn11066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b1, b, ao, E, ap, U, aq, V, ar, W, as, X, b2, b3, Y int32
	var at, Z, au, aa, av, F, b4, b5, b6, ab, b7, b8, aw, ax, ac, ad int32
	var b9, ae, af, n, o, ca, cb, cc, cd, ay, az, G, ce, cf, aA, cg int32
	var aB, aC, s, ch, ci, aD, aE, aF, aG, aH, d, aI, cj, ag, ck, t int32
	var aJ, aK, cl, cm, cn, aL, h, co, cp, ah, ai, aM, aN, aO, aP, p int32
	var u, aQ, aR, aS, aT, aU, aV, aW, aX, aY, cq, aj, cr, v, aZ, a0 int32
	var cs, ct, cu, a1, i, cv, a2, cw, a3, cx, cy, c, a4, a5, a6, a7 int32
	var cz, ak, cA, w, a8, a9, cB, cC, cD, ba, q, bb, bc, H, al, cE int32
	var cF, cG, bd, be, cH, cI, g, bf, bg, bh, I, bi, cJ, bj, bk, k int32
	var cK, cL, bl, bm, bn, bo, j, bp, bq, cM, x, cN, cO, cP, cQ, cR int32
	var y, br, bs, bt, bu, cS, cT, bv, bw, bx, by, bz, bA, bB, z, J int32
	var bC, bD, bE, r, A, bF, bG, l, bH, am, bI, bJ, bK, e, f, bL int32
	var K, B, bM, bN, L, bO, bP, N, bQ, bR, O, bS, bT, C, P, cU int32
	var cV, cW, Q, bU, bV, R, bW, bX, S, bY, bZ, b0, D int32
	var cX, cY, T int64
	_, _, _, _ = b6, ch, cK, cW
	an = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cY
	if l3 == an {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto c
	}
	if E == 0 {
		goto o
	}
	ap = l1 + l2<<2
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
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 22670
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 29060
	b4 = m.G16
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, F+106516, b)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ
	if bZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	b0 = m.G1
	Fn10742(m, b0+22632, 999, b0+3421)
	a = m.M
	D = 0
e:
	m.G0 = b + 96
	return D
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bV
	if bV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 22670
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 29060
	cU = m.G16
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, P+106516, b+32)
	a = m.M
	goto c
P:
	C = o + 2
	goto b
Q:
	C = o + 3
	goto b
R:
	C = l2 + ad
	goto b
f:
	az = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[290])))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[291])))
	if aA < 1 {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if cg != 12 {
		goto r
	}
	aB = m.G1
	aC = aA + -1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[291]))) = aC
	s = *(*int32)(unsafe.Add(a, uint32(aB+1017588+aC<<2)+4012))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	ch = m.Env.PyObject_Init(m, s, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	d = s
S:
	aI = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[292])))
	ag = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[293])))
	ck = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ag, ck)
	a = m.M
	if t == 0 {
		goto T
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		h = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ + 1
	h = t
s:
	co = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cp = m.G32
	if co == cp {
		goto U
	}
	p = 0
	u = h
	aQ = b + 68
	aR = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aS = 0
	aT = Fn10734(m, u, aQ, aR, aS)
	a = m.M
	if p == aS {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aW {
		goto t
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aX
	if aX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if aT != 0 {
		goto W
	}
	e = d
	f = 1002
a:
	bL = m.G1
	Fn10742(m, bL+22632, f, bL+3421)
	a = m.M
	K = e
	B = 0
X:
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		D = B
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		D = B
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bT
	if bT != 0 {
		D = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = B
	goto e
v:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		af = l2
		goto Y
	}
	ac = b + 80 + l2<<2
	ad = 0
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b9 == 0 {
		goto R
	}
	ae = ad + 1
	if ax^ae != 3 {
		ac = ac + 4
		ad = ae
		goto Z
	}
	af = l2 + ae
Y:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 80 + af<<2
	o = af
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if ca == 0 {
		C = o
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if cb != 0 {
		goto ab
	}
	C = o + 1
	goto b
M:
	ab = 0
	b7 = m.G1
	b8 = Fn10931(m, l3, ap, b+64, ab, b+80, l2, E, b7+22670, ab)
	a = m.M
	if b8 < ab {
		goto c
	}
	goto v
o:
	if l2 != 3 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	goto f
p:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	X = 0
	b2 = m.G1
	b3 = Fn10931(m, l3, ap, b+64, X, b+80, l2, E, b2+22670, X)
	a = m.M
	if b3 < X {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto v
q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto p
N:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto q
ab:
	cc = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if cc == 0 {
		goto P
	}
	cd = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if cd == 0 {
		goto Q
	}
	ay = o + 4
	if ay != 3 {
		n = n + 16
		o = ay
		goto aa
	}
	goto f
r:
	ci = *(*int32)(unsafe.Add(a, uint32(G)+152))
	aD = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if aD != 0 {
		d = aD
		goto S
	}
	aE = 999
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		e = aF
		f = aE
		goto a
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	e = aH
	f = aE
	goto a
T:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto w
	}
	cl = m.G20
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aK, cm)
	a = m.M
	if cn != 0 {
		goto ai
	}
	e = d
	f = 1002
	goto a
w:
	aL = Fn10749(m, ag)
	a = m.M
	if aL != 0 {
		h = aL
		goto s
	}
	e = d
	f = 1002
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
U:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aM + 1
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	p = ai
	u = ah
	aQ = b + 64
	aR = 2
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	aY = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[292])))
	aj = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[294])))
	cr = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cq, aj, cr)
	a = m.M
	if v == 0 {
		goto al
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		i = v
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
	i = v
y:
	cv = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[295])))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if a3 == 0 {
		goto am
	}
	cx = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, i, a2)
	a = m.M
	c = cx
an:
	if c != 0 {
		goto ao
	}
	r = i
	A = 1003
l:
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto z
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if c == 0 {
		e = d
		f = A
		goto a
	}
	l = A
m:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		e = d
		f = l
		goto a
	}
	am = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		bJ = am
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		e = d
		f = l
		goto a
	}
	bJ = bI
ap:
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		e = d
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = d
	f = l
	goto a
al:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto A
	}
	cs = m.G20
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, a0, ct)
	a = m.M
	if cu != 0 {
		goto aq
	}
	e = d
	f = 1003
	goto a
A:
	a1 = Fn10749(m, aj)
	a = m.M
	if a1 != 0 {
		i = a1
		goto y
	}
	e = d
	f = 1003
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
am:
	cy = m.Env.PyObject_GetAttr(m, i, a2)
	a = m.M
	c = cy
	goto an
ao:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
ar:
	a7 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[292])))
	ak = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[296])))
	cA = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ak, cA)
	a = m.M
	if w == 0 {
		goto as
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		q = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a8 + 1
	q = w
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bb = b + 68
	bc = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[297])))
	al = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[298])))
	if al != cE {
		goto at
	}
	bd = 24
au:
	be = *(*int32)(unsafe.Add(a, uint32(H+bd)))
	if be == 0 {
		goto D
	}
	cH = m.T0[be].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, bb, -2147483646, 0)
	a = m.M
	g = cH
av:
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	if g != 0 {
		goto aw
	}
	l = 1004
	goto m
as:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto F
	}
	cB = m.G20
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, a9, cC)
	a = m.M
	if cD != 0 {
		goto ax
	}
	l = 1004
	goto m
F:
	ba = Fn10749(m, ak)
	a = m.M
	if ba != 0 {
		q = ba
		goto C
	}
	l = 1004
	goto m
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
D:
	cI = m.Env.PyObject_VectorcallDict(m, H, bb, int32(-2147483646), int32(0))
	a = m.M
	g = cI
	goto av
at:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(al)+85)))
	if cF&8 == 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(al)+28))
	bd = cG
	goto au
aw:
	bh = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[299])))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[300])))
	if bi < 1 {
		goto G
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if cJ != 32 {
		goto G
	}
	bj = m.G1
	bk = bi + -1
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[300]))) = bk
	k = *(*int32)(unsafe.Add(a, uint32(bj+1017588+bk<<2)+4048))
	T = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(k))) = T
	cK = m.Env.PyObject_Init(m, k, I)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	j = k
ay:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
az:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bq + 1
aA:
	cM = m.G2
	x = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[301])))
	cO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[302])))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[303])))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[304])))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[305])))
	y = Fn10942(m, cN, cM+6104, cO, j, cP, cQ, cR)
	a = m.M
	if y == 0 {
		z = j
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bv = m.Env.PyObject_VectorcallMethod(m, cT, b+64, int32(-2147483646), int32(0))
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if bv != 0 {
		K = d
		B = bv
		goto X
	}
	e = d
	f = 1003
	goto a
n:
	J = 1004
	bC = m.G1
	Fn10742(m, bC+34334, J, bC+3421)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bD {
		r = g
		A = J
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	if bE != 0 {
		r = g
		A = J
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = g
	A = J
	goto l
G:
	cL = *(*int32)(unsafe.Add(a, uint32(I)+152))
	bl = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, I, 0)
	a = m.M
	if bl != 0 {
		j = bl
		goto ay
	}
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		z = bm
		goto n
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	z = bo
	goto n
}
func Fn12134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, b, aD, cl, N, aE, ab, aF, ac, aG, cm, cn, ad, aH, ae, aI int32
	var O, co, cp, cq, cr, cs, aJ, af, ag, aK, ct, aL, aM, ah, w, x int32
	var cu, cv, cw, cx, aN, cy, aO, d, c, cz, aP, cA, cB, h, ai, aQ int32
	var aR, cC, aS, cD, aT, cE, cF, o, P, aU, aV, aW, aX, aY, aZ, a0 int32
	var cG, aj, C, Q, cH, cI, cJ, a1, g, cK, R, cL, cM, cN, a2, i int32
	var a3, cO, cP, a4, D, cQ, cR, a5, a6, a7, a8, a9, E, ba, bb, bc int32
	var bd, be, cS, cT, F, bf, bg, y, bh, bi, cU, bj, cV, bk, cW, cX int32
	var j, ak, al, cY, bl, cZ, bm, c0, c1, p, bn, bo, bp, bq, br, bs int32
	var c2, am, bt, c3, c4, c5, bu, c6, bv, c7, c8, k, an, ao, c9, bw int32
	var da, bx, db, dc, q, by, bz, bA, bB, bC, bD, dd, ap, bE, de, df int32
	var dg, bF, dh, bG, di, dj, l, aq, ar, dk, bH, dl, bI, dm, dn, r int32
	var bJ, bK, bL, bM, bN, bO, do, as, bP, dp, dq, dr, bQ, ds, bR, dt int32
	var du, n, at, au, dv, bS, dw, bT, dx, dy, s, bU, bV, bW, bX, bY int32
	var bZ, dz, av, b0, dA, dB, dC, aw, b1, dD, dE, b2, b3, b4, b5, b6 int32
	var G, H, I, J, b7, t, u, z, A, B, b8, S, T, U, V, W int32
	var ax, ay, az, aA, aB, aC, b9, ca, e, f, cb, cc, v, X, cd, ce int32
	var K, Y, dF, dG, dH, Z, cf, cg, aa, ch, ci, cj, L int32
	var dI int64
	_, _ = cq, dH
	ck = m.G0
	b = ck - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aD = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	dI = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dI
	if l3 == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto m
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto n
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 22293
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 29060
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, O+106516, b)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		goto j
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	cj = m.G1
	Fn11799(m, cj+22270, 863, cj+1278)
	a = m.M
	L = 0
g:
	m.G0 = b + 96
	return L
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		goto f
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 22293
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 29060
	dF = m.G16
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, Y+106516, b+32)
	a = m.M
	goto e
J:
	K = w + 2
	goto c
K:
	K = w + 3
	goto c
h:
	cy = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[309])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aP == 0 {
		goto L
	}
	cA = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	h = cA
M:
	ai = 896
	aQ = 0
	if h != 0 {
		goto N
	}
	aR = 0
	z = aR
	A = ai
	B = aR
d:
	b8 = 0
	S = b8
	T = b8
	U = z
	V = A
	W = B
k:
	ax = S
	ay = 0
	az = T
	aA = U
	aB = V
	aC = W
o:
	Fn11758(m, ay)
	a = m.M
	Fn11758(m, az)
	a = m.M
	Fn11758(m, ax)
	a = m.M
	Fn11758(m, aC)
	a = m.M
	Fn11758(m, aA)
	a = m.M
	b9 = m.G1
	Fn11799(m, b9+22270, aB, b9+1278)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ca == 0 {
		v = aQ
		goto l
	}
	e = ca
	f = aQ
a:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		v = f
		goto l
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		v = f
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	v = f
l:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		L = v
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cd {
		L = v
		goto g
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ce
	if ce != 0 {
		L = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	L = v
	goto g
p:
	aJ = (2 - l2) & 3
	if aJ == 0 {
		ah = l2
		goto O
	}
	af = l2
	ag = b + 64 + l2<<2
	aK = aJ
P:
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ct == 0 {
		K = af
		goto c
	}
	aL = af + 1
	aM = aK + -1
	if aM != 0 {
		af = aL
		ag = ag + 4
		aK = aM
		goto P
	}
	ah = aL
O:
	if uint32(l2+1) < 3 {
		goto h
	}
	w = ah
	x = b + 64 + ah<<2
Q:
	cu = *(*int32)(unsafe.Add(a, uint32(x)))
	if cu == 0 {
		K = w
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cv != 0 {
		goto R
	}
	K = w + 1
	goto c
G:
	cr = m.G1
	cs = Fn11985(m, l3, aE, b+80, b+64, l2, N, cr+22293)
	a = m.M
	if cs < 0 {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto I
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aI {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	goto h
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aG + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	cm = m.G1
	cn = Fn11985(m, l3, aE, b+80, b+64, l2, N, cm+22293)
	a = m.M
	if cn < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
H:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aF + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	goto n
R:
	cw = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cw == 0 {
		goto J
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cx == 0 {
		goto K
	}
	aN = w + 4
	if aN != 2 {
		w = aN
		x = x + 16
		goto Q
	}
	goto h
L:
	cB = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	h = cB
	goto M
N:
	cC = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[309])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aT == 0 {
		goto W
	}
	cE = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	o = cE
X:
	if o != 0 {
		goto Y
	}
	P = 0
	ax = P
	ay = h
	az = P
	aA = P
	aB = ai
	aC = P
	goto o
W:
	cF = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	o = cF
	goto X
Y:
	aU = 0
	aV = Fn12006(m, h, o)
	a = m.M
	if !(aU <= aV) {
		aW = 0
		ax = aW
		ay = h
		az = o
		aA = aU
		aB = ai
		aC = aW
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if aV == 0 {
		goto Z
	}
	cG = m.G1
	aj = 898
	C = 0
	Q = m.Env.PyObject_Str(m, c)
	a = m.M
	if Q == C {
		t = C
		u = aj
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[310])))
	cI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cJ = m.G33
	if cI == cJ {
		g = Q
		goto aa
	}
	a1 = Fn11986(m, Q, cH)
	a = m.M
	if a1 == 0 {
		t = C
		u = aj
		goto b
	}
	g = a1
aa:
	cK = m.G1
	R = m.Env.PyObject_Str(m, d)
	a = m.M
	if R == 0 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[310])))
	cM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cN = m.G33
	if cM == cN {
		i = R
		goto ab
	}
	a2 = Fn11986(m, R, cL)
	a = m.M
	if a2 == 0 {
		goto s
	}
	i = a2
ab:
	a3 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	D = 897
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a6 = 25
	a7 = 31
	a8 = 2
	a9 = 7
	E = Fn12029(m, b+80, 4, cQ+cR+30, a5<<(uint(a6)%32)>>(uint(a7)%32)+int32(uint32(a5)>>(uint(a8)%32))&a9|(a4<<(uint(a6)%32)>>(uint(a7)%32)+int32(uint32(a4)>>(uint(a8)%32))&a9))
	a = m.M
	if E != 0 {
		goto ac
	}
	S = g
	T = 0
	U = C
	V = D
	W = i
	goto k
b:
	z = t
	A = u
	B = 0
	goto d
s:
	b7 = 0
	S = g
	T = b7
	U = C
	V = aj
	W = b7
	goto k
Z:
	cU = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[313])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if bk == 0 {
		goto ad
	}
	cW = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	j = cW
ae:
	ak = 900
	al = 0
	if j == al {
		t = al
		u = ak
		goto b
	}
	cY = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[313])))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bm == 0 {
		goto af
	}
	c0 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, d, bl)
	a = m.M
	p = c0
ag:
	if p == 0 {
		b4 = j
		b5 = al
		b6 = ak
		goto t
	}
	bn = 0
	bo = Fn12017(m, j, p)
	a = m.M
	if bn <= bo {
		goto ah
	}
	G = j
	H = p
	I = ak
	J = bn
i:
	S = 0
	T = G
	U = H
	V = I
	W = J
	goto k
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	F = Fn11792(m, cT, b+76, -2147483647)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if F == 0 {
		t = be
		u = D
		goto b
	}
	y = 0
	Fn11833(m, F, y, y, y)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		t = y
		u = D
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		t = y
		u = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	z = y
	A = D
	B = 0
	goto d
ad:
	cX = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	j = cX
	goto ae
af:
	c1 = m.Env.PyObject_GetAttr(m, d, bl)
	a = m.M
	p = c1
	goto ag
t:
	G = b4
	H = b5
	I = b6
	J = 0
	goto i
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto x
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if bo == 0 {
		goto ai
	}
	c2 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[314])))
	bt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bt {
		e = c
		f = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bt + 1
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[314])))
	e = c
	f = c4
	goto a
ai:
	c5 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[313])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bv == 0 {
		goto aj
	}
	c7 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	k = c7
ak:
	an = 902
	ao = 0
	if k == ao {
		b2 = an
		b3 = ao
		goto z
	}
	c9 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[313])))
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bx == 0 {
		goto al
	}
	db = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, d, bw)
	a = m.M
	q = db
am:
	if q == 0 {
		z = k
		A = an
		B = ao
		goto d
	}
	by = 0
	bz = Fn12030(m, k, q)
	a = m.M
	if bz < by {
		G = q
		H = k
		I = an
		J = by
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto A
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto B
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if bz == 0 {
		goto an
	}
	dd = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[315])))
	bE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bE {
		e = c
		f = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bE + 1
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[315])))
	e = c
	f = df
	goto a
aj:
	c8 = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	k = c8
	goto ak
z:
	z = 0
	A = b2
	B = b3
	goto d
al:
	dc = m.Env.PyObject_GetAttr(m, d, bw)
	a = m.M
	q = dc
	goto am
an:
	dg = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[316])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bG == 0 {
		goto ao
	}
	di = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	l = di
ap:
	aq = 905
	ar = 0
	if l == ar {
		t = ar
		u = aq
		goto b
	}
	dk = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[316])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bI == 0 {
		goto aq
	}
	dm = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, d, bH)
	a = m.M
	r = dm
ar:
	if r == 0 {
		b4 = l
		b5 = ar
		b6 = aq
		goto t
	}
	bJ = 0
	bK = Fn12017(m, l, r)
	a = m.M
	if bJ <= bK {
		goto as
	}
	G = l
	H = r
	I = aq
	J = bJ
	goto i
ao:
	dj = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	l = dj
	goto ap
aq:
	dn = m.Env.PyObject_GetAttr(m, d, bH)
	a = m.M
	r = dn
	goto ar
as:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if bK == 0 {
		goto at
	}
	do = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[314])))
	bP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bP {
		e = c
		f = as
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bP + 1
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[314])))
	e = c
	f = dq
	goto a
at:
	dr = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[316])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bR == 0 {
		goto au
	}
	dt = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	n = dt
av:
	at = 907
	au = 0
	if n == au {
		b2 = at
		b3 = au
		goto z
	}
	dv = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[316])))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bT == 0 {
		goto aw
	}
	dx = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, d, bS)
	a = m.M
	s = dx
ax:
	if s == 0 {
		z = n
		A = at
		B = au
		goto d
	}
	bU = 0
	bV = Fn12030(m, n, s)
	a = m.M
	if bV < bU {
		G = s
		H = n
		I = at
		J = bU
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bW {
		goto E
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto F
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if bV == 0 {
		goto ay
	}
	dz = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[315])))
	b0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b0 {
		e = c
		f = av
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b0 + 1
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[315])))
	e = c
	f = dB
	goto a
au:
	du = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	n = du
	goto av
aw:
	dy = m.Env.PyObject_GetAttr(m, d, bS)
	a = m.M
	s = dy
	goto ax
ay:
	dC = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[317])))
	b1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b1 {
		e = c
		f = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b1 + 1
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[317])))
	e = c
	f = dE
	goto a
}
func Fn12212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bT, b, bU, Z, aa, at, bV, bW, j, O, bX, bY, bZ, P, au int32
	var k, ab, b0, av, b1, aw, b2, Q, b3, b4, b5, ax, ay, b6, e, ac int32
	var b7, c, b8, b9, ca, az, aA, aB, R, ad, cb, cc, cd, aC, aD, ce int32
	var cf, f, aE, aF, aG, aH, cg, aI, ae, ch, ci, aJ, S, aK, aL, aM int32
	var aN, l, cj, ck, cl, aO, aP, aQ, T, af, cm, cn, co, aR, aS, cp int32
	var cq, ag, aT, aU, cr, s, aV, cs, t, ah, ct, cu, n, aW, aX, ai int32
	var aY, aZ, a0, a1, a2, aj, cv, v, a3, w, a4, a5, cw, a6, a7, a8 int32
	var cx, cy, cz, cA, cB, a9, ba, bb, bc, bd, d, be, cC, bf, cD, bg int32
	var cE, cF, g, bh, ak, cG, bi, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, U, cS, cT, u, h, al, bj, bk, bl, bm, cU, am, bn, bo int32
	var bp, bq, cV, cW, cX, cY, i, br, bs, bt, cZ, c0, x, bu, bv, c1 int32
	var c2, bw, c3, c4, bx, an, by, bz, y, ao, ap, aq, bA, bB, z, A int32
	var bC, B, C, D, E, V, bD, bE, F, G, H, W, X, bF, bG, bH int32
	var ar, I, J, K, L, bI, bJ, o, p, q, r, bK, bL, bM, bN, bO int32
	var bP, Y, bQ, bR, bS, N int32
	var c5 int64
	_, _, _ = bZ, b5, cB
	as = 0
	bT = m.G0
	b = bT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	bU = m.G1
	c5 = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c5
	if l3 == as {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 41026
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q + 107136
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, Q+106516, b+16)
	a = m.M
a:
	bS = m.G1
	Fn11799(m, bS+40934, 1969, bS+1278)
	a = m.M
	N = 0
b:
	m.G0 = b + 96
	return N
r:
	ac = 0
	if e != 0 {
		goto Q
	}
	z = ac
	A = 1970
c:
	bC = 0
	B = z
	C = A
	D = bC
	E = bC
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V == 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bD {
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bE
	if bE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
e:
	F = E
	G = D
	H = B
	W = C
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	bH = m.G1
	Fn11799(m, bH+40934, W, bH+1278)
	a = m.M
	ar = 0
	if e == ar {
		o = ar
		p = F
		q = G
		r = H
		goto h
	}
	I = ar
	J = F
	K = G
	L = H
s:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		o = I
		p = J
		q = K
		r = L
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		o = I
		p = J
		q = K
		r = L
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = I
	p = J
	q = K
	r = L
h:
	if r == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if q == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto k
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		N = o
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bQ {
		N = o
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bR
	if bR != 0 {
		N = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	N = o
	goto b
R:
	b6 = m.Env.PyObject_GetAttr(m, k, av)
	a = m.M
	e = b6
	goto r
S:
	if j == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
l:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	b0 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[319])))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aw == ab {
		goto R
	}
	b2 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, k, av)
	a = m.M
	e = b2
	goto r
p:
	if l2 != 1 {
		goto P
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	k = P
	goto l
q:
	bV = m.G1
	bW = Fn11985(m, l3, l1+l2<<2, b+72, b+68, l2, Z, bV+41026)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bW < 0 {
		goto S
	}
	if l2 != 0 {
		k = j
		goto l
	}
	if j != 0 {
		k = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 41026
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O + 107136
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, O+106516, b+48)
	a = m.M
	goto a
O:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = at + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto q
Q:
	b7 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != b7 {
		goto V
	}
	if c != 0 {
		goto W
	}
	b8 = m.G1
	b9 = m.G6
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetString(m, ca, b8+52915)
	a = m.M
	z = ac
	A = 1972
	goto c
V:
	if c != 0 {
		goto X
	}
	cj = m.G1
	ck = m.G6
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	m.Env.PyErr_SetString(m, cl, cj+52915)
	a = m.M
	z = ac
	A = 1974
	goto c
W:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aA = b + 76
	aB = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[320])))
	ad = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[321])))
	if ad != cb {
		goto Z
	}
	aC = 24
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(R+aC)))
	if aD == 0 {
		goto t
	}
	ce = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, aA, -2147483646, 0)
	a = m.M
	f = ce
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aG = 1972
	if f != 0 {
		goto ac
	}
	z = 0
	A = aG
	goto c
t:
	cf = m.Env.PyObject_VectorcallDict(m, R, aA, int32(-2147483646), int32(0))
	a = m.M
	f = cf
	goto ab
Z:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	if cc&8 == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	aC = cd
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		aI = f
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
	cg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aI = cg
ad:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[322])))
	aJ = m.Env.PyObject_VectorcallMethod(m, ci, b+72, int32(-2147483647), ae)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == ae {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	if aJ != 0 {
		I = aJ
		J = l
		K = l
		L = l
		goto s
	}
	B = l
	C = aG
	D = l
	E = l
	goto d
X:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aP = b + 76
	aQ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[320])))
	af = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[321])))
	if af != cm {
		goto af
	}
	aR = 24
ag:
	aS = *(*int32)(unsafe.Add(a, uint32(T+aR)))
	if aS == 0 {
		goto w
	}
	cp = m.T0[aS].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, aP, -2147483646, 0)
	a = m.M
	ag = cp
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		s = ag
		goto ai
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	s = cr
ai:
	if s != 0 {
		goto ak
	}
	z = 0
	A = 1974
	goto c
w:
	cq = m.Env.PyObject_VectorcallDict(m, T, aP, int32(-2147483646), int32(0))
	a = m.M
	ag = cq
	goto ah
af:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(af)+85)))
	if cn&8 == 0 {
		goto w
	}
	co = *(*int32)(unsafe.Add(a, uint32(af)+28))
	aR = co
	goto ag
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		t = s
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aV + 1
	cs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	t = cs
al:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[323])))
	n = m.Env.PyObject_VectorcallMethod(m, cu, b+72, int32(-2147483647), ah)
	a = m.M
	if t == ah {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0
	if n == 0 {
		a1 = 0
		F = a0
		G = a1
		H = a1
		W = 1974
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	if aj == 0 {
		goto y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if cv == 0 {
		goto y
	}
	v = m.Env.PyLong_FromSsize_t(m, int32(30))
	a = m.M
	if v == 0 {
		goto o
	}
	a3 = m.G5
	w = m.Env.PySlice_New(m, a3, v, a3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if w == 0 {
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	a6 = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, n, w)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	if a6 != 0 {
		goto am
	}
	ba = 0
	bb = 1974
an:
	y = n
	ao = ba
	ap = 0
	aq = bb
B:
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bA {
		goto C
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bB
	if bB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	B = ap
	C = aq
	D = ao
	E = 0
	goto d
am:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	cC = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[324])))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if bg == be {
		goto ao
	}
	cE = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, e, bf)
	a = m.M
	g = cE
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if g != 0 {
		goto aq
	}
	bh = 0
	F = bh
	G = bh
	H = d
	W = 1976
	goto f
o:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	ba = a9
	bb = 1974
	goto an
y:
	cx = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	cy = m.G1
	cz = m.G16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, cy+71579, b)
	a = m.M
	goto o
ao:
	cF = m.Env.PyObject_GetAttr(m, e, bf)
	a = m.M
	g = cF
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cG = m.G33
	if ak != cG {
		goto ar
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bi + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
at:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[325])))
	u = m.Env.PyObject_Format(m, g, cT)
	a = m.M
	if u == 0 {
		goto E
	}
	h = Fn11987(m, b+92, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	if h != 0 {
		goto au
	}
	y = u
	ao = g
	ap = d
	aq = 1977
	goto B
ar:
	cH = m.G27
	if ak != cH {
		goto av
	}
	cI = m.G27
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+44))
	cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	U = cK
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	if U != 0 {
		goto at
	}
	F = 0
	G = g
	H = d
	W = 1977
	goto f
av:
	cL = m.G25
	if ak == cL {
		cM = m.G25
		cN = *(*int32)(unsafe.Add(a, uint32(cM)+44))
		cO = m.T0[cN].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		U = cO
		goto F
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[310])))
	cR = m.Env.PyObject_Format(m, d, cQ)
	a = m.M
	U = cR
	goto F
E:
	B = d
	C = 1977
	D = g
	E = 0
	goto d
au:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	cU = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[326])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+52))
	bp = *(*int32)(unsafe.Add(a, uint32(bn)+56))
	if bp == 0 {
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if bq == 0 {
		goto I
	}
	cV = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, h, am)
	a = m.M
	i = cV
J:
	if i == 0 {
		goto E
	}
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
	bt = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[327])))
	c0 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[328])))
	x = m.Env.PyUnicode_Replace(m, i, cZ, c0, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	if x != 0 {
		goto aw
	}
	y = i
	ao = g
	ap = d
	aq = 1977
	goto B
I:
	if bo == 0 {
		goto ax
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if cW != 0 {
		cX = Fn12160(m, h, am)
		a = m.M
		i = cX
		goto J
	}
ax:
	cY = Fn12161(m, h, am)
	a = m.M
	i = cY
	goto J
aw:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[329])))
	bw = m.Env.PyUnicode_Join(m, c2, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	if bw == 0 {
		goto M
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[330])))
	bx = Fn11987(m, b+88, c4)
	a = m.M
	if bx == 0 {
		goto M
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+88))
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	I = bx
	J = x
	K = g
	L = d
	goto s
M:
	B = d
	C = 1978
	D = g
	E = x
	goto d
}
