//go:build !arm64 && !amd64

package p111

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p110"
	"unsafe"
)

func Fn804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, b, ae, bl, y, af, P, ag, Q, ah, R, bm, bn, S, ai, T int32
	var aj, z, bo, bp, bq, U, br, bs, ak, V, W, al, bt, am, an, X int32
	var l, n, bu, bv, bw, bx, ao, e, i, ap, by, bz, c, aq, ar, r int32
	var as, bA, at, bB, bC, bD, au, bE, bF, av, bG, aw, ax, ay, az, j int32
	var aA, Y, aB, bH, bI, Z, aa, aC, aD, bJ, A, B, s, ab, ac, aE int32
	var h, aF, aG, aH, aI, C, f, g, bK, k, aJ, aK, aL, D, aM, aN int32
	var aO, aP, aQ, aR, bL, bM, bN, bO, d, aS, bP, bQ, bR, bS, aT, aU int32
	var aV, aW, bT, aX, aY, aZ, ad, E, F, G, a0, a1, t, u, v, H int32
	var a2, a3, I, a4, a5, a6, o, p, q, a7, a8, a9, ba, J, bb, bc int32
	var K, bd, be, w, L, bU, bV, bW, N, bf, bg, O, bh, bi, bj, x int32
	var bX int64
	_, _, _ = bq, bD, bW
	bk = m.G0
	b = bk - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ae = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bX = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	if l3 == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto q
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto r
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 11925
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 21592
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, z+102398, b+16)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if O == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	bj = m.G1
	Fn632(m, bj+11897, 387, bj+1605)
	a = m.M
	x = 0
d:
	m.G0 = b + 112
	return x
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 11925
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 21592
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, L+102398, b+48)
	a = m.M
	goto b
J:
	w = l + 2
	goto a
K:
	w = l + 3
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bz, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	as = 389
	if c == r {
		Y = r
		goto t
	}
	bA = m.G5
	if c != bA {
		goto M
	}
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 16104
	bB = m.G4
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, at+102649, b)
	a = m.M
	Y = r
t:
	t = 0
	u = Y
	v = as
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	a6 = m.G1
	Fn632(m, a6+11897, v, a6+1605)
	a = m.M
	o = 0
	p = t
	q = u
u:
	if q == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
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
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		x = o
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		x = o
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		x = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = o
	goto d
v:
	ak = (2 - l2) & 3
	if ak == 0 {
		X = l2
		goto N
	}
	V = l2
	W = b + 88 + l2<<2
	al = ak
O:
	bt = *(*int32)(unsafe.Add(a, uint32(W)))
	if bt == 0 {
		w = V
		goto a
	}
	am = V + 1
	an = al + -1
	if an != 0 {
		V = am
		W = W + 4
		al = an
		goto O
	}
	X = am
N:
	if uint32(l2+1) < 3 {
		goto e
	}
	l = X
	n = b + 88 + X<<2
P:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if bu == 0 {
		w = l
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bv != 0 {
		goto Q
	}
	w = l + 1
	goto a
G:
	U = 0
	br = m.G1
	bs = Fn760(m, l3, af, b+72, U, b+88, l2, y, br+11925, U)
	a = m.M
	if bs < U {
		goto b
	}
	goto v
q:
	if l2 != 2 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	goto e
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	R = 0
	bm = m.G1
	bn = Fn760(m, l3, af, b+72, R, b+88, l2, y, bm+11925, R)
	a = m.M
	if bn < R {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto v
H:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	goto r
Q:
	bw = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bw == 0 {
		goto J
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bx == 0 {
		goto K
	}
	ao = l + 4
	if ao != 2 {
		l = ao
		n = n + 16
		goto P
	}
	goto e
w:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	f = C
	g = C
y:
	bK = Fn777(m, h, aG, b+108, b+100, b+104, aF)
	a = m.M
	switch bK + 1 {
	case 0:
		E = f
		F = g
		G = 389
		goto V
	case 1:
		goto W
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if g == 0 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if f == aL {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto o
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+56))
	if aQ == 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if aR == 0 {
		goto z
	}
	bL = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, e, k)
	a = m.M
	d = bL
A:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aS = 390
	if d == 0 {
		ad = aS
		goto B
	}
	bP = m.G23
	if d == bP {
		goto C
	}
	bQ = m.G24
	if d == bQ {
		goto C
	}
	bR = m.G5
	if d != bR {
		goto X
	}
C:
	bS = m.G23
	aU = base.B2i32(d == bS)
Y:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aU != 0 {
		f = D
		g = k
		goto y
	}
	bT = m.Env.PyObject_SetItem(m, e, k, D)
	a = m.M
	if 0 <= bT {
		f = D
		g = k
		goto y
	}
	ad = 391
B:
	E = D
	F = k
	G = ad
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		t = E
		u = F
		v = G
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		t = E
		u = F
		v = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = E
	u = F
	v = G
	goto f
E:
	h = j
	aF = az
	aG = 0
	goto w
p:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	aE = 0
	if s == aE {
		t = aE
		u = r
		v = as
		goto f
	}
	h = s
	aF = ab
	aG = ac
	goto w
g:
	s = A
	ab = 0
	ac = B
	goto p
Z:
	bJ = m.Env.PyObject_GetIter(m, c)
	a = m.M
	A = bJ
	B = 0
	goto g
aa:
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bH = m.G29
	if aB == bH {
		goto E
	}
	bI = m.G12
	if aB == bI {
		goto E
	}
	Z = m.Env.PyObject_GetIter(m, j)
	a = m.M
	aa = 0
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		A = Z
		B = aa
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		A = Z
		B = aa
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	A = Z
	B = aa
	goto g
M:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G9
	bF = m.G1
	if au == bE {
		goto ab
	}
	av = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[3])))
	bG = m.G33
	if au != bG {
		goto ac
	}
ab:
	aw = m.Env.PyDict_Size(m, c)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax <= 1073741823 {
		goto ad
	}
	s = c
	ab = 1
	ac = aw
	goto p
ac:
	if av == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	az = 0
	j = m.Env.PyObject_VectorcallMethod(m, av, b+72, int32(-2147483647), az)
	a = m.M
	if j != 0 {
		goto aa
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	Y = aA
	goto t
ad:
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + ay
	s = c
	ab = ay
	ac = aw
	goto p
W:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		o = e
		p = f
		q = g
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ + 1
	o = e
	p = f
	q = g
	goto u
z:
	if aP == 0 {
		goto ae
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if bM != 0 {
		bN = Fn636(m, e, k)
		a = m.M
		d = bN
		goto A
	}
ae:
	bO = Fn637(m, e, k)
	a = m.M
	d = bO
	goto A
X:
	aT = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aT < 0 {
		ad = aS
		goto B
	}
	aU = aT
	goto Y
}
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, j, a9, E, k, ba, bb, e, bc, W, bd, X, F, Y, be int32
	var l, Z, G, aa, bf, n, ab, H, ac, bg, ad, bh, ae, I, af, bi int32
	var ag, bj, ah, J, ai, bk, aj, bl, ak, bm, al, bn, bo, bp, o, am int32
	var bq, p, an, br, q, bs, ao, bt, bu, bv, ap, bw, aq, K, r, bx int32
	var by, bz, ar, as, s, at, au, t, av, aw, u, ax, ay, v, az, aA int32
	var w, aB, aC, aD, L, N, O, P, Q, R, c, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, aE, aF, aG int32
	var aH, bS, S, bT, h, aI, aJ, bU, bV, bW, aK, f, g, aL, bX, aM int32
	var bY, bZ, T, b0, b1, aN, b2, aO, b3, b4, b5, b6, U, aP, aQ, aR int32
	var aS, aT, x, aU, aV, d, y, aW, aX, z, aY, aZ, A, a0, a1, B int32
	var a2, a3, C, a4, a5, D, a6, a7, i int32
	var V, b7, b8, b9 int64
	_ = bz
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	j = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	b7 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b9
	if l3 == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E <= -1 {
		goto a
	}
	if E == 0 {
		goto q
	}
	if l2 != 0 {
		goto r
	}
	k = 0
	ba = m.G1
	bb = Fn760(m, l3, l1+l2<<2, b+32, k, b+64, k, E, ba+41654, k)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bb < k {
		goto x
	}
	if e != 0 {
		F = e
		goto y
	}
	bc = m.G23
	W = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < W {
		goto z
	}
	bd = m.G23
	*(*int32)(unsafe.Add(a, uint32(bd))) = W + 1
z:
	X = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	F = X
y:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y != 0 {
		G = Y
		goto A
	}
	be = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[8])))
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	G = l
A:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa != 0 {
		H = aa
		goto C
	}
	bf = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[9])))
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	H = n
C:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac != 0 {
		I = ac
		goto E
	}
	bg = m.G23
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto F
	}
	bh = m.G23
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
F:
	ae = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	I = ae
E:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af != 0 {
		J = af
		goto G
	}
	bi = m.G23
	ag = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ag {
		goto H
	}
	bj = m.G23
	*(*int32)(unsafe.Add(a, uint32(bj))) = ag + 1
H:
	ah = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	J = ah
G:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai != 0 {
		L = F
		N = H
		O = G
		P = I
		Q = J
		R = ai
		goto s
	}
	bk = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < aj {
		goto I
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = aj + 1
I:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	L = F
	N = H
	O = G
	P = I
	Q = J
	R = ak
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto e
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[10])))
	bC = m.Env.PyDict_SetItem(m, c, bB, L)
	a = m.M
	if bC < 0 {
		goto c
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[11])))
	bF = m.Env.PyDict_SetItem(m, c, bE, O)
	a = m.M
	if bF < 0 {
		goto c
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[12])))
	bI = m.Env.PyDict_SetItem(m, c, bH, N)
	a = m.M
	if bI < 0 {
		goto c
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[13])))
	bL = m.Env.PyDict_SetItem(m, c, bK, P)
	a = m.M
	if bL < 0 {
		goto c
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[14])))
	bO = m.Env.PyDict_SetItem(m, c, bN, Q)
	a = m.M
	if bO < 0 {
		goto c
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[15])))
	bR = m.Env.PyDict_SetItem(m, c, bQ, R)
	a = m.M
	if 0 <= bR {
		goto J
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	aG = m.G1
	Fn632(m, aG+41633, 565, aG+1605)
	a = m.M
	d = 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		i = d
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		i = d
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	i = d
d:
	m.G0 = b + 96
	return i
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	aD = m.G1
	Fn632(m, aD+41633, 554, aD+1605)
	a = m.M
	i = 0
	goto d
x:
	if e == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 41654
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21592
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, r+102398, b)
	a = m.M
	goto a
q:
	if l2 != 0 {
		goto r
	}
	bm = m.G23
	al = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < al {
		goto K
	}
	bn = m.G23
	*(*int32)(unsafe.Add(a, uint32(bn))) = al + 1
K:
	bo = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[8])))
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	bq = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[9])))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	br = m.G23
	q = *(*int32)(unsafe.Add(a, uint32(br)))
	if q < 1073741824 {
		goto N
	}
	bs = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
t:
	bu = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ap {
		goto O
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ap + 1
O:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	K = m.G23
	L = K
	N = p
	O = o
	P = K
	Q = K
	R = aq
	goto s
N:
	ao = m.G23
	*(*int32)(unsafe.Add(a, uint32(ao))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	if q == 1073741823 {
		goto t
	}
	bt = m.G23
	*(*int32)(unsafe.Add(a, uint32(bt))) = q + 2
	goto t
J:
	aH = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[16])))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[17])))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bS, S, bT)
	a = m.M
	if h == 0 {
		goto P
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		f = h
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
	f = h
u:
	g = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if g == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	aL = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bX
	aM = b + 32 | 4
	bY = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[19])))
	bZ = m.G8
	T = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if bY != T {
		goto R
	}
	aN = 24
S:
	b2 = m.G8
	aO = *(*int32)(unsafe.Add(a, uint32(b2+aN)))
	if aO == 0 {
		goto v
	}
	b3 = m.G8
	b4 = m.T0[aO].(func(*base.Module, int32, int32, int32, int32) int32)(m, b3, aM, -2147483645, 0)
	a = m.M
	U = b4
T:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if U == 0 {
		goto b
	}
	x = U
U:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		d = x
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		d = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = x
	goto f
b:
	aT = m.G1
	Fn632(m, aT+41633, 572, aT+1605)
	a = m.M
	x = 0
	goto U
P:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto V
	}
	bU = m.G17
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aJ, bV)
	a = m.M
	if bW == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aK = Fn635(m, S)
	a = m.M
	if aK == 0 {
		goto b
	}
	f = aK
	goto u
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
v:
	b5 = m.G8
	b6 = m.Env.PyObject_VectorcallDict(m, b5, aM, int32(-2147483645), int32(0))
	a = m.M
	U = b6
	goto T
R:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+85)))
	if b0&8 == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(T)+28))
	aN = b1
	goto S
}
func Fn1538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, l, a9, A, T, ba, bb, e, bc, U, bd, V, B, W, be int32
	var X, bf, Y, C, Z, bg, aa, bh, ab, D, ac, bi, ad, bj, ae, E int32
	var af, bk, ag, bl, ah, F, ai, bm, aj, bn, ak, bo, al, bp, bq, br int32
	var f, bs, am, an, bt, ao, bu, bv, ap, G, bw, bx, aq, n, by, bz int32
	var bA, ar, as, o, at, au, p, av, aw, q, ax, ay, r, az, aA, s int32
	var aB, aC, aD, bB, bC, H, bD, bE, g, bF, I, J, K, L, N, O int32
	var c, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, aE, aF, aG, aH, bY, P, bZ, j, aI, aJ, b0, b1, b2 int32
	var aK, h, i, aL, b3, aM, b4, b5, Q, b6, b7, aN, b8, aO, b9, ca int32
	var cb, cc, R, aP, aQ, aR, aS, aT, t, aU, aV, d, u, aW, aX, v int32
	var aY, aZ, w, a0, a1, x, a2, a3, y, a4, a5, z, a6, a7, k int32
	var S, cd, ce, cf int64
	_ = bA
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	l = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	cd = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cf
	if l3 == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A <= -1 {
		goto a
	}
	if A == 0 {
		goto q
	}
	if l2 != 0 {
		goto r
	}
	T = 0
	ba = m.G1
	bb = Fn1520(m, l3, l1+l2<<2, b+32, b+64, T, A, ba+7025)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bb < T {
		goto y
	}
	if e != 0 {
		B = e
		goto z
	}
	bc = m.G24
	U = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < U {
		goto A
	}
	bd = m.G24
	*(*int32)(unsafe.Add(a, uint32(bd))) = U + 1
A:
	V = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	B = V
z:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W != 0 {
		C = W
		goto B
	}
	be = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < X {
		goto C
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = X + 1
C:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	C = Y
B:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		D = Z
		goto D
	}
	bg = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < aa {
		goto E
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = aa + 1
E:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	D = ab
D:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac != 0 {
		E = ac
		goto F
	}
	bi = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ad {
		goto G
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = ad + 1
G:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	E = ae
F:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af != 0 {
		F = af
		goto H
	}
	bk = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ag {
		goto I
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ag + 1
I:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	F = ah
H:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai != 0 {
		I = C
		J = B
		K = ai
		L = D
		N = E
		O = F
		goto s
	}
	bm = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < aj {
		goto J
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = aj + 1
J:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	I = C
	J = B
	K = ak
	L = D
	N = E
	O = F
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto e
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[24])))
	bI = m.Env.PyDict_SetItem(m, c, bH, J)
	a = m.M
	if bI < 0 {
		goto c
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[25])))
	bL = m.Env.PyDict_SetItem(m, c, bK, I)
	a = m.M
	if bL < 0 {
		goto c
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[26])))
	bO = m.Env.PyDict_SetItem(m, c, bN, L)
	a = m.M
	if bO < 0 {
		goto c
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[27])))
	bR = m.Env.PyDict_SetItem(m, c, bQ, N)
	a = m.M
	if bR < 0 {
		goto c
	}
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[28])))
	bU = m.Env.PyDict_SetItem(m, c, bT, O)
	a = m.M
	if bU < 0 {
		goto c
	}
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[29])))
	bX = m.Env.PyDict_SetItem(m, c, bW, K)
	a = m.M
	if 0 <= bX {
		goto K
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	aG = m.G1
	Fn1309(m, aG+7007, 238, aG+1774)
	a = m.M
	d = 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		k = d
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		k = d
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = d
d:
	m.G0 = b + 96
	return k
t:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	if 1073741823 < H {
		goto L
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = H + 1
L:
	g = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	bF = m.G24
	I = g
	J = bF
	K = g
	L = g
	N = g
	O = g
	goto s
u:
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	H = bC
	goto t
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	aD = m.G1
	Fn1309(m, aD+7007, 228, aD+1774)
	a = m.M
	k = 0
	goto d
y:
	if e == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 7025
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, n+102398, b)
	a = m.M
	goto a
q:
	if l2 != 0 {
		goto r
	}
	bo = m.G24
	al = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < al {
		goto M
	}
	bp = m.G24
	*(*int32)(unsafe.Add(a, uint32(bp))) = al + 1
M:
	bq = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	br = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(br)))
	if f < 1073741824 {
		goto N
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
O:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	bt = *(*int32)(unsafe.Add(a, uint32(an)))
	G = bt
P:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	if 1073741823 < G {
		goto u
	}
	bx = m.G5
	aq = G + 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = aq
	H = aq
	goto t
Q:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	if f < 1073741822 {
		goto R
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	goto u
N:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	if f != 1073741823 {
		goto Q
	}
	goto O
R:
	bv = m.G5
	ap = f + 3
	*(*int32)(unsafe.Add(a, uint32(bv))) = ap
	G = ap
	goto P
K:
	aH = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[30])))
	P = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[31])))
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bY, P, bZ)
	a = m.M
	if j == 0 {
		goto S
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		h = j
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aI + 1
	h = j
v:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	aL = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b3
	aM = b + 32 | 4
	b4 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[33])))
	b5 = m.G8
	Q = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if b4 != Q {
		goto U
	}
	aN = 24
V:
	b8 = m.G8
	aO = *(*int32)(unsafe.Add(a, uint32(b8+aN)))
	if aO == 0 {
		goto w
	}
	b9 = m.G8
	ca = m.T0[aO].(func(*base.Module, int32, int32, int32, int32) int32)(m, b9, aM, -2147483645, 0)
	a = m.M
	R = ca
W:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if R == 0 {
		goto b
	}
	t = R
X:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		d = t
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		d = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = t
	goto f
b:
	aT = m.G1
	Fn1309(m, aT+7007, 239, aT+1774)
	a = m.M
	t = 0
	goto X
S:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto Y
	}
	b0 = m.G17
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aJ, b1)
	a = m.M
	if b2 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aK = Fn1312(m, P)
	a = m.M
	if aK == 0 {
		goto b
	}
	h = aK
	goto v
T:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
w:
	cb = m.G8
	cc = m.Env.PyObject_VectorcallDict(m, cb, aM, int32(-2147483645), int32(0))
	a = m.M
	R = cc
	goto W
U:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+85)))
	if b6&8 == 0 {
		goto w
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	aN = b7
	goto V
}
func Fn1688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, P, bb, w, Q, E, R, F, S, bc, bd, G, T, H, U int32
	var x, be, bf, bg, bh, bi, V, I, J, W, bj, X, Y, K, q, r int32
	var bk, bl, bm, bn, Z, aa, bo, c, bp, L, bq, t, ab, ac, br, bs int32
	var bt, ad, e, bu, ae, bv, af, bw, bx, g, by, ag, bz, ah, bA, bB int32
	var d, bC, ai, bD, aj, bE, bF, f, bG, ak, bH, al, bI, bJ, h, bK int32
	var bL, N, O, am, an, ao, ap, j, i, aq, ar, bM, p, as, y, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, o, k, l, n, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, s, z, a1, a2, A, a3, a4, u, B, bN, bO int32
	var bP, C, a5, a6, D, a7, a8, a9, v int32
	var bQ int64
	_, _ = bg, bP
	ba = m.G0
	b = ba - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bQ = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	if l3 == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto o
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21592
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, x+102398, b)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	a9 = m.G1
	Fn1309(m, a9+94104, 1194, a9+1774)
	a = m.M
	v = 0
