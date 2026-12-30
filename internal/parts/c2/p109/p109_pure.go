//go:build !arm64 && !amd64

package p109

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p108"
	"unsafe"
)

func Fn1714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, ab, bC, L, N, ac, O, ad, bD, bE, p, bF, ae, bG, af int32
	var D, ag, bH, ah, bI, E, ai, P, s, aj, bJ, ak, bK, al, Q, bL int32
	var am, bM, t, bN, an, ao, bO, bP, bQ, ap, aq, F, ar, as, at, G int32
	var au, R, S, av, bR, T, bS, u, aw, ax, bT, bU, bV, ay, c, az int32
	var bW, U, bX, v, aA, aB, bY, bZ, b0, aC, e, b1, b2, V, W, aD int32
	var aE, aF, aG, w, q, aH, aI, aJ, d, aK, aL, aM, aN, H, aO, b3 int32
	var X, b4, x, aP, aQ, b5, b6, b7, aR, f, b8, b9, Y, Z, aS, aT int32
	var aU, aV, aW, y, r, aX, aY, j, aZ, a0, a1, a2, ca, cb, I, l int32
	var a3, a4, a5, a6, cc, a7, aa, cd, a8, n, z, A, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, k, g, h int32
	var i, bq, br, bs, bt, bu, bv, o, bw, B, J, bx, by, K, bz, bA int32
	var C int32
	var ce int64
	_, _ = bN, bQ
	bB = m.G0
	b = bB - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	ab = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bC
	ce = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	if l3 == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L <= -1 {
		goto b
	}
	if L == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 974
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27635
	bN = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto L
	}
	an = t + 6745
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	if l2 < 0 {
		goto N
	}
	ao = 2
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, t+124861, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	at = m.G1
	Fn1615(m, at+931, 90, at+1428)
	a = m.M
	C = 0
d:
	m.G0 = b + 48
	return C
g:
	av = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[2])))
	T = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[3])))
	bS = *(*int32)(unsafe.Add(a, uint32(T)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bR, T, bS)
	a = m.M
	if u == 0 {
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		c = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
	c = u
p:
	az = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[4])))
	bX = *(*int32)(unsafe.Add(a, uint32(U)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bW, U, bX)
	a = m.M
	if v == 0 {
		goto Q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		e = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aA + 1
	e = v
q:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = m.G12
	if b1 == b2 {
		goto R
	}
	w = e
	q = 0
	aH = b + 36
	aI = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aJ = 0
	d = Fn1605(m, w, aH, aI, aJ)
	a = m.M
	if q == aJ {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	H = 0
	if d == H {
		bp = H
		goto s
	}
	aO = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[2])))
	X = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[5])))
	b4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b3, X, b4)
	a = m.M
	if x == 0 {
		goto T
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		f = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aP + 1
	f = x
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = m.G12
	if b8 == b9 {
		goto U
	}
	aW = b + 36
	y = f
	r = 0
	aX = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	aY = 0
	j = Fn1605(m, y, aW, aX, aY)
	a = m.M
	if r == aY {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if j != 0 {
		goto W
	}
	k = c
	g = 0
	h = d
	i = 98
c:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto v
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if h == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if g == 0 {
		o = i
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		o = i
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		o = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = i
a:
	bw = m.G1
	Fn1615(m, bw+931, o, bw+1428)
	a = m.M
	B = 0
X:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		C = B
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		C = B
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		C = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	C = B
	goto d
e:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	R = G
	S = au
	goto g
Y:
	if p == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	switch l2 {
	case 0:
		goto Z
	case 1:
		P = 0
		goto w
	case 2:
		goto aa
	default:
		goto K
	}
n:
	bD = m.G1
	bE = Fn1701(m, l3, l1+l2<<2, b+32, b+24, l2, L, bD+974)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bE < 0 {
		goto Y
	}
	if p != 0 {
		D = p
		goto ab
	}
	bF = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ae {
		goto ac
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = ae + 1
ac:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	D = af
ab:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag != 0 {
		R = D
		S = ag
		goto g
	}
	bH = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ah {
		G = D
		goto e
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = ah + 1
	G = D
	goto e
o:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	goto n
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	goto o
x:
	bL = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < am {
		G = Q
		goto e
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = am + 1
	G = Q
	goto e
Z:
	bJ = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ak {
		goto af
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ak + 1
af:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	Q = al
	goto x
w:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if P != 0 {
		R = s
		S = P
		goto g
	}
	Q = s
	goto x
aa:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	P = E
	goto w
L:
	an = t + 7219
	goto M
N:
	ao = 0
	goto O
P:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto y
	}
	bT = m.G22
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, ax, bU)
	a = m.M
	if bV != 0 {
		goto ai
	}
	o = 96
	goto a
y:
	ay = Fn1618(m, T)
	a = m.M
	if ay != 0 {
		c = ay
		goto p
	}
	o = 96
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
s:
	k = c
	g = bp
	h = 0
	i = 97
	goto c
z:
	bp = 0
	goto s
Q:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto aj
	}
	bY = m.G22
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aB, bZ)
	a = m.M
	if b0 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aC = Fn1618(m, U)
	a = m.M
	if aC == 0 {
		goto z
	}
	e = aC
	goto q
R:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
al:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	w = V
	q = W
	aH = b + 32
	aI = 2
	goto S
T:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto B
	}
	b5 = m.G22
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aQ, b6)
	a = m.M
	if b7 != 0 {
		goto am
	}
	k = c
	g = H
	h = d
	i = 98
	goto c
B:
	aR = Fn1618(m, X)
	a = m.M
	if aR != 0 {
		f = aR
		goto t
	}
	k = c
	g = H
	h = d
	i = 98
	goto c
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
U:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aS + 1
an:
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aT + 1
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	aW = b + 32
	y = Y
	r = Z
	aX = 2
	goto V
W:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G12
	if ca != cb {
		goto ap
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3 + 1
aq:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a4 + 1
ar:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	cc = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[6])))
	if a7 == 0 {
		goto as
	}
	n = a7
	z = I
	A = l
	a9 = b + 32
	ba = 1
at:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bb + 1
au:
	bc = m.Env.PyObject_Vectorcall(m, z, a9, ba, n)
	a = m.M
	if A == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	if bc != 0 {
		B = bc
		goto X
	}
	o = 96
	goto a
av:
	k = c
	g = j
	h = d
	i = 96
	goto c
as:
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	k = I
	g = j
	h = d
	i = 96
	goto c
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	cd = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[6])))
	if a8 == aa {
		goto av
	}
	n = a8
	z = c
	A = aa
	a9 = b + 36
	ba = -2147483648
	goto at
}
func Fn1975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, b, S, bE, an, T, U, ao, V, ap, W, aq, X, ar, bF, bG int32
	var as, bH, at, bI, au, t, av, u, aw, v, bJ, Y, bK, Z, w, ax int32
	var ay, x, az, aa, ab, ac, aA, ad, aB, bL, aC, bM, aD, ae, y, aE int32
	var n, bN, aF, aG, bO, bP, bQ, o, p, bR, aH, bS, af, bT, aI, bU int32
	var bV, c, aJ, bW, bX, aK, aL, aM, q, bY, aN, bZ, z, ag, A, B int32
	var aO, d, C, r, f, g, b0, b1, aP, b2, ah, aQ, ai, aR, aj, aS int32
	var ak, aT, aU, b3, b4, b5, aV, aW, aX, aY, aZ, e, D, a0, a1, a2 int32
	var b6, h, a3, b7, b8, E, a4, a5, a6, a7, a8, a9, ba, bb, bc, F int32
	var j, G, H, i, bd, be, bf, bg, al, am, bh, k, l, bi, bj, I int32
	var bk, bl, J, bm, bn, K, bo, bp, L, bq, br, bs, N, b9, ca, cb int32
	var O, bt, bu, P, bv, bw, Q, bx, by, R, bz, bA, bB, s int32
	var bC, cc, cd int64
	_, _, _ = bN, bQ, cb
	bD = m.G0
	b = bD - 112
	m.G0 = b
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	S = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	cc = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
	}
	if T == 0 {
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
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 12686
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	bN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto M
	}
	aF = n + 6745
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 2 {
		goto O
	}
	aG = 4
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, n+124861, b)
	a = m.M
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if P == 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	bB = m.G1
	Fn1920(m, bB+12537, 42, bB+3383)
	a = m.M
	s = 0
c:
	m.G0 = b + 112
	return s
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 12686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 27635
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, N+124861, b+32)
	a = m.M
	goto e
a:
	bR = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[10])))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bT = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aI == 0 {
		goto Q
	}
	bU = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, af, aH)
	a = m.M
	c = bU
R:
	if c != 0 {
		goto S
	}
	al = 55
	am = 0
x:
	bh = m.G1
	Fn1920(m, bh+12537, al, bh+3383)
	a = m.M
	k = am
	l = 0
y:
	if k == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if J == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L == 0 {
		s = l
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		s = l
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		s = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	s = l
	goto c
r:
	Z = 0
	switch l2 + -2 {
	case 0:
		aa = Z
		ab = Z
		goto z
	case 1:
		ay = Z
		goto A
	case 2:
		goto T
	default:
		goto L
	}
s:
	bF = m.G1
	bG = Fn1966(m, l3, l1+l2<<2, b+64, b+96, l2, T, bF+12686)
	a = m.M
	if bG < 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as != 0 {
		t = as
		goto U
	}
	bH = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < at {
		goto V
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = at + 1
V:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	t = au
U:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av != 0 {
		v = av
		goto W
	}
	u = *(*int32)(unsafe.Add(a, uint32(an)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	v = u
W:
	if 1 < uint32(l2) {
		o = t
		p = v
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bJ == 0 {
		bs = l2
		goto w
	}
	Y = l2 + 1
	if Y == 2 {
		o = t
		p = v
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+96+Y<<2)))
	if bK == 0 {
		bs = Y
		goto w
	}
	o = t
	p = v
	goto a
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	goto s
u:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto t
v:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto u
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto v
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	if aa != 0 {
		ae = aa
		goto ae
	}
	bL = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aC {
		goto af
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = aC + 1
af:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	ae = aD
ae:
	if ab != 0 {
		o = ae
		p = ab
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(an)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	o = ae
	p = y
	goto a
A:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aa = x
	ab = ay
	goto z
T:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	ay = w
	goto A
M:
	aF = n + 7219
	goto N
O:
	aG = 2
	goto P
Q:
	bV = m.Env.PyObject_GetAttr(m, af, aH)
	a = m.M
	c = bV
	goto R
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G14
	if aJ == bW {
		goto aj
	}
	bX = m.G13
	if aJ != bX {
		goto ak
	}
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK <= 1073741823 {
		goto al
	}
	d = c
	C = 0
	r = 0
m:
	f = 0
	g = C
n:
	if r != 0 {
		goto am
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = m.G14
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b0 != b1 {
		goto an
	}
	if aP <= g {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(b2+g<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aQ < 1073741824 {
		aj = ah
		aS = aQ
		goto B
	}
	ak = ah
C:
	e = ak
	D = g + 1
ao:
	if f == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	b6 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[11])))
	if h != 0 {
		goto aq
	}
	j = d
	G = e
	H = 56
	i = e
p:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto D
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if i == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	al = H
	am = G
	goto x
E:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	bc = 55
	F = 0
	if q == F {
		al = bc
		am = F
		goto x
	}
	j = q
	G = F
	H = bc
	i = F
	goto p
G:
	if 1073741823 < ag {
		d = z
		C = A
		r = B
		goto m
	}
	aO = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		d = z
		C = A
		r = B
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = z
	C = A
	r = B
	goto m
ak:
	q = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if q == 0 {
		goto E
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bY)+112))
	if aN == 0 {
		goto E
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	z = q
	ag = bZ
	A = -1
	B = aN
	goto G
al:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aM = 0
	z = c
	ag = aL
	A = aM
	B = aM
	goto G
d:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto H
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY <= 1073741823 {
		goto ar
	}
	k = f
	l = aX
	goto y
am:
	aT = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aT != 0 {
		e = aT
		D = g
		goto ao
	}
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto d
	}
	b3 = m.G25
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = Fn1972(m, aU, b4)
	a = m.M
	if b5 != 0 {
		goto as
	}
	j = d
	G = f
	H = 55
	i = 0
	goto p
B:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
	ak = aj
	goto C
an:
	if aP <= g {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		ak = ai
		goto C
	}
	aj = ai
	aS = aR
	goto B
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
ar:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	k = f
	l = aZ
	goto y
aq:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a3 + 1
at:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[12])))
	E = m.Env.PyObject_VectorcallMethod(m, b8, b+64, int32(-2147483645), h)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto I
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if E == 0 {
		j = d
		G = e
		H = 56
		i = 0
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		f = e
		g = D
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		f = e
		g = D
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	f = e
	g = D
	goto n
}
func Fn2211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bq, b, A, o, B, ab, C, ac, D, ad, E, ae, F, af, br int32
	var bs, G, ag, H, I, J, ah, ai, aj, K, L, bt, ak, al, bu, bv int32
	var N, am, O, an, bw, ao, bx, by, bz, bA, ap, bB, bC, bD, bE, aq int32
	var bF, bG, bH, bI, ar, bJ, bK, as, P, Q, at, bL, au, av, R, d int32
	var e, bM, bN, bO, bP, aw, f, S, ax, ay, T, az, aA, aB, U, aC int32
	var aD, aE, aF, V, aG, W, aH, bQ, aI, bR, bS, bT, aJ, bU, bV, bW int32
	var aK, bX, bY, h, bZ, aL, aM, b0, b1, b2, aN, b3, X, b4, i, aO int32
	var aP, b5, b6, b7, aQ, c, b8, b9, Y, Z, aR, aS, aT, aU, j, g int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, k, p, a4, a5, q, a6, a7 int32
	var r, a8, a9, s, ba, bb, t, bc, bd, l, u, ca, cb, cc, v, be int32
	var bf, w, bg, bh, x, bi, bj, y, bk, bl, z, bm, bn, bo, n int32
	var bp, cd, ce, cf int64
	_, _, _ = bZ, b2, cc
	aa = 0
	bq = m.G0
	b = bq - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	A = m.G1
	cd = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	if l3 == aa {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 44825
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27635
	bZ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto E
	}
	aL = h + 6745
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 2 {
		goto G
	}
	aM = 5
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, h+124861, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	bo = m.G1
	Fn2093(m, bo+44709, 227, bo+4405)
	a = m.M
	n = 0
e:
	m.G0 = b + 128
	return n
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 44825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, u+124861, b+32)
	a = m.M
	goto c
I:
	l = e + 2
	goto a
J:
	l = e + 3
	goto a
b:
	aN = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[16])))
	X = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[17])))
	b4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, b3, X, b4)
	a = m.M
	if i == 0 {
		goto K
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		c = i
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aO + 1
	c = i
u:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = m.G12
	if b8 == b9 {
		goto L
	}
	j = c
	g = 0
	aV = b + 68
	aW = -2147483648
M:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aY = Fn2079(m, j, aV, aW)
	a = m.M
	if g == aX {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto v
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if aY != 0 {
		k = aY
		goto N
	}
w:
	a3 = m.G1
	Fn2093(m, a3+44709, 236, a3+4405)
	a = m.M
	k = 0
N:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		n = k
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		n = k
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = k
	goto e
o:
	f = 1
	switch l2 + -2 {
	case 0:
		aD = f
		aE = f
		aF = f
		goto x
	case 1:
		aA = f
		aB = f
		goto y
	case 2:
		ay = f
		goto z
	case 3:
		goto O
	default:
		goto D
	}
p:
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+87)))
	if bs&4 == 0 {
		goto P
	}
	G = l2 << 2
	ag = l1 + G
	H = b + 64 + G
	I = 0
Q:
	J = I << 2
	ah = *(*int32)(unsafe.Add(a, uint32(l3+16+J)))
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	if ai == 0 {
		goto R
	}
	aj = ai
	K = H + 4
	L = b + 96 + G
S:
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bt == ah {
		goto T
	}
	ak = 4
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	if al != 0 {
		aj = al
		K = K + ak
		L = L + ak
		goto S
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bu = m.G1
	bv = Fn2197(m, ah, b+64, H, b+124, bu+44825)
	a = m.M
	switch bv + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto U
	}
A:
	ao = I + 1
	if ao != o {
		I = ao
		goto Q
	}
V:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bz != 0 {
		goto W
	}
	bA = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ap {
		goto X
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ap + 1
X:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
W:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bD != 0 {
		goto Y
	}
	bE = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto Z
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
Z:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bH != 0 {
		goto aa
	}
	bI = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ar {
		goto ab
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ar + 1
ab:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bK
aa:
	if 1 < l2 {
		goto b
	}
	as = (2 - l2) & 3
	if as == 0 {
		R = l2
		goto ac
	}
	P = b + 96 + l2<<2
	Q = l2
	at = as
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if bL == 0 {
		l = Q
		goto a
	}
	au = Q + 1
	av = at + -1
	if av != 0 {
		P = P + 4
		Q = au
		at = av
		goto ad
	}
	R = au
ac:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = b + 96 + R<<2
	e = R
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if bM == 0 {
		l = e
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bN != 0 {
		goto af
	}
	l = e + 1
	goto a
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto p
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	goto q
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	goto r
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ac {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto s
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ab {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	goto t
P:
	bx = m.G1
	by = Fn2199(m, l3, b+64, b+96, l2, o, bx+44825, 1)
	a = m.M
	if by < 0 {
		goto c
	}
	goto V
U:
	O = *(*int32)(unsafe.Add(a, uint32(ag+J)))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
al:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bw<<2))) = O
	goto A
T:
	N = *(*int32)(unsafe.Add(a, uint32(ag+J)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
am:
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	goto A
af:
	bO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bO == 0 {
		goto I
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bP == 0 {
		goto J
	}
	aw = e + 4
	if aw != 2 {
		d = d + 16
		e = aw
		goto ae
	}
	goto b
x:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aH + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	if aE == 0 {
		goto ap
	}
	bQ = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aI {
		goto aq
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aI + 1
aq:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
ap:
	if aD == 0 {
		goto ar
	}
	bT = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aJ {
		goto as
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = aJ + 1
as:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
ar:
	if aF == 0 {
		goto b
	}
	bW = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aK {
		goto at
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aK + 1
at:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	goto b
y:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	aD = aA
	aE = 0
	aF = aB
	goto x
z:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	aA = 0
	aB = ay
	goto y
O:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	ay = 0
	goto z
E:
	aL = h + 7219
	goto F
G:
	aM = 2
	goto H
K:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ax
	}
	b5 = m.G22
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aP, b6)
	a = m.M
	if b7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aQ = Fn2096(m, X)
	a = m.M
	if aQ == 0 {
		goto w
	}
	c = aQ
	goto u
L:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aR {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR + 1
ay:
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aS {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS + 1
az:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	j = Y
	g = Z
	aV = b + 64
	aW = 1
	goto M
}
func Fn3394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bv, d, U, V, i, W, bw, c, X, e, Y, Z, C, aa, bx int32
	var ab, ac, s, by, D, bz, bA, bB, ad, bC, ae, af, ag, ah, ai, aj int32
	var ak, b, bD, bE, bF, N, bG, bH, E, bI, bJ, t, al, am, an, l int32
	var ao, bK, ap, bL, aq, bM, bN, ar, as, at, au, av, bO, bP, aw, ax int32
	var ay, u, bQ, bR, bS, bT, v, bU, az, bV, aA, bW, bX, aB, n, aC int32
	var o, aD, aE, bY, aF, bZ, aG, b0, b1, aH, aI, aJ, aK, b2, O, b3 int32
	var w, aL, aM, b4, b5, b6, aN, j, b7, aO, b8, aP, b9, ca, p, aQ int32
	var aR, F, P, cb, cc, cd, aS, aT, ce, cf, h, aU, aV, aW, aX, cg int32
	var ch, aY, aZ, a0, ci, G, Q, a1, H, x, cj, ck, cl, cm, y, cn int32
	var a2, co, a3, cp, cq, a4, R, a5, a6, a7, S, a8, a9, I, J, ba int32
	var bb, bc, bd, be, z, A, bf, bg, K, L, bh, bi, k, bj, f, g int32
	var bk, bl, q, r, bm, bn, bo, bp, bq, br, bs, bt, B int32
	var bu int64
	_, _ = by, bB
	T = 0
	bv = m.G0
	d = bv - 32
	m.G0 = d
	U = 2
	if U < l2 {
		goto D
	}
	V = U
E:
	i = m.Env.PyTuple_FromArray(m, l1+8, V+-2)
	a = m.M
	if i == 0 {
		B = T
		goto c
	}
	if l3 == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto h
	}
	if W == 0 {
		goto g
	}
	bw = m.G1
	Fn3395(m, bw+94045, l3)
	a = m.M
h:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad < 1073741824 {
		goto F
	}
i:
	ak = m.G1
	Fn3199(m, ak+90571, 250, ak+2677)
	a = m.M
	B = T
c:
	m.G0 = d + 32
	return B
D:
	V = l2
	goto E
d:
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= bs {
		B = r
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		B = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	B = r
	goto c
m:
	q = bl
	r = 0
	goto d
a:
	bk = m.G1
	Fn3199(m, bk+90571, g, bk+2677)
	a = m.M
	bl = f
	goto m
n:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bD != 0 {
		goto G
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+87)))
	if bF&16 != 0 {
		goto H
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bH
	E = 253
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	t = Fn3226(m, bJ, d+24, -2147483647, N)
	a = m.M
	if t == N {
		f = b
		g = E
		goto a
	}
	al = 0
	Fn3234(m, t, al, al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		f = b
		g = E
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		f = b
		g = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = b
	g = E
	goto a
F:
	aj = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto i
o:
	bC = *(*int32)(unsafe.Add(a, uint32(C)+152))
	ae = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if ae != 0 {
		b = ae
		goto n
	}
	af = 250
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		f = ag
		g = af
		goto a
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	f = ai
	g = af
	goto a
g:
	if l2 < 2 {
		goto I
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
J:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
K:
	Z = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[18])))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[19])))
	if aa < 1 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bx != 16 {
		goto o
	}
	ab = m.G1
	ac = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[19]))) = ac
	s = *(*int32)(unsafe.Add(a, uint32(ab+975540+ac<<2)+1460))
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(s))) = bu
	by = m.Env.PyObject_Init(m, s, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	b = s
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 94045
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D + 7219
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D + 27635
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+124861, d)
	a = m.M
	goto h
