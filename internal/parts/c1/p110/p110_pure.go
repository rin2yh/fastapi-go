//go:build !arm64 && !amd64

package p110

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p109"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 86521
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
	aT = j + 29040
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, j+106044, b)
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
	Fn277(m, a2+83664, 557, a2+2009)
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
	Fn277(m, bm+83664, g, bm+2009)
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
	bA = Fn411(m, l3, l1+l2<<2, b+64, P, b+96, l2, I, bz+86521, P)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 106664
	bK = m.G16
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, r+106044, b+32)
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
	aT = j + 106664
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
func Fn1423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a8, b, T, n, U, A, V, B, W, C, X, D, a9, ba, E int32
	var Y, F, Z, G, aa, o, bb, bc, bd, H, be, bf, ab, ac, I, J int32
	var bg, K, L, h, i, bh, bi, bj, bk, ad, p, j, bl, ae, af, N int32
	var ag, ah, O, ai, aj, ak, al, bm, e, bn, am, bo, an, bp, bq, f int32
	var br, ao, bs, ap, bt, bu, c, aq, ar, bv, P, bw, as, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, at, g, au, av, aw, ax, bG, bH, bI, q int32
	var ay, az, aA, aB, r, Q, bJ, bK, bL, aC, aD, bM, bN, d, aE, aF int32
	var aG, bO, aH, bP, bQ, bR, bS, s, aI, aJ, aK, bT, bU, k, aL, aM int32
	var aN, aO, aP, aQ, aR, R, aS, aT, aU, t, aV, aW, u, aX, aY, v int32
	var aZ, a0, l, w, bV, bW, bX, x, a1, a2, y, a3, a4, z, a5, a6 int32
	var a7 int32
	var bY, bZ int64
	_, _, _ = bd, bS, bX
	S = 0
	a8 = m.G0
	b = a8 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	if l3 == S {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto p
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 88258
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 29040
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, o+106044, b+16)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	a7 = m.G1
	Fn1332(m, a7+88228, 87, a7+2799)
	a = m.M
f:
	m.G0 = b + 112
	return 0
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 88258
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 29040
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, w+106044, b+48)
	a = m.M
	goto d
B:
	l = i + 2
	goto c
C:
	l = i + 3
	goto c
D:
	l = l2 + J
	goto c
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bl = m.Env.PyObject_HasAttrWithError(m, p, j)
	a = m.M
	switch bl + 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	af = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[9])))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741824 <= ag {
		e = N
		goto s
	}
	aj = N
	ak = ag
	al = af + 915248
G:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak + 1
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	e = bm
s:
	bn = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[10])))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if an == 0 {
		goto H
	}
	bp = m.T0[an].(func(*base.Module, int32, int32) int32)(m, p, am)
	a = m.M
	f = bp
I:
	if f == 0 {
		goto a
	}
	br = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[11])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ap == 0 {
		goto J
	}
	bt = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	c = bt
K:
	if c != 0 {
		goto L
	}
	s = f
M:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ == 0 {
		R = s
		goto k
	}
a:
	aS = m.G1
	Fn1332(m, aS+88228, 92, aS+2799)
	a = m.M
	if e == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto f
t:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		L = l2
		goto N
	}
	I = b + 80 + l2<<2
	J = 0
O:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if bg == 0 {
		goto D
	}
	K = J + 1
	if ac^K != 3 {
		I = I + 4
		J = K
		goto O
	}
	L = l2 + K
N:
	if uint32(l2) < 3 {
		goto g
	}
	h = b + 80 + L<<2
	i = L
P:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if bh == 0 {
		l = i
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bi != 0 {
		goto Q
	}
	l = i + 1
	goto c
y:
	H = 0
	be = m.G1
	bf = Fn1408(m, l3, U, b+96, H, b+80, l2, n, be+88258, H)
	a = m.M
	if bf < H {
		goto d
	}
	goto t
p:
	if l2 != 3 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto g
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	a9 = m.G1
	ba = Fn1408(m, l3, U, b+96, D, b+80, l2, n, a9+88258, D)
	a = m.M
	if ba < D {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto t
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto q
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto r
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bj == 0 {
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bk == 0 {
		goto C
	}
	ad = i + 4
	if ad != 3 {
		h = h + 16
		i = ad
		goto P
	}
	goto g
F:
	ah = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[12])))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		e = O
		goto s
	}
	aj = O
	ak = ai
	al = ah + 915252
	goto G
E:
	ae = m.G1
	Fn1332(m, ae+88228, 88, ae+2799)
	a = m.M
	goto h
H:
	bq = m.Env.PyObject_GetAttr(m, p, am)
	a = m.M
	f = bq
	goto I
J:
	bu = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	c = bu
	goto K
k:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto a
	}
	R = c
	goto k
X:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	bT = m.G4
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	k = Fn1326(m, bU, b+100, -2147483647, aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if k == 0 {
		goto a
	}
	aN = 0
	Fn1364(m, k, aN, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP == 0 {
		R = k
		goto k
	}
	goto a
L:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[13])))
	if P == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bw = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[14])))
	switch as + -128 {
	case 0:
		goto Z
	default:
		at = as
	case 2:
		goto aa
	}
ab:
	if at&1 == 0 {
		goto o
	}
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[13])))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[14]))))
	if bG&2 == 0 {
		goto ae
	}
	bH = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, e, g, 0)
	a = m.M
	q = bH
af:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		d = q
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		d = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = q
b:
	if d == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = m.G33
	if aG == bO {
		goto X
	}
	aH = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, aH+28805, b)
	a = m.M
	s = d
	goto M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aA = b + 96 | 4
	aB = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[15])))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[16])))
	if Q != bJ {
		goto ag
	}
	aC = 24
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(r+aC)))
	if aD == 0 {
		goto x
	}
	bM = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, aA, -2147483645, 0)
	a = m.M
	d = bM
	goto b
Y:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[15])))
	if bA != 0 {
		goto o
	}
	bB = Fn1424(m)
	a = m.M
	if bB < 0 {
		goto n
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[13])))
	if bD == 0 {
		goto o
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[14])))
	at = bF
	goto ab
aa:
	by = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, b+96, 2, 0)
	a = m.M
	d = by
	goto b
Z:
	bx = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, e, b+96, 2)
	a = m.M
	d = bx
	goto b
ae:
	bI = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	q = bI
	goto af
x:
	bN = m.Env.PyObject_VectorcallDict(m, r, aA, int32(-2147483645), int32(0))
	a = m.M
	d = bN
	goto b
ag:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+85)))
	if bK&8 == 0 {
		goto x
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	aC = bL
	goto ah
}
func Fn1649(m *base.Module) int32 {
	a := m.M
	var ab, b, z, c, q, ac, ad, ae, af, ag, A, r, ah, ai, aj, ak int32
	var al, B, s, am, an, ao, ap, aq, C, o, ar, as, at, au, av, aw int32
	var ax, D, k, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, E, p, aI int32
	var aJ, aK, aL, aM, aN, aO, F, l, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, G, g, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, H, n, bc, bd, be, bf, bg, bh, bi, bj, I, t, bk, bl, bm int32
	var bn, bo, J, u, bp, bq, br, bs, bt, K, v, bu, bv, bw, bx, by int32
	var L, i, bz, bA, bB, bC, bD, N, bE, bF, bG, bH, bI, O, j, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, P, d, bU, bV, bW, bX int32
	var bY, Q, R, bZ, b0, b1, b2, b3, b4, b5, b6, S, e, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, T, h, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, U, f, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, V, W, X, x, Y, y int32
	var Z, aa, w int32
	var cM, cN int64
	ab = m.G0
	b = ab - 144
	m.G0 = b
	z = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		w = z
		goto b
	}
	q = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[19])))
	af = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[20])))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21])))
	A = Fn1660(m, b+76, b+80, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22]))) = A
	if A == 0 {
		goto a
	}
	r = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[24])))
	al = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[25])))
	B = Fn1660(m, b+72, b+80, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26]))) = B
	if B == 0 {
		goto a
	}
	s = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30])))
	C = Fn1660(m, b+68, b+80, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	D = Fn1660(m, b+64, b+80, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37]))) = D
	if D == 0 {
		goto a
	}
	k = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
	E = Fn1660(m, b+60, b+80, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46]))) = E
	if E == 0 {
		goto a
	}
	p = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	F = Fn1660(m, b+56, b+80, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51]))) = F
	if F == 0 {
		goto a
	}
	l = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	G = Fn1660(m, b+52, b+80, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56]))) = G
	if G == 0 {
		goto a
	}
	g = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	H = Fn1660(m, b+48, b+80, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66]))) = H
	if H == 0 {
		goto a
	}
	n = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71])))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	I = Fn1660(m, b+44, b+80, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73]))) = I
	if I == 0 {
		goto a
	}
	t = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[19])))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[75])))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[76])))
	J = Fn1660(m, b+40, b+80, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[77]))) = J
	if J == 0 {
		goto a
	}
	u = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79])))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	K = Fn1660(m, b+36, b+80, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[81]))) = K
	if K == 0 {
		goto a
	}
	v = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[83])))
	by = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[84])))
	L = Fn1660(m, b+32, b+80, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[85]))) = L
	if L == 0 {
		goto a
	}
	i = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bI
	O = Fn1660(m, b+28, b+80, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94]))) = O
	if O == 0 {
		goto a
	}
	j = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bT
	P = Fn1660(m, b+24, b+80, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bY
	cM = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cM
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	S = Fn1660(m, b+20, b+80, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115]))) = S
	if S == 0 {
		goto a
	}
	e = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	cN = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = cN
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	T = Fn1660(m, b+16, b+80, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))) = T
	if T == 0 {
		goto a
	}
	h = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	U = Fn1660(m, b+12, b+80, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126]))) = U
	if U == 0 {
		goto a
	}
	f = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	V = Fn1660(m, b+8, b+80, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))) = V
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		w = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	x = 0
	if X == x {
		aa = x
		goto c
	}
	w = x
b:
	m.G0 = b + 144
	return w
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = aa
	goto b
a:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		w = z
		goto b
	}
	y = -1
	Z = Y + y
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		w = y
		goto b
	}
	aa = y
	goto c
}
func Fn2237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cf, b, c, cg, ch, aH, ci, cj, ck, l, aI, cl, cm, cn, I, co int32
	var cp, aJ, aK, J, cq, aL, K, L, aM, aN, aO, cr, an, i, n, cs int32
	var aP, ct, ao, aQ, ap, aR, aq, aS, ar, u, aT, as, aU, aV, cu, cv int32
	var cw, v, aW, aX, aY, aZ, a0, d, f, a1, a2, a3, cx, cy, a4, a5 int32
	var N, a6, cz, a7, at, a8, a9, x, cA, cB, cC, cD, au, ba, bb, bc int32
	var cE, cF, cG, O, bd, av, be, bf, aw, bg, y, z, bh, bi, P, e int32
	var bj, bk, cH, ax, j, A, bl, cI, cJ, bm, bn, bo, bp, bq, B, C int32
	var Q, br, bs, R, bt, bu, bv, cK, ay, cL, D, bw, bx, cM, cN, cO int32
	var by, h, cP, bz, cQ, bA, cR, cS, g, az, bB, bC, bD, o, aA, bE int32
	var cT, bF, aB, bG, cU, bH, cV, cW, aC, aD, bI, bJ, bK, bL, bM, w int32
	var E, bN, bO, bP, bQ, bR, bS, bT, bU, S, bV, bW, F, G, H, bX int32
	var bY, bZ, b0, aE, cX, b1, b2, cY, cZ, c0, T, U, V, W, X, Y int32
	var Z, b3, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, b4, b5 int32
	var p, q, r, s, t, b6, b7, b8, b9, ca, cb, cc, cd, k, aF, c1 int32
	var ce, am, aG int32
	_, _, _, _ = cn, cD, cG, c0
	cf = m.G0
	b = cf - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cg {
	case 0:
		goto L
	case 1:
		goto M
	default:
		aG = 0
	}
r:
	m.G0 = b + 64
	return aG
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2082(m, l0)
	a = m.M
	aG = am
	goto r
a:
	aF = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c1 == aF {
		am = aF
		goto c
	}
	ce = m.G1
	Fn2226(m)
	a = m.M
	Fn2071(m, ce+37055, k, ce+2406)
	a = m.M
	am = aF
	goto c
d:
	if p == 0 {
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if q == 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	if s == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	if t == 0 {
		k = r
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		k = r
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		k = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = r
	goto a
s:
	b4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b4 {
		p = ag
		q = ah
		r = ai
		s = ak
		t = al
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b5
	if b5 != 0 {
		p = ag
		q = ah
		r = ai
		s = ak
		t = al
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	p = ag
	q = ah
	r = ai
	s = ak
	t = al
	goto d
l:
	if ad == 0 {
		p = aa
		q = ab
		r = ac
		s = ae
		t = af
		goto d
	}
	ag = aa
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	al = af
	goto s
e:
	b3 = 0
	aa = d
	ab = b3
	ac = Y
	ad = f
	ae = b3
	af = Z
	goto l
f:
	aa = 0
	ab = T
	ac = U
	ad = V
	ae = W
	af = X
	goto l
t:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aE = 0
	cX = Fn2165(m)
	a = m.M
	if cX == aE {
		goto N
	}
	T = j
	U = P
	V = f
	W = 0
	X = aE
	goto f
b:
	bX = 0
	T = bX
	U = F
	V = G
	W = bX
	X = H
	goto f
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = m.G13
	if a3 == cx {
		goto O
	}
	cy = m.G11
	if a3 != cy {
		goto P
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a4 != 2 {
		x = a4
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a6 {
		a7 = a5
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a6 + 1
	cz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = cz
Q:
	at = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if a8 <= 1073741823 {
		bf = N
		aw = at
		bg = a8
		goto x
	}
	y = N
	z = at
y:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		B = y
		C = z
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi == 0 {
		bo = d
		bp = y
		bq = z
		goto z
	}
	B = y
	C = z
g:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	if Q == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	if R == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	bv = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[131])))
	ay = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[132])))
	cL = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cK, ay, cL)
	a = m.M
	if D == 0 {
		goto R
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		h = D
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bw + 1
	h = D
A:
	cP = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[133])))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bA == 0 {
		goto S
	}
	cR = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, h, bz)
	a = m.M
	g = cR
T:
	az = 569
	if g != 0 {
		goto U
	}
	bB = 0
	T = h
	U = az
	V = f
	W = bB
	X = bB
	goto f
h:
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		am = aY
		goto c
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	am = a0
	goto c
C:
	aU = m.T0[as].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if aU != 0 {
		d = aU
		f = u
		a1 = aT
		a2 = as
		goto v
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		v = u
		goto h
	}
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = Fn2093(m, aV, cv)
	a = m.M
	if cw != 0 {
		goto V
	}
	F = 570
	G = u
	H = 0
	goto b
o:
	cs = m.G11
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if an != cs {
		goto W
	}
	if aP <= n {
		v = i
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(ct+n<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aQ < 1073741824 {
		aq = ao
		aS = aQ
		goto D
	}
	ar = ao
E:
	d = ar
	f = i
	a1 = n + 1
	a2 = 0
	goto v
M:
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	if l2 != 0 {
		goto X
	}
	F = 569
	G = L
	H = aM
	goto b
L:
	ch = m.G5
	if l2 == ch {
		goto Y
	}
	aH = 569
	if l2 == 0 {
		k = aH
		goto a
	}
	ci = m.G1
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	m.Env.PyErr_SetString(m, ck, ci+38697)
	a = m.M
	k = aH
	goto a
Y:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		aI = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aI + 97854
		cl = m.G43
		cm = *(*int32)(unsafe.Add(a, uint32(cl)))
		cn = m.Env.PyErr_Format(m, cm, aI+10539, b)
		a = m.M
		k = 570
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	co = m.G11
	if I == co {
		goto Z
	}
	cp = m.G13
	if I != cp {
		goto aa
	}
Z:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		an = I
		i = l
		n = aJ
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aK + 1
	an = I
	i = l
	n = aJ
	goto o
aa:
	J = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if J == 0 {
		k = 570
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cq)+112))
	if aL != 0 {
		u = J
		aT = -1
		as = aL
		goto C
	}
	K = 0
	ag = K
	ah = K
	ai = 570
	aj = J
	ak = K
	al = K
	goto s
X:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aO != 0 {
		u = L
		aT = aN
		as = aO
		goto C
	}
	cr = *(*int32)(unsafe.Add(a, uint32(L)+4))
	an = cr
	i = L
	n = aN
	goto o
D:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aS + 1
	ar = aq
	goto E
W:
	if aP <= n {
		v = i
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i+n<<2+16)))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aR {
		ar = ap
		goto E
	}
	aq = ap
	aS = aR
	goto D
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	v = u
	goto h
z:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	B = bp
	C = bq
	goto g
P:
	P = 570
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto ab
	}
	Y = P
	Z = 0
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bg + 1
	y = bf
	z = aw
	goto y
ac:
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bd + 1
ad:
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	be = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= be {
		y = O
		z = av
		goto y
	}
	bf = O
	aw = av
	bg = be
	goto x
w:
	if x < 3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	cA = m.G1
	cB = m.G34
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+106128, b+16)
	a = m.M
	Y = 570
	Z = 0
	goto e
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a9 == 2 {
		goto ac
	}
	x = a9
	goto w
ae:
	au = 0
	ba = 570
	if x < au {
		Y = ba
		Z = au
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	bb = m.G1
	if x == 1 {
		goto af
	}
	bc = 29040
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb + bc
	cE = m.G34
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, bb+55209, b+32)
	a = m.M
	Y = ba
	Z = au
	goto e
af:
	bc = 106664
	goto ag
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cH)+112))
	j = m.T0[ax].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j == 0 {
		bY = 0
		goto t
	}
	A = m.T0[ax].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if A == 0 {
		bY = 1
		goto t
	}
	bl = 0
	cI = m.T0[ax].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cJ = Fn2166(m, cI, 2)
	a = m.M
	if cJ < bl {
		aa = bl
		ab = j
		ac = P
		ad = f
		ae = A
		af = e
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		B = j
		C = A
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		B = j
		C = A
		goto g
	}
	bo = e
	bp = j
	bq = A
	goto z
G:
	F = 569
	G = f
	H = 0
	goto b
R:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto ah
	}
	cM = m.G20
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, bx, cN)
	a = m.M
	if cO == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	by = Fn2074(m, ay)
	a = m.M
	if by == 0 {
		goto G
	}
	h = by
	goto A
S:
	cS = m.Env.PyObject_GetAttr(m, h, bz)
	a = m.M
	g = cS
	goto T
U:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto H
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		F = az
		G = f
		H = g
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bE {
		bF = aA
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bE + 1
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = cT
ai:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bF
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bG {
		bH = aB
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bG + 1
	cU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = cU
aj:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bH
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = m.G32
	if cV == cW {
		goto ak
	}
	bM = b + 60
	w = 0
	E = g
	bN = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	bO = Fn2063(m, E, bM, bN)
	a = m.M
	if w == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto I
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	bT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bT {
		goto J
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bU
	if bU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	if bO != 0 {
		goto am
	}
	F = az
	G = f
	H = 0
	goto b
ak:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bI + 1
an:
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bJ + 1
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	bM = b + 56
	w = aD
	E = aC
	bN = 2
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aG = bO
	goto r
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bY
	b1 = m.G1
	if j != 0 {
		goto ap
	}
	b2 = 29040
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b1 + b2
	cY = m.G34
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, b1+55209, b+48)
	a = m.M
	T = j
	U = P
	V = f
	W = 0
	X = aE
	goto f
ap:
	b2 = 106664
	goto aq
}
func Fn2375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, b, al, bt, G, am, U, an, V, ao, W, bu, bv, X, ap, Y int32
	var aq, H, bw, bx, by, Z, bz, bA, ar, aa, ab, as, bB, at, au, ac int32
	var v, w, bC, bD, bE, bF, av, aw, h, c, bG, ad, bH, x, ax, ay int32
	var bI, bJ, bK, az, p, aA, aB, aC, bL, I, aD, bM, aE, bN, aF, bO int32
	var bP, i, J, j, bQ, aG, bR, aH, bS, bT, q, d, aI, aJ, aK, aL int32
	var bU, bV, bW, bX, aM, aN, aO, aP, r, aQ, bY, aR, bZ, aS, b0, b1 int32
	var k, K, b2, aT, b3, aU, b4, b5, s, aV, e, aW, aX, aY, aZ, b6 int32
	var b7, b8, b9, a0, a1, a2, t, a3, ca, a4, cb, a5, cc, cd, l, ae int32
	var ce, a6, cf, a7, cg, ch, u, n, a8, a9, ba, bb, y, L, af, N int32
	var O, P, ag, ah, ai, aj, bc, bd, be, bf, bg, z, A, B, C, D int32
	var bh, ak, bi, f, g, bj, bk, o, Q, bl, bm, E, R, ci, cj, ck int32
	var S, bn, bo, T, bp, bq, br, F int32
	var cl int64
	_, _ = by, ck
	bs = m.G0
	b = bs - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	al = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	cl = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	if l3 == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto m
	}
	am = l1 + l2<<2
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
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 91308
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29040
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, H+106044, b)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	br = m.G1
	Fn2266(m, br+90951, 94, br+777)
	a = m.M
	F = 0
e:
	m.G0 = b + 80
	return F
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 91308
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 29040
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, R+106044, b+32)
	a = m.M
	goto c
H:
	E = v + 2
	goto b
I:
	E = v + 3
	goto b
f:
	aw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[136])))
	ad = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[137])))
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bG, ad, bH)
	a = m.M
	if x == 0 {
		goto J
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		p = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
	p = x
o:
	aA = m.Env.PyObject_IsInstance(m, h, p)
	a = m.M
	if aA != -1 {
		goto K
	}
	N = p
	O = 0
	P = 95
j:
	ag = 0
	ah = N
	ai = O
	aj = P
p:
	z = ag
	A = ah
	B = ai
	C = 0
	D = aj
g:
	Fn2243(m, A)
	a = m.M
	Fn2243(m, B)
	a = m.M
	Fn2243(m, z)
	a = m.M
	Fn2243(m, C)
	a = m.M
	bh = m.G1
	Fn2266(m, bh+90951, D, bh+777)
	a = m.M
	ak = 0
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bi == ak {
		o = ak
		goto h
	}
	f = bi
	g = ak
a:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		o = g
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		o = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		F = o
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		F = o
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		F = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	F = o
	goto e
q:
	ar = (2 - l2) & 3
	if ar == 0 {
		ac = l2
		goto L
	}
	aa = l2
	ab = b + 72 + l2<<2
	as = ar
M:
	bB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bB == 0 {
		E = aa
		goto b
	}
	at = aa + 1
	au = as + -1
	if au != 0 {
		aa = at
		ab = ab + 4
		as = au
		goto M
	}
	ac = at
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	v = ac
	w = b + 72 + ac<<2
N:
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if bC == 0 {
		E = v
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bD != 0 {
		goto O
	}
	E = v + 1
	goto b
E:
	Z = 0
	bz = m.G1
	bA = Fn2356(m, l3, am, b+56, Z, b+72, l2, G, bz+91308, Z)
	a = m.M
	if bA < Z {
		goto c
	}
	goto q
m:
	if l2 != 2 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto f
n:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = 0
	bu = m.G1
	bv = Fn2356(m, l3, am, b+56, W, b+72, l2, G, bu+91308, W)
	a = m.M
	if bv < W {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
F:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto n
O:
	bE = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if bE == 0 {
		goto H
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if bF == 0 {
		goto I
	}
	av = v + 4
	if av != 2 {
		v = av
		w = w + 16
		goto N
	}
	goto f
r:
	bg = 0
	z = bd
	A = bg
	B = be
	C = bg
	D = bf
	goto g
s:
	bc = 0
	bd = bc
	be = bc
	bf = 95
	goto r
J:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto T
	}
	bI = m.G20
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ay, bJ)
	a = m.M
	if bK == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	az = Fn2273(m, ad)
	a = m.M
	if az == 0 {
		goto s
	}
	p = az
	goto o
K:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if aA != 0 {
		goto U
	}
	bL = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[138])))
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aD + 1
V:
	if c != 0 {
		f = c
		g = I
		goto a
	}
	o = I
	goto h
U:
	bM = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[139])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aF == 0 {
		goto W
	}
	bO = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	i = bO
X:
	J = 97
	j = 0
	if i == j {
		af = J
		goto k
	}
	bQ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[139])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aH == 0 {
		goto Y
	}
	bS = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, h, aG)
	a = m.M
	q = bS
Z:
	if q == 0 {
		N = j
		O = i
		P = J
		goto j
	}
	d = Fn2376(m, i, q)
	a = m.M
	if d == 0 {
		ag = q
		ah = j
		ai = i
		aj = J
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	bU = m.G26
	if d == bU {
		goto w
	}
	bV = m.G14
	if d == bV {
		goto w
	}
	bW = m.G5
	if d != bW {
		goto aa
	}
w:
	bX = m.G26
	aP = base.B2i32(d == bX)
ab:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP == 0 {
		goto ac
	}
	if 1073741823 < r {
		goto x
	}
	aQ = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	bY = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[140])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aS == 0 {
		goto ad
	}
	b0 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	k = b0
ae:
	K = 98
	if k == 0 {
		af = K
		goto k
	}
	b2 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[140])))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aU == 0 {
		goto af
	}
	b4 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, h, aT)
	a = m.M
	s = b4
ag:
	if s != 0 {
		goto ah
	}
	aV = 0
	z = aV
	A = j
	B = aV
	C = k
	D = K
	goto g
W:
	bP = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	i = bP
	goto X
k:
	N = j
	O = 0
	P = af
	goto j
Y:
	bT = m.Env.PyObject_GetAttr(m, h, aG)
	a = m.M
	q = bT
	goto Z
aa:
	aM = 0
	aN = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aM <= aN {
		aP = aN
		goto ab
	}
	aO = 0
	z = aO
	A = aO
	B = aM
	C = d
	D = J
	goto g
l:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	f = c
	g = L
	goto a
af:
	b5 = m.Env.PyObject_GetAttr(m, h, aT)
	a = m.M
	s = b5
	goto ag
ac:
	if 1073741823 < r {
		f = c
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	if r == 1073741823 {
		f = c
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r == 0 {
		L = d
		goto l
	}
	f = c
	g = d
	goto a
ad:
	b1 = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	k = b1
	goto ae
ah:
	e = Fn2376(m, k, s)
	a = m.M
	if e == 0 {
		z = s
		A = j
		B = 0
		C = k
		D = K
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	b6 = m.G26
	if e == b6 {
		goto A
	}
	b7 = m.G14
	if e == b7 {
		goto A
	}
	b8 = m.G5
	if e != b8 {
		goto ai
	}
A:
	b9 = m.G26
	a2 = base.B2i32(e == b9)
aj:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		goto ak
	}
	if 1073741823 < t {
		goto B
	}
	a3 = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	ca = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[141])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if a5 == 0 {
		goto al
	}
	cc = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	l = cc
am:
	ae = 99
	if l == 0 {
		af = ae
		goto k
	}
	ce = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[141])))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if a7 == 0 {
		goto an
	}
	cg = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, h, a6)
	a = m.M
	u = cg
ao:
	if u == 0 {
		N = j
		O = l
		P = ae
		goto j
	}
	n = Fn2376(m, l, u)
	a = m.M
	if n == 0 {
		ag = u
		ah = j
		ai = l
		aj = ae
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		f = c
		g = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	if y == 1073741823 {
		f = c
		g = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	if y != 0 {
		f = c
		g = n
		goto a
	}
	L = n
	goto l
ai:
	a0 = 0
	a1 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a0 <= a1 {
		a2 = a1
		goto aj
	}
	bd = a0
	be = e
	bf = K
	goto r
an:
	ch = m.Env.PyObject_GetAttr(m, h, a6)
	a = m.M
	u = ch
	goto ao
ak:
	if 1073741823 < t {
		f = c
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	if t == 1073741823 {
		f = c
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t == 0 {
		L = e
		goto l
	}
	f = c
	g = e
	goto a
al:
	cd = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	l = cd
	goto am
}
func Fn2431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, K, bA, q, L, N, ad, O, ae, P, af, Q, ag, R, bB int32
	var bC, ah, r, ai, S, aj, s, ak, T, al, bD, am, bE, an, U, bF int32
	var t, bG, bH, bI, u, ao, ap, h, v, aq, ar, w, as, at, au, x int32
	var av, V, W, X, Y, aw, y, ax, Z, z, ay, aa, bJ, az, bK, aA int32
	var f, l, n, d, aB, g, bL, aC, bM, aD, bN, i, bO, aE, aF, aG int32
	var bP, bQ, bR, A, aH, aI, B, aJ, aK, C, aL, aM, aN, bS, aO, D int32
	var aP, bT, aQ, bU, aR, bV, bW, aS, bX, aT, bY, aU, bZ, b0, aV, b1 int32
	var b2, b3, b4, aW, aX, aY, aZ, b5, a0, b6, a1, b7, b8, c, E, a2 int32
	var a3, b9, ab, ca, o, a4, a5, cb, cc, cd, a6, j, ce, cf, F, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, ac, bj, bk, bl, bm int32
	var bn, bo, e, bp, k, G, bq, br, H, bs, bt, I, bu, bv, J, bw int32
	var bx, p int32
	var by, cg, ch int64
	_, _, _ = bI, bO, bR
	bz = m.G0
	b = bz - 112
	m.G0 = b
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	K = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	cg = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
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
		goto r
	case 4:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 86521
	bO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	aE = i + 7696
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	if l2 < 1 {
		goto J
	}
	aF = 4
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	if l2 < 1 {
		goto L
	}
	aG = i + 29040
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	bP = m.G16
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, i+106044, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	aN = m.G1
	Fn2266(m, aN+82212, 578, aN+777)
	a = m.M
	p = 0
c:
	m.G0 = b + 112
	return p
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		p = k
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		p = k
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		p = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	p = k
	goto c
a:
	bp = m.G1
	Fn2266(m, bp+82212, e, bp+777)
	a = m.M
	k = 0
	goto i
s:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if aO < 0 {
		goto N
	}
	if 1073741823 < D {
		goto t
	}
	aP = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bT = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[146])))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bU)+76))
	if aR == 0 {
		goto O
	}
	bV = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, d, aQ, n)
	a = m.M
	aS = bV
P:
	if 0 <= aS {
		goto Q
	}
	e = 591
	goto a
R:
	bS = m.Env.PyObject_SetAttr(m, d, aC, g)
	a = m.M
	aO = bS
	goto s
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aB = 590
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		e = aB
		goto a
	}
	bL = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[145])))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bM)+76))
	if aD == 0 {
		goto R
	}
	bN = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, d, aC, g)
	a = m.M
	aO = bN
	goto s
n:
	h = 0
	switch l2 + -1 {
	case 0:
		V = h
		W = h
		X = h
		goto u
	case 1:
		at = h
		au = h
		goto v
	case 2:
		ar = h
		goto w
	case 3:
		goto S
	default:
		goto G
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
o:
	R = 0
	bB = m.G1
	bC = Fn2356(m, l3, l1+l2<<2, b+64, R, b+96, l2, L, bB+86521, R)
	a = m.M
	if bC < R {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah != 0 {
		S = ah
		goto T
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	S = r
T:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		T = aj
		goto V
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	T = s
V:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al != 0 {
		U = al
		goto X
	}
	bD = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < am {
		goto Y
	}
	bE = m.G26
	*(*int32)(unsafe.Add(a, uint32(bE))) = am + 1
Y:
	an = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	U = an
X:
	if l2 != 0 {
		f = U
		l = T
		n = S
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bF != 0 {
		f = U
		l = T
		n = S
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 106664
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, t+106044, b+32)
	a = m.M
	goto e
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto p
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto q
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto r
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	if X != 0 {
		Z = X
		goto ae
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	Z = y
ae:
	if W != 0 {
		aa = W
		goto ag
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	aa = z
ag:
	if V != 0 {
		f = V
		l = aa
		n = Z
		goto d
	}
	bJ = m.G26
	az = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < az {
		goto ai
	}
	bK = m.G26
	*(*int32)(unsafe.Add(a, uint32(bK))) = az + 1
ai:
	aA = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	f = aA
	l = aa
	n = Z
	goto d
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	V = at
	W = au
	X = x
	goto u
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	at = ar
	au = w
	goto v
S:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aq + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	ar = v
	goto w
H:
	aE = i + 8377
	goto I
J:
	aF = 1
	goto K
L:
	aG = i + 106664
	goto M
x:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	e = bo
	goto a
y:
	if aZ == 0 {
		goto m
	}
	b5 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[145])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if a1 == 0 {
		goto am
	}
	b7 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, d, a0)
	a = m.M
	c = b7
an:
	E = 594
	if c == 0 {
		e = E
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
ao:
	a3 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[136])))
	ab = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[147])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, b9, ab, ca)
	a = m.M
	if o == 0 {
		goto ap
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		j = o
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a4 + 1
	j = o
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483646), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto C
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if F == 0 {
		e = E
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		k = bf
		goto i
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	k = bh
	goto i
N:
	if 1073741823 < D {
		e = aB
		goto a
	}
	aX = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	aY = 590
	if aX == 0 {
		bn = g
		bo = aY
		goto x
	}
	e = aY
	goto a
O:
	bW = m.Env.PyObject_SetAttr(m, d, aQ, n)
	a = m.M
	aS = bW
	goto P
Q:
	bX = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[149])))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+76))
	if aU == 0 {
		goto aq
	}
	bZ = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, d, aT, l)
	a = m.M
	aV = bZ
ar:
	if 0 <= aV {
		goto as
	}
	e = 592
	goto a
aq:
	b0 = m.Env.PyObject_SetAttr(m, d, aT, l)
	a = m.M
	aV = b0
	goto ar
as:
	b1 = m.G26
	if f == b1 {
		goto D
	}
	b2 = m.G14
	if f == b2 {
		goto D
	}
	b3 = m.G5
	if f != b3 {
		goto at
	}
D:
	b4 = m.G26
	aZ = base.B2i32(f == b4)
	goto y
at:
	aW = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aW {
		aZ = aW
		goto y
	}
	e = 593
	goto a
E:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		e = E
		goto a
	}
	ac = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		bk = ac
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		e = E
		goto a
	}
	bk = bj
au:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	bm = 594
	if bl != 0 {
		e = bm
		goto a
	}
	bn = c
	bo = bm
	goto x
am:
	b8 = m.Env.PyObject_GetAttr(m, d, a0)
	a = m.M
	c = b8
	goto an
ap:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto av
	}
	cb = m.G20
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, a5, cc)
	a = m.M
	if cd == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a6 = Fn2273(m, ab)
	a = m.M
	if a6 == 0 {
		goto E
	}
	j = a6
	goto z
}
func Fn2792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, b, H, bv, I, J, af, K, ag, L, ah, N, ai, O, bw, bx int32
	var aj, by, ak, bz, al, P, am, bA, an, bB, ao, Q, ap, bC, aq, bD int32
	var ar, R, bE, q, bF, bG, bH, r, as, at, h, s, au, av, t, aw int32
	var ax, ay, u, az, S, T, U, V, aA, bI, aB, bJ, aC, W, bK, aD int32
	var bL, aE, X, bM, aF, bN, aG, c, f, v, w, aH, Y, aI, Z, bO int32
	var bP, aJ, bQ, aK, bR, i, bS, aL, aM, aN, bT, bU, bV, x, aO, aP int32
	var y, aQ, aR, z, aS, aT, aU, bW, aa, bX, bY, bZ, aV, ab, aW, aX int32
	var e, b0, b1, aY, b2, aZ, b3, b4, ac, b5, b6, a0, b7, a1, b8, j int32
	var g, b9, ca, cb, a2, a3, a4, A, ad, cc, cd, ce, a5, a6, cf, cg int32
	var d, a7, a8, a9, ba, ch, ci, bb, bc, ae, bd, be, bf, k, l, n int32
	var bg, B, o, C, bh, bi, bj, bk, D, bl, bm, E, bn, bo, F, bp int32
	var bq, G, br, bs, p int32
	var bt, cj, ck int64
	_, _, _ = bH, bS, bV
	bu = m.G0
	b = bu - 112
	m.G0 = b
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	H = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	cj = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	if l3 == 0 {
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
		goto q
	case 4:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 57887
	bS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	aL = i + 7696
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 1 {
		goto J
	}
	aM = 4
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	if l2 < 1 {
		goto L
	}
	aN = i + 29040
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, i+106044, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aU = m.G1
	Fn2591(m, aU+57785, 998, aU+2886)
	a = m.M
	p = 0
c:
	m.G0 = b + 112
	return p
r:
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto t
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if D == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		p = o
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		p = o
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	p = o
	goto c
a:
	bg = m.G1
	Fn2591(m, bg+57785, k, bg+2886)
	a = m.M
	B = l
	o = 0
	C = n
	goto r
u:
	b0 = m.G5
	if f != b0 {
		j = f
		goto v
	}
	b1 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[155])))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aZ == 0 {
		goto N
	}
	b3 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, e, aY)
	a = m.M
	ac = b3
O:
	b5 = m.G5
	if ac != 0 {
		goto P
	}
	k = 1011
	l = e
	n = b5
	goto a
w:
	if 1073741823 < ab {
		goto x
	}
	aX = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	e = aW
	goto u
Q:
	if Z <= 1073741823 {
		goto R
	}
	e = c
	goto u
y:
	bX = m.G5
	if aa != 0 {
		goto S
	}
	k = 1009
	l = bX
	n = f
	goto a
T:
	bW = m.Env.PyObject_GetAttr(m, w, aJ)
	a = m.M
	aa = bW
	goto y
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
U:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		Z = Y
		goto V
	}
	aI = Y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	Z = aI
V:
	bO = m.G5
	if c != bO {
		goto Q
	}
	bP = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[156])))
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aK == 0 {
		goto T
	}
	bR = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, w, aJ)
	a = m.M
	aa = bR
	goto y