f:
	m.G0 = b + 96
	return v
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21592
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, B+102398, b+32)
	a = m.M
	goto d
G:
	u = q + 2
	goto b
H:
	u = q + 3
	goto b
g:
	aa = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[30])))
	L = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[36])))
	bq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bp, L, bq)
	a = m.M
	if t == 0 {
		goto I
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		e = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ab + 1
	e = t
p:
	bu = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[25])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if af == 0 {
		goto J
	}
	bw = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	g = bw
K:
	if g == 0 {
		goto q
	}
	by = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[27])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if ah == 0 {
		goto L
	}
	bA = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	d = bA
M:
	if d == 0 {
		goto q
	}
	bC = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[26])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aj == 0 {
		goto N
	}
	bE = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	f = bE
O:
	if f == 0 {
		aO = d
		goto r
	}
	bG = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[28])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if al == 0 {
		goto P
	}
	bI = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	h = bI
Q:
	if h != 0 {
		goto R
	}
	o = e
	k = d
	l = f
	n = 0
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto s
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if g == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if n == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a:
	a0 = m.G1
	Fn1309(m, a0+94104, 1196, a0+1774)
	a = m.M
	s = 0
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		v = s
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		v = s
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		v = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = s
	goto f
u:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto S
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
T:
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if bj == 0 {
		u = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto T
	}
	K = X
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = K
	r = b + 56 + K<<2
U:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if bk == 0 {
		u = q
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bl != 0 {
		goto V
	}
	u = q + 1
	goto b
D:
	bh = m.G1
	bi = Fn1520(m, l3, Q, b+64, b+56, l2, w, bh+94235)
	a = m.M
	if bi < 0 {
		goto d
	}
	goto u
n:
	if l2 != 2 {
		goto F
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto g
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	bc = m.G1
	bd = Fn1520(m, l3, Q, b+64, b+56, l2, w, bc+94235)
	a = m.M
	if bd < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
E:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto o
V:
	bm = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bm == 0 {
		goto G
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bn == 0 {
		goto H
	}
	Z = q + 4
	if Z != 2 {
		q = Z
		r = r + 16
		goto U
	}
	goto g
I:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto aa
	}
	br = m.G17
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ac, bs)
	a = m.M
	if bt == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ad = Fn1312(m, L)
	a = m.M
	if ad == 0 {
		goto a
	}
	e = ad
	goto p
J:
	bx = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	g = bx
	goto K
r:
	aP = 0
	o = e
	k = aO
	l = aP
	n = aP
	goto c
q:
	aO = 0
	goto r
L:
	bB = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	d = bB
	goto M
N:
	bF = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	f = bF
	goto O
P:
	bJ = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	h = bJ
	goto Q
R:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bL = m.G28
	if bK == bL {
		goto ab
	}
	j = e
	i = 0
	aq = b + 64 | 4
	ar = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bM = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[37])))
	if p == 0 {
		goto ad
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = as + 1
ae:
	y = m.Env.PyObject_Vectorcall(m, j, aq, ar, p)
	a = m.M
	if i == 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto z
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if y == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		s = aJ
		goto t
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	s = aL
	goto t
ab:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
af:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
ag:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto C
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	j = N
	i = O
	aq = b + 64
	ar = 2
	goto ac
ad:
	if i == 0 {
		o = j
		k = d
		l = f
		n = h
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		o = j
		k = d
		l = f
		n = h
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		o = j
		k = d
		l = f
		n = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = j
	k = d
	l = f
	n = h
	goto c
}
func Fn1820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bk, b, bl, E, F, S, bm, bn, i, z, bo, bp, bq, A, T int32
	var B, br, U, G, bs, V, bt, C, bu, bv, bw, W, X, bx, f, H int32
	var Y, by, I, bz, o, Z, aa, bA, bB, bC, ab, j, ac, ad, ae, af int32
	var ag, ah, bD, J, bE, p, ai, q, aj, ak, al, am, an, ao, bF, bG int32
	var bH, ap, bI, bJ, bK, bL, aq, bM, bN, ar, c, as, bO, K, bP, r int32
	var at, au, bQ, bR, bS, av, d, aw, bT, L, bU, s, ax, ay, bV, bW int32
	var bX, az, g, aA, aB, aC, aD, bY, bZ, b0, b1, h, aE, aF, aG, aH int32
	var aI, b2, N, b3, t, aJ, aK, b4, b5, b6, aL, l, b7, b8, O, P int32
	var aM, aN, aO, aP, u, aQ, n, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, Q, a2, a3, v, w, x, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, e, bg, k, D, bh, bi, bj, y int32
	var b9 int64
	_, _ = bq, bw
	R = 0
	bk = m.G0
	b = bk - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	bl = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == R {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 40166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 102944
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+102398, b)
	a = m.M
b:
	bj = m.G1
	Fn1708(m, bj+40147, 126, bj+2326)
	a = m.M
	y = 0
c:
	m.G0 = b + 80
	return y
l:
	H = 127
	if f == 0 {
		e = H
		goto a
	}
	Y = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[40])))
	I = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[41])))
	bz = *(*int32)(unsafe.Add(a, uint32(I)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, by, I, bz)
	a = m.M
	if o == 0 {
		goto M
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		j = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	j = o
m:
	ac = m.Env.PySequence_Contains(m, j, f)
	a = m.M
	if ac < 0 {
		q = j
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if ac != 1 {
		goto N
	}
	ah = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[40])))
	J = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[42])))
	bE = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bD, J, bE)
	a = m.M
	if p == 0 {
		goto O
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		c = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ai + 1
	c = p
q:
	as = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[40])))
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[43])))
	bP = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bO, K, bP)
	a = m.M
	if r == 0 {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		d = r
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
	d = r
r:
	aw = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[40])))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[44])))
	bU = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bT, L, bU)
	a = m.M
	if s == 0 {
		goto Q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		g = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ax + 1
	g = s
s:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+56))
	if aC == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if aD == 0 {
		goto t
	}
	bY = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	h = bY
u:
	if h == 0 {
		a2 = d
		a3 = g
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aI = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[40])))
	N = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[45])))
	b3 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b2, N, b3)
	a = m.M
	if t == 0 {
		goto R
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		l = t
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ + 1
	l = t
y:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = m.G28
	if b7 == b8 {
		goto S
	}
	u = c
	aQ = b + 68
	n = 0
	aR = -2147483646
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aS = Fn1714(m, u, aQ, aR)
	a = m.M
	if n == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	if aS != 0 {
		k = aS
		goto e
	}
	e = 129
a:
	bg = m.G1
	Fn1708(m, bg+40147, e, bg+2326)
	a = m.M
	k = 0
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		y = k
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		y = k
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		y = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	y = k
	goto c
U:
	bx = m.Env.PyObject_GetAttr(m, G, U)
	a = m.M
	f = bx
	goto l
V:
	if i == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	br = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[39])))
	G = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if V == 0 {
		goto U
	}
	bt = m.T0[V].(func(*base.Module, int32, int32) int32)(m, G, U)
	a = m.M
	f = bt
	goto l
j:
	if l2 != 1 {
		goto L
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	B = A
	goto f
k:
	bm = m.G1
	bn = Fn1806(m, l3, l1+l2<<2, b+64, b+60, l2, E, bm+40166)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bn < 0 {
		goto V
	}
	if l2 != 0 {
		B = i
		goto f
	}
	if i != 0 {
		B = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 40166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 102944
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, z+102398, b+32)
	a = m.M
	goto b
K:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto k
C:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	e = bf
	goto a
N:
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[46])))
	bK = m.Env.PyObject_GetOptionalAttr(m, B, bJ, b+64)
	a = m.M
	if bK != 0 {
		goto Y
	}
	bL = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aq {
		goto Z
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = aq + 1
Z:
	bN = m.G5
	k = bN
	goto e
O:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto D
	}
	bF = m.G17
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, ao, bG)
	a = m.M
	if bH != 0 {
		goto aa
	}
	e = 129
	goto a
n:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto E
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if q == 0 {
		e = H
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		e = H
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	an = 127
	if am == 0 {
		be = q
		bf = an
		goto C
	}
	e = an
	goto a
M:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto ab
	}
	bA = m.G17
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, aa, bB)
	a = m.M
	if bC == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	ab = Fn1720(m, I)
	a = m.M
	if ab != 0 {
		j = ab
		goto m
	}
ac:
	q = 0
	goto n
D:
	ap = Fn1720(m, J)
	a = m.M
	if ap != 0 {
		c = ap
		goto q
	}
	e = 129
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ar != 0 {
		k = ar
		goto e
	}
	e = 130
	goto a
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if v == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	if x == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	ba = 129
	if w == 0 {
		e = ba
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		e = ba
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bc
	bd = 129
	if bc != 0 {
		e = bd
		goto a
	}
	be = w
	bf = bd
	goto C
v:
	v = a2
	w = 0
	x = a3
	goto F
i:
	a2 = Q
	a3 = 0
	goto v
H:
	Q = 0
	goto i
P:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto ad
	}
	bQ = m.G17
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, au, bR)
	a = m.M
	if bS == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	av = Fn1720(m, K)
	a = m.M
	if av == 0 {
		goto H
	}
	d = av
	goto r
Q:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto ae
	}
	bV = m.G17
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, ay, bW)
	a = m.M
	if bX == 0 {
		Q = d
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	az = Fn1720(m, L)
	a = m.M
	if az == 0 {
		Q = d
		goto i
	}
	g = az
	goto s
t:
	if aB == 0 {
		goto af
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if bZ != 0 {
		b0 = Fn1725(m, d, g)
		a = m.M
		h = b0
		goto u
	}
af:
	b1 = Fn1726(m, d, g)
	a = m.M
	h = b1
	goto u
I:
	a1 = 0
	v = a1
	w = h
	x = a1
	goto F
R:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto ag
	}
	b4 = m.G17
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aK, b5)
	a = m.M
	if b6 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aL = Fn1720(m, N)
	a = m.M
	if aL == 0 {
		goto I
	}
	l = aL
	goto y
S:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aM + 1
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aN + 1
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto J
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	u = O
	aQ = b + 64
	n = P
	aR = 3
	goto T
}
func Fn1849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, ba, b, bb, H, I, V, bc, bd, l, A, be, bf, bg, B, W int32
	var n, X, bh, J, bi, r, Y, C, bj, bk, bl, Z, aa, ab, bm, bn int32
	var bo, ac, ad, f, bp, bq, K, L, ae, af, ag, ah, s, ai, p, aj int32
	var d, ak, al, am, an, br, bs, bt, bu, ao, ap, aq, ar, as, N, at int32
	var au, bv, O, bw, t, av, aw, bx, by, bz, ax, g, bA, bB, P, Q int32
	var ay, az, aA, aB, q, u, aC, aD, e, aE, aF, aG, aH, aI, D, aJ int32
	var bC, aK, aL, h, bD, bE, aM, aN, aO, aP, o, aQ, bF, v, bG, bH int32
	var bI, bJ, bK, c, aR, aS, bL, bM, aT, w, aU, aV, aW, aX, aY, aZ int32
	var bN, R, E, a0, a1, F, S, a2, a3, a4, T, j, k, a5, a6, x int32
	var a7, i, G, a8, a9, y int32
	var bO, z int64
	_, _, _ = bg, bl, bD
	U = 0
	ba = m.G0
	b = ba - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	bb = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	if l3 == U {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 18208
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 102944
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, C+102398, b)
	a = m.M
a:
	ad = m.G1
	Fn1708(m, ad+18189, 444, ad+2326)
	a = m.M
	y = 0
e:
	m.G0 = b + 64
	return y
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G == 0 {
		y = i
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		y = i
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		y = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	y = i
	goto e
d:
	a7 = m.G1
	Fn1708(m, a7+18189, x, a7+2326)
	a = m.M
	i = 0
	goto b
f:
	x = 450
	goto d
g:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bq = m.G28
	if bp == bq {
		goto D
	}
	s = f
	ai = b + 60
	p = 0
	aj = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	d = Fn1714(m, s, ai, aj)
	a = m.M
	if p == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if d == 0 {
		goto f
	}
	br = m.G23
	if d == br {
		goto o
	}
	bs = m.G24
	if d == bs {
		goto o
	}
	bt = m.G5
	if d != bt {
		goto F
	}
o:
	bu = m.G23
	aq = base.B2i32(d == bu)
G:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if aq != 0 {
		goto H
	}
	N = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if N != 0 {
		goto I
	}
	x = 451
	goto d
J:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto K
	}
	bm = m.G17
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ab, bn)
	a = m.M
	if bo == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ac = Fn1720(m, J)
	a = m.M
	if ac != 0 {
		f = ac
		goto g
	}
	goto f
L:
	if l == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
i:
	X = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[40])))
	J = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[48])))
	bi = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bh, J, bi)
	a = m.M
	if r == 0 {
		goto J
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		f = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	f = r
	goto g
l:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	n = B
	goto i
m:
	bc = m.G1
	bd = Fn1806(m, l3, l1+l2<<2, b+56, b+52, l2, H, bc+18208)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bd < 0 {
		goto L
	}
	if l2 != 0 {
		n = l
		goto i
	}
	if l != 0 {
		n = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 18208
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 102944
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, A+102398, b+32)
	a = m.M
	goto a
B:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	goto m
D:
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
O:
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	s = K
	ai = b + 56
	p = L
	aj = 2
	goto E
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		i = j
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		i = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = j
	goto b
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	a4 = m.G1
	Fn1708(m, a4+18189, a1, a4+2326)
	a = m.M
	T = 0
	if S == T {
		i = T
		goto b
	}
	j = T
	k = S
	goto c
F:
	ao = 0
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ao <= ap {
		aq = ap
		goto G
	}
	a1 = 450
	F = d
	S = ao
	goto r
H:
	au = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[40])))
	O = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[49])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bv, O, bw)
	a = m.M
	if t == 0 {
		goto Q
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		g = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = av + 1
	g = t
t:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = m.G28
	if bA == bB {
		goto R
	}
	q = 0
	u = g
	aC = b + 60
	aD = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	e = Fn1714(m, u, aC, aD)
	a = m.M
	if q == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if e != 0 {
		goto T
	}
	x = 453
	goto d
I:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
U:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = n
	i = N
	goto b
Q:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto v
	}
	bx = m.G17
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, aw, by)
	a = m.M
	if bz != 0 {
		goto V
	}
	x = 453
	goto d
v:
	ax = Fn1720(m, O)
	a = m.M
	if ax != 0 {
		g = ax
		goto t
	}
	x = 453
	goto d
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
R:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay + 1
W:
	az = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = az + 1
X:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	q = Q
	u = P
	aC = b + 56
	aD = 2
	goto S
T:
	aI = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[50])))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[51])))
	if aJ < 1 {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bC != 44 {
		goto x
	}
	aK = m.G1
	aL = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[51]))) = aL
	h = *(*int32)(unsafe.Add(a, uint32(aK+874388+aL<<2)+1548))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(h))) = z
	bD = m.Env.PyObject_Init(m, h, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	o = h
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
Z:
	bF = m.G2
	v = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[52])))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53])))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[54])))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[55])))
	bK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[56])))
	c = Fn1834(m, bG, bF+873, bH, o, bI, bJ, bK)
	a = m.M
	if c == 0 {
		w = o
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G29
	if bL != bM {
		goto aa
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT <= 1073741823 {
		goto ab
	}
	j = c
	k = e
	goto c
z:
	if 1073741823 < R {
		j = E
		k = e
		goto c
	}
	a0 = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		j = E
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = E
	k = e
	goto c
aa:
	aZ = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if aZ != 0 {
		goto ac
	}
	a1 = 454
	F = c
	S = e
	goto r
ab:
	aY = aT + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	R = aY
	E = c
	goto z
k:
	aU = m.G1
	Fn1708(m, aU+24505, 454, aU+2326)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	aX = m.G1
	Fn1708(m, aX+18189, 454, aX+2326)
	a = m.M
	j = 0
	k = e
	goto c
x:
	bE = *(*int32)(unsafe.Add(a, uint32(D)+152))
	aM = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if aM != 0 {
		o = aM
		goto Y
	}
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		w = aN
		goto k
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	w = aP
	goto k
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	R = bN
	E = aZ
	goto z
}
func Fn1863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, aW, b, aX, L, N, W, aY, aZ, l, E, a0, a1, a2, F, X int32
	var n, a3, Y, Z, aa, G, a4, a5, a6, ab, ac, a7, ad, a8, ae, a9 int32
	var ba, h, z, af, bb, O, bc, A, ag, ah, bd, be, bf, ai, i, bg int32
	var aj, bh, ak, bi, bj, o, al, am, d, an, ao, ap, aq, bk, bl, bm int32
	var bn, ar, as, at, p, au, av, bo, P, bp, B, aw, ax, H, bq, br int32
	var bs, Q, ay, j, bt, az, bu, aA, bv, bw, q, aB, aC, aD, bx, by int32
	var e, aE, aF, bz, bA, bB, bC, aG, aH, aI, r, aJ, bD, bE, bF, bG int32
	var aK, bH, bI, aL, R, bJ, I, aM, S, bK, aN, bL, g, s, T, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, aO, U, bU, v, J, aP, f, k, aQ int32
	var aR, C, t, u, w, x, y, aS, c, K, aT, aU, aV, D int32
	var bV int64
	_, _ = a2, a6
	V = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	aX = m.G1
	bV = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	if l3 == V {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 33456
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 102944
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, G+102398, b)
	a = m.M
b:
	aV = m.G1
	Fn1708(m, aV+33437, 511, aV+2326)
	a = m.M
	D = 0
f:
	m.G0 = b + 80
	return D
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		D = c
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aT {
		D = c
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aU
	if aU != 0 {
		D = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = c
	goto f
B:
	a7 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[58])))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ae == 0 {
		goto C
	}
	a9 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, n, ad)
	a = m.M
	h = a9
D:
	z = 0
	if h == z {
		w = z
		x = z
		y = z
		goto e
	}
	af = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[40])))
	O = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[59])))
	bc = *(*int32)(unsafe.Add(a, uint32(O)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bb, O, bc)
	a = m.M
	if A == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ag {
		i = A
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ag + 1
	i = A
k:
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[58])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ak == 0 {
		goto F
	}
	bi = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, i, aj)
	a = m.M
	o = bi
G:
	if o != 0 {
		goto H
	}
	t = i
	u = h
c:
	w = 0
	x = t
	y = u
e:
	Fn1694(m, y)
	a = m.M
	Fn1694(m, x)
	a = m.M
	Fn1694(m, w)
	a = m.M
	aS = m.G1
	Fn1708(m, aS+33437, 518, aS+2326)
	a = m.M
	c = z
	goto a
I:
	if l == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	a3 = m.G5
	if n != a3 {
		goto B
	}
	Y = m.G24
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		c = Y
		goto a
	}
	aa = m.G24
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	c = aa
	goto a
i:
	if l2 != 1 {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	n = F
	goto h
j:
	aY = m.G1
	aZ = Fn1806(m, l3, l1+l2<<2, b+64, b+76, l2, L, aY+33456)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aZ < 0 {
		goto I
	}
	if l2 != 0 {
		n = l
		goto h
	}
	if l != 0 {
		n = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 33456
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 102944
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, E+102398, b+32)
	a = m.M
	goto b
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto j
C:
	ba = m.Env.PyObject_GetAttr(m, n, ad)
	a = m.M
	h = ba
	goto D
l:
	t = 0
	u = h
	goto c
E:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto L
	}
	bd = m.G17
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ah, be)
	a = m.M
	if bf == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	ai = Fn1720(m, O)
	a = m.M
	if ai == 0 {
		goto l
	}
	i = ai
	goto k