b:
	bj = m.G1
	Fn3199(m, bj+90571, k, bj+2677)
	a = m.M
	bl = b
	goto m
p:
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		k = L
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		k = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	k = L
	goto b
e:
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		q = b
		r = z
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		q = b
		r = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = b
	r = z
	goto d
q:
	be = m.G1
	Fn3199(m, be+90571, bc, be+2677)
	a = m.M
	z = 0
	A = bd
	goto e
r:
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		k = J
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		k = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	k = J
	goto b
L:
	S = 263
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		k = S
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		k = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = S
	goto b
s:
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		z = a5
		A = R
		goto e
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	z = a7
	A = R
	goto e
G:
	n = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if n != 0 {
		goto M
	}
	f = b
	g = 262
	goto a
H:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l == 0 {
		f = b
		g = 254
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
N:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = e
	bK = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[20])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bL)+76))
	if aq == 0 {
		goto O
	}
	bM = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, l)
	a = m.M
	ar = bM
P:
	if 0 <= ar {
		goto Q
	}
	K = l
	L = 254
	goto p
O:
	bN = m.Env.PyObject_SetAttr(m, c, ap, l)
	a = m.M
	ar = bN
	goto P
Q:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
R:
	av = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	aw = m.Env.PyObject_VectorcallMethod(m, bP, d+20, int32(-2147483646), int32(0))
	a = m.M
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
	if aw == 0 {
		f = b
		g = 255
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	u = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	bS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[30])))
	v = Fn3191(m, u+818236, bQ, b, bR, bS, bT)
	a = m.M
	if v == 0 {
		f = b
		g = 256
		goto a
	}
	bU = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[31])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bV)+76))
	if aA == 0 {
		goto S
	}
	bW = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, v)
	a = m.M
	aB = bW
T:
	if 0 <= aB {
		R = v
		goto s
	}
	bc = 260
	bd = v
	goto q
S:
	bX = m.Env.PyObject_SetAttr(m, c, az, v)
	a = m.M
	aB = bX
	goto T
M:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
U:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = e
	o = m.Env.PyNumber_Add(m, n, i)
	a = m.M
	if o == 0 {
		K = n
		L = 262
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bY = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[20])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+76))
	if aG == 0 {
		goto V
	}
	b0 = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, aF, o)
	a = m.M
	aH = b0
W:
	if 0 <= aH {
		goto X
	}
	I = o
	J = 262
	goto r
V:
	b1 = m.Env.PyObject_SetAttr(m, c, aF, o)
	a = m.M
	aH = b1
	goto W
X:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	aK = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[21])))
	O = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[22])))
	b3 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b2, O, b3)
	a = m.M
	if w == 0 {
		goto Y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		j = w
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aL + 1
	j = w
x:
	b7 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[20])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aP == 0 {
		goto Z
	}
	b9 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	p = b9
aa:
	if p == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	aQ = d + 24
	aR = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[23])))
	P = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[24])))
	if P != cb {
		goto ab
	}
	aS = 24
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(F+aS)))
	if aT == 0 {
		goto y
	}
	ce = m.T0[aT].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, aQ, -2147483646, 0)
	a = m.M
	h = ce
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if h != 0 {
		goto ae
	}
	f = b
	g = 263
	goto a
Y:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto B
	}
	b4 = m.G22
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aM, b5)
	a = m.M
	if b6 != 0 {
		goto af
	}
	f = b
	g = 263
	goto a
B:
	aN = Fn3206(m, O)
	a = m.M
	if aN != 0 {
		j = aN
		goto x
	}
	f = b
	g = 263
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
Z:
	ca = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	p = ca
	goto aa
y:
	cf = m.Env.PyObject_VectorcallDict(m, F, aQ, int32(-2147483646), int32(0))
	a = m.M
	h = cf
	goto ad
ab:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(P)+85)))
	if cc&8 == 0 {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(P)+28))
	aS = cd
	goto ac
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ch = m.G13
	if cg != ch {
		goto ag
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if aY <= 1073741823 {
		goto ah
	}
	H = h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	x = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[28])))
	ck = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[29])))
	cl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[21])))
	cm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[32])))
	y = Fn3191(m, x+818252, cj, b, ck, cl, cm)
	a = m.M
	if y != 0 {
		goto ai
	}
	f = b
	g = 264
	goto a
C:
	if 1073741823 < Q {
		H = G
		goto f
	}
	a1 = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		H = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	H = G
	goto f
ag:
	a0 = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if a0 != 0 {
		goto aj
	}
	I = h
	J = 263
	goto r
ah:
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	G = h
	Q = aZ
	goto C
aj:
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	G = a0
	Q = ci
	goto C
ai:
	cn = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[31])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(co)+76))
	if a3 == 0 {
		goto ak
	}
	cp = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, c, a2, y)
	a = m.M
	a4 = cp
al:
	if 0 <= a4 {
		R = y
		goto s
	}
	bc = 266
	bd = y
	goto q
ak:
	cq = m.Env.PyObject_SetAttr(m, c, a2, y)
	a = m.M
	a4 = cq
	goto al
}
func Fn3646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bt, b, bu, P, Q, ae, R, bv, bw, i, F, bx, by, bz, G int32
	var af, c, ag, p, bA, S, j, bB, ah, T, H, bC, bD, bE, ai, aj int32
	var ak, U, al, bF, I, k, l, bG, am, bH, an, bI, bJ, q, x, bK int32
	var bL, bM, V, ao, J, ap, aq, ar, as, at, au, av, aw, bN, ax, bO int32
	var ay, bP, bQ, f, y, az, bR, aA, bS, aB, bT, bU, n, bV, aC, bW int32
	var aD, bX, bY, r, bZ, b0, d, aE, aF, aG, aH, aI, aJ, aK, aL, b1 int32
	var b2, b3, b4, aM, aN, aO, aP, o, aQ, b5, W, aR, b6, b7, e, b8 int32
	var aS, b9, aT, ca, cb, aU, aV, X, aW, aX, cc, aY, cd, aZ, ce, cf int32
	var Y, Z, a0, a1, aa, a2, a3, ab, a4, a5, a6, K, s, t, u, v int32
	var w, z, A, B, C, a7, D, L, a8, a9, N, ba, bb, O, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, ac, bp, g, h, bq int32
	var br, bs, E int32
	var cg int64
	_, _ = bz, bE
	ad = 0
	bt = m.G0
	b = bt - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bu = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	if l3 == ad {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto a
	}
	if P == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 98090
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 125320
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, H+124861, b)
	a = m.M
a:
	bs = m.G1
	Fn3457(m, bs+97998, 251, bs+4472)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
s:
	bG = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[34])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if an == 0 {
		goto G
	}
	bI = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	q = bI
H:
	if q != 0 {
		goto I
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	bK = m.G4
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = Fn3456(m, p, bL)
	a = m.M
	if bM != 0 {
		goto J
	}
	V = 0
	s = V
	t = V
	u = x
	v = 255
	w = V
b:
	z = s
	A = 0
	B = t
	C = u
	a7 = v
	D = w
K:
	Fn3459(m, p, k, I, l)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a8 {
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a9
	if a9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ba {
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bb
	if bb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bc {
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bd
	if bd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	if A == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	if C == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	if z == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	if D == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	if B == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	bo = m.G1
	Fn3457(m, bo+97998, a7, bo+4472)
	a = m.M
	ac = 0
	bp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bp == ac {
		E = ac
		goto e
	}
	g = bp
	h = ac
c:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		E = h
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		E = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	E = h
	goto e
L:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
M:
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
N:
	bF = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	I = j
	k = U
	l = bF
	goto s
O:
	if i == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
n:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(p)+92))
	S = bA
P:
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	if j == 0 {
		goto Q
	}
	bB = m.G5
	if j != bB {
		goto L
	}
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if ah != 0 {
		S = ah
		goto P
	}
	T = 0
	I = T
	k = T
	l = T
	goto s
q:
	if l2 != 1 {
		goto F
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	c = G
	goto n
r:
	R = 0
	bv = m.G1
	bw = Fn3584(m, l3, l1+l2<<2, b+64, R, b+60, l2, P, bv+98090, R)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bw < R {
		goto O
	}
	if l2 != 0 {
		c = i
		goto n
	}
	if i != 0 {
		c = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 98090
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 125320
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, F+124861, b+32)
	a = m.M
	goto a
E:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto r
G:
	bJ = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	q = bJ
	goto H
J:
	av = m.G1
	Fn3457(m, av+97998, 255, av+4472)
	a = m.M
	Fn3458(m, p, b+92, b+88, b+84)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
T:
	bN = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[35])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if ay == 0 {
		goto U
	}
	bP = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	f = bP
V:
	y = 257
	if f != 0 {
		goto W
	}
	az = 0
	s = c
	t = az
	u = x
	v = y
	w = az
	goto b
I:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+92))
	J = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = I
	if J == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if k == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if l == 0 {
		g = c
		h = q
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		g = c
		h = q
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		g = c
		h = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = c
	h = q
	goto c
U:
	bQ = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	f = bQ
	goto V
W:
	bR = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[36])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aB == 0 {
		goto X
	}
	bT = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	n = bT
Y:
	if n != 0 {
		goto Z
	}
	s = c
	t = 0
	u = x
	v = y
	w = f
	goto b
X:
	bU = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	n = bU
	goto Y
Z:
	bV = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[37])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aD == 0 {
		goto aa
	}
	bX = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	r = bX
ab:
	if r != 0 {
		goto ac
	}
	s = c
	t = n
	u = x
	v = 258
	w = f
	goto b
aa:
	bY = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	r = bY
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483644), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if d == 0 {
		a6 = y
		goto x
	}
	b1 = m.G18
	if d == b1 {
		goto y
	}
	b2 = m.G17
	if d == b2 {
		goto y
	}
	b3 = m.G5
	if d != b3 {
		goto ad
	}
y:
	b4 = m.G18
	aP = base.B2i32(d == b4)
ae:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP != 0 {
		goto af
	}
	if 1073741823 < o {
		goto z
	}
	aQ = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	b5 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[39])))
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aR {
		e = W
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aR + 1
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[39])))
	e = b7
d:
	b8 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[34])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aT == 0 {
		goto ag
	}
	ca = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, e)
	a = m.M
	aU = ca
ah:
	aV = 0
	if aV <= aU {
		goto ai
	}
	X = 0
	z = X
	A = e
	B = X
	C = aV
	a7 = y
	D = X
	goto K
x:
	K = 0
	s = K
	t = K
	u = K
	v = a6
	w = K
	goto b
ad:
	aM = 0
	aN = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aM <= aN {
		aP = aN
		goto ae
	}
	aO = 0
	s = aO
	t = aM
	u = d
	v = y
	w = aO
	goto b
af:
	if 1073741823 < o {
		e = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		e = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		e = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = d
	goto d
ag:
	cb = m.Env.PyObject_SetAttr(m, c, aS, e)
	a = m.M
	aU = cb
	goto ah
ai:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	cc = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[34])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aZ == 0 {
		goto aj
	}
	ce = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	Y = ce
ak:
	if Y != 0 {
		goto al
	}
	a6 = 259
	goto x
aj:
	cf = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	Y = cf
	goto ak
al:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	Fn3459(m, p, k, I, l)
	a = m.M
	g = c
	h = Y
	goto c
}
func Fn3670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, X, bj, u, Y, H, Z, I, aa, J, bk, bl, K, ab, L int32
	var ac, v, bm, bn, bo, N, bp, bq, ad, O, P, ae, br, af, ag, Q int32
	var j, k, bs, bt, bu, bv, ah, d, g, ai, bw, aj, bx, ak, by, bz int32
	var e, bA, bB, bC, bD, al, am, bE, w, bF, bG, bH, an, bI, bJ, bK int32
	var bL, ao, ap, aq, ar, bM, bN, f, as, at, au, bO, bP, bQ, bR, av int32
	var aw, ax, ay, bS, az, x, bT, bU, bV, aA, h, bW, bX, l, y, aB int32
	var aC, bY, bZ, n, aD, aE, aF, R, aG, aH, aI, aJ, aK, o, b0, b1 int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, S, b2, b3, p, T, aV int32
	var aW, U, b4, b5, q, aX, aY, V, aZ, a0, a1, z, A, c, B, a2 int32
	var a3, a4, W, a5, a6, r, a7, a8, i, C, a9, ba, D, bb, bc, s int32
	var E, b6, b7, b8, F, bd, be, G, bf, bg, bh, t int32
	var b9 int64
	_, _ = bo, b8
	bi = m.G0
	b = bi - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	X = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	b9 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto l
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto m
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27635
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, v+124861, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bh = m.G1
	Fn3457(m, bh+5366, 431, bh+4472)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 5423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27635
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, E+124861, b+32)
	a = m.M
	goto c
I:
	s = j + 2
	goto b
J:
	s = j + 3
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	bw = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[42])))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ak == ai {
		goto K
	}
	by = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	e = by
L:
	if e != 0 {
		goto M
	}
	c = 436
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if B == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	a4 = m.G1
	Fn3457(m, a4+5366, c, a4+4472)
	a = m.M
	W = 0
	if e == W {
		i = W
		goto j
	}
	r = W
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		i = r
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		i = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = r
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		t = i
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		t = i
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		t = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = i
	goto e
o:
	ad = (2 - l2) & 3
	if ad == 0 {
		Q = l2
		goto N
	}
	O = l2
	P = b + 80 + l2<<2
	ae = ad
O:
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if br == 0 {
		s = O
		goto b
	}
	af = O + 1
	ag = ae + -1
	if ag != 0 {
		O = af
		P = P + 4
		ae = ag
		goto O
	}
	Q = af
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = Q
	k = b + 80 + Q<<2
P:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if bs == 0 {
		s = j
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bt != 0 {
		goto Q
	}
	s = j + 1
	goto b
F:
	N = 0
	bp = m.G1
	bq = Fn3584(m, l3, Y, b+64, N, b+80, l2, u, bp+5423, N)
	a = m.M
	if bq < N {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto f
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = 0
	bk = m.G1
	bl = Fn3584(m, l3, Y, b+64, J, b+80, l2, u, bk+5423, J)
	a = m.M
	if bl < J {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
G:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto m
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bu == 0 {
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bv == 0 {
		goto J
	}
	ah = j + 4
	if ah != 2 {
		j = ah
		k = k + 16
		goto P
	}
	goto f
K:
	bz = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	e = bz
	goto L
p:
	a6 = m.G1
	Fn3457(m, a6+5366, a5, a6+4472)
	a = m.M
	r = 0
	goto n
q:
	a5 = 439
	goto p
M:
	bA = m.G18
	if e == bA {
		goto r
	}
	bB = m.G17
	if e == bB {
		goto r
	}
	bC = m.G5
	if e != bC {
		goto V
	}
r:
	bD = m.G18
	am = base.B2i32(e == bD)
W:
	if am != 0 {
		goto X
	}
	bE = m.G1
	w = m.Env.PyObject_Repr(m, g)
	a = m.M
	if w != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto q
V:
	al = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= al {
		am = al
		goto W
	}
	c = 437
	goto a
g:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = A
	goto a
s:
	S = 439
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[43])))
	p = Fn3668(m, b+92, b3)
	a = m.M
	if p == 0 {
		c = S
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aV {
		goto t
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	b4 = m.G9
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	q = Fn3468(m, b5, b+68, -2147483647, U)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if q == 0 {
		c = S
		goto a
	}
	V = 0
	Fn3505(m, q, V, V, V)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		c = S
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	a1 = 439
	if a0 != 0 {
		c = a1
		goto a
	}
	z = q
	A = a1
	goto g
X:
	bI = m.G18
	if d == bI {
		goto v
	}
	bJ = m.G17
	if d == bJ {
		goto v
	}
	bK = m.G5
	if d != bK {
		goto Z
	}
v:
	bL = m.G18
	ap = base.B2i32(d == bL)
aa:
	if ap == 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
ab:
	ar = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	au = 440
	if f == 0 {
		c = au
		goto a
	}
	bO = m.G18
	if f == bO {
		goto y
	}
	bP = m.G17
	if f == bP {
		goto y
	}
	bQ = m.G5
	if f != bQ {
		goto ac
	}
y:
	bR = m.G18
	aw = base.B2i32(f == bR)
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if aw != 0 {
		goto w
	}
	bS = m.G1
	az = 441
	x = m.Env.PyObject_Repr(m, d)
	a = m.M
	if x == 0 {
		c = az
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[45])))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bV = m.G27
	if bU == bV {
		h = x
		goto ae
	}
	aA = Fn3608(m, x, bT)
	a = m.M
	if aA == 0 {
		c = az
		goto a
	}
	h = aA
ae:
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[46])))
	l = m.Env.PyUnicode_Concat(m, bX, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto af
	}
	if 1073741823 < y {
		goto A
	}
	aB = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bY = m.G9
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	n = Fn3468(m, bZ, b+68, -2147483647, aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	if n == aF {
		goto C
	}
	R = 0
	Fn3505(m, n, R, R, R)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if aG <= 1073741823 {
		goto ag
	}
	c = 441
	goto a
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[45])))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bH = m.G27
	if bG == bH {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
		goto s
	}
	an = Fn3608(m, w, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	if an == 0 {
		goto q
	}
	goto s
Z:
	ao = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ao {
		ap = ao
		goto aa
	}
	c = 440
	goto a
C:
	a5 = 441
	goto p
af:
	if 1073741823 < y {
		goto C
	}
	aT = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	aU = 441
	if aT != 0 {
		c = aU
		goto a
	}
	z = h
	A = aU
	goto g
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		c = au
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	aS = 440
	if aR == 0 {
		z = f
		A = aS
		goto g
	}
	c = aS
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
ai:
	aK = 443
	o = Fn3648(m, e, d)
	a = m.M
	if o == 0 {
		c = aK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aL = m.Env.PyObject_VectorcallMethod(m, b1, b+64, int32(-2147483646), int32(0))
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto D
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	if aL == 0 {
		c = aK
		goto a
	}
	r = aL
	goto n
ac:
	av = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if av < 0 {
		goto ah
	}
	aw = av
	goto ad
ag:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	aI = 441
	if aH == 0 {
		z = n
		A = aI
		goto g
	}
	c = aI
	goto a
}
func Fn3734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, I, br, J, K, X, L, Y, N, bs, bt, Z, bu, aa, bv int32
	var ab, r, ac, bw, ad, bx, ae, s, by, O, bz, P, af, Q, ag, bA int32
	var ah, bB, bC, bD, ai, bE, aj, bF, t, bG, bH, bI, u, v, c, ak int32
	var d, al, bJ, R, bK, n, am, an, bL, bM, bN, ao, f, bO, ap, bP int32
	var aq, bQ, bR, g, w, ar, bS, bT, S, T, as, at, au, av, l, o int32
	var aw, ax, bU, bV, ay, x, az, aA, aB, aC, aD, aE, bW, aF, bX, aG int32
	var bY, bZ, e, aH, aI, aJ, b0, b1, j, aK, U, aL, aM, aN, aO, aP int32
	var V, aQ, W, b2, k, aR, b3, b4, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, h, i, a4, p, y, a5, a6, z, a7, a8, A, a9 int32
	var ba, B, bb, bc, C, bd, be, bf, D, b5, b6, b7, E, bg, bh, F int32
	var bi, bj, G, bk, bl, H, bm, bn, bo, q int32
	var bp, b8, b9 int64
	_, _ = bI, b7
	bq = m.G0
	b = bq - 112
	m.G0 = b
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	I = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br
	b8 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto f
	}
	if J == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 74053
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27635
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, t+124861, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	bo = m.G1
	Fn3457(m, bo+74040, 1072, bo+4472)
	a = m.M
	q = 0
c:
	m.G0 = b + 112
	return q
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 74053
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27635
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, D+124861, b+32)
	a = m.M
	goto f
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
E:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	al = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[51])))
	R = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[52])))
	bK = *(*int32)(unsafe.Add(a, uint32(R)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, R, bK)
	a = m.M
	if n == 0 {
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		f = n
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = am + 1
	f = n
s:
	bO = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[53])))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aq == 0 {
		goto G
	}
	bQ = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, f, ap)
	a = m.M
	g = bQ
H:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto I
	}
	if 1073741823 < w {
		goto t
	}
	ar = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bT = m.G12
	if bS == bT {
		goto J
	}
	l = 0
	o = g
	aw = b + 64 | 4
	ax = -2147483645
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	ay = 0
	x = Fn3468(m, o, aw, ax, ay)
	a = m.M
	if l == ay {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if x == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	bW = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[55])))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aG == 0 {
		goto L
	}
	bY = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	e = bY
M:
	aH = 1078
	if e != 0 {
		goto N
	}
	h = c
	i = aH
