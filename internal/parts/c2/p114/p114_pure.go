//go:build !arm64 && !amd64

package p114

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p113"
	"unsafe"
)

func Fn578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, S, a5, B, C, T, D, U, a6, a7, V, a8, W, a9, X int32
	var E, ba, s, bb, bc, bd, t, Y, Z, u, aa, F, G, ab, be, ac int32
	var bf, ad, v, ae, bg, bh, H, bi, j, af, bj, g, bk, ag, ah, ai int32
	var bl, bm, bn, w, aj, ak, al, am, an, bo, bp, bq, I, br, k, J int32
	var ao, bs, bt, ap, bu, K, bv, l, aq, ar, bw, bx, by, as, e, bz int32
	var bA, L, N, at, au, av, aw, ax, n, h, ay, az, x, aA, aB, aC int32
	var aD, aE, aF, aG, bB, O, bC, o, aH, aI, bD, bE, bF, aJ, d, bG int32
	var aK, bH, aL, bI, bJ, f, y, aM, bK, bL, P, Q, aN, aO, aP, aQ int32
	var i, aR, p, aS, aT, aU, aV, aW, aX, R, aY, c, aZ, q, z, a0 int32
	var a1, A, a2, a3, r int32
	var bM int64
	_, _, _ = bd, bk, bn
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	bM = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto f
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 61349
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ag = g + 6718
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto G
	}
	ah = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto I
	}
	ai = g + 27538
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, g+124398, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	al = m.G1
	Fn433(m, al+61308, 330, al+2336)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		r = q
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		r = q
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = q
	goto d
a:
	aZ = m.G1
	Fn433(m, aZ+61308, c, aZ+2336)
	a = m.M
	q = 0
	goto o
b:
	aG = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[2])))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[3])))
	bC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bB, O, bC)
	a = m.M
	if o == 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		d = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
	d = o
p:
	bG = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[4])))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aL == 0 {
		goto L
	}
	bI = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, aK)
	a = m.M
	f = bI
M:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto N
	}
	if 1073741823 < y {
		goto q
	}
	aM = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G12
	if bK == bL {
		goto O
	}
	i = 0
	aR = b + 68
	p = f
	aS = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aT = Fn443(m, p, aR, aS)
	a = m.M
	if i == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if aT != 0 {
		q = aT
		goto o
	}
	c = 350
	goto a
j:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2])))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5])))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bu, K, bv)
	a = m.M
	if l == 0 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		e = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
	e = l
s:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G12
	if bz == bA {
		goto R
	}
	ax = b + 68
	n = e
	h = 0
	ay = -2147483648
S:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	x = Fn443(m, n, ax, ay)
	a = m.M
	if h == az {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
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
	if x != 0 {
		goto T
	}
	c = 349
	goto a
u:
	if 1073741823 < J {
		goto v
	}
	ao = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bs = m.G5
	if k == bs {
		goto j
	}
	goto b
U:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto w
	}
	bo = m.G22
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, an, bp)
	a = m.M
	if bq != 0 {
		goto V
	}
	c = 348
	goto a
W:
	am = af + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	k = j
	J = am
	goto u
e:
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if j == 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if af < 1073741824 {
		goto W
	}
	bj = m.G5
	if j == bj {
		goto j
	}
	goto b
l:
	switch l2 + -1 {
	case 0:
		F = 0
		goto x
	case 1:
		goto X
	default:
		goto D
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	a6 = m.G1
	a7 = Fn537(m, l3, l1+l2<<2, b+64, b+56, l2, B, a6+61349)
	a = m.M
	if a7 < 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		E = V
		goto Y
	}
	a8 = m.G18
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < W {
		goto Z
	}
	a9 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a9))) = W + 1
Z:
	X = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	E = X
Y:
	if l2 != 0 {
		v = E
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ba != 0 {
		v = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 61349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 124857
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, s+124398, b+32)
	a = m.M
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	goto m
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	if F != 0 {
		v = F
		goto e
	}
	be = m.G18
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto ad
	}
	bf = m.G18
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
ad:
	ad = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	v = ad
	goto e
X:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	F = u
	goto x
E:
	ag = g + 7192
	goto F
G:
	ah = 1
	goto H
I:
	ai = g + 124857
	goto J
w:
	I = Fn450(m, H)
	a = m.M
	if I != 0 {
		goto af
	}
	c = 348
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
af:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	k = I
	J = br
	goto u
v:
	bt = m.G5
	if k != bt {
		goto b
	}
	goto j
Q:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto y
	}
	bw = m.G22
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ar, bx)
	a = m.M
	if by != 0 {
		goto ag
	}
	c = 349
	goto a
y:
	as = Fn450(m, K)
	a = m.M
	if as != 0 {
		e = as
		goto s
	}
	c = 349
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
R:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
ah:
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
ai:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	ax = b + 64
	n = L
	h = N
	ay = 1
	goto S
T:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
K:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto A
	}
	bD = m.G22
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aI, bE)
	a = m.M
	if bF != 0 {
		goto aj
	}
	c = 350
	goto a
A:
	aJ = Fn450(m, O)
	a = m.M
	if aJ != 0 {
		d = aJ
		goto p
	}
	c = 350
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
L:
	bJ = m.Env.PyObject_GetAttr(m, d, aK)
	a = m.M
	f = bJ
	goto M
N:
	R = 350
	if 1073741823 < y {
		c = R
		goto a
	}
	aY = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		c = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = R
	goto a
O:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aO + 1
al:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	i = Q
	aR = b + 64
	p = P
	aS = 3
	goto P
}
func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, S, a5, B, C, T, D, U, a6, a7, V, a8, W, a9, X int32
	var E, ba, s, bb, bc, bd, t, Y, Z, u, aa, F, G, ab, be, ac int32
	var bf, ad, v, ae, bg, bh, H, bi, j, af, bj, g, bk, ag, ah, ai int32
	var bl, bm, bn, w, aj, ak, al, am, an, bo, bp, bq, I, br, k, J int32
	var ao, bs, bt, ap, bu, K, bv, l, aq, ar, bw, bx, by, as, e, bz int32
	var bA, L, N, at, au, av, aw, ax, n, h, ay, az, x, aA, aB, aC int32
	var aD, aE, aF, aG, bB, O, bC, o, aH, aI, bD, bE, bF, aJ, d, bG int32
	var aK, bH, aL, bI, bJ, f, y, aM, bK, bL, P, Q, aN, aO, aP, aQ int32
	var i, aR, p, aS, aT, aU, aV, aW, aX, R, aY, c, aZ, q, z, a0 int32
	var a1, A, a2, a3, r int32
	var bM int64
	_, _, _ = bd, bk, bn
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	bM = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto f
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 19569
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ag = g + 6718
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto G
	}
	ah = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto I
	}
	ai = g + 27538
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, g+124398, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	al = m.G1
	Fn433(m, al+19518, 363, al+2336)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		r = q
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		r = q
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = q
	goto d
a:
	aZ = m.G1
	Fn433(m, aZ+19518, c, aZ+2336)
	a = m.M
	q = 0
	goto o
b:
	aG = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[2])))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[3])))
	bC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bB, O, bC)
	a = m.M
	if o == 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		d = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
	d = o
p:
	bG = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[8])))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aL == 0 {
		goto L
	}
	bI = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, aK)
	a = m.M
	f = bI
M:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto N
	}
	if 1073741823 < y {
		goto q
	}
	aM = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G12
	if bK == bL {
		goto O
	}
	i = 0
	aR = b + 68
	p = f
	aS = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aT = Fn443(m, p, aR, aS)
	a = m.M
	if i == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if aT != 0 {
		q = aT
		goto o
	}
	c = 378
	goto a
j:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2])))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5])))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bu, K, bv)
	a = m.M
	if l == 0 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		e = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
	e = l
s:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G12
	if bz == bA {
		goto R
	}
	ax = b + 68
	n = e
	h = 0
	ay = -2147483648
S:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	x = Fn443(m, n, ax, ay)
	a = m.M
	if h == az {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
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
	if x != 0 {
		goto T
	}
	c = 377
	goto a
u:
	if 1073741823 < J {
		goto v
	}
	ao = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bs = m.G5
	if k == bs {
		goto j
	}
	goto b
U:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto w
	}
	bo = m.G22
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, an, bp)
	a = m.M
	if bq != 0 {
		goto V
	}
	c = 376
	goto a
W:
	am = af + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	k = j
	J = am
	goto u
e:
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if j == 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if af < 1073741824 {
		goto W
	}
	bj = m.G5
	if j == bj {
		goto j
	}
	goto b
l:
	switch l2 + -1 {
	case 0:
		F = 0
		goto x
	case 1:
		goto X
	default:
		goto D
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	a6 = m.G1
	a7 = Fn537(m, l3, l1+l2<<2, b+64, b+56, l2, B, a6+19569)
	a = m.M
	if a7 < 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		E = V
		goto Y
	}
	a8 = m.G18
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < W {
		goto Z
	}
	a9 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a9))) = W + 1
Z:
	X = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	E = X
Y:
	if l2 != 0 {
		v = E
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ba != 0 {
		v = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 19569
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 124857
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, s+124398, b+32)
	a = m.M
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	goto m
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	if F != 0 {
		v = F
		goto e
	}
	be = m.G18
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto ad
	}
	bf = m.G18
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
ad:
	ad = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	v = ad
	goto e
X:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	F = u
	goto x
E:
	ag = g + 7192
	goto F
G:
	ah = 1
	goto H
I:
	ai = g + 124857
	goto J
w:
	I = Fn450(m, H)
	a = m.M
	if I != 0 {
		goto af
	}
	c = 376
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
af:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	k = I
	J = br
	goto u
v:
	bt = m.G5
	if k != bt {
		goto b
	}
	goto j
Q:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto y
	}
	bw = m.G22
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ar, bx)
	a = m.M
	if by != 0 {
		goto ag
	}
	c = 377
	goto a
y:
	as = Fn450(m, K)
	a = m.M
	if as != 0 {
		e = as
		goto s
	}
	c = 377
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
R:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
ah:
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
ai:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	ax = b + 64
	n = L
	h = N
	ay = 1
	goto S
T:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
K:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto A
	}
	bD = m.G22
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aI, bE)
	a = m.M
	if bF != 0 {
		goto aj
	}
	c = 378
	goto a
A:
	aJ = Fn450(m, O)
	a = m.M
	if aJ != 0 {
		d = aJ
		goto p
	}
	c = 378
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
L:
	bJ = m.Env.PyObject_GetAttr(m, d, aK)
	a = m.M
	f = bJ
	goto M
N:
	R = 378
	if 1073741823 < y {
		c = R
		goto a
	}
	aY = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		c = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = R
	goto a
O:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aO + 1
al:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	i = Q
	aR = b + 64
	p = P
	aS = 3
	goto P
}
func Fn581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, S, a5, B, C, T, D, U, a6, a7, V, a8, W, a9, X int32
	var E, ba, s, bb, bc, bd, t, Y, Z, u, aa, F, G, ab, be, ac int32
	var bf, ad, v, ae, bg, bh, H, bi, j, af, bj, g, bk, ag, ah, ai int32
	var bl, bm, bn, w, aj, ak, al, am, an, bo, bp, bq, I, br, k, J int32
	var ao, bs, bt, ap, bu, K, bv, l, aq, ar, bw, bx, by, as, e, bz int32
	var bA, L, N, at, au, av, aw, ax, n, h, ay, az, x, aA, aB, aC int32
	var aD, aE, aF, aG, bB, O, bC, o, aH, aI, bD, bE, bF, aJ, d, bG int32
	var aK, bH, aL, bI, bJ, f, y, aM, bK, bL, P, Q, aN, aO, aP, aQ int32
	var i, aR, p, aS, aT, aU, aV, aW, aX, R, aY, c, aZ, q, z, a0 int32
	var a1, A, a2, a3, r int32
	var bM int64
	_, _, _ = bd, bk, bn
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	bM = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto f
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 48905
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ag = g + 6718
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto G
	}
	ah = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto I
	}
	ai = g + 27538
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, g+124398, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	al = m.G1
	Fn433(m, al+48859, 380, al+2336)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		r = q
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		r = q
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = q
	goto d
a:
	aZ = m.G1
	Fn433(m, aZ+48859, c, aZ+2336)
	a = m.M
	q = 0
	goto o
b:
	aG = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[2])))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[3])))
	bC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bB, O, bC)
	a = m.M
	if o == 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		d = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
	d = o
p:
	bG = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[9])))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aL == 0 {
		goto L
	}
	bI = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, aK)
	a = m.M
	f = bI
M:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto N
	}
	if 1073741823 < y {
		goto q
	}
	aM = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G12
	if bK == bL {
		goto O
	}
	i = 0
	aR = b + 68
	p = f
	aS = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aT = Fn443(m, p, aR, aS)
	a = m.M
	if i == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if aT != 0 {
		q = aT
		goto o
	}
	c = 394
	goto a
j:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2])))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5])))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bu, K, bv)
	a = m.M
	if l == 0 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		e = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
	e = l
s:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G12
	if bz == bA {
		goto R
	}
	ax = b + 68
	n = e
	h = 0
	ay = -2147483648
S:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	x = Fn443(m, n, ax, ay)
	a = m.M
	if h == az {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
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
	if x != 0 {
		goto T
	}
	c = 393
	goto a
u:
	if 1073741823 < J {
		goto v
	}
	ao = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bs = m.G5
	if k == bs {
		goto j
	}
	goto b
U:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto w
	}
	bo = m.G22
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, an, bp)
	a = m.M
	if bq != 0 {
		goto V
	}
	c = 392
	goto a
W:
	am = af + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	k = j
	J = am
	goto u
e:
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if j == 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if af < 1073741824 {
		goto W
	}
	bj = m.G5
	if j == bj {
		goto j
	}
	goto b
l:
	switch l2 + -1 {
	case 0:
		F = 0
		goto x
	case 1:
		goto X
	default:
		goto D
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	a6 = m.G1
	a7 = Fn537(m, l3, l1+l2<<2, b+64, b+56, l2, B, a6+48905)
	a = m.M
	if a7 < 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		E = V
		goto Y
	}
	a8 = m.G18
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < W {
		goto Z
	}
	a9 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a9))) = W + 1
Z:
	X = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	E = X
Y:
	if l2 != 0 {
		v = E
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ba != 0 {
		v = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 48905
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 124857
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, s+124398, b+32)
	a = m.M
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	goto m
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	if F != 0 {
		v = F
		goto e
	}
	be = m.G18
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto ad
	}
	bf = m.G18
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
ad:
	ad = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	v = ad
	goto e
X:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	F = u
	goto x
E:
	ag = g + 7192
	goto F
G:
	ah = 1
	goto H
I:
	ai = g + 124857
	goto J
w:
	I = Fn450(m, H)
	a = m.M
	if I != 0 {
		goto af
	}
	c = 392
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
af:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	k = I
	J = br
	goto u
v:
	bt = m.G5
	if k != bt {
		goto b
	}
	goto j
Q:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto y
	}
	bw = m.G22
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ar, bx)
	a = m.M
	if by != 0 {
		goto ag
	}
	c = 393
	goto a
y:
	as = Fn450(m, K)
	a = m.M
	if as != 0 {
		e = as
		goto s
	}
	c = 393
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
R:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
ah:
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
ai:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	ax = b + 64
	n = L
	h = N
	ay = 1
	goto S
T:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
K:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto A
	}
	bD = m.G22
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aI, bE)
	a = m.M
	if bF != 0 {
		goto aj
	}
	c = 394
	goto a
A:
	aJ = Fn450(m, O)
	a = m.M
	if aJ != 0 {
		d = aJ
		goto p
	}
	c = 394
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
L:
	bJ = m.Env.PyObject_GetAttr(m, d, aK)
	a = m.M
	f = bJ
	goto M
N:
	R = 394
	if 1073741823 < y {
		c = R
		goto a
	}
	aY = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		c = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = R
	goto a
O:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aO + 1
al:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	i = Q
	aR = b + 64
	p = P
	aS = 3
	goto P
}
func Fn1434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, c, aE, g, k, q, L, aF, aG, r, N, s, t, u, O int32
	var P, v, w, Q, aH, R, S, aI, aJ, x, T, y, U, aK, V, aL int32
	var aM, aN, aO, W, aP, aQ, aR, aS, X, aT, aU, aV, aW, Y, aX, aY int32
	var aZ, a0, Z, a1, a2, a3, a4, aa, a5, a6, a7, a8, ab, a9, ba, bb int32
	var bc, ac, bd, be, bf, bg, ad, bh, bi, bj, bk, ae, bl, bm, af, ag int32
	var z, A, bn, ah, ai, B, d, e, bo, bp, bq, br, aj, C, ak, bs int32
	var f, bt, al, am, bu, an, bv, bw, ao, D, bx, by, ap, l, bz, bA int32
	var bB, bC, bD, E, bE, bF, aq, bG, bH, F, bI, bJ, ar, bK, bL, G int32
	var bM, bN, as, bO, bP, H, bQ, bR, at, bS, bT, I, bU, bV, bW, bX int32
	var au, bY, J, n, av, aw, bZ, ax, h, o, b0, b1, b2, i, K, p int32
	var ay, az, aA, aB, aC int32
	var j, b3, b4, b5, b6, b7 int64
	_, _ = bB, b2
	aD = m.G0
	b = aD - 160
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	c = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto f
	}
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < g {
		i = g
		goto b
	}
	if k == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 10630
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 124857
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, l+124398, b)
	a = m.M
	i = 0
b:
	K = i
m:
	p = *(*int32)(unsafe.Add(a, uint32(b+112+K)))
	if p == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	aA = K + 4
	if aA != 40 {
		K = aA
		goto m
	}
	aB = m.G1
	Fn1382(m, aB+10594, 159, aB+4195)
	a = m.M
	aC = 0
n:
	m.G0 = b + 160
	return aC
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 10630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 124857
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, o+124398, b+32)
	a = m.M
	i = g
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
c:
	bX = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < au {
		goto q
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = au + 1
q:
	J = 0
r:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+J)))
	if n == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	bZ = m.G5
	ax = J + 4
	if ax != 40 {
		J = ax
		goto r
	}
	aC = bZ
	goto n
h:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	if 1073741823 < E {
		goto s
	}
	bF = m.G5
	aq = E + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq
	F = aq
t:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	if 1073741823 < F {
		goto u
	}
	bJ = m.G5
	ar = F + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ar
	G = ar
v:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bM
	if 1073741823 < G {
		goto w
	}
	bN = m.G5
	as = G + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = as
	H = as
x:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bQ
	if 1073741823 < H {
		goto y
	}
	bR = m.G5
	at = H + 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = at
	I = at
z:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	if 1073741823 < I {
		goto A
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = I + 1
A:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	goto c
i:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	E = bD
	goto h
f:
	if l2 != 1 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ak + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	bs = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	if f < 1073741824 {
		goto C
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
D:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	D = bu
E:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	if 1073741823 < D {
		goto i
	}
	by = m.G5
	ap = D + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = ap
	E = ap
	goto h
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if aG&4 == 0 {
		goto F
	}
	r = l2 << 2
	N = l1 + r
	s = b + 64 + r
	t = 0
G:
	u = t << 2
	O = *(*int32)(unsafe.Add(a, uint32(l3+16+u)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P == 0 {
		goto H
	}
	v = b + 112 + r
	w = s + 4
	Q = P
I:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aH == O {
		goto J
	}
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if S != 0 {
		v = v + R
		w = w + R
		Q = S
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aI = m.G1
	aJ = Fn1429(m, O, b+64, s, b+156, aI+10630)
	a = m.M
	switch aJ + 1 {
	case 0:
		i = g
		goto b
	default:
	case 2:
		goto K
	}
j:
	V = t + 1
	if V != k {
		t = V
		goto G
	}
L:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aN != 0 {
		goto M
	}
	aO = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < W {
		goto N
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = W + 1
N:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
M:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR != 0 {
		goto O
	}
	aS = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < X {
		goto P
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = X + 1
P:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
O:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aV != 0 {
		goto Q
	}
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		goto R
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Y + 1
R:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aZ != 0 {
		goto S
	}
	a0 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Z {
		goto T
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z + 1
T:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a3 != 0 {
		goto U
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto V
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
V:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a7 != 0 {
		goto W
	}
	a8 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ab {
		goto X
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab + 1
X:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
W:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bb != 0 {
		goto Y
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto Z
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
Z:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf != 0 {
		goto aa
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto ab
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
ab:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
aa:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bj != 0 {
		goto ac
	}
	bk = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ae {
		goto ad
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae + 1
ad:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
ac:
	if 0 < l2 {
		goto c
	}
	af = (1 - l2) & 3
	if af == 0 {
		B = l2
		goto ae
	}
	ag = af
	z = l2
	A = b + 112 + l2<<2
af:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if bn == 0 {
		h = z
		goto a
	}
	ah = z + 1
	ai = ag + -1
	if ai != 0 {
		ag = ai
		z = ah
		A = A + 4
		goto af
	}
	B = ah
ae:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = B
	e = b + 112 + B<<2
ag:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if bo == 0 {
		h = d
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bp != 0 {
		goto ah
	}
	h = d + 1
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	goto g
F:
	aL = m.G1
	aM = Fn1430(m, l3, b+64, b+112, l2, k, aL+10630, 1)
	a = m.M
	if aM < 0 {
		i = g
		goto b
	}
	goto L
K:
	y = *(*int32)(unsafe.Add(a, uint32(N+u)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+aK<<2))) = y
	goto j
J:
	x = *(*int32)(unsafe.Add(a, uint32(N+u)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	goto j
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bq == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if br == 0 {
		goto p
	}
	aj = d + 4
	if aj != 1 {
		d = aj
		e = e + 16
		goto ag
	}
	goto c
al:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	if f < 1073741822 {
		goto am
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	goto i
C:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	if f != 1073741823 {
		goto al
	}
	goto D
am:
	bw = m.G5
	ao = f + 3
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao
	D = ao
	goto E
s:
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	F = bH
	goto t
u:
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	G = bL
	goto v
w:
	bO = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	H = bP
	goto x
y:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	I = bT
	goto z
}
func Fn1438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, c, aE, g, k, q, L, aF, aG, r, N, s, t, u, O int32
	var P, v, w, Q, aH, R, S, aI, aJ, x, T, y, U, aK, V, aL int32
	var aM, aN, aO, W, aP, aQ, aR, aS, X, aT, aU, aV, aW, Y, aX, aY int32
	var aZ, a0, Z, a1, a2, a3, a4, aa, a5, a6, a7, a8, ab, a9, ba, bb int32
	var bc, ac, bd, be, bf, bg, ad, bh, bi, bj, bk, ae, bl, bm, af, ag int32
	var z, A, bn, ah, ai, B, d, e, bo, bp, bq, br, aj, C, ak, bs int32
	var f, bt, al, am, bu, an, bv, bw, ao, D, bx, by, ap, l, bz, bA int32
	var bB, bC, bD, E, bE, bF, aq, bG, bH, F, bI, bJ, ar, bK, bL, G int32
	var bM, bN, as, bO, bP, H, bQ, bR, at, bS, bT, I, bU, bV, bW, bX int32
	var au, bY, J, n, av, aw, bZ, ax, h, o, b0, b1, b2, i, K, p int32
	var ay, az, aA, aB, aC int32
	var j, b3, b4, b5, b6, b7 int64
	_, _ = bB, b2
	aD = m.G0
	b = aD - 160
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	c = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto f
	}
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < g {
		i = g
		goto b
	}
	if k == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 10630
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 124857
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, l+124398, b)
	a = m.M
	i = 0
b:
	K = i
m:
	p = *(*int32)(unsafe.Add(a, uint32(b+112+K)))
	if p == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	aA = K + 4
	if aA != 40 {
		K = aA
		goto m
	}
	aB = m.G1
	Fn1382(m, aB+10549, 225, aB+4195)
	a = m.M
	aC = 0
n:
	m.G0 = b + 160
	return aC
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 10630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 124857
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, o+124398, b+32)
	a = m.M
	i = g
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
c:
	bX = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < au {
		goto q
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = au + 1
q:
	J = 0
r:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+J)))
	if n == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	bZ = m.G5
	ax = J + 4
	if ax != 40 {
		J = ax
		goto r
	}
	aC = bZ
	goto n
h:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	if 1073741823 < E {
		goto s
	}
	bF = m.G5
	aq = E + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq
	F = aq
t:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	if 1073741823 < F {
		goto u
	}
	bJ = m.G5
	ar = F + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ar
	G = ar
v:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bM
	if 1073741823 < G {
		goto w
	}
	bN = m.G5
	as = G + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = as
	H = as
x:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bQ
	if 1073741823 < H {
		goto y
	}
	bR = m.G5
	at = H + 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = at
	I = at
z:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	if 1073741823 < I {
		goto A
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = I + 1
A:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	goto c
i:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	E = bD
	goto h
f:
	if l2 != 1 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ak + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	bs = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	if f < 1073741824 {
		goto C
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
D:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	D = bu
E:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	if 1073741823 < D {
		goto i
	}
	by = m.G5
	ap = D + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = ap
	E = ap
	goto h
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if aG&4 == 0 {
		goto F
	}
	r = l2 << 2
	N = l1 + r
	s = b + 64 + r
	t = 0
G:
	u = t << 2
	O = *(*int32)(unsafe.Add(a, uint32(l3+16+u)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P == 0 {
		goto H
	}
	v = b + 112 + r
	w = s + 4
	Q = P
I:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aH == O {
		goto J
	}
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if S != 0 {
		v = v + R
		w = w + R
		Q = S
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aI = m.G1
	aJ = Fn1429(m, O, b+64, s, b+156, aI+10630)
	a = m.M
	switch aJ + 1 {
	case 0:
		i = g
		goto b
	default:
	case 2:
		goto K
	}
j:
	V = t + 1
	if V != k {
		t = V
		goto G
	}
L:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aN != 0 {
		goto M
	}
	aO = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < W {
		goto N
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = W + 1
N:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
M:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR != 0 {
		goto O
	}
	aS = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < X {
		goto P
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = X + 1
P:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
O:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aV != 0 {
		goto Q
	}
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		goto R
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Y + 1
R:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aZ != 0 {
		goto S
	}
	a0 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Z {
		goto T
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z + 1
T:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a3 != 0 {
		goto U
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto V
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
V:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a7 != 0 {
		goto W
	}
	a8 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ab {
		goto X
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab + 1
X:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
W:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bb != 0 {
		goto Y
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto Z
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
Z:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf != 0 {
		goto aa
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto ab
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
ab:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
aa:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bj != 0 {
		goto ac
	}
	bk = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ae {
		goto ad
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae + 1
ad:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
ac:
	if 0 < l2 {
		goto c
	}
	af = (1 - l2) & 3
	if af == 0 {
		B = l2
		goto ae
	}
	ag = af
	z = l2
	A = b + 112 + l2<<2
af:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if bn == 0 {
		h = z
		goto a
	}
	ah = z + 1
	ai = ag + -1
	if ai != 0 {
		ag = ai
		z = ah
		A = A + 4
		goto af
	}
	B = ah
ae:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = B
	e = b + 112 + B<<2
ag:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if bo == 0 {
		h = d
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bp != 0 {
		goto ah
	}
	h = d + 1
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	goto g
F:
	aL = m.G1
	aM = Fn1430(m, l3, b+64, b+112, l2, k, aL+10630, 1)
	a = m.M
	if aM < 0 {
		i = g
		goto b
	}
	goto L
K:
	y = *(*int32)(unsafe.Add(a, uint32(N+u)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+aK<<2))) = y
	goto j
J:
	x = *(*int32)(unsafe.Add(a, uint32(N+u)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	goto j
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bq == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if br == 0 {
		goto p
	}
	aj = d + 4
	if aj != 1 {
		d = aj
		e = e + 16
		goto ag
	}
	goto c
al:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	if f < 1073741822 {
		goto am
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	goto i
C:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	if f != 1073741823 {
		goto al
	}
	goto D
am:
	bw = m.G5
	ao = f + 3
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao
	D = ao
	goto E
s:
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	F = bH
	goto t
u:
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	G = bL
	goto v
w:
	bO = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	H = bP
	goto x
y:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	I = bT
	goto z
}
func Fn1815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, aZ, b, a0, I, J, ab, a1, a2, k, x, a3, a4, a5, y, ac int32
	var h, a6, ad, a7, ae, a8, z, a9, ba, bb, af, ag, bc, c, q, K int32
	var bd, ah, ai, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, A, L int32
	var bp, N, B, aj, d, bq, ak, br, al, bs, bt, e, O, P, bu, am int32
	var an, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, C, ao, bG, Q int32
	var D, ap, g, bH, aq, bI, ar, bJ, bK, f, as, R, bL, at, au, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, E, bX, S, F, av, i int32
	var s, bY, bZ, b0, b1, aw, b2, b3, b4, ax, ay, T, U, V, W, az int32
	var aA, aB, X, b5, j, G, aC, aD, b6, aE, aF, aG, r, Y, t, u int32
	var Z, aH, b7, aI, aJ, aK, b8, aL, aM, aN, aO, aP, aQ, aR, aS, b9 int32
	var ca, cb, aT, aU, l, n, o, p, aV, v, H, aW, aX, aY, w int32
	var cc int64
	_, _ = a5, bb
	aa = 0
	aZ = m.G0
	b = aZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	a0 = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	if l3 == aa {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 99176
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 124857
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, z+124398, b)
	a = m.M
a:
	aY = m.G1
	Fn1761(m, aY+98306, 50, aY+3053)
	a = m.M
	w = 0
c:
	m.G0 = b + 96
	return w
l:
	q = 0
	if c == q {
		l = q
		n = q
		o = q
		p = q
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G27
	if K != bd {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah <= 1073741823 {
		goto A
	}
	d = c
e:
	bq = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[17])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if al == 0 {
		goto B
	}
	bs = m.T0[al].(func(*base.Module, int32, int32) int32)(m, h, ak)
	a = m.M
	e = bs
C:
	if e != 0 {
		goto D
	}
	O = 0
	l = O
	n = O
	o = O
	p = d
b:
	Fn1749(m, l)
	a = m.M
	Fn1749(m, p)
	a = m.M
	Fn1749(m, o)
	a = m.M
	Fn1749(m, n)
	a = m.M
	aV = m.G1
	Fn1761(m, aV+98306, 51, aV+3053)
	a = m.M
	v = q
E:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		w = v
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		w = v
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aX
	if aX != 0 {
		w = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	w = v
	goto c
F:
	bc = m.Env.PyObject_GetAttr(m, h, ad)
	a = m.M
	c = bc
	goto l
G:
	if k == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
f:
	a6 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[18])))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ae == 0 {
		goto F
	}
	a8 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, h, ad)
	a = m.M
	c = a8
	goto l
j:
	if l2 != 1 {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	h = y
	goto f
k:
	a1 = m.G1
	a2 = Fn1801(m, l3, l1+l2<<2, b+64, b+60, l2, I, a1+99176)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a2 < 0 {
		goto G
	}
	if l2 != 0 {
		h = k
		goto f
	}
	if k != 0 {
		h = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 99176
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 124857
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, x+124398, b+32)
	a = m.M
	goto a
x:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto k
m:
	if 1073741823 < N {
		d = B
		goto e
	}
	aj = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = B
	goto e
z:
	be = m.G26
	if K != be {
		goto J
	}
	bf = m.G26
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+44))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = bh
n:
	if A != 0 {
		goto K
	}
	L = 0
	l = c
	n = L
	o = L
	p = L
	goto b
A:
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	N = ai
	B = c
	goto m
J:
	bi = m.G10
	if K == bi {
		bj = m.G10
		bk = *(*int32)(unsafe.Add(a, uint32(bj)+44))
		bl = m.T0[bk].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		A = bl
		goto n
	}
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[19])))
	bo = m.Env.PyObject_Format(m, c, bn)
	a = m.M
	A = bo
	goto n
K:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	N = bp
	B = A
	goto m
B:
	bt = m.Env.PyObject_GetAttr(m, h, ak)
	a = m.M
	e = bt
	goto C
D:
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = m.G27
	if P != bu {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am <= 1073741823 {
		goto M
	}
	g = e
g:
	bH = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[20])))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if ar == 0 {
		goto N
	}
	bJ = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	f = bJ
O:
	if f != 0 {
		goto P
	}
	as = 0
	l = as
	n = as
	o = g
	p = d
	goto b
o:
	if 1073741823 < Q {
		g = D
		goto g
	}
	ap = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		g = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = D
	goto g
L:
	bv = m.G26
	if P != bv {
		goto Q
	}
	bw = m.G26
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+44))
	by = m.T0[bx].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	C = by
p:
	if C != 0 {
		goto R
	}
	ao = 0
	l = e
	n = ao
	o = ao
	p = d
	goto b
M:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	Q = an
	D = e
	goto o
Q:
	bz = m.G10
	if P == bz {
		bA = m.G10
		bB = *(*int32)(unsafe.Add(a, uint32(bA)+44))
		bC = m.T0[bB].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		C = bC
		goto p
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[19])))
	bF = m.Env.PyObject_Format(m, e, bE)
	a = m.M
	C = bF
	goto p
R:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = bG
	D = C
	goto o
N:
	bK = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	f = bK
	goto O
P:
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G27
	if R != bL {
		goto S
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at <= 1073741823 {
		goto T
	}
	i = f
h:
	s = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = b2 + b3 + b4 + 42
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	T = 25
	U = 31
	V = 2
	W = 7
	az = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aA = ay<<(uint(T)%32)>>(uint(U)%32) + int32(uint32(ay)>>(uint(V)%32))&W | (aw<<(uint(T)%32)>>(uint(U)%32) + int32(uint32(aw)>>(uint(V)%32))&W) | (az<<(uint(T)%32)>>(uint(U)%32) + int32(uint32(az)>>(uint(V)%32))&W)
	aB = 4
	if aA < aB {
		goto U
	}
	X = aB
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(s+220416+X<<2)))
	j = m.Env.PyUnicode_New(m, ax, b5)
	a = m.M
	if j == 0 {
		goto d
	}
	G = X >> 1
	aC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aC&32 == 0 {
		goto W
	}
	if aC&64 != 0 {
		goto X
	}
	aD = 28
Y:
	aE = j + aD
Z:
	aF = int32(base.Ui32(int32(2147483647)) >> (uint(G) % 32))
	if aF < ax {
		goto q
	}
	aG = 0
	r = aG
	Y = aG
aa:
	t = *(*int32)(unsafe.Add(a, uint32(b+64+Y)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u == 0 {
		aL = r
		goto ab
	}
	if aF-u < r {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if Z&32 == 0 {
		goto ac
	}
	if Z&64 != 0 {
		goto ad
	}
	aH = 28
ae:
	aI = t + aH
af:
	if int32(uint32(Z)>>2)&7 != int32(1)<<(uint(G)%32) {
		goto ag
	}
	aJ = u << (uint(G) % 32)
	if aJ == 0 {
		goto i
	}
	base.MemoryCopy(m, int32(int64(aE)+int64(r<<(uint(G)%32))), aI, aJ)
i:
	aL = u + r
ab:
	aM = Y + 4
	if aM != 28 {
		r = aL
		Y = aM
		goto aa
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	v = j
	goto E
u:
	if 1073741823 < S {
		i = F
		goto h
	}
	av = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		i = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = F
	goto h
S:
	bM = m.G26
	if R != bM {
		goto ah
	}
	bN = m.G26
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+44))
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	E = bP
v:
	if E != 0 {
		goto ai
	}
	l = f
	n = 0
	o = g
	p = d
	goto b
T:
	au = at + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	S = au
	F = f
	goto u
ah:
	bQ = m.G10
	if R == bQ {
		bR = m.G10
		bS = *(*int32)(unsafe.Add(a, uint32(bR)+44))
		bT = m.T0[bS].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		E = bT
		goto v
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[19])))
	bW = m.Env.PyObject_Format(m, f, bV)
	a = m.M
	E = bW
	goto v
ai:
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	S = bX
	F = E
	goto u
d:
	l = 0
	n = i
	o = g
	p = d
	goto b
U:
	X = aA
	goto V
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aE = b6
	goto Z
X:
	aD = 20
	goto Y
w:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto d
q:
	b9 = m.G1
	ca = m.G34
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetString(m, cb, b9+55153)
	a = m.M
	goto w
ac:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aI = b7
	goto af
ad:
	aH = 20
	goto ae
ag:
	aK = 0
	b8 = m.Env.PyUnicode_CopyCharacters(m, j, r, t, aK, u)
	a = m.M
	if b8 < aK {
		goto w
	}
	goto i
	goto i
}
func Fn2978(m *base.Module, l0 int32) int32 {
	a := m.M
	var a2, d, a3, S, a4, a5, a6, T, U, r, z, V, W, X, Y, Z int32
	var aa, A, a7, a8, a9, ba, B, ab, C, ac, bb, ad, D, bc, ae, bd int32
	var af, ag, ah, ai, E, aj, ak, F, s, G, H, al, be, am, an, t int32
	var bf, u, bg, ao, ap, aq, ar, I, as, J, bh, bi, bj, at, bk, bl int32
	var au, l, av, aw, ax, ay, bm, bn, az, bo, bp, bq, br, K, bs, bt int32
	var bu, bv, L, bw, bx, aA, by, bz, i, aB, bA, g, bB, aC, bC, bD int32
	var h, aD, bE, aE, j, bF, bG, bH, aF, aG, aH, aI, e, aJ, N, aK int32
	var bI, bJ, bK, aL, bL, bM, bN, v, bO, bP, bQ, bR, f, bS, n, aM int32
	var bT, bU, bV, aN, aO, k, aP, bW, bX, bY, aQ, aR, O, P, w, x int32
	var o, aS, aT, p, q, aU, aV, aW, b, c, bZ, aX, b0, b1, Q, aY int32
	var y, b2, aZ, a0, b3, b4, b5, b6, b7, b8, a1, R int32
	_, _ = bb, bS
	a2 = m.G0
	d = a2 - 256
	m.G0 = d
	a3 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[25])))
	if S == 0 {
		goto o
	}
	if S != l0 {
		goto p
	}
	R = 0
h:
	m.G0 = d + 256
	return R
o:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < T {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = T + 1
q:
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[25]))) = l0
	r = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[26]))) = r
	z = 0
	if r != 0 {
		goto r
	}
	b = z
	c = 1
a:
	bZ = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[25])))
	if aX == 0 {
		goto s
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[26])))
	if b^1|base.B2i32(b1 == 0) != 0 {
		y = aX
		goto t
	}
	Q = m.G1
	Fn2985(m, Q+21721, c, Q+2121)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[25])))
	if aY == 0 {
		goto b
	}
	y = aY