F:
	bj = m.Env.PyObject_GetAttr(m, i, aj)
	a = m.M
	o = bj
	goto G
H:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	d = Fn1858(m, h, o)
	a = m.M
	if d == 0 {
		w = o
		x = 0
		y = h
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bk = m.G23
	if d == bk {
		goto p
	}
	bl = m.G24
	if d == bl {
		goto p
	}
	bm = m.G5
	if d != bm {
		goto M
	}
p:
	bn = m.G23
	at = base.B2i32(d == bn)
N:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if at == 0 {
		goto O
	}
	if 1073741823 < p {
		goto q
	}
	au = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	av = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[40])))
	P = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[60])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if B == 0 {
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aw {
		j = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aw + 1
	j = B
r:
	bt = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[61])))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if aA == 0 {
		goto Q
	}
	bv = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, j, az)
	a = m.M
	q = bv
R:
	if q != 0 {
		goto S
	}
	t = j
	u = 0
	goto c
M:
	ar = 0
	as = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if as < ar {
		t = d
		u = ar
		goto c
	}
	at = as
	goto N
T:
	t = v
	u = 0
	goto c
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto s
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if C <= 1073741823 {
		goto U
	}
	c = f
	goto a
g:
	aP = m.Env.PyObject_RichCompare(m, v, J, int32(2))
	a = m.M
	if aP == 0 {
		goto T
	}
	f = aP
	k = v
	goto d
V:
	U = m.G5
	bU = m.G23
	if I == U {
		f = bU
		k = U
		goto d
	}
	v = I
	J = U
	goto g
t:
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bM = m.G22
	if T != bM {
		goto W
	}
	v = g
	J = s
	goto g
X:
	bK = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[59])))
	bL = m.G5
	if aN == bL {
		goto V
	}
	g = I
	s = aN
	goto t
u:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = S
	goto a
O:
	if p <= 1073741823 {
		goto Y
	}
	c = d
	goto a
P:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto Z
	}
	H = 0
	bq = m.G17
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ax, br)
	a = m.M
	if bs == H {
		w = H
		x = H
		y = H
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	Q = 0
	ay = Fn1720(m, P)
	a = m.M
	if ay != 0 {
		j = ay
		goto r
	}
	w = Q
	x = Q
	y = Q
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	if p == 1073741823 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p == 0 {
		S = d
		goto u
	}
	c = d
	goto a
Q:
	bw = m.Env.PyObject_GetAttr(m, j, az)
	a = m.M
	q = bw
	goto R
S:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	aD = 0
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[62])))
	e = m.Env.PyObject_RichCompare(m, q, by, aD)
	a = m.M
	if e == 0 {
		w = q
		x = 0
		y = aD
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	bz = m.G23
	if e == bz {
		goto x
	}
	bA = m.G24
	if e == bA {
		goto x
	}
	bB = m.G5
	if e != bB {
		goto aa
	}
x:
	bC = m.G23
	aI = base.B2i32(e == bC)
ab:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI != 0 {
		goto ac
	}
	if 1073741823 < r {
		goto y
	}
	aJ = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[63])))
	bF = m.Env.PyObject_GetOptionalAttr(m, n, bE, b+64)
	a = m.M
	if bF != 0 {
		goto ad
	}
	bG = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aK {
		goto ae
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aK + 1
ae:
	bI = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[59])))
	R = m.G5
	bJ = m.G23
	if aL != R {
		g = R
		s = aL
		goto t
	}
	f = bJ
	k = R
	goto d
aa:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aH < aG {
		t = e
		u = aG
		goto c
	}
	aI = aH
	goto ab
ac:
	if r <= 1073741823 {
		goto af
	}
	c = e
	goto a
ad:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I != 0 {
		goto X
	}
	aM = 0
	t = aM
	u = aM
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	if r == 1073741823 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r == 0 {
		S = e
		goto u
	}
	c = e
	goto a
W:
	bN = m.G25
	if T != bN {
		goto ag
	}
	bO = m.G23
	if g == s {
		f = bO
		k = g
		goto d
	}
	v = g
	J = s
	goto g
ag:
	bP = m.G11
	if T != bP {
		v = g
		J = s
		goto g
	}
	bQ = m.G23
	if g == s {
		f = bQ
		k = g
		goto d
	}
	bR = m.G24
	bS = m.G23
	bT = m.Env.PyUnicode_Equal(m, g, s)
	a = m.M
	if bT != 0 {
		goto ah
	}
	aO = bR
ai:
	f = aO
	k = g
	goto d
ah:
	aO = bS
	goto ai
U:
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
	if C == 1073741823 {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = f
	goto a
}
func Fn2364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bb, b, bc, F, G, V, bd, be, j, x, bf, bg, bh, y, W int32
	var e, X, bi, H, bj, p, Y, z, bk, bl, bm, Z, aa, ab, bn, bo int32
	var bp, ac, ad, k, ae, af, ag, ah, ai, bq, I, br, q, aj, ak, bs int32
	var bt, bu, al, f, bv, bw, J, K, am, an, ao, ap, r, aq, n, ar int32
	var d, as, at, au, av, bx, by, bz, bA, aw, ax, ay, az, aA, bB, L int32
	var bC, s, aB, aC, bD, bE, bF, aD, A, bG, bH, g, bI, aE, bJ, aF int32
	var bK, bL, h, B, aG, bM, bN, N, O, aH, aI, aJ, aK, t, aL, P int32
	var aM, u, aN, aO, aP, aQ, aR, aS, aT, aU, i, bO, bP, Q, R, aV int32
	var aW, aX, aY, o, v, aZ, a0, a1, a2, a3, a4, a5, C, D, a6, a7 int32
	var S, T, c, a8, l, E, a9, ba, w int32
	var bQ int64
	_, _ = bh, bm
	U = 0
	bb = m.G0
	b = bb - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	bc = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	if l3 == U {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 29004
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 102944
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, z+102398, b)
	a = m.M
b:
	ad = m.G1
	Fn2173(m, ad+28981, 298, ad+1168)
	a = m.M
	w = 0
c:
	m.G0 = b + 64
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		w = l
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		w = l
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		w = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	w = l
	goto c
a:
	a8 = m.G1
	Fn2173(m, a8+28981, c, a8+1168)
	a = m.M
	l = 0
	goto d
e:
	ae = m.Env.PyObject_IsInstance(m, e, k)
	a = m.M
	if ae != -1 {
		goto C
	}
	C = k
	D = 299
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		c = D
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		c = D
		goto a
	}
	S = C
	T = D
k:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = T
	goto a
E:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto l
	}
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ab, bo)
	a = m.M
	if bp != 0 {
		goto F
	}
	c = 299
	goto a
G:
	if j == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	X = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[65])))
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[66])))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bi, H, bj)
	a = m.M
	if p == 0 {
		goto E
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		k = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
	k = p
	goto e
i:
	if l2 != 1 {
		goto B
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	e = y
	goto f
j:
	bd = m.G1
	be = Fn2300(m, l3, l1+l2<<2, b+56, b+52, l2, F, bd+29004)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if be < 0 {
		goto G
	}
	if l2 != 0 {
		e = j
		goto f
	}
	if j != 0 {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 29004
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 102944
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, x+102398, b+32)
	a = m.M
	goto b
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto j
l:
	ac = Fn2176(m, H)
	a = m.M
	if ac != 0 {
		k = ac
		goto e
	}
	c = 299
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
C:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if ae == 0 {
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		l = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
	l = e
	goto d
J:
	ai = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[65])))
	I = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[67])))
	br = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bq, I, br)
	a = m.M
	if q == 0 {
		goto K
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		f = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
	f = q
n:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bw = m.G28
	if bv == bw {
		goto L
	}
	r = f
	aq = b + 60
	n = 0
	ar = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	d = Fn2169(m, r, aq, ar)
	a = m.M
	if n == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if d != 0 {
		goto N
	}
	c = 301
	goto a
K:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto p
	}
	bs = m.G17
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ak, bt)
	a = m.M
	if bu != 0 {
		goto O
	}
	c = 301
	goto a
p:
	al = Fn2176(m, I)
	a = m.M
	if al != 0 {
		f = al
		goto n
	}
	c = 301
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
L:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
P:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = an + 1
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	r = J
	aq = b + 56
	n = K
	ar = 2
	goto M
N:
	bx = m.G23
	if d == bx {
		goto r
	}
	by = m.G24
	if d == by {
		goto r
	}
	bz = m.G5
	if d != bz {
		goto R
	}
r:
	bA = m.G23
	ax = base.B2i32(d == bA)
S:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if ax == 0 {
		goto T
	}
	aA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[65])))
	L = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[66])))
	bC = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bB, L, bC)
	a = m.M
	if s == 0 {
		goto U
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		i = s
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + 1
	i = s
t:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bP = m.G28
	if bO == bP {
		goto V
	}
	o = 0
	v = i
	aZ = b + 60
	a0 = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	a1 = Fn2169(m, v, aZ, a0)
	a = m.M
	if o == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if a1 != 0 {
		l = a1
		goto d
	}
	c = 302
	goto a
R:
	aw = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto S
	}
	C = d
	D = 301
	goto D
T:
	A = 304
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[68])))
	g = Fn2166(m, bH)
	a = m.M
	if g == 0 {
		c = A
		goto a
	}
	bI = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[69])))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aF == 0 {
		goto X
	}
	bK = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, g, aE)
	a = m.M
	h = bK
Y:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto Z
	}
	if 1073741823 < B {
		goto v
	}
	aG = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	bM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bN = m.G28
	if bM == bN {
		goto aa
	}
	t = h
	aL = b + 60
	P = 0
	aM = -2147483648
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	u = Fn2169(m, t, aL, aM)
	a = m.M
	Fn2149(m, P)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if u == 0 {
		c = A
		goto a
	}
	aP = 0
	Fn2210(m, u, aP, aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		c = A
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	aS = 304
	if aR == 0 {
		S = u
		T = aS
		goto k
	}
	c = aS
	goto a
U:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto x
	}
	bD = m.G17
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aC, bE)
	a = m.M
	if bF != 0 {
		goto ac
	}
	c = 302
	goto a
x:
	aD = Fn2176(m, L)
	a = m.M
	if aD != 0 {
		i = aD
		goto t
	}
	c = 302
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
X:
	bL = m.Env.PyObject_GetAttr(m, g, aE)
	a = m.M
	h = bL
	goto Y
Z:
	if 1073741823 < B {
		c = A
		goto a
	}
	aT = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	aU = 304
	if aT != 0 {
		c = aU
		goto a
	}
	S = g
	T = aU
	goto k
aa:
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aH + 1
ad:
	aI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aI + 1
ae:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	t = N
	aL = b + 56
	P = O
	aM = 1
	goto ab
V:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aV {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aV + 1
af:
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aW {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW + 1
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto z
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	o = R
	v = Q
	aZ = b + 56
	a0 = 2
	goto W
}
func Fn2874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, b, i, be, q, r, l, bf, bg, S, bh, T, bi, U, s, V int32
	var bj, W, bk, X, t, Y, bl, Z, bm, aa, u, ab, bn, ac, bo, ad int32
	var v, ae, bp, af, bq, ag, w, ah, br, ai, bs, aj, x, ak, bt, al int32
	var bu, am, y, an, bv, ao, bw, ap, z, aq, bx, ar, by, as, A, at int32
	var bz, au, bA, av, bB, c, bC, aw, bD, ax, bE, ay, bF, az, bG, aA int32
	var bH, aB, bI, aC, bJ, aD, bK, aE, bL, d, aF, n, bM, bN, bO, B int32
	var C, o, aG, aH, aI, aJ, D, E, F, G, H, I, J, K, L, N int32
	var aK, bP, O, bQ, j, aL, aM, bR, bS, bT, aN, f, bU, bV, P, Q int32
	var aO, aP, aQ, aR, e, g, aS, aT, aU, bW, h, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, R, p, a9, ba, bb, bc int32
	var k, bX, bY, bZ, b0, b1 int64
	_ = bO
	bd = m.G0
	b = bd - 128
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	i = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	bX = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	if l3 == 0 {
		goto g
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < q {
		B = q
		goto b
	}
	if r == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	l = 0
	bf = m.G1
	bg = Fn2834(m, l3, l1+l2<<2, b+80, l, b+32, l, r, bf+68825, l)
	a = m.M
	if bg < l {
		B = q
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if S != 0 {
		s = S
		goto o
	}
	bh = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < T {
		goto p
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = T + 1
p:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	s = U
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if V != 0 {
		t = V
		goto q
	}
	bj = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < W {
		goto r
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = W + 1
r:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	t = X
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Y != 0 {
		u = Y
		goto s
	}
	bl = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Z {
		goto t
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = Z + 1
t:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	u = aa
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ab != 0 {
		v = ab
		goto u
	}
	bn = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ac {
		goto v
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ac + 1
v:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	v = ad
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ae != 0 {
		w = ae
		goto w
	}
	bp = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < af {
		goto x
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = af + 1
x:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	w = ag
w:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah != 0 {
		x = ah
		goto y
	}
	br = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ai {
		goto z
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ai + 1
z:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	x = aj
y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak != 0 {
		y = ak
		goto A
	}
	bt = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < al {
		goto B
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = al + 1
B:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	y = am
A:
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an != 0 {
		z = an
		goto C
	}
	bv = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ao {
		goto D
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao + 1
D:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	z = ap
C:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq != 0 {
		A = aq
		goto E
	}
	bx = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ar {
		goto F
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ar + 1
F:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	A = as
E:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at != 0 {
		D = t
		E = at
		F = s
		G = u
		H = v
		I = w
		J = x
		K = y
		L = z
		N = A
		goto i
	}
	bz = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < au {
		goto G
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = au + 1
G:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	D = t
	E = av
	F = s
	G = u
	H = v
	I = w
	J = x
	K = y
	L = z
	N = A
i:
	aK = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[76])))
	O = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[77])))
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bP, O, bQ)
	a = m.M
	if j == 0 {
		goto H
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		f = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
	f = j
j:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G28
	if bU == bV {
		goto I
	}
	e = 0
	g = f
	aS = b + 80 | 4
	aT = -2147483648
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	aU = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	h = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[79])))
	if h == 0 {
		goto K
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aV + 1
L:
	aW = m.Env.PyObject_Vectorcall(m, g, aS, aT, h)
	a = m.M
	if e == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if aW == 0 {
		goto a
	}
	a8 = aW
M:
	R = 0
N:
	p = *(*int32)(unsafe.Add(a, uint32(b+32+R)))
	if p == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	bb = R + 4
	if bb != 40 {
		R = bb
		goto N
	}
	bc = a8
O:
	m.G0 = b + 128
	return bc
b:
	C = B
P:
	o = *(*int32)(unsafe.Add(a, uint32(b+32+C)))
	if o == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	aI = C + 4
	if aI != 40 {
		C = aI
		goto P
	}
	aJ = m.G1
	Fn2729(m, aJ+68799, 718, aJ+2572)
	a = m.M
	bc = 0
	goto O
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 68825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, n+102398, b)
	a = m.M
	B = aF
	goto b
g:
	if l2 != 0 {
		goto h
	}
	bB = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bB)))
	if c < 1073741824 {
		goto Q
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC
R:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD
S:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
T:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
U:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bG
V:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
W:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
X:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
Y:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bK
m:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	D = d
	E = d
	F = d
	G = d
	H = d
	I = d
	J = d
	K = d
	L = d
	N = d
	goto i
Z:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = c + 9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	if c == 1073741815 {
		goto m
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = c + 10
	goto m
aa:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	if c < 1073741816 {
		goto Z
	}
	goto Y
ab:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	if c != 1073741817 {
		goto aa
	}
	goto X
ac:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	if c < 1073741818 {
		goto ab
	}
	goto W
ad:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	if c != 1073741819 {
		goto ac
	}
	goto V
ae:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	if c < 1073741820 {
		goto ad
	}
	goto U
af:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	if c != 1073741821 {
		goto ae
	}
	goto T
ag:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	if c < 1073741822 {
		goto af
	}
	goto S
Q:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	if c != 1073741823 {
		goto ag
	}
	goto R
a:
	a7 = m.G1
	Fn2729(m, a7+68799, 754, a7+2572)
	a = m.M
	a8 = 0
	goto M
H:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ah
	}
	bR = m.G17
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aM, bS)
	a = m.M
	if bT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aN = Fn2745(m, O)
	a = m.M
	if aN == 0 {
		goto a
	}
	f = aN
	goto j
I:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aO {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO + 1
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aP {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aP + 1
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	e = Q
	g = P
	aS = b + 80
	aT = 1
	goto J
K:
	if e == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn2880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, b, i, be, q, r, l, bf, bg, S, bh, T, bi, U, s, V int32
	var bj, W, bk, X, t, Y, bl, Z, bm, aa, u, ab, bn, ac, bo, ad int32
	var v, ae, bp, af, bq, ag, w, ah, br, ai, bs, aj, x, ak, bt, al int32
	var bu, am, y, an, bv, ao, bw, ap, z, aq, bx, ar, by, as, A, at int32
	var bz, au, bA, av, bB, c, bC, aw, bD, ax, bE, ay, bF, az, bG, aA int32
	var bH, aB, bI, aC, bJ, aD, bK, aE, bL, d, aF, n, bM, bN, bO, B int32
	var C, o, aG, aH, aI, aJ, D, E, F, G, H, I, J, K, L, N int32
	var aK, bP, O, bQ, j, aL, aM, bR, bS, bT, aN, f, bU, bV, P, Q int32
	var aO, aP, aQ, aR, e, g, aS, aT, aU, bW, h, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, R, p, a9, ba, bb, bc int32
	var k, bX, bY, bZ, b0, b1 int64
	_ = bO
	bd = m.G0
	b = bd - 128
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	i = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	bX = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	if l3 == 0 {
		goto g
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < q {
		B = q
		goto b
	}
	if r == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	l = 0
	bf = m.G1
	bg = Fn2834(m, l3, l1+l2<<2, b+80, l, b+32, l, r, bf+70786, l)
	a = m.M
	if bg < l {
		B = q
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if S != 0 {
		s = S
		goto o
	}
	bh = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < T {
		goto p
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = T + 1
p:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	s = U
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if V != 0 {
		t = V
		goto q
	}
	bj = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < W {
		goto r
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = W + 1
r:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	t = X
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Y != 0 {
		u = Y
		goto s
	}
	bl = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Z {
		goto t
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = Z + 1
t:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	u = aa
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ab != 0 {
		v = ab
		goto u
	}
	bn = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ac {
		goto v
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ac + 1
v:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	v = ad
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ae != 0 {
		w = ae
		goto w
	}
	bp = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < af {
		goto x
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = af + 1
x:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	w = ag
w:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah != 0 {
		x = ah
		goto y
	}
	br = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ai {
		goto z
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ai + 1
z:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	x = aj
y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak != 0 {
		y = ak
		goto A
	}
	bt = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < al {
		goto B
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = al + 1
B:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	y = am
A:
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an != 0 {
		z = an
		goto C
	}
	bv = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ao {
		goto D
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao + 1
D:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	z = ap
C:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq != 0 {
		A = aq
		goto E
	}
	bx = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ar {
		goto F
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ar + 1
F:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	A = as
E:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at != 0 {
		D = t
		E = at
		F = s
		G = u
		H = v
		I = w
		J = x
		K = y
		L = z
		N = A
		goto i
	}
	bz = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < au {
		goto G
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = au + 1
G:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	D = t
	E = av
	F = s
	G = u
	H = v
	I = w
	J = x
	K = y
	L = z
	N = A
i:
	aK = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[76])))
	O = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[77])))
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bP, O, bQ)
	a = m.M
	if j == 0 {
		goto H
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		f = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
	f = j
j:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G28
	if bU == bV {
		goto I
	}
	e = 0
	g = f
	aS = b + 80 | 4
	aT = -2147483648
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	aU = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	h = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[87])))
	if h == 0 {
		goto K
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aV + 1
L:
	aW = m.Env.PyObject_Vectorcall(m, g, aS, aT, h)
	a = m.M
	if e == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if aW == 0 {
		goto a
	}
	a8 = aW
M:
	R = 0
N:
	p = *(*int32)(unsafe.Add(a, uint32(b+32+R)))
	if p == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	bb = R + 4
	if bb != 40 {
		R = bb
		goto N
	}
	bc = a8
O:
	m.G0 = b + 128
	return bc
b:
	C = B
P:
	o = *(*int32)(unsafe.Add(a, uint32(b+32+C)))
	if o == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	aI = C + 4
	if aI != 40 {
		C = aI
		goto P
	}
	aJ = m.G1
	Fn2729(m, aJ+70760, 1094, aJ+2572)
	a = m.M
	bc = 0
	goto O
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70786
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, n+102398, b)
	a = m.M
	B = aF
	goto b
g:
	if l2 != 0 {
		goto h
	}
	bB = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bB)))
	if c < 1073741824 {
		goto Q
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC
R:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD
S:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
T:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
U:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bG
V:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
W:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
X:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
Y:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bK
m:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	D = d
	E = d
	F = d
	G = d
	H = d
	I = d
	J = d
	K = d
	L = d
	N = d
	goto i
Z:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = c + 9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	if c == 1073741815 {
		goto m
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = c + 10
	goto m
aa:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	if c < 1073741816 {
		goto Z
	}
	goto Y
ab:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	if c != 1073741817 {
		goto aa
	}
	goto X
ac:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	if c < 1073741818 {
		goto ab
	}
	goto W
ad:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	if c != 1073741819 {
		goto ac
	}
	goto V
ae:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	if c < 1073741820 {
		goto ad
	}
	goto U
af:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	if c != 1073741821 {
		goto ae
	}
	goto T
ag:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	if c < 1073741822 {
		goto af
	}
	goto S
Q:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	if c != 1073741823 {
		goto ag
	}
	goto R
a:
	a7 = m.G1
	Fn2729(m, a7+70760, 1131, a7+2572)
	a = m.M
	a8 = 0
	goto M
H:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ah
	}
	bR = m.G17
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aM, bS)
	a = m.M
	if bT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aN = Fn2745(m, O)
	a = m.M
	if aN == 0 {
		goto a
	}
	f = aN
	goto j
I:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aO {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO + 1
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aP {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aP + 1
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	e = Q
	g = P
	aS = b + 80
	aT = 1
	goto J
K:
	if e == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn2921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, be, b, D, E, F, X, G, bf, bg, Y, bh, Z, bi, aa, H int32
	var ab, bj, ac, bk, ad, I, ae, bl, af, bm, ag, J, ah, bn, ai, bo int32
	var aj, K, bp, q, bq, br, bs, r, ak, al, L, am, bt, k, bu, an int32
	var ao, bv, ap, bw, bx, aq, N, by, bz, l, O, P, Q, R, ar, bA int32
	var bB, S, bC, n, as, s, bD, bE, bF, t, at, au, u, av, aw, v int32
	var ax, ay, w, az, aA, aB, aC, bG, bH, bI, aD, c, T, d, aE, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, U, V, aF, aG, aH, aI, g, e, aJ int32
	var aK, aL, bR, i, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, x, aW int32
	var aX, h, f, aY, aZ, a0, a1, j, a2, o, y, a3, a4, z, a5, a6 int32
	var A, a7, a8, B, a9, ba, C, bb, bc, p int32
	var bd, bS, bT, bU int64
	_, _ = bs, bF
	W = 0
	be = m.G0
	b = be - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	D = m.G1
	bS = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	if l3 == W {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 37852
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 102944
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, s+102398, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aB = m.G1
	Fn2729(m, aB+37826, 2920, aB+2572)
	a = m.M
	p = 0
d:
	m.G0 = b + 128
	return p
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		p = o
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		p = o
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = o
	goto d
a:
	a2 = m.G1
	Fn2729(m, a2+37826, j, a2+2572)
	a = m.M
	o = 0
	goto s
n:
	T = 2952
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		h = c
		f = T
		goto b
	}
	aE = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[91])))
	bK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[92])))
	bL = m.Env.PyDict_SetItem(m, d, bJ, bK)
	a = m.M
	if bL < 0 {
		h = c
		f = T
		goto b
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[93])))
	bO = m.Env.PyDict_SetItem(m, d, bN, bA)
	a = m.M
	if bO < 0 {
		h = c
		f = T
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G28
	if bP == bQ {
		goto C
	}
	g = c
	e = 0
	aJ = b + 96 | 4
	aK = -2147483648
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aL = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	i = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[95])))
	if i == 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