a:
	a4 = m.G1
	Fn3457(m, a4+74040, i, a4+4472)
	a = m.M
	p = 0
	y = h
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto w
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		q = p
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		q = p
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = p
	goto c
o:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	bA = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ah {
		goto R
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ah + 1
R:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	bD = m.G17
	ai = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ai {
		goto S
	}
	bE = m.G17
	*(*int32)(unsafe.Add(a, uint32(bE))) = ai + 1
S:
	aj = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	bF = m.G5
	u = bF
	v = aj
	goto d
p:
	N = 0
	bs = m.G1
	bt = Fn3584(m, l3, l1+l2<<2, b+64, N, b+96, l2, J, bs+74053, N)
	a = m.M
	if bt < N {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != 0 {
		r = Z
		goto T
	}
	bu = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < aa {
		goto U
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = aa + 1
U:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	r = ab
T:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac != 0 {
		s = ac
		goto V
	}
	bw = m.G17
	ad = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ad {
		goto W
	}
	bx = m.G17
	*(*int32)(unsafe.Add(a, uint32(bx))) = ad + 1
W:
	ae = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	s = ae
V:
	if 1 < uint32(l2) {
		u = r
		v = s
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if by == 0 {
		bf = l2
		goto r
	}
	O = l2 + 1
	if O == 2 {
		u = r
		v = s
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+96+O<<2)))
	if bz == 0 {
		bf = O
		goto r
	}
	u = r
	v = s
	goto d
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Y + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	goto p
C:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto q
e:
	h = c
	i = 1077
	goto a
F:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto Z
	}
	bL = m.G22
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, an, bM)
	a = m.M
	if bN == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ao = Fn3476(m, R)
	a = m.M
	if ao == 0 {
		goto e
	}
	f = ao
	goto s
G:
	bR = m.Env.PyObject_GetAttr(m, f, ap)
	a = m.M
	g = bR
	goto H
x:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	h = a2
	i = a3
	goto a
I:
	if 1073741823 < w {
		goto e
	}
	aZ = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	a0 = 1077
	if aZ != 0 {
		h = c
		i = a0
		goto a
	}
	a1 = f
	a2 = c
	a3 = a0
	goto x
J:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = as + 1
aa:
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
ab:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	l = T
	o = S
	aw = b + 64
	ax = 4
	goto K
L:
	bZ = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	e = bZ
	goto M
N:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aJ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	j = m.Env.PyObject_VectorcallMethod(m, b1, b+64, int32(-2147483645), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto n
	}
	U = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		aM = U
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL
ad:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if j == 0 {
		h = c
		i = aH
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		W = V
		goto ae
	}
	aQ = V + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	W = aQ
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	b2 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[58])))
	if k == 0 {
		goto af
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aR + 1
ag:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[59])))
	aS = m.Env.PyObject_VectorcallMethod(m, b4, b+64, int32(-2147483646), k)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if aS != 0 {
		p = aS
		y = j
		goto O
	}
	h = j
	i = 1079
	goto a
af:
	if !(W <= 1073741823) {
		h = j
		i = 1079
		goto a
	}
	aX = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	aY = 1079
	if aX == 0 {
		a1 = d
		a2 = j
		a3 = aY
		goto x
	}
	h = j
	i = aY
	goto a
}
func Fn3888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, ad, bo, C, ae, L, af, N, ag, bp, bq, O, ah, P, ai int32
	var D, br, bs, bt, bu, bv, aj, Q, R, ak, bw, al, am, S, o, p int32
	var bx, by, bz, bA, an, ao, bB, ap, bC, T, bD, w, aq, ar, bE, bF int32
	var bG, as, h, bH, bI, U, V, at, au, av, aw, q, ax, x, ay, f int32
	var az, aA, aB, aC, bJ, W, aD, bK, bL, aE, c, e, aF, bM, X, bN int32
	var y, aG, aH, bO, bP, bQ, aI, g, bR, aJ, bS, aK, bT, bU, i, E int32
	var aL, bV, bW, Y, Z, aM, aN, aO, aP, z, r, aQ, aR, d, aS, aT int32
	var aU, aV, aW, aX, bX, aY, aZ, bY, bZ, b0, b1, a0, aa, a1, ab, F int32
	var a2, a3, a4, a5, a6, ac, j, k, l, n, a7, s, t, u, v, a8 int32
	var a9, ba, bb, bc, bd, G, be, bf, H, bg, bh, A, I, b2, b3, b4 int32
	var J, bi, bj, K, bk, bl, bm, B int32
	var b5 int64
	var b6 float64
	_, _ = bt, b4
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	b5 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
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
	ae = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 65397
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27635
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+124861, b)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	bm = m.G1
	Fn3790(m, bm+65385, 87, bm+1905)
	a = m.M
	B = 0
e:
	m.G0 = b + 96
	return B
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 65397
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 27635
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, I+124861, b+32)
	a = m.M
	goto c
H:
	A = o + 2
	goto b
I:
	A = o + 3
	goto b
f:
	ao = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[62])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[63])))
	bD = *(*int32)(unsafe.Add(a, uint32(T)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bC, T, bD)
	a = m.M
	if w == 0 {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		h = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + 1
	h = w
t:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bI = m.G12
	if bH == bI {
		goto K
	}
	q = 0
	ax = -2147483647
	x = h
	ay = b + 68
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	f = Fn3820(m, x, ay, ax)
	a = m.M
	if q == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if f == 0 {
		goto i
	}
	bJ = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[64])))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		aE = W
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[64])))
	aE = bL
M:
	c = aE
	e = 0
j:
	aF = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[62])))
	X = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[65])))
	bN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bM, X, bN)
	a = m.M
	if y == 0 {
		goto N
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		g = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aG + 1
	g = y
v:
	bR = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[66])))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aK == 0 {
		goto O
	}
	bT = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, g, aJ)
	a = m.M
	i = bT
P:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto Q
	}
	if 1073741823 < E {
		goto w
	}
	aL = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bW = m.G12
	if bV == bW {
		goto R
	}
	z = i
	r = 0
	aQ = -2147483644
	aR = b + 64 | 4
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	d = Fn3820(m, z, aR, aQ)
	a = m.M
	if r == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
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
	if d != 0 {
		goto T
	}
	j = 95
	k = c
	l = e
	n = f
a:
	a7 = m.G1
	Fn3790(m, a7+65385, j, a7+1905)
	a = m.M
	s = 0
	t = k
	u = l
	v = n
y:
	if v == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if t == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	if u == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		B = s
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		B = s
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		B = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	B = s
	goto e
z:
	aj = (2 - l2) & 3
	if aj == 0 {
		S = l2
		goto U
	}
	Q = l2
	R = b + 56 + l2<<2
	ak = aj
V:
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	if bw == 0 {
		A = Q
		goto b
	}
	al = Q + 1
	am = ak + -1
	if am != 0 {
		Q = al
		R = R + 4
		ak = am
		goto V
	}
	S = al
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = S
	p = b + 56 + S<<2
W:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if bx == 0 {
		A = o
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if by != 0 {
		goto X
	}
	A = o + 1
	goto b
E:
	bu = m.G1
	bv = Fn3872(m, l3, ae, b+64, b+56, l2, C, bu+65397)
	a = m.M
	if bv < 0 {
		goto c
	}
	goto z
r:
	if l2 != 2 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto f
s:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	bp = m.G1
	bq = Fn3872(m, l3, ae, b+64, b+56, l2, C, bp+65397)
	a = m.M
	if bq < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
F:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto s
X:
	bz = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bz == 0 {
		goto H
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bA == 0 {
		goto I
	}
	an = o + 4
	if an != 2 {
		o = an
		p = p + 16
		goto W
	}
	goto f
i:
	ac = 0
	j = 92
	k = ac
	l = ac
	n = ac
	goto a
J:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto ac
	}
	bE = m.G22
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ar, bF)
	a = m.M
	if bG == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	as = Fn3802(m, T)
	a = m.M
	if as == 0 {
		goto i
	}
	h = as
	goto t
K:
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ad:
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
ae:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	q = V
	ax = 2
	x = U
	ay = b + 64
	goto L
af:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 <= 1073741823 {
		goto ag
	}
	s = a4
	t = c
	u = d
	v = f
	goto y
N:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto B
	}
	bO = m.G22
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aH, bP)
	a = m.M
	if bQ != 0 {
		goto ah
	}
	j = 95
	k = c
	l = e
	n = f
	goto a
B:
	aI = Fn3802(m, X)
	a = m.M
	if aI != 0 {
		g = aI
		goto v
	}
	j = 95
	k = c
	l = e
	n = f
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
O:
	bU = m.Env.PyObject_GetAttr(m, g, aJ)
	a = m.M
	i = bU
	goto P
C:
	goto af
p:
	if ab != 0 {
		goto C
	}
	F = Fn3887(m, c, d)
	a = m.M
	if F != 0 {
		goto ai
	}
	j = 98
	k = c
	l = d
	n = f
	goto a
Q:
	aa = 95
	if 1073741823 < E {
		j = aa
		k = c
		l = e
		n = f
		goto a
	}
	a1 = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		j = aa
		k = c
		l = e
		n = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = aa
	k = c
	l = e
	n = f
	goto a
R:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM + 1
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	z = Y
	r = Z
	aQ = 5
	aR = b + 64
	goto S
T:
	if e == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[64])))
	if d == aY {
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = m.G26
	if aZ == bY {
		bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
		ab = bZ & 1
		goto p
	}
	b0 = m.G10
	if aZ == b0 {
		b6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
		ab = base.F64_eq(b6, float64(0))
		goto p
	}
	b1 = m.Env.PyObject_RichCompare(m, d, aY, int32(2))
	a = m.M
	a0 = Fn3874(m, b1)
	a = m.M
	if 0 <= a0 {
		ab = a0
		goto p
	}
	j = 96
	k = c
	l = d
	n = f
	goto a
ai:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		c = F
		e = d
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		c = F
		e = d
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = F
	e = d
	goto j
ag:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	s = a6
	t = c
	u = d
	v = f
	goto y
}
func Fn4067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, V, bj, u, W, H, X, I, Y, J, bk, bl, K, Z, L int32
	var aa, v, bm, bn, bo, N, bp, bq, ab, O, P, ac, br, ad, ae, Q int32
	var j, k, bs, bt, bu, bv, af, d, g, ag, bw, ah, bx, ai, by, bz int32
	var e, bA, bB, bC, bD, aj, ak, bE, w, bF, bG, bH, al, bI, bJ, bK int32
	var bL, am, an, ao, ap, bM, bN, f, aq, ar, as, bO, bP, bQ, bR, at int32
	var au, av, aw, bS, ax, x, bT, bU, bV, ay, h, bW, bX, l, y, az int32
	var aA, bY, bZ, n, aB, aC, aD, aE, aF, aG, aH, aI, aJ, o, b0, b1 int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, R, b2, b3, p, S, aU int32
	var aV, T, b4, b5, q, aW, aX, aY, aZ, a0, a1, z, A, c, B, a2 int32
	var a3, a4, U, a5, a6, r, a7, a8, i, C, a9, ba, D, bb, bc, s int32
	var E, b6, b7, b8, F, bd, be, G, bf, bg, bh, t int32
	var b9 int64
	_, _ = bo, b8
	bi = m.G0
	b = bi - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	b9 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto l
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto m
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27635
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, v+124861, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bh = m.G1
	Fn3936(m, bh+5395, 172, bh+2454)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 5423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27635
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, E+124861, b+32)
	a = m.M
	goto c
I:
	s = j + 2
	goto b
J:
	s = j + 3
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	bw = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[69])))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ai == ag {
		goto K
	}
	by = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, g, ah)
	a = m.M
	e = by
L:
	if e != 0 {
		goto M
	}
	c = 177
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if B == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	a4 = m.G1
	Fn3936(m, a4+5395, c, a4+2454)
	a = m.M
	U = 0
	if e == U {
		i = U
		goto j
	}
	r = U
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		i = r
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		i = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = r
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		t = i
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		t = i
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		t = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = i
	goto e
o:
	ab = (2 - l2) & 3
	if ab == 0 {
		Q = l2
		goto N
	}
	O = l2
	P = b + 80 + l2<<2
	ac = ab
O:
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if br == 0 {
		s = O
		goto b
	}
	ad = O + 1
	ae = ac + -1
	if ae != 0 {
		O = ad
		P = P + 4
		ac = ae
		goto O
	}
	Q = ad
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = Q
	k = b + 80 + Q<<2
P:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if bs == 0 {
		s = j
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bt != 0 {
		goto Q
	}
	s = j + 1
	goto b
F:
	N = 0
	bp = m.G1
	bq = Fn4020(m, l3, W, b+64, N, b+80, l2, u, bp+5423, N)
	a = m.M
	if bq < N {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto f
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = 0
	bk = m.G1
	bl = Fn4020(m, l3, W, b+64, J, b+80, l2, u, bk+5423, J)
	a = m.M
	if bl < J {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
G:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto m
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bu == 0 {
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bv == 0 {
		goto J
	}
	af = j + 4
	if af != 2 {
		j = af
		k = k + 16
		goto P
	}
	goto f
K:
	bz = m.Env.PyObject_GetAttr(m, g, ah)
	a = m.M
	e = bz
	goto L
p:
	a6 = m.G1
	Fn3936(m, a6+5395, a5, a6+2454)
	a = m.M
	r = 0
	goto n
q:
	a5 = 180
	goto p
M:
	bA = m.G18
	if e == bA {
		goto r
	}
	bB = m.G17
	if e == bB {
		goto r
	}
	bC = m.G5
	if e != bC {
		goto V
	}
r:
	bD = m.G18
	ak = base.B2i32(e == bD)
W:
	if ak != 0 {
		goto X
	}
	bE = m.G1
	w = m.Env.PyObject_Repr(m, g)
	a = m.M
	if w != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto q
V:
	aj = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aj {
		ak = aj
		goto W
	}
	c = 178
	goto a
g:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = A
	goto a
s:
	R = 180
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[70])))
	p = Fn4066(m, b+92, b3)
	a = m.M
	if p == 0 {
		c = R
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aU {
		goto t
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aV
	if aV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	b4 = m.G9
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	q = Fn3935(m, b5, b+68, -2147483647, T)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if q == 0 {
		c = R
		goto a
	}
	aY = 0
	Fn3969(m, q, aY, aY)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		c = R
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	a1 = 180
	if a0 != 0 {
		c = a1
		goto a
	}
	z = q
	A = a1
	goto g
X:
	bI = m.G18
	if d == bI {
		goto v
	}
	bJ = m.G17
	if d == bJ {
		goto v
	}
	bK = m.G5
	if d != bK {
		goto Z
	}
v:
	bL = m.G18
	an = base.B2i32(d == bL)
aa:
	if an == 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
ab:
	ap = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483646), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	as = 181
	if f == 0 {
		c = as
		goto a
	}
	bO = m.G18
	if f == bO {
		goto y
	}
	bP = m.G17
	if f == bP {
		goto y
	}
	bQ = m.G5
	if f != bQ {
		goto ac
	}
y:
	bR = m.G18
	au = base.B2i32(f == bR)
ad:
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
	if au != 0 {
		goto w
	}
	bS = m.G1
	ax = 182
	x = m.Env.PyObject_Repr(m, d)
	a = m.M
	if x == 0 {
		c = ax
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[73])))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bV = m.G27
	if bU == bV {
		h = x
		goto ae
	}
	ay = Fn4064(m, x, bT)
	a = m.M
	if ay == 0 {
		c = ax
		goto a
	}
	h = ay
ae:
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[74])))
	l = m.Env.PyUnicode_Concat(m, bX, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto af
	}
	if 1073741823 < y {
		goto A
	}
	az = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bY = m.G9
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	n = Fn3935(m, bZ, b+68, -2147483647, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto B
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	if n == aD {
		goto C
	}
	aE = 0
	Fn3969(m, n, aE, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if aF <= 1073741823 {
		goto ag
	}
	c = 182
	goto a
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[73])))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bH = m.G27
	if bG == bH {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
		goto s
	}
	al = Fn4064(m, w, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	if al == 0 {
		goto q
	}
	goto s
Z:
	am = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= am {
		an = am
		goto aa
	}
	c = 181
	goto a
C:
	a5 = 182
	goto p
af:
	if 1073741823 < y {
		goto C
	}
	aS = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	aT = 182
	if aS != 0 {
		c = aT
		goto a
	}
	z = h
	A = aT
	goto g
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		c = as
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	aR = 181
	if aQ == 0 {
		z = f
		A = aR
		goto g
	}
	c = aR
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
ai:
	aJ = 184
	o = Fn4047(m, e, d)
	a = m.M
	if o == 0 {
		c = aJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aK = m.Env.PyObject_VectorcallMethod(m, b1, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	if aK == 0 {
		c = aJ
		goto a
	}
	r = aK
	goto n
ac:
	at = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if at < 0 {
		goto ah
	}
	au = at
	goto ad
ag:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	aH = 182
	if aG == 0 {
		z = n
		A = aH
		goto g
	}
	c = aH
	goto a
}
func Fn4300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, b, h, by, J, K, ag, L, ah, N, ai, O, aj, P, ak, Q int32
	var al, R, am, bz, bA, an, bB, ao, bC, ap, i, aq, bD, ar, bE, as int32
	var j, at, bF, au, bG, av, k, aw, bH, ax, bI, ay, l, az, bJ, aA int32
	var bK, aB, n, bL, S, bM, T, bN, U, aC, V, aD, W, aE, X, aF int32
	var Y, aG, Z, aH, aa, aI, aJ, bO, aK, bP, aL, ab, aM, bQ, aN, bR int32
	var aO, ac, aP, bS, aQ, bT, aR, ad, aS, bU, aT, bV, aU, ae, aV, bW int32
	var aW, bX, aX, o, bY, aY, aZ, bZ, b0, b1, c, d, e, f, g, b2 int32
	var b3, b4, q, r, a0, a1, s, a2, a3, t, a4, a5, u, a6, a7, v int32
	var a8, a9, w, ba, bb, x, bc, bd, y, be, bf, af, z, b5, b6, b7 int32
	var A, bg, bh, B, bi, bj, C, bk, bl, D, bm, bn, E, bo, bp, F int32
	var bq, br, G, bs, bt, H, bu, bv, bw, p int32
	var I, b8, b9, ca, cb int64
	_, _, _ = bY, b1, b7
	bx = m.G0
	b = bx - 144
	m.G0 = b
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	h = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = by
	b8 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 67505
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	bY = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto H
	}
	aY = o + 6745
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 3 {
		goto J
	}
	aZ = 7
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, o+124861, b)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if B == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if C == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto f
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if D == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if E == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if F == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if G == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if H == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	bw = m.G1
	Fn4121(m, bw+67489, 652, bw+3506)
	a = m.M
	p = 0
c:
	m.G0 = b + 144
	return p
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 67505
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27635
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, z+124861, b+32)
	a = m.M
	goto d
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	q = Fn4301(m, b2, b3, b4, c, e, d, f, g)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if t == 0 {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if u == 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == 0 {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if y == 0 {
		p = q
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		p = q
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf != 0 {
		p = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = q
	goto c
t:
	switch l2 + -3 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto L
	default:
		goto G
	}
u:
	bz = m.G1
	bA = Fn4214(m, l3, l1+l2<<2, b+64, b+112, l2, J, bz+67505)
	a = m.M
	if bA < 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if an != 0 {
		i = an
		goto M
	}
	bB = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ao {
		goto N
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ao + 1
N:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	i = ap
M:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aq != 0 {
		j = aq
		goto O
	}
	bD = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ar {
		goto P
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ar + 1
P:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	j = as
O:
	at = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if at != 0 {
		k = at
		goto Q
	}
	bF = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < au {
		goto R
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = au + 1
R:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	k = av
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aw != 0 {
		l = aw
		goto S
	}
	bH = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ax {
		goto T
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = ax + 1
T:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	l = ay
S:
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if az != 0 {
		n = az
		goto U
	}
	bJ = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aA {
		goto V
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = aA + 1
V:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aB
	n = aB
U:
	if 2 < uint32(l2) {
		c = i
		d = k
		e = j
		f = l
		g = n
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bL != 0 {
		goto W
	}
	af = l2
	goto l
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	goto u
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	goto v
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	goto w
y:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	goto x
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	goto y
A:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	goto z
F:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	goto A
W:
	S = l2 + 1
	if S == 3 {
		c = i
		d = k
		e = j
		f = l
		g = n
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b+112+S<<2)))
	if bM == 0 {
		af = S
		goto l
	}
	T = l2 + 2
	if T == 3 {
		c = i
		d = k
		e = j
		f = l
		g = n
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b+112+T<<2)))
	if bN == 0 {
		af = T
		goto l
	}
	c = i
	d = k
	e = j
	f = l
	g = n
	goto a
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ != 0 {
		ab = aJ
		goto ah
	}
	bO = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aK {
		goto ai
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aK + 1
ai:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	ab = aL
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM != 0 {
		ac = aM
		goto aj
	}
	bQ = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aN {
		goto ak
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aN + 1
ak:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	ac = aO
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP != 0 {
		ad = aP
		goto al
	}
	bS = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aQ {
		goto am
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aQ + 1
am:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	ad = aR
al:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aS != 0 {
		ae = aS
		goto an
	}
	bU = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aT {
		goto ao
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aT + 1
ao:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	ae = aU
an:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aV != 0 {
		c = ab
		d = ad
		e = ac
		f = ae
		g = aV
		goto a
	}
	bW = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aW {
		goto ap
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aW + 1
ap:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	c = ab
	d = ad
	e = ac
	f = ae
	g = aX
	goto a
C:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	goto B
D:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aE + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	goto C
E:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aD + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	goto D
L:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto E
H:
	aY = o + 7219
	goto I
J:
	aZ = 3
	goto K
}
func Fn4311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, b, X, bq, u, Y, J, Z, K, aa, br, bs, L, ab, N, ac int32
	var v, bt, bu, bv, bw, bx, ad, O, P, ae, by, af, ag, Q, n, o int32
	var bz, bA, bB, bC, ah, bD, ai, e, c, bE, aj, bF, bG, f, ak, bH int32
	var bI, al, w, am, bJ, bK, bL, bM, an, ao, bN, bO, x, ap, aq, ar int32
	var as, at, bP, bQ, y, au, av, aw, ax, ay, az, aA, aB, aC, r, aD int32
	var aE, bR, aF, bS, g, aG, bT, bU, z, aH, aI, aJ, aK, aL, aM, aN int32
	var bV, A, h, bW, bX, bY, i, aO, bZ, b0, B, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, R, a5, S, a6, a7 int32
	var T, U, V, C, D, E, a8, a9, j, k, ba, bb, bc, bd, d, be int32
	var W, bf, p, q, bg, bh, l, F, bi, bj, s, G, b1, b2, b3, H int32
	var bk, bl, I, bm, bn, bo, t int32
	var b4 int64
	_, _ = bv, b3
	bp = m.G0
	b = bp - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	X = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	b4 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5058
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27635
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, v+124861, b)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bo = m.G1
	Fn4121(m, bo+5042, 896, bo+3506)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 5058
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27635
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, G+124861, b+32)
	a = m.M
	goto d
J:
	s = n + 2
	goto b
K:
	s = n + 3
	goto b
g:
	bD = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[83])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aj == 0 {
		goto L
	}
	bF = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	f = bF
M:
	ak = 897
	if f == 0 {
		d = ak
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[84])))
	al = Fn4239(m, f, bI)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if al < 0 {
		goto N
	}
	if 1073741823 < w {
		goto n
	}
	am = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if al == 0 {
		goto O
	}
	bJ = m.G18
	if e == bJ {
		goto o
	}
	bK = m.G17
	if e == bK {
		goto o
	}
	bL = m.G5
	if e != bL {
		goto P
	}
o:
	bM = m.G18
	aC = base.B2i32(e == bM)
Q:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC != 0 {
		goto R
	}
	if 1073741823 < r {
		aE = r
		goto S
	}
	aD = r + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	aE = aD
S:
	bR = m.G32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	aF = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	g = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[86])))
	if g == 0 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aG + 1
U:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[87])))
	z = m.Env.PyObject_VectorcallMethod(m, bU, b+64, int32(-2147483645), g)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if z != 0 {
		goto V
	}
	d = 899
