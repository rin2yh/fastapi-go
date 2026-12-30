//go:build !arm64 && !amd64

package p106

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p105"
	"unsafe"
)

func Fn972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 796
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27185
	bN = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto L
	}
	an = t + 6388
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	if l2 < 0 {
		goto N
	}
	ao = 2
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, t+122245, b)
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
	Fn874(m, at+753, 90, at+1234)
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
	b2 = m.G27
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
	d = Fn864(m, w, aH, aI, aJ)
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
	b9 = m.G27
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
	j = Fn864(m, y, aW, aX, aY)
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
	Fn874(m, bw+753, o, bw+1234)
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
	bE = Fn959(m, l3, l1+l2<<2, b+32, b+24, l2, L, bD+796)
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
	an = t + 6849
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
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, ax, bU)
	a = m.M
	if bV != 0 {
		goto ai
	}
	o = 96
	goto a
y:
	ay = Fn877(m, T)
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
	bY = m.G13
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aB, bZ)
	a = m.M
	if b0 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aC = Fn877(m, U)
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
	b5 = m.G13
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
	aR = Fn877(m, X)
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
	cb = m.G27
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
func Fn1229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	ci = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[9])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 13066
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27185
	bT = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto M
	}
	aJ = l + 6388
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l2 < 2 {
		goto O
	}
	aK = 4
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, l+122245, b)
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
	Fn1178(m, bH+12915, 25, bH+3178)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 13066
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 27185
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, N+122245, b+32)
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
	aM = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[10])))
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
	Fn1178(m, bl+12915, aq, bl+3178)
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
	bM = Fn1224(m, l3, l1+l2<<2, b+64, b+96, l2, T, bL+13066)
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
	aJ = l + 6849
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
	b2 = m.G28
	if aO == b2 {
		goto al
	}
	b3 = m.G29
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
	b7 = m.G28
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
	j = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[11])))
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
	b9 = m.G18
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = Fn1230(m, aZ, ca)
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[12])))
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
func Fn1468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 44337
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27185
	bZ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto E
	}
	aL = h + 6388
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 2 {
		goto G
	}
	aM = 5
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, h+122245, b)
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
	Fn1351(m, bo+44221, 227, bo+4081)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 44337
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, u+122245, b+32)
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
	b9 = m.G27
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
	aY = Fn1337(m, j, aV, aW)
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
	Fn1351(m, a3+44221, 236, a3+4081)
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
	bv = Fn1454(m, ah, b+64, H, b+124, bu+44337)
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
	by = Fn1456(m, l3, b+64, b+96, l2, o, bx+44337, 1)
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
	aL = h + 6849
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
	b5 = m.G13
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aP, b6)
	a = m.M
	if b7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aQ = Fn1354(m, X)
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
func Fn1484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	co = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 44337
	b7 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	aX = h + 6388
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
	aZ = h + 27185
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, h+122245, b)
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
	Fn1351(m, a8+44317, 552, a8+4081)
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
	Fn1351(m, bs+44317, C, bs+4081)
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
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[21])))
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
	ch = m.G27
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
	B = Fn1337(m, k, bf, bg)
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
	cb = m.G13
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
	b5 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[16])))
	af = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[22])))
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
	bI = Fn1453(m, l3, l1+l2<<2, b+64, S, b+96, l2, L, bH+44337, S)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 44337
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122704
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, o+122245, b+32)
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
	aX = h + 6849
	goto J
K:
	aY = 1
	goto L
M:
	aZ = h + 122704
	goto N
A:
	cf = m.G5
	ba = Fn1354(m, af)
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
func Fn1827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cs = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[23])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J + 122704
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, J+122245, b+16)
	a = m.M
a:
	bt = m.G1
	Fn1707(m, bt+97128, 280, bt+3009)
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
	Fn1707(m, bo+97128, v, bo+3009)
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
	ap = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 19817
	bJ = m.G4
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, ar+122409, b)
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
	bx = Fn1792(m, l3, l1+l2<<2, b+80, b+76, l2, T, bw+97689)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 122704
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, G+122245, b+48)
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
	bS = Fn1828(m, s, aD, b+108, b+100, b+104, aE)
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
	bT = m.G26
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
	b7 = m.G26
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
	cj = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[27])))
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
	p = Fn1697(m, b+80, 5, cm+cn+14, aY<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(aY)>>(uint(a1)%32))&a2|(aX<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(aX)>>(uint(a1)%32))&a2))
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
	bP = m.G29
	if az == bP {
		goto B
	}
	bQ = m.G28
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
	bM = m.G9
	bN = m.G1
	if as == bM {
		goto ae
	}
	at = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[28])))
	bO = m.G33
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
	b6 = m.G26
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
	bU = m.G24
	if aa != bU {
		goto aj
	}
	bV = m.G24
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
	bY = m.G25
	if aa == bY {
		bZ = m.G25
		b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+44))
		b1 = m.T0[b0].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		z = b1
		goto E
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[29])))
	b4 = m.Env.PyObject_Format(m, e, b3)
	a = m.M
	z = b4
	goto E
X:
	b8 = m.G24
	if ac != b8 {
		goto ak
	}
	b9 = m.G24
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
	cc = m.G25
	if ac == cc {
		cd = m.G25
		ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
		cf = m.T0[ce].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		A = cf
		goto F
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[29])))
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
func Fn2646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn2647(m, bw+92332, l3)
	a = m.M
h:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad < 1073741824 {
		goto F
	}
i:
	ak = m.G1
	Fn2452(m, ak+88822, 250, ak+2445)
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
	Fn2452(m, bk+88822, g, bk+2445)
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
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bH
	E = 253
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	t = Fn2479(m, bJ, d+24, -2147483647, N)
	a = m.M
	if t == N {
		f = b
		g = E
		goto a
	}
	al = 0
	Fn2487(m, t, al, al)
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
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[30])))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[31])))
	if aa < 1 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bx != 16 {
		goto o
	}
	ab = m.G1
	ac = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[31]))) = ac
	s = *(*int32)(unsafe.Add(a, uint32(ab+915796+ac<<2)+1460))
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
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 92332
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D + 6849
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D + 27185
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+122245, d)
	a = m.M
	goto h