F:
	aN = m.Env.PyObject_Vectorcall(m, g, aJ, aK, i)
	a = m.M
	if e == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto t
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if aN != 0 {
		o = aN
		goto s
	}
	j = 2950
	goto a
G:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto w
	}
	bG = m.G17
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, aC, bH)
	a = m.M
	if bI != 0 {
		goto H
	}
	j = 2950
	goto a
p:
	ar = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bB = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[76])))
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[77])))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bB, S, bC)
	a = m.M
	if n == 0 {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		c = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
	c = n
	goto n
q:
	if l2 != 1 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < am {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = am + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	bt = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(bt)))
	if k < 1073741824 {
		goto J
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
K:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	bv = *(*int32)(unsafe.Add(a, uint32(ao)))
	N = bv
L:
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	if 1073741823 < N {
		goto x
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = N + 1
x:
	l = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	O = l
	P = l
	Q = l
	R = l
	goto p
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
r:
	G = 0
	bf = m.G1
	bg = Fn2834(m, l3, l1+l2<<2, b+96, G, b+64, l2, E, bf+37852, G)
	a = m.M
	if bg < G {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y != 0 {
		H = Y
		goto M
	}
	bh = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Z {
		goto N
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = Z + 1
N:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	H = aa
M:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab != 0 {
		I = ab
		goto O
	}
	bj = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ac {
		goto P
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = ac + 1
P:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	I = ad
O:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae != 0 {
		J = ae
		goto Q
	}
	bl = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < af {
		goto R
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = af + 1
R:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	J = ag
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ah != 0 {
		K = ah
		goto S
	}
	bn = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ai {
		goto T
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ai + 1
T:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	K = aj
S:
	if l2 != 0 {
		O = K
		P = H
		Q = I
		R = J
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bp != 0 {
		O = K
		P = H
		Q = I
		R = J
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 37852
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 102944
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, q+102398, b+32)
	a = m.M
	goto e
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	goto r
V:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = k + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	if k < 1073741822 {
		goto W
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	goto x
J:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if k != 1073741823 {
		goto V
	}
	goto K
W:
	bx = m.G5
	aq = k + 3
	*(*int32)(unsafe.Add(a, uint32(bx))) = aq
	N = aq
	goto L
w:
	aD = Fn2745(m, S)
	a = m.M
	if aD != 0 {
		c = aD
		goto n
	}
	j = 2950
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
b:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if d == 0 {
		j = f
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		j = f
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		j = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = f
	goto a
C:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aF {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aF + 1
X:
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aG {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aG + 1
Y:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	g = U
	e = V
	aJ = b + 96
	aK = 1
	goto D
E:
	x = 2950
	if e == 0 {
		h = g
		f = x
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		h = g
		f = x
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		h = g
		f = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = g
	f = x
	goto b
}
func Fn2930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, l, bf, J, K, W, L, X, N, bg, bh, Y, bi, Z, bj int32
	var aa, n, ab, bk, ac, bl, ad, o, ae, bm, af, bn, ag, p, ah, bo int32
	var ai, bp, aj, q, bq, O, br, P, ak, Q, al, bs, g, bt, am, an int32
	var bu, ao, bv, bw, ap, R, bx, by, h, r, bz, bA, bB, s, t, u int32
	var v, aq, bC, bD, bE, S, bF, i, ar, as, bG, bH, bI, at, d, bJ int32
	var bK, T, U, au, av, aw, ax, c, e, ay, az, aA, bL, f, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, j, w, aO, aP, x int32
	var aQ, aR, y, aS, aT, z, aU, aV, A, aW, aX, B, aY, aZ, a0, C int32
	var bM, bN, bO, D, a1, a2, E, a3, a4, F, a5, a6, G, a7, a8, H int32
	var a9, ba, I, bb, bc, bd, k int32
	var V, bP, bQ, bR int64
	_, _ = bB, bO
	be = m.G0
	b = be - 128
	m.G0 = b
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	l = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	bP = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	if l3 == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto e
	}
	if J == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 68561
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21592
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, r+102398, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bd = m.G1
	Fn2729(m, bd+68535, 3361, bd+2572)
	a = m.M
	k = 0
c:
	m.G0 = b + 128
	return k
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 68561
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21592
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, C+102398, b+32)
	a = m.M
	goto e
d:
	aq = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[76])))
	S = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[77])))
	bF = *(*int32)(unsafe.Add(a, uint32(S)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bE, S, bF)
	a = m.M
	if i == 0 {
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		d = i
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
	d = i
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G28
	if bJ == bK {
		goto D
	}
	c = 0
	e = d
	ay = b + 96 | 4
	az = -2147483648
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	aA = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	f = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[101])))
	if f == 0 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
G:
	aC = m.Env.PyObject_Vectorcall(m, e, ay, az, f)
	a = m.M
	if c == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if aC == 0 {
		goto a
	}
	j = aC
H:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		k = j
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		k = j
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = j
	goto c
r:
	if l2 != 2 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	bs = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bs)))
	if g < 1073741824 {
		goto K
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
L:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	bu = *(*int32)(unsafe.Add(a, uint32(an)))
	R = bu
M:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	if 1073741823 < R {
		goto y
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = R + 1
y:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	s = h
	t = h
	u = h
	v = h
	goto d
s:
	N = 0
	bg = m.G1
	bh = Fn2834(m, l3, l1+l2<<2, b+96, N, b+64, l2, J, bg+68561, N)
	a = m.M
	if bh < N {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y != 0 {
		n = Y
		goto N
	}
	bi = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Z {
		goto O
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = Z + 1
O:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	n = aa
N:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab != 0 {
		o = ab
		goto P
	}
	bk = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ac {
		goto Q
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ac + 1
Q:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	o = ad
P:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae != 0 {
		p = ae
		goto R
	}
	bm = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < af {
		goto S
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = af + 1
S:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	p = ag
R:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah != 0 {
		q = ah
		goto T
	}
	bo = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ai {
		goto U
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = ai + 1
U:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	q = aj
T:
	if 1 < uint32(l2) {
		s = n
		t = q
		u = o
		v = p
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bq == 0 {
		a0 = l2
		goto u
	}
	O = l2 + 1
	if O == 2 {
		s = n
		t = q
		u = o
		v = p
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+64+O<<2)))
	if br == 0 {
		a0 = O
		goto u
	}
	s = n
	t = q
	u = o
	v = p
	goto d
t:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	goto s
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < W {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = W + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto t
X:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	if g < 1073741822 {
		goto Y
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	goto y
K:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	if g != 1073741823 {
		goto X
	}
	goto L
Y:
	bw = m.G5
	ap = g + 3
	*(*int32)(unsafe.Add(a, uint32(bw))) = ap
	R = ap
	goto M
a:
	aN = m.G1
	Fn2729(m, aN+68535, 3404, aN+2572)
	a = m.M
	j = 0
	goto H
C:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto Z
	}
	bG = m.G17
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, as, bH)
	a = m.M
	if bI == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	at = Fn2745(m, S)
	a = m.M
	if at == 0 {
		goto a
	}
	d = at
	goto v
D:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
aa:
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	c = U
	e = T
	ay = b + 96
	az = 1
	goto E
F:
	if c == 0 {
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, l, bf, J, K, W, L, X, N, bg, bh, Y, bi, Z, bj int32
	var aa, n, ab, bk, ac, bl, ad, o, ae, bm, af, bn, ag, p, ah, bo int32
	var ai, bp, aj, q, bq, O, br, P, ak, Q, al, bs, g, bt, am, an int32
	var bu, ao, bv, bw, ap, R, bx, by, h, r, bz, bA, bB, s, t, u int32
	var v, aq, bC, bD, bE, S, bF, i, ar, as, bG, bH, bI, at, d, bJ int32
	var bK, T, U, au, av, aw, ax, c, e, ay, az, aA, bL, f, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, j, w, aO, aP, x int32
	var aQ, aR, y, aS, aT, z, aU, aV, A, aW, aX, B, aY, aZ, a0, C int32
	var bM, bN, bO, D, a1, a2, E, a3, a4, F, a5, a6, G, a7, a8, H int32
	var a9, ba, I, bb, bc, bd, k int32
	var V, bP, bQ, bR int64
	_, _ = bB, bO
	be = m.G0
	b = be - 128
	m.G0 = b
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	l = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	bP = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	if l3 == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto e
	}
	if J == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 71047
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21592
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, r+102398, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bd = m.G1
	Fn2729(m, bd+71021, 4092, bd+2572)
	a = m.M
	k = 0
c:
	m.G0 = b + 128
	return k
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 71047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21592
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, C+102398, b+32)
	a = m.M
	goto e
d:
	aq = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[76])))
	S = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[77])))
	bF = *(*int32)(unsafe.Add(a, uint32(S)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bE, S, bF)
	a = m.M
	if i == 0 {
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		d = i
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
	d = i
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G28
	if bJ == bK {
		goto D
	}
	c = 0
	e = d
	ay = b + 96 | 4
	az = -2147483648
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	aA = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	f = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[107])))
	if f == 0 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
G:
	aC = m.Env.PyObject_Vectorcall(m, e, ay, az, f)
	a = m.M
	if c == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if aC == 0 {
		goto a
	}
	j = aC
H:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		k = j
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		k = j
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = j
	goto c
r:
	if l2 != 2 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	bs = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bs)))
	if g < 1073741824 {
		goto K
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
L:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	bu = *(*int32)(unsafe.Add(a, uint32(an)))
	R = bu
M:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	if 1073741823 < R {
		goto y
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = R + 1
y:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	s = h
	t = h
	u = h
	v = h
	goto d
s:
	N = 0
	bg = m.G1
	bh = Fn2834(m, l3, l1+l2<<2, b+96, N, b+64, l2, J, bg+71047, N)
	a = m.M
	if bh < N {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y != 0 {
		n = Y
		goto N
	}
	bi = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Z {
		goto O
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = Z + 1
O:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	n = aa
N:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab != 0 {
		o = ab
		goto P
	}
	bk = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ac {
		goto Q
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ac + 1
Q:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	o = ad
P:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae != 0 {
		p = ae
		goto R
	}
	bm = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < af {
		goto S
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = af + 1
S:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	p = ag
R:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah != 0 {
		q = ah
		goto T
	}
	bo = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ai {
		goto U
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = ai + 1
U:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	q = aj
T:
	if 1 < uint32(l2) {
		s = n
		t = q
		u = o
		v = p
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bq == 0 {
		a0 = l2
		goto u
	}
	O = l2 + 1
	if O == 2 {
		s = n
		t = q
		u = o
		v = p
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+64+O<<2)))
	if br == 0 {
		a0 = O
		goto u
	}
	s = n
	t = q
	u = o
	v = p
	goto d
t:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	goto s
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < W {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = W + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto t
X:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	if g < 1073741822 {
		goto Y
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	goto y
K:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	if g != 1073741823 {
		goto X
	}
	goto L
Y:
	bw = m.G5
	ap = g + 3
	*(*int32)(unsafe.Add(a, uint32(bw))) = ap
	R = ap
	goto M
a:
	aN = m.G1
	Fn2729(m, aN+71021, 4137, aN+2572)
	a = m.M
	j = 0
	goto H
C:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto Z
	}
	bG = m.G17
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, as, bH)
	a = m.M
	if bI == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	at = Fn2745(m, S)
	a = m.M
	if at == 0 {
		goto a
	}
	d = at
	goto v
D:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
aa:
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	c = U
	e = T
	ay = b + 96
	az = 1
	goto E
F:
	if c == 0 {
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn3295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, F, b, G, k, l, o, H, I, d, f, J, K, L, g, p int32
	var c, q, r, N, O, h, s, t, u, v, w, x, y, i, P, Q int32
	var R, z, A, B, e, C, D, E, j int32
	var S int64
	_, _ = L, R
	n = 0
	F = m.G0
	b = F - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	G = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	if l3 == n {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 47552
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 102944
	P = m.G15
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+102398, b)
	a = m.M
a:
	E = m.G1
	Fn3161(m, E+47519, 338, E+811)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
d:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		j = e
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = e
	goto c
k:
	B = m.G1
	Fn3161(m, B+47519, 340, B+811)
	a = m.M
	e = 0
	goto d
l:
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
m:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, O, b+56, int32(-2147483647), r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto g
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if h == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto h
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	w = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
		e = w
		goto d
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(y))) = x + 1
	e = y
	goto d
e:
	if l2 != 1 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
f:
	H = m.G1
	I = Fn3268(m, l3, l1+l2<<2, b+56, b+52, l2, k, H+47552)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I < 0 {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 47552
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	J = m.G15
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, f+102398, b+32)
	a = m.M
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < o {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = o + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn4812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, b, Y, be, u, Z, H, aa, I, ab, bf, bg, J, ac, K, ad int32
	var v, bh, bi, bj, bk, bl, ae, L, N, af, bm, ag, ah, O, n, o int32
	var bn, bo, bp, bq, ai, f, br, bs, aj, g, h, bt, P, j, bu, ak int32
	var Q, al, R, am, bv, w, d, e, an, bw, bx, S, T, ao, ap, aq int32
	var ar, q, p, as, at, k, au, av, aw, ax, by, ay, x, az, aA, aB int32
	var aC, aD, aE, r, bz, l, i, bA, aF, bB, bC, bD, bE, bF, U, aG int32
	var aH, V, bG, aI, W, aJ, bH, bI, X, bJ, y, aK, z, aL, aM, aN int32
	var aO, A, aP, aQ, aR, aS, aT, aU, aV, B, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, bK, c, C, a4, a5, D, a6, a7, s, E, bL, bM, bN, F int32
	var a8, a9, G, ba, bb, bc, t int32
	var bO int64
	_, _ = bj, bN
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bO = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	if l3 == 0 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto t
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto u
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 40885
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21592
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, v+102398, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	bc = m.G1
	Fn4721(m, bc+40878, 24, bc+2237)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 40885
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21592
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, E+102398, b+32)
	a = m.M
	goto c
D:
	s = n + 2
	goto b
E:
	s = n + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+87)))
	if bs&1 != 0 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
	c = f
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		t = c
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		t = c
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		t = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = c
	goto e
v:
	ae = (2 - l2) & 3
	if ae == 0 {
		O = l2
		goto G
	}
	L = l2
	N = b + 72 + l2<<2
	af = ae
H:
	bm = *(*int32)(unsafe.Add(a, uint32(N)))
	if bm == 0 {
		s = L
		goto b
	}
	ag = L + 1
	ah = af + -1
	if ah != 0 {
		L = ag
		N = N + 4
		af = ah
		goto H
	}
	O = ag
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = O
	o = b + 72 + O<<2
I:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if bn == 0 {
		s = n
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bo != 0 {
		goto J
	}
	s = n + 1
	goto b
A:
	bk = m.G1
	bl = Fn4805(m, l3, Z, b+56, b+72, l2, u, bk+40885)
	a = m.M
	if bl < 0 {
		goto c
	}
	goto v
t:
	if l2 != 2 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto f
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	bf = m.G1
	bg = Fn4805(m, l3, Z, b+56, b+72, l2, u, bf+40885)
	a = m.M
	if bg < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto u
J:
	bp = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bp == 0 {
		goto D
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bq == 0 {
		goto E
	}
	ai = n + 4
	if ai != 2 {
		n = ai
		o = o + 16
		goto I
	}
	goto f
F:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(h)+92))
	P = bt
O:
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	if j == 0 {
		goto P
	}
	bu = m.G5
	if j != bu {
		goto Q
	}
P:
	ak = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ak != 0 {
		P = ak
		goto O
	}
	Q = 0
	w = Q
	d = Q
	e = Q
R:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
S:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bx = m.G28
	if bw == bx {
		goto T
	}
	q = g
	p = 0
	as = b + 60
	at = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	k = Fn4720(m, q, as, at)
	a = m.M
	if p == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	by = m.G1
	if k == 0 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+92))
	x = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = w
	if x == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if e != 0 {
		goto W
	}
	c = k
	goto a