m:
	h = 0
	switch l2 + -1 {
	case 0:
		S = h
		T = h
		U = h
		goto z
	case 1:
		ax = h
		ay = h
		goto A
	case 2:
		av = h
		goto B
	case 3:
		goto W
	default:
		goto G
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
n:
	O = 0
	bw = m.G1
	bx = Fn2694(m, l3, l1+l2<<2, b+64, O, b+96, l2, I, bw+57887, O)
	a = m.M
	if bx < O {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aj != 0 {
		P = aj
		goto X
	}
	by = m.G14
	ak = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ak {
		goto Y
	}
	bz = m.G14
	*(*int32)(unsafe.Add(a, uint32(bz))) = ak + 1
Y:
	al = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	P = al
X:
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if am != 0 {
		Q = am
		goto Z
	}
	bA = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < an {
		goto aa
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = an + 1
aa:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	Q = ao
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ap != 0 {
		R = ap
		goto ab
	}
	bC = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < aq {
		goto ac
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = aq + 1
ac:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	R = ar
ab:
	if l2 != 0 {
		c = R
		f = Q
		v = P
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bE != 0 {
		c = R
		f = Q
		v = P
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 57887
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106664
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, q+106044, b+32)
	a = m.M
	goto e
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto n
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	goto p
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	goto q
z:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if U != 0 {
		W = U
		goto ai
	}
	bI = m.G14
	aB = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aB {
		goto aj
	}
	bJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aB + 1
aj:
	aC = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	W = aC
ai:
	if T != 0 {
		X = T
		goto ak
	}
	bK = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aD {
		goto al
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aD + 1
al:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	X = aE
ak:
	if S != 0 {
		c = S
		f = X
		v = W
		goto d
	}
	bM = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aF {
		goto am
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = aF + 1
am:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	c = aG
	f = X
	v = W
	goto d
A:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = az + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	S = ax
	T = ay
	U = u
	goto z
B:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aw + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	ax = av
	ay = t
	goto A
W:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	av = s
	goto B
H:
	aL = i + 8377
	goto I
J:
	aM = 1
	goto K
L:
	aN = i + 106664
	goto M
S:
	bY = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ab = bZ
	aW = aa
	goto w
R:
	aV = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	ab = aV
	aW = c
	goto w
v:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto aq
	}
	b9 = m.G1
	ca = m.G6
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetString(m, cb, b9+52746)
	a = m.M
	k = 1012
	l = e
	n = j
	goto a
N:
	b4 = m.Env.PyObject_GetAttr(m, e, aY)
	a = m.M
	ac = b4
	goto O
P:
	b6 = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < a0 {
		goto C
	}
	b7 = m.G5
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = a1
	if a1 != 0 {
		goto C
	}
	b8 = m.G5
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
C:
	j = ac
	goto v
aq:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a3 = b + 68
	a4 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[153])))
	ad = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[154])))
	if ad != cc {
		goto as
	}
	a5 = 24
at:
	a6 = *(*int32)(unsafe.Add(a, uint32(A+a5)))
	if a6 == 0 {
		goto D
	}
	cf = m.T0[a6].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, a3, -2147483646, 0)
	a = m.M
	d = cf
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	a9 = 1012
	if d == 0 {
		k = a9
		l = e
		n = j
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bb = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483644), int32(0))
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto l
	}
	ae = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		be = ae
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto l
	}
	be = bd
aw:
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if bb != 0 {
		B = e
		o = bb
		C = j
		goto r
	}
	k = a9
	l = e
	n = j
	goto a
D:
	cg = m.Env.PyObject_VectorcallDict(m, A, a3, int32(-2147483646), int32(0))
	a = m.M
	d = cg
	goto au
as:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	if cd&8 == 0 {
		goto D
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	a5 = ce
	goto at
}
func Fn3394(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, f, k, C, l, n, b, D, E, o, p, q, r, c, s, F int32
	var g, G, H, t, I, h, u, v, d, w, x, y, z, A, B, e int32
	var i int64
	_ = D
	j = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	if k < 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if C != 28 {
		goto c
	}
	l = m.G1
	n = k + -1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159]))) = n
	b = *(*int32)(unsafe.Add(a, uint32(l+931892+n<<2)+724))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	D = m.Env.PyObject_Init(m, b, f)
	a = m.M
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	c = b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
f:
	F = m.G2
	g = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	h = Fn3401(m, G, F+1739, H, c, t, t, I)
	a = m.M
	if h == 0 {
		d = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		e = h
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		A = h
		B = c
		goto d
	}
	e = h
a:
	return e
d:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = A
	goto a
b:
	w = m.G1
	Fn3396(m, w+36514, 31, w+2957)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		e = 0
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	z = 0
	if y != 0 {
		e = z
		goto a
	}
	A = z
	B = d
	goto d
c:
	E = *(*int32)(unsafe.Add(a, uint32(f)+152))
	o = m.T0[E].(func(*base.Module, int32, int32) int32)(m, f, 0)
	a = m.M
	if o != 0 {
		c = o
		goto e
	}
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		d = p
		goto b
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	d = r
	goto b
}
func Fn3671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, h, bo, Q, R, Z, S, aa, bp, bq, ab, br, ac, bs, ad int32
	var l, ae, bt, af, bu, ag, n, ah, bv, ai, bw, aj, o, ak, bx, al int32
	var by, am, p, an, bz, ao, bA, ap, q, aq, bB, ar, bC, as, r, bD int32
	var T, bE, U, at, V, au, bF, s, bG, av, bH, bI, bJ, aw, bK, bL int32
	var bM, f, bN, ax, bO, ay, bP, t, az, bQ, u, bR, bS, bT, d, v int32
	var w, x, y, z, bU, aA, i, g, bV, aB, bW, bX, c, W, aC, X int32
	var bY, e, aD, bZ, b0, aE, aF, aG, aH, aI, aJ, aK, Y, aL, aM, aN int32
	var aO, j, aP, aQ, aR, aS, aT, aU, A, aV, aW, B, aX, aY, C, aZ int32
	var a0, D, a1, a2, E, a3, a4, a5, F, b1, b2, b3, G, a6, a7, H int32
	var a8, a9, I, ba, bb, J, bc, bd, K, be, bf, L, bg, bh, N, bi int32
	var bj, O, bk, bl, bm, k int32
	var P, b4, b5, b6, b7 int64
	_, _ = bT, b3
	bn = m.G0
	b = bn - 144
	m.G0 = b
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	h = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	b4 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 47348
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29040
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, u+106044, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if J == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bc {
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if K == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if L == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if N == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if O == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	bm = m.G1
	Fn3552(m, bm+47318, 218, bm+3459)
	a = m.M
	k = 0
c:
	m.G0 = b + 144
	return k
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a6 {
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a7
	if a7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 47348
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29040
	b1 = m.G16
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, F+106044, b+32)
	a = m.M
	goto e
d:
	bU = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[169])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+116))
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aB == 0 {
		goto E
	}
	bW = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, g, aA)
	a = m.M
	c = bW
F:
	if c == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		X = W
		goto G
	}
	aC = W + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	X = aC
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bY = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[170])))
	if e == 0 {
		goto H
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
I:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[171])))
	aE = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483646), e)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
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
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if aE == 0 {
		goto a
	}
	j = aE
J:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if i == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if A == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B == 0 {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if C == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if D == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if E == 0 {
		k = j
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		k = j
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = j
	goto c
r:
	if l2 != 2 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	bF = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(bF)))
	if s < 1073741824 {
		goto M
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
A:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bI
	bJ = m.G26
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aw {
		goto N
	}
	bK = m.G26
	*(*int32)(unsafe.Add(a, uint32(bK))) = aw + 1
N:
	bL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	bM = m.G14
	f = *(*int32)(unsafe.Add(a, uint32(bM)))
	if f < 1073741824 {
		goto O
	}
	bN = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bN
P:
	bO = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
B:
	t = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	az = m.G5
	bQ = m.G26
	d = az
	v = t
	w = az
	x = bQ
	y = t
	z = t
	goto d
s:
	bp = m.G1
	bq = Fn3650(m, l3, l1+l2<<2, b+64, b+112, l2, Q, bp+47348)
	a = m.M
	if bq < 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ab != 0 {
		l = ab
		goto Q
	}
	br = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ac {
		goto R
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ac + 1
R:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	l = ad
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ae != 0 {
		n = ae
		goto S
	}
	bt = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < af {
		goto T
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = af + 1
T:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	n = ag
S:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ah != 0 {
		o = ah
		goto U
	}
	bv = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ai {
		goto V
	}
	bw = m.G26
	*(*int32)(unsafe.Add(a, uint32(bw))) = ai + 1
V:
	aj = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aj
	o = aj
U:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ak != 0 {
		p = ak
		goto W
	}
	bx = m.G14
	al = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < al {
		goto X
	}
	by = m.G14
	*(*int32)(unsafe.Add(a, uint32(by))) = al + 1
X:
	am = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	p = am
W:
	an = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if an != 0 {
		q = an
		goto Y
	}
	bz = m.G14
	ao = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ao {
		goto Z
	}
	bA = m.G14
	*(*int32)(unsafe.Add(a, uint32(bA))) = ao + 1
Z:
	ap = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	q = ap
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aq != 0 {
		r = aq
		goto aa
	}
	bB = m.G14
	ar = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ar {
		goto ab
	}
	bC = m.G14
	*(*int32)(unsafe.Add(a, uint32(bC))) = ar + 1
ab:
	as = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = as
	r = as
aa:
	if 1 < uint32(l2) {
		d = l
		v = r
		w = n
		x = o
		y = p
		z = q
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bD == 0 {
		a5 = l2
		goto u
	}
	T = l2 + 1
	if T == 2 {
		d = l
		v = r
		w = n
		x = o
		y = p
		z = q
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+112+T<<2)))
	if bE == 0 {
		a5 = T
		goto u
	}
	d = l
	v = r
	w = n
	x = o
	y = p
	z = q
	goto d
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	goto s
C:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Z {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Z + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	goto t
M:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	if s == 1073741823 {
		goto A
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = s + 2
	goto A
ae:
	ay = m.G14
	*(*int32)(unsafe.Add(a, uint32(ay))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	if 1073741821 < f {
		goto B
	}
	bP = m.G14
	*(*int32)(unsafe.Add(a, uint32(bP))) = f + 3
	goto B
O:
	ax = m.G14
	*(*int32)(unsafe.Add(a, uint32(ax))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	if f != 1073741823 {
		goto ae
	}
	goto P
E:
	bX = m.Env.PyObject_GetAttr(m, g, aA)
	a = m.M
	c = bX
	goto F
a:
	aO = m.G1
	Fn3552(m, aO+47318, 234, aO+3459)
	a = m.M
	j = 0
	goto J
H:
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		aM = Y
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL
af:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bH, b, bI, T, U, al, bJ, bK, r, J, bL, bM, bN, K, am int32
	var s, an, c, ao, L, bO, bP, bQ, ap, aq, ar, bR, bS, as, at, N int32
	var au, bT, av, aw, ax, d, V, ay, az, i, h, f, bU, bV, aA, bW int32
	var W, aB, X, aC, Y, aD, Z, aE, aF, bX, bY, bZ, aG, aH, aI, aJ int32
	var e, A, aK, aL, aM, b0, aa, b1, B, aN, aO, b2, b3, b4, aP, j int32
	var b5, b6, ab, ac, aQ, aR, aS, aT, C, aU, x, aV, aW, g, aX, aY int32
	var aZ, a0, ad, a1, a2, a3, a4, a5, b7, a6, b8, ae, b9, D, a7, a8 int32
	var ca, cb, cc, a9, k, cd, ce, af, ag, ba, bb, bc, bd, be, E, bf int32
	var y, bg, z, bh, bi, bj, bk, bl, cf, bm, bn, bo, O, bp, cg, ch int32
	var ci, ah, ai, bq, br, bs, bt, l, n, t, o, p, bu, bv, bw, bx int32
	var F, G, H, by, cj, aj, P, Q, R, bz, u, v, w, bA, bB, bC int32
	var bD, q, S, bE, bF, bG, I int32
	var ck int64
	_, _ = bN, bQ
	ak = 0
	bH = m.G0
	b = bH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	bI = m.G1
	ck = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	if l3 == ak {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto a
	}
	if T == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 21306
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 106664
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, L+106044, b)
	a = m.M
a:
	bG = m.G1
	Fn4659(m, bG+21279, 227, bG+1823)
	a = m.M
	I = 0
c:
	m.G0 = b + 64
	return I
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S == 0 {
		I = q
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		I = q
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		I = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = q
	goto c
J:
	ar = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bR = m.G11
	if ar == bR {
		goto K
	}
	bS = m.G13
	if ar != bS {
		goto L
	}
K:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		at = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
	at = 0
M:
	ax = 0
	d = s
	V = at
N:
	ay = b + 60
	az = 0
	i = ax
	h = az
	f = az
d:
	if V != 0 {
		goto O
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G11
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bU != bV {
		goto P
	}
	if aA <= i {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bW+i<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if aB < 1073741824 {
		Y = W
		aD = aB
		goto r
	}
	Z = W
s:
	e = Z
	A = i + 1
Q:
	if h == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	aM = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[173])))
	aa = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[174])))
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b0, aa, b1)
	a = m.M
	if B == 0 {
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		j = B
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aN + 1
	j = B
t:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b6 = m.G32
	if b5 == b6 {
		goto S
	}
	C = j
	aU = -2147483647
	x = 0
	aV = ay
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aW = 0
	g = Fn4655(m, C, aV, aU, aW)
	a = m.M
	if x == aW {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto u
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	ad = 0
	if g != 0 {
		goto U
	}
	l = ad
	n = e
	t = d
	o = 230
	p = f
f:
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bu {
		goto v
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if l == 0 {
		F = n
		G = o
		H = p
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		F = n
		G = o
		H = p
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		F = n
		G = o
		H = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	F = n
	G = o
	H = p
g:
	by = m.G1
	Fn4659(m, by+21279, G, by+1823)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = cj
	P = 0
	Q = F
	R = H
V:
	if 1073741823 < aj {
		u = P
		v = Q
		w = R
		goto j
	}
	bz = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		u = P
		v = Q
		w = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = P
	v = Q
	w = R
j:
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
	if w == 0 {
		q = u
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		q = u
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		q = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = u
	goto b
W:
	if r == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
l:
	an = 0
	c = m.Env.PyList_New(m, an)
	a = m.M
	if c != 0 {
		goto J
	}
	ao = m.G1
	Fn4659(m, ao+21279, 228, ao+1823)
	a = m.M
	q = an
	goto b
p:
	if l2 != 1 {
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	s = K
	goto l
q:
	bJ = m.G1
	bK = Fn4926(m, l3, l1+l2<<2, b+56, b+52, l2, T, bJ+21306)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bK < 0 {
		goto W
	}
	if l2 != 0 {
		s = r
		goto l
	}
	if r != 0 {
		s = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 21306
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 106664
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, J+106044, b+32)
	a = m.M
	goto a
H:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	goto q
w:
	l = 0
	n = bq
	t = br
	o = bs
	p = bt
	goto f
L:
	N = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if N == 0 {
		au = 0
		F = au
		G = 229
		H = au
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if av != 0 {
		ax = -1
		d = N
		V = av
		goto N
	}
	aw = 0
	bq = aw
	br = N
	bs = 229
	bt = aw
	goto w
x:
	l = 0
	n = e
	t = d
	o = 230
	p = f
	goto f
m:
	l = ah
	n = e
	t = d
	o = ai
	p = g
	goto f
y:
	ah = ad
	ai = 231
	goto m
Z:
	l = ad
	n = e
	t = d
	o = 233
	p = ci
	goto f
e:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI <= 1073741823 {
		goto aa
	}
	u = c
	v = h
	w = f
	goto j
O:
	aE = m.T0[V].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aE != 0 {
		e = aE
		A = i
		goto Q
	}
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto e
	}
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = Fn4694(m, aF, bY)
	a = m.M
	if bZ != 0 {
		goto ab
	}
	bq = h
	br = d
	bs = 229
	bt = f
	goto w
r:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD + 1
	Z = Y
	goto s
P:
	if aA <= i {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aC {
		Z = X
		goto s
	}
	Y = X
	aD = aC
	goto r
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aa:
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	aj = aJ
	P = c
	Q = h
	R = f
	goto V
R:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto ac
	}
	b2 = m.G20
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aO, b3)
	a = m.M
	if b4 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aP = Fn4666(m, aa)
	a = m.M
	if aP == 0 {
		goto x
	}
	j = aP
	goto t
S:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
ad:
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR + 1
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	C = ab
	aU = 2
	x = ac
	aV = b + 56
	goto T
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
af:
	if f == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	b7 = m.G5
	if g == b7 {
		goto ag
	}
	a6 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[173])))
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[175])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, b8, ae, b9)
	a = m.M
	if D == 0 {
		goto ah
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		k = D
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a7 + 1
	k = D
C:
	cd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ce = m.G32
	if cd == ce {
		goto ai
	}
	be = -2147483647
	E = k
	bf = ay
	y = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	bg = 0
	z = Fn4655(m, E, bf, be, bg)
	a = m.M
	if y == bg {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	bl = 231
	if z != 0 {
		goto ak
	}
	ah = 0
	ai = bl
	goto m
E:
	ch = m.Env.PyList_Append(m, c, e)
	a = m.M
	ci = m.G5
	if ch != -1 {
		i = A
		h = e
		f = g
		goto d
	}
	goto Z
F:
	i = A
	h = e
	f = g
	goto d
ag:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bo <= O {
		goto E
	}
	if O <= bo>>1 {
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O + 1
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cg+O<<2))) = e
	goto F
ah:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto am
	}
	ca = m.G20
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, a8, cb)
	a = m.M
	if cc == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	a9 = Fn4666(m, ae)
	a = m.M
	if a9 == 0 {
		goto y
	}
	k = a9
	goto C