a:
	be = m.G1
	Fn4121(m, be+5042, d, be+3506)
	a = m.M
	W = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bf == W {
		l = W
		goto j
	}
	p = W
	q = bf
k:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		l = p
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		l = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = p
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		t = l
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		t = l
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		t = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = l
	goto f
r:
	ad = (2 - l2) & 3
	if ad == 0 {
		Q = l2
		goto W
	}
	O = l2
	P = b + 56 + l2<<2
	ae = ad
X:
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if by == 0 {
		s = O
		goto b
	}
	af = O + 1
	ag = ae + -1
	if ag != 0 {
		O = af
		P = P + 4
		ae = ag
		goto X
	}
	Q = af
W:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = Q
	o = b + 56 + Q<<2
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if bz == 0 {
		s = n
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bA != 0 {
		goto Z
	}
	s = n + 1
	goto b
G:
	bw = m.G1
	bx = Fn4214(m, l3, Y, b+64, b+56, l2, u, bw+5058)
	a = m.M
	if bx < 0 {
		goto d
	}
	goto r
l:
	if l2 != 2 {
		goto I
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto g
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	br = m.G1
	bs = Fn4214(m, l3, Y, b+64, b+56, l2, u, br+5058)
	a = m.M
	if bs < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
H:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto m
Z:
	bB = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bB == 0 {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bC == 0 {
		goto K
	}
	ah = n + 4
	if ah != 2 {
		n = ah
		o = o + 16
		goto Y
	}
	goto g
L:
	bG = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	f = bG
	goto M
s:
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	d = bd
	goto a
h:
	if j == 0 {
		d = k
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		d = k
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		d = k
		goto a
	}
	bc = j
	bd = k
	goto s
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		j = C
		k = E
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a9
	if a9 != 0 {
		j = C
		k = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	j = C
	k = E
	goto h
u:
	if U == 0 {
		j = T
		k = V
		goto h
	}
	C = T
	D = U
	E = V
	goto t
v:
	if 1073741823 < R {
		goto w
	}
	a7 = R + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	T = 0
	U = a5
	V = a6
	goto u
T:
	R = aE
	a5 = 0
	S = c
	a6 = 899
	goto v
x:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	p = a4
	q = c
	goto k
N:
	if 1073741823 < w {
		d = ak
		goto a
	}
	aA = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	aB = 897
	if aA == 0 {
		bc = f
		bd = aB
		goto s
	}
	d = aB
	goto a
O:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	x = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto y
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if x != 0 {
		goto af
	}
	d = 903
	goto a
P:
	an = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= an {
		aC = an
		goto Q
	}
	d = 898
	goto a
af:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto z
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if y == 0 {
		d = 904
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto B
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az < 1073741824 {
		a3 = az
		goto x
	}
	p = ay
	q = c
	goto k
c:
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741824 <= a2 {
		p = a1
		q = c
		goto k
	}
	a3 = a2
	goto x
C:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto c
R:
	if 1073741823 < r {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	bV = m.G31
	A = Fn4130(m, bV, b+68, -2147483647)
	a = m.M
	if A != 0 {
		goto ai
	}
	C = aN
	D = c
	E = 901
	goto t
V:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM == 0 {
		a0 = z
		goto C
	}
	goto c
ai:
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == 0 {
		bW = *(*int32)(unsafe.Add(a, uint32(A)))
		R = bW
		a5 = c
		S = A
		a6 = 901
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	bX = m.G32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bY = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[86])))
	if i == 0 {
		aW = h
		aX = c
		goto aj
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aO + 1
ak:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[87])))
	B = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483645), i)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto F
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	if B != 0 {
		goto al
	}
	aV = 0
	aW = aV
	aX = aV
aj:
	T = aW
	U = aX
	V = 901
	goto u
al:
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto c
	}
	a0 = B
	goto C
}
func Fn4375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bh, b, bi, P, Q, af, bj, bk, l, B, bl, bm, bn, C, ag int32
	var c, R, bo, ah, bp, ai, bq, D, br, bs, bt, aj, ak, bu, n, al int32
	var am, bv, bw, bx, h, an, by, bz, E, F, ao, ap, aq, ar, S, as int32
	var u, at, bA, bB, q, au, av, T, aw, G, ax, ay, H, bC, U, o int32
	var bD, az, V, aA, W, aB, bE, r, s, t, bF, aC, bG, aD, bH, bI int32
	var i, aE, aF, d, aG, aH, X, aI, aJ, aK, aL, aM, aN, bJ, bK, aO int32
	var I, aP, bL, bM, bN, bO, bP, bQ, p, bR, bS, bT, Y, v, bU, j int32
	var bV, bW, Z, aa, aQ, aR, aS, aT, w, aU, ab, aV, bX, bY, x, aW int32
	var aX, ac, aY, aZ, f, J, a0, a1, bZ, b0, b1, K, a2, a3, a4, a5 int32
	var a6, g, e, L, a7, a8, N, a9, ba, bb, ad, y, z, bc, bd, k int32
	var O, be, bf, bg, A int32
	var b2 int64
	_, _, _ = bn, bt, bQ
	ae = 0
	bh = m.G0
	b = bh - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	bi = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	if l3 == ae {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D + 43567
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D + 125320
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+124861, b+16)
	a = m.M
b:
	bg = m.G1
	Fn4121(m, bg+43549, 1534, bg+3506)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
o:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	if n != 0 {
		goto B
	}
	g = 1535
	e = 0
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	if a8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	bb = m.G1
	Fn4121(m, bb+43549, g, bb+3506)
	a = m.M
	ad = 0
	if e == ad {
		k = ad
		goto f
	}
	y = ad
	z = e
p:
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		k = y
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		k = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = y
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		A = k
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		A = k
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bf
	if bf != 0 {
		A = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	A = k
	goto e
C:
	bu = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	n = bu
	goto o
D:
	if l == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	bo = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[91])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ai == R {
		goto C
	}
	bq = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	n = bq
	goto o
m:
	if l2 != 1 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ag + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	c = C
	goto i
n:
	bj = m.G1
	bk = Fn4214(m, l3, l1+l2<<2, b+88, b+72, l2, P, bj+43567)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bk < 0 {
		goto D
	}
	if l2 != 0 {
		c = l
		goto i
	}
	if l != 0 {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B + 43567
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B + 125320
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, B+124861, b+48)
	a = m.M
	goto b
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	goto n
B:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	bv = m.G5
	if n != bv {
		goto G
	}
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[92])))
	h = Fn4118(m, bx)
	a = m.M
	if h != 0 {
		goto H
	}
	an = m.G1
	Fn4121(m, an+43549, 1536, an+3506)
	a = m.M
	k = 0
	goto f
G:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(H)+92))
	U = bC
I:
	o = *(*int32)(unsafe.Add(a, uint32(U)))
	if o == 0 {
		goto J
	}
	bD = m.G5
	if o != bD {
		goto K
	}
J:
	az = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if az != 0 {
		U = az
		goto I
	}
	V = 0
	r = V
	s = V
	t = V
L:
	bF = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[91])))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if aD == 0 {
		goto M
	}
	bH = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	i = bH
N:
	if i == 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	if aF == 0 {
		goto O
	}
	d = m.T0[aF].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if d != 0 {
		goto P
	}
	Fn4376(m)
	a = m.M
r:
	Fn4106(m, i)
	a = m.M
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	bR = m.G25
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = Fn4120(m, H, bS)
	a = m.M
	if bT != 0 {
		goto Q
	}
	f = 1539
c:
	Fn4123(m, H, s, r, t)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		g = f
		e = p
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a0 {
		g = f
		e = p
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	if a1 != 0 {
		g = f
		e = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	g = f
	e = p
	goto a
H:
	by = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bz = m.G12
	if by == bz {
		goto R
	}
	S = 0
	as = b + 92
	u = h
	at = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	q = Fn4130(m, u, as, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	Fn4106(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	aw = 1536
	if q == T {
		g = aw
		e = T
		goto a
	}
	G = 0
	Fn4169(m, q, G, G, G)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	g = aw
	e = G
	goto a
R:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ao + 1
T:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	S = E
	as = b + 88
	u = F
	at = 2
	goto S
K:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA + 1
V:
	W = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aB {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aB + 1
W:
	bE = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	r = o
	s = W
	t = bE
	goto L
M:
	bI = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	i = bI
	goto N
d:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		y = a4
		z = d
		goto p
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	y = a6
	z = d
	goto p
X:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	K = m.Env.PyObject_VectorcallMethod(m, b1, b+88, int32(-2147483646), int32(0))
	a = m.M
	if K != 0 {
		goto Y
	}
	g = 1542
	e = d
	goto a
v:
	bZ = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= bZ {
		goto d
	}
	g = 1542
	e = d
	goto a
O:
	bM = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bM
	bN = m.G1
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, bN+36386, b)
	a = m.M
	goto r
P:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	if s == X {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if r == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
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
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G14
	if bJ != bK {
		goto X
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO <= I {
		goto v
	}
	if I <= aO>>1 {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I + 1
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bL+I<<2))) = d
	goto d
Q:
	Y = m.G1
	Fn4121(m, Y+43549, 1539, Y+3506)
	a = m.M
	Fn4122(m, H, b+76, b+84, b+80)
	a = m.M
	v = 1541
	bU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[92])))
	j = Fn4118(m, bU)
	a = m.M
	if j == 0 {
		f = v
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bW = m.G12
	if bV == bW {
		goto aa
	}
	w = j
	aU = b + 92
	ab = 0
	aV = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bY
	x = Fn4130(m, w, aU, aV)
	a = m.M
	Fn4106(m, ab)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if x == 0 {
		f = v
		goto c
	}
	ac = 0
	Fn4169(m, x, ac, ac, ac)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		f = v
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		f = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = v
	goto c
aa:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aQ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aQ + 1
ac:
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR + 1
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	w = Z
	aU = b + 88
	ab = aa
	aV = 2
	goto ab
Y:
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a2 {
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a3
	if a3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
}
func Fn4399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bM, b, bN, Q, R, ag, bO, bP, q, I, bQ, bR, bS, J, ah int32
	var d, bT, ai, bU, aj, bV, K, bW, bX, bY, ak, al, bZ, h, S, b0 int32
	var b1, am, b2, an, b3, b4, b5, b6, g, ao, ap, aq, ar, B, as, at int32
	var b7, au, b8, av, b9, ca, i, L, cb, cc, aw, cd, ax, ce, cf, cg int32
	var ch, e, T, ay, az, aA, aB, U, aC, aD, ci, aE, cj, aF, ck, cl int32
	var j, aG, cm, cn, aH, co, aI, cp, cq, cr, cs, c, aJ, aK, aL, ct int32
	var aM, cu, aN, cv, cw, f, n, aO, aP, aQ, o, aR, aS, cx, cy, aT int32
	var aU, r, k, aV, aW, aX, aY, cz, aZ, cA, cB, cC, a0, a1, a2, cD int32
	var a3, a4, a5, l, cE, a6, cF, cG, a7, cH, cI, cJ, a8, a9, p, ba int32
	var bb, bc, bd, be, bf, cK, cL, bg, N, bh, cM, bi, cN, cO, cP, V int32
	var O, bj, bk, bl, bm, bn, bo, bp, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, bq, br, bs, bt, bu, bv, bw, bx, by, bz, cQ, s, t, u, v int32
	var w, x, y, z, A, bA, C, D, E, F, G, bB, bC, bD, bE, bF int32
	var bG, bH, bI, P, bJ, bK, bL, H int32
	var cR int64
	_, _ = bS, bY
	af = 0
	bM = m.G0
	b = bM - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bN = m.G1
	cR = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cR
	if l3 == af {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 5818
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 125320
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, K+124861, b)
	a = m.M
a:
	bL = m.G1
	Fn4121(m, bL+5800, 1656, bL+3506)
	a = m.M
	H = 0
c:
	m.G0 = b + 64
	return H
l:
	if h != 0 {
		goto I
	}
	S = 0
	ap = S
	aq = S
	ar = S
J:
	B = 0
	s = B
	t = ap
	u = aq
	v = B
	w = B
	x = 1657
	y = ar
	z = B
	A = B
b:
	Fn4106(m, t)
	a = m.M
	Fn4106(m, s)
	a = m.M
	Fn4106(m, w)
	a = m.M
	Fn4106(m, z)
	a = m.M
	bA = m.G1
	Fn4121(m, bA+5800, x, bA+3506)
	a = m.M
	C = u
	D = v
	E = 0
	F = y
	G = A
K:
	if G == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	if bC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
e:
	if D == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bD {
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bE
	if bE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	if C == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	if F == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		H = E
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		H = E
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bK
	if bK != 0 {
		H = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	H = E
	goto c
L:
	bZ = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	h = bZ
	goto l
M:
	if q == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
i:
	bT = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[96])))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aj == 0 {
		goto L
	}
	bV = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	h = bV
	goto l
j:
	if l2 != 1 {
		goto H
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	d = J
	goto i
k:
	bO = m.G1
	bP = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, Q, bO+5818)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bP < 0 {
		goto M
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
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 5818
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 125320
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, I+124861, b+32)
	a = m.M
	goto a
G:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto k
P:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	b7 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[96])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if av == 0 {
		goto Q
	}
	b9 = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	i = b9
R:
	if i != 0 {
		goto S
	}
	L = 0
	ay = L
	az = L
	aA = L
	aB = L
T:
	U = 0
	s = ay
	t = az
	u = aA
	v = U
	w = U
	x = 1658
	y = aB
	z = U
	A = g
	goto b
I:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b1 = m.G14
	if b0 != b1 {
		goto U
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if am <= b2>>1 {
		goto V
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = an
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+an<<2)))
	g = b4
n:
	if g != 0 {
		goto P
	}
	ao = 0
	ap = h
	aq = ao
	ar = ao
	goto J
U:
	b6 = Fn4335(m, h)
	a = m.M
	g = b6
	goto n
V:
	b5 = Fn4334(m, h)
	a = m.M
	g = b5
	goto n
Q:
	ca = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	i = ca
	goto R
W:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	ci = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[96])))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aF == 0 {
		goto X
	}
	ck = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	j = ck
Y:
	aG = 1659
	if j != 0 {
		goto Z
	}
	aO = 0
	aP = aG
aa:
	aQ = 0
	W = aQ
	X = aO
	Y = aP
	Z = aQ
p:
	aa = 0
	ab = W
	ac = X
	ad = Y
	ae = Z
q:
	bq = aa
	br = ab
	bs = ac
	bt = 0
	bu = ad
	bv = ae
ab:
	s = bq
	t = br
	u = bs
	v = e
	w = bt
	x = bu
	y = bv
	z = 0
	A = g
	goto b
S:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cc = m.G14
	if cb != cc {
		goto ac
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aw <= cd>>1 {
		goto ad
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ax
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+ax<<2)))
	e = cf
r:
	if e != 0 {
		goto W
	}
	T = 0
	ay = i
	az = T
	aA = T
	aB = T
	goto T
ac:
	ch = Fn4335(m, i)
	a = m.M
	e = ch
	goto r
ad:
	cg = Fn4334(m, i)
	a = m.M
	e = cg
	goto r
X:
	cl = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	j = cl
	goto Y
s:
	cQ = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, cQ, bw)
	a = m.M
	s = f
	t = 0
	u = c
	v = e
	w = bx
	x = n
	y = 0
	z = k
	A = by
	goto b
t:
	s = f
	t = 0
	u = c
	v = e
	w = l
	x = n
	y = 0
	z = k
	A = g
	goto b
ae:
	o = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if o != 0 {
		goto af
	}
	aR = 0
	aa = f
	ab = aR
	ac = c
	ad = n
	ae = aR
	goto q
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cn = m.G14
	if cm != cn {
		goto ag
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	co = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aH <= co>>1 {
		goto ah
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aI
	cp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+aI<<2)))
	c = cq
u:
	if c != 0 {
		goto ai
	}
	aJ = 0
	W = j
	X = aJ
	Y = aG
	Z = aJ
	goto p
ag:
	cs = Fn4335(m, j)
	a = m.M
	c = cs
	goto u
ah:
	cr = Fn4334(m, j)
	a = m.M
	c = cr
	goto u
ai:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	ct = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[97])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aN == 0 {
		goto aj
	}
	cv = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, aM)
	a = m.M
	f = cv
ak:
	n = 1660
	if f != 0 {
		goto ae
	}
	aO = c
	aP = n
	goto aa
aj:
	cw = m.Env.PyObject_GetAttr(m, c, aM)
	a = m.M
	f = cw
	goto ak
af:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
al:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = c
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cy = m.G13
	if cx != cy {
		goto am
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		r = e
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aT + 1
	r = e
w:
	k = m.Env.PyNumber_Add(m, o, r)
	a = m.M
	if k != 0 {
		goto an
	}
	bq = f
	br = o
	bs = c
	bt = r
	bu = n
	bv = 0
	goto ab
am:
	aU = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if aU != 0 {
		r = aU
		goto w
	}
	aa = f
	ab = o
	ac = c
	ad = n
	ae = 0
	goto q
an:
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	cz = m.G1
	aZ = m.G5
	cA = m.G15
	if g == aZ {
		bw = cz + 62604
		bx = 0
		by = aZ
		bz = cA
		goto s
	}
	cB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cC = m.G16
	if cB != cC {
		goto ao
	}
	a0 = m.Env.PyDict_Copy(m, g)
	a = m.M
	if a0 != 0 {
		l = a0
		goto z
	}
	a1 = 0
	a4 = a1
	a5 = a1
ap:
	s = f
	t = a4
	u = c
	v = e
	w = 0
	x = n
	y = a5
	z = k
	A = g
	goto b
z:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cE)+64))
	if a6 == 0 {
		goto aq
	}
	cF = m.G1
	cG = m.Env.Py_EnterRecursiveCall(m, cF+12782)
	a = m.M
	if cG != 0 {
		goto t
	}
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, f, k, l)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a7 != 0 {
		p = a7
		goto A
	}
	cH = m.G1
	cI = m.G20
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ != 0 {
		goto t
	}
	bw = cH + 51519
	bx = l
	by = g
	bz = cI
	goto s
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	cD = m.G16
	a3 = Fn4130(m, cD, b+60, -2147483647)
	a = m.M
	if a3 != 0 {
		l = a3
		goto z
	}
	a4 = a2
	a5 = 0
	goto ap
A:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = m.G14
	if cK != cL {
		goto ar
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg <= N {
		goto E
	}
	if N <= bg>>1 {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bh + 1
as:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N + 1
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cM+N<<2))) = p
d:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		bo = bl
		goto at
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	bo = bn
at:
	C = c
	D = e
	E = bo
	F = p
	G = g
	goto K
aq:
	a8 = m.Env.PyObject_Call(m, f, k, l)
	a = m.M
	if a8 != 0 {
		p = a8
		goto A
	}
	a9 = 0
	s = f
	t = a9
	u = c
	v = e
	w = l
	x = n
	y = a9
	z = k
	A = g
	goto b
F:
	W = bp
	X = c
	Y = 1661
	Z = p
	goto p