Q:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = al + 1
X:
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Y:
	bv = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	w = j
	d = R
	e = bv
	goto R
T:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	q = S
	p = T
	as = b + 56
	at = 2
	goto U
V:
	r = *(*int32)(unsafe.Add(a, uint32(h)+88))
	bz = m.G35
	if r == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	if l != i {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = 0
	z = r
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aN + 1
ad:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = w
	if A == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if e == 0 {
		c = f
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		c = f
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = f
	goto a
W:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(aD <= 1073741823) {
		c = k
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		c = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = k
	goto a
g:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+92))
	B = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = w
	if B == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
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
	if k != 0 {
		goto ae
	}
	a0 = 31
af:
	if k != 0 {
		goto ag
	}
	a1 = by + 2237
ah:
	if e == 0 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bK = m.G1
	Fn4721(m, bK+40878, a0, a1)
	a = m.M
	c = 0
	goto a
ab:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bA)+84))
	if aF&67108864 == 0 {
		goto ai
	}
	bB = Fn4813(m, l, i)
	a = m.M
	X = bB
y:
	if X == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+88))
	y = bJ
z:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aK
	if y == aK {
		goto n
	}
	z = y
	goto ac
ai:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+84))
	if -1 < bD {
		goto h
	}
	if -1 < aF {
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if bE&1073741824 == 0 {
		goto h
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if bF&64 == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if U == 0 {
		goto aj
	}
	aG = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aG < 1 {
		goto g
	}
	aH = aG
	V = U + 16
ak:
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if bG == i {
		y = r
		goto z
	}
	aI = aH + -1
	if aI == 0 {
		goto g
	}
	aH = aI
	V = V + 4
	goto ak
h:
	bI = m.Env.PyErr_GivenExceptionMatches(m, l, i)
	a = m.M
	X = bI
	goto y
aj:
	W = l
al:
	if W == 0 {
		goto am
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aJ != i {
		W = aJ
		goto al
	}
	y = r
	goto z
am:
	bH = m.G20
	X = base.B2i32(i == bH)
	goto y
ae:
	a0 = 0
	goto af
ag:
	a1 = 0
	goto ah
}
func Fn4928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, b, Y, bd, u, Z, H, aa, I, ab, be, bf, J, ac, K, ad int32
	var v, bg, bh, bi, bj, bk, ae, L, N, af, bl, ag, ah, O, n, o int32
	var bm, bn, bo, bp, ai, f, i, g, bq, P, j, br, aj, Q, ak, R int32
	var al, bs, w, c, d, am, bt, bu, S, T, an, ao, ap, aq, ar, p int32
	var q, as, k, at, au, av, aw, bv, ax, x, ay, az, aA, aB, aC, aD int32
	var r, bw, l, h, bx, aE, by, bz, bA, bB, bC, U, aF, V, aG, bD int32
	var aH, W, aI, bE, bF, X, bG, y, aJ, z, aK, aL, aM, aN, A, aO int32
	var aP, aQ, aR, aS, aT, aU, B, aV, aW, aX, aY, aZ, a0, a1, a2, bH int32
	var e, C, a3, a4, D, a5, a6, s, E, bI, bJ, bK, F, a7, a8, G int32
	var a9, ba, bb, t int32
	var bL int64
	_, _ = bi, bK
	bc = m.G0
	b = bc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	bL = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	if l3 == 0 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto t
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto u
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 31138
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21592
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+102398, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	bb = m.G1
	Fn4841(m, bb+31131, 103, bb+890)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 31138
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21592
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, E+102398, b+32)
	a = m.M
	goto c
D:
	s = n + 2
	goto b
E:
	s = n + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(g)+92))
	P = bq
F:
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	if j == 0 {
		goto G
	}
	br = m.G5
	if j != br {
		goto H
	}
G:
	aj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aj != 0 {
		P = aj
		goto F
	}
	Q = 0
	w = Q
	c = Q
	d = Q
I:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
J:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bu = m.G28
	if bt == bu {
		goto K
	}
	ar = b + 60
	p = 0
	q = f
	as = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	k = Fn4847(m, q, ar, as)
	a = m.M
	if p == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	bv = m.G1
	if k == 0 {
		goto M
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+92))
	x = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = w
	if x == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if c == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if d == 0 {
		e = k
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		e = k
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		e = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = k
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		t = e
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		t = e
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		t = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = e
	goto e
w:
	ae = (2 - l2) & 3
	if ae == 0 {
		O = l2
		goto N
	}
	L = l2
	N = b + 72 + l2<<2
	af = ae
O:
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if bl == 0 {
		s = L
		goto b
	}
	ag = L + 1
	ah = af + -1
	if ah != 0 {
		L = ag
		N = N + 4
		af = ah
		goto O
	}
	O = ag
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = O
	o = b + 72 + O<<2
P:
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if bm == 0 {
		s = n
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bn != 0 {
		goto Q
	}
	s = n + 1
	goto b
A:
	bj = m.G1
	bk = Fn4920(m, l3, Z, b+56, b+72, l2, u, bj+31138)
	a = m.M
	if bk < 0 {
		goto c
	}
	goto w
t:
	if l2 != 2 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto f
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	be = m.G1
	bf = Fn4920(m, l3, Z, b+56, b+72, l2, u, be+31138)
	a = m.M
	if bf < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto u
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bo == 0 {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bp == 0 {
		goto E
	}
	ai = n + 4
	if ai != 2 {
		n = ai
		o = o + 16
		goto P
	}
	goto f
H:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
V:
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
W:
	bs = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	w = j
	c = R
	d = bs
	goto I
K:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
X:
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	ar = b + 56
	p = T
	q = S
	as = 2
	goto L
M:
	r = *(*int32)(unsafe.Add(a, uint32(g)+88))
	bw = m.G35
	if r == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int32)(unsafe.Add(a, uint32(bw)))
	if l != h {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = 0
	z = r
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = w
	if A == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d != 0 {
		goto ac
	}
	e = i
	goto a
g:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+92))
	B = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = w
	if B == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	if c == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if k != 0 {
		goto ad
	}
	aZ = 109
ae:
	if k != 0 {
		goto af
	}
	a0 = bv + 890
ag:
	if d == 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bH = m.G1
	Fn4841(m, bH+31131, aZ, a0)
	a = m.M
	e = 0
	goto a
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bx)+84))
	if aE&67108864 == 0 {
		goto ah
	}
	by = Fn4863(m, l, h)
	a = m.M
	X = by
y:
	if X == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)+88))
	y = bG
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = aJ
	if y == aJ {
		goto n
	}
	z = y
	goto aa
ah:
	bz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+84))
	if -1 < bA {
		goto h
	}
	if -1 < aE {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if bB&1073741824 == 0 {
		goto h
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if bC&64 == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if U == 0 {
		goto ai
	}
	aF = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aF < 1 {
		goto g
	}
	V = U + 16
	aG = aF
aj:
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	if bD == h {
		y = r
		goto z
	}
	aH = aG + -1
	if aH == 0 {
		goto g
	}
	V = V + 4
	aG = aH
	goto aj
h:
	bF = m.Env.PyErr_GivenExceptionMatches(m, l, h)
	a = m.M
	X = bF
	goto y
ai:
	W = l
ak:
	if W == 0 {
		goto al
	}
	aI = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aI != h {
		W = aI
		goto ak
	}
	y = r
	goto z
al:
	bE = m.G20
	X = base.B2i32(h == bE)
	goto y
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(aS <= 1073741823) {
		e = i
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = i
	goto a
ad:
	aZ = 0
	goto ae
af:
	a0 = 0
	goto ag
}
func Fn4980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, E, bb, F, G, Y, H, Z, I, aa, J, ab, bc, bd, ac int32
	var be, r, ad, i, bf, K, bg, L, bh, s, ae, N, O, af, P, ag int32
	var Q, ah, bi, t, ai, j, bj, aj, ak, bk, bl, bm, f, al, bn, bo int32
	var bp, bq, R, br, k, am, an, bs, bt, bu, ao, c, bv, bw, S, T int32
	var ap, aq, ar, as, l, g, at, au, n, av, aw, ax, ay, az, bx, U int32
	var by, o, aA, aB, bz, bA, bB, aC, d, bC, bD, V, W, aD, aE, aF int32
	var aG, p, aH, h, aI, aJ, aK, aL, aM, aN, aO, u, aP, aQ, aR, e int32
	var v, aS, aT, w, aU, aV, x, aW, aX, y, aY, aZ, X, z, bE, bF int32
	var bG, A, a0, a1, B, a2, a3, C, a4, a5, D, a6, a7, a8, q int32
	var a9, bH, bI int64
	_, _, _ = bj, bm, bG
	ba = m.G0
	b = ba - 112
	m.G0 = b
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	E = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	bH = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	if l3 == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 65268
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	bj = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto E
	}
	aj = j + 4913
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 3 {
		goto G
	}
	ak = 4
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, j+102398, b)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	a8 = m.G1
	Fn4841(m, a8+65261, 557, a8+890)
	a = m.M
	q = 0
c:
	m.G0 = b + 112
	return q
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 65268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21592
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, z+102398, b+32)
	a = m.M
	goto d
a:
	al = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[118])))
	R = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[119])))
	br = *(*int32)(unsafe.Add(a, uint32(R)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bq, R, br)
	a = m.M
	if k == 0 {
		goto I
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		c = k
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = am + 1
	c = k
u:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G28
	if bv == bw {
		goto J
	}
	l = c
	g = 0
	at = b + 84
	au = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	n = Fn4847(m, l, at, au)
	a = m.M
	if g == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if n == 0 {
		goto j
	}
	az = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[118])))
	U = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[120])))
	by = *(*int32)(unsafe.Add(a, uint32(U)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bx, U, by)
	a = m.M
	if o == 0 {
		goto L
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		d = o
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA + 1
	d = o
w:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = m.G28
	if bC == bD {
		goto M
	}
	p = d
	aH = b + 80 | 4
	h = 0
	aI = -2147483644
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	aJ = Fn4847(m, p, aH, aI)
	a = m.M
	if h == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if aJ != 0 {
		u = aJ
		goto O
	}
y:
	aO = m.G1
	Fn4841(m, aO+65261, 564, aO+890)
	a = m.M
	u = 0
O:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		e = u
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		e = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = u
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		q = e
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		q = e
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = e
	goto c
p:
	switch l2 + -3 {
	case 0:
		N = 0
		goto z
	case 1:
		goto P
	default:
		goto D
	}
q:
	bc = m.G1
	bd = Fn4920(m, l3, l1+l2<<2, b+80, b+64, l2, F, bc+65268)
	a = m.M
	if bd < 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac != 0 {
		i = ac
		goto Q
	}
	be = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[117])))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	i = r
Q:
	if 2 < uint32(l2) {
		f = i
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bf != 0 {
		goto S
	}
	X = l2
	goto h
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	goto q
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	goto r
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto s
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto t
S:
	K = l2 + 1
	if K == 3 {
		f = i
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+64+K<<2)))
	if bg == 0 {
		X = K
		goto h
	}
	L = l2 + 2
	if L == 3 {
		f = i
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+64+L<<2)))
	if bh == 0 {
		X = L
		goto h
	}
	f = i
	goto a
z:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	if N != 0 {
		f = N
		goto a
	}
	bi = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[117])))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	f = t
	goto a
P:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	N = s
	goto z
E:
	aj = j + 5666
	goto F
G:
	ak = 3
	goto H
j:
	aR = m.G1
	Fn4841(m, aR+65261, 563, aR+890)
	a = m.M
	e = 0
	goto l
I:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto ac
	}
	bs = m.G17
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, an, bt)
	a = m.M
	if bu == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ao = Fn4865(m, R)
	a = m.M
	if ao == 0 {
		goto j
	}
	c = ao
	goto u
J:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
ae:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto A
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	l = S
	g = T
	at = b + 80
	au = 2
	goto K
L:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto af
	}
	bz = m.G17
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aB, bA)
	a = m.M
	if bB == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aC = Fn4865(m, U)
	a = m.M
	if aC == 0 {
		goto y
	}
	d = aC
	goto w
M:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	p = V
	aH = b + 80
	h = W
	aI = 5
	goto N
}
func Fn5954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bg, b, bh, L, N, ac, O, bi, bj, l, y, bk, bl, bm, z int32
	var ad, c, bn, bo, ae, bp, bq, A, br, bs, bt, af, ag, ah, bu, P int32
	var e, bv, ai, aj, bw, bx, f, by, bz, bA, bB, ak, al, am, an, ao int32
	var Q, ap, aq, ar, bC, n, as, bD, bE, g, at, au, av, aw, bF, bG int32
	var ax, ay, az, bH, R, B, aA, p, aB, aC, j, bI, aD, bJ, aE, bK int32
	var bL, k, bM, aF, bN, aG, bO, bP, d, aH, aI, aJ, S, bQ, aK, aL int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, C, b2, D, T, aM int32
	var h, q, b3, b4, b5, i, aN, aO, aP, aQ, b6, b7, aR, b8, b9, U int32
	var aS, aT, aU, aV, aW, ca, aX, aY, aZ, a0, V, W, X, Y, Z, a1 int32
	var r, s, t, a2, a3, E, F, a4, u, v, w, a5, a6, G, H, a7 int32
	var a8, a9, ba, aa, I, J, bb, bc, o, K, bd, be, bf, x int32
	var cb int64
	_, _ = bm, bt
	ab = 0
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bh = m.G1
	cb = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == ab {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 102944
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+102398, b)
	a = m.M
a:
	bf = m.G1
	Fn5790(m, bf+86151, 188, bf+1713)
	a = m.M
	x = 0
b:
	m.G0 = b + 80
	return x
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		x = o
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		x = o
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		x = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = o
	goto b
p:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		o = I
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		o = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	o = I
	goto c
f:
	I = 0
	J = aa
	goto p
q:
	ba = m.G1
	Fn5790(m, ba+86151, a8, ba+1713)
	a = m.M
	aa = a9
	goto f
d:
	a7 = m.G1
	Fn5790(m, a7+86151, G, a7+1713)
	a = m.M
	aa = H
	goto f
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		G = v
		H = w
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		G = v
		H = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	G = v
	H = w
	goto d
r:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if am != 0 {
		goto H
	}
	j = e
h:
	bI = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[126])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aE == 0 {
		goto I
	}
	bK = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	k = bK
J:
	if k != 0 {
		goto K
	}
	a8 = 192
	a9 = j
	goto q
L:
	al = m.G1
	Fn5790(m, al+86151, 189, al+1713)
	a = m.M
	o = 0
	goto c
i:
	bv = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[122])))
	aj = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if aj == 0 {
		goto M
	}
	bw = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	f = bw
N:
	if f != 0 {
		goto O
	}
	a8 = 190
	a9 = e
	goto q
P:
	ah = m.Env.PyObject_Str(m, c)
	a = m.M
	if ah == 0 {
		goto L
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = bu
	e = ah
	goto i
Q:
	if l == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
j:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G11
	if bn != bo {
		goto P
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = m.G11
	if 1073741823 < ae {
		P = bp
		e = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
	bq = m.G11
	P = bq
	e = c
	goto i
n:
	if l2 != 1 {
		goto G
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	c = z
	goto j
o:
	O = 0
	bi = m.G1
	bj = Fn5908(m, l3, l1+l2<<2, b+64, O, b+60, l2, L, bi+86199, O)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bj < O {
		goto Q
	}
	if l2 != 0 {
		c = l
		goto j
	}
	if l != 0 {
		c = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 102944
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, y+102398, b+32)
	a = m.M
	goto a
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto o
M:
	bx = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	f = bx
	goto N
O:
	by = m.G23
	if f == by {
		goto t
	}
	bz = m.G24
	if f == bz {
		goto t
	}
	bA = m.G5
	if f != bA {
		goto T
	}
t:
	bB = m.G23
	am = base.B2i32(f == bB)
	goto r
T:
	ak = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ak {
		am = ak
		goto r
	}
	u = f
	v = 190
	w = e
	goto g
e:
	a4 = m.G1
	Fn5790(m, a4+86151, F, a4+1713)
	a = m.M
	aa = E
	goto f
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		E = s
		F = t
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		E = s
		F = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	E = s
	F = t
	goto e
u:
	if 1073741823 < W {
		goto v
	}
	a1 = W + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	if V == 0 {
		E = Y
		F = Z
		goto e
	}
	r = V
	s = Y
	t = Z
	goto k
U:
	V = 0
	W = aq
	X = c
	Y = e
	Z = 191
	goto u
H:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		aq = Q
		goto V
	}
	ap = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	aq = ap
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ar = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	n = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[124])))
	if n == 0 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
W:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[125])))
	g = m.Env.PyObject_VectorcallMethod(m, bE, b+64, int32(-2147483647), n)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if g == 0 {
		G = 191
		H = e
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = m.G11
	if bF != bG {
		goto X
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if ax <= 1073741823 {
		goto Y
	}
	p = g
l:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		j = p
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		j = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = p
	goto h
y:
	if 1073741823 < R {
		p = B
		goto l
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		p = B
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = B
	goto l
X:
	az = m.Env.PyObject_Str(m, g)
	a = m.M
	if az != 0 {
		goto Z
	}
	u = g
	v = 191
	w = e
	goto g
Y:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	R = ay
	B = g
	goto y
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	R = bH
	B = az
	goto y
I:
	bL = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	k = bL
	goto J
K:
	bM = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[127])))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aG == 0 {
		goto aa
	}
	bO = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, k, aF)
	a = m.M
	d = bO
ab:
	aH = 192
	if d != 0 {
		goto ac
	}
	r = k
	s = j
	t = aH
	goto k
aa:
	bP = m.Env.PyObject_GetAttr(m, k, aF)
	a = m.M
	d = bP
	goto ab
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = m.G11
	if S != bQ {
		goto ad
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK <= 1073741823 {
		goto ae
	}
	h = d
m:
	q = m.Env.PyObject_Repr(m, j)
	a = m.M
	if q != 0 {
		goto af
	}
	r = h
	s = j
	t = aH
	goto k
A:
	if 1073741823 < T {
		h = D
		goto m
	}
	aM = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		h = D
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = D
	goto m
ad:
	bR = m.G25
	if S != bR {
		goto ag
	}
	bS = m.G25
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+44))
	bU = m.T0[bT].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = bU
B:
	if C != 0 {
		goto ah
	}
	u = d
	v = 192
	w = j
	goto g
ae:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	D = d
	T = aL
	goto A
ag:
	bV = m.G22
	if S == bV {
		bW = m.G22
		bX = *(*int32)(unsafe.Add(a, uint32(bW)+44))
		bY = m.T0[bX].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		C = bY
		goto B
	}
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[128])))
	b1 = m.Env.PyObject_Format(m, d, b0)
	a = m.M
	C = b1
	goto B
ah:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	D = C
	T = b2
	goto A
af:
	b3 = m.G5
	if q != b3 {
		i = q
		goto ai
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[129])))
	i = b5