b:
	bj = m.G1
	Fn2452(m, bj+88822, k, bj+2445)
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
	Fn2452(m, be+88822, bc, be+2445)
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
	ap = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[32])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[39])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[41])))
	bS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[33])))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[42])))
	v = Fn2444(m, u+768940, bQ, b, bR, bS, bT)
	a = m.M
	if v == 0 {
		f = b
		g = 256
		goto a
	}
	bU = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[43])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[32])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[33])))
	O = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[34])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[32])))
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
	F = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[35])))
	P = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[36])))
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
	b4 = m.G13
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
	aN = Fn2459(m, O)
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
	ch = m.G29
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
	cj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[40])))
	ck = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[41])))
	cl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	cm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	y = Fn2444(m, x+768956, cj, b, ck, cl, cm)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[43])))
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
func Fn2897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cg = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 96386
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 122704
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, H+122245, b)
	a = m.M
a:
	bs = m.G1
	Fn2709(m, bs+96294, 251, bs+4148)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
s:
	bG = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[46])))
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
	bM = Fn2708(m, p, bL)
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
	Fn2711(m, p, k, I, l)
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
	Fn2709(m, bo+96294, a7, bo+4148)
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
	bw = Fn2835(m, l3, l1+l2<<2, b+64, R, b+60, l2, P, bv+96386, R)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 96386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 122704
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, F+122245, b+32)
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
	Fn2709(m, av+96294, 255, av+4148)
	a = m.M
	Fn2710(m, p, b+92, b+88, b+84)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
T:
	bN = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[47])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[48])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[49])))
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
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[50])))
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
	b1 = m.G22
	if d == b1 {
		goto y
	}
	b2 = m.G21
	if d == b2 {
		goto y
	}
	b3 = m.G5
	if d != b3 {
		goto ad
	}
y:
	b4 = m.G22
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
	W = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[51])))
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aR {
		e = W
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aR + 1
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[51])))
	e = b7
d:
	b8 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[46])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[46])))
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
	Fn2711(m, p, k, I, l)
	a = m.M
	g = c
	h = Y
	goto c
}
func Fn2921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	b9 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5047
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27185
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, v+122245, b)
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
	Fn2709(m, bh+4990, 431, bh+4148)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 5047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27185
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, E+122245, b+32)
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
	aj = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[54])))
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
	Fn2709(m, a4+4990, c, a4+4148)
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
	bq = Fn2835(m, l3, Y, b+64, N, b+80, l2, u, bp+5047, N)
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
	bl = Fn2835(m, l3, Y, b+64, J, b+80, l2, u, bk+5047, J)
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
	Fn2709(m, a6+4990, a5, a6+4148)
	a = m.M
	r = 0
	goto n
q:
	a5 = 439
	goto p
M:
	bA = m.G22
	if e == bA {
		goto r
	}
	bB = m.G21
	if e == bB {
		goto r
	}
	bC = m.G5
	if e != bC {
		goto V
	}
r:
	bD = m.G22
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
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[55])))
	p = Fn2919(m, b+92, b3)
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
	b4 = m.G17
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	q = Fn2720(m, b5, b+68, -2147483647, U)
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
	Fn2757(m, q, V, V, V)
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
	bI = m.G22
	if d == bI {
		goto v
	}
	bJ = m.G21
	if d == bJ {
		goto v
	}
	bK = m.G5
	if d != bK {
		goto Z
	}
v:
	bL = m.G22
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
	bM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[56])))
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
	bO = m.G22
	if f == bO {
		goto y
	}
	bP = m.G21
	if f == bP {
		goto y
	}
	bQ = m.G5
	if f != bQ {
		goto ac
	}
y:
	bR = m.G22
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
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[57])))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bV = m.G26
	if bU == bV {
		h = x
		goto ae
	}
	aA = Fn2859(m, x, bT)
	a = m.M
	if aA == 0 {
		c = az
		goto a
	}
	h = aA
ae:
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[58])))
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
	bY = m.G17
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	n = Fn2720(m, bZ, b+68, -2147483647, aC)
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
	Fn2757(m, n, R, R, R)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if aG <= 1073741823 {
		goto ag
	}
	c = 441
	goto a
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[57])))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bH = m.G26
	if bG == bH {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
		goto s
	}
	an = Fn2859(m, w, bF)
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
	o = Fn2899(m, e, d)
	a = m.M
	if o == 0 {
		c = aK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[59])))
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
func Fn2985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br
	b8 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[62])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 72708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27185
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, t+122245, b)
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
	Fn2709(m, bo+72695, 1072, bo+4148)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 72708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27185
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, D+122245, b+32)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[63])))
	R = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[64])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[65])))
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
	bT = m.G27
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
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	ay = 0
	x = Fn2720(m, o, aw, ax, ay)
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
	aF = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[67])))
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
	Fn2709(m, a4+72695, i, a4+4148)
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
	bD = m.G21
	ai = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ai {
		goto S
	}
	bE = m.G21
	*(*int32)(unsafe.Add(a, uint32(bE))) = ai + 1
S:
	aj = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	bF = m.G5
	u = bF
	v = aj
	goto d
p:
	N = 0
	bs = m.G1
	bt = Fn2835(m, l3, l1+l2<<2, b+64, N, b+96, l2, J, bs+72708, N)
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
	bw = m.G21
	ad = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ad {
		goto W
	}
	bx = m.G21
	*(*int32)(unsafe.Add(a, uint32(bx))) = ad + 1
W:
	ae = m.G21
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
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, an, bM)
	a = m.M
	if bN == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ao = Fn2728(m, R)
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
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[69])))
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
	k = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[70])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[71])))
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
func Fn3489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	br = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	cl = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[73])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 71305
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27185
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, w+122245, b)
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
	Fn3370(m, bp+71288, 284, bp+3301)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 71305
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27185
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, F+122245, b+32)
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
	al = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[74])))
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
	Fn3370(m, bf+71288, h, bf+3301)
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
	by = Fn3462(m, l3, ab, b+56, b+72, l2, v, bx+71305)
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
	bt = Fn3462(m, l3, ab, b+56, b+72, l2, v, bs+71305)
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
	bI = m.G22
	if e == bI {
		goto q
	}
	bJ = m.G21
	if e == bJ {
		goto q
	}
	bK = m.G5
	if e != bK {
		goto V
	}