t:
	b2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[25]))) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
b:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[25])))
	if b8 != 0 {
		goto u
	}
	a1 = -1
v:
	R = a1
	goto h
p:
	a4 = m.G1
	a5 = m.G6
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetString(m, a6, a4+119696)
	a = m.M
	R = -1
	goto h
r:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
w:
	W = m.G1
	X = m.Env.PyImport_AddModuleRef(m, W+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[27]))) = X
	if X == 0 {
		b = z
		c = 1
		goto a
	}
	Y = m.G1
	Z = m.Env.PyImport_AddModuleRef(m, Y+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[28]))) = Z
	if Z == 0 {
		b = z
		c = 1
		goto a
	}
	aa = 0
	A = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25])))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[27])))
	a9 = m.Env.PyObject_SetAttrString(m, a7, A+95542, a8)
	a = m.M
	if !(aa <= a9) {
		b = aa
		c = 1
		goto a
	}
	ba = m.G7
	B = *(*int32)(unsafe.Add(a, uint32(ba)))
	if B&-65536 == 51314688 {
		goto x
	}
	ab = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(B) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(B)>>(uint(ab)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C + 21726
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C + 54148
	ac = d + 48
	bb = m.Env.PyOS_snprintf(m, ac, int32(200), C+72410, d+ab)
	a = m.M
	ad = 1
	D = 0
	bc = m.Env.PyErr_WarnEx(m, D, ac, ad)
	a = m.M
	if bc < D {
		b = D
		c = ad
		goto a
	}
x:
	ae = 0
	bd = m.G1
	af = m.Env.PyTuple_New(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[29]))) = af
	if af == 0 {
		b = ae
		c = 1
		goto a
	}
	ag = 0
	ah = m.G1
	ai = m.Env.PyBytes_FromStringAndSize(m, ah+124857, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[30]))) = ai
	if ai == 0 {
		b = ag
		c = 1
		goto a
	}
	E = 0
	aj = m.G1
	ak = m.Env.PyUnicode_FromStringAndSize(m, aj+124857, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[31]))) = ak
	if ak == E {
		b = E
		c = 1
		goto a
	}
	F = 0
	s = F
	G = F
	H = F
y:
	al = m.G1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(al+268048+s))))
	am = be & 63
	an = 0
	t = m.Env.PyUnicode_DecodeUTF8(m, al+268160+G, am, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = t
	if t == an {
		u = t
		goto i
	}
	if uint32(H) < 4 {
		u = t
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(d)+48))
	u = bf
i:
	if u != 0 {
		goto z
	}
	b = 0
	c = 1
	goto a
A:
	aq = m.G1
	ar = m.Env.PyBytes_FromStringAndSize(m, aq+268160+ao, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[32]))) = ar
	I = 0
	as = 1
	if ar == I {
		b = I
		c = as
		goto a
	}
	J = 68
B:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh+969860+J)))
	bj = m.Env.PyObject_Hash(m, bi)
	a = m.M
	if bj == -1 {
		b = I
		c = as
		goto a
	}
	at = J + 4
	if at != 176 {
		J = at
		goto B
	}
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk != 0 {
		goto c
	}
	bl = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	au = 1
	l = m.Env.PyTuple_Pack(m, au, d)
	a = m.M
	if l == 0 {
		goto C
	}
	av = m.G1
	aw = Fn2979(m, 0, av+808864, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[33]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		az = aw
		goto D
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[33])))
	az = bn
D:
	if az != 0 {
		goto j
	}
C:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto j
	}
	b = 1
	c = au
	goto a
z:
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(bg+969860+s+68))) = u
	ao = G + am
	ap = H + 1
	if ap != 26 {
		s = s + 4
		G = ao
		H = ap
		goto y
	}
	goto A
c:
	aW = 1
	b = aW
	c = aW
	goto a
j:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp != 0 {
		goto c
	}
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[34])))
	if br == 0 {
		goto F
	}
	K = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[25])))
	bt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[35])))
	bu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[36])))
	bv = m.Env.PyObject_SetAttr(m, bs, bt, bu)
	a = m.M
	if bv < 0 {
		goto c
	}
F:
	L = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if L == 0 {
		goto c
	}
	bw = m.G1
	bx = m.Env.PyDict_GetItemString(m, L, bw+21726)
	a = m.M
	if bx != 0 {
		goto G
	}
	aA = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[25])))
	bz = m.Env.PyDict_SetItemString(m, L, aA+21726, by)
	a = m.M
	if bz < 0 {
		goto c
	}
G:
	i = m.G1
	aB = m.G16
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37]))) = aB
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38]))) = aB
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39]))) = i + 970028
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40]))) = i + 969996
	bA = Fn2980(m)
	a = m.M
	if bA < 0 {
		goto c
	}
	g = 1
	bB = Fn2981(m)
	a = m.M
	if !(0 <= bB) {
		b = g
		c = 1
		goto a
	}
	aC = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[42])))
	h = Fn2982(m, bD, d+48)
	a = m.M
	if h == 0 {
		b = g
		c = 4
		goto a
	}
	aD = 4
	bE = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[41])))
	j = Fn2983(m, h, aE)
	a = m.M
	if j == 0 {
		O = aD
		P = h
		goto d
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[26])))
	bH = m.Env.PyDict_SetItem(m, bG, aE, j)
	a = m.M
	if bH < 0 {
		w = j
		x = aD
		o = h
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto H
	}
	b = g
	c = 7
	goto a
f:
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		b = g
		c = q
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		b = g
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = g
	c = q
	goto a
e:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if w == 0 {
		b = g
		c = x
		goto a
	}
	p = w
	q = x
	goto f
d:
	w = 0
	x = O
	o = P
	goto e
H:
	aJ = 0
	N = 7
	aK = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[43])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[41])))
	bK = m.Env.PyDict_SetItem(m, e, bI, bJ)
	a = m.M
	if bK < aJ {
		w = aJ
		x = N
		o = e
		goto e
	}
	aL = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[44])))
	bM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[45])))
	bN = m.Env.PyDict_SetItem(m, e, bL, bM)
	a = m.M
	if bN < 0 {
		O = N
		P = e
		goto d
	}
	v = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[26])))
	bR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	f = Fn2984(m, bO, bP, bQ, bR)
	a = m.M
	if f == 0 {
		O = N
		P = e
		goto d
	}
	bS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = e
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
	if n == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	aM = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[26])))
	bU = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[46])))
	bV = m.Env.PyDict_SetItem(m, bT, bU, f)
	a = m.M
	if !(0 <= bV) {
		p = f
		q = 7
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		goto c
	}
	aP = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[26])))
	bX = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[49])))
	bY = m.Env.PyDict_SetItem(m, bW, bX, k)
	a = m.M
	if !(0 <= bY) {
		p = k
		q = 1
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
s:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 != 0 {
		goto b
	}
	b4 = m.G1
	b5 = m.G3
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+21721)
	a = m.M
	goto b
u:
	a1 = 0
	goto v
}
func Fn3704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, L, N, ag, O, bu, bv, n, z, bw, bx, by, A int32
	var ah, k, o, bz, P, p, bA, ai, Q, B, bB, bC, bD, aj, ak, al int32
	var R, am, bE, C, d, e, an, bF, S, bG, t, ao, ap, bH, bI, bJ int32
	var aq, f, ar, as, bK, bL, i, at, au, bM, av, bN, aw, bO, bP, s int32
	var ax, ay, bQ, bR, u, v, az, aA, T, U, aB, aC, D, E, l, q int32
	var aD, w, aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, bS, c, bT, r, bU, j, bV, bW, bX, x, V int32
	var W, aW, aX, X, Y, aY, Z, bY, aa, aZ, bZ, a0, ab, a1, ac, ad int32
	var a2, a3, ae, a4, b0, g, G, b1, b2, a5, H, a6, a7, a8, b3, a9 int32
	var b4, ba, I, bb, bc, bd, be, b5, bf, b6, bg, b7, b8, bh, J, bi int32
	var bj, bk, bl, bm, bn, bo, h, K, bp, bq, br, y int32
	var b9 int64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bt = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == af {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 67568
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 124857
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+124398, b)
	a = m.M
d:
	br = m.G1
	Fn3445(m, br+67555, 914, br+4445)
	a = m.M
	y = 0
e:
	m.G0 = b + 64
	return y
u:
	an = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[51])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[52])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if t == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		f = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	f = t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[54])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto H
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = bO
I:
	if s == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G12
	if bQ == bR {
		goto J
	}
	D = -2147483647
	E = b + 60
	l = 0
	q = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aD = 0
	w = Fn3456(m, q, E, D, aD)
	a = m.M
	if l == aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if w == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = C
	if F == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = w
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		h = w
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = w
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		y = h
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		y = h
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = h
	goto e
K:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
M:
	bE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	C = p
	d = R
	e = bE
	goto u
N:
	if n == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
j:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	P = bz
O:
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto P
	}
	bA = m.G5
	if p != bA {
		goto K
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ai != 0 {
		P = ai
		goto O
	}
	Q = 0
	C = Q
	d = Q
	e = Q
	goto u
s:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	k = A
	goto j
t:
	O = 0
	bu = m.G1
	bv = Fn3571(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, bu+67568, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < O {
		goto N
	}
	if l2 != 0 {
		k = n
		goto j
	}
	if n != 0 {
		k = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 67568
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 124857
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+124398, b+32)
	a = m.M
	goto d
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto t
c:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aV != 0 {
		goto S
	}
	c = 0
T:
	bT = m.G42
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = m.G9
	if c == r {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	if c == j {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto B
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bX&64 == 0 {
		goto B
	}
	if r == 0 {
		goto U
	}
	x = 1
	if c == r {
		g = x
		goto a
	}
	if c == j {
		g = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto V
	}
	W = c
W:
	if W == 0 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aW != r {
		W = aW
		goto W
	}
	g = x
a:
	G = g
l:
	a5 = G
Y:
	if a5 == 0 {
		goto Z
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = a6
	if H == a6 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	b3 = m.G17
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < a9 {
		goto aa
	}
	b4 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b4))) = a9 + 1
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if I == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b5 = m.G17
	if e == 0 {
		h = b5
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = m.G17
	if 1073741823 < bf {
		h = b6
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	b7 = m.G17
	if bg != 0 {
		h = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b8 = m.G17
	h = b8
	goto b
F:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ab
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ap, bI)
	a = m.M
	if bJ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aq = Fn3464(m, S)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
H:
	bP = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = bP
	goto I
J:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
ad:
	T = 2
	U = b + 56
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = T
	E = U
	l = v
	q = u
	goto f
S:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c = bS
	goto T
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	if J == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bo = m.G1
	Fn3445(m, bo+67555, 919, bo+4445)
	a = m.M
	h = 0
	goto b
B:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, c, r)
	a = m.M
	if b1 != 0 {
		goto k
	}
	b2 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	a5 = b2
	goto Y
U:
	a0 = 1
	if c == j {
		g = a0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto ae
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= a1 {
		goto af
	}
	G = 0
	goto l
X:
	bY = m.G24
	if r == bY {
		g = x
		goto a
	}
	aa = c
ag:
	if aa == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aZ != j {
		aa = aZ
		goto ag
	}
	g = x
	goto a
V:
	aX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if !(1 <= aX) {
		G = 0
		goto l
	}
	X = V + 16
	Y = aX + -1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = base.B2i32(aY == r) | base.B2i32(aY == j)
	if Z != 0 {
		g = Z
		goto a
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ai
	}
	g = Z
	goto a
ah:
	bZ = m.G24
	G = base.B2i32(j == bZ)
	goto l
ae:
	ae = c
aj:
	if ae == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a4 != j {
		ae = a4
		goto aj
	}
	g = a0
	goto a
af:
	ac = ab + 16
	ad = a1 + -1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = base.B2i32(a2 == j)
	if a2 == j {
		g = a3
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto al
	}
	g = a3
	goto a
ak:
	b0 = m.G24
	g = base.B2i32(j == b0)
	goto a
}
func Fn3705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, L, N, ag, O, bu, bv, n, z, bw, bx, by, A int32
	var ah, k, o, bz, P, p, bA, ai, Q, B, bB, bC, bD, aj, ak, al int32
	var R, am, bE, C, d, e, an, bF, S, bG, t, ao, ap, bH, bI, bJ int32
	var aq, f, ar, as, bK, bL, i, at, au, bM, av, bN, aw, bO, bP, s int32
	var ax, ay, bQ, bR, u, v, az, aA, T, U, aB, aC, D, E, l, q int32
	var aD, w, aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, bS, c, bT, r, bU, j, bV, bW, bX, x, V int32
	var W, aW, aX, X, Y, aY, Z, bY, aa, aZ, bZ, a0, ab, a1, ac, ad int32
	var a2, a3, ae, a4, b0, g, G, b1, b2, a5, H, a6, a7, a8, b3, a9 int32
	var b4, ba, I, bb, bc, bd, be, b5, bf, b6, bg, b7, b8, bh, J, bi int32
	var bj, bk, bl, bm, bn, bo, h, K, bp, bq, br, y int32
	var b9 int64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bt = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == af {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 67540
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 124857
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+124398, b)
	a = m.M
d:
	br = m.G1
	Fn3445(m, br+67527, 923, br+4445)
	a = m.M
	y = 0
e:
	m.G0 = b + 64
	return y
u:
	an = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[51])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[55])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if t == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		f = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	f = t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[54])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto H
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = bO
I:
	if s == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G12
	if bQ == bR {
		goto J
	}
	D = -2147483647
	E = b + 60
	l = 0
	q = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aD = 0
	w = Fn3456(m, q, E, D, aD)
	a = m.M
	if l == aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if w == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = C
	if F == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = w
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		h = w
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = w
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		y = h
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		y = h
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = h
	goto e
K:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
M:
	bE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	C = p
	d = R
	e = bE
	goto u
N:
	if n == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
j:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	P = bz
O:
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto P
	}
	bA = m.G5
	if p != bA {
		goto K
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ai != 0 {
		P = ai
		goto O
	}
	Q = 0
	C = Q
	d = Q
	e = Q
	goto u
s:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	k = A
	goto j
t:
	O = 0
	bu = m.G1
	bv = Fn3571(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, bu+67540, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < O {
		goto N
	}
	if l2 != 0 {
		k = n
		goto j
	}
	if n != 0 {
		k = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 67540
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 124857
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+124398, b+32)
	a = m.M
	goto d
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto t
c:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aV != 0 {
		goto S
	}
	c = 0
T:
	bT = m.G42
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = m.G9
	if c == r {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	if c == j {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto B
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bX&64 == 0 {
		goto B
	}
	if r == 0 {
		goto U
	}
	x = 1
	if c == r {
		g = x
		goto a
	}
	if c == j {
		g = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto V
	}
	W = c
W:
	if W == 0 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aW != r {
		W = aW
		goto W
	}
	g = x
a:
	G = g
l:
	a5 = G
Y:
	if a5 == 0 {
		goto Z
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = a6
	if H == a6 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	b3 = m.G17
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < a9 {
		goto aa
	}
	b4 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b4))) = a9 + 1
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if I == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b5 = m.G17
	if e == 0 {
		h = b5
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = m.G17
	if 1073741823 < bf {
		h = b6
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	b7 = m.G17
	if bg != 0 {
		h = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b8 = m.G17
	h = b8
	goto b
F:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ab
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ap, bI)
	a = m.M
	if bJ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aq = Fn3464(m, S)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
H:
	bP = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = bP
	goto I
J:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
ad:
	T = 2
	U = b + 56
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = T
	E = U
	l = v
	q = u
	goto f
S:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c = bS
	goto T
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	if J == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bo = m.G1
	Fn3445(m, bo+67527, 928, bo+4445)
	a = m.M
	h = 0
	goto b
B:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, c, r)
	a = m.M
	if b1 != 0 {
		goto k
	}
	b2 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	a5 = b2
	goto Y
U:
	a0 = 1
	if c == j {
		g = a0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto ae
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= a1 {
		goto af
	}
	G = 0
	goto l
X:
	bY = m.G24
	if r == bY {
		g = x
		goto a
	}
	aa = c
ag:
	if aa == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aZ != j {
		aa = aZ
		goto ag
	}
	g = x
	goto a
V:
	aX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if !(1 <= aX) {
		G = 0
		goto l
	}
	X = V + 16
	Y = aX + -1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = base.B2i32(aY == r) | base.B2i32(aY == j)
	if Z != 0 {
		g = Z
		goto a
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ai
	}
	g = Z
	goto a
ah:
	bZ = m.G24
	G = base.B2i32(j == bZ)
	goto l
ae:
	ae = c
aj:
	if ae == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a4 != j {
		ae = a4
		goto aj
	}
	g = a0
	goto a
af:
	ac = ab + 16
	ad = a1 + -1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = base.B2i32(a2 == j)
	if a2 == j {
		g = a3
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto al
	}
	g = a3
	goto a
ak:
	b0 = m.G24
	g = base.B2i32(j == b0)
	goto a
}
func Fn3706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, L, N, ag, O, bu, bv, n, z, bw, bx, by, A int32
	var ah, k, o, bz, P, p, bA, ai, Q, B, bB, bC, bD, aj, ak, al int32
	var R, am, bE, C, d, e, an, bF, S, bG, t, ao, ap, bH, bI, bJ int32
	var aq, f, ar, as, bK, bL, i, at, au, bM, av, bN, aw, bO, bP, s int32
	var ax, ay, bQ, bR, u, v, az, aA, T, U, aB, aC, D, E, l, q int32
	var aD, w, aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, bS, c, bT, r, bU, j, bV, bW, bX, x, V int32
	var W, aW, aX, X, Y, aY, Z, bY, aa, aZ, bZ, a0, ab, a1, ac, ad int32
	var a2, a3, ae, a4, b0, g, G, b1, b2, a5, H, a6, a7, a8, b3, a9 int32
	var b4, ba, I, bb, bc, bd, be, b5, bf, b6, bg, b7, b8, bh, J, bi int32
	var bj, bk, bl, bm, bn, bo, h, K, bp, bq, br, y int32
	var b9 int64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bt = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == af {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 46763
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 124857
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+124398, b)
	a = m.M
d:
	br = m.G1
	Fn3445(m, br+46750, 932, br+4445)
	a = m.M
	y = 0
e:
	m.G0 = b + 64
	return y
u:
	an = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[51])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[56])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if t == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		f = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	f = t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[54])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto H
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = bO
I:
	if s == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G12
	if bQ == bR {
		goto J
	}
	D = -2147483647
	E = b + 60
	l = 0
	q = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aD = 0
	w = Fn3456(m, q, E, D, aD)
	a = m.M
	if l == aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if w == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = C
	if F == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = w
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		h = w
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = w
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		y = h
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		y = h
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = h
	goto e
K:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
M:
	bE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	C = p
	d = R
	e = bE
	goto u
N:
	if n == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
j:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	P = bz
O:
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto P
	}
	bA = m.G5
	if p != bA {
		goto K
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ai != 0 {
		P = ai
		goto O
	}
	Q = 0
	C = Q
	d = Q
	e = Q
	goto u
s:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	k = A
	goto j
t:
	O = 0
	bu = m.G1
	bv = Fn3571(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, bu+46763, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < O {
		goto N
	}
	if l2 != 0 {
		k = n
		goto j
	}
	if n != 0 {
		k = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 46763
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 124857
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+124398, b+32)
	a = m.M
	goto d
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto t
c:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aV != 0 {
		goto S
	}
	c = 0
T:
	bT = m.G42
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = m.G9
	if c == r {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	if c == j {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto B
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bX&64 == 0 {
		goto B
	}
	if r == 0 {
		goto U
	}
	x = 1
	if c == r {
		g = x
		goto a
	}
	if c == j {
		g = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto V
	}
	W = c
W:
	if W == 0 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aW != r {
		W = aW
		goto W
	}
	g = x
a:
	G = g
l:
	a5 = G
Y:
	if a5 == 0 {
		goto Z
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = a6
	if H == a6 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	b3 = m.G17
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < a9 {
		goto aa
	}
	b4 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b4))) = a9 + 1
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if I == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b5 = m.G17
	if e == 0 {
		h = b5
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = m.G17
	if 1073741823 < bf {
		h = b6
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	b7 = m.G17
	if bg != 0 {
		h = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b8 = m.G17
	h = b8
	goto b
F:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ab
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ap, bI)
	a = m.M
	if bJ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aq = Fn3464(m, S)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
H:
	bP = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = bP
	goto I
J:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
ad:
	T = 2
	U = b + 56
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = T
	E = U
	l = v
	q = u
	goto f
S:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c = bS
	goto T
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	if J == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bo = m.G1
	Fn3445(m, bo+46750, 937, bo+4445)
	a = m.M
	h = 0
	goto b
B:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, c, r)
	a = m.M
	if b1 != 0 {
		goto k
	}
	b2 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	a5 = b2
	goto Y
U:
	a0 = 1
	if c == j {
		g = a0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto ae
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= a1 {
		goto af
	}
	G = 0
	goto l
X:
	bY = m.G24
	if r == bY {
		g = x
		goto a
	}
	aa = c
ag:
	if aa == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aZ != j {
		aa = aZ
		goto ag
	}
	g = x
	goto a
V:
	aX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if !(1 <= aX) {
		G = 0
		goto l
	}
	X = V + 16
	Y = aX + -1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = base.B2i32(aY == r) | base.B2i32(aY == j)
	if Z != 0 {
		g = Z
		goto a
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ai
	}
	g = Z
	goto a
ah:
	bZ = m.G24
	G = base.B2i32(j == bZ)
	goto l
ae:
	ae = c
aj:
	if ae == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a4 != j {
		ae = a4
		goto aj
	}
	g = a0
	goto a
af:
	ac = ab + 16
	ad = a1 + -1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = base.B2i32(a2 == j)
	if a2 == j {
		g = a3
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto al
	}
	g = a3
	goto a
ak:
	b0 = m.G24
	g = base.B2i32(j == b0)
	goto a
}
func Fn3707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, L, N, ag, O, bu, bv, n, z, bw, bx, by, A int32
	var ah, k, o, bz, P, p, bA, ai, Q, B, bB, bC, bD, aj, ak, al int32
	var R, am, bE, C, d, e, an, bF, S, bG, t, ao, ap, bH, bI, bJ int32
	var aq, f, ar, as, bK, bL, i, at, au, bM, av, bN, aw, bO, bP, s int32
	var ax, ay, bQ, bR, u, v, az, aA, T, U, aB, aC, D, E, l, q int32
	var aD, w, aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, bS, c, bT, r, bU, j, bV, bW, bX, x, V int32
	var W, aW, aX, X, Y, aY, Z, bY, aa, aZ, bZ, a0, ab, a1, ac, ad int32
	var a2, a3, ae, a4, b0, g, G, b1, b2, a5, H, a6, a7, a8, b3, a9 int32
	var b4, ba, I, bb, bc, bd, be, b5, bf, b6, bg, b7, b8, bh, J, bi int32
	var bj, bk, bl, bm, bn, bo, h, K, bp, bq, br, y int32
	var b9 int64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bt = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == af {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 11479
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 124857
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+124398, b)
	a = m.M
d:
	br = m.G1
	Fn3445(m, br+11466, 941, br+4445)
	a = m.M
	y = 0
e:
	m.G0 = b + 64
	return y
u:
	an = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[51])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[57])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if t == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		f = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	f = t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[54])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto H
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = bO
I:
	if s == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G12
	if bQ == bR {
		goto J
	}
	D = -2147483647
	E = b + 60
	l = 0
	q = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aD = 0
	w = Fn3456(m, q, E, D, aD)
	a = m.M
	if l == aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if w == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = C
	if F == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = w
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		h = w
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = w
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		y = h
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		y = h
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = h
	goto e
K:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
M:
	bE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	C = p
	d = R
	e = bE
	goto u
N:
	if n == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
j:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	P = bz
O:
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto P
	}
	bA = m.G5
	if p != bA {
		goto K
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ai != 0 {
		P = ai
		goto O
	}
	Q = 0
	C = Q
	d = Q
	e = Q
	goto u
s:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	k = A
	goto j
t:
	O = 0
	bu = m.G1
	bv = Fn3571(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, bu+11479, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < O {
		goto N
	}
	if l2 != 0 {
		k = n
		goto j
	}
	if n != 0 {
		k = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 11479
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 124857
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+124398, b+32)
	a = m.M
	goto d
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto t
c:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aV != 0 {
		goto S
	}
	c = 0
T:
	bT = m.G42
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = m.G9
	if c == r {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	if c == j {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto B
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bX&64 == 0 {
		goto B
	}
	if r == 0 {
		goto U
	}
	x = 1
	if c == r {
		g = x
		goto a
	}
	if c == j {
		g = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto V
	}
	W = c
W:
	if W == 0 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aW != r {
		W = aW
		goto W
	}
	g = x
a:
	G = g
l:
	a5 = G
Y:
	if a5 == 0 {
		goto Z
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = a6
	if H == a6 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	b3 = m.G17
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < a9 {
		goto aa
	}
	b4 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b4))) = a9 + 1
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if I == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b5 = m.G17
	if e == 0 {
		h = b5
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = m.G17
	if 1073741823 < bf {
		h = b6
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	b7 = m.G17
	if bg != 0 {
		h = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b8 = m.G17
	h = b8
	goto b
F:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ab
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ap, bI)
	a = m.M
	if bJ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aq = Fn3464(m, S)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
H:
	bP = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = bP
	goto I
J:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
ad:
	T = 2
	U = b + 56
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = T
	E = U
	l = v
	q = u
	goto f
S:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c = bS
	goto T
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	if J == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bo = m.G1
	Fn3445(m, bo+11466, 946, bo+4445)
	a = m.M
	h = 0
	goto b
B:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, c, r)
	a = m.M
	if b1 != 0 {
		goto k
	}
	b2 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	a5 = b2
	goto Y
U:
	a0 = 1
	if c == j {
		g = a0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto ae
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= a1 {
		goto af
	}
	G = 0
	goto l
X:
	bY = m.G24
	if r == bY {
		g = x
		goto a
	}
	aa = c
ag:
	if aa == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aZ != j {
		aa = aZ
		goto ag
	}
	g = x
	goto a
V:
	aX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if !(1 <= aX) {
		G = 0
		goto l
	}
	X = V + 16
	Y = aX + -1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = base.B2i32(aY == r) | base.B2i32(aY == j)
	if Z != 0 {
		g = Z
		goto a
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ai
	}
	g = Z
	goto a
ah:
	bZ = m.G24
	G = base.B2i32(j == bZ)
	goto l
ae:
	ae = c
aj:
	if ae == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a4 != j {
		ae = a4
		goto aj
	}
	g = a0
	goto a
af:
	ac = ab + 16
	ad = a1 + -1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = base.B2i32(a2 == j)
	if a2 == j {
		g = a3
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto al
	}
	g = a3
	goto a
ak:
	b0 = m.G24
	g = base.B2i32(j == b0)
	goto a
}
func Fn3755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, T, a9, r, U, B, V, C, W, D, ba, bb, E, X, F int32
	var Y, s, bc, bd, be, G, bf, bg, Z, H, I, aa, bh, ab, ac, J int32
	var i, j, bi, bj, bk, bl, ad, bm, ae, bn, af, K, bo, ag, bp, bq int32
	var c, ah, ai, L, br, aj, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, t, ak, al, bD, bE, g, N, am, an, ao, ap, bF, O, bG, k int32
	var aq, ar, bH, bI, bJ, as, f, P, bK, bL, l, bM, bN, Q, R, at int32
	var au, av, aw, n, ax, ay, bO, az, o, u, aA, aB, aC, aD, aE, aF int32
	var p, aG, aH, aI, aJ, aK, aL, aM, S, aN, aO, aP, aQ, aR, d, e int32
	var h, v, aS, aT, aU, aV, aW, aX, aY, w, aZ, a0, x, a1, a2, q int32
	var y, bP, bQ, bR, z, a3, a4, A, a5, a6, a7 int32
	var bS int64
	_, _ = be, bR
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bS = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto m
	}
	U = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 45751
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27538
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, s+124398, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a7 = m.G1
	Fn3445(m, a7+45738, 1433, a7+4445)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 45751
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, y+124398, b+32)
	a = m.M
	goto c
C:
	q = i + 2
	goto b
D:
	q = i + 3
	goto b
f:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	bn = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[60])))
	K = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ag == ae {
		goto E
	}
	bp = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, K, af)
	a = m.M
	c = bp
F:
	ah = 1439
	ai = 0
	if c != 0 {
		goto G
	}
	d = ai
	e = 0
	h = ah
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aW = m.G1
	Fn3445(m, aW+45738, h, aW+4445)
	a = m.M
	if e == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
o:
	Z = (2 - l2) & 3
	if Z == 0 {
		J = l2
		goto H
	}
	H = l2
	I = b + 80 + l2<<2
	aa = Z
I:
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if bh == 0 {
		q = H
		goto b
	}
	ab = H + 1
	ac = aa + -1
	if ac != 0 {
		H = ab
		I = I + 4
		aa = ac
		goto I
	}
	J = ab
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 80 + J<<2
J:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if bi == 0 {
		q = i
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bj != 0 {
		goto K
	}
	q = i + 1
	goto b
z:
	G = 0
	bf = m.G1
	bg = Fn3571(m, l3, U, b+64, G, b+80, l2, r, bf+45751, G)
	a = m.M
	if bg < G {
		goto c
	}
	goto o
m:
	if l2 != 2 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	ba = m.G1
	bb = Fn3571(m, l3, U, b+64, D, b+80, l2, r, ba+45751, D)
	a = m.M
	if bb < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
K:
	bk = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bk == 0 {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bl == 0 {
		goto D
	}
	ad = i + 4
	if ad != 2 {
		i = ad
		j = j + 16
		goto J
	}
	goto f
E:
	bq = m.Env.PyObject_GetAttr(m, K, af)
	a = m.M
	c = bq
	goto F
G:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G27
	if L != br {
		goto P
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
R:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[61])))
	g = Fn3655(m, b+92, bE)
	a = m.M
	if g != 0 {
		goto S
	}
	d = ai
	e = 0
	h = ah
	goto a
q:
	d = 0
	e = g
	h = 1440
	goto a
r:
	d = 0
	e = aQ
	h = aR
	goto a
s:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aQ = aO
	aR = aP
	goto r
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ < 1073741824 {
		goto U
	}
	aK = m.G1
	Fn3445(m, aK+45738, 1439, aK+4445)
	a = m.M
	goto g
P:
	bs = m.G26
	if L != bs {
		goto V
	}
	bt = m.G26
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+44))
	bv = m.T0[bu].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = bv
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	if t == 0 {
		goto T
	}
	goto R
V:
	bw = m.G10
	if L == bw {
		bx = m.G10
		by = *(*int32)(unsafe.Add(a, uint32(bx)+44))
		bz = m.T0[by].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = bz
		goto t
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[62])))
	bC = m.Env.PyObject_Format(m, c, bB)
	a = m.M
	t = bC
	goto t
S:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	ap = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[51])))
	O = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[63])))
	bG = *(*int32)(unsafe.Add(a, uint32(O)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bF, O, bG)
	a = m.M
	if k == ao {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		f = k
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aq + 1
	f = k
v:
	P = 1440
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[64])))
	l = m.Env.PyUnicode_Concat(m, g, bL)
	a = m.M
	if l == 0 {
		d = f
		e = g
		h = P
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bN = m.G12
	if bM == bN {
		goto X
	}
	n = f
	ax = b + 68
	ay = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	az = 0
	o = Fn3456(m, n, ax, ay, az)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if u == az {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if o == 0 {
		aQ = g
		aR = P
		goto r
	}
	p = 0
	Fn3493(m, o, p, p, p)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		d = p
		e = g
		h = P
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	aI = 1440
	if aH == 0 {
		aN = o
		aO = g
		aP = aI
		goto s
	}
	d = p
	e = g
	h = aI
	goto a
W:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto Z
	}
	bH = m.G22
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ar, bI)
	a = m.M
	if bJ == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	as = Fn3464(m, O)
	a = m.M
	if as == 0 {
		goto q
	}
	f = as
	goto v
X:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
aa:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ab:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	n = R
	ax = b + 64
	ay = 2
	goto Y
U:
	aL = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aM = 1439
	S = 0
	if aL != 0 {
		d = S
		e = S
		h = aM
		goto a
	}
	aN = c
	aO = S
	aP = aM
	goto s
}
func Fn4387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aZ, b, a0, z, A, J, a1, a2, i, t, a3, a4, a5, u, K int32
	var d, L, a6, B, a7, k, N, v, a8, a9, ba, O, P, Q, bb, bc int32
	var bd, R, f, S, T, be, bf, U, l, V, W, bg, bh, C, D, X int32
	var Y, Z, aa, n, ab, j, ac, bi, bj, c, ad, ae, af, ag, ah, ai int32
	var aj, bk, bl, ak, bm, E, al, am, F, bn, bo, bp, bq, an, br, bs int32
	var bt, G, ao, ap, H, o, aq, ar, e, as, at, bu, au, p, bv, bw int32
	var av, aw, ax, ay, az, aA, bx, aB, by, bz, bA, aC, w, q, aD, aE int32
	var aF, aG, aH, h, aI, bB, bC, x, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var r, aR, aS, aT, aU, aV, g, y, aW, aX, aY, s int32
	var bD int64
	_, _, _, _, _ = a5, ba, bq, bt, bA
	I = 0
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	a0 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	if l3 == I {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 114837
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 124857
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+124398, b+48)
	a = m.M
a:
	aY = m.G1
	Fn4106(m, aY+114819, 1684, aY+3479)
	a = m.M
	s = 0
e:
	m.G0 = b + 128
	return s
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		s = g
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		s = g
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		s = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = g
	goto e
f:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aV = m.G1
	Fn4106(m, aV+114819, 1685, aV+3479)
	a = m.M
	g = 0
	goto b
c:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	x = m.Env.PyObject_VectorcallMethod(m, bC, b+112, int32(-2147483646), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if x == 0 {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		r = aN
		goto p
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	r = aP
p:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		g = r
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		g = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = r
	goto b
q:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if q == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aH = m.G1
	Fn4106(m, aH+114819, 1685, aH+3479)
	a = m.M
	g = 0
	goto b
d:
	aC = m.G1
	Fn4106(m, aC+114819, 1685, aC+3479)
	a = m.M
	g = 0
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
G:
	T = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	U = 0
	l = m.Env.PyObject_VectorcallMethod(m, bf, b+112, int32(-2147483646), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if l == 0 {
		w = f
		q = U
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = m.G12
	if bg == bh {
		goto H
	}
	n = f
	ab = b + 116
	j = 0
	ac = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	c = Fn4115(m, n, ab, ac)
	a = m.M
	if j == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if c == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G13
	if aj == bk {
		goto J
	}
	bl = m.G14
	if aj != bl {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak != 1 {
		F = ak
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if al <= 1073741823 {
		ap = al
		H = E
		goto w
	}
	o = E
x:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		h = o
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar == 0 {
		ax = o
		ay = c
		goto y
	}
	h = o
	goto c
L:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto M
	}
	bb = m.G22
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, Q, bc)
	a = m.M
	if bd == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	R = Fn4119(m, B)
	a = m.M
	if R == 0 {
		goto d
	}
	f = R
	goto h
N:
	if i == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	L = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[66])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[67])))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a6, B, a7)
	a = m.M
	if k == 0 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		f = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	f = k
	goto h
k:
	if l2 != 1 {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	d = u
	goto j
l:
	a1 = m.G1
	a2 = Fn4198(m, l3, l1+l2<<2, b+112, b+108, l2, z, a1+114837)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a2 < 0 {
		goto N
	}
	if l2 != 0 {
		d = i
		goto j
	}
	if i != 0 {
		d = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t + 114837
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t + 124857
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+124398, b+80)
	a = m.M
	goto a
C:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto l
H:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
R:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto z
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	n = C
	ab = b + 112
	j = D
	ac = 3
	goto I
S:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bx = Fn4247(m)
	a = m.M
	if bx != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 27538
	by = m.G9
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, aB+52812, b+32)
	a = m.M
	goto d
y:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	h = ax
	goto c
K:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto B
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	p = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if p == 0 {
		goto S
	}
	bv = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bw = Fn4252(m, bv, 1)
	a = m.M
	if bw < 0 {
		w = p
		q = e
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		h = p
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		h = p
		goto c
	}
	ax = p
	ay = e
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
	o = H
	goto x
T:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= ao {
		o = G
		goto x
	}
	ap = ao
	H = G
	goto w
v:
	if F < 2 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	bn = m.G1
	bo = m.G9
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, bn+124482, b)
	a = m.M
	goto f
J:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am == 1 {
		goto T
	}
	F = am
	goto v
U:
	if F < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an + 27538
	br = m.G9
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, an+52812, b+16)
	a = m.M
	goto f
F:
	aQ = m.G1
	Fn4106(m, aQ+114819, 1686, aQ+3479)
	a = m.M
	r = 0
	goto p
}
func Fn4388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aZ, b, a0, z, A, J, a1, a2, i, t, a3, a4, a5, u, K int32
	var d, L, a6, B, a7, k, N, v, a8, a9, ba, O, P, Q, bb, bc int32
	var bd, R, f, S, T, be, bf, U, l, V, W, bg, bh, C, D, X int32
	var Y, Z, aa, n, ab, j, ac, bi, bj, c, ad, ae, af, ag, ah, ai int32
	var aj, bk, bl, ak, bm, E, al, am, F, bn, bo, bp, bq, an, br, bs int32
	var bt, G, ao, ap, H, o, aq, ar, e, as, at, bu, au, p, bv, bw int32
	var av, aw, ax, ay, az, aA, bx, aB, by, bz, bA, aC, w, q, aD, aE int32
	var aF, aG, aH, h, aI, bB, bC, x, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var r, aR, aS, aT, aU, aV, g, y, aW, aX, aY, s int32
	var bD int64
	_, _, _, _, _ = a5, ba, bq, bt, bA
	I = 0
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	a0 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	if l3 == I {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 113070
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 124857
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+124398, b+48)
	a = m.M
a:
	aY = m.G1
	Fn4106(m, aY+113052, 1689, aY+3479)
	a = m.M
	s = 0
e:
	m.G0 = b + 128
	return s
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		s = g
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		s = g
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		s = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = g
	goto e
f:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aV = m.G1
	Fn4106(m, aV+113052, 1690, aV+3479)
	a = m.M
	g = 0
	goto b
c:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	x = m.Env.PyObject_VectorcallMethod(m, bC, b+112, int32(-2147483646), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if x == 0 {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		r = aN
		goto p
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	r = aP
p:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		g = r
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		g = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = r
	goto b
q:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if q == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aH = m.G1
	Fn4106(m, aH+113052, 1690, aH+3479)
	a = m.M
	g = 0
	goto b
d:
	aC = m.G1
	Fn4106(m, aC+113052, 1690, aC+3479)
	a = m.M
	g = 0
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
G:
	T = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	U = 0
	l = m.Env.PyObject_VectorcallMethod(m, bf, b+112, int32(-2147483646), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if l == 0 {
		w = f
		q = U
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = m.G12
	if bg == bh {
		goto H
	}
	n = f
	ab = b + 116
	j = 0
	ac = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	c = Fn4115(m, n, ab, ac)
	a = m.M
	if j == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if c == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G13
	if aj == bk {
		goto J
	}
	bl = m.G14
	if aj != bl {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak != 1 {
		F = ak
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if al <= 1073741823 {
		ap = al
		H = E
		goto w
	}
	o = E
x:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		h = o
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar == 0 {
		ax = o
		ay = c
		goto y
	}
	h = o
	goto c
L:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto M
	}
	bb = m.G22
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, Q, bc)
	a = m.M
	if bd == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	R = Fn4119(m, B)
	a = m.M
	if R == 0 {
		goto d
	}
	f = R
	goto h
N:
	if i == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	L = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[66])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[67])))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a6, B, a7)
	a = m.M
	if k == 0 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		f = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	f = k
	goto h
k:
	if l2 != 1 {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	d = u
	goto j
l:
	a1 = m.G1
	a2 = Fn4198(m, l3, l1+l2<<2, b+112, b+108, l2, z, a1+113070)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a2 < 0 {
		goto N
	}
	if l2 != 0 {
		d = i
		goto j
	}
	if i != 0 {
		d = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t + 113070
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t + 124857
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+124398, b+80)
	a = m.M
	goto a
C:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto l
H:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
R:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto z
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	n = C
	ab = b + 112
	j = D
	ac = 3
	goto I
S:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bx = Fn4247(m)
	a = m.M
	if bx != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 27538
	by = m.G9
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, aB+52812, b+32)
	a = m.M
	goto d
y:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	h = ax
	goto c
K:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto B
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	p = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if p == 0 {
		goto S
	}
	bv = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bw = Fn4252(m, bv, 1)
	a = m.M
	if bw < 0 {
		w = p
		q = e
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		h = p
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		h = p
		goto c
	}
	ax = p
	ay = e
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
	o = H
	goto x
T:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= ao {
		o = G
		goto x
	}
	ap = ao
	H = G
	goto w
v:
	if F < 2 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	bn = m.G1
	bo = m.G9
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, bn+124482, b)
	a = m.M
	goto f
J:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am == 1 {
		goto T
	}
	F = am
	goto v
U:
	if F < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an + 27538
	br = m.G9
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, an+52812, b+16)
	a = m.M
	goto f
F:
	aQ = m.G1
	Fn4106(m, aQ+113052, 1691, aQ+3479)
	a = m.M
	r = 0
	goto p
}
func Fn6008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aS, b, L, r, N, A, O, B, P, C, Q, aT, aU, D, R int32
	var E, S, F, T, s, aV, aW, aX, aY, aZ, U, V, G, H, a0, I int32
	var J, j, k, a1, a2, a3, a4, W, d, X, f, l, Y, a5, a6, c int32
	var Z, aa, ab, ac, ad, ae, n, af, a7, a8, e, ag, ah, ai, aj, ak int32
	var a9, ba, al, t, am, bb, bc, bd, be, u, an, ao, bf, bg, bh, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, o, aA, h, i, aB, aC int32
	var aD, aE, g, v, aF, aG, aH, aI, aJ, aK, p, w, bi, bj, bk, x int32
	var aL, aM, y, aN, aO, z, aP, aQ, aR, q int32
	var bl, bm int64
	_, _ = aX, bk
	K = 0
	aS = m.G0
	b = aS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == K {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto m
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 47847
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27538
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+124398, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aR = m.G1
	Fn5680(m, aR+47796, 823, aR+3791)
	a = m.M
	q = 0
f:
	m.G0 = b + 96
	return q
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 47847
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, w+124398, b+32)
	a = m.M
	goto d
C:
	p = k + 2
	goto a
D:
	p = k + 3
	goto a
E:
	p = l2 + H
	goto a
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
F:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	Y = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483645), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if c == 0 {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
I:
	ae = 0
	n = m.Env.PyList_New(m, ae)
	a = m.M
	if n == ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	af = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if e != 0 {
		goto K
	}
	o = 825
h:
	aA = m.G1
	Fn5680(m, aA+47796, o, aA+3791)
	a = m.M
	h = e
	i = 0
k:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if h == 0 {
		g = i
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		g = i
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = i
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if f == 0 {
		q = g
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		q = g
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		q = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = g
	goto f
v:
	U = 3
	V = l2 & U
	if V == U {
		J = l2
		goto L
	}
	G = b + 80 + l2<<2
	H = 0
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a0 == 0 {
		goto E
	}
	I = H + 1
	if V^I != 3 {
		G = G + 4
		H = I
		goto M
	}
	J = l2 + I
L:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + J<<2
	k = J
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		p = k
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto O
	}
	p = k + 1
	goto a
z:
	aY = m.G1
	aZ = Fn5882(m, l3, N, b+64, b+80, l2, r, aY+47847)
	a = m.M
	if aZ < 0 {
		goto d
	}
	goto v
m:
	if l2 != 3 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto g
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aT = m.G1
	aU = Fn5882(m, l3, N, b+64, b+80, l2, r, aT+47847)
	a = m.M
	if aU < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto v
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto o
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto D
	}
	W = k + 4
	if W != 3 {
		j = j + 16
		k = W
		goto N
	}
	goto g
H:
	az = m.G1
	Fn5680(m, az+47796, 824, az+3791)
	a = m.M
	g = 0
	goto b
J:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ax = m.G1
	Fn5680(m, ax+47796, 825, ax+3791)
	a = m.M
	ay = 0
	h = ay
	i = ay
	goto k
G:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	au = m.G1
	Fn5680(m, au+47796, 824, au+3791)
	a = m.M
	g = 0
	goto b
K:
	ak = m.Env.PySequence_Contains(m, e, f)
	a = m.M
	if !(0 <= ak) {
		o = 830
		goto h
	}
	if ak != 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ba = m.G14
	if a9 != ba {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if al <= t {
		goto y
	}
	if t <= al>>1 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t + 1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bb+t<<2))) = f
c:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[76])))
	bh = m.Env.PyObject_SetItem(m, d, bg, c)
	a = m.M
	if 0 <= bh {
		goto X
	}
	o = 832
	goto h
V:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	u = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483646), int32(0))
	a = m.M
	if u != 0 {
		goto Y
	}
	o = 831
	goto h
y:
	bc = m.Env.PyList_Append(m, e, f)
	a = m.M
	if 0 <= bc {
		goto c
	}
	o = 831
	goto h
Y:
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
X:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		h = e
		i = ap
		goto k
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	h = e
	i = ar
	goto k
}
func Fn6808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a5, b, a6, H, I, Y, a7, a8, o, y, a9, ba, bb, z, Z int32
	var J, K, bc, bd, be, bf, aa, bg, ab, bh, A, bi, bj, bk, ac, ad int32
	var f, ae, L, bl, bm, af, B, c, ag, p, bn, N, q, bo, ah, O int32
	var ai, P, aj, bp, u, j, k, ak, bq, Q, br, v, al, am, bs, bt int32
	var bu, an, R, S, l, bv, ao, bw, ap, bx, by, e, aq, ar, as, at int32
	var au, av, aw, bz, bA, bB, bC, d, ax, ay, bD, az, bE, aA, bF, bG int32
	var r, aB, aC, aD, C, T, aE, aF, aG, aH, aI, aJ, w, aK, bH, bI int32
	var bJ, bK, aL, aM, s, aN, aO, U, aP, aQ, V, aR, aS, D, aT, aU int32
	var g, n, E, aV, aW, F, aX, aY, aZ, W, h, i, a0, a1, t, G int32
	var a2, a3, a4, x int32
	var bL int64
	_, _ = bb, bk
	X = 0
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	a6 = m.G1
	bL = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	if l3 == X {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto c
	}
	if H == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 56796
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 124857
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, A+124398, b)
	a = m.M
c:
	a4 = m.G1
	Fn6727(m, a4+56760, 50, a4+2011)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		x = t
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		x = t
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		x = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = t
	goto e
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		t = i
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		t = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = i
	goto f
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	aZ = m.G1
	Fn6727(m, aZ+56760, n, aZ+2011)
	a = m.M
	W = 0
	if g == W {
		t = W
		goto f
	}
	h = g
	i = W
	goto b
d:
	Fn6709(m, w)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6709(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bI = m.G36
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = Fn6810(m, p, bJ)
	a = m.M
	if bK != 0 {
		goto B
	}
	Fn6811(m, p, j, u, k)
	a = m.M
	g = c
	n = 59
	goto a
o:
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[82])))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto C
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l, ao)
	a = m.M
	e = bx
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if e == 0 {
		w = l
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+52))
	av = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if av == as {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto q
	}
	bz = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	d = bz
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto E
	}
	w = 0
	goto d
F:
	g = f
	n = 57
	goto a
s:
	if ag == 0 {
		goto G
	}
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(p)+92))
	N = bn
H:
	q = *(*int32)(unsafe.Add(a, uint32(N)))
	if q == 0 {
		goto I
	}
	bo = m.G5
	if q != bo {
		goto J
	}
I:
	ah = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ah != 0 {
		N = ah
		goto H
	}
	O = 0
	u = O
	j = O
	k = O
K:
	ak = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[83])))
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[84])))
	br = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bq, Q, br)
	a = m.M
	if v == 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = al + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	l = v
	goto o
N:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	if f != 0 {
		goto O
	}
	g = K
	n = 56
	goto a
P:
	if o == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
i:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[85])))
	be = m.Env.PyObject_GetOptionalAttr(m, J, bd, b+56)
	a = m.M
	if be != 0 {
		goto N
	}
	bf = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < aa {
		goto Q
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = aa + 1
Q:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	bh = m.G5
	c = bh
	ag = ab
	goto s
m:
	if l2 != 1 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	J = z
	goto i
n:
	a7 = m.G1
	a8 = Fn6809(m, l3, l1+l2<<2, b+56, b+64, l2, H, a7+56796)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a8 < 0 {
		goto P
	}
	if l2 != 0 {
		J = o
		goto i
	}
	if o != 0 {
		J = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 56796
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 124857
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124398, b+32)
	a = m.M
	goto c
z:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto n
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ae = m.G18
	L = base.B2i32(f == ae)
	if f == ae {
		B = L
		goto j
	}
	bl = m.G17
	if f == bl {
		B = L
		goto j
	}
	bm = m.G5
	if f == bm {
		B = L
		goto j
	}
	af = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if af < 0 {
		goto F
	}
	B = af
j:
	c = f
	ag = B
	goto s
G:
	S = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	if S != 0 {
		goto T
	}
	g = c
	n = 63
	goto a
J:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
U:
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
V:
	bp = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	u = q
	j = P
	k = bp
	goto K
L:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto t
	}
	bs = m.G22
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, am, bt)
	a = m.M
	if bu != 0 {
		goto W
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	w = an
	goto d
t:
	R = Fn6729(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	if R != 0 {
		l = R
		goto o
	}
	w = 0
	goto d
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h = c
	i = S
	goto b
C:
	by = m.Env.PyObject_GetAttr(m, l, ao)
	a = m.M
	e = by
	goto D
q:
	if au == 0 {
		goto X
	}
	bA = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bA != 0 {
		bB = Fn6730(m, e, c)
		a = m.M
		d = bB
		goto r
	}
X:
	bC = Fn6731(m, e, c)
	a = m.M
	d = bC
	goto r
E:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	bD = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[86])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aA == 0 {
		goto Y
	}
	bF = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	r = bF
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	if r == 0 {
		w = d
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+92))
	C = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = u
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	if C == T {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if k == 0 {
		h = c
		i = r
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		h = c
		i = r
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		h = c
		i = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = c
	i = r
	goto b
Y:
	bG = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	r = bG
	goto Z
B:
	aL = m.G1
	Fn6727(m, aL+56760, 59, aL+2011)
	a = m.M
	Fn6812(m, p, b+72, b+76, b+68)
	a = m.M
	aM = m.Env.PyDict_New(m)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM == 0 {
		goto aa
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn6811(m, p, j, u, k)
	a = m.M
	h = c
	i = aM
	goto b
aa:
	Fn6811(m, p, j, u, k)
	a = m.M
	D = 62
	if s == 0 {
		g = c
		n = D
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		g = c
		n = D
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		g = c
		n = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = c
	n = D
	goto a
}
func Fn6987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bJ, d, b, bK, bL, am, bM, bN, bO, r, an, ao, bP, bQ, e, ap int32
	var aq, ar, bR, bS, as, at, au, H, bT, av, bU, I, J, K, V, aw int32
	var ax, ay, az, aA, aB, bV, bW, A, s, h, t, i, bX, bY, aC, bZ int32
	var W, aD, X, aE, Y, aF, Z, aG, aH, b0, b1, b2, u, aI, aJ, aK int32
	var aL, aM, aa, c, ab, g, aN, b3, b4, aO, aP, L, aQ, b5, aR, ac int32
	var aS, aT, B, b6, b7, b8, b9, aU, aV, ca, cb, cc, N, aW, ad, aX int32
	var aY, ae, aZ, C, D, a0, a1, f, a2, a3, cd, af, j, E, ce, cf int32
	var a4, a5, a6, a7, a8, F, G, O, a9, ba, P, bb, bc, cg, ch, ag int32
	var bd, ci, be, Q, bf, bg, R, ah, bh, cj, bi, ai, bj, ck, bk, S int32
	var bl, bm, bn, bo, bp, bq, br, cl, bs, bt, cm, cn, co, k, l, aj int32
	var ak, bu, bv, n, o, p, bw, bx, by, bz, v, w, x, y, z, bA int32
	var bB, bC, bD, bE, bF, bG, bH, q, al, cp, bI, T, U int32
	_, _, _ = b9, cc, co
	bJ = m.G0
	d = bJ - 48
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bK {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		U = 0
	}
h:
	m.G0 = d + 48
	return U
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6875(m, l0)
	a = m.M
	U = T
	goto h
a:
	al = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cp == al {
		T = al
		goto d
	}
	bI = m.G1
	Fn6976(m)
	a = m.M
	Fn6861(m, bI+97929, q, bI+2570)
	a = m.M
	T = al
	goto d
i:
	if w == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if z == 0 {
		q = v
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		q = v
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		q = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = v
	goto a
q:
	v = bw
	w = bx
	x = by
	y = bz
	z = 0
	goto i
b:
	bw = n
	bx = o
	by = p
	bz = 0
	goto q
c:
	aj = 77
	ak = 0
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		n = aj
		o = l
		p = ak
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		n = aj
		o = l
		p = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = aj
	o = l
	p = ak
	goto b
r:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = m.G13
	if aN == b3 {
		goto J
	}
	b4 = m.G14
	if aN != b4 {
		goto K
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 2 {
		B = aO
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		aR = aP
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = b5
L:
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aS <= 1073741823 {
		aY = L
		ae = ac
		aZ = aS
		goto t
	}
	C = L
	D = ac
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		F = C
		G = D
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 == 0 {
		a6 = c
		a7 = C
		a8 = D
		goto v
	}
	F = C
	G = D
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	if O == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	if P == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ch = m.G5
	if cg != ch {
		goto M
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bd {
		be = ag
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bd + 1
	ci = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = ci
N:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	U = be
	goto h
f:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		T = aK
		goto d
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	T = aM
	goto d
O:
	aG = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aG != 0 {
		aa = A
		c = aG
		ab = s
		g = h
		goto r
	}
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		u = h
		goto f
	}
	b0 = m.G25
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = Fn6887(m, aH, b1)
	a = m.M
	if b2 != 0 {
		goto P
	}
	n = 77
	o = h
	p = 0
	goto b
x:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = m.G14
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bX != bY {
		goto Q
	}
	if aC <= t {
		u = i
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bZ+t<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if aD < 1073741824 {
		Y = W
		aF = aD
		goto y
	}
	Z = W
z:
	aa = t + 1
	c = Z
	ab = 0
	g = i
	goto r
g:
	if s != 0 {
		goto O
	}
	t = A
	i = h
	goto x
A:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = bW
	s = bV
	h = aB
	goto g
I:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	if l2 != 0 {
		aB = az
		goto A
	}
	n = 81
	o = az
	p = aA
	goto b
H:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	if l2 != 0 {
		aB = ax
		goto A
	}
	n = 79
	o = ax
	p = ay
	goto b
G:
	bL = m.G5
	if l2 == bL {
		goto R
	}
	am = 75
	if l2 == 0 {
		q = am
		goto a
	}
	bM = m.G1
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetString(m, bO, bM+36494)
	a = m.M
	q = am
	goto a
R:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
S:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ao
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = r
	e = m.Env.PyObject_VectorcallMethod(m, bQ, d+40, int32(-2147483647), ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto B
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if e == 0 {
		q = 77
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = m.G14
	if ar == bR {
		goto T
	}
	bS = m.G13
	if ar != bS {
		goto U
	}
T:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as <= 1073741823 {
		goto V
	}
	t = 0
	i = e
	goto x
C:
	if 1073741823 < V {
		A = I
		s = J
		h = K
		goto g
	}
	aw = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		A = I
		s = J
		h = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	A = I
	s = J
	h = K
	goto g
U:
	H = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if H != 0 {
		goto W
	}
	k = e
	l = 0
	goto c
V:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	au = 0
	I = au
	J = au
	K = e
	V = at
	goto C
W:
	bT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if av == 0 {
		k = e
		l = H
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	I = -1
	J = av
	K = H
	V = bU
	goto C
y:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
	Z = Y
	goto z
Q:
	if aC <= t {
		u = i
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(i+t<<2+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		Z = X
		goto z
	}
	Y = X
	aF = aE
	goto y
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	u = h
	goto f
D:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bq = 77
	br = 0
	cl = Fn6975(m)
	a = m.M
	if cl != 0 {
		bw = bq
		bx = g
		by = j
		bz = br
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bn
	bs = m.G1
	if j != 0 {
		goto X
	}
	bt = 27538
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bs + bt
	cm = m.G9
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, bs+52812, d+32)
	a = m.M
	v = bq
	w = g
	x = j
	y = br
	z = 0
	goto i
v:
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	F = a7
	G = a8
	goto e
K:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f == 0 {
		k = c
		l = g
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	j = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if j != 0 {
		goto Z
	}
	bn = 0
	goto D
t:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + 1
	C = aY
	D = ae
	goto u
aa:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
ab:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741824 <= aX {
		C = N
		D = ad
		goto u
	}
	aY = N
	ae = ad
	aZ = aX
	goto t
s:
	if B < 3 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	b6 = m.G1
	b7 = m.G9
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, b6+124482, d)
	a = m.M
	k = c
	l = g
	goto c
J:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT == 2 {
		goto aa
	}
	B = aT
	goto s
ac:
	if B < 0 {
		k = c
		l = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	aU = m.G1
	if B != 0 {
		goto ad
	}
	aV = 27538
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aU + aV
	ca = m.G9
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, aU+52812, d+16)
	a = m.M
	k = c
	l = g
	goto c
ad:
	aV = 124857
	goto ae
Z:
	E = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if E == 0 {
		bn = 1
		goto D
	}
	ce = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cf = Fn6974(m, ce)
	a = m.M
	if !(0 <= cf) {
		v = 77
		w = g
		x = j
		y = E
		z = f
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		F = j
		G = E
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		F = j
		G = E
		goto e
	}
	a6 = f
	a7 = j
	a8 = E
	goto v
M:
	R = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if R == 0 {
		n = 81
		o = g
		p = 0
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bh {
		bi = ah
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bh + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bi = cj
af:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bi
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		bk = ai
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bk = ck
ag:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	U = R
	goto h
X:
	bt = 124857
	goto Y
}
func Fn8493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, a7, b, aa, s, ab, E, ac, F, ad, G, ae, H, a8, a9, I int32
	var af, J, ag, K, ah, t, ba, bb, bc, L, bd, be, ai, aj, N, O int32
	var bf, P, Q, j, k, bg, bh, bi, bj, ak, bk, al, bl, bm, R, bn int32
	var am, bo, bp, d, an, bq, S, br, l, ao, ap, aq, bs, bt, bu, T int32
	var bv, U, n, ar, as, at, au, av, aw, bw, bx, by, bz, ax, bA, bB int32
	var ay, c, az, bC, aA, bD, o, p, aB, aC, V, W, aD, aE, e, i int32
	var u, v, aF, w, aG, aH, aI, aJ, aK, aL, aM, aN, aO, X, Y, aP int32
	var f, g, aQ, aR, aS, aT, h, x, aU, aV, y, aW, aX, z, aY, aZ int32
	var q, A, bE, bF, bG, B, a0, a1, C, a2, a3, D, a4, a5, a6, r int32
	var bH, bI int64
	_, _ = bc, bG
	Z = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aa = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == Z {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto p
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 105279
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27538
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, t+124398, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	a6 = m.G1
	Fn8298(m, a6+105167, 1600, a6+2515)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 105279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27538
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, A+124398, b+32)
	a = m.M
	goto b
D:
	q = k + 2
	goto a
E:
	q = k + 3
	goto a
F:
	q = l2 + O
	goto a
e:
	bk = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[90])))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if am == 0 {
		goto G
	}
	bo = m.T0[am].(func(*base.Module, int32, int32) int32)(m, R, al)
	a = m.M
	d = bo
H:
	if d == 0 {
		goto I
	}
	an = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[91])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[92])))
	br = *(*int32)(unsafe.Add(a, uint32(S)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bq, S, br)
	a = m.M
	if l == 0 {
		goto J
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao < 1073741824 {
		goto K
	}
	if d == l {
		goto k
	}
s:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[93])))
	by = m.Env.PyObject_GetOptionalAttr(m, d, bx, b+64)
	a = m.M
	if by != 0 {
		goto L
	}
	bz = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ax {
		goto M
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ax + 1
M:
	bB = m.G5
	c = bB
N:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(az)+64))
	if bC == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
O:
	bD = m.G12
	if az == bD {
		goto P
	}
	e = 0
	i = c
	u = b + 68
	v = -2147483646
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aF = 0
	w = Fn8283(m, i, u, v, aF)
	a = m.M
	if e == aF {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if w != 0 {
		goto Q
	}
	X = 1607
	Y = c
u:
	aP = m.G1
	Fn8298(m, aP+105167, X, aP+2515)
	a = m.M
	f = 0
	g = Y
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if g == 0 {
		h = f
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		h = f
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		h = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = f
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		r = h
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		r = h
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		r = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = h
	goto d
w:
	ai = 3
	aj = l2 & ai
	if aj == ai {
		Q = l2
		goto R
	}
	N = b + 80 + l2<<2
	O = 0
S:
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if bf == 0 {
		goto F
	}
	P = O + 1
	if aj^P != 3 {
		N = N + 4
		O = P
		goto S
	}
	Q = l2 + P
R:
	if uint32(l2) < 3 {
		goto e
	}
	j = b + 80 + Q<<2
	k = Q
T:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if bg == 0 {
		q = k
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bh != 0 {
		goto U
	}
	q = k + 1
	goto a
A:
	L = 0
	bd = m.G1
	be = Fn8423(m, l3, ab, b+64, L, b+80, l2, s, bd+105279, L)
	a = m.M
	if be < L {
		goto b
	}
	goto w
p:
	if l2 != 3 {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = 0
	a8 = m.G1
	a9 = Fn8423(m, l3, ab, b+64, H, b+80, l2, s, a8+105279, H)
	a = m.M
	if a9 < H {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto w
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto q
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto r
U:
	bi = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bi == 0 {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bj == 0 {
		goto E
	}
	ak = k + 4
	if ak != 3 {
		j = j + 16
		k = ak
		goto T
	}
	goto e
G:
	bp = m.Env.PyObject_GetAttr(m, R, al)
	a = m.M
	d = bp
	goto H
x:
	X = 1603
	Y = 0
	goto u
I:
	aw = m.G1
	Fn8298(m, aw+105167, 1602, aw+2515)
	a = m.M
	h = 0
	goto h
k:
	as = 0
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		f = at
		g = as
		goto g
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	f = av
	g = as
	goto g
y:
	if 1073741823 < U {
		goto z
	}
	ar = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	if d != n {
		goto s
	}
	goto k
J:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ab
	}
	bs = m.G22
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, aq, bt)
	a = m.M
	if bu == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	T = Fn8301(m, S)
	a = m.M
	if T == 0 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bv
	n = T
	goto y
K:
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	U = ap
	n = l
	goto y
z:
	if d != n {
		goto s
	}
	goto k
L:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay != 0 {
		c = ay
		goto N
	}
	X = 1605
	Y = 0
	goto u
f:
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		f = aM
		g = c
		goto g
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	f = aO
	g = c
	goto g
P:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aB + 1
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aC + 1
ad:
	V = 3
	W = b + 64
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		e = p
		i = o
		u = W
		v = V
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		e = p
		i = o
		u = W
		v = V
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = p
	i = o
	u = W
	v = V
	goto l
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto f
}
func Fn8498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, X, aU, t, Y, G, Z, H, aa, I, aV, aW, J, ab, K int32
	var ac, u, aX, aY, aZ, L, a0, a1, ad, N, O, ae, a2, af, ag, P int32
	var i, j, a3, a4, a5, a6, ah, a7, ai, f, c, a8, aj, a9, ba, g int32
	var v, Q, ak, al, am, an, ao, ap, bb, aq, bc, ar, bd, be, o, bf int32
	var as, bg, at, bh, bi, w, d, bj, au, bk, av, bl, bm, p, aw, bn int32
	var ax, bo, ay, bp, bq, x, e, az, aA, k, aB, aC, aD, aE, aF, q int32
	var aG, aH, R, y, z, A, B, S, T, U, V, W, aI, aJ, l, n int32
	var aK, aL, h, C, aM, aN, r, D, br, bs, bt, E, aO, aP, F, aQ int32
	var aR, aS, s int32
	var bu int64
	_, _ = aZ, bt
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bu = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto l
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 100700
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+124398, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	aS = m.G1
	Fn8298(m, aS+100273, 1655, aS+2515)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 100700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27538
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+124398, b+32)
	a = m.M
	goto b
w:
	r = i + 2
	goto a
x:
	r = i + 3
	goto a
e:
	a7 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[96])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aj == 0 {
		goto y
	}
	a9 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	g = a9
z:
	v = 1656
	Q = 0
	if g == Q {
		goto n
	}
	ak = m.Env.PyObject_IsInstance(m, f, g)
	a = m.M
	if ak == -1 {
		aG = g
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if ak != 0 {
		goto A
	}
	an = m.G17
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		l = c
		n = an
		goto h
	}
	ap = m.G17
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	l = c
	n = ap
h:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		h = n
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		h = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		s = h
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		s = h
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		s = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = h
	goto d
q:
	ad = (2 - l2) & 3
	if ad == 0 {
		P = l2
		goto B
	}
	N = l2
	O = b + 72 + l2<<2
	ae = ad
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a2 == 0 {
		r = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		N = af
		O = O + 4
		ae = ag
		goto C
	}
	P = af
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = P
	j = b + 72 + P<<2
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a3 == 0 {
		r = i
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a4 != 0 {
		goto E
	}
	r = i + 1
	goto a
t:
	L = 0
	a0 = m.G1
	a1 = Fn8423(m, l3, Y, b+56, L, b+72, l2, t, a0+100700, L)
	a = m.M
	if a1 < L {
		goto b
	}
	goto q
l:
	if l2 != 2 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto e
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	aV = m.G1
	aW = Fn8423(m, l3, Y, b+56, I, b+72, l2, t, aV+100700, I)
	a = m.M
	if aW < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto m
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a5 == 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a6 == 0 {
		goto x
	}
	ah = i + 4
	if ah != 2 {
		i = ah
		j = j + 16
		goto D
	}
	goto e
y:
	ba = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	g = ba
	goto z
j:
	Fn8254(m, T)
	a = m.M
	Fn8254(m, S)
	a = m.M
	Fn8254(m, V)
	a = m.M
	Fn8254(m, U)
	a = m.M
	aI = m.G1
	Fn8298(m, aI+100273, W, aI+2515)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ == 0 {
		h = Q
		goto i
	}
	l = aJ
	n = Q
	goto h
f:
	S = y
	T = z
	U = 0
	V = A
	W = B
	goto j
n:
	R = 0
	y = R
	z = R
	A = R
	B = v
	goto f
o:
	aH = 0
	y = aH
	z = aG
	A = aH
	B = v
	goto f
A:
	bb = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[90])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ar == 0 {
		goto J
	}
	bd = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	o = bd
K:
	if o == 0 {
		goto n
	}
	bf = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[97])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if at == 0 {
		goto L
	}
	bh = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	w = bh
M:
	if w == 0 {
		aG = o
		goto o
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto N
	}
	y = w
	z = o
	A = 0
	B = v
	goto f
J:
	be = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	o = be
	goto K
L:
	bi = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	w = bi
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	bj = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[90])))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if av == 0 {
		goto O
	}
	bl = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	p = bl
P:
	if p != 0 {
		goto Q
	}
	aw = 0
	az = aw
	aA = aw
R:
	S = az
	T = aA
	U = 0
	V = d
	W = 1657
	goto j
O:
	bm = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	p = bm
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	k = m.Env.PyObject_RichCompare(m, d, e, int32(2))
	a = m.M
	if k != 0 {
		goto T
	}
	aB = 0
	S = aB
	T = aB
	U = e
	V = d
	W = v
	goto j
Q:
	bn = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[97])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ay == 0 {
		goto U
	}
	bp = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	x = bp
V:
	if x != 0 {
		goto W
	}
	y = p
	z = 0
	A = d
	B = 1658
	goto f
U:
	bq = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	x = bq
	goto V
W:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e != 0 {
		goto S
	}
	az = p
	aA = x
	goto R
T:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
	if q == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	if q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = c
	n = k
	goto h
}
func Fn8510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a0, b, a1, G, H, O, I, a2, a3, n, A, a4, a5, a6, B int32
	var P, g, a7, J, Q, a8, a9, d, ba, bb, bc, C, bd, be, bf, R int32
	var S, bg, T, bh, U, bi, bj, l, V, W, D, bk, bl, X, Y, s int32
	var Z, aa, ab, ac, ad, bm, K, bn, t, ae, af, bo, bp, bq, ag, ah int32
	var ai, aj, o, ak, al, am, br, an, bs, ao, bt, bu, p, ap, E, bv int32
	var bw, aq, ar, u, as, at, au, av, aw, c, ax, ay, bx, by, e, az int32
	var aA, bz, bA, bB, bC, aB, aC, q, aD, aE, aF, bD, bE, h, aG, aH int32
	var bF, bG, bH, bI, aI, aJ, aK, aL, bJ, bK, v, aM, aN, aO, w, x int32
	var y, aP, aQ, aR, aS, aT, f, i, aU, L, j, k, aV, aW, r, F int32
	var aX, aY, aZ, z int32
	var bL int64
	_, _ = a6, bf
	N = 0
	a0 = m.G0
	b = a0 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	a1 = m.G1
	bL = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	if l3 == N {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 59750
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 124857
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, C+124398, b)
	a = m.M
c:
	aZ = m.G1
	Fn8298(m, aZ+59734, 1827, aZ+2515)
	a = m.M
	z = 0
e:
	m.G0 = b + 64
	return z
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F == 0 {
		z = r
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		z = r
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		z = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	z = r
	goto e
b:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		r = k
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		r = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = k
	goto f
a:
	aU = m.G1
	Fn8298(m, aU+59734, i, aU+2515)
	a = m.M
	L = 0
	if f == L {
		r = L
		goto f
	}
	j = f
	k = L
	goto b
l:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	f = aR
	i = aT
	goto a
g:
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		f = w
		i = y
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		f = w
		i = y
		goto a
	}
	aR = w
	aS = x
	aT = y
	goto l
d:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
D:
	ay = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, by, b+56, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	bz = m.G18
	if e == bz {
		goto o
	}
	bA = m.G17
	if e == bA {
		goto o
	}
	bB = m.G5
	if e != bB {
		goto E
	}
o:
	bC = m.G18
	aC = base.B2i32(e == bC)
F:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC == 0 {
		goto G
	}
	if 1073741823 < q {
		goto p
	}
	aD = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
H:
	aF = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bE, b+56, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if h == 0 {
		goto n
	}
	bF = m.G18
	if h == bF {
		goto r
	}
	bG = m.G17
	if h == bG {
		goto r
	}
	bH = m.G5
	if h != bH {
		goto I
	}
r:
	bI = m.G18
	aJ = base.B2i32(h == bI)
J:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bJ = m.G18
	bK = m.G17
	if aJ != 0 {
		goto K
	}
	v = bJ
L:
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if aM <= 1073741823 {
		goto M
	}
	j = c
	k = v
	goto b
t:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = aw
	goto d
h:
	ak = m.Env.PyObject_IsInstance(m, g, o)
	a = m.M
	if ak != -1 {
		goto N
	}
	w = d
	x = o
	y = 1833
	goto g
O:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		f = d
		i = V
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	aj = 1832
	if ai != 0 {
		f = d
		i = aj
		goto a
	}
	aR = d
	aS = l
	aT = aj
	goto l
P:
	ad = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[91])))
	K = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[101])))
	bn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bm, K, bn)
	a = m.M
	if t == 0 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		o = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
	o = t
	goto h
R:
	bg = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[107])))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if U == 0 {
		goto S
	}
	bi = m.T0[U].(func(*base.Module, int32, int32) int32)(m, g, T)
	a = m.M
	l = bi
T:
	V = 1832
	if l == 0 {
		f = d
		i = V
		goto a
	}
	W = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[99])))
	bk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[103])))
	bl = m.Env.PyObject_GetOptionalAttr(m, l, bk, b+56)
	a = m.M
	if bl != 0 {
		goto U
	}
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		s = D
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
	s = D
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto v
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		c = s
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac == 0 {
		aw = s
		goto t
	}
	c = s
	goto d
V:
	if n == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
i:
	a7 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[99])))
	Q = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Q {
		d = J
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Q + 1
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[99])))
	d = a9
W:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[100])))
	bc = m.Env.PyObject_IsInstance(m, g, bb)
	a = m.M
	switch bc + 1 {
	case 0:
		f = d
		i = 1831
		goto a
	case 1:
		goto P
	default:
		goto R
	}
j:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	g = B
	goto i
k:
	I = 0
	a2 = m.G1
	a3 = Fn8423(m, l3, l1+l2<<2, b+56, I, b+52, l2, G, a2+59750, I)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 < I {
		goto V
	}
	if l2 != 0 {
		g = n
		goto i
	}
	if n != 0 {
		g = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 59750
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 124857
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, A+124398, b+32)
	a = m.M
	goto c
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < O {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = O + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	goto k
S:
	bj = m.Env.PyObject_GetAttr(m, g, T)
	a = m.M
	l = bj
	goto T
U:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto O
	}
	s = Y
	goto u
Q:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto w
	}
	bo = m.G22
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, af, bp)
	a = m.M
	if bq != 0 {
		goto Z
	}
	f = d
	i = 1833
	goto a
w:
	ag = Fn8301(m, K)
	a = m.M
	if ag != 0 {
		o = ag
		goto h
	}
	f = d
	i = 1833
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
N:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if ak == 0 {
		c = d
		goto d
	}
	br = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[102])))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ao == 0 {
		goto aa
	}
	bt = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, g, an)
	a = m.M
	p = bt
ab:
	if p != 0 {
		goto ac
	}
	f = d
	i = 1834
	goto a
aa:
	bu = m.Env.PyObject_GetAttr(m, g, an)
	a = m.M
	p = bu
	goto ab
ac:
	ap = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[99])))
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[103])))
	bw = m.Env.PyObject_GetOptionalAttr(m, p, bv, b+56)
	a = m.M
	if bw != 0 {
		goto ad
	}
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		u = E
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aq + 1
	u = E
y:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		c = u
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		c = u
		goto d
	}
	aw = u
	goto t
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar != 0 {
		u = ar
		goto y
	}
	w = d
	x = p
	y = 1834
	goto g
A:
	w = c
	x = aO
	y = 1836
	goto g
n:
	aN = m.G1
	Fn8298(m, aN+59734, 1836, aN+2515)
	a = m.M
	j = c
	k = 0
	goto b
E:
	aB = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aB < 0 {
		aO = e
		goto A
	}
	aC = aB
	goto F
I:
	aI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aI < 0 {
		aO = h
		goto A
	}
	aJ = aI
	goto J
G:
	if !(q <= 1073741823) {
		j = c
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		j = c
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		j = c
		k = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	k = e
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + 1
	j = c
	k = v
	goto b
K:
	v = bK
	goto L
}
func Fn9802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, N, a5, t, O, C, P, D, Q, a6, a7, E, R, F, S int32
	var u, a8, a9, ba, bb, bc, T, G, H, U, bd, V, W, I, j, k int32
	var be, bf, bg, bh, X, bi, Y, h, e, bj, Z, bk, bl, g, aa, ab int32
	var v, ac, ad, ae, af, ag, bm, J, bn, o, ah, ai, bo, bp, bq, aj int32
	var ak, al, f, br, am, bs, an, bt, bu, c, ao, ap, aq, ar, bv, bw int32
	var l, as, at, au, av, bx, by, p, aw, ax, bz, bA, K, L, ay, az int32
	var aA, aB, n, q, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, w int32
	var aN, aO, aP, aQ, aR, aS, aT, d, aU, i, x, aV, aW, y, aX, aY int32
	var r, z, bB, bC, bD, A, aZ, a0, B, a1, a2, a3, s int32
	var bE int64
	_, _ = ba, bD
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	bE = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto l
	}
	O = l1 + l2<<2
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 100700
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+124398, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	a3 = m.G1
	Fn9626(m, a3+100239, 1936, a3+2429)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 100700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27538
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, z+124398, b+32)
	a = m.M
	goto c
E:
	r = j + 2
	goto b
F:
	r = j + 3
	goto b
f:
	bi = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[110])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if Z == 0 {
		goto G
	}
	bk = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, e, Y)
	a = m.M
	g = bk
H:
	aa = 1937
	if g == 0 {
		d = aa
		goto a
	}
	ab = m.Env.PyObject_IsInstance(m, h, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab == -1 {
		goto I
	}
	if 1073741823 < v {
		goto n
	}
	ac = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if ab != 0 {
		goto J
	}
	ad = m.G17
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto h
	}
	af = m.G17
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		s = i
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		s = i
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		s = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = i
	goto e
o:
	T = (2 - l2) & 3
	if T == 0 {
		I = l2
		goto K
	}
	G = l2
	H = b + 56 + l2<<2
	U = T
L:
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if bd == 0 {
		r = G
		goto b
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		G = V
		H = H + 4
		U = W
		goto L
	}
	I = V
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = I
	k = b + 56 + I<<2
M:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be == 0 {
		r = j
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bf != 0 {
		goto N
	}
	r = j + 1
	goto b
B:
	bb = m.G1
	bc = Fn9730(m, l3, O, b+64, b+56, l2, t, bb+100700)
	a = m.M
	if bc < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	a6 = m.G1
	a7 = Fn9730(m, l3, O, b+64, b+56, l2, t, a6+100700)
	a = m.M
	if a7 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
N:
	bg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bg == 0 {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bh == 0 {
		goto F
	}
	X = j + 4
	if X != 2 {
		j = X
		k = k + 16
		goto M
	}
	goto f
G:
	bl = m.Env.PyObject_GetAttr(m, e, Y)
	a = m.M
	g = bl
	goto H
a:
	aU = m.G1
	Fn9626(m, aU+100239, d, aU+2429)
	a = m.M
	i = 0
	goto h
p:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	d = aT
	goto a
j:
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[111])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto S
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	c = bt
T:
	if c == 0 {
		w = f
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
U:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	l = m.Env.PyObject_VectorcallMethod(m, bw, b+64, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if l == 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
V:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	p = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483647), av)
	a = m.M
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
	if p == 0 {
		w = l
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G12
	if bz == bA {
		goto W
	}
	n = 0
	q = c
	aC = b + 68
	aD = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aE = Fn9612(m, q, aC, aD)
	a = m.M
	if n == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if aE != 0 {
		i = aE
		goto h
	}
	d = 1940
	goto a
I:
	if 1073741823 < v {
		d = aa
		goto a
	}
	ak = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	al = 1937
	if ak == 0 {
		aS = g
		aT = al
		goto p
	}
	d = al
	goto a
J:
	ag = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[113])))
	J = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[114])))
	bn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bm, J, bn)
	a = m.M
	if o == 0 {
		goto Y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		f = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	f = o
	goto j
Y:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto y
	}
	bo = m.G22
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, ai, bp)
	a = m.M
	if bq != 0 {
		goto Z
	}
	d = 1940
	goto a
y:
	aj = Fn9629(m, J)
	a = m.M
	if aj != 0 {
		f = aj
		goto j
	}
	d = 1940
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
S:
	bu = m.Env.PyObject_GetAttr(m, f, am)
	a = m.M
	c = bu
	goto T
t:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP <= 1073741823 {
		goto aa
	}
	d = 1940
	goto a
q:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if c != 0 {
		goto t
	}
	d = 1940
	goto a
W:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
ab:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	n = L
	q = K
	aC = b + 64
	aD = 3
	goto X
aa:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	aR = 1940
	if aQ != 0 {
		d = aR
		goto a
	}
	aS = c
	aT = aR
	goto p
}
func Fn9993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, bB, b, A, bC, i, ae, bD, bE, bF, bG, af, bH, bI, bJ, ag int32
	var bK, bL, ah, bM, ai, aj, ak, H, p, al, bN, bO, I, J, am, an int32
	var bP, B, C, D, K, L, g, ao, ap, bQ, E, bR, aq, ar, as, at int32
	var bS, N, bT, u, au, av, bU, bV, bW, aw, j, bX, bY, O, P, ax int32
	var ay, az, aA, v, r, aB, aC, bZ, aD, b0, aE, aF, aG, aH, k, b1 int32
	var b2, b3, b4, aI, aJ, aK, aL, aM, b5, aN, b6, aO, b7, aP, b8, b9 int32
	var ca, aQ, cb, aR, cc, aS, cd, ce, aT, aU, F, aV, aW, cf, w, Q int32
	var cg, c, ch, d, ci, cj, ck, cl, aX, cm, aY, R, aZ, S, T, a0 int32
	var a1, U, a2, cn, x, a3, V, W, a4, co, a5, X, s, cp, cq, cr int32
	var G, Y, a6, Z, a7, cs, a8, aa, a9, ct, ba, y, ab, cu, ac, cv int32
	var e, bb, bc, cw, bd, f, be, h, bf, bg, bh, bi, z, bj, bk, bl int32
	var bm, l, n, o, bn, bo, bp, bq, br, bs, bt, cx, cy, t, bu, bv int32
	var cz, cA, bw, bx, by, bz, q, bA int32
	_, _ = bF, bJ
	ad = 0
	bB = m.G0
	b = bB - 64
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bC != 0 {
		bA = ad
		goto D
	}
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if i != 0 {
		goto E
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae + 117058
	bD = m.G41
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, ae+9011, b+16)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
d:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cf == 0 {
		goto F
	}
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if Q != 0 {
		goto G
	}
	c = 0
H:
	ch = m.G25
	d = *(*int32)(unsafe.Add(a, uint32(ch)))
	if c == d {
		e = Q
		goto I
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+84))
	if -1 < cj {
		goto j
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ck&64 == 0 {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if -1 < aX {
		goto q
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if cm&64 == 0 {
		goto q
	}
	aY = 1
	if c == d {
		x = aY
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if R == 0 {
		goto J
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if 1 <= aZ {
		goto K
	}
	a3 = 0
L:
	ac = a3
r:
	if ac == 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(w)+88))
	e = cv
I:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = bb
	if e != 0 {
		goto M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(w)+92))
	cw = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	l = bd
	n = bb
	o = cw
f:
	if o == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bt + 48525
	cx = m.G6
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	t = m.Env.PyObject_CallFunction(m, cy, bt+27538, b)
	a = m.M
	if t != 0 {
		goto N
	}
	if e == 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv == 0 {
		by = e
		goto s
	}
a:
	bz = m.G1
	Fn9909(m, bz+35791, 42, bz+2356)
	a = m.M
F:
	q = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9919(m, l0)
	a = m.M
	bA = q
D:
	m.G0 = b + 64
	return bA
E:
	bG = m.G5
	if i == bG {
		af = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 22916
		bH = m.G4
		bI = *(*int32)(unsafe.Add(a, uint32(bH)))
		bJ = m.Env.PyErr_Format(m, bI, af+124562, b+32)
		a = m.M
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bK = m.G16
	bL = m.G1
	if ag == bK {
		goto O
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[115])))
	bM = m.G35
	if ag != bM {
		goto P
	}
O:
	ai = m.Env.PyDict_Size(m, i)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		D = i
		K = 1
		L = ai
		goto t
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + ak
	D = i
	K = ak
	L = ai
t:
	if D == 0 {
		goto d
	}
	g = D
	ao = K
	ap = L
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
R:
	bQ = Fn9994(m, g, ap, b+60, 0, b+56, ao)
	a = m.M
	switch bQ + 1 {
	case 0:
		goto g
	case 1:
		goto S
	default:
	}
	E = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bR
	if E == 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[116])))
	N = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[117])))
	bT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bS, N, bT)
	a = m.M
	if u == as {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		j = u
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
	j = u
u:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bY = m.G12
	if bX == bY {
		goto U
	}
	v = j
	r = 0
	aB = -2147483647
	aC = b + 52
V:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	aD = 0
	b0 = Fn9933(m, v, aC, aB, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0
	if r == aD {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		goto g
	}
	b1 = m.G18
	if k == b1 {
		goto w
	}
	b2 = m.G17
	if k == b2 {
		goto w
	}
	b3 = m.G5
	if k != b3 {
		goto W
	}
w:
	b4 = m.G18
	aJ = base.B2i32(k == b4)
X:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	if aJ == aM {
		goto R
	}
	b5 = m.G18
	aN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aN {
		goto Y
	}
	b6 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b6))) = aN + 1
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	b7 = m.G18
	if 1073741823 < aO {
		q = b7
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	b8 = m.G18
	if aP != 0 {
		q = b8
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b9 = m.G18
	q = b9
	goto b
y:
	g = p
	ao = H
	ap = 0
	goto Q
P:
	if ah == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	H = 0
	p = m.Env.PyObject_VectorcallMethod(m, ah, b+48, int32(-2147483647), H)
	a = m.M
	if p == H {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bN = m.G13
	if al == bN {
		goto y
	}
	bO = m.G14
	if al == bO {
		goto y
	}
	I = m.Env.PyObject_GetIter(m, p)
	a = m.M
	J = 0
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		B = I
		C = J
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		B = I
		C = J
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	B = I
	C = J
p:
	D = B
	K = 0
	L = C
	goto t
Z:
	bP = m.Env.PyObject_GetIter(m, i)
	a = m.M
	B = bP
	C = 0
	goto p
g:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
S:
	ca = m.G17
	aQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aQ {
		goto aa
	}
	cb = m.G17
	*(*int32)(unsafe.Add(a, uint32(cb))) = aQ + 1
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	cc = m.G17
	if 1073741823 < aR {
		q = cc
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	cd = m.G17
	if aS != 0 {
		q = cd
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ce = m.G17
	q = ce
	goto b
T:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ab
	}
	bU = m.G22
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, av, bV)
	a = m.M
	if bW == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aw = Fn9911(m, N)
	a = m.M
	if aw == 0 {
		goto g
	}
	j = aw
	goto u
U:
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ax + 1
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ay + 1
ad:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	v = O
	r = P
	aB = 2
	aC = b + 48
	goto V
W:
	aI = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aI < 0 {
		goto g
	}
	aJ = aI
	goto X
G:
	cg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = cg
	goto H
j:
	cu = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	ac = cu
	goto r
q:
	if aX&67108864 == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= V {
		goto ae
	}
	ab = 0
A:
	ac = ab
	goto r
e:
	a3 = x
	goto L
J:
	U = c
af:
	if U == 0 {
		goto ag
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(U)+128))
	if a2 != d {
		U = a2
		goto af
	}
	x = aY
	goto e
K:
	S = R + 16
	T = aZ + -1
ah:
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	a1 = base.B2i32(a0 == d)
	if a0 == d {
		x = a1
		goto e
	}
	if T != 0 {
		S = S + 4
		T = T + -1
		goto ah
	}
	x = a1
	goto e
ag:
	cn = m.G24
	x = base.B2i32(d == cn)
	goto e
ae:
	W = d + 16
	a4 = V
ai:
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	if c == co {
		goto aj
	}
	a5 = a4 + -1
	if a5 != 0 {
		W = W + 4
		a4 = a5
		goto ai
	}
	X = 0
ak:
	s = *(*int32)(unsafe.Add(a, uint32(d+16+X<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+84))
	if -1 < cq {
		goto h
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if cr&64 == 0 {
		goto h
	}
	G = 1
	if c == s {
		y = G
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if Y == 0 {
		goto al
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if a6 < 1 {
		goto h
	}
	Z = Y + 16
	a7 = a6
am:
	cs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cs == s {
		y = G
		goto i
	}
	a8 = a7 + -1
	if a8 == 0 {
		goto h
	}
	Z = Z + 4
	a7 = a8
	goto am
aj:
	ab = 1
	goto A
i:
	ab = y
	goto A
an:
	y = 0
	goto i
h:
	ba = X + 1
	if ba != V {
		X = ba
		goto ak
	}
	goto an
al:
	aa = c
ao:
	if aa == 0 {
		goto ap
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if a9 != s {
		aa = a9
		goto ao
	}
	y = G
	goto i
ap:
	ct = m.G24
	if s == ct {
		y = G
		goto i
	}
	goto h
M:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = be + 1
aq:
	h = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	if h == 0 {
		goto B
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
B:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bg + 1
ar:
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + 1
as:
	bi = *(*int32)(unsafe.Add(a, uint32(w)+92))
	z = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = e
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto C
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	if h == 0 {
		l = 0
		n = f
		o = z
		goto f
	}
at:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		l = h
		n = f
		o = z
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		l = h
		n = f
		o = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = h
	n = f
	o = z
	goto f
C:
	if h != 0 {
		goto at
	}
	l = 0
	n = f
	o = z
	goto f
s:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto a
N:
	m.Env.PyException_SetCause(m, t, e)
	a = m.M
	cz = m.G6
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetObject(m, cA, t)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		goto a
	}
	by = t
	goto s
}
func Fn10192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var bn, P, Q, al, am, an, ao, e, c, ap, aq, bo, f, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG int32
	var aH, r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bp, bq, br, v int32
	var aO, aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bs, bt, bu int64
	_, _, _ = a5, bf, br
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	A = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 114256
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27538
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+124398, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn10027(m, aY+113943, 302, aY+1596)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 114256
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27538
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, u+124398, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38938
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+62460, b)
	a = m.M
f:
	aD = m.G1
	Fn10027(m, aD+113943, 302, aD+1596)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 80 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 80 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn10147(m, l3, S, b+112, b+80, l2, l, a6+114256)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	a1 = m.G1
	a2 = Fn10147(m, l3, S, b+112, b+80, l2, l, a1+114256)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G12
	if bm == bn {
		goto V
	}
	e = d
	c = 0
	ap = b + 112 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[121])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 112
	aq = 3
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
func Fn10200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var bn, P, Q, al, am, an, ao, e, c, ap, aq, bo, f, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG int32
	var aH, r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bp, bq, br, v int32
	var aO, aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bs, bt, bu int64
	_, _, _ = a5, bf, br
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	A = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 116520
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27538
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+124398, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn10027(m, aY+116408, 319, aY+1596)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 116520
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 27538
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, u+124398, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 38938
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+62460, b)
	a = m.M
f:
	aD = m.G1
	Fn10027(m, aD+116408, 319, aD+1596)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 80 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 80 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn10147(m, l3, S, b+112, b+80, l2, l, a6+116520)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	a1 = m.G1
	a2 = Fn10147(m, l3, S, b+112, b+80, l2, l, a1+116520)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G12
	if bm == bn {
		goto V
	}
	e = d
	c = 0
	ap = b + 112 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[121])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 112
	aq = 3
	goto W
X:
	if c == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
}
func Fn10204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a6, b, D, n, U, E, V, F, W, G, X, H, Y, I, Z int32
	var a7, a8, J, aa, K, ab, L, ac, N, ad, O, ae, o, a9, ba, bb int32
	var bc, bd, af, P, ag, Q, be, ah, ai, R, f, g, bf, bg, bh, bi int32
	var aj, ak, p, al, bj, bk, bl, am, bm, c, an, ao, bn, bo, q, d int32
	var ap, aq, ar, as, bp, at, S, bq, au, av, e, h, i, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, r, aH, aI, aJ, j, s, aK, aL int32
	var t, aM, aN, u, aO, aP, v, aQ, aR, w, aS, aT, k, x, br, bs int32
	var bt, y, aU, aV, z, aW, aX, A, aY, aZ, B, a0, a1, C, a2, a3 int32
	var a4, l int32
	var a5, bu, bv, bw int64
	_, _, _ = bb, bl, bt
	T = 0
	a6 = m.G0
	b = a6 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	D = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	if l3 == T {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto p
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 113872
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 27538
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+124398, b+16)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a4 = m.G1
	Fn10027(m, a4+113758, 339, a4+1596)
	a = m.M
	l = 0
d:
	m.G0 = b + 144
	return l
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 113872
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 27538
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, x+124398, b+48)
	a = m.M
	goto b