ai:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aN + 1
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	aQ = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = 2
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aT = 25
	aU = 31
	aV = 7
	aW = Fn5915(m, b+64, 4, b8+b9+U, aS<<(uint(aT)%32)>>(uint(aU)%32)+int32(uint32(aS)>>(uint(U)%32))&aV|(aR<<(uint(aT)%32)>>(uint(aU)%32)+int32(uint32(aR)>>(uint(U)%32))&aV))
	a = m.M
	if aW == 0 {
		ca = *(*int32)(unsafe.Add(a, uint32(i)))
		V = h
		W = ca
		X = i
		Y = j
		Z = 192
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto E
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	I = aW
	J = j
	goto p
}
func Fn8028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, b, n, bg, o, ac, F, ad, G, ae, H, af, I, ag, J, ah int32
	var K, ai, bh, bi, L, aj, N, ak, O, al, P, am, Q, an, R, ao int32
	var p, bj, bk, bl, bm, bn, ap, S, aq, T, bo, ar, as, U, f, g int32
	var bp, bq, br, bs, at, au, q, V, W, X, Y, Z, aa, av, bt, aw int32
	var ax, d, bu, bv, ay, az, aA, aB, c, aC, aD, aE, aF, aG, aH, bw int32
	var h, bx, by, bz, bA, bB, r, aI, aJ, i, aK, aL, aM, aN, aO, aP int32
	var e, s, aQ, aR, t, aS, aT, u, aU, aV, v, aW, aX, w, aY, aZ int32
	var x, a0, a1, j, y, bC, bD, bE, z, a2, a3, A, a4, a5, B, a6 int32
	var a7, C, a8, a9, D, ba, bb, E, bc, bd, be, k int32
	var ab, bF, bG, bH, l int64
	_, _, _ = bl, bu, bE
	bf = m.G0
	b = bf - 128
	m.G0 = b
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	n = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	bF = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto r
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 60613
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21592
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, p+102398, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	be = m.G1
	Fn7741(m, be+60580, 476, be+1683)
	a = m.M
	k = 0
d:
	m.G0 = b + 128
	return k
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 60613
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21592
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+102398, b+32)
	a = m.M
	goto b
D:
	j = g + 2
	goto a
E:
	j = g + 3
	goto a
e:
	au = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[136])))
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[137])))
	if av < 1 {
		goto x
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bt != 44 {
		goto x
	}
	aw = m.G1
	ax = av + -1
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[137]))) = ax
	d = *(*int32)(unsafe.Add(a, uint32(aw+927092+ax<<2)+2692))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	bu = m.Env.PyObject_Init(m, d, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aa
	aC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aC {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aC + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Z
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Y
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aG {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aG + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
L:
	bw = m.G2
	h = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	by = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	r = Fn7978(m, bx, bw+4268, by, c, bz, bA, bB)
	a = m.M
	if r == 0 {
		i = c
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		e = r
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ == 0 {
		aO = c
		aP = r
		goto y
	}
	e = r
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if x == 0 {
		k = e
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		k = e
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = e
	goto d
z:
	ap = (2 - l2) & 3
	if ap == 0 {
		U = l2
		goto M
	}
	S = b + 96 + l2<<2
	aq = ap
	T = l2
N:
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if bo == 0 {
		j = T
		goto a
	}
	ar = T + 1
	as = aq + -1
	if as != 0 {
		S = S + 4
		aq = as
		T = ar
		goto N
	}
	U = ar
M:
	if uint32(l2+-3) < 3 {
		goto e
	}
	f = b + 96 + U<<2
	g = U
O:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if bp == 0 {
		j = g
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bq != 0 {
		goto P
	}
	j = g + 1
	goto a
A:
	bm = m.G1
	bn = Fn7951(m, l3, ac, b+64, b+96, l2, o, bm+60613)
	a = m.M
	if bn < 0 {
		goto b
	}
	goto z
r:
	if l2 != 6 {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	goto e
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	bh = m.G1
	bi = Fn7951(m, l3, ac, b+64, b+96, l2, o, bh+60613)
	a = m.M
	if bi < 0 {
		goto b
	}
	if 5 < uint32(l2) {
		goto e
	}
	goto z
t:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	goto s
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	goto t
v:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto u
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	goto v
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	goto w
P:
	br = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if br == 0 {
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bs == 0 {
		goto E
	}
	at = g + 4
	if at != 6 {
		f = f + 16
		g = at
		goto O
	}
	goto e
y:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	e = aP
	goto f
l:
	aK = m.G1
	Fn7741(m, aK+60580, 476, aK+1683)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		e = 0
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	aN = 0
	if aM != 0 {
		e = aN
		goto f
	}
	aO = i
	aP = aN
	goto y
x:
	bv = *(*int32)(unsafe.Add(a, uint32(q)+152))
	ay = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if ay != 0 {
		c = ay
		goto F
	}
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		i = az
		goto l
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	i = aB
	goto l
}
func Fn8399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bh, b, bi, aa, ab, ah, ac, bj, bk, v, E, bl, bm, bn, F int32
	var ai, f, bo, aj, bp, ak, bq, G, br, bs, bt, al, am, bu, j, an int32
	var C, bv, ao, bw, ap, bx, by, c, H, aq, ar, as, at, au, av, aw int32
	var ax, bz, ay, bA, az, bB, bC, d, aA, B, bD, bE, bF, bG, aB, aC int32
	var I, aD, w, aE, bH, ad, aF, bI, bJ, h, ae, bK, aG, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, J, aH, e, bW, aI, bX, aJ, bY int32
	var bZ, x, y, b0, K, b1, b2, b3, aK, g, aL, aM, b4, L, b5, b6 int32
	var b7, aN, i, b8, aO, b9, aP, ca, cb, n, cc, N, cd, ce, cf, aQ int32
	var o, aR, aS, O, cg, ch, ci, cj, aT, ck, cl, cm, cn, P, Q, R int32
	var S, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, T, U, V int32
	var af, a6, a7, a8, p, k, q, l, r, s, t, u, a9, W, X, Y int32
	var ba, bb, z, A, bc, bd, Z, be, bf, bg, D int32
	var co int64
	_, _ = bn, bt
	ag = 0
	bh = m.G0
	b = bh - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	bi = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == ag {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 102944
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, G+102398, b)
	a = m.M
b:
	bg = m.G1
	Fn8113(m, bg+84454, 483, bg+2298)
	a = m.M
	D = 0
d:
	m.G0 = b + 96
	return D
k:
	an = 0
	if j != 0 {
		goto B
	}
	C = 0
	aq = C
	ar = C
	as = C
	at = C
	au = C
C:
	av = 0
	p = aq
	k = av
	q = ar
	l = av
	r = as
	s = at
	t = 484
	u = au
a:
	Fn8074(m, q)
	a = m.M
	Fn8074(m, r)
	a = m.M
	Fn8074(m, s)
	a = m.M
	Fn8074(m, u)
	a = m.M
	Fn8074(m, p)
	a = m.M
	a9 = m.G1
	Fn8113(m, a9+84454, t, a9+2298)
	a = m.M
	if l == 0 {
		z = k
		A = an
		goto e
	}
	W = k
	X = l
	Y = an
D:
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		z = W
		A = Y
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bb
	if bb != 0 {
		z = W
		A = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	z = W
	A = Y
e:
	if z == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		D = A
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < be {
		D = A
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf
	if bf != 0 {
		D = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	D = A
	goto d
E:
	bu = m.Env.PyObject_GetAttr(m, f, aj)
	a = m.M
	j = bu
	goto k
F:
	if v == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
g:
	bo = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[144])))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ak == 0 {
		goto E
	}
	bq = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, f, aj)
	a = m.M
	j = bq
	goto k
i:
	if l2 != 1 {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	f = F
	goto g
j:
	ac = 0
	bj = m.G1
	bk = Fn8310(m, l3, l1+l2<<2, b+64, ac, b+60, l2, aa, bj+86199, ac)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bk < ac {
		goto F
	}
	if l2 != 0 {
		f = v
		goto g
	}
	if v != 0 {
		f = v
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 102944
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, E+102398, b+32)
	a = m.M
	goto b
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ah {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ah + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	goto j
I:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	bz = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[146])))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if az == 0 {
		goto J
	}
	bB = m.T0[az].(func(*base.Module, int32, int32) int32)(m, f, ay)
	a = m.M
	d = bB
K:
	aA = 485
	if d != 0 {
		goto L
	}
	B = 0
	p = B
	k = B
	q = B
	l = c
	r = B
	s = B
	t = aA
	u = B
	goto a
B:
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[145])))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto M
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, j, ao)
	a = m.M
	c = bx
N:
	if c != 0 {
		goto I
	}
	H = 0
	aq = H
	ar = j
	as = H
	at = H
	au = H
	goto C
M:
	by = m.Env.PyObject_GetAttr(m, j, ao)
	a = m.M
	c = by
	goto N
J:
	bC = m.Env.PyObject_GetAttr(m, f, ay)
	a = m.M
	d = bC
	goto K
L:
	bD = m.G23
	if d == bD {
		goto m
	}
	bE = m.G24
	if d == bE {
		goto m
	}
	bF = m.G5
	if d != bF {
		goto O
	}
m:
	bG = m.G23
	aD = base.B2i32(d == bG)
P:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if aD != 0 {
		goto Q
	}
	if 1073741823 < w {
		goto n
	}
	aE = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bH = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[147])))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		h = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[147])))
	h = bJ
c:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G11
	if ae != bK {
		goto R
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		e = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
	e = c
o:
	bW = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[149])))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aJ == 0 {
		goto S
	}
	bY = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	x = bY
T:
	y = 486
	if x != 0 {
		goto U
	}
	T = e
	U = 0
	V = y
h:
	af = 0
	p = af
	k = h
	q = af
	l = c
	r = T
	s = U
	t = V
	u = af
	goto a
O:
	aB = 0
	aC = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aB <= aC {
		aD = aC
		goto P
	}
	I = 0
	p = I
	k = I
	q = d
	l = c
	r = aB
	s = I
	t = aA
	u = I
	goto a
Q:
	if 1073741823 < w {
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	if w == 1073741823 {
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = d
	goto c
p:
	a8 = 0
	p = a8
	k = h
	q = a6
	l = c
	r = e
	s = a7
	t = y
	u = a8
	goto a
q:
	a6 = x
	a7 = 0
	goto p
R:
	bL = m.G25
	if ae != bL {
		goto V
	}
	bM = m.G25
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+44))
	bO = m.T0[bN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = bO
r:
	if J != 0 {
		e = J
		goto o
	}
	aH = 0
	T = aH
	U = aH
	V = 486
	goto h
V:
	bP = m.G22
	if ae == bP {
		bQ = m.G22
		bR = *(*int32)(unsafe.Add(a, uint32(bQ)+44))
		bS = m.T0[bR].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		J = bS
		goto r
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[148])))
	bV = m.Env.PyObject_Format(m, c, bU)
	a = m.M
	J = bV
	goto r
S:
	bZ = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	x = bZ
	goto T
U:
	b0 = m.G1
	K = m.Env.PyObject_Repr(m, x)
	a = m.M
	if K == 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[148])))
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b3 = m.G11
	if b2 == b3 {
		g = K
		goto W
	}
	aK = Fn8379(m, K, b1)
	a = m.M
	if aK == 0 {
		goto q
	}
	g = aK
W:
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	b4 = m.G1
	L = m.Env.PyObject_Repr(m, h)
	a = m.M
	if L == 0 {
		T = e
		U = g
		V = y
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[148])))
	b6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b7 = m.G11
	if b6 == b7 {
		i = L
		goto X
	}
	aN = Fn8379(m, L, b5)
	a = m.M
	if aN == 0 {
		T = e
		U = g
		V = y
		goto h
	}
	i = aN
X:
	b8 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[150])))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aP == 0 {
		goto Y
	}
	ca = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, aO)
	a = m.M
	n = ca
Z:
	if n == 0 {
		a6 = i
		a7 = g
		goto p
	}
	cc = m.G1
	N = m.Env.PyObject_Repr(m, n)
	a = m.M
	if N != 0 {
		goto aa
	}
	p = 0
	k = h
	q = i
	l = c
	r = e
	s = g
	t = y
	u = n
	goto a
Y:
	cb = m.Env.PyObject_GetAttr(m, f, aO)
	a = m.M
	n = cb
	goto Z
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[148])))
	ce = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cf = m.G11
	if ce == cf {
		o = N
		goto t
	}
	aQ = Fn8379(m, N, cd)
	a = m.M
	if aQ != 0 {
		o = aQ
		goto t
	}
	p = 0
	k = h
	q = i
	l = c
	r = e
	s = g
	t = y
	u = n
	goto a
t:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	O = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	aT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	P = 25
	Q = 31
	R = 2
	S = 7
	aU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aX = Fn8311(m, b+64, 8, ck+cl+cm+cn+20, aT<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(aT)>>(uint(R)%32))&S|(aU<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(aU)>>(uint(R)%32))&S)|(aV<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(aV)>>(uint(R)%32))&S)|(aW<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(aW)>>(uint(R)%32))&S))
	a = m.M
	if aX == 0 {
		p = o
		k = h
		q = i
		l = c
		r = e
		s = g
		t = y
		u = 0
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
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
	W = h
	X = c
	Y = aX
	goto D
}
func Fn8408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bh, b, bi, aa, ab, ah, ac, bj, bk, v, E, bl, bm, bn, F int32
	var ai, f, bo, aj, bp, ak, bq, G, br, bs, bt, al, am, bu, j, an int32
	var C, bv, ao, bw, ap, bx, by, c, H, aq, ar, as, at, au, av, aw int32
	var ax, bz, ay, bA, az, bB, bC, d, aA, B, bD, bE, bF, bG, aB, aC int32
	var I, aD, w, aE, bH, ad, aF, bI, bJ, h, ae, bK, aG, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, J, aH, e, bW, aI, bX, aJ, bY int32
	var bZ, x, y, b0, K, b1, b2, b3, aK, g, aL, aM, b4, L, b5, b6 int32
	var b7, aN, i, b8, aO, b9, aP, ca, cb, n, cc, N, cd, ce, cf, aQ int32
	var o, aR, aS, O, cg, ch, ci, cj, aT, ck, cl, cm, cn, P, Q, R int32
	var S, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, T, U, V int32
	var af, a6, a7, a8, p, k, q, l, r, s, t, u, a9, W, X, Y int32
	var ba, bb, z, A, bc, bd, Z, be, bf, bg, D int32
	var co int64
	_, _ = bn, bt
	ag = 0
	bh = m.G0
	b = bh - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	bi = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == ag {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 102944
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, G+102398, b)
	a = m.M
b:
	bg = m.G1
	Fn8113(m, bg+84422, 549, bg+2298)
	a = m.M
	D = 0
d:
	m.G0 = b + 96
	return D
k:
	an = 0
	if j != 0 {
		goto B
	}
	C = 0
	aq = C
	ar = C
	as = C
	at = C
	au = C
C:
	av = 0
	p = aq
	k = av
	q = ar
	l = av
	r = as
	s = at
	t = 550
	u = au
a:
	Fn8074(m, q)
	a = m.M
	Fn8074(m, r)
	a = m.M
	Fn8074(m, s)
	a = m.M
	Fn8074(m, u)
	a = m.M
	Fn8074(m, p)
	a = m.M
	a9 = m.G1
	Fn8113(m, a9+84422, t, a9+2298)
	a = m.M
	if l == 0 {
		z = k
		A = an
		goto e
	}
	W = k
	X = l
	Y = an
D:
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		z = W
		A = Y
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bb
	if bb != 0 {
		z = W
		A = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	z = W
	A = Y
e:
	if z == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		D = A
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < be {
		D = A
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf
	if bf != 0 {
		D = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	D = A
	goto d
E:
	bu = m.Env.PyObject_GetAttr(m, f, aj)
	a = m.M
	j = bu
	goto k
F:
	if v == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
g:
	bo = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[144])))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ak == 0 {
		goto E
	}
	bq = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, f, aj)
	a = m.M
	j = bq
	goto k
i:
	if l2 != 1 {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	f = F
	goto g
j:
	ac = 0
	bj = m.G1
	bk = Fn8310(m, l3, l1+l2<<2, b+64, ac, b+60, l2, aa, bj+86199, ac)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bk < ac {
		goto F
	}
	if l2 != 0 {
		f = v
		goto g
	}
	if v != 0 {
		f = v
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 102944
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, E+102398, b+32)
	a = m.M
	goto b
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ah {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ah + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	goto j
I:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	bz = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[146])))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if az == 0 {
		goto J
	}
	bB = m.T0[az].(func(*base.Module, int32, int32) int32)(m, f, ay)
	a = m.M
	d = bB
K:
	aA = 551
	if d != 0 {
		goto L
	}
	B = 0
	p = B
	k = B
	q = B
	l = c
	r = B
	s = B
	t = aA
	u = B
	goto a
B:
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[145])))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto M
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, j, ao)
	a = m.M
	c = bx
N:
	if c != 0 {
		goto I
	}
	H = 0
	aq = H
	ar = j
	as = H
	at = H
	au = H
	goto C
M:
	by = m.Env.PyObject_GetAttr(m, j, ao)
	a = m.M
	c = by
	goto N
J:
	bC = m.Env.PyObject_GetAttr(m, f, ay)
	a = m.M
	d = bC
	goto K
L:
	bD = m.G23
	if d == bD {
		goto m
	}
	bE = m.G24
	if d == bE {
		goto m
	}
	bF = m.G5
	if d != bF {
		goto O
	}
m:
	bG = m.G23
	aD = base.B2i32(d == bG)
P:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if aD != 0 {
		goto Q
	}
	if 1073741823 < w {
		goto n
	}
	aE = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bH = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[147])))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		h = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[147])))
	h = bJ
c:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G11
	if ae != bK {
		goto R
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		e = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
	e = c
o:
	bW = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[155])))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aJ == 0 {
		goto S
	}
	bY = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	x = bY
T:
	y = 552
	if x != 0 {
		goto U
	}
	T = e
	U = 0
	V = y
h:
	af = 0
	p = af
	k = h
	q = af
	l = c
	r = T
	s = U
	t = V
	u = af
	goto a
O:
	aB = 0
	aC = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aB <= aC {
		aD = aC
		goto P
	}
	I = 0
	p = I
	k = I
	q = d
	l = c
	r = aB
	s = I
	t = aA
	u = I
	goto a
Q:
	if 1073741823 < w {
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	if w == 1073741823 {
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = d
	goto c
p:
	a8 = 0
	p = a8
	k = h
	q = a6
	l = c
	r = e
	s = a7
	t = y
	u = a8
	goto a
q:
	a6 = x
	a7 = 0
	goto p
R:
	bL = m.G25
	if ae != bL {
		goto V
	}
	bM = m.G25
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+44))
	bO = m.T0[bN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = bO
r:
	if J != 0 {
		e = J
		goto o
	}
	aH = 0
	T = aH
	U = aH
	V = 552
	goto h
V:
	bP = m.G22
	if ae == bP {
		bQ = m.G22
		bR = *(*int32)(unsafe.Add(a, uint32(bQ)+44))
		bS = m.T0[bR].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		J = bS
		goto r
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[148])))
	bV = m.Env.PyObject_Format(m, c, bU)
	a = m.M
	J = bV
	goto r
S:
	bZ = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	x = bZ
	goto T
U:
	b0 = m.G1
	K = m.Env.PyObject_Repr(m, x)
	a = m.M
	if K == 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[148])))
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b3 = m.G11
	if b2 == b3 {
		g = K
		goto W
	}
	aK = Fn8379(m, K, b1)
	a = m.M
	if aK == 0 {
		goto q
	}
	g = aK
W:
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	b4 = m.G1
	L = m.Env.PyObject_Repr(m, h)
	a = m.M
	if L == 0 {
		T = e
		U = g
		V = y
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[148])))
	b6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b7 = m.G11
	if b6 == b7 {
		i = L
		goto X
	}
	aN = Fn8379(m, L, b5)
	a = m.M
	if aN == 0 {
		T = e
		U = g
		V = y
		goto h
	}
	i = aN
X:
	b8 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[150])))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aP == 0 {
		goto Y
	}
	ca = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, aO)
	a = m.M
	n = ca
Z:
	if n == 0 {
		a6 = i
		a7 = g
		goto p
	}
	cc = m.G1
	N = m.Env.PyObject_Repr(m, n)
	a = m.M
	if N != 0 {
		goto aa
	}
	p = 0
	k = h
	q = i
	l = c
	r = e
	s = g
	t = y
	u = n
	goto a