q:
	bL = m.G22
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
	as = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[74])))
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
	aU = Fn3490(m, p, i)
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
	aI = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[75])))
	if i == aI {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bZ = m.G24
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
	aL = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[74])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[76])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[77])))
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
	bS = m.G22
	if c == bS {
		goto y
	}
	bT = m.G21
	if c == bT {
		goto y
	}
	bU = m.G5
	if c != bU {
		goto aj
	}
y:
	bV = m.G22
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
	b1 = m.G25
	if aJ == b1 {
		cm = *(*float64)(unsafe.Add(a, uint32(i)+8))
		R = base.F64_ne(cm, float64(0))
		goto w
	}
	b2 = m.Env.PyObject_RichCompare(m, i, aI, int32(3))
	a = m.M
	aK = Fn3472(m, b2)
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
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[78])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[79])))
	j = Fn3367(m, cc)
	a = m.M
	if j == 0 {
		k = c
		l = S
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ce = m.G27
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
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cg
	s = Fn3379(m, r, a1, a2)
	a = m.M
	Fn3355(m, V)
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
	Fn3418(m, s, W, W, W)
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
func Fn3623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b2 = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D + 43079
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D + 122704
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+122245, b+16)
	a = m.M
b:
	bg = m.G1
	Fn3370(m, bg+43061, 1534, bg+3301)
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
	Fn3370(m, bb+43061, g, bb+3301)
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
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[82])))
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
	bk = Fn3462(m, l3, l1+l2<<2, b+88, b+72, l2, P, bj+43079)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B + 43079
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B + 122704
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, B+122245, b+48)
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
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[79])))
	h = Fn3367(m, bx)
	a = m.M
	if h != 0 {
		goto H
	}
	an = m.G1
	Fn3370(m, an+43061, 1536, an+3301)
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
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[82])))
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
	Fn3624(m)
	a = m.M
r:
	Fn3355(m, i)
	a = m.M
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	bR = m.G18
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = Fn3369(m, H, bS)
	a = m.M
	if bT != 0 {
		goto Q
	}
	f = 1539
c:
	Fn3372(m, H, s, r, t)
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
	bz = m.G27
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
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	q = Fn3379(m, u, as, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	Fn3355(m, S)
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
	Fn3418(m, q, G, G, G)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[84])))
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
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, bN+35994, b)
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
	bK = m.G28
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
	Fn3370(m, Y+43061, 1539, Y+3301)
	a = m.M
	Fn3371(m, H, b+76, b+84, b+80)
	a = m.M
	v = 1541
	bU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[79])))
	j = Fn3367(m, bU)
	a = m.M
	if j == 0 {
		f = v
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bW = m.G27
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
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bY
	x = Fn3379(m, w, aU, aV)
	a = m.M
	Fn3355(m, ab)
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
	Fn3418(m, x, ac, ac, ac)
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
func Fn3647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cR = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 5442
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 122704
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, K+122245, b)
	a = m.M
a:
	bL = m.G1
	Fn3370(m, bL+5424, 1656, bL+3301)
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
	Fn3355(m, t)
	a = m.M
	Fn3355(m, s)
	a = m.M
	Fn3355(m, w)
	a = m.M
	Fn3355(m, z)
	a = m.M
	bA = m.G1
	Fn3370(m, bA+5424, x, bA+3301)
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
	ai = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[86])))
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
	bP = Fn3462(m, l3, l1+l2<<2, b+56, b+52, l2, Q, bO+5442)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 5442
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 122704
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, I+122245, b+32)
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
	au = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[86])))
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
	b1 = m.G28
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
	b6 = Fn3583(m, h)
	a = m.M
	g = b6
	goto n
V:
	b5 = Fn3582(m, h)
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
	aE = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[86])))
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
	cc = m.G28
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
	ch = Fn3583(m, i)
	a = m.M
	e = ch
	goto r
ad:
	cg = Fn3582(m, i)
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
	cn = m.G28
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
	cs = Fn3583(m, j)
	a = m.M
	c = cs
	goto u