ar:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	V = 0
	O = m.Env.PyObject_VectorcallMethod(m, cP, b+56, int32(-2147483646), V)
	a = m.M
	if O == V {
		bp = V
		goto F
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
E:
	bi = 0
	cN = m.Env.PyList_Append(m, d, p)
	a = m.M
	if bi <= cN {
		goto d
	}
	bp = bi
	goto F
}
func Fn4423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, V, W, ag, bu, bv, p, F, bw, bx, by, G, ah int32
	var g, ai, aj, bz, bA, f, ak, al, am, H, bB, bC, bD, an, ao, bE int32
	var ap, bF, aq, bG, bH, q, X, d, ar, as, at, au, av, aw, ax, z int32
	var Y, bI, bJ, ay, bK, bL, Z, bM, bN, az, bO, aA, bP, bQ, bR, bS int32
	var r, aB, aC, I, e, bT, aa, aD, aE, ab, x, J, aF, bU, bV, bW int32
	var bX, c, aG, aH, aI, bY, bZ, y, ac, aJ, aK, aL, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, aM, aN, b8, s, t, aO, aP, aQ, aR, b9, ca, cb int32
	var cc, l, aS, aT, aU, aV, aW, aX, aY, cd, ce, cf, cg, n, aZ, ch int32
	var a0, a1, a2, a3, ad, K, a4, ci, cj, ck, a5, a6, a7, a8, a9, ae int32
	var A, B, C, D, ba, bb, h, i, j, k, L, bc, bd, N, O, P int32
	var Q, be, bf, R, S, T, bg, u, v, w, bh, bi, bj, bk, bl, bm int32
	var o, U, bn, bo, bp, E int32
	var cl, cm, cn, bq, br int64
	var co float64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	bt = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	if l3 == af {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 19851
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 125320
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, H+124861, b)
	a = m.M
b:
	bp = m.G1
	Fn4121(m, bp+19833, 1836, bp+3506)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U == 0 {
		E = o
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		E = o
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bo
	if bo != 0 {
		E = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	E = o
	goto e
H:
	bE = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[96])))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aq == 0 {
		goto I
	}
	bG = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, g, ap)
	a = m.M
	q = bG
J:
	if q != 0 {
		goto K
	}
	X = 0
	h = X
	i = 1838
	j = X
	k = X
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	if bd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	if j == 0 {
		R = h
		S = i
		T = k
		goto g
	}
	N = h
	O = i
	P = j
	Q = k
L:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < be {
		R = N
		S = O
		T = Q
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bf
	if bf != 0 {
		R = N
		S = O
		T = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	R = N
	S = O
	T = Q
g:
	bg = m.G1
	Fn4121(m, bg+19833, S, bg+3506)
	a = m.M
	u = R
	v = 0
	w = T
h:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if w == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	if u == 0 {
		o = v
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		o = v
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		o = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = v
	goto c
M:
	if p == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
N:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	f = m.Env.PyObject_VectorcallMethod(m, bA, b+64, int32(-2147483647), aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if f != 0 {
		goto H
	}
	am = m.G1
	Fn4121(m, am+19833, 1837, am+3506)
	a = m.M
	o = 0
	goto c
n:
	if l2 != 1 {
		goto G
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	g = G
	goto j
o:
	bu = m.G1
	bv = Fn4214(m, l3, l1+l2<<2, b+64, b+60, l2, V, bu+19851)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bv < 0 {
		goto M
	}
	if l2 != 0 {
		g = p
		goto j
	}
	if p != 0 {
		g = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 19851
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 125320
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, F+124861, b+32)
	a = m.M
	goto b
F:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto o
I:
	bH = m.Env.PyObject_GetAttr(m, g, ap)
	a = m.M
	q = bH
	goto J
K:
	d = Fn4131(m, q, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d != 0 {
		goto Q
	}
	ar = 0
	A = q
	B = ar
	C = 1838
	D = ar
r:
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		h = B
		i = C
		j = D
		k = d
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		h = B
		i = C
		j = D
		k = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	h = B
	i = C
	j = D
	k = d
	goto a
Q:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	av = m.Env.PyObject_Size(m, f)
	a = m.M
	if av == -1 {
		aw = m.G1
		Fn4121(m, aw+19833, 1839, aw+3506)
		a = m.M
		ax = 0
		u = ax
		v = ax
		w = d
		goto h
	}
	z = m.Env.PyLong_FromSsize_t(m, av)
	a = m.M
	if z == 0 {
		ae = au
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	Y = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bJ
	ay = b + 64 | 4
	bK = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[101])))
	bL = m.G46
	Z = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if bK != Z {
		goto R
	}
	az = 24
S:
	bO = m.G46
	aA = *(*int32)(unsafe.Add(a, uint32(bO+az)))
	if aA == 0 {
		goto t
	}
	bP = m.G46
	bQ = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, bP, ay, -2147483645, 0)
	a = m.M
	r = bQ
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	I = 0
	if r == I {
		ae = I
		goto k
	}
	e = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if e == 0 {
		ae = I
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if aa != 0 {
		goto U
	}
	h = I
	i = 1839
	j = e
	k = d
	goto a
k:
	h = ae
	i = 1839
	j = 0
	k = d
	goto a
t:
	bR = m.G46
	bS = m.Env.PyObject_VectorcallDict(m, bR, ay, int32(-2147483645), int32(0))
	a = m.M
	r = bS
	goto T
R:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+85)))
	if bM&8 == 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	az = bN
	goto S
U:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	if ab != 0 {
		goto V
	}
	K = 0
W:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto w
	}
	ci = m.G25
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = Fn4159(m, a4, cj)
	a = m.M
	if ck != 0 {
		goto X
	}
	h = K
	i = 1839
	j = e
	k = d
	goto a
V:
	x = 0
	J = ab
Y:
	aF = m.G5
	if J == aF {
		c = aF
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bV = m.G26
	if bU == bV {
		c = J
		goto l
	}
	bW = Fn4306(m, b+92)
	a = m.M
	if 0 <= bW {
		goto Z
	}
	h = x
	i = 1839
	j = e
	k = d
	goto a
aa:
	K = c
	goto W
l:
	if x == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G26
	bZ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[102])))
	if aI != bY {
		goto ab
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac&1 == 0 {
		goto ac
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	t = y
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+56))
	if aQ == 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if aR == 0 {
		goto x
	}
	b9 = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, f, t)
	a = m.M
	l = b9
y:
	if l != 0 {
		goto af
	}
	h = c
	i = 1840
	j = e
	k = d
	goto a
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = bX
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	if s != 0 {
		t = s
		goto ae
	}
	N = c
	O = 1840
	P = e
	Q = d
	goto L
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aK != 0 {
		goto ah
	}
	aN = aM
ai:
	b8 = m.Env.PyLong_FromLong(m, aN+1)
	a = m.M
	s = b8
	goto d
ab:
	b5 = m.G10
	if aI != b5 {
		goto aj
	}
	co = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b6 = m.Env.PyFloat_FromDouble(m, base.F64_add(co, float64(1)))
	a = m.M
	s = b6
	goto d
ac:
	aK = ac & 2
	aL = int32(uint32(ac) >> 3)
	if aL == 1 {
		goto ag
	}
	if aL != 2 {
		goto ak
	}
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bq = cm<<30 | cn
	if aK != 0 {
		goto al
	}
	br = bq
am:
	b0 = m.Env.PyLong_FromLongLong(m, br+1)
	a = m.M
	s = b0
	goto d
ak:
	b1 = m.G26
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+48))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	s = b4
	goto d
al:
	br = 0 - bq
	goto am
aj:
	b7 = m.Env.PyNumber_Add(m, c, y)
	a = m.M
	s = b7
	goto d
ah:
	aN = 0 - aM
	goto ai
x:
	if aP == 0 {
		goto an
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if ca != 0 {
		cb = Fn4259(m, f, t)
		a = m.M
		l = cb
		goto y
	}
an:
	cc = Fn4260(m, f, t)
	a = m.M
	l = cc
	goto y
af:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+52))
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+56))
	if aX == aU {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if aY == 0 {
		goto A
	}
	cd = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	n = cd
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	aZ = 1840
	if n == 0 {
		A = l
		B = c
		C = aZ
		D = e
		goto r
	}
	ch = m.Env.PyObject_SetItem(m, d, n, l)
	a = m.M
	if ch < 0 {
		A = l
		B = c
		C = aZ
		D = e
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	ad = m.T0[aa].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	if ad != 0 {
		x = c
		J = ad
		goto Y
	}
	goto aa
A:
	if aW == 0 {
		goto ao
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if ce != 0 {
		cf = Fn4259(m, f, c)
		a = m.M
		n = cf
		goto B
	}
ao:
	cg = Fn4260(m, f, c)
	a = m.M
	n = cg
	goto B
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		u = K
		v = a7
		w = d
		goto h
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	u = K
	v = a9
	w = d
	goto h
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
}
func Fn8511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, a5, b, a6, d, c, a7, a8, ab, h, i, ac, ad, j, k, ae int32
	var a9, af, ag, ah, ba, bb, l, ai, n, aj, bc, ak, al, bd, be, bf int32
	var o, am, bg, p, an, bh, q, ao, bi, r, ap, bj, s, aq, bk, t int32
	var ar, bl, u, as, bm, v, at, bn, w, au, bo, x, av, bp, y, aw int32
	var bq, z, ax, br, A, ay, bs, B, az, bt, C, aA, bu, D, aB, bv int32
	var E, aC, bw, F, aD, bx, G, aE, by, H, aF, bz, I, aG, bA, J int32
	var aH, bB, K, aI, bC, L, aJ, bD, N, aK, bE, O, aL, bF, P, aM int32
	var bG, Q, aN, bH, R, aO, bI, S, aP, bJ, T, aQ, bK, U, aR, bL int32
	var V, aS, bM, bN, aT, aU, bO, bP, bQ, bR, bS, W, bT, bU, bV, bW int32
	var aV, e, bX, bY, bZ, X, Y, f, aW, aX, aY, aZ, b0, a0, b1, Z int32
	var g, a1, a2, b2, a3, a4 int32
	_, _, _ = bS, bW, bZ
	aa = 0
	a5 = m.G0
	b = a5 - 352
	m.G0 = b
	base.MemoryFill(m, b+208, aa, int32(140))
	a6 = m.G1
	base.MemoryCopy(m, b+64, a6+893312, int32(144))
	if l3 == aa {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+87)))
	if a8&4 == 0 {
		goto h
	}
	ab = l1 + l2<<2
	h = 0
i:
	i = h << 2
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16+i)))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto j
	}
	j = b + 208
	k = b + 64 | 4
	ae = ad
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if a9 == ac {
		goto l
	}
	af = 4
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if ag != 0 {
		j = j + af
		k = k + af
		ae = ag
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	ah = b + 64
	ba = m.G1
	bb = Fn8453(m, ac, ah, ah, b+348, ba+70634)
	a = m.M
	switch bb + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto m
	}
f:
	ak = h + 1
	if ak != d {
		h = ak
		goto i
	}
n:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bf != 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = o
o:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bg != 0 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = p
q:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bh != 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = q
s:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bi != 0 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = r
u:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bj != 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = s
w:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bk != 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = t
y:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bl != 0 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = u
A:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bm != 0 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+36))
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = at + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = v
C:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bn != 0 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = au + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = w
E:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bo != 0 {
		goto G
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+44))
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = av + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = x
G:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bp != 0 {
		goto I
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aw + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = y
I:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bq != 0 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ax + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = z
K:
	br = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if br != 0 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ay {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ay + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = A
M:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bs != 0 {
		goto O
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < az {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = az + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = B
O:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bt != 0 {
		goto Q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aA + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = C
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bu != 0 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = D
S:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bv != 0 {
		goto U
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aC {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aC + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = E
U:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bw != 0 {
		goto W
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aD + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = F
W:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bx != 0 {
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aE + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = G
Y:
	by = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if by != 0 {
		goto aa
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aF + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = H
aa:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bz != 0 {
		goto ac
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = I
ac:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bA != 0 {
		goto ae
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aH + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = J
ae:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bB != 0 {
		goto ag
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aI + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = K
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if bC != 0 {
		goto ai
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = L
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if bD != 0 {
		goto ak
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aK {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aK + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = N
ak:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if bE != 0 {
		goto am
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aL + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = O
am:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if bF != 0 {
		goto ao
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aM {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aM + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = P
ao:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if bG != 0 {
		goto aq
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Q
aq:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if bH != 0 {
		goto as
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aO {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aO + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = R
as:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if bI != 0 {
		goto au
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aP {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aP + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = S
au:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if bJ != 0 {
		goto aw
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aQ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = T
aw:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if bK != 0 {
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+132))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aR + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = U
ay:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if bL != 0 {
		goto aA
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+136))
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = V
aA:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bM != 0 {
		goto aC
	}
	aT = b + 64
aD:
	aU = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aT)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 70634
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, aU+109862, b+48)
	a = m.M
	X = 0
g:
	Y = X
aE:
	f = *(*int32)(unsafe.Add(a, uint32(b+208+Y)))
	if f == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	aY = Y + 4
	if aY != 140 {
		Y = aY
		goto aE
	}
	aZ = m.G1
	Fn8325(m, aZ+70593, 1205, aZ+2515)
	a = m.M
	a4 = 0
aF:
	m.G0 = b + 352
	return a4
aG:
	b0 = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741824 <= a0 {
		goto aH
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = a0 + 1
aH:
	Z = 0
aI:
	g = *(*int32)(unsafe.Add(a, uint32(b+208+Z)))
	if g == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	b2 = m.G5
	a3 = Z + 4
	if a3 != 140 {
		Z = a3
		goto aI
	}
	a4 = b2
	goto aF
e:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 70634
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + 27635
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, e+124861, b+16)
	a = m.M
	X = aV
	goto g
a:
	X = 0
	goto g
d:
	if l2 != 0 {
		goto e
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 70634
	bT = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bT
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, W+109862, b)
	a = m.M
	goto a
h:
	al = 0
	bd = m.G1
	be = Fn8455(m, l3, b+64, b+208, al, d, bd+70634, 1)
	a = m.M
	if be < al {
		goto a
	}
	goto n
m:
	n = *(*int32)(unsafe.Add(a, uint32(ab+i)))
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
aJ:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b+208+bc<<2))) = n
	goto f
l:
	l = *(*int32)(unsafe.Add(a, uint32(ab+i)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	goto f
aC:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bN != 0 {
		goto aG
	}
	aT = b + 64 | 4
	goto aD
}
func Fn8512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, a6, b, a7, d, c, a8, a9, ac, h, i, ad, ae, j, k, af int32
	var ba, ag, ah, ai, bb, bc, l, aj, n, ak, bd, al, am, be, bf, bg int32
	var o, an, bh, p, ao, bi, q, ap, bj, r, aq, bk, s, ar, bl, t int32
	var as, bm, u, at, bn, v, au, bo, w, av, bp, x, aw, bq, y, ax int32
	var br, z, ay, bs, A, az, bt, B, aA, bu, C, aB, bv, D, aC, bw int32
	var E, aD, bx, F, aE, by, G, aF, bz, H, aG, bA, I, aH, bB, J int32
	var aI, bC, K, aJ, bD, L, aK, bE, N, aL, bF, O, aM, bG, P, aN int32
	var bH, Q, aO, bI, R, aP, bJ, S, aQ, bK, T, aR, bL, U, aS, bM int32
	var V, aT, bN, W, aU, bO, aV, bP, bQ, bR, bS, bT, X, bU, bV, bW int32
	var bX, aW, e, bY, bZ, b0, Y, Z, f, aX, aY, aZ, a0, b1, a1, b2 int32
	var aa, g, a2, a3, b3, a4, a5 int32
	_, _, _ = bT, bX, b0
	ab = 0
	a6 = m.G0
	b = a6 - 352
	m.G0 = b
	base.MemoryFill(m, b+208, ab, int32(140))
	a7 = m.G1
	base.MemoryCopy(m, b+64, a7+893456, int32(144))
	if l3 == ab {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&4 == 0 {
		goto h
	}
	ac = l1 + l2<<2
	h = 0
i:
	i = h << 2
	ad = *(*int32)(unsafe.Add(a, uint32(l3+16+i)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ae == 0 {
		goto j
	}
	j = b + 208
	k = b + 64 | 4
	af = ae
k:
	ba = *(*int32)(unsafe.Add(a, uint32(af)))
	if ba == ad {
		goto l
	}
	ag = 4
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if ah != 0 {
		j = j + ag
		k = k + ag
		af = ah
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	ai = b + 64
	bb = m.G1
	bc = Fn8453(m, ad, ai, ai, b+348, bb+70634)
	a = m.M
	switch bc + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto m
	}
f:
	al = h + 1
	if al != d {
		h = al
		goto i
	}
n:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bg != 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
o:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bh != 0 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = p
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bi != 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = q
s:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bj != 0 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = r
u:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bk != 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = s
w:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bl != 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = t
y:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bm != 0 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = u
A:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bn != 0 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+36))
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = v
C:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bo != 0 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = w
E:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bp != 0 {
		goto G
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = x
G:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bq != 0 {
		goto I
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
I:
	br = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if br != 0 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = z
K:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bs != 0 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = az + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = A
M:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bt != 0 {
		goto O
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aA + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = B
O:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bu != 0 {
		goto Q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = C
Q:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bv != 0 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = D
S:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bw != 0 {
		goto U
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = E
U:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bx != 0 {
		goto W
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aE + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = F
W:
	by = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if by != 0 {
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aF {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aF + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = G
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bz != 0 {
		goto aa
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aG + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = H
aa:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bA != 0 {
		goto ac
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aH + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = I
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bB != 0 {
		goto ae
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aI {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aI + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = J
ae:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bC != 0 {
		goto ag
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = K
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bD != 0 {
		goto ai
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aK {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aK + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = L
ai:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if bE != 0 {
		goto ak
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = N
ak:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if bF != 0 {
		goto am
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aM + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = O
am:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if bG != 0 {
		goto ao
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aN + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = P
ao:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if bH != 0 {
		goto aq
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aO {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Q
aq:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if bI != 0 {
		goto as
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aP + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = R
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if bJ != 0 {
		goto au
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = S
au:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if bK != 0 {
		goto aw
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aR + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = T
aw:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if bL != 0 {
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+132))
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aS {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aS + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = U
ay:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if bM != 0 {
		goto aA
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+136))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aT {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aT + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = V
aA:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if bN != 0 {
		goto aC
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+140))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aU + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = W
aC:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bO != 0 {
		goto aE
	}
	aV = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV + 70634
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aV+109862, b+48)
	a = m.M
	Y = 0
g:
	Z = Y
aF:
	f = *(*int32)(unsafe.Add(a, uint32(b+208+Z)))
	if f == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	aZ = Z + 4
	if aZ != 140 {
		Z = aZ
		goto aF
	}
	a0 = m.G1
	Fn8325(m, a0+70593, 1245, a0+2515)
	a = m.M
	a5 = 0
aG:
	m.G0 = b + 352
	return a5
aE:
	b1 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < a1 {
		goto aH
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = a1 + 1
aH:
	aa = 0
aI:
	g = *(*int32)(unsafe.Add(a, uint32(b+208+aa)))
	if g == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	b3 = m.G5
	a4 = aa + 4
	if a4 != 140 {
		aa = a4
		goto aI
	}
	a5 = b3
	goto aG
e:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 70634
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + 27635
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, e+124861, b+16)
	a = m.M
	Y = aW
	goto g
a:
	Y = 0
	goto g
d:
	if l2 != 0 {
		goto e
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 70634
	bU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, X+109862, b)
	a = m.M
	goto a
h:
	am = 0
	be = m.G1
	bf = Fn8455(m, l3, b+64, b+208, am, d, be+70634, 1)
	a = m.M
	if bf < am {
		goto a
	}
	goto n
m:
	n = *(*int32)(unsafe.Add(a, uint32(ac+i)))
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b+208+bd<<2))) = n
	goto f
l:
	l = *(*int32)(unsafe.Add(a, uint32(ac+i)))
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aj + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	goto f
}
func Fn8532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a7, b, T, U, D, E, V, F, a8, a9, g, t, W, G, X int32
	var ba, Y, bb, Z, H, bc, bd, aa, be, bf, I, ab, J, ac, K, ad int32
	var u, bg, ae, bh, bi, bj, af, bk, bl, bm, h, bn, ag, ah, bo, bp int32
	var bq, ai, aj, v, ak, al, w, am, an, ao, j, k, ap, br, L, bs int32
	var l, aq, ar, as, bt, bu, bv, N, bw, O, i, at, x, bx, P, by int32
	var bz, au, bA, bB, n, av, aw, ax, ay, az, bC, Q, bD, o, aA, aB int32
	var bE, bF, bG, aC, d, bH, bI, y, e, aD, aE, aF, aG, bJ, aH, R int32
	var bK, aI, p, q, f, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, z, aV, aW, aX, aY, aZ, c, a0, r, A, a1, a2, B, a3, a4 int32
	var C, a5, a6, s int32
	var bL, bM int64
	_ = bq
	S = 0
	a7 = m.G0
	b = a7 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	T = m.G1
	bL = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == S {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D <= -1 {
		goto b
	}
	if D == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 27838
	bn = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	if -1 < l2 {
		goto A
	}
	ag = h + 7219
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if -1 < l2 {
		goto C
	}
	ah = h + 27635
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, h+124861, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	ao = m.G1
	Fn8325(m, ao+27791, 1687, ao+2515)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
f:
	ap = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[106])))
	L = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[107])))
	bs = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, br, L, bs)
	a = m.M
	if l == 0 {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		x = l
		goto g
	}
	ar = aq + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	O = ar
	i = l
F:
	if 1073741823 < O {
		x = i
		goto g
	}
	at = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		x = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	x = i
g:
	bx = m.G5
	if k == bx {
		goto n
	}
	if j == x {
		goto n
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bz
	au = 1717
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	n = Fn8310(m, bB, b+36, -2147483647, P)
	a = m.M
	if n == P {
		c = au
		goto a
	}
	av = 0
	Fn8359(m, n, av, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		c = au
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	ay = 1717
	if ax == 0 {
		aY = ay
		aZ = n
		goto o
	}
	c = ay
a:
	a0 = m.G1
	Fn8325(m, a0+27791, c, a0+2515)
	a = m.M
	r = 0
G:
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		s = r
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		s = r
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = r
	goto c
H:
	if g == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
l:
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	default:
		goto z
	}
m:
	F = 0
	a8 = m.G1
	a9 = Fn8451(m, l3, l1+l2<<2, b+32, F, b+48, l2, D, a8+27838, F)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a9 < F {
		goto H
	}
	if g != 0 {
		G = g
		goto K
	}
	t = *(*int32)(unsafe.Add(a, uint32(U)+8))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	G = t
K:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X != 0 {
		H = X
		goto M
	}
	ba = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Y {
		goto N
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = Y + 1
N:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	H = Z
M:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bc != 0 {
		j = G
		k = H
		goto f
	}
	bd = m.G17
	aa = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < aa {
		goto O
	}
	be = m.G17
	*(*int32)(unsafe.Add(a, uint32(be))) = aa + 1
O:
	bf = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	j = G
	k = H
	goto f
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	bg = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ae {
		goto Q
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ae + 1
Q:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	bj = m.G17
	af = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < af {
		goto R
	}
	bk = m.G17
	*(*int32)(unsafe.Add(a, uint32(bk))) = af + 1
R:
	bl = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = m.G5
	j = u
	k = bm
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
	u = K
	goto j
I:
	J = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		u = J
		goto j
	}
	K = J
	ad = ac
	goto p
J:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if ab < 1073741824 {
		K = I
		ad = ab
		goto p
	}
	u = I
	goto j
A:
	ag = h + 6745
	goto B
C:
	ah = h + 125320
	goto D
E:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto q
	}
	bt = m.G22
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, as, bu)
	a = m.M
	if bv != 0 {
		goto S
	}
	c = 1716
	goto a
q:
	N = Fn8328(m, L)
	a = m.M
	if N != 0 {
		goto T
	}
	c = 1716
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
T:
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bw
	i = N
	goto F
o:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	c = aY
	goto a
n:
	az = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[106])))
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[108])))
	bD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bC, Q, bD)
	a = m.M
	if o == 0 {
		goto U
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		d = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA + 1
	d = o
r:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = m.G12
	if bH != bI {
		goto V
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
W:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aE + 1
X:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	bJ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[109])))
	if aH == 0 {
		goto Y
	}
	p = y
	q = e
	f = aH
	aJ = b + 32
	aK = 2
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
aa:
	aM = m.Env.PyObject_Vectorcall(m, p, aJ, aK, f)
	a = m.M
	if q == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if aM != 0 {
		r = aM
		goto G
	}
	c = 1719
	goto a
U:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto v
	}
	bE = m.G22
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, aB, bF)
	a = m.M
	if bG != 0 {
		goto ab
	}
	c = 1719
	goto a
v:
	aC = Fn8328(m, Q)
	a = m.M
	if aC != 0 {
		d = aC
		goto r
	}
	c = 1719
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
w:
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if aV <= 1073741823 {
		goto ac
	}
	c = 1719
	goto a
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	z = y
	goto w
V:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	bK = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[109])))
	if aI == R {
		z = d
		goto w
	}
	p = d
	q = R
	f = aI
	aJ = b + 36
	aK = -2147483647
	goto Z
ac:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	aX = 1719
	if aW != 0 {
		c = aX
		goto a
	}
	aY = aX
	aZ = z
	goto o
}
func Fn8983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, ag, br, A, ah, P, ai, Q, aj, bs, bt, R, ak, S, al int32
	var B, bu, bv, bw, bx, by, am, T, U, an, bz, ao, ap, V, n, o int32
	var bA, bB, bC, bD, aq, bE, d, c, ar, C, as, bF, bG, bH, bI, at int32
	var bJ, au, bK, bL, f, bM, av, bN, aw, bO, bP, e, ax, ay, bQ, q int32
	var bR, bS, W, bT, bU, bV, g, bW, bX, bY, bZ, b0, X, az, aA, aB int32
	var b1, r, aC, aD, aE, Y, aF, aG, Z, aH, aI, aJ, aK, b2, j, aL int32
	var b3, b4, b5, aM, aN, aO, b6, aP, b7, aQ, b8, b9, h, aR, aS, ca int32
	var aT, cb, aU, cc, cd, p, aV, aW, ce, cf, D, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, aa, ab, E, F, G, a6, a7, ac, a8, s, t, u int32
	var v, w, a9, ba, x, k, l, H, bb, bc, bd, be, bf, ad, cg, ae int32
	var I, af, bg, i, J, bh, bi, K, bj, bk, y, L, ch, ci, cj, N int32
	var bl, bm, O, bn, bo, bp, z int32
	var ck int64
	_, _ = bw, cj
	bq = m.G0
	b = bq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ag = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	ck = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	if l3 == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto p
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto q
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 77839
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27635
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, B+124861, b)
	a = m.M
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bp = m.G1
	Fn8765(m, bp+77799, 836, bp+3787)
	a = m.M
	z = 0
e:
	m.G0 = b + 80
	return z
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	if bm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 77839
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27635
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, L+124861, b+32)
	a = m.M
	goto c
K:
	y = n + 2
	goto a
L:
	y = n + 3
	goto a
f:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto M
	}
	ar = m.G1
	Fn8765(m, ar+77799, 845, ar+3787)
	a = m.M
	i = 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		z = i
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bj {
		z = i
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bk
	if bk != 0 {
		z = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = i
	goto e
r:
	am = (2 - l2) & 3
	if am == 0 {
		V = l2
		goto N
	}
	T = l2
	U = b + 56 + l2<<2
	an = am
O:
	bz = *(*int32)(unsafe.Add(a, uint32(U)))
	if bz == 0 {
		y = T
		goto a
	}
	ao = T + 1
	ap = an + -1
	if ap != 0 {
		T = ao
		U = U + 4
		an = ap
		goto O
	}
	V = ao
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = V
	o = b + 56 + V<<2
P:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if bA == 0 {
		y = n
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bB != 0 {
		goto Q
	}
	y = n + 1
	goto a
H:
	bx = m.G1
	by = Fn8903(m, l3, ah, b+64, b+56, l2, A, bx+77839)
	a = m.M
	if by < 0 {
		goto c
	}
	goto r
p:
	if l2 != 2 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto f
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	bs = m.G1
	bt = Fn8903(m, l3, ah, b+64, b+56, l2, A, bs+77839)
	a = m.M
	if bt < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto q
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bC == 0 {
		goto K
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bD == 0 {
		goto L
	}
	aq = n + 4
	if aq != 2 {
		n = aq
		o = o + 16
		goto P
	}
	goto f
M:
	C = 0
	as = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[113])))
	bG = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[114])))
	bH = m.Env.PyDict_SetItem(m, c, bF, bG)
	a = m.M
	if bH < C {
		goto s
	}
	bI = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[115])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if au == 0 {
		goto V
	}
	bK = m.T0[au].(func(*base.Module, int32, int32) int32)(m, d, at)
	a = m.M
	f = bK
W:
	if f == 0 {
		goto s
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[116])))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto X
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	e = bO
Y:
	if e == 0 {
		aa = C
		ab = f
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bQ = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[117])))
	bR = m.G5
	if q != bR {
		goto Z
	}
	bS = m.G5
	if e != bS {
		goto g
	}
	r = 1
h:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if r == 0 {
		goto aa
	}
	aE = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[118])))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= aF {
		j = Y
		goto v
	}
	aI = Y
	aJ = aF
	aK = aE + 1036264
ab:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	j = b2
v:
	aL = 0
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[119])))
	b5 = m.Env.PyDict_SetItem(m, c, b4, j)
	a = m.M
	if b5 < aL {
		aa = j
		ab = aL
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
ac:
	b6 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[120])))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aQ == 0 {
		goto ad
	}
	b8 = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, d, aP)
	a = m.M
	h = b8