ai:
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ba {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ba + 1
an:
	bb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bb + 1
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	be = 2
	E = af
	bf = b + 56
	y = ag
	goto aj
ak:
	cf = m.Env.PyList_Extend(m, c, z)
	a = m.M
	if cf == -1 {
		ah = z
		ai = bl
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		i = A
		h = e
		f = g
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		i = A
		h = e
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto F
}
func Fn5139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bH, b, bI, Q, R, aj, bJ, bK, o, B, bL, bM, bN, C, ak int32
	var d, al, am, bO, S, bP, u, an, D, bQ, bR, bS, ao, ap, aq, bT int32
	var bU, bV, ar, T, as, f, bW, bX, E, F, at, au, av, aw, ax, v int32
	var r, ay, bY, c, az, aA, aB, aC, aD, aE, aF, aG, aH, bZ, aI, b0 int32
	var b1, b2, aJ, b3, b4, aK, b5, aL, aM, aN, aO, p, aP, aQ, aR, b6 int32
	var b7, U, V, aS, aT, b8, G, H, w, W, X, g, aU, aV, s, h int32
	var i, b9, x, aW, aX, e, aY, aZ, a0, a1, a2, a3, a4, ca, cb, cc int32
	var cd, j, q, a5, t, a6, a7, a8, a9, ba, ce, bb, bc, bd, be, bf int32
	var bg, bh, bi, Y, Z, bj, bk, bl, bm, bn, bo, bp, aa, ab, ac, ad int32
	var y, ae, af, I, bq, z, J, br, bs, K, bt, bu, bv, bw, bx, by int32
	var bz, cf, ag, ah, L, N, O, bA, k, l, n, bB, bC, bD, bE, P int32
	var bF, bG, A int32
	var cg int64
	_, _, _ = bN, bS, b2
	ai = 0
	bH = m.G0
	b = bH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	bI = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	if l3 == ai {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D + 26164
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D + 106664
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, D+106044, b+16)
	a = m.M
a:
	as = m.G1
	Fn5071(m, as+26147, 115, as+1482)
	a = m.M
	A = 0
c:
	m.G0 = b + 96
	return A
b:
	if l == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bB {
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		A = k
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		A = k
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		A = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	A = k
	goto c
s:
	if 1073741823 < ah {
		k = L
		l = N
		n = O
		goto b
	}
	bA = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bA
	if bA != 0 {
		k = L
		l = N
		n = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	k = L
	l = N
	n = O
	goto b
t:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J == 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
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
	if z == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	bz = m.G1
	Fn5071(m, bz+26147, bq, bz+1482)
	a = m.M
	if I != 0 {
		goto O
	}
	k = 0
	l = ae
	n = af
	goto b
k:
	ad = 0
	y = ad
	ae = aa
	af = ad
	I = ab
	bq = ac
	z = ad
	goto t
P:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	bZ = m.G5
	if d != bZ {
		goto Q
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI + 21148
	b0 = m.G4
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, aI+106304, b)
	a = m.M
	aQ = aH
R:
	aa = aQ
	ab = c
	ac = 121
	goto k
u:
	aa = 0
	ab = aF
	ac = aG
	goto k
v:
	aF = aE
	aG = 118
	goto u
w:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bX = m.G32
	if bW == bX {
		goto S
	}
	ax = b + 76
	v = f
	r = 0
	ay = -2147483647
T:
	bY = m.G13
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	c = Fn5078(m, v, ax, ay)
	a = m.M
	if r == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if c != 0 {
		goto P
	}
	aE = aB
	goto v
U:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto y
	}
	bT = m.G20
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aq, bU)
	a = m.M
	if bV != 0 {
		goto V
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	aE = ar
	goto v
W:
	if o == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
m:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	am = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[177])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[178])))
	bP = *(*int32)(unsafe.Add(a, uint32(S)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bO, S, bP)
	a = m.M
	if u == al {
		goto U
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	f = u
	goto w
q:
	if l2 != 1 {
		goto N
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ak + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	d = C
	goto m
r:
	bJ = m.G1
	bK = Fn5123(m, l3, l1+l2<<2, b+72, b+68, l2, Q, bJ+26164)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bK < 0 {
		goto W
	}
	if l2 != 0 {
		d = o
		goto m
	}
	if o != 0 {
		d = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B + 26164
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B + 106664
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, B+106044, b+48)
	a = m.M
	goto a
M:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto r
y:
	T = Fn5086(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	if T != 0 {
		f = T
		goto w
	}
	aF = 0
	aG = 118
	goto u
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
S:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = at + 1
aa:
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = au + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ax = b + 72
	v = F
	r = E
	ay = 2
	goto T
A:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	h = s
	i = s
ac:
	b9 = Fn5140(m, g, aU, b+84, b+88, b+92, aV)
	a = m.M
	switch b9 + 1 {
	case 0:
		bj = 0
		bk = h
		bl = i
		bm = 121
		bn = s
		goto ad
	case 1:
		goto ae
	default:
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if h == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if i == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a0 + 1
af:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	if a3 == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if a4 == 0 {
		goto B
	}
	ca = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	j = ca
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	if j == 0 {
		goto D
	}
	q = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if q == 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a5 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = x
	t = m.Env.PyNumber_InPlaceAdd(m, j, q)
	a = m.M
	if t == 0 {
		Y = q
		Z = s
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	ba = 0
	ce = m.Env.PyObject_SetItem(m, c, e, t)
	a = m.M
	if ba <= ce {
		goto ah
	}
	Y = ba
	Z = t
E:
	bj = Y
	bk = x
	bl = e
	bm = 122
	bn = Z
ad:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	y = bj
	ae = bk
	af = bl
	I = c
	bq = bm
	z = bn
	goto t
I:
	g = p
	aU = 0
	aV = aO
	goto A
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	if w != 0 {
		g = w
		aU = W
		aV = X
		goto A
	}
	aa = 0
	ab = c
	ac = 121
	goto k
d:
	w = G
	W = H
	X = 0
	goto p
ai:
	b8 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	G = b8
	H = 0
	goto d
aj:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b6 = m.G13
	if aR == b6 {
		goto I
	}
	b7 = m.G11
	if aR == b7 {
		goto I
	}
	U = m.Env.PyObject_GetIter(m, p)
	a = m.M
	V = 0
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		G = U
		H = V
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		G = U
		H = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	G = U
	H = V
	goto d
Q:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = m.G9
	b4 = m.G1
	if aJ == b3 {
		goto ak
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[179])))
	b5 = m.G10
	if aJ != b5 {
		goto al
	}
ak:
	aL = m.Env.PyDict_Size(m, d)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		w = d
		W = aL
		X = 1
		goto p
	}
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM + aN
	w = d
	W = aL
	X = aN
	goto p
al:
	if aK == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	aO = 0
	p = m.Env.PyObject_VectorcallMethod(m, aK, b+72, int32(-2147483647), aO)
	a = m.M
	if p != 0 {
		goto aj
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = aP
	goto R
D:
	Y = 0
	Z = s
	goto E
ae:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh <= 1073741823 {
		goto am
	}
	k = c
	l = h
	n = i
	goto b
B:
	if a2 == 0 {
		goto an
	}
	cb = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if cb != 0 {
		cc = Fn5141(m, c, e)
		a = m.M
		j = cc
		goto C
	}
an:
	cd = Fn5142(m, c, e)
	a = m.M
	j = cd
	goto C
ah:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto K
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	h = x
	i = e
	goto ac
am:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	ag = c
	ah = bi
	L = c
	N = h
	O = i
	goto s
O:
	cf = *(*int32)(unsafe.Add(a, uint32(I)))
	ag = I
	ah = cf
	L = 0
	N = ae
	O = af
	goto s
}
func Fn6450(m *base.Module, l0 int32) {
	a := m.M
	var bs, bt, bu, bv, bw, bx, by, b, U, V, c, W, X, d, Y, Z int32
	var e, aa, ab, f, ac, ad, g, ae, af, h, ag, ah, i, ai, aj, j int32
	var ak, al, k, am, an, l, ao, ap, n, aq, ar, o, as, at, p, au int32
	var av, q, aw, ax, r, ay, az, s, aA, aB, t, aC, aD, u, aE, aF int32
	var v, aG, aH, w, aI, aJ, x, aK, aL, y, aM, aN, z, aO, aP, A int32
	var aQ, aR, B, aS, aT, C, aU, aV, D, aW, aX, E, aY, aZ, F, a0 int32
	var a1, G, a2, a3, H, a4, a5, I, a6, a7, J, a8, a9, K, ba, bb int32
	var L, bc, bd, N, be, bf, O, bg, bh, P, bi, bj, Q, bk, bl, R int32
	var bm, bn, S, bo, bp, bz, bq, T, bA, br, bB int32
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+196))
	if bt == 0 {
		goto a
	}
	bu = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if bu != 0 {
		goto a
	}
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+24))
	if bx != bv+3428 {
		goto a
	}
	by = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if by != 0 {
		goto R
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto I
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if K == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto J
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if N == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < be {
		goto L
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bf
	if bf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if O == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto M
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	if bh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if P == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto N
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bj
	if bj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if Q == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bk {
		goto O
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bl
	if bl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if R == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		goto P
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bn
	if bn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if S == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bo {
		goto Q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	if bp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	bz = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[180])))
	if 7 < T {
		goto S
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if bA != 176 {
		goto S
	}
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[180]))) = T + 1
	*(*int32)(unsafe.Add(a, uint32(br+957284+T<<2)+uint32(_consts[181]))) = l0
	return
R:
	return
S:
	bB = *(*int32)(unsafe.Add(a, uint32(bq)+160))
	m.T0[bB].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto R
}
func Fn6619(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, D, E, by, F, G, c, H, I, bz, J, K, d, L, N, bA int32
	var O, P, e, Q, R, bB, S, T, f, U, V, bC, W, X, g, Y int32
	var Z, bD, aa, ab, h, ac, ad, bE, ae, af, i, ag, ah, bF, ai, aj int32
	var j, ak, al, bG, am, an, k, ao, ap, bH, aq, ar, l, as, at, bI int32
	var au, av, n, aw, ax, bJ, ay, az, o, aA, aB, bK, aC, aD, p, aE int32
	var aF, bL, aG, aH, q, aI, aJ, bM, aK, aL, r, aM, aN, bN, aO, aP int32
	var s, aQ, aR, bO, aS, aT, t, aU, aV, bP, aW, aX, u, aY, aZ, bQ int32
	var a0, a1, v, a2, a3, bR, a4, a5, w, a6, a7, bS, a8, a9, x, ba int32
	var bb, bT, bc, bd, y, be, bf, bU, bg, bh, z, bi, bj, bV, bk, bl int32
	var A, bm, bn, bW, bo, bp, B, bq, br, bX, bs, bt, C, bu, bv, bY int32
	var bw, bx int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
	} else {
		by = m.G5
		*(*int32)(unsafe.Add(a, uint32(by))) = E + 1
	}
	if b == 0 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = G
			if G != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
	} else {
		bz = m.G5
		*(*int32)(unsafe.Add(a, uint32(bz))) = I + 1
	}
	if c == 0 {
	} else {
		J = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < J {
		} else {
			K = J + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = K
			if K != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
	} else {
		bA = m.G5
		*(*int32)(unsafe.Add(a, uint32(bA))) = N + 1
	}
	if d == 0 {
	} else {
		O = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < O {
		} else {
			P = O + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = P
			if P != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
	} else {
		bB = m.G5
		*(*int32)(unsafe.Add(a, uint32(bB))) = R + 1
	}
	if e == 0 {
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < S {
		} else {
			T = S + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = T
			if T != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
	} else {
		bC = m.G5
		*(*int32)(unsafe.Add(a, uint32(bC))) = V + 1
	}
	if f == 0 {
	} else {
		W = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < W {
		} else {
			X = W + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = X
			if X != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
	} else {
		bD = m.G5
		*(*int32)(unsafe.Add(a, uint32(bD))) = Z + 1
	}
	if g == 0 {
	} else {
		aa = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < aa {
		} else {
			ab = aa + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = ab
			if ab != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
	} else {
		bE = m.G5
		*(*int32)(unsafe.Add(a, uint32(bE))) = ad + 1
	}
	if h == 0 {
	} else {
		ae = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < ae {
		} else {
			af = ae + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = af
			if af != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
	} else {
		bF = m.G5
		*(*int32)(unsafe.Add(a, uint32(bF))) = ah + 1
	}
	if i == 0 {
	} else {
		ai = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ai {
		} else {
			aj = ai + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = aj
			if aj != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
	} else {
		bG = m.G5
		*(*int32)(unsafe.Add(a, uint32(bG))) = al + 1
	}
	if j == 0 {
	} else {
		am = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < am {
		} else {
			an = am + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = an
			if an != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
	} else {
		bH = m.G5
		*(*int32)(unsafe.Add(a, uint32(bH))) = ap + 1
	}
	if k == 0 {
	} else {
		aq = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < aq {
		} else {
			ar = aq + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ar
			if ar != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
	} else {
		bI = m.G5
		*(*int32)(unsafe.Add(a, uint32(bI))) = at + 1
	}
	if l == 0 {
	} else {
		au = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < au {
		} else {
			av = au + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = av
			if av != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
	} else {
		bJ = m.G5
		*(*int32)(unsafe.Add(a, uint32(bJ))) = ax + 1
	}
	if n == 0 {
	} else {
		ay = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ay {
		} else {
			az = ay + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = az
			if az != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
	} else {
		bK = m.G5
		*(*int32)(unsafe.Add(a, uint32(bK))) = aB + 1
	}
	if o == 0 {
	} else {
		aC = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aC {
		} else {
			aD = aC + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aD
			if aD != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
	} else {
		bL = m.G5
		*(*int32)(unsafe.Add(a, uint32(bL))) = aF + 1
	}
	if p == 0 {
	} else {
		aG = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aG {
		} else {
			aH = aG + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aH
			if aH != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
	} else {
		bM = m.G5
		*(*int32)(unsafe.Add(a, uint32(bM))) = aJ + 1
	}
	if q == 0 {
	} else {
		aK = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aK {
		} else {
			aL = aK + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aL
			if aL != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
	} else {
		bN = m.G5
		*(*int32)(unsafe.Add(a, uint32(bN))) = aN + 1
	}
	if r == 0 {
	} else {
		aO = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aO {
		} else {
			aP = aO + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aP
			if aP != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
	} else {
		bO = m.G5
		*(*int32)(unsafe.Add(a, uint32(bO))) = aR + 1
	}
	if s == 0 {
	} else {
		aS = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < aS {
		} else {
			aT = aS + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = aT
			if aT != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
	} else {
		bP = m.G5
		*(*int32)(unsafe.Add(a, uint32(bP))) = aV + 1
	}
	if t == 0 {
	} else {
		aW = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < aW {
		} else {
			aX = aW + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = aX
			if aX != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
	} else {
		bQ = m.G5
		*(*int32)(unsafe.Add(a, uint32(bQ))) = aZ + 1
	}
	if u == 0 {
	} else {
		a0 = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < a0 {
		} else {
			a1 = a0 + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = a1
			if a1 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
	} else {
		bR = m.G5
		*(*int32)(unsafe.Add(a, uint32(bR))) = a3 + 1
	}
	if v == 0 {
	} else {
		a4 = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < a4 {
		} else {
			a5 = a4 + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = a5
			if a5 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
	} else {
		bS = m.G5
		*(*int32)(unsafe.Add(a, uint32(bS))) = a7 + 1
	}
	if w == 0 {
	} else {
		a8 = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < a8 {
		} else {
			a9 = a8 + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = a9
			if a9 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, w)
				a = m.M
			}
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
	} else {
		bT = m.G5
		*(*int32)(unsafe.Add(a, uint32(bT))) = bb + 1
	}
	if x == 0 {
	} else {
		bc = *(*int32)(unsafe.Add(a, uint32(x)))
		if 1073741823 < bc {
		} else {
			bd = bc + -1
			*(*int32)(unsafe.Add(a, uint32(x))) = bd
			if bd != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, x)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
	} else {
		bU = m.G5
		*(*int32)(unsafe.Add(a, uint32(bU))) = bf + 1
	}
	if y == 0 {
	} else {
		bg = *(*int32)(unsafe.Add(a, uint32(y)))
		if 1073741823 < bg {
		} else {
			bh = bg + -1
			*(*int32)(unsafe.Add(a, uint32(y))) = bh
			if bh != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, y)
				a = m.M
			}
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
	} else {
		bV = m.G5
		*(*int32)(unsafe.Add(a, uint32(bV))) = bj + 1
	}
	if z == 0 {
	} else {
		bk = *(*int32)(unsafe.Add(a, uint32(z)))
		if 1073741823 < bk {
		} else {
			bl = bk + -1
			*(*int32)(unsafe.Add(a, uint32(z))) = bl
			if bl != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, z)
				a = m.M
			}
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
	} else {
		bW = m.G5
		*(*int32)(unsafe.Add(a, uint32(bW))) = bn + 1
	}
	if A == 0 {
	} else {
		bo = *(*int32)(unsafe.Add(a, uint32(A)))
		if 1073741823 < bo {
		} else {
			bp = bo + -1
			*(*int32)(unsafe.Add(a, uint32(A))) = bp
			if bp != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, A)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
	} else {
		bX = m.G5
		*(*int32)(unsafe.Add(a, uint32(bX))) = br + 1
	}
	if B == 0 {
	} else {
		bs = *(*int32)(unsafe.Add(a, uint32(B)))
		if 1073741823 < bs {
		} else {
			bt = bs + -1
			*(*int32)(unsafe.Add(a, uint32(B))) = bt
			if bt != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, B)
				a = m.M
			}
		}
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < bv {
	} else {
		bY = m.G5
		*(*int32)(unsafe.Add(a, uint32(bY))) = bv + 1
	}
	if C == 0 {
	} else {
		bw = *(*int32)(unsafe.Add(a, uint32(C)))
		if 1073741823 < bw {
		} else {
			bx = bw + -1
			*(*int32)(unsafe.Add(a, uint32(C))) = bx
			if bx != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, C)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bm, b, G, H, I, U, J, V, K, bn, bo, W, bp, r, X int32
	var Y, bq, L, br, N, bs, bt, bu, bv, s, bw, bx, by, Z, t, bz int32
	var bA, bB, aa, ab, bC, ac, bD, O, bE, ad, bF, bG, c, ae, bH, P int32
	var bI, j, af, ag, bJ, bK, bL, ah, e, bM, bN, Q, R, ai, aj, ak int32
	var al, h, f, am, an, bO, g, ao, d, ap, aq, ar, as, at, au, av int32
	var aw, ax, bP, bQ, ay, u, az, bR, aA, bS, bT, bU, S, v, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, k, l, n, o int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, p, aX, i, w, aY, aZ, x, a0 int32
	var a1, y, a2, a3, z, a4, a5, A, a6, a7, a8, a9, bV, bW, bX, bY int32
	var bZ, B, ba, bb, C, bc, bd, D, be, bf, E, bg, bh, F, bi, bj int32
	var bk, q int32
	var bl, b0, b1, b2 int64
	_, _, _, _ = bv, by, bB, bZ
	T = 0
	bm = m.G0
	b = bm - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bl
	G = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	if l3 == T {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s + 61946
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s + 29040
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, s+106044, b+16)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if C == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if D == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if E == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if F == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bk = m.G1
	Fn6255(m, bk+61910, 2499, bk+2714)
	a = m.M
	q = 0
c:
	m.G0 = b + 160
	return q
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aa != 0 {
		goto I
	}
	a8 = b + 96 | 8
J:
	a9 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(a8)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9 + 61946
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, a9+96156, b+48)
	a = m.M
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t + 61946
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t + 29040
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, t+106044, b+64)
	a = m.M
	goto a
r:
	if l2 != 2 {
		goto H
	}
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 61946
	bs = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, N+96156, b)
	a = m.M
	goto a
s:
	K = 0
	bn = m.G1
	bo = Fn6687(m, l3, l1+l2<<2, b+96, K, b+128, l2, H, bn+61946, K)
	a = m.M
	if bo < K {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if W != 0 {
		Y = W
		goto K
	}
	bp = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[186])))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	Y = r
K:
	if 2 <= uint32(l2) {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if bq == 0 {
		Z = l2
		goto u
	}
	L = l2 + 1
	if L == 2 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+128+L<<2)))
	if br != 0 {
		goto j
	}
	Z = L
	goto u
t:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	goto s
G:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	goto t
I:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ab == 0 {
		a8 = b + 96 | 12
		goto J
	}
	bC = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[187])))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ad == 0 {
		goto O
	}
	bF = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, O, ac)
	a = m.M
	c = bF
P:
	if c != 0 {
		goto Q
	}
	p = 2507
d:
	aX = m.G1
	Fn6255(m, aX+61910, p, aX+2714)
	a = m.M
	i = 0
v:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if x == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if z == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if A == 0 {
		q = i
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		q = i
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		q = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = i
	goto c
O:
	bG = m.Env.PyObject_GetAttr(m, O, ac)
	a = m.M
	c = bG
	goto P
Q:
	ae = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[188])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[189])))
	bI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bH, P, bI)
	a = m.M
	if j == 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		e = j
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = af + 1
	e = j
w:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bN = m.G32
	if bM == bN {
		goto S
	}
	h = e
	f = 0
	am = b + 96 | 4
	an = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	bO = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[190])))
	if g == 0 {
		aw = h
		ax = f
		goto U
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
V:
	d = m.Env.PyObject_Vectorcall(m, h, am, an, g)
	a = m.M
	if f == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto x
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto y
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if d != 0 {
		goto W
	}
	av = 0
	aw = av
	ax = av
U:
	aM = 2508
	aN = aw
	aO = ax
X:
	k = aM
	l = aN
	n = 0
	o = aO
Y:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if n == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if o == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if l == 0 {
		p = k
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		p = k
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		p = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = k
	goto d
A:
	aL = 0
	aM = 2508
	aN = aL
	aO = aL
	goto X
R:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto Z
	}
	bJ = m.G20
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, ag, bK)
	a = m.M
	if bL == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ah = Fn6258(m, P)
	a = m.M
	if ah == 0 {
		goto A
	}
	e = ah
	goto w
S:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto B
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	h = Q
	f = R
	am = b + 96
	an = 2
	goto T
W:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G11
	if bP != bQ {
		goto ac
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay <= u {
		goto C
	}
	if u <= ay>>1 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 1
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bR+u<<2))) = d
e:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto D
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto E
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		i = aH
		goto v
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	i = aJ
	goto v
F:
	k = 2507
	l = 0
	n = d
	o = aK
	goto Y
ac:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	S = 0
	v = m.Env.PyObject_VectorcallMethod(m, bU, b+96, int32(-2147483646), S)
	a = m.M
	if v == S {
		aK = S
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
C:
	aA = 0
	bS = m.Env.PyList_Append(m, c, d)
	a = m.M
	if aA <= bS {
		goto e
	}
	aK = aA
	goto F
}
func Fn8484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, b, Z, bq, y, aa, K, ab, L, ac, br, bs, N, ad, O, ae int32
	var z, bt, bu, bv, bw, bx, af, P, Q, ag, by, ah, ai, R, o, p int32
	var bz, bA, bB, bC, aj, c, j, ak, al, am, bD, S, bE, r, an, ao int32
	var bF, bG, bH, ap, f, bI, aq, bJ, ar, bK, bL, d, A, as, at, bM int32
	var bN, g, au, T, av, aw, ax, ay, az, aA, bO, U, bP, s, aB, aC int32
	var bQ, bR, bS, aD, aE, aF, h, bT, aG, bU, aH, bV, bW, e, B, aI int32
	var aJ, bX, bY, C, aK, V, aL, aM, aN, aO, aP, aQ, bZ, W, b0, t int32
	var aR, aS, b1, b2, b3, aT, i, b4, b5, X, Y, aU, aV, aW, aX, u int32
	var aY, q, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, k, l int32
	var n, bb, D, v, E, bc, bd, be, bf, F, bg, bh, G, bi, bj, w int32
	var H, b6, b7, b8, I, bk, bl, J, bm, bn, bo, x int32
	var b9 int64
	_, _ = bv, b8
	bp = m.G0
	b = bp - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	b9 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto n
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto o
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 57240
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 29040
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+106044, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	bo = m.G1
	Fn8409(m, bo+57219, 22, bo+2696)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 57240
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 29040
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, H+106044, b+32)
	a = m.M
	goto c
H:
	w = o + 2
	goto b
I:
	w = o + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
J:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
K:
	am = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[194])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[195])))
	bE = *(*int32)(unsafe.Add(a, uint32(S)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bD, S, bE)
	a = m.M
	if r == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		f = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	f = r
p:
	bI = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[196])))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ar == 0 {
		goto M
	}
	bK = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, f, aq)
	a = m.M
	d = bK
N:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto O
	}
	if 1073741823 < A {
		goto q
	}
	as = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	g = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto i
	}
	T = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		aw = T
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto i
	}
	aw = av
Q:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if g == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	aA = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[194])))
	U = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[195])))
	bP = *(*int32)(unsafe.Add(a, uint32(U)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bO, U, bP)
	a = m.M
	if s == 0 {
		goto R
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		h = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + 1
	h = s
s:
	bT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[196])))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aH == 0 {
		goto S
	}
	bV = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, h, aG)
	a = m.M
	e = bV
T:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto U
	}
	if 1073741823 < B {
		goto t
	}
	aI = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	C = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto j
	}
	V = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		aM = V
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL
W:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if C != 0 {
		goto X
	}
	k = 38
	l = g
	n = c
a:
	bb = m.G1
	Fn8409(m, bb+57219, k, bb+2696)
	a = m.M
	D = l
	v = 0
	E = n
Y:
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto u
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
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
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto k
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		x = v
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		x = v
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		x = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = v
	goto e
w:
	af = (2 - l2) & 3
	if af == 0 {
		R = l2
		goto Z
	}
	P = l2
	Q = b + 56 + l2<<2
	ag = af
aa:
	by = *(*int32)(unsafe.Add(a, uint32(Q)))
	if by == 0 {
		w = P
		goto b
	}
	ah = P + 1
	ai = ag + -1
	if ai != 0 {
		P = ah
		Q = Q + 4
		ag = ai
		goto aa
	}
	R = ah
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = R
	p = b + 56 + R<<2
ab:
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if bz == 0 {
		w = o
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bA != 0 {
		goto ac
	}
	w = o + 1
	goto b
E:
	bw = m.G1
	bx = Fn8485(m, l3, aa, b+64, b+56, l2, y, bw+57240)
	a = m.M
	if bx < 0 {
		goto c
	}
	goto w
n:
	if l2 != 2 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto f
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	br = m.G1
	bs = Fn8485(m, l3, aa, b+64, b+56, l2, y, br+57240)
	a = m.M
	if bs < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
F:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto o
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bB == 0 {
		goto H
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bC == 0 {
		goto I
	}
	aj = o + 4
	if aj != 2 {
		o = aj
		p = p + 16
		goto ab
	}
	goto f
x:
	k = ba
	l = j
	n = c
	goto a
g:
	ba = 37
	goto x
L:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto ah
	}
	bF = m.G20
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, ao, bG)
	a = m.M
	if bH == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	ap = Fn8415(m, S)
	a = m.M
	if ap == 0 {
		goto g
	}
	f = ap
	goto p
M:
	bL = m.Env.PyObject_GetAttr(m, f, aq)
	a = m.M
	d = bL
	goto N
l:
	k = 39
	l = g
	n = C
	goto a
y:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	k = a7
	l = a8
	n = c
	goto a
O:
	if 1073741823 < A {
		goto g
	}
	aE = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	aF = 37
	if aE == 0 {
		a7 = aF
		a8 = j
		a9 = f
		goto y
	}
	ba = aF
	goto x
R:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto z
	}
	bQ = m.G20
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aC, bR)
	a = m.M
	if bS != 0 {
		goto ai
	}
	k = 38
	l = g
	n = c
	goto a
z:
	aD = Fn8415(m, U)
	a = m.M
	if aD != 0 {
		h = aD
		goto s
	}
	k = 38
	l = g
	n = c
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
S:
	bW = m.Env.PyObject_GetAttr(m, h, aG)
	a = m.M
	e = bW
	goto T
U:
	if B <= 1073741823 {
		goto aj
	}
	k = 38
	l = g
	n = c
	goto a
X:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aQ = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[194])))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[198])))
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, W, b0)
	a = m.M
	if t == 0 {
		goto ak
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		i = t
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aR + 1
	i = t
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b5 = m.G32
	if b4 == b5 {
		goto al
	}
	u = i
	aY = b + 68
	q = 0
	aZ = -2147483646
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	a0 = Fn8408(m, u, aY, aZ)
	a = m.M
	if q == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if a0 == 0 {
		goto l
	}
	D = g
	v = a0
	E = C
	goto Y
ak:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto an
	}
	b1 = m.G20
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aS, b2)
	a = m.M
	if b3 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aT = Fn8415(m, W)
	a = m.M
	if aT == 0 {
		goto l
	}
	i = aT
	goto B
al:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aU {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + 1
ao:
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aV + 1
ap:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	u = X
	aY = b + 64
	q = Y
	aZ = 3
	goto am
aj:
	a5 = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	a6 = 38
	if a5 != 0 {
		k = a6
		l = g
		n = c
		goto a
	}
	a7 = a6
	a8 = g
	a9 = h
	goto y
}
func Fn9495(m *base.Module) int32 {
	a := m.M
	var ae, b, C, c, d, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, D, r, aw, ax, ay, az, aA, aB, E, k int32
	var aC, aD, aE, aF, aG, aH, aI, F, l, aJ, aK, aL, aM, aN, aO, aP int32
	var G, s, aQ, aR, aS, aT, aU, aV, H, n, aW, aX, aY, aZ, a0, a1 int32
	var a2, I, o, a3, a4, a5, a6, a7, a8, a9, J, p, ba, bb, bc, bd int32
	var be, bf, bg, K, t, bh, bi, bj, bk, bl, bm, L, u, bn, bo, bp int32
	var bq, br, bs, N, q, bt, bu, bv, bw, bx, by, bz, O, i, bA, bB int32
	var bC, bD, bE, bF, bG, bH, P, g, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, Q, j, bT, bU, bV, bW, bX, bY, bZ, b0, R, h, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, S, e, cc, cd, ce, cf int32
	var cg, ch, ci, cj, y, ck, w, T, U, cl, cm, cn, co, V, f, cp int32
	var cq, cr, cs, ct, cu, cv, cw, z, cx, x, W, X, cy, cz, cA, cB int32
	var Y, Z, aa, A, ab, B, ac, ad, v int32
	var cC, cD, cE int64
	ae = m.G0
	b = ae - 176
	m.G0 = b
	C = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = C
		goto b
	}
	d = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	cC = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = cC
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	D = Fn9509(m, b+76, b+80, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217]))) = D
	if D == 0 {
		goto a
	}
	r = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[214])))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[221])))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[222])))
	E = Fn9509(m, b+72, b+80, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[223]))) = E
	if E == 0 {
		goto a
	}
	k = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[214])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[227])))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[228])))
	F = Fn9509(m, b+68, b+80, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[229]))) = F
	if F == 0 {
		goto a
	}
	l = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[214])))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[231])))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[232])))
	G = Fn9509(m, b+64, b+80, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[233]))) = G
	if G == 0 {
		goto a
	}
	s = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[214])))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[235])))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[236])))
	H = Fn9509(m, b+60, b+80, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[237]))) = H
	if H == 0 {
		goto a
	}
	n = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[214])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[242])))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[243])))
	I = Fn9509(m, b+56, b+80, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[244]))) = I
	if I == 0 {
		goto a
	}
	o = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[214])))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[246])))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[247])))
	J = Fn9509(m, b+52, b+80, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[248]))) = J
	if J == 0 {
		goto a
	}
	p = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[214])))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[250])))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[251])))
	K = Fn9509(m, b+48, b+80, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[252]))) = K
	if K == 0 {
		goto a
	}
	t = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[214])))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[254])))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[255])))
	L = Fn9509(m, b+44, b+80, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[256]))) = L
	if L == 0 {
		goto a
	}
	u = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[214])))
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[258])))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[259])))
	N = Fn9509(m, b+40, b+80, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[260]))) = N
	if N == 0 {
		goto a
	}
	q = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[214])))
	by = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[262])))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[263])))
	O = Fn9509(m, b+36, b+80, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[264]))) = O
	if O == 0 {
		goto a
	}
	i = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE
	cD = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_rotl(cD, int64(32))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214])))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[270])))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
	P = Fn9509(m, b+32, b+80, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272]))) = P
	if P == 0 {
		goto a
	}
	g = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[276])))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[277])))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bS
	Q = Fn9509(m, b+28, b+80, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[279]))) = Q
	if Q == 0 {
		goto a
	}
	j = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bX
	cE = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_rotl(cE, int64(32))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[281])))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[282])))
	R = Fn9509(m, b+24, b+80, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[283]))) = R
	if R == 0 {
		goto a
	}
	h = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[284])))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[285])))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb
	S = Fn9509(m, b+20, b+80, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[287]))) = S
	if S == 0 {
		goto a
	}
	e = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cj
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co
	V = Fn9509(m, b+16, b+80, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[298]))) = V
	if V == 0 {
		goto a
	}
	f = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = z
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[299])))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[300])))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cB
	Y = Fn9509(m, b+12, b+80, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[302]))) = Y
	if Y == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		v = 0
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	A = 0
	if aa == A {
		ad = A
		goto c
	}
	v = A
b:
	m.G0 = b + 176
	return v
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = ad
	goto b
a:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		v = C
		goto b
	}
	B = -1
	ac = ab + B
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		v = B
		goto b
	}
	ad = B
	goto c
}
func Fn9613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bE, b, bF, aa, ab, as, bG, bH, q, H, bI, bJ, bK, I, at int32
	var J, au, av, aw, ax, K, bL, bM, bN, ay, az, L, ac, bO, bP, bQ int32
	var bR, aA, bS, aB, N, bT, bU, bV, aC, aD, d, ad, aE, aF, aG, bW int32
	var bX, bY, bZ, b0, b1, aH, ae, aI, b2, t, u, aJ, v, i, aK, b3 int32
	var w, aL, aM, r, O, b4, b5, j, aN, aO, aP, b6, b7, aQ, aR, aS int32
	var P, b8, aT, b9, af, Q, R, S, aU, T, c, x, k, l, ca, cb int32
	var aV, cc, ag, aW, ah, aX, aY, ai, U, aj, aZ, cd, ce, cf, a0, a1 int32
	var a2, a3, a4, a5, V, W, a6, cg, ch, ci, cj, n, a7, a8, a9, ba int32
	var ck, ak, cl, y, bb, bc, cm, cn, co, bd, o, cp, cq, al, am, be int32
	var bf, bg, bh, s, z, bi, bj, cr, bk, bl, bm, bn, X, bo, bp, e int32
	var f, g, h, Y, bq, br, A, p, B, C, bs, bt, bu, an, ao, ap int32
	var bv, D, E, F, bw, bx, by, bz, Z, bA, bB, G int32
	var cs, ct, cu, bC, aq, bD int64
	_, _ = bK, bN
	ar = 0
	bE = m.G0
	b = bE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	bF = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	if l3 == ar {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 3581
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 106664
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, K+106044, b)
	a = m.M
b:
	bu = m.G1
	Fn9508(m, bu+3575, 171, bu+2456)
	a = m.M
	G = 0
c:
	m.G0 = b + 80
	return G
s:
	if E == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	if D == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	if bz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		G = F
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bA {
		G = F
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB
	if bB != 0 {
		G = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	G = F
	goto c
i:
	bv = m.G1
	Fn9508(m, bv+3575, ap, bv+2456)
	a = m.M
	D = an
	E = ao
	F = au
	goto s
F:
	L = m.Env.PyLong_FromSsize_t(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	ac = 0
	if L == ac {
		an = ac
		ao = ac
		ap = av
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bP = m.G27
	if bO != bP {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[304])))
	aD = bR
	d = L
H:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad&1 == 0 {
		goto I
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
J:
	v = d
	i = d
K:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	b3 = m.G41
	w = Fn9507(m, b3, b+68, -2147483647)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	r = 179
	if w != 0 {
		goto L
	}
	e = 0
	f = aK
	g = r
	h = i
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bq {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = br
	if br != 0 {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	A = e
	p = f
	B = g
	C = h
d:
	if p == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	an = A
	ao = C
	ap = B
	goto i
M:
	if q == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
k:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	av = 173
	aw = m.Env.PyObject_Size(m, J)
	a = m.M
	if aw != -1 {
		goto F
	}
	ax = 0
	an = ax
	ao = ax
	ap = av
	goto i
q:
	if l2 != 1 {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < at {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = at + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	J = I
	goto k
r:
	bG = m.G1
	bH = Fn9587(m, l3, l1+l2<<2, b+64, b+60, l2, aa, bG+3581)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH < 0 {
		goto M
	}
	if l2 != 0 {
		J = q
		goto k
	}
	if q != 0 {
		J = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 3581
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 106664
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, H+106044, b+32)
	a = m.M
	goto b
D:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	goto r
e:
	if t != 0 {
		v = t
		i = u
		goto K
	}
	aJ = 0
	e = aJ
	f = aJ
	g = 179
	h = u
	goto a
P:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aF != 0 {
		goto Q
	}
	ae = aH
R:
	aI = base.I32_div_s(ae, int32(2))
	b2 = m.Env.PyLong_FromLong(m, aI-base.B2i32(ae < aI<<1))
	a = m.M
	t = b2
	u = d
	goto e
S:
	b1 = m.Env.PyNumber_FloorDivide(m, N, aC)
	a = m.M
	t = b1
	u = N
	goto e
G:
	aA = 0
	bS = Fn9614(m, b+76)
	a = m.M
	if !(aA <= bS) {
		aB = 0
		e = aB
		f = aA
		g = 173
		h = aB
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bU = m.G27
	bV = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[304])))
	if bT != bU {
		goto S
	}
	aD = aC
	d = N
	goto H
I:
	aF = ad & 2
	aG = int32(uint32(ad) >> 3)
	if aG == 1 {
		goto P
	}
	if aG != 2 {
		goto T
	}
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bC = ct<<30 | cu
	if aF != 0 {
		goto U
	}
	aq = bC
V:
	bD = base.I64_div_s(aq, int64(2))
	bW = m.Env.PyLong_FromLongLong(m, bD-base.I64_extend_i32_u(base.B2i32(aq < bD<<1)))
	a = m.M
	t = bW
	u = d
	goto e
T:
	bX = m.G27
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+48))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+116))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, d, aD)
	a = m.M
	t = b0
	u = d
	goto e
U:
	aq = 0 - bC
	goto V
Q:
	ae = 0 - aH
	goto R
L:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	j = Fn9507(m, b5, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if j == 0 {
		e = O
		f = 0
		g = r
		h = i
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b6 = m.G11
	if aP == b6 {
		goto W
	}
	b7 = m.G13
	if aP != b7 {
		goto X
	}
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aQ <= 1073741823 {
		goto Y
	}
	T = 0
	c = j
	x = 0
l:
	k = 0
	l = T
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if x != 0 {
		goto Z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ca != cb {
		goto aa
	}
	if aV <= l {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(cc+l<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aW < 1073741824 {
		aY = aW
		ai = ag
		goto v
	}
	U = ag
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	V = U
	W = l + 1
ab:
	a6 = m.G5
	if V == a6 {
		n = a6
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ch = m.G27
	if cg == ch {
		n = V
		goto n
	}
	ci = Fn9614(m, b+76)
	a = m.M
	if 0 <= ci {
		goto ac
	}
	e = k
	f = c
	g = r
	h = i
	goto a
x:
	if 1073741823 < af {
		T = Q
		c = R
		x = S
		goto l
	}
	aU = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		T = Q
		c = R
		x = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	T = Q
	c = R
	x = S
	goto l
X:
	P = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if P != 0 {
		goto ad
	}
	e = O
	f = 0
	g = r
	h = i
	goto a
Y:
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	aS = 0
	af = aR
	Q = aS
	R = j
	S = aS
	goto x
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+112))
	if aT == 0 {
		e = O
		f = P
		g = r
		h = i
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	af = b9
	Q = -1
	R = P
	S = aT
	goto x
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		a5 = a2
		goto ae
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	a5 = a4
ae:
	D = k
	E = i
	F = a5
	goto s
Z:
	aj = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	if aj != 0 {
		V = aj
		W = l
		goto ab
	}
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto f
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = Fn9534(m, aZ, ce)
	a = m.M
	if cf != 0 {
		goto af
	}
	e = k
	f = c
	g = r
	h = i
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
	U = ai
	goto w
aa:
	if aV <= l {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aX {
		U = ah
		goto w
	}
	aY = aX
	ai = ah
	goto v
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
n:
	if k == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[306])))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[276])))
	cl = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ak, cl)
	a = m.M
	if y == a9 {
		goto ag
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		o = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bb + 1
	o = y
z:
	cp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cq = m.G32
	if cp == cq {
		goto ah
	}
	s = 0
	z = o
	bi = -2147483646
	bj = b + 68
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	cr = Fn9507(m, z, bj, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cr
	if s == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto A
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X != 0 {
		goto aj
	}
	A = n
	p = c
	B = 180
	C = i
	goto d
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = cj
	goto n
ag:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto B
	}
	cm = m.G20
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, bc, cn)
	a = m.M
	if co != 0 {
		goto ak
	}
	e = n
	f = c
	g = 180
	h = i
	goto a
B:
	bd = Fn9517(m, ak)
	a = m.M
	if bd != 0 {
		o = bd
		goto z
	}
	e = n
	f = c
	g = 180
	h = i
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ah:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < be {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = be + 1
al:
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bf {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bf + 1
am:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	s = am
	z = al
	bi = 3
	bj = b + 64
	goto ai
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		k = n
		l = W
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bp
	if bp != 0 {
		k = n
		l = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	k = n
	l = W
	goto m
}
func Fn9619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bE, b, bF, aa, ab, as, bG, bH, q, H, bI, bJ, bK, I, at int32
	var J, au, av, aw, ax, K, bL, bM, bN, ay, az, L, ac, bO, bP, bQ int32
	var bR, aA, bS, aB, N, bT, bU, bV, aC, aD, d, ad, aE, aF, aG, bW int32
	var bX, bY, bZ, b0, b1, aH, ae, aI, b2, t, u, aJ, v, i, aK, b3 int32
	var w, aL, aM, r, O, b4, b5, j, aN, aO, aP, b6, b7, aQ, aR, aS int32
	var P, b8, aT, b9, af, Q, R, S, aU, T, c, x, k, l, ca, cb int32
	var aV, cc, ag, aW, ah, aX, aY, ai, U, aj, aZ, cd, ce, cf, a0, a1 int32
	var a2, a3, a4, a5, V, W, a6, cg, ch, ci, cj, n, a7, a8, a9, ba int32
	var ck, ak, cl, y, bb, bc, cm, cn, co, bd, o, cp, cq, al, am, be int32
	var bf, bg, bh, s, z, bi, bj, cr, bk, bl, bm, bn, X, bo, bp, e int32
	var f, g, h, Y, bq, br, A, p, B, C, bs, bt, bu, an, ao, ap int32
	var bv, D, E, F, bw, bx, by, bz, Z, bA, bB, G int32
	var cs, ct, cu, bC, aq, bD int64
	_, _ = bK, bN
	ar = 0
	bE = m.G0
	b = bE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	bF = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	if l3 == ar {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 5187
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 106664
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, K+106044, b)
	a = m.M
b:
	bu = m.G1
	Fn9508(m, bu+5181, 211, bu+2456)
	a = m.M
	G = 0
c:
	m.G0 = b + 80
	return G
s:
	if E == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	if D == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	if bz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		G = F
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bA {
		G = F
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB
	if bB != 0 {
		G = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	G = F
	goto c
i:
	bv = m.G1
	Fn9508(m, bv+5181, ap, bv+2456)
	a = m.M
	D = an
	E = ao
	F = au
	goto s
F:
	L = m.Env.PyLong_FromSsize_t(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	ac = 0
	if L == ac {
		an = ac
		ao = ac
		ap = av
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bP = m.G27
	if bO != bP {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[304])))
	aD = bR
	d = L
H:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad&1 == 0 {
		goto I
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
J:
	v = d
	i = d
K:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	b3 = m.G41
	w = Fn9507(m, b3, b+68, -2147483647)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	r = 214
	if w != 0 {
		goto L
	}
	e = 0
	f = aK
	g = r
	h = i
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bq {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = br
	if br != 0 {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	A = e
	p = f
	B = g
	C = h
d:
	if p == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	an = A
	ao = C
	ap = B
	goto i
M:
	if q == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
k:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	av = 213
	aw = m.Env.PyObject_Size(m, J)
	a = m.M
	if aw != -1 {
		goto F
	}
	ax = 0
	an = ax
	ao = ax
	ap = av
	goto i
q:
	if l2 != 1 {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < at {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = at + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	J = I
	goto k
r:
	bG = m.G1
	bH = Fn9587(m, l3, l1+l2<<2, b+64, b+60, l2, aa, bG+5187)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH < 0 {
		goto M
	}
	if l2 != 0 {
		J = q
		goto k
	}
	if q != 0 {
		J = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 5187
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 106664
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, H+106044, b+32)
	a = m.M
	goto b
D:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	goto r
e:
	if t != 0 {
		v = t
		i = u
		goto K
	}
	aJ = 0
	e = aJ
	f = aJ
	g = 214
	h = u
	goto a
P:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aF != 0 {
		goto Q
	}
	ae = aH
R:
	aI = base.I32_div_s(ae, int32(2))
	b2 = m.Env.PyLong_FromLong(m, aI-base.B2i32(ae < aI<<1))
	a = m.M
	t = b2
	u = d
	goto e
S:
	b1 = m.Env.PyNumber_FloorDivide(m, N, aC)
	a = m.M
	t = b1
	u = N
	goto e
G:
	aA = 0
	bS = Fn9614(m, b+76)
	a = m.M
	if !(aA <= bS) {
		aB = 0
		e = aB
		f = aA
		g = 213
		h = aB
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bU = m.G27
	bV = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[304])))
	if bT != bU {
		goto S
	}
	aD = aC
	d = N
	goto H
I:
	aF = ad & 2
	aG = int32(uint32(ad) >> 3)
	if aG == 1 {
		goto P
	}
	if aG != 2 {
		goto T
	}
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bC = ct<<30 | cu
	if aF != 0 {
		goto U
	}
	aq = bC
V:
	bD = base.I64_div_s(aq, int64(2))
	bW = m.Env.PyLong_FromLongLong(m, bD-base.I64_extend_i32_u(base.B2i32(aq < bD<<1)))
	a = m.M
	t = bW
	u = d
	goto e
T:
	bX = m.G27
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+48))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+116))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, d, aD)
	a = m.M
	t = b0
	u = d
	goto e
U:
	aq = 0 - bC
	goto V
Q:
	ae = 0 - aH
	goto R
L:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	j = Fn9507(m, b5, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if j == 0 {
		e = O
		f = 0
		g = r
		h = i
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b6 = m.G11
	if aP == b6 {
		goto W
	}
	b7 = m.G13
	if aP != b7 {
		goto X
	}
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aQ <= 1073741823 {
		goto Y
	}
	T = 0
	c = j
	x = 0
l:
	k = 0
	l = T
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if x != 0 {
		goto Z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ca != cb {
		goto aa
	}
	if aV <= l {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(cc+l<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aW < 1073741824 {
		aY = aW
		ai = ag
		goto v
	}
	U = ag
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	V = U
	W = l + 1
ab:
	a6 = m.G5
	if V == a6 {
		n = a6
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ch = m.G27
	if cg == ch {
		n = V
		goto n
	}
	ci = Fn9614(m, b+76)
	a = m.M
	if 0 <= ci {
		goto ac
	}
	e = k
	f = c
	g = r
	h = i
	goto a
x:
	if 1073741823 < af {
		T = Q
		c = R
		x = S
		goto l
	}
	aU = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		T = Q
		c = R
		x = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	T = Q
	c = R
	x = S
	goto l
X:
	P = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if P != 0 {
		goto ad
	}
	e = O
	f = 0
	g = r
	h = i
	goto a
Y:
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	aS = 0
	af = aR
	Q = aS
	R = j
	S = aS
	goto x
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+112))
	if aT == 0 {
		e = O
		f = P
		g = r
		h = i
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	af = b9
	Q = -1
	R = P
	S = aT
	goto x
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		a5 = a2
		goto ae
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	a5 = a4
ae:
	D = k
	E = i
	F = a5
	goto s
Z:
	aj = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	if aj != 0 {
		V = aj
		W = l
		goto ab
	}
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto f
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = Fn9534(m, aZ, ce)
	a = m.M
	if cf != 0 {
		goto af
	}
	e = k
	f = c
	g = r
	h = i
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
	U = ai
	goto w
aa:
	if aV <= l {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aX {
		U = ah
		goto w
	}
	aY = aX
	ai = ah
	goto v
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
n:
	if k == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[306])))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[284])))
	cl = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ak, cl)
	a = m.M
	if y == a9 {
		goto ag
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		o = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bb + 1
	o = y
z:
	cp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cq = m.G32
	if cp == cq {
		goto ah
	}
	s = 0
	z = o
	bi = -2147483646
	bj = b + 68
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	cr = Fn9507(m, z, bj, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cr
	if s == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto A
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X != 0 {
		goto aj
	}
	A = n
	p = c
	B = 215
	C = i
	goto d
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = cj
	goto n
ag:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto B
	}
	cm = m.G20
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, bc, cn)
	a = m.M
	if co != 0 {
		goto ak
	}
	e = n
	f = c
	g = 215
	h = i
	goto a
B:
	bd = Fn9517(m, ak)
	a = m.M
	if bd != 0 {
		o = bd
		goto z
	}
	e = n
	f = c
	g = 215
	h = i
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ah:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < be {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = be + 1
al:
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bf {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bf + 1
am:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	s = am
	z = al
	bi = 3
	bj = b + 64
	goto ai
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		k = n
		l = W
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bp
	if bp != 0 {
		k = n
		l = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	k = n
	l = W
	goto m
}
func Fn10232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, by, b, ac, E, F, ad, G, ae, H, bz, bA, af, bB, ag, bC int32
	var ah, I, ai, bD, aj, bE, ak, J, bF, t, bG, bH, bI, u, al, am int32
	var v, an, K, L, ao, bJ, ap, bK, aq, ar, bL, as, bM, at, N, O int32
	var bN, au, c, bO, av, bP, k, bQ, aw, ax, ay, bR, bS, bT, w, az int32
	var aA, x, aB, aC, aD, bU, e, aE, bV, P, bW, l, aF, aG, bX, bY int32
	var bZ, aH, h, aI, Q, aJ, aK, aL, aM, aN, aO, aP, aQ, b0, R, b1 int32
	var n, aR, aS, b2, b3, b4, aT, S, b5, b6, f, b7, b8, T, U, aU int32
	var aV, aW, aX, aY, o, V, aZ, a0, p, a1, a2, W, a3, a4, a5, g int32
	var b9, a6, ca, a7, cb, cc, a8, a9, ba, X, bb, Y, cd, i, bc, ce int32
	var cf, y, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, z, A, bo int32
	var bp, Z, aa, d, bq, ab, br, q, r, bs, bt, j, B, bu, bv, C int32
	var bw, bx, s int32
	var cg, ch int64
	_, _, _ = bI, bQ, bT
	D = 0
	by = m.G0
	b = by - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ac = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	if l3 == D {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 19438
	bQ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	aw = k + 7696
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 1 {
		goto G
	}
	ax = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if l2 < 1 {
		goto I
	}
	ay = k + 29040
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, k+106044, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	aD = m.G1
	Fn9992(m, aD+19411, 1382, aD+1036)
	a = m.M
	s = 0
c:
	m.G0 = b + 96
	return s
m:
	if e != 0 {
		goto K
	}
	d = 1389
a:
	bq = m.G1
	Fn9992(m, bq+19411, d, bq+1036)
	a = m.M
	ab = 0
	br = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if br == ab {
		j = ab
		goto g
	}
	q = br
	r = ab
n:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		j = r
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		j = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = r
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		s = j
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bw {
		s = j
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bx
	if bx != 0 {
		s = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = j
	goto c
L:
	bU = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	e = bU
	goto m
i:
	bN = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[309])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if av == 0 {
		goto L
	}
	bP = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	e = bP
	goto m
j:
	switch l2 + -1 {
	case 0:
		K = D
		goto o
	case 1:
		goto M
	default:
		goto D
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
k:
	H = 0
	bz = m.G1
	bA = Fn10093(m, l3, l1+l2<<2, b+64, H, b+80, l2, E, bz+19438, H)
	a = m.M
	if bA < H {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af != 0 {
		I = af
		goto N
	}
	bB = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ag {
		goto O
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ag + 1
O:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	I = ah
N:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai != 0 {
		J = ai
		goto P
	}
	bD = m.G14
	aj = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aj {
		goto Q
	}
	bE = m.G14
	*(*int32)(unsafe.Add(a, uint32(bE))) = aj + 1
Q:
	ak = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	J = ak
P:
	if l2 != 0 {
		N = I
		O = J
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bF != 0 {
		N = I
		O = J
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 19438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 106664
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, t+106044, b+32)
	a = m.M
	goto d
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto k
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto l
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if K != 0 {
		ar = K
		goto U
	}
	bJ = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ap {
		goto V
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ap + 1
V:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	ar = aq
U:
	bL = m.G14
	as = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < as {
		goto W
	}
	bM = m.G14
	*(*int32)(unsafe.Add(a, uint32(bM))) = as + 1
W:
	at = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	N = ar
	O = at
	goto i
M:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	K = v
	goto o
E:
	aw = k + 8377
	goto F
G:
	ax = 1
	goto H
I:
	ay = k + 106664
	goto J
K:
	aE = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[310])))
	P = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[311])))
	bW = *(*int32)(unsafe.Add(a, uint32(P)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bV, P, bW)
	a = m.M
	if l == 0 {
		goto Y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		h = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
	h = l
p:
	aI = Fn10106(m, e, h)
	a = m.M
	if 0 <= aI {
		goto Z
	}
	Q = h
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aL = 1389
	if Q == 0 {
		d = aL
		goto a
	}
	z = aL
	A = Q
ab:
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		d = z
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		d = z
		goto a
	}
	Z = z
	aa = A
r:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = Z
	goto a
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if aI == 0 {
		goto ac
	}
	aQ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[310])))
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[313])))
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, b0, R, b1)
	a = m.M
	if n == 0 {
		goto ad
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		g = n
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
	g = n
u:
	b9 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[309])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ca)+76))
	if a7 == 0 {
		goto ae
	}
	cb = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, g)
	a = m.M
	a8 = cb
af:
	if 0 <= a8 {
		goto ag
	}
	z = 1390
	A = g
	goto ab
Y:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto ah
	}
	bX = m.G20
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aG, bY)
	a = m.M
	if bZ == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aH = Fn9995(m, P)
	a = m.M
	if aH != 0 {
		h = aH
		goto p
	}
ai:
	Q = 0
	goto aa
ac:
	S = 1392
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[312])))
	f = Fn9973(m, b6)
	a = m.M
	if f == 0 {
		d = S
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b8 = m.G32
	if b7 == b8 {
		goto aj
	}
	aY = b + 68
	o = f
	V = 0
	aZ = -2147483648
ak:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	p = Fn9976(m, o, aY, aZ, a0)
	a = m.M
	Fn9959(m, V)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto v
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if p == 0 {
		d = S
		goto a
	}
	W = 0
	Fn10029(m, p, W, W, W)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		d = S
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	a5 = 1392
	if a4 == 0 {
		Z = a5
		aa = p
		goto r
	}
	d = a5
	goto a
ad:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto w
	}
	b2 = m.G20
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aS, b3)
	a = m.M
	if b4 != 0 {
		goto al
	}
	d = 1390
	goto a
w:
	aT = Fn9995(m, R)
	a = m.M
	if aT != 0 {
		g = aT
		goto u
	}
	d = 1390
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
aj:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aU + 1
am:
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aV + 1
an:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aY = b + 64
	o = T
	V = U
	aZ = 1
	goto ak
ae:
	cc = m.Env.PyObject_SetAttr(m, c, a6, g)
	a = m.M
	a8 = cc
	goto af
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		Y = X
		goto ao
	}
	bb = X + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	Y = bb
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cd = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[314])))
	if i == 0 {
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bc + 1
aq:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[315])))
	y = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483646), i)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto z
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto A
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if y != 0 {
		goto ar
	}
	d = 1393
	goto a
ap:
	if Y <= 1073741823 {
		goto as
	}
	d = 1393
	goto a
ar:
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto B
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		q = c
		r = bj
		goto n
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	q = c
	r = bl
	goto n
as:
	bm = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	bn = 1393
	if bm != 0 {
		d = bn
		goto a
	}
	Z = bn
	aa = c
	goto r
}
func Fn10243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, b, aa, bt, C, ab, N, ac, O, ad, P, bu, bv, Q, ae, R int32
	var af, D, bw, bx, by, S, bz, bA, ag, T, U, ah, bB, ai, aj, V int32
	var p, q, bC, bD, bE, bF, ak, al, bG, bH, bI, W, bJ, u, am, an int32
	var bK, bL, bM, ao, e, bN, ap, bO, aq, bP, bQ, d, ar, r, as, at int32
	var au, bR, X, bS, v, av, aw, bT, bU, bV, ax, c, ay, bW, az, aA int32
	var aB, E, bX, bY, aC, aD, bZ, b0, b1, b2, i, b3, b4, f, aE, aF int32
	var aG, aH, b5, F, b6, b7, b8, aI, g, aJ, b9, ca, aK, cb, cc, aL int32
	var aM, aN, aO, aP, w, aQ, aR, aS, aT, cd, ce, Y, Z, aU, aV, aW int32
	var aX, aY, s, x, aZ, a0, G, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, h, j, k, bc, bd, y, z, be, bf, l, n, bg, bh, o int32
	var bi, t, H, bj, bk, I, bl, bm, A, J, cf, cg, ch, K, bn, bo int32
	var L, bp, bq, br, B int32
	var ci int64
	_, _ = by, ch
	bs = m.G0
	b = bs - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aa = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	ci = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ci
	if l3 == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto n
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto o
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29040
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, D+106044, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	br = m.G1
	Fn9992(m, br+85249, 1604, br+1036)
	a = m.M
	B = 0
f:
	m.G0 = b + 96
	return B
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 29040
	cf = m.G16
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, J+106044, b+32)
	a = m.M
	goto d
K:
	A = p + 2
	goto b
L:
	A = p + 3
	goto b
g:
	al = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bI = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[310])))
	W = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[318])))
	bJ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bI, W, bJ)
	a = m.M
	if u == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		e = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
	e = u