ah:
	cr = Fn3582(m, j)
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
	aM = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[87])))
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
	cy = m.G29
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
	cA = m.G10
	if g == aZ {
		bw = cz + 61584
		bx = 0
		by = aZ
		bz = cA
		goto s
	}
	cB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cC = m.G9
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
	cG = m.Env.Py_EnterRecursiveCall(m, cF+12537)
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
	cI = m.G16
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ != 0 {
		goto t
	}
	bw = cH + 50997
	bx = l
	by = g
	bz = cI
	goto s
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	cD = m.G9
	a3 = Fn3379(m, cD, b+60, -2147483647)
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
	cL = m.G28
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
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[84])))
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
func Fn7319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	b9 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[89])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27185
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, y+122245, b)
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
	Fn7159(m, a5+98786, 252, a5+2508)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27185
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, C+122245, b+32)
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
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[90])))
	N = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[91])))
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
	Fn7159(m, aW+98786, 253, aW+2508)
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
	be = Fn7287(m, l3, Y, b+56, b+72, l2, x, bd+99132)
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
	a9 = Fn7287(m, l3, Y, b+56, b+72, l2, x, a8+99132)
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
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ak, bn)
	a = m.M
	if bo == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	al = Fn7164(m, N)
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
	ap = m.G21
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		f = ap
		goto e
	}
	ar = m.G21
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[92])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[92])))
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
	bt = m.G25
	if p != bt {
		goto T
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G25
	if az != bu {
		goto U
	}
	ca = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cb = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bv = m.G22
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
	b5 = m.G21
	l = b5
	goto m
o:
	b4 = m.G22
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
	bJ = m.G26
	if p != bJ {
		goto X
	}
	bK = m.G22
	if d == c {
		e = bK
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G26
	if bL != bM {
		goto c
	}
	bN = m.G21
	bO = m.G22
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
	bI = m.G21
	e = bI
	goto a
T:
	bz = m.G24
	if p != bz {
		goto W
	}
	bA = m.G22
	if d == c {
		e = bA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G24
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
	bC = m.G22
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
	bw = m.G24
	if az != bw {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(P) {
		goto ae
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = m.G22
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
	bF = m.G25
	if aB != bF {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(V) {
		goto ag
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bH = m.G22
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
	bQ = m.G30
	if p != bQ {
		goto ai
	}
	bR = m.G22
	if d == c {
		e = bR
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = m.G30
	if aK != bS {
		goto aj
	}
	bT = Fn7320(m, d, c)
	a = m.M
	e = bT
	goto a
Y:
	aJ = bO
	goto Z
ai:
	bW = m.G31
	if p != bW {
		goto c
	}
	bX = m.G22
	if d == c {
		e = bX
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G31
	if aL != bY {
		goto ak
	}
	bZ = Fn7322(m, d, c)
	a = m.M
	e = bZ
	goto a
aj:
	bU = m.G31
	if aK != bU {
		goto c
	}
	bV = Fn7321(m, d, c)
	a = m.M
	e = bV
	goto a
ak:
	b0 = m.G30
	if aL != b0 {
		goto c
	}
	b1 = Fn7323(m, d, c)
	a = m.M
	e = b1
	goto a
}
func Fn7747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	base.MemoryCopy(m, b+64, a6+843712, int32(144))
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
	bb = Fn7689(m, ac, ah, ah, b+348, ba+69320)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 69320
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, aU+107563, b+48)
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
	Fn7562(m, aZ+69279, 1205, aZ+2283)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 69320
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + 27185
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, e+122245, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 69320
	bT = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bT
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, W+107563, b)
	a = m.M
	goto a
h:
	al = 0
	bd = m.G1
	be = Fn7691(m, l3, b+64, b+208, al, d, bd+69320, 1)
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
func Fn8495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, aa, bb, y, ab, J, ac, K, ad, bc, bd, L, ae, N, af int32
	var z, be, bf, bg, bh, bi, ag, O, P, ah, bj, ai, aj, Q, j, k int32
	var bk, bl, bm, bn, ak, bo, al, l, f, bp, am, bq, br, h, R, an int32
	var bs, ao, bt, ap, bu, bv, n, aq, ar, as, at, bw, A, au, bx, av int32
	var by, aw, bz, bA, d, B, bB, ax, bC, ay, bD, bE, c, s, bF, az int32
	var bG, bH, bI, S, bJ, bK, bL, aA, bM, bN, bO, bP, aB, bQ, t, T int32
	var bR, aC, U, aD, aE, aF, aG, u, bS, aH, V, W, X, bT, bU, Y int32
	var aI, bV, Z, bW, bX, bY, aJ, bZ, b0, b1, b2, b3, b4, aK, b5, b6 int32
	var b7, aL, b8, b9, aM, ca, cb, cc, cd, ce, cf, aN, cg, ch, ci, cj int32
	var ck, cl, aO, cm, v, cn, aP, aQ, co, cp, g, aR, e, aS, aT, aU int32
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
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	ct = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[95])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 103703
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27185
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+122245, b)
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
	Fn8389(m, a9+103652, 287, a9+1881)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 103703
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27185
	cq = m.G10
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, G+122245, b+32)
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
	al = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[96])))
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
	an = 288
	if h == R {
		aW = an
		goto q
	}
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[96])))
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
	Fn8367(m, D)
	a = m.M
	Fn8367(m, C)
	a = m.M
	aZ = m.G1
	Fn8389(m, aZ+103652, E, aZ+1881)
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
	bi = Fn8446(m, l3, ab, b+56, b+72, l2, y, bh+103703)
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
	bd = Fn8446(m, l3, ab, b+56, b+72, l2, y, bc+103703)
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
	A = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[97])))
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
	av = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[98])))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aw == 0 {
		goto S
	}
	bz = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	d = bz