ae:
	aR = 846
	aS = 0
	if h != 0 {
		goto af
	}
	s = c
	t = d
	u = 0
	v = aS
	w = aR
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		x = s
		k = u
		l = v
		H = w
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		x = s
		k = u
		l = v
		H = w
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	x = s
	k = u
	l = v
	H = w
l:
	if l == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bf = m.G1
	Fn8765(m, bf+77799, H, bf+3787)
	a = m.M
	if x != 0 {
		ad = x
		goto y
	}
	i = 0
	goto b
z:
	if 1073741823 < af {
		i = I
		goto b
	}
	bg = af + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg
	if bg != 0 {
		i = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	i = I
	goto b
y:
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = ad
	I = 0
	af = cg
	goto z
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	ac = 0
	a8 = 845
	if E == ac {
		x = ac
		k = F
		l = G
		H = a8
		goto l
	}
	s = ac
	t = E
	u = F
	v = G
	w = a8
	goto x
k:
	E = aa
	F = 0
	G = ab
	goto o
s:
	aa = C
	ab = 0
	goto k
V:
	bL = m.Env.PyObject_GetAttr(m, d, at)
	a = m.M
	f = bL
	goto W
X:
	bP = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	e = bP
	goto Y
ag:
	b1 = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(b1 != 0)
	goto h
g:
	g = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if g != 0 {
		goto ah
	}
	E = C
	F = e
	G = 0
	goto o
Z:
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bT = m.G10
	if W == bT {
		goto g
	}
	bU = m.G26
	if W != bU {
		goto ai
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
ai:
	bV = m.G27
	if W != bV {
		goto g
	}
	if e != q {
		goto ag
	}
	r = 1
	goto h
ah:
	bW = m.G18
	if g == bW {
		goto B
	}
	bX = m.G17
	if g == bX {
		goto B
	}
	bY = m.G5
	if g != bY {
		goto aj
	}
B:
	bZ = m.G18
	X = base.B2i32(g == bZ)
ak:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto C
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aB = 0
	if aB <= X {
		r = X
		goto h
	}
	E = aB
	F = e
	G = 0
	goto o
aj:
	b0 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	X = b0
	goto ak
aa:
	aG = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[121])))
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aH {
		j = Z
		goto v
	}
	aI = Z
	aJ = aH
	aK = aG + 1036268
	goto ab
ad:
	b9 = m.Env.PyObject_GetAttr(m, d, aP)
	a = m.M
	h = b9
	goto ae
af:
	ca = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[122])))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aU == 0 {
		goto al
	}
	cc = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, h, aT)
	a = m.M
	p = cc
am:
	if p != 0 {
		goto an
	}
	s = c
	t = d
	u = h
	v = aS
	w = aR
	goto x
al:
	cd = m.Env.PyObject_GetAttr(m, h, aT)
	a = m.M
	p = cd
	goto am
an:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	D = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483644), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if D == 0 {
		a1 = m.G1
		Fn8765(m, a1+77799, 846, a1+3787)
		a = m.M
		ad = c
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(a4 <= 1073741823) {
		i = c
		goto b
	}
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	ae = c
	I = c
	af = a5
	goto z
}
func Fn9251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, aa, bc, y, ab, J, ac, K, ad, bd, be, L, ae, N, af int32
	var z, bf, bg, bh, bi, bj, ag, O, P, ah, bk, ai, aj, Q, i, j int32
	var bl, bm, bn, bo, ak, bp, al, k, f, bq, am, br, bs, g, R, an int32
	var bt, ao, bu, ap, bv, bw, l, aq, ar, as, at, bx, A, au, by, av int32
	var bz, aw, bA, bB, d, B, bC, ax, bD, ay, bE, bF, c, s, bG, az int32
	var bH, bI, bJ, S, bK, bL, bM, aA, bN, bO, bP, aB, bQ, t, T, bR int32
	var aC, U, aD, aE, aF, aG, u, aH, V, W, X, bS, bT, Y, aI, bU int32
	var Z, bV, bW, bX, aJ, bY, bZ, b0, b1, b2, aK, b3, b4, b5, aL, b6 int32
	var aM, b7, b8, b9, ca, cb, aN, cc, cd, ce, cf, cg, ch, aO, aP, ci int32
	var v, aQ, aR, cj, ck, n, aS, e, aT, aU, aV, aW, aX, aY, aZ, C int32
	var D, E, a0, a1, o, p, a2, a3, h, F, a4, a5, w, G, cl, cm int32
	var cn, H, a6, a7, I, a8, a9, ba, x int32
	var co int64
	var cp, cq, q, r float64
	_, _ = bh, cn
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	co = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = co
	if l3 == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto p
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 87554
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27635
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, z+124861, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	ba = m.G1
	Fn9155(m, ba+87483, 277, ba+2093)
	a = m.M
	x = 0
g:
	m.G0 = b + 80
	return x
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 87554
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27635
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, G+124861, b+32)
	a = m.M
	goto e
C:
	w = i + 2
	goto d
D:
	w = i + 3
	goto d
h:
	bp = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[126])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if am == 0 {
		goto E
	}
	br = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, al)
	a = m.M
	g = br
F:
	R = 0
	an = 278
	if g == R {
		aX = an
		goto r
	}
	bt = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[126])))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ap == 0 {
		goto G
	}
	bv = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, k, ao)
	a = m.M
	l = bv
H:
	if l != 0 {
		goto I
	}
	C = 0
	D = g
	E = an
k:
	Fn9133(m, D)
	a = m.M
	Fn9133(m, C)
	a = m.M
	a0 = m.G1
	Fn9155(m, a0+87483, E, a0+2093)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a1 == 0 {
		h = R
		goto l
	}
	o = R
	p = a1
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		h = o
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		h = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = o
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		x = h
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		x = h
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		x = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = h
	goto g
s:
	ag = (2 - l2) & 3
	if ag == 0 {
		Q = l2
		goto J
	}
	O = l2
	P = b + 72 + l2<<2
	ah = ag
K:
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if bk == 0 {
		w = O
		goto d
	}
	ai = O + 1
	aj = ah + -1
	if aj != 0 {
		O = ai
		P = P + 4
		ah = aj
		goto K
	}
	Q = ai
J:
	if uint32(l2+1) < 3 {
		goto h
	}
	i = Q
	j = b + 72 + Q<<2
L:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if bl == 0 {
		w = i
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bm != 0 {
		goto M
	}
	w = i + 1
	goto d
z:
	bi = m.G1
	bj = Fn9212(m, l3, ab, b+56, b+72, l2, y, bi+87554)
	a = m.M
	if bj < 0 {
		goto e
	}
	goto s
p:
	if l2 != 2 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto h
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	bd = m.G1
	be = Fn9212(m, l3, ab, b+56, b+72, l2, y, bd+87554)
	a = m.M
	if be < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto s
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto q
M:
	bn = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bn == 0 {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bo == 0 {
		goto D
	}
	ak = i + 4
	if ak != 2 {
		i = ak
		j = j + 16
		goto L
	}
	goto h
E:
	bs = m.Env.PyObject_GetAttr(m, f, al)
	a = m.M
	g = bs
	goto F
t:
	C = aY
	D = 0
	E = aZ
	goto k
r:
	aY = 0
	aZ = aX
	goto t
G:
	bw = m.Env.PyObject_GetAttr(m, k, ao)
	a = m.M
	l = bw
	goto H
I:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if g == l {
		goto R
	}
	bx = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[127])))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		o = A
		p = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
	o = A
	p = f
	goto m
R:
	by = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[128])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if aw == 0 {
		goto S
	}
	bA = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	d = bA
T:
	B = 280
	if d == 0 {
		aX = B
		goto r
	}
	bC = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[128])))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ay == 0 {
		goto U
	}
	bE = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, k, ax)
	a = m.M
	c = bE
V:
	if c == 0 {
		aY = d
		aZ = B
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = m.G10
	if s != bG {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G10
	if az != bH {
		goto X
	}
	cp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bI = m.G18
	if base.F64_lt(cq, cp) == 0 {
		goto b
	}
	e = bI
a:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	o = e
	p = f
	goto m
S:
	bB = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	d = bB
	goto T
U:
	bF = m.Env.PyObject_GetAttr(m, k, ax)
	a = m.M
	c = bF
	goto V
n:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		e = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
	e = n
	goto a
i:
	ck = m.G17
	n = ck
	goto n
y:
	cj = m.G18
	if aR < 0 {
		n = cj
		goto n
	}
	goto i
o:
	if v == 0 {
		goto i
	}
	if t&2 != 0 {
		goto Y
	}
	aQ = v
Z:
	aR = aQ
	goto y
b:
	ci = m.G17
	e = ci
	goto a
c:
	aO = 0
	aP = m.Env.PyObject_RichCompare(m, d, c, aO)
	a = m.M
	if aP == aO {
		C = d
		D = c
		E = B
		goto k
	}
	e = aP
	goto a
W:
	bP = m.G26
	if s != bP {
		goto aa
	}
	if d == c {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G26
	if aB != bQ {
		goto ab
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != T {
		goto ac
	}
	u = int32(uint32(t) >> 3)
ad:
	if u == 0 {
		goto i
	}
	if u == 1 {
		goto ae
	}
	aH = u<<2 + 8
	V = u
	W = d + aH
	X = c + aH
af:
	bS = *(*int32)(unsafe.Add(a, uint32(W)))
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bS - bT
	if uint32(V) < 2 {
		v = Y
		goto o
	}
	aI = -4
	if Y == 0 {
		V = V + -1
		W = W + aI
		X = X + aI
		goto af
	}
	v = Y
	goto o
X:
	bJ = m.G26
	if az != bJ {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(S) {
		goto ag
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bL = m.G18
	if base.F64_lt(q, base.F64_convert_i32_s(bK*(1-S&3))) == 0 {
		goto b
	}
	e = bL
	goto a
ag:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto ah
	}
	bM = m.G18
	if base.F64_lt(q, float64(0)) == 0 {
		goto b
	}
	e = bM
	goto a
ah:
	aA = S & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto ai
	}
	if 1 < uint32(aA) {
		goto b
	}
	bN = m.G18
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = bN
	goto a
ai:
	bO = m.G18
	if aA == 0 {
		e = bO
		goto a
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = cg - ch
	goto o
aa:
	b0 = m.G27
	if s != b0 {
		goto aj
	}
	if d == c {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = m.G27
	if b1 != b2 {
		goto c
	}
	aK = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aK != -1 {
		goto ak
	}
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 != 0 {
		C = d
		D = c
		E = B
		goto k
	}
ak:
	b4 = m.G17
	b5 = m.G18
	if aK < 0 {
		goto al
	}
	aL = b4
am:
	e = aL
	goto a
ab:
	bU = m.G10
	if aB != bU {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Z) {
		goto an
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bW = m.G18
	if base.F64_gt(r, base.F64_convert_i32_s(bV*(1-Z&3))) != 0 {
		e = bW
		goto a
	}
	goto b
ac:
	bR = m.G18
	aC = 3
	U = t & aC
	aD = T & aC
	if uint32(aD) < uint32(U) {
		n = bR
		goto n
	}
	if uint32(U) < uint32(aD) {
		goto i
	}
	aE = 3
	aF = int32(uint32(t) >> (uint(aE) % 32))
	aG = (aF - int32(uint32(T)>>(uint(aE)%32))) * (1 - U)
	if aG != 0 {
		aR = aG
		goto y
	}
	u = aF
	goto ad
an:
	if uint64(base.I64_reinterpret_f64(r)<<1) < 18437736874454810624 {
		goto ao
	}
	bX = m.G18
	if base.F64_gt(r, float64(0)) == 0 {
		goto b
	}
	e = bX
	goto a
ao:
	aJ = Z & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto ap
	}
	bY = m.G18
	if 1 < uint32(aJ) {
		e = bY
		goto a
	}
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ap:
	if aJ == 0 {
		goto b
	}
	bZ = m.G18
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bZ
	goto a
aj:
	b6 = m.G31
	if s != b6 {
		goto aq
	}
	if d == c {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = m.G31
	if aM != b7 {
		goto ar
	}
	b8 = Fn9252(m, d, c)
	a = m.M
	e = b8
	goto a
al:
	aL = b5
	goto am
aq:
	cb = m.G32
	if s != cb {
		goto c
	}
	if d == c {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = m.G32
	if aN != cc {
		goto as
	}
	cd = Fn9254(m, d, c)
	a = m.M
	e = cd
	goto a
ar:
	b9 = m.G32
	if aM != b9 {
		goto c
	}
	ca = Fn9253(m, d, c)
	a = m.M
	e = ca
	goto a
as:
	ce = m.G31
	if aN != ce {
		goto c
	}
	cf = Fn9255(m, d, c)
	a = m.M
	e = cf
	goto a
Y:
	aQ = 0 - v
	goto Z
}
func Fn9256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, aa, bb, y, ab, J, ac, K, ad, bc, bd, L, ae, N, af int32
	var z, be, bf, bg, bh, bi, ag, O, P, ah, bj, ai, aj, Q, i, j int32
	var bk, bl, bm, bn, ak, bo, al, k, f, bp, am, bq, br, g, R, an int32
	var bs, ao, bt, ap, bu, bv, l, aq, ar, as, at, bw, A, au, bx, av int32
	var by, aw, bz, bA, d, B, bB, ax, bC, ay, bD, bE, c, s, bF, az int32
	var bG, bH, bI, S, bJ, bK, bL, aA, bM, bN, bO, aB, bP, t, T, aC int32
	var U, aD, bQ, aE, aF, aG, u, aH, V, W, X, bR, bS, Y, aI, bT int32
	var Z, bU, bV, bW, aJ, bX, bY, bZ, b0, b1, aK, b2, b3, b4, aL, b5 int32
	var aM, b6, b7, b8, b9, ca, aN, cb, cc, cd, ce, cf, cg, ch, aO, v int32
	var aP, aQ, ci, cj, n, aR, e, aS, aT, aU, aV, aW, aX, aY, C, D int32
	var E, aZ, a0, o, p, a1, a2, h, F, a3, a4, w, G, ck, cl, cm int32
	var H, a5, a6, I, a7, a8, a9, x int32
	var cn int64
	var co, cp, q, r float64
	_, _ = bg, cm
	ba = m.G0
	b = ba - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	cn = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	if l3 == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto p
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 94105
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27635
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+124861, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	a9 = m.G1
	Fn9155(m, a9+94054, 282, a9+2093)
	a = m.M
	x = 0
g:
	m.G0 = b + 80
	return x
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 94105
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27635
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, G+124861, b+32)
	a = m.M
	goto e
C:
	w = i + 2
	goto d
D:
	w = i + 3
	goto d
h:
	bo = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[126])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if am == 0 {
		goto E
	}
	bq = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, al)
	a = m.M
	g = bq
F:
	R = 0
	an = 283
	if g == R {
		aW = an
		goto r
	}
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[126])))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ap == 0 {
		goto G
	}
	bu = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, k, ao)
	a = m.M
	l = bu