p:
	bN = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[319])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aq == 0 {
		goto N
	}
	bP = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	d = bP
O:
	ar = 1605
	r = 0
	if d == r {
		h = e
		j = ar
		k = r
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	au = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[310])))
	X = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[320])))
	bS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bR, X, bS)
	a = m.M
	if v == 0 {
		goto P
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		c = v
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = av + 1
	c = v
r:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if bW&1 == 0 {
		goto Q
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		i = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
	i = c
i:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[321])))
	f = m.Env.PyObject_Format(m, i, b4)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if f != 0 {
		goto R
	}
	h = c
	j = 1606
	k = r
c:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if d == 0 {
		l = j
		n = k
		goto j
	}
	y = j
	z = k
u:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		l = y
		n = z
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		l = y
		n = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = y
	n = z
j:
	if n == 0 {
		o = l
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		o = l
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		o = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = l
a:
	bi = m.G1
	Fn9992(m, bi+85249, o, bi+1036)
	a = m.M
	t = 0
v:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		B = t
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		B = t
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		B = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	B = t
	goto f
w:
	ag = (2 - l2) & 3
	if ag == 0 {
		V = l2
		goto S
	}
	T = l2
	U = b + 56 + l2<<2
	ah = ag
T:
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	if bB == 0 {
		A = T
		goto b
	}
	ai = T + 1
	aj = ah + -1
	if aj != 0 {
		T = ai
		U = U + 4
		ah = aj
		goto T
	}
	V = ai
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = V
	q = b + 56 + V<<2
U:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if bC == 0 {
		A = p
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bD != 0 {
		goto V
	}
	A = p + 1
	goto b
H:
	S = 0
	bz = m.G1
	bA = Fn10093(m, l3, ab, b+80, S, b+56, l2, C, bz+86521, S)
	a = m.M
	if bA < S {
		goto d
	}
	goto w
n:
	if l2 != 2 {
		goto J
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto g
o:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = 0
	bu = m.G1
	bv = Fn10093(m, l3, ab, b+80, P, b+56, l2, C, bu+86521, P)
	a = m.M
	if bv < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto w
I:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto o
V:
	bE = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bE == 0 {
		goto K
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bF == 0 {
		goto L
	}
	ak = p + 4
	if ak != 2 {
		p = ak
		q = q + 16
		goto U
	}
	goto g
M:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto x
	}
	bK = m.G20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, an, bL)
	a = m.M
	if bM != 0 {
		goto aa
	}
	o = 1605
	goto a
x:
	ao = Fn9995(m, W)
	a = m.M
	if ao != 0 {
		e = ao
		goto p
	}
	o = 1605
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
N:
	bQ = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	d = bQ
	goto O
y:
	y = 1606
	z = 0
	goto u
P:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ab
	}
	bT = m.G20
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aw, bU)
	a = m.M
	if bV == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	ax = Fn9995(m, X)
	a = m.M
	if ax == 0 {
		goto y
	}
	c = ax
	goto r
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+48))
	if aA == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if aB == 0 {
		goto l
	}
	E = m.T0[aB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if E == 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bY = m.G27
	if bX == bY {
		i = E
		goto i
	}
	aC = Fn10204(m, E)
	a = m.M
	if aC != 0 {
		i = aC
		goto i
	}
	h = c
	j = 1606
	k = r
	goto c
l:
	aD = 1606
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ != 0 {
		h = c
		j = aD
		k = r
		goto c
	}
	b0 = m.G1
	b1 = m.G16
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	m.Env.PyErr_SetString(m, b2, b0+76905)
	a = m.M
	h = c
	j = aD
	k = r
	goto c
R:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	b5 = m.G1
	F = m.Env.PyObject_Str(m, bG)
	a = m.M
	if F == 0 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[322])))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b8 = m.G33
	if b7 == b8 {
		g = F
		goto ac
	}
	aI = Fn10095(m, F, b6)
	a = m.M
	if aI == 0 {
		goto A
	}
	g = aI
ac:
	aJ = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aM = 25
	aN = 31
	aO = 2
	aP = 7
	w = Fn10096(m, b+80, 4, cb+cc+34, aL<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(aL)>>(uint(aO)%32))&aP|(aK<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(aK)>>(uint(aO)%32))&aP))
	a = m.M
	if w != 0 {
		goto ad
	}
	h = g
	j = ar
	k = f
	goto c
A:
	y = 1606
	z = f
	goto u
ad:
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
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G32
	if cd == ce {
		goto ae
	}
	aY = b + 72
	s = 0
	x = d
	aZ = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	a0 = 0
	G = Fn9976(m, x, aY, aZ, a0)
	a = m.M
	if s == a0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	if G != 0 {
		goto ag
	}
	o = 1605
	goto a
ae:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU + 1
ah:
	aV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aV + 1
ai:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto F
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	aY = b + 68
	s = Z
	x = Y
	aZ = 3
	goto af
ag:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	a9 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
		t = a9
		goto v
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba + 1
	t = bb
	goto v
}
func Fn10418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, D, bj, q, U, E, V, F, W, G, X, H, Y, bk, bl int32
	var I, Z, J, aa, K, ab, L, ac, r, bm, bn, bo, bp, bq, ad, ae int32
	var N, af, O, br, ag, ah, P, g, h, bs, bt, bu, bv, ai, aj, d int32
	var ak, bw, bx, Q, al, by, R, bz, j, am, an, bA, bB, bC, ao, e int32
	var bD, bE, S, T, ap, aq, ar, as, k, at, i, au, av, l, aw, ax int32
	var ay, az, bF, bG, c, aA, aB, aC, aD, aE, bH, bI, s, aF, aG, aH int32
	var aI, bJ, aJ, bK, bL, bM, aK, t, aL, bN, aM, bO, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, n, aY, aZ, f, u, a0, a1, v, a2 int32
	var a3, w, a4, a5, x, a6, a7, o, y, bP, bQ, bR, z, a8, a9, A int32
	var ba, bb, B, bc, bd, C, be, bf, bg, p int32
	var bh, bS, bT int64
	_, _ = bo, bR
	bi = m.G0
	b = bi - 112
	m.G0 = b
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	D = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	bS = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto o
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 12874
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29040
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, r+106044, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	bg = m.G1
	Fn10273(m, bg+12850, 517, bg+2132)
	a = m.M
	p = 0
d:
	m.G0 = b + 112
	return p
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 12874
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29040
	bP = m.G16
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, y+106044, b+32)
	a = m.M
	goto b
I:
	o = h + 2
	goto a
J:
	o = h + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
K:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	al = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[328])))
	R = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[329])))
	bz = *(*int32)(unsafe.Add(a, uint32(R)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, by, R, bz)
	a = m.M
	if j == 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		e = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
	e = j
s:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = m.G32
	if bD == bE {
		goto M
	}
	k = e
	at = b + 68
	i = 0
	au = -2147483648
N:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	l = Fn10265(m, k, at, au)
	a = m.M
	if i == av {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if l == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483645), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if c == 0 {
		goto O
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483644), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if s != 0 {
		goto Q
	}
	aW = 520
R:
	aX = m.G1
	Fn10273(m, aX+12850, aW, aX+2132)
	a = m.M
	n = 0
x:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		f = n
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		f = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = n
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		p = f
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		p = f
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = f
	goto d
y:
	ad = 0
	ae = (ad - l2) & 3
	if ae == ad {
		P = l2
		goto S
	}
	N = b + 96 + l2<<2
	af = ae
	O = l2
T:
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if br == 0 {
		o = O
		goto a
	}
	ag = O + 1
	ah = af + -1
	if ah != 0 {
		N = N + 4
		af = ah
		O = ag
		goto T
	}
	P = ag
S:
	if uint32(l2+-1) < 3 {
		goto e
	}
	g = b + 96 + P<<2
	h = P
U:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if bs == 0 {
		o = h
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bt != 0 {
		goto V
	}
	o = h + 1
	goto a
F:
	bp = m.G1
	bq = Fn10365(m, l3, U, b+64, b+96, l2, q, bp+12874)
	a = m.M
	if bq < 0 {
		goto b
	}
	goto y
o:
	if l2 != 4 {
		goto H
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	goto e
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	bk = m.G1
	bl = Fn10365(m, l3, U, b+64, b+96, l2, q, bk+12874)
	a = m.M
	if bl < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto y
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto p
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto q
G:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto r
V:
	bu = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bu == 0 {
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bv == 0 {
		goto J
	}
	ai = 4
	aj = h + ai
	if aj != ai {
		g = g + 16
		h = aj
		goto U
	}
	goto e
z:
	f = 0
	goto k
O:
	aV = m.G1
	Fn10273(m, aV+12850, 519, aV+2132)
	a = m.M
	goto z
j:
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
	aU = m.G1
	Fn10273(m, aU+12850, 519, aU+2132)
	a = m.M
	goto z
L:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto ae
	}
	bA = m.G20
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, an, bB)
	a = m.M
	if bC == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	ao = Fn10266(m, R)
	a = m.M
	if ao == 0 {
		goto j
	}
	e = ao
	goto s
M:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
af:
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
ag:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto B
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	k = S
	at = b + 64
	i = T
	au = 1
	goto N
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	bJ = m.G9
	aJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aJ {
		goto ah
	}
	bK = m.G9
	*(*int32)(unsafe.Add(a, uint32(bK))) = aJ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[332])))
	aK = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	t = m.Env.PyObject_VectorcallMethod(m, bM, b+64, int32(-2147483644), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		goto D
	}
	bN = m.G9
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = aM
	if aM != 0 {
		goto D
	}
	bO = m.G9
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
D:
	if t == 0 {
		aW = 521
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		n = aP
		goto x
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	n = aR
	goto x
}
func Fn10917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, bj, b, c, bk, P, Q, V, bl, bm, j, B, bn, bo, bp, C int32
	var W, k, X, D, Y, bq, Z, aa, t, br, E, bs, bt, bu, ab, ac int32
	var bv, ad, ae, af, ag, ah, ai, aj, ak, d, al, F, am, l, bw, bx int32
	var G, an, ao, ap, aq, ar, H, as, by, at, au, h, bz, bA, av, aw int32
	var ax, ay, i, az, aA, bB, u, bC, bD, bE, bF, bG, v, aB, aC, aD int32
	var bH, R, bI, w, aE, x, I, aF, aG, aH, aI, bJ, bK, bL, aJ, e int32
	var bM, aK, bN, aL, bO, bP, g, J, aM, bQ, n, bR, S, bS, aN, bT int32
	var T, bU, bV, bW, bX, bY, bZ, b0, b1, y, b2, aO, aP, b3, b4, b5 int32
	var aQ, aR, b6, aS, f, aT, aU, K, U, b7, b8, b9, aV, aW, ca, cb int32
	var o, aX, aY, aZ, a0, a1, cc, cd, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var L, ba, bb, p, q, bc, r, s, bd, be, N, bf, bg, bh, bi, z int32
	var ce, O int64
	_, _, _, _ = bp, br, bu, bz
	A = 0
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == A {
		z = A
		goto e
	}
	bk = m.G1
	ce = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
	if l3 == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 27278
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 106664
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, E+106044, b)
	a = m.M
b:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ak = m.G1
	Fn10704(m, ak+27016, 255, ak+3421)
	a = m.M
	z = A
e:
	m.G0 = b + 80
	return z
f:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		z = s
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		z = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = s
	goto e
c:
	bc = m.G1
	Fn10704(m, bc+27016, q, bc+3421)
	a = m.M
	r = p
	s = 0
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		l = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		l = F
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = am + 1
	l = F
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	G = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if G != 0 {
		goto E
	}
	p = d
	q = 275
	goto c
q:
	bv = *(*int32)(unsafe.Add(a, uint32(D)+152))
	ad = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if ad != 0 {
		d = ad
		goto n
	}
	ae = 255
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		p = af
		q = ae
		goto c
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	p = ah
	q = ae
	goto c
F:
	if j == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
h:
	X = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[334])))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[335])))
	if Y < 1 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bq != 12 {
		goto q
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[335]))) = aa
	t = *(*int32)(unsafe.Add(a, uint32(Z+1014372+aa<<2)+3472))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	br = m.Env.PyObject_Init(m, t, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	d = t
	goto n
j:
	if l2 != 1 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	k = C
	goto h
k:
	bl = m.G1
	bm = Fn10893(m, l3, l1+l2<<2, b+64, c, b+60, l2, P, bl+27278, 1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm < 0 {
		goto F
	}
	if l2 != 0 {
		k = j
		goto h
	}
	if j != 0 {
		k = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 27278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 106664
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, B+106044, b+32)
	a = m.M
	goto b
C:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto k
E:
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	ar = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[337])))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[338])))
	if as < 1 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if by != 36 {
		goto s
	}
	at = m.G1
	au = as + -1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[338]))) = au
	h = *(*int32)(unsafe.Add(a, uint32(at+1014372+au<<2)+3508))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	O = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(h))) = O
	bz = m.Env.PyObject_Init(m, h, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	i = h
I:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
J:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
K:
	bB = m.G2
	u = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[339])))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[340])))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[341])))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[342])))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[343])))
	v = Fn10904(m, bC, bB+6064, bD, i, bE, bF, bG)
	a = m.M
	if v == 0 {
		x = i
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aD = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[344])))
	R = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[345])))
	bI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bH, R, bI)
	a = m.M
	if w == 0 {
		goto L
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		e = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
	e = w
u:
	bM = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[346])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aL == 0 {
		goto M
	}
	bO = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, e, aK)
	a = m.M
	g = bO
N:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto O
	}
	if 1073741823 < J {
		goto v
	}
	aM = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	bQ = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[347])))
	if n == 0 {
		goto w
	}
	bR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[348])))
	if S == 4 {
		goto P
	}
	switch S + -128 {
	case 0:
		goto Q
	case 1:
		goto w
	case 2:
		goto R
	default:
	}
	switch S + -1 {
	case 0:
		goto S
	default:
	case 2:
		goto T
	}
w:
	b1 = m.G0
	y = b1 - 16
	m.G0 = y
	b2 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[349])))
	if aO != 0 {
		aQ = aO
		goto U
	}
	aP = 0
	b3 = Fn10920(m)
	a = m.M
	if b3 < aP {
		aS = aP
		goto V
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[349])))
	aQ = b5
U:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aR
	b6 = Fn10696(m, aQ, y+12, -2147483647, aR)
	a = m.M
	aS = b6
V:
	m.G0 = y + 16
	f = aS
d:
	if f == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aT = b + 64 | 4
	aU = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[350])))
	U = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[351])))
	if U != b7 {
		goto X
	}
	aV = 24
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(K+aV)))
	if aW == 0 {
		goto x
	}
	ca = m.T0[aW].(func(*base.Module, int32, int32, int32, int32) int32)(m, K, aT, -2147483645, 0)
	a = m.M
	o = ca
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if o == 0 {
		goto a
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	a2 = Fn10696(m, cd, b+68, -2147483647, a1)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if a2 == 0 {
		goto a
	}
	L = a2
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		r = d
		s = L
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		r = d
		s = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = d
	s = L
	goto f
a:
	a9 = m.G1
	Fn10704(m, a9+27016, 277, a9+3421)
	a = m.M
	L = 0
	goto aa
L:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ab
	}
	bJ = m.G20
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aI, bK)
	a = m.M
	if bL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aJ = Fn10711(m, R)
	a = m.M
	if aJ == 0 {
		goto a
	}
	e = aJ
	goto u
i:
	I = 276
	aF = m.G1
	Fn10704(m, aF+34802, I, aF+3421)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		p = d
		q = I
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		p = d
		q = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = d
	q = I
	goto c
s:
	bA = *(*int32)(unsafe.Add(a, uint32(H)+152))
	av = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if av != 0 {
		i = av
		goto I
	}
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		x = aw
		goto i
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	x = ay
	goto i
M:
	bP = m.Env.PyObject_GetAttr(m, e, aK)
	a = m.M
	g = bP
	goto N
B:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto a
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto a
	}
	a8 = g
	goto B
O:
	if 1073741823 < J {
		goto a
	}
	a5 = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 == 0 {
		a8 = e
		goto B
	}
	goto a
S:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[353])))
	b0 = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	f = b0
	goto d
T:
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[353])))
	bX = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, c, bW, 0)
	a = m.M
	f = bX
	goto d
R:
	T = 0
	bU = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, T, T, T)
	a = m.M
	f = bU
	goto d
Q:
	aN = 0
	bT = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, aN)
	a = m.M
	f = bT
	goto d
P:
	bS = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	f = bS
	goto d
x:
	cb = m.Env.PyObject_VectorcallDict(m, K, aT, int32(-2147483645), int32(0))
	a = m.M
	o = cb
	goto Z
X:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+85)))
	if b8&8 == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(U)+28))
	aV = b9
	goto Y
}
func Fn10948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bn, b, ab, v, ac, K, ad, L, ae, N, af, O, bo, bp, P int32
	var ag, Q, ah, R, ai, w, bq, br, bs, S, bt, bu, aj, ak, T, U int32
	var bv, V, W, j, k, bw, bx, by, bz, al, am, x, X, bA, c, an int32
	var bB, ao, ap, n, bC, bD, aq, ar, as, at, au, d, av, y, bE, bF int32
	var e, aw, ax, ay, z, az, bG, aA, aB, g, bH, bI, aC, aD, aE, aF int32
	var f, aG, aH, bJ, o, bK, bL, bM, bN, bO, p, aI, aJ, aK, aL, bP int32
	var bQ, q, aM, aN, aO, aP, aQ, A, aR, aS, Y, Z, aT, aU, aV, aW int32
	var r, aX, l, aY, aZ, a0, a1, a2, a3, a4, a5, a6, h, i, a7, s int32
	var B, a8, a9, C, ba, bb, D, bc, bd, E, be, bf, t, F, bR, bS int32
	var bT, G, bg, bh, H, bi, bj, I, bk, bl, bm, u int32
	var bU, bV, J int64
	_, _, _, _ = bs, bC, bH, bT
	aa = 0
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ab = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	if l3 == aa {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto n
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 39545
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 29040
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, w+106044, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn10704(m, bm+39514, 361, bm+3421)
	a = m.M
	u = 0
e:
	m.G0 = b + 96
	return u
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 39545
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29040
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, F+106044, b+32)
	a = m.M
	goto c
F:
	t = k + 2
	goto b
G:
	t = k + 3
	goto b
H:
	t = l2 + U
	goto b