T:
	B = 290
	if d == 0 {
		aW = B
		goto q
	}
	bB = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[98])))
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
	bF = m.G25
	if s != bF {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = m.G25
	if az != bG {
		goto X
	}
	cu = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bH = m.G22
	if base.F64_le(cv, cu) == 0 {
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
	cp = m.G21
	g = cp
	goto e
y:
	co = m.G22
	if aQ < 1 {
		g = co
		goto e
	}
	goto x
n:
	cn = m.G22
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
c:
	cm = m.G21
	e = cm
	goto a
b:
	aO = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	if aO == 0 {
		C = d
		D = c
		E = B
		goto k
	}
	e = aO
	goto a
W:
	bO = m.G24
	if s != bO {
		goto aa
	}
	bP = m.G22
	if d == c {
		e = bP
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G24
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
	bS = m.G22
	if u == 0 {
		g = bS
		goto e
	}
	if u == 1 {
		goto ae
	}
	aH = u<<2 + 8
	V = u
	W = d + aH
	X = c + aH
af:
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
		goto af
	}
	v = Y
	goto n
X:
	bI = m.G24
	if az != bI {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(S) {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = m.G22
	if base.F64_le(q, base.F64_convert_i32_s(bJ*(1-S&3))) == 0 {
		goto c
	}
	e = bK
	goto a
ag:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto ah
	}
	bL = m.G22
	if base.F64_le(q, float64(0)) == 0 {
		goto c
	}
	e = bL
	goto a
ah:
	aA = S & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto ai
	}
	if 1 < uint32(aA) {
		goto c
	}
	bM = m.G22
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto b
	}
	e = bM
	goto a
ai:
	bN = m.G22
	if aA == 0 {
		e = bN
		goto a
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto b
ae:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = ck - cl
	goto n
aa:
	b1 = m.G26
	if s != b1 {
		goto aj
	}
	b2 = m.G22
	if d == c {
		e = b2
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = m.G26
	if b3 != b4 {
		goto b
	}
	aK = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aK != -1 {
		goto ak
	}
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 != 0 {
		C = d
		D = c
		E = B
		goto k
	}
ak:
	b6 = m.G21
	b7 = m.G22
	if aK < 1 {
		goto al
	}
	aL = b6
am:
	e = aL
	goto a
ab:
	bV = m.G25
	if aB != bV {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Z) {
		goto an
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bX = m.G22
	if base.F64_ge(r, base.F64_convert_i32_s(bW*(1-Z&3))) != 0 {
		e = bX
		goto a
	}
	goto c
ac:
	bR = m.G22
	aC = 3
	U = t & aC
	aD = T & aC
	if uint32(aD) < uint32(U) {
		g = bR
		goto e
	}
	if uint32(U) < uint32(aD) {
		goto x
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
	bY = m.G22
	if base.F64_ge(r, float64(0)) == 0 {
		goto c
	}
	e = bY
	goto a
ao:
	aJ = Z & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto ap
	}
	bZ = m.G22
	if 1 < uint32(aJ) {
		e = bZ
		goto a
	}
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto b
ap:
	if aJ == 0 {
		goto c
	}
	b0 = m.G22
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = b0
	goto a
aj:
	b8 = m.G30
	if s != b8 {
		goto aq
	}
	b9 = m.G22
	if d == c {
		e = b9
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G30
	if aM != ca {
		goto ar
	}
	cb = Fn8496(m, d, c)
	a = m.M
	e = cb
	goto a
al:
	aL = b7
	goto am
aq:
	ce = m.G31
	if s != ce {
		goto b
	}
	cf = m.G22
	if d == c {
		e = cf
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G31
	if aN != cg {
		goto as
	}
	ch = Fn8498(m, d, c)
	a = m.M
	e = ch
	goto a
ar:
	cc = m.G31
	if aM != cc {
		goto b
	}
	cd = Fn8497(m, d, c)
	a = m.M
	e = cd
	goto a
as:
	ci = m.G30
	if aN != ci {
		goto b
	}
	cj = Fn8499(m, d, c)
	a = m.M
	e = cj
	goto a
Y:
	aP = 0 - v
	goto Z
}
func Fn8500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	ct = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[95])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 103773
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27185
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+122245, b)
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
	Fn8389(m, a9+103722, 292, a9+1881)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 103773
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27185
	cq = m.G10
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, G+122245, b+32)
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
	al = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[96])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[96])))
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
	Fn8367(m, D)
	a = m.M
	Fn8367(m, C)
	a = m.M
	aZ = m.G1
	Fn8389(m, aZ+103722, E, aZ+1881)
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
	bi = Fn8446(m, l3, ab, b+56, b+72, l2, y, bh+103773)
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
	bd = Fn8446(m, l3, ab, b+56, b+72, l2, y, bc+103773)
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
	A = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[97])))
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
	av = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[98])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[98])))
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
	bF = m.G25
	if s != bF {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = m.G25
	if az != bG {
		goto X
	}
	cu = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bH = m.G22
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
	cp = m.G21
	g = cp
	goto e
y:
	co = m.G22
	if -1 < aQ {
		g = co
		goto e
	}
	goto x
n:
	cn = m.G22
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
	b2 = m.G26
	if s != b2 {
		goto ac
	}
	b3 = m.G22
	if d == c {
		e = b3
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G26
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
	b7 = m.G21
	b8 = m.G22
	if -1 < aK {
		goto ae
	}
	aL = b7
af:
	e = aL
	goto a
c:
	b1 = m.G21
	e = b1
	goto a
W:
	bO = m.G24
	if s != bO {
		goto ab
	}
	bP = m.G22
	if d == c {
		e = bP
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G24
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
	bS = m.G22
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
	bI = m.G24
	if az != bI {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(S) {
		goto ak
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = m.G22
	if base.F64_ge(q, base.F64_convert_i32_s(bJ*(1-S&3))) == 0 {
		goto c
	}
	e = bK
	goto a
ak:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto al
	}
	bL = m.G22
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
	bM = m.G22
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
	bN = m.G22
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = bN
	goto a
ag:
	bV = m.G25
	if aB != bV {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Z) {
		goto an
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bX = m.G22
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
	bR = m.G22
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
	bY = m.G22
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
	bZ = m.G22
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		e = bZ
		goto a
	}
	goto b
ap:
	b0 = m.G22
	if aJ == 0 {
		e = b0
		goto a
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	goto c
ac:
	b9 = m.G30
	if s != b9 {
		goto aq
	}
	ca = m.G22
	if d == c {
		e = ca
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G30
	if aM != cb {
		goto ar
	}
	cc = Fn8501(m, d, c)
	a = m.M
	e = cc
	goto a
ae:
	aL = b8
	goto af
aq:
	cf = m.G31
	if s != cf {
		goto b
	}
	cg = m.G22
	if d == c {
		e = cg
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = m.G31
	if aN != ch {
		goto as
	}
	ci = Fn8503(m, d, c)
	a = m.M
	e = ci
	goto a
ar:
	cd = m.G31
	if aM != cd {
		goto b
	}
	ce = Fn8502(m, d, c)
	a = m.M
	e = ce
	goto a
as:
	cj = m.G30
	if aN != cj {
		goto b
	}
	ck = Fn8504(m, d, c)
	a = m.M
	e = ck
	goto a
Y:
	aP = 0 - v
	goto Z
}
func Fn8510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	br = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	b7 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 51605
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 27185
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, x+122245, b+48)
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
	Fn8389(m, bp+51549, 358, bp+1881)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E + 51605
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E + 27185
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, E+122245, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 66233
	bE = m.G11
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, ak+61685, b)
	a = m.M
	s = c
	t = 359
f:
	bf = m.G1
	Fn8389(m, bf+51549, t, bf+1881)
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
	by = Fn8446(m, l3, Z, b+104, b+120, l2, w, bx+51605)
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
	bt = Fn8446(m, l3, Z, b+104, b+120, l2, w, bs+51605)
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
	bb = 359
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
	Fn8389(m, be+51549, bb, be+1881)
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
	bH = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[101])))
	Q = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[102])))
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
	bb = 361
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
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, at, bK)
	a = m.M
	if bL != 0 {
		goto Z
	}
	s = c
	t = 361
	goto f
t:
	au = Fn8392(m, Q)
	a = m.M
	if au != 0 {
		h = au
		goto s
	}
	s = c
	t = 361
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
	bQ = m.G27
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
	o = Fn8382(m, r, aI, aH)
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
	t = 363
	goto f
aa:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G26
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
	t = 362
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 66233
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aN+61685, b+16)
	a = m.M
	a2 = 0
al:
	a3 = 364
	a4 = a2
am:
	a5 = m.G1
	Fn8389(m, a5+51549, a3, a5+1881)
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
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[103])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[98])))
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
	a3 = 365
	a4 = e
	goto am