D:
	k = g + 2
	goto a
E:
	k = g + 3
	goto a
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if p != 0 {
		goto F
	}
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 38938
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, al+62460, b)
	a = m.M
f:
	aJ = m.G1
	Fn10027(m, aJ+113758, 339, aJ+1596)
	a = m.M
	j = 0
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		l = j
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		l = j
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = j
	goto d
u:
	af = (1 - l2) & 3
	if af == 0 {
		R = l2
		goto H
	}
	P = b + 112 + l2<<2
	ag = af
	Q = l2
I:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if be == 0 {
		k = Q
		goto a
	}
	ah = Q + 1
	ai = ag + -1
	if ai != 0 {
		P = P + 4
		ag = ai
		Q = ah
		goto I
	}
	R = ah
H:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 112 + R<<2
	g = R
J:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if bf == 0 {
		k = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bg != 0 {
		goto K
	}
	k = g + 1
	goto a
A:
	bc = m.G1
	bd = Fn10147(m, l3, U, b+80, b+112, l2, n, bc+113872)
	a = m.M
	if bd < 0 {
		goto b
	}
	goto u
p:
	if l2 != 5 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	goto e
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	a7 = m.G1
	a8 = Fn10147(m, l3, U, b+80, b+112, l2, n, a7+113872)
	a = m.M
	if a8 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto u
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	goto r
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	goto s
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	goto t
K:
	bh = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bh == 0 {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bi == 0 {
		goto E
	}
	aj = g + 4
	if aj != 5 {
		f = f + 16
		g = aj
		goto J
	}
	goto e
F:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		c = p
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	bm = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	c = bm
V:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G12
	if bn != bo {
		goto W
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
X:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq + 1
Y:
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
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bp = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[122])))
	if at == 0 {
		goto Z
	}
	av = b + 80
	e = at
	h = d
	i = q
	aw = 2
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
ab:
	ay = m.Env.PyObject_Vectorcall(m, i, av, aw, e)
	a = m.M
	if h == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if ay == 0 {
		goto f
	}
	j = ay
	goto G
y:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
Z:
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
	r = q
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[122])))
	if au == S {
		r = c
		goto y
	}
	av = b + 84
	e = au
	h = S
	i = c
	aw = -2147483647
	goto aa
}
func Fn10205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a6, b, D, n, U, E, V, F, W, G, X, H, Y, I, Z int32
	var a7, a8, J, aa, K, ab, L, ac, N, ad, O, ae, o, a9, ba, bb int32
	var bc, bd, af, P, ag, Q, be, ah, ai, R, f, g, bf, bg, bh, bi int32
	var aj, ak, p, al, bj, bk, bl, am, bm, c, an, ao, bn, bo, q, d int32
	var ap, aq, ar, as, bp, at, S, bq, au, av, e, h, i, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, r, aH, aI, aJ, j, s, aK, aL int32
	var t, aM, aN, u, aO, aP, v, aQ, aR, w, aS, aT, k, x, br, bs int32
	var bt, y, aU, aV, z, aW, aX, A, aY, aZ, B, a0, a1, C, a2, a3 int32
	var a4, l int32
	var a5, bu, bv, bw int64
	_, _, _ = bb, bl, bt
	T = 0
	a6 = m.G0
	b = a6 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	D = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	if l3 == T {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto p
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 113043
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 27538
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+124398, b+16)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a4 = m.G1
	Fn10027(m, a4+112929, 341, a4+1596)
	a = m.M
	l = 0
d:
	m.G0 = b + 144
	return l
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 113043
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 27538
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, x+124398, b+48)
	a = m.M
	goto b
D:
	k = g + 2
	goto a
E:
	k = g + 3
	goto a
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if p != 0 {
		goto F
	}
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 38938
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, al+62460, b)
	a = m.M
f:
	aJ = m.G1
	Fn10027(m, aJ+112929, 341, aJ+1596)
	a = m.M
	j = 0
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		l = j
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		l = j
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = j
	goto d
u:
	af = (1 - l2) & 3
	if af == 0 {
		R = l2
		goto H
	}
	P = b + 112 + l2<<2
	ag = af
	Q = l2
I:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if be == 0 {
		k = Q
		goto a
	}
	ah = Q + 1
	ai = ag + -1
	if ai != 0 {
		P = P + 4
		ag = ai
		Q = ah
		goto I
	}
	R = ah
H:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 112 + R<<2
	g = R
J:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if bf == 0 {
		k = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bg != 0 {
		goto K
	}
	k = g + 1
	goto a
A:
	bc = m.G1
	bd = Fn10147(m, l3, U, b+80, b+112, l2, n, bc+113043)
	a = m.M
	if bd < 0 {
		goto b
	}
	goto u
p:
	if l2 != 5 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	goto e
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	a7 = m.G1
	a8 = Fn10147(m, l3, U, b+80, b+112, l2, n, a7+113043)
	a = m.M
	if a8 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto u
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	goto r
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	goto s
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	goto t
K:
	bh = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bh == 0 {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bi == 0 {
		goto E
	}
	aj = g + 4
	if aj != 5 {
		f = f + 16
		g = aj
		goto J
	}
	goto e
F:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		c = p
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	bm = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	c = bm
V:
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G12
	if bn != bo {
		goto W
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
X:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq + 1
Y:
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
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bp = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[123])))
	if at == 0 {
		goto Z
	}
	av = b + 80
	e = at
	h = d
	i = q
	aw = 2
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
ab:
	ay = m.Env.PyObject_Vectorcall(m, i, av, aw, e)
	a = m.M
	if h == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if ay == 0 {
		goto f
	}
	j = ay
	goto G
y:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
Z:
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
	r = q
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[123])))
	if au == S {
		r = c
		goto y
	}
	av = b + 84
	e = au
	h = S
	i = c
	aw = -2147483647
	goto aa
}
func Fn10206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a6, b, D, n, U, E, V, F, W, G, X, H, Y, I, Z int32
	var a7, a8, J, aa, K, ab, L, ac, N, ad, O, ae, o, a9, ba, bb int32
	var bc, bd, af, P, ag, Q, be, ah, ai, R, f, g, bf, bg, bh, bi int32
	var aj, ak, p, al, bj, bk, bl, am, bm, c, an, ao, bn, bo, q, d int32
	var ap, aq, ar, as, bp, at, S, bq, au, av, e, h, i, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, r, aH, aI, aJ, j, s, aK, aL int32
	var t, aM, aN, u, aO, aP, v, aQ, aR, w, aS, aT, k, x, br, bs int32
	var bt, y, aU, aV, z, aW, aX, A, aY, aZ, B, a0, a1, C, a2, a3 int32
	var a4, l int32
	var a5, bu, bv, bw int64
	_, _, _ = bb, bl, bt
	T = 0
	a6 = m.G0
	b = a6 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	D = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	if l3 == T {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto p
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 112167
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 27538
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+124398, b+16)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a4 = m.G1
	Fn10027(m, a4+112053, 343, a4+1596)
	a = m.M
	l = 0
d:
	m.G0 = b + 144
	return l
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 112167
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 27538
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, x+124398, b+48)
	a = m.M
	goto b
D:
	k = g + 2
	goto a
E:
	k = g + 3
	goto a
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if p != 0 {
		goto F
	}
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 38938
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, al+62460, b)
	a = m.M
f:
	aJ = m.G1
	Fn10027(m, aJ+112053, 343, aJ+1596)
	a = m.M
	j = 0
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		l = j
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		l = j
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = j
	goto d
u:
	af = (1 - l2) & 3
	if af == 0 {
		R = l2
		goto H
	}
	P = b + 112 + l2<<2
	ag = af
	Q = l2
I:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if be == 0 {
		k = Q
		goto a
	}
	ah = Q + 1
	ai = ag + -1
	if ai != 0 {
		P = P + 4
		ag = ai
		Q = ah
		goto I
	}
	R = ah
H:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 112 + R<<2
	g = R
J:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if bf == 0 {
		k = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bg != 0 {
		goto K
	}
	k = g + 1
	goto a
A:
	bc = m.G1
	bd = Fn10147(m, l3, U, b+80, b+112, l2, n, bc+112167)
	a = m.M
	if bd < 0 {
		goto b
	}
	goto u
p:
	if l2 != 5 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	goto e
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	a7 = m.G1
	a8 = Fn10147(m, l3, U, b+80, b+112, l2, n, a7+112167)
	a = m.M
	if a8 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto u
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	goto r
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	goto s
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	goto t
K:
	bh = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bh == 0 {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bi == 0 {
		goto E
	}
	aj = g + 4
	if aj != 5 {
		f = f + 16
		g = aj
		goto J
	}
	goto e
F:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		c = p
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	bm = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	c = bm
V:
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G12
	if bn != bo {
		goto W
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
X:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq + 1
Y:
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
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bp = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[124])))
	if at == 0 {
		goto Z
	}
	av = b + 80
	e = at
	h = d
	i = q
	aw = 2
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
ab:
	ay = m.Env.PyObject_Vectorcall(m, i, av, aw, e)
	a = m.M
	if h == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if ay == 0 {
		goto f
	}
	j = ay
	goto G
y:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
Z:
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
	r = q
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[124])))
	if au == S {
		r = c
		goto y
	}
	av = b + 84
	e = au
	h = S
	i = c
	aw = -2147483647
	goto aa
}
func Fn10692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aT, b, g, H, l, aU, aV, d, aW, L, aX, N, I, aY, aZ int32
	var O, a0, a1, a2, a3, P, a4, a5, a6, a7, Q, a8, a9, ba, bb, R int32
	var bc, bd, be, bf, S, bg, bh, bi, n, bj, bk, T, U, bl, h, bm int32
	var bn, V, W, bo, i, bp, bq, X, Y, br, bs, e, bt, Z, bu, aa int32
	var bv, bw, bx, f, by, ab, bz, ac, bA, bB, ad, bC, c, bD, ae, af int32
	var bE, ag, bF, ah, J, bG, bH, o, bI, bJ, bK, ai, aj, p, ak, al int32
	var q, am, an, r, ao, ap, s, aq, ar, t, as, at, u, au, av, v int32
	var aw, ax, w, ay, az, aA, j, x, bL, aB, aC, y, aD, aE, z, aF int32
	var aG, A, aH, aI, B, aJ, aK, C, aL, aM, D, aN, aO, E, aP, aQ int32
	var bM, F, aR, bN, aS, bO, bP, k int32
	var G, bQ, bR, bS, bT, bU int64
	_ = bK
	K = 0
	aT = m.G0
	b = aT - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	g = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	if l3 == K {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H <= -1 {
		goto a
	}
	if H == 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
	l = 0
	aU = m.G1
	aV = Fn10684(m, l3, l1+l2<<2, b+32, l, b+80, l, H, aU+16540, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aV < l {
		goto y
	}
	if d != 0 {
		I = d
		goto z
	}
	aW = m.G18
	L = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < L {
		goto A
	}
	aX = m.G18
	*(*int32)(unsafe.Add(a, uint32(aX))) = L + 1
A:
	N = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	I = N
z:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aY != 0 {
		goto B
	}
	aZ = m.G18
	O = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < O {
		goto C
	}
	a0 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a0))) = O + 1
C:
	a1 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a2 != 0 {
		goto D
	}
	a3 = m.G18
	P = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < P {
		goto E
	}
	a4 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a4))) = P + 1
E:
	a5 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 != 0 {
		goto F
	}
	a7 = m.G17
	Q = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Q {
		goto G
	}
	a8 = m.G17
	*(*int32)(unsafe.Add(a, uint32(a8))) = Q + 1
G:
	a9 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
F:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ba != 0 {
		goto H
	}
	bb = m.G17
	R = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < R {
		goto I
	}
	bc = m.G17
	*(*int32)(unsafe.Add(a, uint32(bc))) = R + 1
I:
	bd = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
H:
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if be != 0 {
		goto J
	}
	bf = m.G17
	S = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < S {
		goto K
	}
	bg = m.G17
	*(*int32)(unsafe.Add(a, uint32(bg))) = S + 1
K:
	bh = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
J:
	bi = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bj != 0 {
		h = n
		goto L
	}
	if 1073741823 < n {
		U = n
		goto M
	}
	bk = m.G5
	T = n + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = T
	U = T
M:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	h = U
L:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bm != 0 {
		i = h
		goto N
	}
	if 1073741823 < h {
		W = h
		goto O
	}
	bn = m.G5
	V = h + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = V
	W = V
O:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	i = W
N:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bp != 0 {
		j = I
		x = i
		goto t
	}
	if 1073741823 < i {
		Y = i
		goto P
	}
	bq = m.G5
	X = i + 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = X
	Y = X
P:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	j = I
	x = Y
t:
	if 1073741823 < x {
		goto Q
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = x + 1
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bM = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		k = bM
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	bN = m.G5
	if 1073741823 < aR {
		k = bN
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	bO = m.G5
	if aS != 0 {
		k = bO
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	bP = m.G5
	k = bP
b:
	m.G0 = b + 128
	return k
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if r == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	aA = m.G1
	Fn10566(m, aA+16516, 141, aA+2275)
	a = m.M
	k = 0
	goto b
y:
	if d == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 16540
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27538
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, o+124398, b)
	a = m.M
	goto a
r:
	if l2 != 0 {
		goto s
	}
	bs = m.G18
	e = *(*int32)(unsafe.Add(a, uint32(bs)))
	if e < 1073741824 {
		goto R
	}
	bt = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
S:
	bu = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
v:
	bw = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = m.G17
	f = *(*int32)(unsafe.Add(a, uint32(bx)))
	if f < 1073741824 {
		goto T
	}
	by = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
U:
	bz = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
w:
	bB = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	ad = 1073741824
	bC = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bC)))
	if c < ad {
		goto V
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	af = c
W:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	J = af
x:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bG
	bH = m.G18
	j = bH
	x = J
	goto t
X:
	aa = m.G18
	*(*int32)(unsafe.Add(a, uint32(aa))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	if 1073741821 < e {
		goto v
	}
	bv = m.G18
	*(*int32)(unsafe.Add(a, uint32(bv))) = e + 3
	goto v
R:
	Z = m.G18
	*(*int32)(unsafe.Add(a, uint32(Z))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	if e != 1073741823 {
		goto X
	}
	goto S
Y:
	ac = m.G17
	*(*int32)(unsafe.Add(a, uint32(ac))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	if 1073741821 < f {
		goto w
	}
	bA = m.G17
	*(*int32)(unsafe.Add(a, uint32(bA))) = f + 3
	goto w
T:
	ab = m.G17
	*(*int32)(unsafe.Add(a, uint32(ab))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	if f != 1073741823 {
		goto Y
	}
	goto U
Z:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	if 1073741821 < c {
		J = 1073741824
		goto x
	}
	bF = m.G5
	ah = c + 3
	*(*int32)(unsafe.Add(a, uint32(bF))) = ah
	J = ah
	goto x
V:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	if c != 1073741823 {
		goto Z
	}
	af = ad
	goto W
}