H:
	if l != 0 {
		goto I
	}
	C = 0
	D = g
	E = an
k:
	Fn9133(m, D)
	a = m.M
	Fn9133(m, C)
	a = m.M
	aZ = m.G1
	Fn9155(m, aZ+94054, E, aZ+2093)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0 == 0 {
		h = R
		goto l
	}
	o = R
	p = a0
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		h = o
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		h = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = o
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		x = h
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		x = h
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		x = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = h
	goto g
s:
	ag = (2 - l2) & 3
	if ag == 0 {
		Q = l2
		goto J
	}
	O = l2
	P = b + 72 + l2<<2
	ah = ag
K:
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if bj == 0 {
		w = O
		goto d
	}
	ai = O + 1
	aj = ah + -1
	if aj != 0 {
		O = ai
		P = P + 4
		ah = aj
		goto K
	}
	Q = ai
J:
	if uint32(l2+1) < 3 {
		goto h
	}
	i = Q
	j = b + 72 + Q<<2
L:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if bk == 0 {
		w = i
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bl != 0 {
		goto M
	}
	w = i + 1
	goto d
z:
	bh = m.G1
	bi = Fn9212(m, l3, ab, b+56, b+72, l2, y, bh+94105)
	a = m.M
	if bi < 0 {
		goto e
	}
	goto s
p:
	if l2 != 2 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto h
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	bc = m.G1
	bd = Fn9212(m, l3, ab, b+56, b+72, l2, y, bc+94105)
	a = m.M
	if bd < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto s
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto q
M:
	bm = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bm == 0 {
		goto C
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bn == 0 {
		goto D
	}
	ak = i + 4
	if ak != 2 {
		i = ak
		j = j + 16
		goto L
	}
	goto h
E:
	br = m.Env.PyObject_GetAttr(m, f, al)
	a = m.M
	g = br
	goto F
t:
	C = aX
	D = 0
	E = aY
	goto k
r:
	aX = 0
	aY = aW
	goto t
G:
	bv = m.Env.PyObject_GetAttr(m, k, ao)
	a = m.M
	l = bv
	goto H
I:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if g == l {
		goto R
	}
	bw = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[127])))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		o = A
		p = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
	o = A
	p = f
	goto m
R:
	bx = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[128])))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aw == 0 {
		goto S
	}
	bz = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	d = bz
T:
	B = 285
	if d == 0 {
		aW = B
		goto r
	}
	bB = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[128])))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ay == 0 {
		goto U
	}
	bD = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, k, ax)
	a = m.M
	c = bD
V:
	if c == 0 {
		aX = d
		aY = B
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G10
	if s != bF {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = m.G10
	if az != bG {
		goto X
	}
	co = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cp = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bH = m.G18
	if base.F64_gt(cp, co) == 0 {
		goto b
	}
	e = bH
a:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	o = e
	p = f
	goto m
S:
	bA = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	d = bA
	goto T
U:
	bE = m.Env.PyObject_GetAttr(m, k, ax)
	a = m.M
	c = bE
	goto V
n:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		e = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
	e = n
	goto a
i:
	cj = m.G17
	n = cj
	goto n
y:
	ci = m.G18
	if 0 < aQ {
		n = ci
		goto n
	}
	goto i
o:
	if v == 0 {
		goto i
	}
	if t&2 != 0 {
		goto Y
	}
	aP = v
Z:
	aQ = aP
	goto y
c:
	aO = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if aO == 0 {
		C = d
		D = c
		E = B
		goto k
	}
	e = aO
	goto a
b:
	ch = m.G17
	e = ch
	goto a
W:
	bO = m.G26
	if s != bO {
		goto aa
	}
	if d == c {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G26
	if aB != bP {
		goto ab
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != T {
		goto ac
	}
	u = int32(uint32(t) >> 3)
ad:
	if u == 0 {
		goto i
	}
	if u == 1 {
		goto ae
	}
	aH = u<<2 + 8
	V = u
	W = d + aH
	X = c + aH
af:
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bR - bS
	if uint32(V) < 2 {
		v = Y
		goto o
	}
	aI = -4
	if Y == 0 {
		V = V + -1
		W = W + aI
		X = X + aI
		goto af
	}
	v = Y
	goto o
X:
	bI = m.G26
	if az != bI {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(S) {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = m.G18
	if base.F64_gt(q, base.F64_convert_i32_s(bJ*(1-S&3))) == 0 {
		goto b
	}
	e = bK
	goto a
ag:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto ah
	}
	bL = m.G18
	if base.F64_gt(q, float64(0)) == 0 {
		goto b
	}
	e = bL
	goto a
ah:
	aA = S & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto ai
	}
	bM = m.G18
	if 1 < uint32(aA) {
		e = bM
		goto a
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
ai:
	if aA == 0 {
		goto b
	}
	bN = m.G18
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bN
	goto a
ae:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = cf - cg
	goto o
aa:
	bZ = m.G27
	if s != bZ {
		goto aj
	}
	if d == c {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G27
	if b0 != b1 {
		goto c
	}
	aK = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aK != -1 {
		goto ak
	}
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 != 0 {
		C = d
		D = c
		E = B
		goto k
	}
ak:
	b3 = m.G17
	b4 = m.G18
	if 0 < aK {
		goto al
	}
	aL = b3
am:
	e = aL
	goto a
ab:
	bT = m.G10
	if aB != bT {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Z) {
		goto an
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bV = m.G18
	if base.F64_lt(r, base.F64_convert_i32_s(bU*(1-Z&3))) == 0 {
		goto b
	}
	e = bV
	goto a
ac:
	aC = 3
	U = t & aC
	aD = T & aC
	if uint32(aD) < uint32(U) {
		goto i
	}
	bQ = m.G18
	if uint32(U) < uint32(aD) {
		n = bQ
		goto n
	}
	aE = 3
	aF = int32(uint32(t) >> (uint(aE) % 32))
	aG = (aF - int32(uint32(T)>>(uint(aE)%32))) * (1 - U)
	if aG != 0 {
		aQ = aG
		goto y
	}
	u = aF
	goto ad
an:
	if uint64(base.I64_reinterpret_f64(r)<<1) < 18437736874454810624 {
		goto ao
	}
	bW = m.G18
	if base.F64_lt(r, float64(0)) == 0 {
		goto b
	}
	e = bW
	goto a
ao:
	aJ = Z & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto ap
	}
	if 1 < uint32(aJ) {
		goto b
	}
	bX = m.G18
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		e = bX
		goto a
	}
	goto c
ap:
	bY = m.G18
	if aJ == 0 {
		e = bY
		goto a
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aj:
	b5 = m.G31
	if s != b5 {
		goto aq
	}
	if d == c {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G31
	if aM != b6 {
		goto ar
	}
	b7 = Fn9257(m, d, c)
	a = m.M
	e = b7
	goto a
al:
	aL = b4
	goto am
aq:
	ca = m.G32
	if s != ca {
		goto c
	}
	if d == c {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G32
	if aN != cb {
		goto as
	}
	cc = Fn9259(m, d, c)
	a = m.M
	e = cc
	goto a
ar:
	b8 = m.G32
	if aM != b8 {
		goto c
	}
	b9 = Fn9258(m, d, c)
	a = m.M
	e = b9
	goto a
as:
	cd = m.G31
	if aN != cd {
		goto c
	}
	ce = Fn9260(m, d, c)
	a = m.M
	e = ce
	goto a
Y:
	aP = 0 - v
	goto Z
}
func Fn9266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, aa, bb, y, ab, J, ac, K, ad, bc, bd, L, ae, N, af int32
	var z, be, bf, bg, bh, bi, ag, O, P, ah, bj, ai, aj, Q, j, k int32
	var bk, bl, bm, bn, ak, bo, al, l, f, bp, am, bq, br, h, R, an int32
	var bs, ao, bt, ap, bu, bv, n, aq, ar, as, at, bw, A, au, bx, av int32
	var by, aw, bz, bA, d, B, bB, ax, bC, ay, bD, bE, c, s, bF, az int32
	var bG, bH, bI, S, bJ, bK, bL, aA, bM, bN, bO, bP, aB, bQ, t, T int32
	var aC, U, aD, bR, aE, aF, aG, u, bS, aH, V, W, X, bT, bU, Y int32
	var aI, bV, Z, bW, bX, bY, aJ, bZ, b0, b1, b2, b3, b4, b5, aK, b6 int32
	var b7, b8, aL, b9, ca, aM, cb, cc, cd, ce, cf, cg, aN, ch, ci, cj int32
	var ck, cl, cm, aO, v, cn, aP, aQ, co, cp, g, aR, e, aS, aT, aU int32
	var aV, aW, aX, aY, C, D, E, aZ, a0, o, p, a1, a2, i, F, a3 int32
	var a4, w, G, cq, cr, cs, H, a5, a6, I, a7, a8, a9, x int32
	var ct int64
	var cu, cv, q, r float64
	_, _ = bg, cs
	ba = m.G0
	b = ba - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	ct = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	if l3 == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto f
	}
	if y == 0 {
		goto o
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto p
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 105785
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27635
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+124861, b)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	a9 = m.G1
	Fn9155(m, a9+105734, 292, a9+2093)
	a = m.M
	x = 0
h:
	m.G0 = b + 80
	return x
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 105785
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27635
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, G+124861, b+32)
	a = m.M
	goto f
C:
	w = j + 2
	goto d
D:
	w = j + 3
	goto d
i:
	bo = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[126])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if am == 0 {
		goto E
	}
	bq = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, al)
	a = m.M
	h = bq
F:
	R = 0
	an = 293
	if h == R {
		aW = an
		goto q
	}
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[126])))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ap == 0 {
		goto G
	}
	bu = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l, ao)
	a = m.M
	n = bu
H:
	if n != 0 {
		goto I
	}
	C = 0
	D = h
	E = an
k:
	Fn9133(m, D)
	a = m.M
	Fn9133(m, C)
	a = m.M
	aZ = m.G1
	Fn9155(m, aZ+105734, E, aZ+2093)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0 == 0 {
		i = R
		goto l
	}
	o = R
	p = a0
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		i = o
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		i = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = o
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		x = i
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		x = i
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		x = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = i
	goto h
r:
	ag = (2 - l2) & 3
	if ag == 0 {
		Q = l2
		goto J
	}
	O = l2
	P = b + 72 + l2<<2
	ah = ag
K:
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if bj == 0 {
		w = O
		goto d
	}
	ai = O + 1
	aj = ah + -1
	if aj != 0 {
		O = ai
		P = P + 4
		ah = aj
		goto K
	}
	Q = ai
J:
	if uint32(l2+1) < 3 {
		goto i
	}
	j = Q
	k = b + 72 + Q<<2
L:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if bk == 0 {
		w = j
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bl != 0 {
		goto M
	}
	w = j + 1
	goto d
z:
	bh = m.G1
	bi = Fn9212(m, l3, ab, b+56, b+72, l2, y, bh+105785)
	a = m.M
	if bi < 0 {
		goto f
	}
	goto r
o:
	if l2 != 2 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto i
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	bc = m.G1
	bd = Fn9212(m, l3, ab, b+56, b+72, l2, y, bc+105785)
	a = m.M
	if bd < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto r
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto p
M:
	bm = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bm == 0 {
		goto C
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bn == 0 {
		goto D
	}
	ak = j + 4
	if ak != 2 {
		j = ak
		k = k + 16
		goto L
	}
	goto i
E:
	br = m.Env.PyObject_GetAttr(m, f, al)
	a = m.M
	h = br
	goto F
s:
	C = aX
	D = 0
	E = aY
	goto k
q:
	aX = 0
	aY = aW
	goto s
G:
	bv = m.Env.PyObject_GetAttr(m, l, ao)
	a = m.M
	n = bv
	goto H
I:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if h == n {
		goto R
	}
	bw = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[127])))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		o = A
		p = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
	o = A
	p = f
	goto m
R:
	bx = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[128])))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aw == 0 {
		goto S
	}
	bz = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	d = bz
T:
	B = 295
	if d == 0 {
		aW = B
		goto q
	}
	bB = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[128])))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ay == 0 {
		goto U
	}
	bD = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, l, ax)
	a = m.M
	c = bD
V:
	if c == 0 {
		aX = d
		aY = B
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G10
	if s != bF {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = m.G10
	if az != bG {
		goto X
	}
	cu = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bH = m.G18
	if base.F64_ge(cv, cu) == 0 {
		goto c
	}
	e = bH
a:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	o = e
	p = f
	goto m
S:
	bA = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	d = bA
	goto T
U:
	bE = m.Env.PyObject_GetAttr(m, l, ax)
	a = m.M
	c = bE
	goto V
e:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aR + 1
	e = g
	goto a
x:
	cp = m.G17
	g = cp
	goto e
y:
	co = m.G18
	if -1 < aQ {
		g = co
		goto e
	}
	goto x
n:
	cn = m.G18
	if v == 0 {
		g = cn
		goto e
	}
	if t&2 != 0 {
		goto Y
	}
	aP = v
Z:
	aQ = aP
	goto y
b:
	aO = m.Env.PyObject_RichCompare(m, d, c, int32(5))
	a = m.M
	if aO == 0 {
		C = d
		D = c
		E = B
		goto k
	}
	e = aO
	goto a
aa:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = cl - cm
	goto n
ab:
	b2 = m.G27
	if s != b2 {
		goto ac
	}
	b3 = m.G18
	if d == c {
		e = b3
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G27
	if b4 != b5 {
		goto b
	}
	aK = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aK != -1 {
		goto ad
	}
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 != 0 {
		C = d
		D = c
		E = B
		goto k
	}
ad:
	b7 = m.G17
	b8 = m.G18
	if -1 < aK {
		goto ae
	}
	aL = b7
af:
	e = aL
	goto a
c:
	b1 = m.G17
	e = b1
	goto a
W:
	bO = m.G26
	if s != bO {
		goto ab
	}
	bP = m.G18
	if d == c {
		e = bP
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G26
	if aB != bQ {
		goto ag
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != T {
		goto ah
	}
	u = int32(uint32(t) >> 3)
ai:
	bS = m.G18
	if u == 0 {
		g = bS
		goto e
	}
	if u == 1 {
		goto aa
	}
	aH = u<<2 + 8
	V = u
	W = d + aH
	X = c + aH
aj:
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bT - bU
	if uint32(V) < 2 {
		v = Y
		goto n
	}
	aI = -4
	if Y == 0 {
		V = V + -1
		W = W + aI
		X = X + aI
		goto aj
	}
	v = Y
	goto n
X:
	bI = m.G26
	if az != bI {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(S) {
		goto ak
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = m.G18
	if base.F64_ge(q, base.F64_convert_i32_s(bJ*(1-S&3))) == 0 {
		goto c
	}
	e = bK
	goto a
ak:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto al
	}
	bL = m.G18
	if base.F64_ge(q, float64(0)) == 0 {
		goto c
	}
	e = bL
	goto a
al:
	aA = S & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto am
	}
	bM = m.G18
	if 1 < uint32(aA) {
		e = bM
		goto a
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto b
	}
	goto c
am:
	if aA == 0 {
		goto c
	}
	bN = m.G18
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = bN
	goto a
ag:
	bV = m.G10
	if aB != bV {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Z) {
		goto an
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bX = m.G18
	if base.F64_le(r, base.F64_convert_i32_s(bW*(1-Z&3))) == 0 {
		goto c
	}
	e = bX
	goto a
ah:
	aC = 3
	U = t & aC
	aD = T & aC
	if uint32(aD) < uint32(U) {
		goto x
	}
	bR = m.G18
	if uint32(U) < uint32(aD) {
		g = bR
		goto e
	}
	aE = 3
	aF = int32(uint32(t) >> (uint(aE) % 32))
	aG = (aF - int32(uint32(T)>>(uint(aE)%32))) * (1 - U)
	if aG != 0 {
		aQ = aG
		goto y
	}
	u = aF
	goto ai
an:
	if uint64(base.I64_reinterpret_f64(r)<<1) < 18437736874454810624 {
		goto ao
	}
	bY = m.G18
	if base.F64_le(r, float64(0)) == 0 {
		goto c
	}
	e = bY
	goto a
ao:
	aJ = Z & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto ap
	}
	if 1 < uint32(aJ) {
		goto c
	}
	bZ = m.G18
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		e = bZ
		goto a
	}
	goto b
ap:
	b0 = m.G18
	if aJ == 0 {
		e = b0
		goto a
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	goto c
ac:
	b9 = m.G31
	if s != b9 {
		goto aq
	}
	ca = m.G18
	if d == c {
		e = ca
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G31
	if aM != cb {
		goto ar
	}
	cc = Fn9267(m, d, c)
	a = m.M
	e = cc
	goto a
ae:
	aL = b8
	goto af
aq:
	cf = m.G32
	if s != cf {
		goto b
	}
	cg = m.G18
	if d == c {
		e = cg
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = m.G32
	if aN != ch {
		goto as
	}
	ci = Fn9269(m, d, c)
	a = m.M
	e = ci
	goto a
ar:
	cd = m.G32
	if aM != cd {
		goto b
	}
	ce = Fn9268(m, d, c)
	a = m.M
	e = ce
	goto a
as:
	cj = m.G31
	if aN != cj {
		goto b
	}
	ck = Fn9270(m, d, c)
	a = m.M
	e = ck
	goto a
Y:
	aP = 0 - v
	goto Z
}
func Fn9295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, b, h, bp, y, z, J, bq, br, K, bs, L, bt, N, O, P int32
	var bu, Q, bv, R, S, T, bw, U, bx, V, W, X, by, Y, bz, Z int32
	var aa, ab, bA, ac, bB, ad, ae, af, bC, ag, bD, ah, ai, aj, bE, ak int32
	var bF, al, am, an, bG, ao, bH, ap, aq, bI, ar, as, bJ, bK, bL, bM int32
	var bN, A, bO, bP, bQ, bR, t, bS, bT, bU, c, at, au, bV, B, bW int32
	var o, av, aw, bX, bY, bZ, ax, d, b0, ay, b1, az, b2, b3, e, aA int32
	var aB, aC, b4, b5, C, D, aD, aE, aF, aG, f, i, aH, aI, b6, g int32
	var aJ, p, aK, aL, aM, aN, aO, aP, aQ, aR, aS, b7, b8, E, F, aT int32
	var aU, aV, aW, aX, aY, q, j, aZ, a0, a1, a2, a3, a4, a5, u, b9 int32
	var ca, cb, G, k, l, n, a6, a7, a8, a9, ba, bb, v, bc, bd, r int32
	var be, bf, H, w, bg, bh, bi, I, x, bj, bk, bl, bm, bn int32
	var s, cc, cd, ce, cf, cg int64
	_, _, _, _ = bN, bR, bU, cb
	bo = m.G0
	b = bo - 192
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	h = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bp
	cc = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	if l3 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 69957
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 125320
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, t+124861, b+16)
	a = m.M
a:
	I = 0
y:
	x = *(*int32)(unsafe.Add(a, uint32(b+144+I)))
	if x == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
c:
	bl = I + 4
	if bl != 40 {
		I = bl
		goto y
	}
	bm = m.G1
	Fn9155(m, bm+69888, 515, bm+2093)
	a = m.M
	bn = 0
z:
	m.G0 = b + 192
	return bn
l:
	H = 0
A:
	w = *(*int32)(unsafe.Add(a, uint32(b+144+H)))
	if w == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
d:
	bi = H + 4
	if bi != 40 {
		H = bi
		goto A
	}
	bn = bf
	goto z
b:
	be = m.G1
	Fn9155(m, be+69888, r, be+2093)
	a = m.M
	bf = 0
	goto l
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if k == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	v = 549
	if l == 0 {
		r = v
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		r = v
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		r = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	r = v
	goto b
n:
	G = 0
	k = G
	l = G
	n = G
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 69957
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 125320
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, u+124861, b+48)
	a = m.M
	goto a
C:
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
D:
	au = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[136])))
	B = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[137])))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bV, B, bW)
	a = m.M
	if o == 0 {
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
	d = o
o:
	b0 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[138])))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if az == 0 {
		goto F
	}
	b2 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	e = b2