ap:
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY + 66233
	b0 = m.G11
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, aY+61685, b+32)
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
	Fn8389(m, a1+51549, 364, a1+1881)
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
func Fn8532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	br = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	b7 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 51605
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 27185
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, x+122245, b+48)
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
	Fn8389(m, bp+51475, 576, bp+1881)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E + 51605
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E + 27185
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, E+122245, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 66233
	bE = m.G11
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, ak+61685, b)
	a = m.M
	s = c
	t = 577
f:
	bf = m.G1
	Fn8389(m, bf+51475, t, bf+1881)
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
	by = Fn8446(m, l3, Z, b+104, b+120, l2, w, bx+51605)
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
	bt = Fn8446(m, l3, Z, b+104, b+120, l2, w, bs+51605)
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
	Fn8389(m, be+51475, bb, be+1881)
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
	bH = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[101])))
	Q = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[104])))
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
	bJ = m.G13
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
	au = Fn8392(m, Q)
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
	bQ = m.G27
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
	o = Fn8382(m, r, aI, aH)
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
	bN = m.G26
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 66233
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aN+61685, b+16)
	a = m.M
	a2 = 0
al:
	a3 = 582
	a4 = a2
am:
	a5 = m.G1
	Fn8389(m, a5+51475, a3, a5+1881)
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
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[103])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[98])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY + 66233
	b0 = m.G11
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, aY+61685, b+32)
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
	Fn8389(m, a1+51475, 582, a1+1881)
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
func Fn9677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	b9 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[106])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27185
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, y+122245, b)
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
	Fn9512(m, a5+98814, 201, a5+2533)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27185
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, C+122245, b+32)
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
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[107])))
	N = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[108])))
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
	Fn9512(m, aW+98814, 202, aW+2533)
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
	be = Fn9645(m, l3, Y, b+56, b+72, l2, x, bd+99132)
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
	a9 = Fn9645(m, l3, Y, b+56, b+72, l2, x, a8+99132)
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
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ak, bn)
	a = m.M
	if bo == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	al = Fn9515(m, N)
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
	ap = m.G21
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		f = ap
		goto e
	}
	ar = m.G21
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[109])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[109])))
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
	bt = m.G25
	if p != bt {
		goto T
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G25
	if az != bu {
		goto U
	}
	ca = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cb = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bv = m.G22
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
	b5 = m.G21
	l = b5
	goto m
o:
	b4 = m.G22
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
	bJ = m.G26
	if p != bJ {
		goto X
	}
	bK = m.G22
	if d == c {
		e = bK
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G26
	if bL != bM {
		goto c
	}
	bN = m.G21
	bO = m.G22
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
	bI = m.G21
	e = bI
	goto a
T:
	bz = m.G24
	if p != bz {
		goto W
	}
	bA = m.G22
	if d == c {
		e = bA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G24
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
	bC = m.G22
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
	bw = m.G24
	if az != bw {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(P) {
		goto ae
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = m.G22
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
	bF = m.G25
	if aB != bF {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(V) {
		goto ag
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bH = m.G22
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
	bQ = m.G30
	if p != bQ {
		goto ai
	}
	bR = m.G22
	if d == c {
		e = bR
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = m.G30
	if aK != bS {
		goto aj
	}
	bT = Fn9678(m, d, c)
	a = m.M
	e = bT
	goto a
Y:
	aJ = bO
	goto Z
ai:
	bW = m.G31
	if p != bW {
		goto c
	}
	bX = m.G22
	if d == c {
		e = bX
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G31
	if aL != bY {
		goto ak
	}
	bZ = Fn9680(m, d, c)
	a = m.M
	e = bZ
	goto a
aj:
	bU = m.G31
	if aK != bU {
		goto c
	}
	bV = Fn9679(m, d, c)
	a = m.M
	e = bV
	goto a
ak:
	b0 = m.G30
	if aL != b0 {
		goto c
	}
	b1 = Fn9681(m, d, c)
	a = m.M
	e = b1
	goto a
}
func Fn10247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	cD = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 21568
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 27185
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, x+122245, b+16)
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
	Fn10133(m, bK+21496, 227, bK+2413)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 21568
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 27185
	cA = m.G10
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, V+122245, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 21485
	bZ = m.G11
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, aG+61685, b)
	a = m.M
	c = 229
a:
	bB = m.G1
	Fn10133(m, bB+21496, c, bB+2413)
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
	bT = Fn10199(m, l3, aw, b+96, ad, b+80, l2, w, bS+21568, ad)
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
	bO = Fn10199(m, l3, aw, b+96, aa, b+80, l2, w, bN+21568, aa)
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
	b2 = m.G22
	if n == b2 {
		goto p
	}
	b3 = m.G21
	if n == b3 {
		goto p
	}
	b4 = m.G5
	if n != b4 {
		goto K
	}
p:
	b5 = m.G22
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
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b7+683104+z<<1))))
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
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj+683104+I<<1))))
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
	cu = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	cw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = Fn10213(m, b+96, 4, cw+cx+41, 0)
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
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	t = Fn10130(m, cz, b+92, -2147483647, bw)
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
	Fn10214(m, t, 0)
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
func Fn10248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	ch = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 21345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27185
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+122245, b+32)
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
	Fn10133(m, bm+21273, 234, bm+2413)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G + 21345
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G + 27185
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, G+122245, b+64)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 21260
	bC = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, aj+61685, b)
	a = m.M
F:
	bc = 236
G:
	bd = m.G1
	Fn10133(m, bd+21273, bc, bd+2413)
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
	bv = Fn10199(m, l3, Z, b+112, P, b+96, l2, z, bu+21345, P)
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
	bq = Fn10199(m, l3, Z, b+112, L, b+96, l2, z, bp+21345, L)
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
	bF = m.G22
	if o == bF {
		goto p
	}
	bG = m.G21
	if o == bG {
		goto p
	}
	bH = m.G5
	if o != bH {
		goto P
	}
p:
	bI = m.G22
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
	U = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[114])))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		j = U
		goto q
	}
	ar = aq
	as = U
	at = ap + 998968
U:
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	bL = *(*int32)(unsafe.Add(a, uint32(at)))
	j = bL
q:
	au = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[115])))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[116])))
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
	bS = m.Env.PyErr_Format(m, bR, bP+70190, b+16)
	a = m.M
	h = ax
	c = aw