Y:
	cb = m.Env.PyObject_GetAttr(m, f, aO)
	a = m.M
	n = cb
	goto Z
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[148])))
	ce = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cf = m.G11
	if ce == cf {
		o = N
		goto t
	}
	aQ = Fn8379(m, N, cd)
	a = m.M
	if aQ != 0 {
		o = aQ
		goto t
	}
	p = 0
	k = h
	q = i
	l = c
	r = e
	s = g
	t = y
	u = n
	goto a
t:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	O = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	aT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	P = 25
	Q = 31
	R = 2
	S = 7
	aU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aX = Fn8311(m, b+64, 8, ck+cl+cm+cn+20, aT<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(aT)>>(uint(R)%32))&S|(aU<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(aU)>>(uint(R)%32))&S)|(aV<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(aV)>>(uint(R)%32))&S)|(aW<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(aW)>>(uint(R)%32))&S))
	a = m.M
	if aX == 0 {
		p = o
		k = h
		q = i
		l = c
		r = e
		s = g
		t = y
		u = 0
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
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
	W = h
	X = c
	Y = aX
	goto D
}
func Fn9843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, Y, bk, w, Z, J, aa, K, ab, L, bl, bm, N, ac, O int32
	var ad, x, bn, bo, bp, P, bq, br, ae, Q, R, af, bs, ag, ah, S int32
	var l, n, bt, bu, bv, bw, ai, bx, aj, i, f, by, ak, bz, bA, g int32
	var al, am, an, bB, bC, y, ao, T, ap, aq, ar, as, at, au, bD, bE int32
	var av, aw, z, ax, bF, ay, A, az, aA, p, bG, bH, bI, bJ, aB, aC int32
	var aD, bK, bL, bM, B, aE, C, aF, aG, d, bN, U, j, q, bO, bP int32
	var aH, aI, e, c, bQ, aJ, bR, aK, bS, bT, aL, aM, aN, aO, bU, aP int32
	var bV, aQ, bW, bX, aR, aS, aT, aU, aV, aW, aX, aY, aZ, bY, a0, a1 int32
	var bZ, b0, b1, V, r, D, o, a2, a3, a4, a5, E, W, a6, a7, h int32
	var a8, X, a9, s, t, ba, bb, k, F, bc, bd, u, G, b2, b3, b4 int32
	var H, be, bf, I, bg, bh, bi, v int32
	var b5 int64
	_, _, _, _, _ = bp, bJ, bM, b1, b4
	bj = m.G0
	b = bj - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	Y = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	b5 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 54396
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 21592
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+102398, b+48)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if I == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	bi = m.G1
	Fn9710(m, bi+54379, 245, bi+2355)
	a = m.M
	v = 0
f:
	m.G0 = b + 128
	return v
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if H == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G + 54396
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G + 21592
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, G+102398, b+80)
	a = m.M
	goto d
B:
	u = l + 2
	goto c
C:
	u = l + 3
	goto c
g:
	bx = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[159])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+124))
	f = *(*int32)(unsafe.Add(a, uint32(b)+120))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ak == 0 {
		goto D
	}
	bz = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, f, aj)
	a = m.M
	g = bz
E:
	al = 246
	if g == 0 {
		h = al
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 1
F:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	y = m.Env.PyObject_VectorcallMethod(m, bC, b+104, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto i
	}
	T = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		aq = T
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap
G:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if y == 0 {
		h = al
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bD = m.G29
	if au == bD {
		goto H
	}
	bE = m.G12
	if au != bE {
		goto I
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if av != 2 {
		p = av
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	z = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		ay = aw
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ax + 1
	bF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = bF
J:
	A = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		e = z
		c = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = az + 1
	e = z
	c = A
b:
	bQ = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[161])))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if aK == 0 {
		goto K
	}
	bS = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, f, aJ, e)
	a = m.M
	aL = bS
L:
	aM = 0
	if aL < aM {
		r = e
		D = c
		o = aM
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bU = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[162])))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bV)+76))
	if aQ == 0 {
		goto M
	}
	bW = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, f, aP, c)
	a = m.M
	aR = bW
N:
	if aR < 0 {
		E = c
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		s = f
		t = aU
		goto t
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	s = f
	t = aW
t:
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		k = t
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		k = t
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = t
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if F == 0 {
		v = k
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		v = k
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		v = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = k
	goto f
u:
	ae = (2 - l2) & 3
	if ae == 0 {
		S = l2
		goto O
	}
	Q = l2
	R = b + 120 + l2<<2
	af = ae
P:
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if bs == 0 {
		u = Q
		goto c
	}
	ag = Q + 1
	ah = af + -1
	if ah != 0 {
		Q = ag
		R = R + 4
		af = ah
		goto P
	}
	S = ag
O:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = S
	n = b + 120 + S<<2
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if bt == 0 {
		u = l
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bu != 0 {
		goto R
	}
	u = l + 1
	goto c
y:
	P = 0
	bq = m.G1
	br = Fn9802(m, l3, Z, b+104, P, b+120, l2, w, bq+54396, P)
	a = m.M
	if br < P {
		goto d
	}
	goto u
m:
	if l2 != 2 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	goto g
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	L = 0
	bl = m.G1
	bm = Fn9802(m, l3, Z, b+104, L, b+120, l2, w, bl+54396, L)
	a = m.M
	if bm < L {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
z:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	goto n
R:
	bv = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bv == 0 {
		goto B
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bw == 0 {
		goto C
	}
	ai = l + 4
	if ai != 2 {
		l = ai
		n = n + 16
		goto Q
	}
	goto g
D:
	bA = m.Env.PyObject_GetAttr(m, f, aj)
	a = m.M
	g = bA
	goto E
a:
	a8 = m.G1
	Fn9710(m, a8+54379, h, a8+2355)
	a = m.M
	X = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a9 == X {
		k = X
		goto k
	}
	s = a9
	t = X
	goto t
r:
	W = 247
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		h = W
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		h = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	h = W
	goto a
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto v
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if o == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if D != 0 {
		E = D
		goto r
	}
	h = 247
	goto a
w:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	bY = Fn9845(m)
	a = m.M
	if bY != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX
	a0 = m.G1
	if j != 0 {
		goto X
	}
	a1 = 21592
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0 + a1
	bZ = m.G35
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, a0+44210, b+32)
	a = m.M
W:
	V = 0
	if j == V {
		h = aG
		goto a
	}
	r = j
	D = V
	o = V
	goto j
I:
	aG = 247
	d = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if d == 0 {
		h = aG
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bN)+112))
	j = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if j != 0 {
		goto Z
	}
	aX = 0
	goto w
aa:
	B = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aE + 1
ab:
	C = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		e = B
		c = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aF + 1
	e = B
	c = C
	goto b
p:
	if p < 3 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bG = m.G1
	bH = m.G35
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, bG+102482, b)
	a = m.M
	h = 247
	goto a
H:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aA == 2 {
		goto aa
	}
	p = aA
	goto p
ac:
	aB = 247
	if p < 0 {
		h = aB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	aC = m.G1
	if p != 0 {
		goto ad
	}
	aD = 21592
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC + aD
	bK = m.G35
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, aC+44210, b+16)
	a = m.M
	h = aB
	goto a
ad:
	aD = 102944
	goto ae
Z:
	q = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if q == 0 {
		aX = 1
		goto w
	}
	bO = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bP = Fn9844(m, bO)
	a = m.M
	if bP < 0 {
		r = j
		D = q
		o = d
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		e = j
		c = q
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		e = j
		c = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	c = q
	goto b
K:
	bT = m.Env.PyObject_SetAttr(m, f, aJ, e)
	a = m.M
	aL = bT
	goto L
M:
	bX = m.Env.PyObject_SetAttr(m, f, aP, c)
	a = m.M
	aR = bX
	goto N
X:
	a1 = 102944
	goto Y
}
func Fn9873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, X, bj, H, I, Y, J, Z, K, bk, bl, aa, bm, w, ab int32
	var L, bn, x, bo, bp, bq, y, ac, ad, z, ae, N, O, af, br, A int32
	var ag, i, bs, j, ah, bt, ai, k, bu, aj, ak, al, bv, bw, bx, B int32
	var am, an, ao, ap, by, bz, aq, bA, bB, o, ar, as, at, au, bC, P int32
	var bD, p, av, aw, bE, bF, bG, ax, d, ay, bH, Q, bI, q, az, aA int32
	var bJ, bK, bL, aB, e, bM, bN, R, S, aC, aD, aE, aF, l, r, aG int32
	var aH, aI, s, aJ, aK, aL, aM, bO, bP, t, u, aN, aO, T, U, aP int32
	var aQ, h, f, C, D, g, aR, aS, aT, aU, aV, aW, aX, bQ, aY, bR int32
	var aZ, bS, bT, a0, E, a1, bU, a2, bV, a3, bW, bX, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, V, W, c, bd, n, F, be, bf, G, bg, bh int32
	var v int32
	var bY int64
	_, _, _ = bq, bu, bx
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bY = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	if l3 == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto e
	}
	if H == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 78734
	bu = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	aj = k + 4913
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 1 {
		goto D
	}
	ak = 2
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if l2 < 1 {
		goto F
	}
	al = k + 21592
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, k+102398, b)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	ao = m.G1
	Fn9710(m, ao+77056, 466, ao+2355)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		v = n
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bg {
		v = n
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bh
	if bh != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	v = n
	goto c
a:
	bd = m.G1
	Fn9710(m, bd+77056, c, bd+2355)
	a = m.M
	n = ah
	goto g
H:
	if ai == 0 {
		goto I
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz
	aq = 468
	bA = m.G35
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	o = Fn9722(m, bB, b+60, -2147483647)
	a = m.M
	if o == ap {
		c = aq
		goto a
	}
	Fn9836(m, o, 0)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		c = aq
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	at = 468
	if as == 0 {
		V = o
		W = at
		goto i
	}
	c = at
	goto a
d:
	bs = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ah = 0
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[166])))
	ai = Fn9874(m, i, bt)
	a = m.M
	if ah <= ai {
		goto H
	}
	c = 467
	goto a
n:
	switch l2 + -1 {
	case 0:
		N = 0
		goto q
	case 1:
		goto J
	default:
		goto A
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
o:
	K = 0
	bk = m.G1
	bl = Fn9802(m, l3, l1+l2<<2, b+56, K, b+72, l2, H, bk+78734, K)
	a = m.M
	if bl < K {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa != 0 {
		L = aa
		goto K
	}
	bm = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[165])))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	L = w
K:
	if l2 != 0 {
		i = L
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bn != 0 {
		i = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 102944
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, x+102398, b+32)
	a = m.M
	goto e
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	goto o
z:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto p
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	if N != 0 {
		i = N
		goto d
	}
	br = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[165])))
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	i = A
	goto d
J:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	N = z
	goto q
B:
	aj = k + 5666
	goto C
D:
	ak = 1
	goto E
F:
	al = k + 102944
	goto G
i:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = W
	goto a
I:
	au = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[167])))
	P = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[168])))
	bD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bC, P, bD)
	a = m.M
	if p == 0 {
		goto R
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		d = p
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = av + 1
	d = p
r:
	ay = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[167])))
	Q = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[169])))
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bH, Q, bI)
	a = m.M
	if q == 0 {
		goto S
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		e = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
	e = q
s:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bN = m.G28
	if bM == bN {
		goto T
	}
	l = 0
	r = e
	aG = b + 60
	aH = -2147483648
U:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	s = Fn9722(m, r, aG, aH)
	a = m.M
	if l == aI {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if s == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = m.G28
	if bO == bP {
		goto V
	}
	h = d
	f = 0
	C = b + 60
	D = -2147483647
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	g = Fn9722(m, h, C, D)
	a = m.M
	if f == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aX = 469
	if g == 0 {
		c = aX
		goto a
	}
	bQ = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[171])))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if aZ == 0 {
		goto W
	}
	bS = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, j, aY, g)
	a = m.M
	a0 = bS
X:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if a0 < 0 {
		goto Y
	}
	if 1073741823 < E {
		goto w
	}
	a1 = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bU = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[172])))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(bV)+76))
	if a3 == 0 {
		goto Z
	}
	bW = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, j, a2, i)
	a = m.M
	a4 = bW
aa:
	if 0 <= a4 {
		goto ab
	}
	c = 470
	goto a
R:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto x
	}
	bE = m.G17
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, aw, bF)
	a = m.M
	if bG != 0 {
		goto ac
	}
	c = 469
	goto a
x:
	ax = Fn9729(m, P)
	a = m.M
	if ax != 0 {
		d = ax
		goto r
	}
	c = 469
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
k:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba <= 1073741823 {
		goto ad
	}
	c = 469
	goto a
S:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ae
	}
	bJ = m.G17
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aA, bK)
	a = m.M
	if bL == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aB = Fn9729(m, Q)
	a = m.M
	if aB == 0 {
		goto k
	}
	e = aB
	goto s
T:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
af:
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	l = S
	r = R
	aG = b + 56
	aH = 1
	goto U
V:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aN + 1
ah:
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aO + 1
ai:
	T = 2
	U = b + 56
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		h = t
		f = u
		C = U
		D = T
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		h = t
		f = u
		C = U
		D = T
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = t
	f = u
	C = U
	D = T
	goto l
W:
	bT = m.Env.PyObject_SetAttr(m, j, aY, g)
	a = m.M
	a0 = bT
	goto X
Y:
	if 1073741823 < E {
		c = aX
		goto a
	}
	a8 = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	a9 = 469
	if a8 == 0 {
		V = g
		W = a9
		goto i
	}
	c = a9
	goto a
Z:
	bX = m.Env.PyObject_SetAttr(m, j, a2, i)
	a = m.M
	a4 = bX
	goto aa
ab:
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		n = a5
		goto g
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	n = a7
	goto g
ad:
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	bc = 469
	if bb != 0 {
		c = bc
		goto a
	}
	V = d
	W = bc
	goto i
}
func Fn9889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bg, b, bh, P, Q, ac, R, bi, bj, n, A, bk, bl, bm, B int32
	var ad, k, bn, ae, bo, af, bp, C, bq, br, bs, ag, ah, bt, f, ai int32
	var bu, aj, bv, ak, bw, bx, h, al, am, an, by, bz, bA, bB, ao, ap int32
	var aq, ar, as, S, at, au, av, aw, T, ax, ay, U, az, aA, aB, aC int32
	var bC, i, bD, aD, bE, aE, bF, bG, c, x, V, bH, aF, aG, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, D, bT, E, W, aH, d, bU int32
	var aI, bV, aJ, bW, bX, e, aK, X, Y, bY, aL, aM, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, F, aN, aO, aP, ca, G, Z, aQ, g int32
	var cb, cc, aa, r, cd, ce, l, aR, aS, cf, cg, ch, j, aT, y, ci int32
	var cj, ck, cl, cm, aU, aV, cn, co, cp, cq, aW, H, I, J, K, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, s, t, u, o, v, w int32
	var a8, L, N, a9, ba, p, q, bb, bc, O, bd, be, bf, z int32
	var cr int64
	_, _ = bm, bs
	ab = 0
	bg = m.G0
	b = bg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bh = m.G1
	cr = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == ab {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto a
	}
	if P == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 102944
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+102398, b)
	a = m.M
a:
	bf = m.G1
	Fn9710(m, bf+84487, 601, bf+2355)
	a = m.M
	z = 0
c:
	m.G0 = b + 112
	return z
k:
	ai = 0
	if f != 0 {
		goto B
	}
	am = 602
C:
	an = 0
	aq = an
	ar = an
	as = am
D:
	S = 0
	s = aq
	t = S
	u = ar
	o = S
	v = as
	w = S
b:
	Fn9694(m, t)
	a = m.M
	Fn9694(m, s)
	a = m.M
	Fn9694(m, u)
	a = m.M
	Fn9694(m, w)
	a = m.M
	a8 = m.G1
	Fn9710(m, a8+84487, v, a8+2355)
	a = m.M
	if f == 0 {
		p = o
		q = ai
		goto e
	}
	L = o
	N = ai
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		p = L
		q = N
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		p = L
		q = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = L
	q = N
e:
	if p == 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		z = q
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		z = q
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = be
	if be != 0 {
		z = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	z = q
	goto c
F:
	bt = m.Env.PyObject_GetAttr(m, k, ae)
	a = m.M
	f = bt
	goto k
G:
	if n == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
g:
	bn = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[174])))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if af == 0 {
		goto F
	}
	bp = m.T0[af].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	f = bp
	goto k
i:
	if l2 != 1 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	k = B
	goto g
j:
	R = 0
	bi = m.G1
	bj = Fn9802(m, l3, l1+l2<<2, b+64, R, b+60, l2, P, bi+86199, R)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bj < R {
		goto G
	}
	if l2 != 0 {
		k = n
		goto g
	}
	if n != 0 {
		k = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 102944
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, A+102398, b+32)
	a = m.M
	goto a
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto j
l:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if at == 0 {
		goto J
	}
	aw = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[177])))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741824 <= ax {
		i = T
		goto n
	}
	aA = aw + 948000
	aB = ax
	aC = T
K:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	i = bC
n:
	bD = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[178])))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aE == 0 {
		goto L
	}
	bF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, f, aD)
	a = m.M
	c = bF
M:
	x = 604
	if c != 0 {
		goto N
	}
	aK = 0
O:
	X = 0
	s = aK
	t = X
	u = X
	o = i
	v = x
	w = X
	goto b
P:
	by = m.G23
	if h == by {
		goto o
	}
	bz = m.G24
	if h == bz {
		goto o
	}
	bA = m.G5
	if h != bA {
		goto Q
	}
o:
	bB = m.G23
	at = base.B2i32(h == bB)
	goto l
B:
	bu = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[175])))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ak == 0 {
		goto R
	}
	bw = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, k, aj)
	a = m.M
	h = bw
S:
	al = 603
	if h != 0 {
		goto P
	}
	am = al
	goto C
R:
	bx = m.Env.PyObject_GetAttr(m, k, aj)
	a = m.M
	h = bx
	goto S
Q:
	ao = 0
	ap = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ao <= ap {
		at = ap
		goto l
	}
	aq = h
	ar = ao
	as = al
	goto D
J:
	ay = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[176])))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		i = U
		goto n
	}
	aA = ay + 948156
	aB = az
	aC = U
	goto K
L:
	bG = m.Env.PyObject_GetAttr(m, f, aD)
	a = m.M
	c = bG
	goto M
d:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	r = Fn9722(m, cc, b+68, -2147483647)
	a = m.M
	if r != 0 {
		goto T
	}
	s = d
	t = 0
	u = g
	o = i
	v = x
	w = aa
	goto b
p:
	if 1073741823 < Z {
		g = G
		goto d
	}
	aQ = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		g = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = G
	goto d
U:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	G = F
	Z = ca
	goto p
q:
	aP = 0
	s = aN
	t = aO
	u = aP
	o = i
	v = x
	w = aP
	goto b
V:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bY = m.G11
	if Y != bY {
		goto W
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if aL <= 1073741823 {
		goto X
	}
	g = e
	goto d
N:
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G11
	if V != bH {
		goto Y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF <= 1073741823 {
		goto Z
	}
	d = c
h:
	bU = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[180])))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aJ == 0 {
		goto aa
	}
	bW = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	e = bW
ab:
	if e != 0 {
		goto V
	}
	aK = d
	goto O
r:
	if 1073741823 < W {
		d = E
		goto h
	}
	aH = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		d = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = E
	goto h
Y:
	bI = m.G25
	if V != bI {
		goto ac
	}
	bJ = m.G25
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+44))
	bL = m.T0[bK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = bL
s:
	if D != 0 {
		goto ad
	}
	aN = 0
	aO = c
	goto q
Z:
	aG = aF + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	E = c
	W = aG
	goto r
ac:
	bM = m.G22
	if V == bM {
		bN = m.G22
		bO = *(*int32)(unsafe.Add(a, uint32(bN)+44))
		bP = m.T0[bO].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		D = bP
		goto s
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[181])))
	bS = m.Env.PyObject_Format(m, c, bR)
	a = m.M
	D = bS
	goto s