G:
	if e != 0 {
		goto H
	}
	aA = 0
	k = aA
	l = aA
	n = d
	goto e
j:
	if l2 != 1 {
		goto x
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 69957
	bO = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, A+109862, b)
	a = m.M
	goto a
k:
	bq = m.G1
	br = Fn9212(m, l3, l1+l2<<2, b+96, b+144, l2, y, bq+69957)
	a = m.M
	if br < 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if K != 0 {
		O = K
		goto I
	}
	bs = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < L {
		goto J
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = L + 1
J:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
	O = N
I:
	P = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if P != 0 {
		S = P
		goto K
	}
	bu = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < Q {
		goto L
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = Q + 1
L:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	S = R
K:
	T = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if T != 0 {
		W = T
		goto M
	}
	bw = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < U {
		goto N
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = U + 1
N:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = V
	W = V
M:
	X = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if X != 0 {
		aa = X
		goto O
	}
	by = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Y {
		goto P
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = Y + 1
P:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Z
	aa = Z
O:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ab != 0 {
		ae = ab
		goto Q
	}
	bA = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ac {
		goto R
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ac + 1
R:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	ae = ad
Q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if af != 0 {
		ai = af
		goto S
	}
	bC = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ag {
		goto T
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ag + 1
T:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ah
	ai = ah
S:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aj != 0 {
		am = aj
		goto U
	}
	bE = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ak {
		goto V
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = ak + 1
V:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = al
	am = al
U:
	an = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if an != 0 {
		aq = an
		goto W
	}
	bG = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ao {
		goto X
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ao + 1
X:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ap
	aq = ap
W:
	if l2 != 0 {
		goto Y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bI == 0 {
		goto B
	}
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ar != 0 {
		goto C
	}
	as = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as + 69957
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, as+109862, b+80)
	a = m.M
	goto a
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = z
	goto k
E:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto aa
	}
	bX = m.G22
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aw, bY)
	a = m.M
	if bZ == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ax = Fn9158(m, B)
	a = m.M
	if ax == 0 {
		goto n
	}
	d = ax
	goto o
F:
	b3 = m.Env.PyObject_GetAttr(m, d, ay)
	a = m.M
	e = b3
	goto G
H:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = m.G12
	if b4 == b5 {
		goto ab
	}
	f = 0
	i = e
	aH = b + 96 | 4
	aI = -2147483648
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	b6 = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[139])))
	if g == 0 {
		aR = f
		aS = i
		goto ad
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
ae:
	p = m.Env.PyObject_Vectorcall(m, i, aH, aI, g)
	a = m.M
	if f == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if p != 0 {
		goto af
	}
	aQ = 0
	aR = aQ
	aS = aQ
ad:
	k = aR
	l = aS
	n = 0
	goto e
ab:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	f = D
	i = C
	aH = b + 96
	aI = 1
	goto ac
af:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = m.G12
	if b7 == b8 {
		goto ai
	}
	aX = -2147483647
	aY = b + 100
	q = c
	j = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	aZ = Fn9148(m, q, aY, aX)
	a = m.M
	if j == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if aZ != 0 {
		bf = aZ
		goto l
	}
	r = 548
	goto b
ai:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aT + 1
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aU + 1
al:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aX = 2
	aY = b + 96
	q = E
	j = F
	goto aj
}
func Fn9806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, V, a3, w, W, E, X, F, Y, a4, a5, G, Z, H, aa int32
	var x, a6, a7, a8, a9, ba, ab, I, J, ac, bb, ad, ae, K, j, k int32
	var bc, bd, be, bf, af, bg, ag, h, g, bh, ah, bi, bj, i, ai, aj int32
	var ak, al, am, an, ao, ap, bk, bl, d, aq, ar, as, L, bm, bn, c int32
	var at, au, o, bo, av, bp, bq, br, N, bs, bt, aw, bu, bv, ax, bw int32
	var y, O, ay, az, aA, aB, p, bx, aC, P, Q, R, by, bz, S, aD int32
	var bA, T, bB, bC, aE, bD, bE, bF, bG, bH, bI, bJ, bK, aF, bL, bM int32
	var aG, bN, bO, bP, bQ, bR, bS, aH, bT, bU, bV, bW, bX, bY, aI, U int32
	var bZ, b0, l, aJ, e, aK, aL, aM, aN, q, r, n, aO, aP, aQ, aR int32
	var aS, f, z, aT, aU, A, aV, aW, s, B, b1, b2, b3, C, aX, aY int32
	var D, aZ, a0, a1, t int32
	var b4 int64
	var b5, b6, u, v float64
	_, _ = a8, b3
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	b4 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	if l3 == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto g
	}
	if w == 0 {
		goto p
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, x+124861, b)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	a1 = m.G1
	Fn9657(m, a1+100942, 1561, a1+2429)
	a = m.M
	t = 0
i:
	m.G0 = b + 80
	return t
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27635
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, B+124861, b+32)
	a = m.M
	goto g
C:
	s = j + 2
	goto e
D:
	s = j + 3
	goto e
j:
	bg = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[142])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ah == 0 {
		goto E
	}
	bi = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, ag)
	a = m.M
	i = bi
F:
	if i == 0 {
		goto f
	}
	ai = m.Env.PyObject_IsInstance(m, h, i)
	a = m.M
	if ai != -1 {
		goto G
	}
	r = i
	n = 0
r:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto s
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if n == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	aS = m.G1
	Fn9657(m, aS+100942, 1562, aS+2429)
	a = m.M
	f = 0
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = f
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		t = f
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		t = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = f
	goto i
t:
	ab = (2 - l2) & 3
	if ab == 0 {
		K = l2
		goto H
	}
	I = l2
	J = b + 72 + l2<<2
	ac = ab
I:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if bb == 0 {
		s = I
		goto e
	}
	ad = I + 1
	ae = ac + -1
	if ae != 0 {
		I = ad
		J = J + 4
		ac = ae
		goto I
	}
	K = ad
H:
	if uint32(l2+1) < 3 {
		goto j
	}
	j = K
	k = b + 72 + K<<2
J:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if bc == 0 {
		s = j
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bd != 0 {
		goto K
	}
	s = j + 1
	goto e
z:
	a9 = m.G1
	ba = Fn9762(m, l3, W, b+56, b+72, l2, w, a9+100969)
	a = m.M
	if ba < 0 {
		goto g
	}
	goto t
p:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto j
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a4 = m.G1
	a5 = Fn9762(m, l3, W, b+56, b+72, l2, w, a4+100969)
	a = m.M
	if a5 < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto t
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto q
K:
	be = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if be == 0 {
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bf == 0 {
		goto D
	}
	af = j + 4
	if af != 2 {
		j = af
		k = k + 16
		goto J
	}
	goto j
E:
	bj = m.Env.PyObject_GetAttr(m, g, ag)
	a = m.M
	i = bj
	goto F
G:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if ai != 0 {
		goto P
	}
	al = m.G17
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		f = al
		goto d
	}
	an = m.G17
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	f = an
	goto d
P:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
Q:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, bl, b+56, int32(-2147483647), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if d == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
R:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	c = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483647), L)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if c == 0 {
		r = d
		n = L
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G10
	if o != bo {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G10
	if av != bp {
		goto T
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bq = m.G18
	if base.F64_ne(b6, b5) != 0 {
		goto b
	}
	e = bq
a:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		f = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	goto d
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		e = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ + 1
	e = l
	goto a
n:
	b0 = m.G17
	l = b0
	goto m
o:
	bZ = m.G18
	if U == 0 {
		l = bZ
		goto m
	}
	goto n
c:
	aI = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aI != 0 {
		e = aI
		goto a
	}
	r = d
	n = c
	goto r
U:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = bX - bY
	goto o
V:
	bE = m.G27
	if o != bE {
		goto W
	}
	bF = m.G18
	if d == c {
		e = bF
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G27
	if bG != bH {
		goto c
	}
	bI = m.G17
	bJ = m.G18
	bK = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bK != 0 {
		goto X
	}
	aF = bI
Y:
	e = aF
	goto a
b:
	bD = m.G17
	e = bD
	goto a
S:
	bu = m.G26
	if o != bu {
		goto V
	}
	bv = m.G18
	if d == c {
		e = bv
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G26
	if ax != bw {
		goto Z
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != O {
		goto aa
	}
	p = int32(uint32(y) >> 3)
ab:
	bx = m.G18
	if p == 0 {
		l = bx
		goto m
	}
	if p == 1 {
		goto U
	}
	aC = p<<2 + 8
	P = d + aC
	Q = p
	R = c + aC
ac:
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	S = by - bz
	if uint32(Q) < 2 {
		U = S
		goto o
	}
	aD = -4
	if S == 0 {
		P = P + aD
		Q = Q + -1
		R = R + aD
		goto ac
	}
	U = S
	goto o
T:
	br = m.G26
	if av != br {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(N) {
		goto ad
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bt = m.G18
	if base.F64_ne(u, base.F64_convert_i32_s(bs*(1-N&3))) != 0 {
		goto b
	}
	e = bt
	goto a
ad:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(u)<<1) {
		goto b
	}
	aw = N & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto ae
	}
	if 1 < uint32(aw) {
		goto b
	}
	if base.F64_lt(u, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
ae:
	if aw == 0 {
		goto b
	}
	if base.F64_gt(u, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Z:
	bA = m.G10
	if ax != bA {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(T) {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = m.G18
	if base.F64_ne(v, base.F64_convert_i32_s(bB*(1-T&3))) != 0 {
		goto b
	}
	e = bC
	goto a
aa:
	ay = 3
	az = y & ay
	if az != O&ay {
		goto n
	}
	aA = 3
	aB = int32(uint32(y) >> (uint(aA) % 32))
	if base.B2i32(aB-int32(uint32(O)>>(uint(aA)%32)) != 0)&base.B2i32(az != 1) != 0 {
		goto n
	}
	p = aB
	goto ab
af:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(v)<<1) {
		goto b
	}
	aE = T & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto ag
	}
	if 1 < uint32(aE) {
		goto b
	}
	if base.F64_lt(v, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ag:
	if aE == 0 {
		goto b
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
W:
	bL = m.G31
	if o != bL {
		goto ah
	}
	bM = m.G18
	if d == c {
		e = bM
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G31
	if aG != bN {
		goto ai
	}
	bO = Fn9807(m, d, c)
	a = m.M
	e = bO
	goto a
X:
	aF = bJ
	goto Y
ah:
	bR = m.G32
	if o != bR {
		goto c
	}
	bS = m.G18
	if d == c {
		e = bS
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = m.G32
	if aH != bT {
		goto aj
	}
	bU = Fn9809(m, d, c)
	a = m.M
	e = bU
	goto a
ai:
	bP = m.G32
	if aG != bP {
		goto c
	}
	bQ = Fn9808(m, d, c)
	a = m.M
	e = bQ
	goto a
aj:
	bV = m.G31
	if aH != bV {
		goto c
	}
	bW = Fn9810(m, d, c)
	a = m.M
	e = bW
	goto a
}
func Fn11019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, b, av, bM, w, aw, Y, ax, Z, ay, aa, bN, bO, ab, az, ac int32
	var aA, x, bP, bQ, bR, ad, bS, bT, aB, ae, af, aC, bU, aD, aE, ag int32
	var k, l, bV, bW, bX, bY, aF, ah, n, aG, bZ, b0, b1, o, b2, b3 int32
	var b4, b5, aH, aI, b6, aJ, aK, q, y, b7, aL, aM, aN, aO, z, b8 int32
	var aP, aQ, b9, ai, aR, aj, ca, A, e, aS, B, h, C, aT, aU, cb int32
	var D, aV, E, F, G, cc, aW, cd, aX, ce, aY, cf, ak, al, am, aZ int32
	var an, cg, a0, a1, ch, a2, d, a3, a4, ci, a5, r, H, cj, a6, a7 int32
	var a8, a9, I, ck, ba, bb, cl, ao, bc, ap, cm, J, f, aq, K, i int32
	var L, bd, be, cn, N, bf, O, P, Q, co, bg, cp, bh, cq, bi, cr int32
	var ar, as, at, bj, au, cs, bk, bl, ct, bm, g, bn, cu, cv, cw, cx int32
	var s, j, bo, bp, R, bq, br, bs, bt, bu, bv, bw, cy, cz, t, bx int32
	var by, S, bz, bA, c, bB, p, T, bC, bD, U, bE, bF, u, V, cA int32
	var cB, cC, W, bG, bH, X, bI, bJ, bK, v int32
	var cD int64
	_, _, _, _, _ = bR, b1, b9, cl, cC
	bL = m.G0
	b = bL - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	av = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	cD = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto l
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 21927
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 27635
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, x+124861, b+16)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
h:
	bK = m.G1
	Fn10905(m, bK+21855, 227, bK+2645)
	a = m.M
	v = 0
e:
	m.G0 = b + 112
	return v
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 21927
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 27635
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, V+124861, b+48)
	a = m.M
	goto c
z:
	u = k + 2
	goto b
A:
	u = k + 3
	goto b
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if n != 0 {
		goto B
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 21844
	bZ = m.G11
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, aG+62705, b)
	a = m.M
	c = 229
a:
	bB = m.G1
	Fn10905(m, bB+21855, c, bB+2645)
	a = m.M
	p = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		v = p
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		v = p
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bF
	if bF != 0 {
		v = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	v = p
	goto e
o:
	aB = (2 - l2) & 3
	if aB == 0 {
		ag = l2
		goto C
	}
	ae = l2
	af = b + 80 + l2<<2
	aC = aB
D:
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	if bU == 0 {
		u = ae
		goto b
	}
	aD = ae + 1
	aE = aC + -1
	if aE != 0 {
		ae = aD
		af = af + 4
		aC = aE
		goto D
	}
	ag = aD
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = ag
	l = b + 80 + ag<<2
E:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if bV == 0 {
		u = k
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bW != 0 {
		goto F
	}
	u = k + 1
	goto b
w:
	ad = 0
	bS = m.G1
	bT = Fn10971(m, l3, aw, b+96, ad, b+80, l2, w, bS+21927, ad)
	a = m.M
	if bT < ad {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	goto f
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = 0
	bN = m.G1
	bO = Fn10971(m, l3, aw, b+96, aa, b+80, l2, w, bN+21927, aa)
	a = m.M
	if bO < aa {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	goto m
F:
	bX = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bX == 0 {
		goto z
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bY == 0 {
		goto A
	}
	aF = k + 4
	if aF != 2 {
		k = aF
		l = l + 16
		goto E
	}
	goto f
B:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b2 = m.G18
	if n == b2 {
		goto p
	}
	b3 = m.G17
	if n == b3 {
		goto p
	}
	b4 = m.G5
	if n != b4 {
		goto K
	}
p:
	b5 = m.G18
	aI = base.B2i32(n == b5)
L:
	b6 = m.G5
	if o == b6 {
		goto M
	}
	if aI == 0 {
		goto N
	}
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		p = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
	p = o
	goto n
K:
	aH = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto L
	}
	c = 229
	goto a
N:
	aK = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	q = b + 111
	y = aK
O:
	b7 = m.G1
	aL = 100
	aM = base.I32_div_s(y, aL)
	aN = y - aM*aL
	aO = aN >> 31
	z = aN ^ aO - aO
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b7+736960+z<<1))))
	*(*uint16)(unsafe.Add(a, uint32(q+-3))) = uint16(b8)
	aP = q + -2
	if 198 < uint32(y+99) {
		q = aP
		y = aM
		goto O
	}
	aQ = q + -3
	b9 = base.B2i32(uint32(z) < 10)
	if uint32(z) < 10 {
		goto P
	}
	ai = aQ
Q:
	aR = b + 110 - ai
	if -1 < aK {
		A = ai
		e = aR
		goto R
	}
	if uint32(z) < 10 {
		goto S
	}
	aj = q + -4
T:
	ca = 45
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ca)
	A = aj
	e = aR + 1
R:
	if e == 1 {
		goto U
	}
	aS = 0
	if aS < e {
		goto V
	}
	B = aS
W:
	h = m.Env.PyUnicode_New(m, B, int32(127))
	a = m.M
	if h != 0 {
		goto X
	}
	c = 232
	goto a
P:
	ai = aP
	goto Q
S:
	aj = aQ
	goto T
g:
	a3 = 0
	a4 = m.Env.PyObject_Size(m, o)
	a = m.M
	if a4 == -1 {
		j = a3
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	a5 = ci + a4
	r = b + 111
	H = a5
Y:
	cj = m.G1
	a6 = 100
	a7 = base.I32_div_s(H, a6)
	a8 = H - a7*a6
	a9 = a8 >> 31
	I = a8 ^ a9 - a9
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj+736960+I<<1))))
	*(*uint16)(unsafe.Add(a, uint32(r+-3))) = uint16(ck)
	ba = r + -2
	if 198 < uint32(H+99) {
		r = ba
		H = a7
		goto Y
	}
	bb = r + -3
	cl = base.B2i32(uint32(I) < 10)
	if uint32(I) < 10 {
		goto Z
	}
	ao = bb
aa:
	bc = b + 110 - ao
	if -1 < a5 {
		J = ao
		f = bc
		goto ab
	}
	if uint32(I) < 10 {
		goto ac
	}
	ap = r + -4
ad:
	cm = 45
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cm)
	J = ap
	f = bc + 1
ab:
	if f == 1 {
		goto ae
	}
	aq = 0
	if aq < f {
		goto af
	}
	K = aq
ag:
	i = m.Env.PyUnicode_New(m, K, int32(127))
	a = m.M
	if i == 0 {
		j = aq
		goto j
	}
	L = K - f
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bd&32 == 0 {
		goto ah
	}
	if bd&64 != 0 {
		goto ai
	}
	be = 28
aj:
	N = i + be
ak:
	if L < 1 {
		goto q
	}
	if L == 0 {
		goto q
	}
	base.MemoryFill(m, N, int32(32), L)
q:
	if f < 1 {
		g = i
		goto k
	}
	bf = f & 3
	if uint32(f) < 4 {
		as = 0
		goto al
	}
	O = 0
am:
	P = N + L + O
	Q = J + O
	co = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(co)
	bg = 1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(Q+bg))))
	*(*uint8)(unsafe.Add(a, uint32(P+bg))) = uint8(cp)
	bh = 2
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(Q+bh))))
	*(*uint8)(unsafe.Add(a, uint32(P+bh))) = uint8(cq)
	bi = 3
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(Q+bi))))
	*(*uint8)(unsafe.Add(a, uint32(P+bi))) = uint8(cr)
	ar = O + 4
	if f&2147483644 != ar {
		O = ar
		goto am
	}
	if bf == 0 {
		g = i
		goto k
	}
	as = ar
al:
	at = N + (as + K - f)
	bj = bf
	au = J + as
an:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(cs)
	bk = 1
	bl = bj + -1
	if bl != 0 {
		at = at + bk
		bj = bl
		au = au + bk
		goto an
	}
	g = i
k:
	bn = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	cw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = Fn10985(m, b+96, 4, cw+cx+41, 0)
	a = m.M
	if s != 0 {
		goto ao
	}
	j = g
j:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	R = 232
	if j == 0 {
		c = R
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		c = R
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		c = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = R
	goto a
U:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	a2 = m.Env.PyUnicode_FromOrdinal(m, ch)
	a = m.M
	if a2 != 0 {
		d = a2
		goto g
	}
	c = 232
	goto a
X:
	C = B - e
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aT&32 == 0 {
		goto ap
	}
	if aT&64 != 0 {
		goto aq
	}
	aU = 28
ar:
	D = h + aU
as:
	if C < 1 {
		goto s
	}
	if C == 0 {
		goto s
	}
	base.MemoryFill(m, D, int32(32), C)
s:
	if e < 1 {
		d = h
		goto g
	}
	aV = e & 3
	if uint32(e) < 4 {
		al = 0
		goto at
	}
	E = 0
au:
	F = D + C + E
	G = A + E
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(cc)
	aW = 1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(G+aW))))
	*(*uint8)(unsafe.Add(a, uint32(F+aW))) = uint8(cd)
	aX = 2
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(G+aX))))
	*(*uint8)(unsafe.Add(a, uint32(F+aX))) = uint8(ce)
	aY = 3
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(G+aY))))
	*(*uint8)(unsafe.Add(a, uint32(F+aY))) = uint8(cf)
	ak = E + 4
	if e&2147483644 != ak {
		E = ak
		goto au
	}
	if aV == 0 {
		d = h
		goto g
	}
	al = ak
at:
	am = D + (al + B - e)
	aZ = aV
	an = A + al
av:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(cg)
	a0 = 1
	a1 = aZ + -1
	if a1 != 0 {
		am = am + a0
		aZ = a1
		an = an + a0
		goto av
	}
	d = h
	goto g
V:
	B = e
	goto W
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(h)+28))
	D = cb
	goto as
aq:
	aU = 20
	goto ar
ao:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	t = Fn10902(m, cz, b+92, -2147483647, bw)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	S = 232
	if t == 0 {
		c = S
		goto a
	}
	Fn10986(m, t, 0)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		c = S
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = S
	goto a
Z:
	ao = ba
	goto aa
ac:
	ap = bb
	goto ad
ae:
	ct = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	bm = m.Env.PyUnicode_FromOrdinal(m, ct)
	a = m.M
	if bm == 0 {
		j = a3
		goto j
	}
	g = bm
	goto k
af:
	K = f
	goto ag
ah:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+28))
	N = cn
	goto ak
ai:
	be = 20
	goto aj
}