a:
	a7 = m.G1
	Fn10133(m, a7+21273, h, a7+2413)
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
	T = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[117])))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741824 <= ao {
		j = T
		goto q
	}
	ar = ao
	as = T
	at = an + 998268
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
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[118])))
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
	B = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[119])))
	W = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[120])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[121])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[122])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[122])))
	f = b7
ae:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
af:
	aM = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[124])))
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
	u = Fn10213(m, b+112, 4, ca+cb+29, aO<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(aO)>>(uint(aR)%32))&aS|(aN<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(aN)>>(uint(aR)%32))&aS))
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
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	v = Fn10130(m, cd, b+108, -2147483647, aX)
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
	Fn10214(m, v, 0)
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
func Fn10580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, af, b, ag, u, v, C, ah, ai, e, o, aj, ak, al, p, D int32
	var d, E, q, F, am, G, H, j, an, r, ao, ap, aq, I, J, ar int32
	var K, L, N, O, P, f, Q, as, k, at, au, av, aw, ax, c, R int32
	var S, ay, az, w, aA, aB, aC, l, T, x, U, V, aD, aE, aF, g int32
	var W, X, aG, aH, s, Y, Z, t, y, z, aa, A, ab, h, i, ac int32
	var ad, n int32
	var aI, ae int64
	_, _, _, _ = al, an, aq, aE
	B = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	ag = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == B {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 17660
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 122704
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, r+122245, b)
	a = m.M
a:
	P = m.G1
	Fn10462(m, P+17633, 82, P+1578)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		n = i
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn10442(m, y)
	a = m.M
	Fn10442(m, z)
	a = m.M
	aa = m.G1
	Fn10462(m, aa+17633, 83, aa+1578)
	a = m.M
	A = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == A {
		n = A
		goto b
	}
	h = ab
	i = A
	goto c
d:
	y = 0
	z = t
	goto e
p:
	aD = m.G5
	aE = Fn10481(m, c, aD, b+64)
	a = m.M
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aF)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	y = c
	z = 0
	goto e
f:
	T = m.G1
	Fn10462(m, T+32617, 83, T+1578)
	a = m.M
	x = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		t = x
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		t = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = x
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
r:
	as = m.G2
	k = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132])))
	c = Fn10582(m, at, as+5745, au, f, av, aw, ax)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(az)
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	if ay == w {
		goto p
	}
	aA = m.G1
	aB = m.G17
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+54409)
	a = m.M
	y = c
	z = w
	goto e
l:
	ar = *(*int32)(unsafe.Add(a, uint32(q)+152))
	K = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if K != 0 {
		f = K
		goto j
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		l = L
		goto f
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	l = O
	goto f
s:
	if e == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	E = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[126])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[127])))
	if F < 1 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if am != 16 {
		goto l
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[127]))) = H
	j = *(*int32)(unsafe.Add(a, uint32(G+1000884+H<<2)+964))
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(j))) = ae
	an = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
	goto j
h:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	ah = m.G1
	ai = Fn10563(m, l3, l1+l2<<2, b+64, b+76, l2, u, ah+17660)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto s
	}
	if l2 != 0 {
		d = e
		goto g
	}
	if e != 0 {
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 17660
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122704
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+122245, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[133])))
	s = m.Env.PyUnicode_Join(m, aH, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		h = d
		i = s
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		h = d
		i = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = s
	goto c
}
func Fn10588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 115234
	bM = m.G41
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, aq+8717, b)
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
	Fn10584(m)
	a = m.M
	Fn10462(m, bI+35496, 94, bI+1578)
	a = m.M
	E = ao
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10476(m, l0)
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
	m.Env.PyErr_SetString(m, b2, b0+48271)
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
	cq = m.G26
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar + 19817
		bQ = m.G4
		bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
		bS = m.Env.PyErr_Format(m, bR, ar+122409, b+16)
		a = m.M
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = m.G9
	bU = m.G1
	if as == bT {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[134])))
	bV = m.G33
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
	bW = m.G29
	if ax == bW {
		goto x
	}
	bX = m.G28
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
	Fn10442(m, l)
	a = m.M
	Fn10442(m, al)
	a = m.M
	Fn10442(m, ak)
	a = m.M
	Fn10442(m, am)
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
	b6 = m.G29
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
	cb = Fn10589(m)
	a = m.M
	aK = 0
	aL = cb
	goto M
C:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
	d = ac
	goto f
V:
	b8 = m.G28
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
	Fn10590(m, d)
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
	cf = Fn10589(m)
	a = m.M
	if cf != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = m.G1
	if q != 0 {
		goto ac
	}
	aY = 27185
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + aY
	cg = m.G17
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, aX+52540, b+32)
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
	ck = m.G17
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, cj+122329, b+48)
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
	aY = 122704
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
	cn = m.G18
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = Fn10489(m, a2, co)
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
	cD = m.G26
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
	cs = m.G24
	if ag == cs {
		ct = m.G24
		cu = *(*int32)(unsafe.Add(a, uint32(ct)+44))
		cv = m.T0[cu].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		C = cv
		goto o
	}
	cw = m.G25
	if ag == cw {
		cx = m.G25
		cy = *(*int32)(unsafe.Add(a, uint32(cx)+44))
		cz = m.T0[cy].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		C = cz
		goto o
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[135])))
	cC = m.Env.PyObject_Format(m, r, cB)
	a = m.M
	C = cC
	goto o