ad:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	E = D
	W = bT
	goto r
aa:
	bX = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	e = bX
	goto ab
W:
	bZ = m.G25
	if Y != bZ {
		goto ae
	}
	b0 = m.G25
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+44))
	b2 = m.T0[b1].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = b2
t:
	if F != 0 {
		goto U
	}
	aN = d
	aO = e
	goto q
X:
	aM = aL + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	G = e
	Z = aM
	goto p
ae:
	b3 = m.G22
	if Y == b3 {
		b4 = m.G22
		b5 = *(*int32)(unsafe.Add(a, uint32(b4)+44))
		b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = b6
		goto t
	}
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[181])))
	b9 = m.Env.PyObject_Format(m, e, b8)
	a = m.M
	F = b9
	goto t
T:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[182])))
	l = m.Env.PyObject_Format(m, r, ce)
	a = m.M
	if l == 0 {
		s = d
		t = r
		u = g
		o = i
		v = x
		w = aa
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	cf = m.G5
	if i != cf {
		j = i
		goto af
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[183])))
	j = ch
af:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aT + 1
ag:
	y = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	aV = 9
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	co = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = 25
	I = 31
	J = 2
	K = 7
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aZ = Fn9820(m, b+64, aV, cn+co+cp+cq+aV, aW<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(aW)>>(uint(J)%32))&K|(aU<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(aU)>>(uint(J)%32))&K)|(aX<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(aX)>>(uint(J)%32))&K)|(aY<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(aY)>>(uint(J)%32))&K))
	a = m.M
	if aZ == 0 {
		s = d
		t = j
		u = g
		o = i
		v = x
		w = l
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	L = i
	N = aZ
	goto E
}
func Fn11142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, bk, b, Y, r, G, H, Z, I, aa, J, ab, K, bl, bm, ac int32
	var s, ad, L, ae, t, af, N, bn, u, bo, bp, bq, v, ag, ah, w int32
	var ai, aj, x, ak, O, P, Q, al, y, am, R, z, an, d, c, S int32
	var ao, br, bs, h, bt, ap, aq, ar, bu, bv, bw, A, as, at, B, au int32
	var av, aw, T, U, ax, ay, az, aA, aB, i, aC, l, V, f, aD, aE int32
	var aF, aG, bx, aH, by, aI, bz, aJ, bA, bB, e, bC, aK, bD, aL, bE int32
	var bF, j, bG, bH, W, X, aM, aN, aO, aP, k, n, aQ, aR, aS, C int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, o, bb, bc, bd, g, D, be, bf, E, bg, bh, F, bi, bj int32
	var p int32
	var bI, bJ int64
	_, _, _ = bq, bt, bw
	q = 0
	bk = m.G0
	b = bk - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == q {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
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
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 47640
	bt = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto F
	}
	ap = h + 4913
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	if l2 < 1 {
		goto H
	}
	aq = 3
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	if l2 < 1 {
		goto J
	}
	ar = h + 21592
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, h+102398, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aw = m.G1
	Fn10991(m, aw+47603, 105, aw+2375)
	a = m.M
	p = 0
c:
	m.G0 = b + 96
	return p
r:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	f = Fn10989(m, l, aC, aB, V)
	a = m.M
	if i == V {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if f == 0 {
		goto L
	}
	bx = m.G5
	if f == bx {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
M:
	by = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[191])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if aJ == 0 {
		goto N
	}
	bA = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	e = bA
O:
	if e == 0 {
		goto t
	}
	bC = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[192])))
	bD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aL == 0 {
		goto P
	}
	bE = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, S, aK)
	a = m.M
	j = bE
Q:
	if j == 0 {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G28
	if bG == bH {
		goto R
	}
	k = 0
	n = c
	aQ = b + 68
	aR = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aS = 0
	C = Fn10989(m, n, aQ, aR, aS)
	a = m.M
	if k == aS {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto v
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if C == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	a3 = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < a4 {
		o = a3
		goto x
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = a4 + 1
	o = a5
x:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		g = o
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		g = o
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = o
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		p = g
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		p = g
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		p = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	p = g
	goto c
T:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ax {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + 1
U:
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ay + 1
V:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aB = 1
	i = U
	aC = b + 64
	l = T
	goto r
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
W:
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = m.G28
	if br == bs {
		goto T
	}
	aB = -2147483648
	i = 0
	aC = b + 68
	l = d
	goto r
n:
	switch l2 + -1 {
	case 0:
		O = 0
		P = q
		goto z
	case 1:
		aj = q
		goto A
	case 2:
		goto X
	default:
		goto E
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
o:
	K = 0
	bl = m.G1
	bm = Fn11118(m, l3, l1+l2<<2, b+64, K, b+80, l2, G, bl+47640, K)
	a = m.M
	if bm < K {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac != 0 {
		L = ac
		goto Y
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	L = s
Y:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae != 0 {
		N = ae
		goto aa
	}
	t = *(*int32)(unsafe.Add(a, uint32(r)+12))
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	N = t
aa:
	if l2 != 0 {
		d = L
		c = N
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bn != 0 {
		d = L
		c = N
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 47640
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 102944
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, u+102398, b+32)
	a = m.M
	goto e
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	goto o
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto p
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto q
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	if O != 0 {
		R = O
		goto ag
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)+8))
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < am {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = am + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	R = y
ag:
	if P != 0 {
		d = R
		c = P
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = an + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	d = R
	c = z
	goto d
A:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ak {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ak + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	O = x
	P = aj
	goto z
X:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ai {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ai + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	aj = w
	goto A
F:
	ap = h + 5666
	goto G
H:
	aq = 1
	goto I
J:
	ar = h + 102944
	goto K
L:
	bd = m.G1
	Fn10991(m, bd+47603, 106, bd+2375)
	a = m.M
	g = 0
	goto k
a:
	ba = m.G1
	Fn10991(m, ba+47603, 110, ba+2375)
	a = m.M
	o = 0
	goto x
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if e == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
N:
	bB = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	e = bB
	goto O
P:
	bF = m.Env.PyObject_GetAttr(m, S, aK)
	a = m.M
	j = bF
	goto Q
R:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aM + 1
al:
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aN + 1
am:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	k = X
	n = W
	aQ = b + 64
	aR = 3
	goto S
}
func Fn11802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bm, b, Z, aa, g, ab, bn, H, I, ac, J, ad, ae, af, bo int32
	var ag, bp, ah, K, L, ai, bq, aj, ak, N, p, q, br, bs, bt, bu int32
	var al, O, am, P, an, x, bv, bw, bx, ao, Q, r, by, R, bz, t int32
	var ap, aq, bA, bB, bC, ar, h, bD, as, bE, at, bF, bG, c, au, av int32
	var bH, bI, aw, S, ax, d, bJ, ay, bK, az, bL, bM, e, aA, aB, bN int32
	var aC, bO, bP, T, aD, bQ, bR, bS, bT, U, aE, f, aF, aG, bU, bV int32
	var aH, aI, aJ, bW, y, V, aK, j, bX, bY, W, X, aL, aM, aN, aO int32
	var s, aP, u, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, k, i, l int32
	var a0, a1, z, A, a2, a3, n, o, a4, a5, a6, a7, a8, B, C, a9 int32
	var ba, D, bb, bc, bd, be, v, E, bZ, b0, b1, F, bf, bg, G, bh int32
	var bi, bj, bk, bl, w int32
	var b2 int64
	_, _ = bx, b1
	Y = 0
	bm = m.G0
	b = bm - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = 2
	if Z < l2 {
		goto B
	}
	aa = Z
C:
	g = m.Env.PyTuple_FromArray(m, l1+8, aa+-2)
	a = m.M
	if g == 0 {
		w = Y
		goto c
	}
	ab = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	b2 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	if l3 == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto o
	}
	if H == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
E:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
D:
	ae = 2
	if l2 < ae {
		goto H
	}
	af = ae
I:
	bo = m.G1
	ag = 0
	bp = Fn11740(m, l3, l1+l2<<2, b+64, 0, b+56, af, H, bo+35366, ag)
	a = m.M
	if bp < ag {
		goto o
	}
	if 1 < l2 {
		goto d
	}
	ah = (2 - l2) & 3
	if ah == 0 {
		N = l2
		goto J
	}
	K = b + 56 + l2<<2
	L = l2
	ai = ah
K:
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if bq == 0 {
		v = L
		goto e
	}
	aj = L + 1
	ak = ai + -1
	if ak != 0 {
		K = K + 4
		L = aj
		ai = ak
		goto K
	}
	N = aj
J:
	if uint32(l2+1) < 3 {
		goto d
	}
	p = b + 56 + N<<2
	q = N
L:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if br == 0 {
		v = q
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bs != 0 {
		goto M
	}
	v = q + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 35366
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21592
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, E+102398, b+32)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bl = m.G1
	Fn11657(m, bl+35347, 433, bl+2701)
	a = m.M
	w = Y
c:
	m.G0 = b + 80
	return w
B:
	aa = l2
	goto C
N:
	v = q + 2
	goto e
O:
	v = q + 3
	goto e
d:
	ao = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	by = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[195])))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[196])))
	bz = *(*int32)(unsafe.Add(a, uint32(R)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, by, R, bz)
	a = m.M
	if t == 0 {
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		h = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 1
	h = t
q:
	bD = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[197])))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if at == 0 {
		goto Q
	}
	bF = m.T0[at].(func(*base.Module, int32, int32) int32)(m, h, as)
	a = m.M
	c = bF
R:
	if c != 0 {
		goto S
	}
	aA = h
T:
	aB = 0
	k = aB
	i = aA
	l = aB
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto r
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if c == 0 {
		n = k
		o = l
		goto h
	}
	z = k
	A = l
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		n = z
		o = A
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		n = z
		o = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = z
	o = A
h:
	if n == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if o == 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a:
	a8 = m.G1
	Fn11657(m, a8+35347, 434, a8+2701)
	a = m.M
	B = 0
V:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= bd {
		w = B
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		w = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	w = B
	goto c
n:
	if l2 < 2 {
		goto W
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto d
H:
	af = l2
	goto I
M:
	bt = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bt == 0 {
		goto N
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bu == 0 {
		goto O
	}
	al = q + 4
	if al != 2 {
		p = p + 16
		q = al
		goto L
	}
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 35366
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21592
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, x+102398, b)
	a = m.M
	goto f
P:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto Z
	}
	bA = m.G17
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, aq, bB)
	a = m.M
	if bC == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ar = Fn11664(m, R)
	a = m.M
	if ar == 0 {
		goto a
	}
	h = ar
	goto q
Q:
	bG = m.Env.PyObject_GetAttr(m, h, as)
	a = m.M
	c = bG
	goto R
aa:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bN)+64))
	if aC == 0 {
		goto ab
	}
	bO = m.G1
	bP = m.Env.Py_EnterRecursiveCall(m, bO+10679)
	a = m.M
	if bP == 0 {
		goto ac
	}
	k = e
	i = d
	l = 0
	goto b
S:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bI = m.G11
	if bH != bI {
		goto ad
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		d = r
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
	d = r
t:
	bJ = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[198])))
	bK = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if az == 0 {
		goto ae
	}
	bL = m.T0[az].(func(*base.Module, int32, int32) int32)(m, Q, ay)
	a = m.M
	e = bL
af:
	if e != 0 {
		goto aa
	}
	aA = d
	goto T
ad:
	S = 0
	ax = m.Env.PyObject_Str(m, r)
	a = m.M
	if ax == S {
		z = S
		A = S
		goto U
	}
	d = ax
	goto t
ae:
	bM = m.Env.PyObject_GetAttr(m, Q, ay)
	a = m.M
	e = bM
	goto af
u:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G11
	if bU != bV {
		goto ag
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if aH <= 1073741823 {
		goto ah
	}
	j = f
l:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G28
	if bX == bY {
		goto ai
	}
	s = 0
	aP = b + 68
	u = c
	aQ = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aR = Fn11651(m, u, aP, aQ)
	a = m.M
	if s == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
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
	if aR != 0 {
		B = aR
		goto V
	}
	goto a
ab:
	U = 0
	aE = m.Env.PyObject_Call(m, e, g, U)
	a = m.M
	if aE == U {
		k = e
		i = d
		l = U
		goto b
	}
	f = aE
	goto u
ac:
	T = 0
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, e, g, T)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aD != 0 {
		f = aD
		goto u
	}
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ != 0 {
		k = e
		i = d
		l = T
		goto b
	}
	bR = m.G1
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	m.Env.PyErr_SetString(m, bT, bR+42561)
	a = m.M
	k = e
	i = d
	l = T
	goto b
z:
	if 1073741823 < V {
		j = y
		goto l
	}
	aK = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		j = y
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = y
	goto l
ag:
	aJ = m.Env.PyObject_Str(m, f)
	a = m.M
	if aJ != 0 {
		goto ak
	}
	k = 0
	i = d
	l = f
	goto b
ah:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	y = f
	V = aI
	goto z
ak:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	y = aJ
	V = bW
	goto z
ai:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aL + 1
al:
	aM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aM + 1
am:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	s = X
	aP = b + 64
	u = W
	aQ = 3
	goto aj
}
func Fn11806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a6, b, a7, G, H, R, I, a8, a9, k, y, ba, bb, bc, z int32
	var S, c, bd, T, be, U, bf, A, bg, bh, bi, V, W, bj, f, bk int32
	var bl, bm, bn, X, Y, Z, aa, bo, ab, bp, ac, bq, br, i, bs, ad int32
	var bt, ae, bu, bv, q, af, ag, ah, bw, J, bx, r, ai, aj, by, bz int32
	var bA, ak, h, bB, al, bC, am, bD, bE, e, B, an, bF, ao, bG, ap int32
	var bH, bI, g, aq, ar, bJ, bK, s, as, K, at, au, av, bL, bM, L int32
	var N, aw, ax, ay, az, aA, o, t, aB, d, aC, aD, aE, aF, aG, aH int32
	var bN, bO, bP, bQ, aI, aJ, aK, aL, aM, aN, aO, aP, bR, bS, C, aQ int32
	var aR, p, aS, bT, bU, aT, aU, aV, D, E, aW, aX, O, P, u, l int32
	var n, aY, v, w, aZ, a0, a1, a2, j, F, a3, a4, a5, x int32
	var bV int64
	_, _ = bc, bi
	Q = 0
	a6 = m.G0
	b = a6 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	a7 = m.G1
	bV = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	if l3 == Q {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 7147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 102944
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+102398, b)
	a = m.M
a:
	a5 = m.G1
	Fn11657(m, a5+7128, 449, a5+2701)
	a = m.M
	x = 0
e:
	m.G0 = b + 64
	return x
n:
	if f != 0 {
		goto C
	}
	u = 451
f:
	l = u
	n = 0
b:
	aY = m.G1
	Fn11657(m, aY+7128, l, aY+2701)
	a = m.M
	v = n
	w = 0
D:
	if v != 0 {
		goto E
	}
	j = w
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F == 0 {
		x = j
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		x = j
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		x = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = j
	goto e
F:
	bj = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	f = bj
	goto n
G:
	if k == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
g:
	bd = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[200])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if U == 0 {
		goto F
	}
	bf = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	f = bf
	goto n
l:
	if l2 != 1 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	c = z
	goto g
m:
	I = 0
	a8 = m.G1
	a9 = Fn11740(m, l3, l1+l2<<2, b+56, I, b+52, l2, G, a8+7147, I)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a9 < I {
		goto G
	}
	if l2 != 0 {
		c = k
		goto g
	}
	if k != 0 {
		c = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 7147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 102944
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, y+102398, b+32)
	a = m.M
	goto a
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	goto m
o:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	j = a2
	goto c
C:
	bk = m.G23
	if f == bk {
		goto p
	}
	bl = m.G24
	if f == bl {
		goto p
	}
	bm = m.G5
	if f != bm {
		goto J
	}
p:
	bn = m.G23
	Y = base.B2i32(f == bn)
K:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if Y != 0 {
		goto L
	}
	bo = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[202])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ac == 0 {
		goto M
	}
	bq = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	i = bq
N:
	if i != 0 {
		goto O
	}
	u = 452
	goto f
h:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	u = O
	goto f
r:
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		u = D
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		l = D
		n = 0
		goto b
	}
	O = D
	P = E
	goto h
J:
	X = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= X {
		Y = X
		goto K
	}
	D = 451
	E = f
	goto r
L:
	ah = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[195])))
	J = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[196])))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bw, J, bx)
	a = m.M
	if r == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		h = r
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ai + 1
	h = r
s:
	bB = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[201])))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if am == 0 {
		goto Q
	}
	bD = m.T0[am].(func(*base.Module, int32, int32) int32)(m, h, al)
	a = m.M
	e = bD
R:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto S
	}
	if 1073741823 < B {
		goto t
	}
	an = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	bF = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[200])))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if ap == 0 {
		goto T
	}
	bH = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	g = bH
U:
	if g == 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
V:
	ar = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	s = m.Env.PyObject_VectorcallMethod(m, bK, b+56, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto i
	}
	K = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		au = K
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto i
	}
	au = at
W:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if s == 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = m.G28
	if bL == bM {
		goto X
	}
	aA = b + 60
	o = 0
	t = e
	aB = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	d = Fn11651(m, t, aA, aB)
	a = m.M
	if o == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if d == 0 {
		goto d
	}
	bN = m.G23
	if d == bN {
		goto x
	}
	bO = m.G24
	if d == bO {
		goto x
	}
	bP = m.G5
	if d != bP {
		goto Z
	}
x:
	bQ = m.G23
	aP = base.B2i32(d == bQ)
aa:
	if aP != 0 {
		goto ab
	}
	p = d
k:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aT = m.Env.PyObject_VectorcallMethod(m, bU, b+56, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if aT == 0 {
		goto ad
	}
	v = p
	w = aT
	goto D
M:
	br = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	i = br
	goto N
O:
	bs = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[206])))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ae == 0 {
		goto ae
	}
	bu = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, i, ad)
	a = m.M
	q = bu
af:
	if q != 0 {
		goto ag
	}
	D = 452
	E = i
	goto r
ae:
	bv = m.Env.PyObject_GetAttr(m, i, ad)
	a = m.M
	q = bv
	goto af
ag:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		j = q
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag == 0 {
		a1 = i
		a2 = q
		goto o
	}
	j = q
	goto c
d:
	u = 453
	goto f
P:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto ah
	}
	by = m.G17
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, aj, bz)
	a = m.M
	if bA == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	ak = Fn11664(m, J)
	a = m.M
	if ak == 0 {
		goto d
	}
	h = ak
	goto s
Q:
	bE = m.Env.PyObject_GetAttr(m, h, al)
	a = m.M
	e = bE
	goto R
u:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	aO = 453
	if aN != 0 {
		l = aO
		n = 0
		goto b
	}
	O = aO
	P = e
	goto h
S:
	if 1073741823 < B {
		goto d
	}
	aJ = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	aK = 453
	aL = 0
	if aJ == aL {
		O = aK
		P = h
		goto h
	}
	l = aK
	n = aL
	goto b
T:
	bI = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	g = bI
	goto U
X:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aw + 1
ai:
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ax + 1
aj:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto z
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aA = b + 56
	o = N
	t = L
	aB = 2
	goto Y
Z:
	aI = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aI {
		aP = aI
		goto aa
	}
	l = 454
	n = d
	goto b
ab:
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[203])))
	C = m.Env.PyNumber_InPlaceAdd(m, d, bS)
	a = m.M
	if C == 0 {
		l = 455
		n = d
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		p = C
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		p = C
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = C
	goto k
ad:
	l = 456
	n = p
	goto b
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(aZ <= 1073741823) {
		j = w
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		j = w
		goto c
	}
	a1 = v
	a2 = w
	goto o
}