f:
	am = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[356])))
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[357])))
	if an < 1 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bB != 12 {
		goto q
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[357]))) = ap
	n = *(*int32)(unsafe.Add(a, uint32(ao+1014372+ap<<2)+3616))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	bC = m.Env.PyObject_Init(m, n, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	d = n
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
J:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	if y == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bF, b+64, int32(-2147483646), int32(0))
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
	if e == 0 {
		goto g
	}
	ay = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[359])))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[360])))
	if az < 1 {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bG != 32 {
		goto t
	}
	aA = m.G1
	aB = az + -1
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[360]))) = aB
	g = *(*int32)(unsafe.Add(a, uint32(aA+1014372+aB<<2)+3652))
	J = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	bH = m.Env.PyObject_Init(m, g, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	f = g
K:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
L:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
M:
	bJ = m.G2
	o = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[339])))
	bL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[361])))
	bM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[341])))
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[362])))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[343])))
	p = Fn10904(m, bK, bJ+6066, bL, f, bM, bN, bO)
	a = m.M
	if p == 0 {
		q = f
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G32
	if bP == bQ {
		goto N
	}
	r = c
	aX = b + 68
	l = 0
	aY = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aZ = 0
	a0 = Fn10696(m, r, aX, aY, aZ)
	a = m.M
	if l == aZ {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if a0 != 0 {
		s = a0
		B = d
		goto P
	}
	h = 363
	i = d
a:
	a7 = m.G1
	Fn10704(m, a7+39514, h, a7+3421)
	a = m.M
	s = 0
	B = i
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		u = s
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		u = s
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		u = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = s
	goto e
z:
	aj = 3
	ak = l2 & aj
	if ak == aj {
		W = l2
		goto Q
	}
	T = b + 80 + l2<<2
	U = 0
R:
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	if bv == 0 {
		goto H
	}
	V = U + 1
	if ak^V != 3 {
		T = T + 4
		U = V
		goto R
	}
	W = l2 + V
Q:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + W<<2
	k = W
S:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if bw == 0 {
		t = k
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bx != 0 {
		goto T
	}
	t = k + 1
	goto b
C:
	S = 0
	bt = m.G1
	bu = Fn10893(m, l3, ac, b+64, S, b+80, l2, v, bt+39545, S)
	a = m.M
	if bu < S {
		goto c
	}
	goto z
n:
	if l2 != 3 {
		goto E
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	goto f
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = 0
	bo = m.G1
	bp = Fn10893(m, l3, ac, b+64, O, b+80, l2, v, bo+39545, O)
	a = m.M
	if bp < O {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto z
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto o
D:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto p
T:
	by = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if by == 0 {
		goto F
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bz == 0 {
		goto G
	}
	al = k + 4
	if al != 3 {
		j = j + 16
		k = al
		goto S
	}
	goto f
q:
	bD = *(*int32)(unsafe.Add(a, uint32(x)+152))
	aq = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if aq != 0 {
		d = aq
		goto I
	}
	ar = 361
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		h = ar
		i = as
		goto a
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	h = ar
	i = au
	goto a
N:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT + 1
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aU {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + 1
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	r = Y
	aX = b + 64
	l = Z
	aY = 2
	goto O
g:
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
	A = 363
	if e == 0 {
		h = A
		i = d
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		h = A
		i = d
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		h = A
		i = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = A
	i = d
	goto a
j:
	aM = m.G1
	Fn10704(m, aM+35043, 363, aM+3421)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto g
t:
	bI = *(*int32)(unsafe.Add(a, uint32(z)+152))
	aC = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if aC != 0 {
		f = aC
		goto K
	}
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		q = aD
		goto j
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	q = aF
	goto j
}
func Fn11541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, by, b, e, bz, bA, ah, bB, bC, bD, bE, ai, S, bF, aj, bG int32
	var bH, f, ak, bI, bJ, al, am, an, ao, F, bK, ap, bL, T, G, H int32
	var I, aq, J, c, C, i, bM, bN, ar, bO, U, as, V, at, W, au int32
	var X, av, aw, bP, bQ, bR, ax, ay, bS, az, Y, bT, aA, bU, bV, g int32
	var Z, aB, aC, bW, bX, o, aD, aa, aE, aF, aG, bY, aH, K, bZ, aI int32
	var l, b0, b1, aJ, b2, b3, L, aK, aL, b4, aM, aN, n, aO, aP, ab int32
	var aQ, aR, N, aS, aT, aU, D, O, aV, aW, u, aX, b5, b6, b7, aY int32
	var aZ, a0, ac, P, a1, a2, v, a3, b8, b9, ca, j, a4, a5, cb, cc int32
	var cd, ce, a6, a7, a8, a9, cf, ba, ad, cg, bb, ch, ci, k, ae, bc int32
	var bd, be, bf, cj, ck, cl, cm, d, bg, bh, cn, co, E, bi, Q, bj int32
	var cp, cq, cr, cs, R, bk, bl, bm, bn, bo, bp, ct, w, x, y, af int32
	var bq, br, z, A, B, p, q, r, bs, bt, s, t, bu, bv, h, cu int32
	var bw, cv, bx int32
	ag = 0
	by = m.G0
	b = by - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bz {
	case 0:
		goto G
	case 1:
		goto H
	default:
		bx = ag
	}
I:
	m.G0 = b + 16
	return bx
q:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bx = cv
	goto I
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11429(m, l0)
	a = m.M
	goto q
a:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cu == 0 {
		goto e
	}
	bw = m.G1
	Fn11523(m)
	a = m.M
	Fn11419(m, bw+90757, h, bw+1690)
	a = m.M
	goto e
f:
	if s == 0 {
		h = t
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		h = t
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		h = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = t
	goto a
c:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		s = p
		t = q
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		s = p
		t = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = p
	t = q
	goto f
d:
	if B == 0 {
		s = z
		t = A
		goto f
	}
	p = z
	q = A
	r = B
	goto c
g:
	af = 0
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		z = af
		A = x
		B = y
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		z = af
		A = x
		B = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	z = af
	A = x
	B = y
	goto d
h:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		goto e
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = bp + 1
	goto e
H:
	if l2 != 0 {
		goto h
	}
	h = 165
	goto a
G:
	bA = m.G5
	if l2 == bA {
		goto J
	}
	ah = 159
	if l2 == 0 {
		h = ah
		goto a
	}
	bB = m.G1
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.Env.PyErr_SetString(m, bD, bB+38697)
	a = m.M
	h = ah
	goto a
J:
	bE = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[363])))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aj == 0 {
		goto K
	}
	bG = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, S, ai)
	a = m.M
	f = bG
L:
	if f != 0 {
		goto M
	}
	h = 160
	goto a
K:
	bH = m.Env.PyObject_GetAttr(m, S, ai)
	a = m.M
	f = bH
	goto L
M:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = m.G11
	if ak == bI {
		goto N
	}
	bJ = m.G13
	if ak != bJ {
		goto O
	}
N:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if al <= 1073741823 {
		goto P
	}
	J = 0
	c = f
	C = 0
l:
	i = J
i:
	if C != 0 {
		goto Q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G11
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bM != bN {
		goto R
	}
	if ar <= i {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bO+i<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if as < 1073741824 {
		W = U
		au = as
		goto r
	}
	X = U
s:
	aU = X
	D = i + 1
S:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aU
	if O == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aX + 1
T:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b5
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	aY = m.Env.PyObject_VectorcallMethod(m, b7, b+8, int32(-2147483646), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	ac = 0
	if aY != 0 {
		goto U
	}
	p = ac
	q = 161
	r = c
	goto c
u:
	if 1073741823 < T {
		J = G
		c = H
		C = I
		goto l
	}
	aq = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		J = G
		c = H
		C = I
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	J = G
	c = H
	C = I
	goto l
O:
	ao = 160
	F = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if F != 0 {
		goto V
	}
	w = f
	x = ao
	y = 0
	goto g
P:
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	an = 0
	T = am
	G = an
	H = f
	I = an
	goto u
V:
	bK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bK)+112))
	if ap == 0 {
		w = f
		x = ao
		y = F
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	T = bL
	G = -1
	H = F
	I = ap
	goto u
j:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bS = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[365])))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aA == 0 {
		goto W
	}
	bU = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, Y, az)
	a = m.M
	g = bU
X:
	Z = 165
	if g == 0 {
		h = Z
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
Y:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	o = m.Env.PyObject_VectorcallMethod(m, bX, b+8, int32(-2147483647), aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto n
	}
	aa = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		aF = aa
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE
Z:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if o == 0 {
		h = Z
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bY)+108))
	if aH == 0 {
		goto aa
	}
	K = m.T0[aH].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if K != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	n = -1
b:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if n == 1 {
		goto ac
	}
	if n != 0 {
		h = Z
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto h
Q:
	av = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if av != 0 {
		aU = av
		D = i
		goto S
	}
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto j
	}
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn11443(m, aw, bQ)
	a = m.M
	if bR != 0 {
		goto ad
	}
	p = 0
	q = 160
	r = c
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
	X = W
	goto s
R:
	if ar <= i {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		X = V
		goto s
	}
	W = V
	au = at
	goto r
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
W:
	bV = m.Env.PyObject_GetAttr(m, Y, az)
	a = m.M
	g = bV
	goto X
x:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	aJ = m.T0[b1].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if aJ != 0 {
		goto ae
	}
	b2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b3 = Fn11440(m, b2, b+4)
	a = m.M
	if b3 != 0 {
		goto af
	}
	L = 0
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= aK {
		n = L
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		n = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = L
	goto b
aa:
	aI = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if aI != 0 {
		l = aI
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	n = -1
	goto b
ab:
	bZ = m.Env.PyIter_Check(m, K)
	a = m.M
	if bZ != 0 {
		l = K
		goto x
	}
	Fn11542(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	n = -1
	goto b
ae:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b4)+40))
	if aM == 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if aN == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aN
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	n = 1
	goto b
af:
	L = -1
	goto ag
ac:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto q
U:
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	if P == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a3 + 1
ah:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	j = m.Env.PyObject_VectorcallMethod(m, ca, b+8, int32(-2147483646), int32(0))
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
	if j == 0 {
		p = ac
		q = 162
		r = c
		goto c
	}
	cb = m.G26
	if j == cb {
		goto A
	}
	cc = m.G14
	if j == cc {
		goto A
	}
	cd = m.G5
	if j != cd {
		goto ai
	}
A:
	ce = m.G26
	a7 = base.B2i32(j == ce)
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if a7 == 0 {
		i = D
		goto i
	}
	cf = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[365])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if bb == 0 {
		goto ak
	}
	ch = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, ad, ba)
	a = m.M
	k = ch
al:
	if k != 0 {
		goto am
	}
	p = ac
	q = 163
	r = c
	goto c
ai:
	a6 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= a6 {
		a7 = a6
		goto aj
	}
	w = j
	x = 162
	y = c
	goto g
ak:
	ci = m.Env.PyObject_GetAttr(m, ad, ba)
	a = m.M
	k = ci
	goto al
am:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+52))
	be = *(*int32)(unsafe.Add(a, uint32(bc)+56))
	if be == 0 {
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if bf == 0 {
		goto C
	}
	cj = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	d = cj
D:
	if d != 0 {
		goto an
	}
	w = k
	x = 163
	y = c
	goto g
C:
	if bd == 0 {
		goto ao
	}
	ck = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if ck != 0 {
		cl = Fn11532(m, k, ae)
		a = m.M
		d = cl
		goto D
	}
ao:
	cm = Fn11533(m, k, ae)
	a = m.M
	d = cm
	goto D
an:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G11
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cn != co {
		goto ap
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bi <= Q {
		goto F
	}
	if Q <= bi>>1 {
		goto F
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bj + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q + 1
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cp+Q<<2))) = E
k:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		i = D
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		i = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = D
	goto i
ap:
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	R = m.Env.PyObject_VectorcallMethod(m, cs, b+8, int32(-2147483646), int32(0))
	a = m.M
	if R != 0 {
		goto ar
	}
	z = d
	A = 163
	B = c
	goto d
F:
	cq = m.Env.PyList_Append(m, d, E)
	a = m.M
	if 0 <= cq {
		goto k
	}
	z = d
	A = 163
	B = c
	goto d
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto k
}
func Fn12032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bG, b, as, v, at, S, au, T, av, U, aw, bH, bI, V, ax int32
	var W, ay, X, az, w, bJ, bK, bL, bM, bN, aA, aB, Y, Z, bO, aa int32
	var ab, j, k, bP, bQ, bR, bS, aC, c, ac, x, y, ad, aD, d, aE int32
	var aF, bT, aG, aH, aI, bU, z, ae, aJ, aK, aL, aM, aN, bV, bW, bX int32
	var bY, af, aO, aP, aQ, aR, A, o, aS, ag, ah, ai, bZ, b0, aj, aT int32
	var b1, b2, ak, l, h, aU, aV, b3, al, aW, b4, b5, p, am, b6, b7 int32
	var e, B, b8, aX, b9, aY, ca, cb, C, f, aZ, a0, a1, q, an, a2 int32
	var a3, cc, cd, ao, ap, a4, a5, a6, a7, a8, r, aq, a9, s, ba, bb int32
	var bc, bd, n, be, bf, bg, bh, bi, D, bj, bk, bl, bm, bn, bo, bp int32
	var E, i, F, G, H, I, J, bq, br, bs, g, K, bt, bu, L, bv int32
	var bw, N, bx, by, t, O, ce, cf, cg, P, bz, bA, Q, bB, bC, R int32
	var bD, bE, bF, u int32
	var ch, ci int64
	_, _ = bL, cg
	ar = 0
	bG = m.G0
	b = bG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	as = m.G1
	ch = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	if l3 == ar {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto n
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 18401
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 29040
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, w+106044, b)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	bF = m.G1
	Fn11761(m, bF+18376, 416, bF+1278)
	a = m.M
	u = 0
f:
	m.G0 = b + 96
	return u
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 18401
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 29040
	ce = m.G16
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, O+106044, b+32)
	a = m.M
	goto d
E:
	t = k + 2
	goto b
F:
	t = k + 3
	goto b
G:
	t = l2 + Z
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = m.Env.PyObject_Size(m, y)
	a = m.M
	if ad != -1 {
		goto H
	}
	aE = 417
I:
	aF = 0
	aP = aE
	aQ = aF
	aR = aF
J:
	A = 0
	E = aP
	i = A
	F = A
	G = aQ
	H = aR
	I = A
	J = A
k:
	Fn11720(m, H)
	a = m.M
	Fn11720(m, G)
	a = m.M
	Fn11720(m, J)
	a = m.M
	Fn11720(m, I)
	a = m.M
	Fn11720(m, F)
	a = m.M
	bq = m.G1
	Fn11761(m, bq+18376, E, bq+1278)
	a = m.M
	if i == 0 {
		g = x
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		g = x
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		g = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = x
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		u = g
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		u = g
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		u = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	u = g
	goto f
q:
	aA = 3
	aB = l2 & aA
	if aB == aA {
		ab = l2
		goto K
	}
	Y = b + 80 + l2<<2
	Z = 0
L:
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bO == 0 {
		goto G
	}
	aa = Z + 1
	if aB^aa != 3 {
		Y = Y + 4
		Z = aa
		goto L
	}
	ab = l2 + aa
K:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + ab<<2
	k = ab
M:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if bP == 0 {
		t = k
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bQ != 0 {
		goto N
	}
	t = k + 1
	goto b
B:
	bM = m.G1
	bN = Fn11947(m, l3, at, b+64, b+80, l2, v, bM+18401)
	a = m.M
	if bN < 0 {
		goto d
	}
	goto q
n:
	if l2 != 3 {
		goto D
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	goto g
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aw + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	bH = m.G1
	bI = Fn11947(m, l3, at, b+64, b+80, l2, v, bH+18401)
	a = m.M
	if bI < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto q
p:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto o
C:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = au + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto p
N:
	bR = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bR == 0 {
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bS == 0 {
		goto F
	}
	aC = k + 4
	if aC != 3 {
		j = j + 16
		k = aC
		goto M
	}
	goto g
a:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto r
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if l == 0 {
		goto U
	}
	b3 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[371])))
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aW {
		p = al
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aW + 1
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[371])))
	p = b5
V:
	am = 420
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[372])))
	e = Fn11756(m, b7)
	a = m.M
	if e == 0 {
		goto s
	}
	B = m.Env.PyLong_FromSsize_t(m, ad)
	a = m.M
	if B != 0 {
		goto W
	}
	bj = e
	bk = 0
X:
	bl = am
	bm = bj
	bn = bk
	bo = 0
Y:
	bp = 0
	E = bl
	i = p
	F = bp
	G = bm
	H = bn
	I = bp
	J = bo
	goto k
t:
	if o == 0 {
		l = aH
		h = c
		goto a
	}
	if o == 1 {
		goto Z
	}
	aS = o<<2 + 8
	ag = o
	ah = c + aS
	ai = d + aS
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = bZ - b0
	if uint32(ag) < 2 {
		ak = aj
		goto u
	}
	aT = -4
	if aj == 0 {
		ag = ag + -1
		ah = ah + aT
		ai = ai + aT
		goto aa
	}
	ak = aj
u:
	l = base.B2i32(ak != 0)
	h = c
	goto a
ab:
	bT = m.G5
	if d != bT {
		goto ac
	}
	aG = m.G5
	if c != aG {
		goto v
	}
	l = 0
	h = aG
	goto a
H:
	aD = 418
	d = m.Env.PyLong_FromSsize_t(m, ad)
	a = m.M
	if d != 0 {
		goto ab
	}
	aE = aD
	goto I
w:
	aO = 0
	if aO <= af {
		l = af
		h = c
		goto a
	}
	aP = aD
	aQ = aO
	aR = d
	goto J
v:
	bX = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	bY = Fn11976(m, bX)
	a = m.M
	af = bY
	goto w
ac:
	aH = 0
	if d == c {
		l = aH
		h = c
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = m.G27
	if aI != bU {
		goto ad
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != ae {
		goto ae
	}
	o = int32(uint32(z) >> 3)
	goto t
ad:
	bV = m.G25
	if aI != bV {
		goto v
	}
	bW = Fn11971(m, d, c)
	a = m.M
	af = bW
	goto w
ae:
	aJ = 3
	aK = z & aJ
	if aK != ae&aJ {
		goto af
	}
	aL = 3
	aM = int32(uint32(z) >> (uint(aL) % 32))
	aN = 0
	if base.B2i32(aM-int32(uint32(ae)>>(uint(aL)%32)) != aN)&base.B2i32(aK != 1) == aN {
		o = aM
		goto t
	}
af:
	l = 1
	h = c
	goto a
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = b1 - b2
	goto u
h:
	bj = 0
	bk = D
	goto X
U:
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		g = bg
		goto c
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	g = bi
	goto c
ag:
	n = 0
	Fn11795(m, s, n, n, n)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		D = n
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		D = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	D = n
	goto h
s:
	D = 0
	goto h
W:
	b8 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[373])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aY == 0 {
		goto ah
	}
	ca = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, ac, aX)
	a = m.M
	C = ca
ai:
	if C != 0 {
		goto aj
	}
	bl = 421
	bm = e
	bn = 0
	bo = B
	goto Y
ah:
	cb = m.Env.PyObject_GetAttr(m, ac, aX)
	a = m.M
	C = cb
	goto ai
aj:
	f = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if f == 0 {
		aZ = 0
		E = am
		i = p
		F = aZ
		G = e
		H = aZ
		I = C
		J = B
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h
	q = m.Env.PyUnicode_Format(m, p, f)
	a = m.M
	if q == 0 {
		an = 0
		E = am
		i = p
		F = f
		G = e
		H = an
		I = an
		J = an
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G32
	if cc == cd {
		goto am
	}
	a8 = b + 68
	r = e
	aq = 0
	a9 = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	s = Fn11754(m, r, a8, a9)
	a = m.M
	Fn11720(m, aq)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if s != 0 {
		goto ag
	}
	goto s
am:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a4 + 1
ao:
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5 + 1
ap:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	a8 = b + 64
	r = ao
	aq = ap
	a9 = 2
	goto an
}