F:
	bi = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[137])))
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
	t = Fn10578(m, b+64, 4, cS+cT+3, bk<<(uint(bl)%32)>>(uint(bm)%32)+int32(uint32(bk)>>(uint(bn)%32))&bo|(bj<<(uint(bl)%32)>>(uint(bm)%32)+int32(uint32(bj)>>(uint(bn)%32))&bo))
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
	cF = m.G24
	if ah == cF {
		cG = m.G24
		cH = *(*int32)(unsafe.Add(a, uint32(cG)+44))
		cI = m.T0[cH].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		D = cI
		goto r
	}
	cJ = m.G25
	if ah == cJ {
		cK = m.G25
		cL = *(*int32)(unsafe.Add(a, uint32(cK)+44))
		cM = m.T0[cL].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		D = cM
		goto r
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[135])))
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
func Fn11332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, bs, b, d, aa, ab, P, Q, ac, bt, bu, ad, bv, ae, bw, af int32
	var R, ag, x, ah, S, bx, y, by, bz, bA, z, ai, aj, T, ak, bB int32
	var al, bC, bD, A, am, bE, U, V, an, e, bF, bG, i, bH, bI, g int32
	var s, ao, ap, bJ, aq, bK, ar, bL, B, bM, bN, bO, bP, h, bQ, as int32
	var bR, at, bS, bT, c, au, av, aw, bU, k, ax, bV, bW, j, ay, az int32
	var aA, aB, aC, W, f, aD, aE, aF, aG, bX, bY, bZ, X, b0, b1, b2 int32
	var b3, b4, b5, aH, aI, b6, b7, Y, Z, aJ, aK, aL, aM, t, p, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, u, C int32
	var D, E, a2, a3, F, G, H, a4, a5, l, n, o, a6, a7, a8, a9 int32
	var q, ba, I, bb, bc, r, J, bd, be, K, bf, bg, L, bh, bi, bj int32
	var bk, N, bl, bm, O, bn, bo, bp, bq, br, v int32
	var b8, b9 int64
	_, _ = bA, bO
	w = 0
	bs = m.G0
	b = bs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == w {
		v = w
		goto b
	}
	aa = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 46838
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 122704
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, B+122245, b)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	if bm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	br = m.G1
	Fn11121(m, br+46811, 691, br+2982)
	a = m.M
	v = w
b:
	m.G0 = b + 96
	return v
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bj {
		v = r
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		v = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = r
	goto b
t:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		r = I
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		r = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = I
	goto d
a:
	ba = m.G1
	Fn11121(m, ba+46811, q, ba+2982)
	a = m.M
	I = 0
	goto t
e:
	if l == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if n == 0 {
		q = o
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		q = o
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		q = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	q = o
	goto a
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		l = F
		n = G
		o = H
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		l = F
		n = G
		o = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = F
	n = G
	o = H
	goto e
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto v
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	if c == 0 {
		l = C
		n = D
		o = E
		goto e
	}
	F = C
	G = D
	H = E
	goto u
w:
	r = 0
	goto d
K:
	a1 = m.G1
	Fn11121(m, a1+46811, 695, a1+2982)
	a = m.M
	goto w
L:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	a0 = m.G1
	Fn11121(m, a0+46811, 695, a0+2982)
	a = m.M
	goto w
y:
	if h != 0 {
		goto M
	}
	q = 697
	goto a
N:
	bP = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	h = bP
	goto y
n:
	an = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[141])))
	i = Fn11104(m, bG, b+64, 1)
	a = m.M
	if i == 0 {
		goto K
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[140])))
	g = Fn11105(m, i, bI)
	a = m.M
	if g == 0 {
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	if s == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto z
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	bJ = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[142])))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ar == 0 {
		goto N
	}
	bL = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	h = bL
	goto y
q:
	if l2 != 1 {
		goto J
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	bB = m.G22
	al = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < al {
		goto P
	}
	bC = m.G22
	*(*int32)(unsafe.Add(a, uint32(bC))) = al + 1
P:
	bD = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	A = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = am + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	bE = m.G22
	U = A
	V = bE
	goto n
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
r:
	bt = m.G1
	bu = Fn11252(m, l3, l1+l2<<2, b+64, d, b+80, l2, P, bt+46838, 1)
	a = m.M
	if bu < 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad != 0 {
		R = ad
		goto R
	}
	bv = m.G22
	ae = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ae {
		goto S
	}
	bw = m.G22
	*(*int32)(unsafe.Add(a, uint32(bw))) = ae + 1
S:
	af = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	R = af
R:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag != 0 {
		S = ag
		goto T
	}
	x = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	S = x
T:
	if l2 != 0 {
		U = S
		V = R
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bx != 0 {
		U = S
		V = R
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 46838
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 122704
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, y+122245, b+32)
	a = m.M
	goto f
I:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	goto r
M:
	bQ = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[143])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if at == 0 {
		goto W
	}
	bS = m.T0[at].(func(*base.Module, int32, int32) int32)(m, h, as)
	a = m.M
	c = bS
X:
	if c != 0 {
		goto Y
	}
	aD = h
	aE = 697
Z:
	aF = 0
	u = aD
	C = aF
	D = aF
	E = aE
	goto m
W:
	bT = m.Env.PyObject_GetAttr(m, h, as)
	a = m.M
	c = bT
	goto X
aa:
	aG = 0
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[144])))
	bZ = m.Env.PyDict_SetItem(m, f, bY, g)
	a = m.M
	if aG <= bZ {
		goto ab
	}
	u = j
	C = f
	D = aG
	E = W
	goto m
Y:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bU = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[145])))
	if k == 0 {
		aC = e
		goto ad
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ax + 1
ae:
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[146])))
	j = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483647), k)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto C
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if j != 0 {
		goto af
	}
	aC = 0
ad:
	F = aC
	G = 0
	H = 698
	goto u
af:
	W = 698
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aa
	}
	aD = j
	aE = W
	goto Z
ab:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(X)+84))
	b1 = m.G33
	if X == b1 {
		goto D
	}
	if b0&536870912 != 0 {
		goto D
	}
	b2 = m.G33
	b3 = m.Env.PyType_IsSubtype(m, X, b2)
	a = m.M
	if b3 == 0 {
		goto ag
	}
D:
	b4 = Fn11321(m, f, d)
	a = m.M
	aH = b4
ah:
	aI = 0
	if aI <= aH {
		goto ai
	}
	u = j
	C = aI
	D = f
	E = W
	goto m
ag:
	b5 = Fn11322(m, f, d)
	a = m.M
	aH = b5
	goto ah
ai:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = m.G27
	if b6 == b7 {
		goto aj
	}
	t = c
	p = 0
	aN = b + 68
	aO = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aP = m.Env.PyObject_VectorcallDict(m, t, aN, aO, f)
	a = m.M
	if p == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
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
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	if aP != 0 {
		I = aP
		goto t
	}
	q = 697
	goto a
aj:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aJ + 1
al:
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aK + 1
am:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto H
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	t = Y
	p = Z
	aN = b + 64
	aO = 2
	goto ak
}
