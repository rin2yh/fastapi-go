//go:build !arm64 && !amd64

package p108

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p107"
	"unsafe"
)

func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, af, bA, y, ag, N, ah, O, ai, P, bB, bC, Q, aj, R int32
	var ak, z, bD, bE, bF, S, bG, bH, al, T, U, am, bI, an, ao, V int32
	var n, o, bJ, bK, bL, bM, ap, c, aq, A, bN, ar, bO, as, bP, bQ int32
	var k, at, au, av, aw, ax, ay, bR, W, bS, r, az, aA, bT, bU, bV int32
	var aB, h, bW, bX, X, Y, aC, aD, aE, aF, s, aG, p, aH, aI, d int32
	var aJ, aK, aL, aM, aN, aO, aP, bY, Z, bZ, t, aQ, aR, b0, b1, b2 int32
	var aS, i, b3, b4, aa, ab, aT, aU, aV, aW, aX, u, q, aY, aZ, e int32
	var a0, a1, a2, a3, a4, b5, b6, a5, a6, a7, b7, ac, a8, a9, j, b8 int32
	var ba, b9, ca, bb, cb, cc, cd, ce, bc, bd, B, be, bf, bg, bh, bi int32
	var C, D, E, bj, bk, bl, bm, bn, f, g, bo, v, F, cf, ad, ae int32
	var G, bp, l, H, bq, br, I, bs, bt, w, J, cg, ch, ci, K, bu int32
	var bv, L, bw, bx, by, x int32
	var cj int64
	_, _ = bF, ci
	bz = m.G0
	b = bz - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	af = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	cj = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
	if l3 == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto o
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto p
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21592
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, z+102398, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	by = m.G1
	Fn632(m, by+51148, 621, by+1605)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 21592
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, J+102398, b+32)
	a = m.M
	goto c
F:
	w = n + 2
	goto b
G:
	w = n + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
H:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bN = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[2])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if as == 0 {
		goto I
	}
	bP = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	k = bP
J:
	if k != 0 {
		goto K
	}
	f = c
	g = 623
a:
	bo = m.G1
	Fn632(m, bo+51148, g, bo+1605)
	a = m.M
	v = f
	F = 0
h:
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	ad = cf
	ae = v
	G = F
L:
	if 1073741823 < ad {
		l = G
		goto i
	}
	bp = ad + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bp
	if bp != 0 {
		l = G
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	l = G
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		x = l
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		x = l
		goto e
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		x = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = l
	goto e
q:
	al = (2 - l2) & 3
	if al == 0 {
		V = l2
		goto M
	}
	T = l2
	U = b + 72 + l2<<2
	am = al
N:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if bI == 0 {
		w = T
		goto b
	}
	an = T + 1
	ao = am + -1
	if ao != 0 {
		T = an
		U = U + 4
		am = ao
		goto N
	}
	V = an
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = V
	o = b + 72 + V<<2
O:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if bJ == 0 {
		w = n
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bK != 0 {
		goto P
	}
	w = n + 1
	goto b
C:
	S = 0
	bG = m.G1
	bH = Fn760(m, l3, ag, b+56, S, b+72, l2, y, bG+51538, S)
	a = m.M
	if bH < S {
		goto c
	}
	goto q
o:
	if l2 != 2 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = 0
	bB = m.G1
	bC = Fn760(m, l3, ag, b+56, P, b+72, l2, y, bB+51538, P)
	a = m.M
	if bC < P {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto p
P:
	bL = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bL == 0 {
		goto F
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bM == 0 {
		goto G
	}
	ap = n + 4
	if ap != 2 {
		n = ap
		o = o + 16
		goto O
	}
	goto f
I:
	bQ = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	k = bQ
	goto J
K:
	at = Fn790(m, k, A)
	a = m.M
	if 0 <= at {
		goto U
	}
	C = k
	D = c
	E = 623
V:
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		f = D
		g = E
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		f = D
		g = E
		goto a
	}
	bl = C
	bm = D
	bn = E
W:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	f = bm
	g = bn
	goto a
U:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if at == 0 {
		goto X
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		l = c
		goto i
	}
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	ad = ax
	ae = c
	G = c
	goto L
X:
	ay = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[3])))
	W = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[4])))
	bS = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bR, W, bS)
	a = m.M
	if r == 0 {
		goto Y
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		h = r
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = az + 1
	h = r
s:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bX = m.G28
	if bW == bX {
		goto Z
	}
	s = h
	aG = b + 60
	p = 0
	aH = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	aI = 0
	d = Fn628(m, s, aG, aH, aI)
	a = m.M
	if p == aI {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if d == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aP = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3])))
	Z = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[5])))
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bY, Z, bZ)
	a = m.M
	if t == 0 {
		goto ab
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		i = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ + 1
	i = t
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b4 = m.G28
	if b3 == b4 {
		goto ac
	}
	aX = b + 60
	u = i
	q = 0
	aY = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aZ = 0
	e = Fn628(m, u, aX, aY, aZ)
	a = m.M
	if q == aZ {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	a4 = 626
	if e == 0 {
		f = d
		g = a4
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = m.G29
	if b5 != b6 {
		goto ae
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		j = e
		goto af
	}
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	ac = a6
	a8 = e
ag:
	if 1073741823 < ac {
		goto x
	}
	a9 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	j = a8
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(b8)+64))
	if ba == 0 {
		goto ah
	}
	b9 = m.G1
	ca = m.Env.Py_EnterRecursiveCall(m, b9+10679)
	a = m.M
	if ca != 0 {
		goto n
	}
	bb = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, A, j, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bb != 0 {
		B = bb
		goto y
	}
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb != 0 {
		goto n
	}
	cc = m.G1
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	m.Env.PyErr_SetString(m, ce, cc+42561)
	a = m.M
n:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		f = d
		g = a4
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	bi = 626
	if bh != 0 {
		f = d
		g = bi
		goto a
	}
	bl = j
	bm = d
	bn = bi
	goto W
l:
	f = c
	g = 625
	goto a
Y:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ai
	}
	bT = m.G17
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aA, bU)
	a = m.M
	if bV == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aB = Fn635(m, W)
	a = m.M
	if aB == 0 {
		goto l
	}
	h = aB
	goto s
Z:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aC {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC + 1
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	s = X
	aG = b + 56
	p = Y
	aH = 2
	goto aa
ab:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto A
	}
	b0 = m.G17
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aR, b1)
	a = m.M
	if b2 != 0 {
		goto al
	}
	f = d
	g = 626
	goto a
A:
	aS = Fn635(m, Z)
	a = m.M
	if aS != 0 {
		i = aS
		goto v
	}
	f = d
	g = 626
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ac:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aT + 1
am:
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aU + 1
an:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	aX = b + 56
	u = aa
	q = ab
	aY = 2
	goto ad
ae:
	a7 = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if a7 == 0 {
		C = e
		D = d
		E = 626
		goto V
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = b7
	a8 = a7
	goto ag
y:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		v = d
		F = B
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		v = d
		F = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = d
	F = B
	goto h
ah:
	bc = 0
	bd = m.Env.PyObject_Call(m, A, j, bc)
	a = m.M
	if bd == bc {
		goto n
	}
	B = bd
	goto y
}
func Fn1567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, br, b, ac, N, O, ad, bs, bt, ae, bu, af, bv, ag, P, ah int32
	var bw, ai, bx, aj, Q, by, y, bz, bA, bB, z, ak, al, R, am, bC int32
	var A, bD, an, bE, S, T, U, ao, B, C, ap, bF, aq, ar, p, bG int32
	var D, bH, bI, bJ, E, as, at, F, au, av, aw, bK, ax, ay, az, aA int32
	var aB, c, q, g, aC, bL, bM, bN, aD, bO, bP, bQ, V, bR, bS, bT int32
	var j, aE, bU, bV, bW, bX, h, aF, aG, aH, aI, aJ, aK, aL, bY, W int32
	var bZ, r, aM, aN, b0, b1, b2, aO, d, aP, b3, X, b4, s, aQ, aR int32
	var b5, b6, b7, aS, G, i, k, Y, t, b8, b9, ca, cb, u, cc, cd int32
	var Z, aa, aT, aU, aV, aW, aX, v, l, aY, ce, cf, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, n, o, bc, bd, be, bf, H int32
	var bg, bh, e, f, bi, w, I, bj, bk, J, bl, bm, K, bn, bo, L int32
	var bp, bq, x int32
	var cg, ch int64
	_, _, _ = bB, bG, bJ
	ab = 0
	br = m.G0
	b = br - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	if l3 == ab {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 9341
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 102944
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, D+102398, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	aw = m.G1
	Fn1309(m, aw+9323, 520, aw+1774)
	a = m.M
	x = 0
c:
	m.G0 = b + 112
	return x
p:
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto h
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		x = w
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		x = w
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		x = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	x = w
	goto c
a:
	bi = m.G1
	Fn1309(m, bi+9323, f, bi+1774)
	a = m.M
	w = 0
	I = e
	goto p
r:
	q = 522
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		e = c
		f = q
		goto a
	}
	aC = 0
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[10])))
	bN = m.Env.PyDict_SetItem(m, g, bM, U)
	a = m.M
	if bN < aC {
		h = aC
		goto d
	}
	aD = 0
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[11])))
	bQ = m.Env.PyDict_SetItem(m, g, bP, T)
	a = m.M
	if bQ < aD {
		h = aD
		goto d
	}
	V = 0
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[12])))
	bT = m.Env.PyDict_SetItem(m, g, bS, C)
	a = m.M
	if bT < V {
		h = V
		goto d
	}
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		h = V
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
J:
	bU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(bU))) = C
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[13])))
	bX = m.Env.PyDict_SetItem(m, g, bW, j)
	a = m.M
	if 0 <= bX {
		goto K
	}
	h = j
d:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if h == 0 {
		e = c
		f = q
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		e = c
		f = q
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		e = c
		f = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = c
	f = q
	goto a
t:
	bK = *(*int32)(unsafe.Add(a, uint32(B)+152))
	ax = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if ax != 0 {
		c = ax
		goto r
	}
	ay = 520
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		e = az
		f = ay
		goto a
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	e = aB
	f = ay
	goto a
j:
	ao = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[8])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[9])))
	if ap < 1 {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bF != 12 {
		goto t
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[9]))) = ar
	p = *(*int32)(unsafe.Add(a, uint32(aq+870148+ar<<2)+3488))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	bG = m.Env.PyObject_Init(m, p, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
	goto r
n:
	if l2 != 1 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	bC = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(bC)))
	if A < 1073741824 {
		goto M
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
u:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = S
	U = S
	goto j
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
o:
	bs = m.G1
	bt = Fn1520(m, l3, l1+l2<<2, b+80, b+64, l2, N, bs+9341)
	a = m.M
	if bt < 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae != 0 {
		P = ae
		goto N
	}
	bu = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < af {
		goto O
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = af + 1
O:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	P = ag
N:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah != 0 {
		Q = ah
		goto P
	}
	bw = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ai {
		goto Q
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ai + 1
Q:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	Q = aj
P:
	if l2 != 0 {
		T = Q
		U = P
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if by != 0 {
		T = Q
		U = P
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 9341
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 102944
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, y+102398, b+32)
	a = m.M
	goto e
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	goto o
M:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if A == 1073741823 {
		goto u
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = A + 2
	goto u
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	aL = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[14])))
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[15])))
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bY, W, bZ)
	a = m.M
	if r == 0 {
		goto S
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		d = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aM + 1
	d = r
w:
	aP = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[14])))
	X = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[16])))
	b4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b3, X, b4)
	a = m.M
	if s == 0 {
		goto T
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		G = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ + 1
	G = s
x:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		bb = G
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = G
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto U
	}
	n = 0
	o = i
z:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if n == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	H = 524
	if o == 0 {
		e = c
		f = H
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		e = c
		f = H
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		e = c
		f = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = c
	f = H
	goto a
y:
	n = bb
	o = 0
	goto z
B:
	bb = 0
	goto y
l:
	e = c
	f = 524
	goto a
S:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto V
	}
	b0 = m.G17
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aN, b1)
	a = m.M
	if b2 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aO = Fn1312(m, W)
	a = m.M
	if aO == 0 {
		goto l
	}
	d = aO
	goto w
T:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto W
	}
	b5 = m.G17
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aR, b6)
	a = m.M
	if b7 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aS = Fn1312(m, X)
	a = m.M
	if aS == 0 {
		goto B
	}
	G = aS
	goto x
U:
	Y = 0
	t = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	ca = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[14])))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[19])))
	u = Fn1299(m, t+696244, Y, b8, c, b9, ca, cb)
	a = m.M
	if u == Y {
		n = k
		o = i
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = m.G28
	if cc == cd {
		goto X
	}
	aX = b + 80 | 4
	v = d
	l = Y
	aY = -2147483644
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cf
	aZ = 0
	a0 = Fn1298(m, v, aX, aY, aZ)
	a = m.M
	if l == aZ {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if a0 != 0 {
		w = a0
		I = c
		goto p
	}
	goto l
X:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aT + 1
Z:
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU + 1
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	aX = b + 80
	v = Z
	l = aa
	aY = 5
	goto Y
}
func Fn1573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, br, b, ac, N, O, ad, bs, bt, ae, bu, af, bv, ag, P, ah int32
	var bw, ai, bx, aj, Q, by, y, bz, bA, bB, z, ak, al, R, am, bC int32
	var A, bD, an, bE, S, T, U, ao, B, C, ap, bF, aq, ar, p, bG int32
	var D, bH, bI, bJ, E, as, at, F, au, av, aw, bK, ax, ay, az, aA int32
	var aB, c, q, g, aC, bL, bM, bN, aD, bO, bP, bQ, V, bR, bS, bT int32
	var j, aE, bU, bV, bW, bX, h, aF, aG, aH, aI, aJ, aK, aL, bY, W int32
	var bZ, r, aM, aN, b0, b1, b2, aO, d, aP, b3, X, b4, s, aQ, aR int32
	var b5, b6, b7, aS, G, i, k, Y, t, b8, b9, ca, cb, u, cc, cd int32
	var Z, aa, aT, aU, aV, aW, aX, v, l, aY, ce, cf, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, n, o, bc, bd, be, bf, H int32
	var bg, bh, e, f, bi, w, I, bj, bk, J, bl, bm, K, bn, bo, L int32
	var bp, bq, x int32
	var cg, ch int64
	_, _, _ = bB, bG, bJ
	ab = 0
	br = m.G0
	b = br - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	if l3 == ab {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 9418
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 102944
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, D+102398, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	aw = m.G1
	Fn1309(m, aw+9400, 562, aw+1774)
	a = m.M
	x = 0
c:
	m.G0 = b + 112
	return x
p:
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto h
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		x = w
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		x = w
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		x = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	x = w
	goto c
a:
	bi = m.G1
	Fn1309(m, bi+9400, f, bi+1774)
	a = m.M
	w = 0
	I = e
	goto p
r:
	q = 566
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		e = c
		f = q
		goto a
	}
	aC = 0
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[10])))
	bN = m.Env.PyDict_SetItem(m, g, bM, U)
	a = m.M
	if bN < aC {
		h = aC
		goto d
	}
	aD = 0
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[11])))
	bQ = m.Env.PyDict_SetItem(m, g, bP, T)
	a = m.M
	if bQ < aD {
		h = aD
		goto d
	}
	V = 0
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[12])))
	bT = m.Env.PyDict_SetItem(m, g, bS, C)
	a = m.M
	if bT < V {
		h = V
		goto d
	}
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		h = V
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
J:
	bU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(bU))) = C
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[13])))
	bX = m.Env.PyDict_SetItem(m, g, bW, j)
	a = m.M
	if 0 <= bX {
		goto K
	}
	h = j
d:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if h == 0 {
		e = c
		f = q
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		e = c
		f = q
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		e = c
		f = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = c
	f = q
	goto a
t:
	bK = *(*int32)(unsafe.Add(a, uint32(B)+152))
	ax = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if ax != 0 {
		c = ax
		goto r
	}
	ay = 562
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		e = az
		f = ay
		goto a
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	e = aB
	f = ay
	goto a
j:
	ao = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[21])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[22])))
	if ap < 1 {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bF != 12 {
		goto t
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[22]))) = ar
	p = *(*int32)(unsafe.Add(a, uint32(aq+870148+ar<<2)+3560))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	bG = m.Env.PyObject_Init(m, p, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
	goto r
n:
	if l2 != 1 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	bC = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(bC)))
	if A < 1073741824 {
		goto M
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
u:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = S
	U = S
	goto j
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
o:
	bs = m.G1
	bt = Fn1520(m, l3, l1+l2<<2, b+80, b+64, l2, N, bs+9418)
	a = m.M
	if bt < 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae != 0 {
		P = ae
		goto N
	}
	bu = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < af {
		goto O
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = af + 1
O:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	P = ag
N:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah != 0 {
		Q = ah
		goto P
	}
	bw = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ai {
		goto Q
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ai + 1
Q:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	Q = aj
P:
	if l2 != 0 {
		T = Q
		U = P
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if by != 0 {
		T = Q
		U = P
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 9418
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 102944
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, y+102398, b+32)
	a = m.M
	goto e
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	goto o
M:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if A == 1073741823 {
		goto u
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = A + 2
	goto u
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	aL = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[14])))
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[15])))
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bY, W, bZ)
	a = m.M
	if r == 0 {
		goto S
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		d = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aM + 1
	d = r
w:
	aP = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[14])))
	X = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[23])))
	b4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b3, X, b4)
	a = m.M
	if s == 0 {
		goto T
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		G = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ + 1
	G = s
x:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		bb = G
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = G
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto U
	}
	n = 0
	o = i
z:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if n == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	H = 568
	if o == 0 {
		e = c
		f = H
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		e = c
		f = H
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		e = c
		f = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = c
	f = H
	goto a
y:
	n = bb
	o = 0
	goto z
B:
	bb = 0
	goto y
l:
	e = c
	f = 568
	goto a
S:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto V
	}
	b0 = m.G17
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aN, b1)
	a = m.M
	if b2 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aO = Fn1312(m, W)
	a = m.M
	if aO == 0 {
		goto l
	}
	d = aO
	goto w
T:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto W
	}
	b5 = m.G17
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aR, b6)
	a = m.M
	if b7 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aS = Fn1312(m, X)
	a = m.M
	if aS == 0 {
		goto B
	}
	G = aS
	goto x
U:
	Y = 0
	t = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24])))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	ca = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[14])))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25])))
	u = Fn1299(m, t+696288, Y, b8, c, b9, ca, cb)
	a = m.M
	if u == Y {
		n = k
		o = i
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = m.G28
	if cc == cd {
		goto X
	}
	aX = b + 80 | 4
	v = d
	l = Y
	aY = -2147483644
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cf
	aZ = 0
	a0 = Fn1298(m, v, aX, aY, aZ)
	a = m.M
	if l == aZ {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if a0 != 0 {
		w = a0
		I = c
		goto p
	}
	goto l
X:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aT + 1
Z:
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU + 1
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	aX = b + 80
	v = Z
	l = aa
	aY = 5
	goto Y
}
func Fn1822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, bx, b, by, Z, aa, aq, bz, bA, r, E, bB, bC, bD, F, ar int32
	var d, bE, as, ab, bF, at, bG, G, bH, bI, bJ, au, av, bK, j, ac int32
	var ad, aw, bL, ae, bM, y, ax, ay, bN, bO, bP, az, s, aA, aB, aC int32
	var aD, aE, aF, bQ, aG, bR, aH, bS, bT, k, af, H, bU, aI, bV, aJ int32
	var bW, bX, t, I, aK, aL, aM, aN, aO, bY, ag, bZ, z, aP, aQ, b0 int32
	var b1, b2, aR, u, aS, aT, aU, b3, ah, b4, aV, b5, b6, c, J, b7 int32
	var aW, b8, aX, b9, ca, l, A, aY, cb, ai, cc, B, aZ, a0, cd, ce int32
	var cf, a1, cg, K, ch, a2, a3, v, a4, a5, a6, a7, ci, cj, ck, cl int32
	var a8, a9, ba, bb, i, C, bc, cm, cn, bd, be, bf, bg, co, cp, cq int32
	var cr, cs, L, ct, cu, f, cv, cw, cx, bh, bi, bj, cy, aj, N, bk int32
	var w, ak, x, bl, bm, g, bn, bo, O, P, bp, bq, al, am, Q, R int32
	var S, T, U, V, W, n, o, p, q, h, br, bs, cz, an, ao, X int32
	var bt, e, Y, bu, bv, bw, D int32
	var cA int64
	_, _, _ = bD, bJ, cs
	ap = 0
	bx = m.G0
	b = bx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	by = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cA
	if l3 == ap {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto c
	}
	if Z == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + 17137
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 102944
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, G+102398, b+16)
	a = m.M
c:
	bw = m.G1
	Fn1708(m, bw+17118, 150, bw+2326)
	a = m.M
	D = 0
e:
	m.G0 = b + 96
	return D
o:
	ac = 156
	ad = 0
	if j == ad {
		al = ad
		am = ac
		goto i
	}
	aw = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[29])))
	ae = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[30])))
	bM = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bL, ae, bM)
	a = m.M
	if y == 0 {
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		s = y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
	s = y
p:
	aA = 0
	aB = m.Env.PySequence_Contains(m, s, j)
	a = m.M
	if aB < aA {
		T = j
		U = s
		V = aA
		W = ac
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto r
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if aB != 1 {
		goto J
	}
	bQ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[31])))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aH == 0 {
		goto K
	}
	bS = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	k = bS
L:
	af = 157
	H = 0
	if k == H {
		al = H
		am = af
		goto i
	}
	bU = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[32])))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aJ == 0 {
		goto M
	}
	bW = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, d, aI)
	a = m.M
	t = bW
N:
	if t == 0 {
		Q = k
		R = H
		S = af
		goto g
	}
	I = Fn1823(m, k, t)
	a = m.M
	if I == 0 {
		T = t
		U = k
		V = H
		W = af
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		e = I
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		e = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e = I
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Y == 0 {
		D = e
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bu {
		D = e
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bv
	if bv != 0 {
		D = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	D = e
	goto e
O:
	bK = m.Env.PyObject_GetAttr(m, ab, as)
	a = m.M
	j = bK
	goto o
P:
	if r == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
j:
	bE = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[28])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if at == 0 {
		goto O
	}
	bG = m.T0[at].(func(*base.Module, int32, int32) int32)(m, ab, as)
	a = m.M
	j = bG
	goto o
m:
	if l2 != 1 {
		goto H
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ar + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	d = F
	goto j
n:
	bz = m.G1
	bA = Fn1806(m, l3, l1+l2<<2, b+80, b+92, l2, Z, bz+17137)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bA < 0 {
		goto P
	}
	if l2 != 0 {
		d = r
		goto j
	}
	if r != 0 {
		d = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 17137
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E + 102944
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, E+102398, b+48)
	a = m.M
	goto c
G:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aq + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	goto n
t:
	if 1073741823 < ao {
		e = X
		goto a
	}
	bt = ao + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bt
	if bt != 0 {
		e = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	e = X
	goto a
b:
	Fn1694(m, n)
	a = m.M
	Fn1694(m, o)
	a = m.M
	Fn1694(m, p)
	a = m.M
	br = m.G1
	Fn1708(m, br+17118, q, br+2326)
	a = m.M
	bs = 0
	if h == bs {
		e = bs
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	an = h
	ao = cz
	X = 0
	goto t
f:
	n = T
	o = U
	p = V
	q = W
	h = 0
	goto b
u:
	T = j
	U = 0
	V = ad
	W = ac
	goto f
g:
	T = 0
	U = Q
	V = R
	W = S
	goto f
i:
	Q = 0
	R = al
	S = am
	goto g
I:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto S
	}
	bN = m.G17
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, ay, bO)
	a = m.M
	if bP == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	az = Fn1720(m, ae)
	a = m.M
	if az == 0 {
		goto u
	}
	s = az
	goto p
J:
	aO = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[29])))
	ag = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[33])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bY, ag, bZ)
	a = m.M
	if z == 0 {
		goto T
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		u = z
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aP + 1
	u = z
v:
	aS = m.Env.PyObject_IsInstance(m, d, u)
	a = m.M
	if aS != -1 {
		goto U
	}
	Q = 0
	R = u
	S = 158
	goto g
K:
	bT = m.Env.PyObject_GetAttr(m, d, aG)
	a = m.M
	k = bT
	goto L
M:
	bX = m.Env.PyObject_GetAttr(m, d, aI)
	a = m.M
	t = bX
	goto N
w:
	al = 0
	am = bq
	goto i
x:
	bq = 158
	goto w
T:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto V
	}
	b0 = m.G17
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aQ, b1)
	a = m.M
	if b2 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aR = Fn1720(m, ag)
	a = m.M
	if aR == 0 {
		goto x
	}
	u = aR
	goto v
U:
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	b3 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[31])))
	if aS == 0 {
		goto W
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aV == 0 {
		goto X
	}
	b5 = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	c = b5
Y:
	J = 0
	if c != 0 {
		goto Z
	}
	Q = J
	R = 0
	S = 159
	goto g
h:
	bp = 0
	n = bp
	o = O
	p = bp
	q = P
	h = c
	goto b
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if l == v {
		goto aa
	}
	g = c
d:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if bn <= 1073741823 {
		goto ab
	}
	e = g
	goto a
W:
	cg = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[34])))
	ch = m.Env.PyObject_GetOptionalAttr(m, d, ah, b+80)
	a = m.M
	if ch != 0 {
		goto ac
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a2 {
		e = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a2 + 1
	e = K
	goto a
X:
	b6 = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	c = b6
	goto Y
Z:
	b7 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[35])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aX == 0 {
		goto ad
	}
	b9 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	l = b9
ae:
	A = 160
	if l == 0 {
		O = J
		P = A
		goto h
	}
	aY = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[29])))
	ai = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[36])))
	cc = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ai, cc)
	a = m.M
	if B == 0 {
		goto af
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		v = B
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ + 1
	v = B
	goto k
ad:
	ca = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	l = ca
	goto ae
af:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto B
	}
	cd = m.G17
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, a0, ce)
	a = m.M
	if cf != 0 {
		goto ag
	}
	n = 0
	o = J
	p = l
	q = A
	h = c
	goto b
B:
	a1 = Fn1720(m, ai)
	a = m.M
	if a1 != 0 {
		v = a1
		goto k
	}
	n = 0
	o = J
	p = l
	q = A
	h = c
	goto b
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ac:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a3 != 0 {
		e = a3
		goto a
	}
	bq = 163
	goto w
aa:
	ci = m.G23
	if c == ci {
		goto C
	}
	cj = m.G24
	if c == cj {
		goto C
	}
	ck = m.G5
	if c != ck {
		goto ah
	}
C:
	cl = m.G23
	bb = base.B2i32(c == cl)
ai:
	if bb != 0 {
		goto aj
	}
	g = c
	goto d
ah:
	a8 = 0
	a9 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a8 <= a9 {
		bb = a9
		goto ai
	}
	ba = 0
	n = ba
	o = ba
	p = a8
	q = A
	h = c
	goto b
aj:
	i = 0
	C = Fn1816(m, c, i, i)
	a = m.M
	if C == i {
		O = i
		P = A
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[37])))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	if C == cn {
		g = c
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+56))
	if bf == 0 {
		goto ak
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if bg != 0 {
		goto al
	}
ak:
	co = *(*int32)(unsafe.Add(a, uint32(be)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	cp = m.G1
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, cp+60018, b)
	a = m.M
	O = i
	P = 161
	goto h
al:
	L = 161
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[38])))
	f = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, cu)
	a = m.M
	if f == 0 {
		O = i
		P = L
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cw = m.G12
	if cv != cw {
		goto E
	}
	cx = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if cx == 0 {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh <= 1073741823 {
		goto am
	}
	w = f
l:
	ak = Fn1816(m, c, -1, 1)
	a = m.M
	if ak != 0 {
		goto an
	}
	n = 0
	o = i
	p = w
	q = L
	h = c
	goto b
F:
	if 1073741823 < aj {
		w = N
		goto l
	}
	bk = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		w = N
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	w = N
	goto l
E:
	bj = m.Env.PySequence_List(m, f)
	a = m.M
	if bj != 0 {
		goto ao
	}
	n = f
	o = i
	p = 0
	q = L
	h = c
	goto b
am:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	aj = bi
	N = f
	goto F
ao:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = cy
	N = bj
	goto F
an:
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if x == 0 {
		n = ak
		o = i
		p = w
		q = L
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = w
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		g = x
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		g = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = x
	goto d
ab:
	bo = bn + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	an = g
	ao = bo
	X = g
	goto t
}
func Fn1839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bA, b, bB, V, W, am, bC, bD, k, L, bE, bF, bG, N, an int32
	var x, ao, bH, X, bI, y, ap, O, bJ, bK, bL, aq, ar, as, bM, bN int32
	var bO, at, e, au, bP, bQ, av, aw, ax, q, bR, ay, bS, P, Q, Y int32
	var R, az, d, S, z, aA, c, l, bT, bU, aB, bV, Z, aC, aa, aD int32
	var ab, aE, ac, aF, aG, bW, bX, bY, aH, aI, aJ, bZ, ad, b0, A, aK int32
	var aL, b1, b2, b3, aM, i, b4, b5, ae, af, aN, aO, aP, aQ, aR, r int32
	var B, aS, h, aT, aU, aV, aW, b6, b7, b8, b9, aX, aY, aZ, a0, a1 int32
	var ca, ag, cb, C, a2, a3, cc, cd, ce, a4, a5, a6, a7, j, cf, cg int32
	var ah, ai, a8, a9, ba, bb, bc, s, D, bd, t, be, bf, bg, bh, ch int32
	var ci, T, bi, bj, u, bk, bl, bm, cj, bn, ck, bo, cl, bp, cm, cn int32
	var aj, ak, bq, br, E, F, G, H, I, J, bs, bt, f, g, bu, n int32
	var o, v, w, bv, bw, p, U, bx, by, bz, K int32
	var co int64
	_, _ = bG, bL
	al = 0
	bA = m.G0
	b = bA - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	bB = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = co
	if l3 == al {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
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
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 55200
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 102944
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, O+102398, b)
	a = m.M
b:
	bz = m.G1
	Fn1708(m, bz+55181, 362, bz+2326)
	a = m.M
	K = 0
d:
	m.G0 = b + 64
	return K
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U == 0 {
		K = p
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bx {
		K = p
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = by
	if by != 0 {
		K = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	K = p
	goto d
f:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		p = v
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		p = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = v
	goto e
c:
	if o == 0 {
		p = n
		goto e
	}
	v = n
	w = o
	goto f
a:
	bu = m.G1
	Fn1708(m, bu+55181, f, bu+2326)
	a = m.M
	n = 0
	o = g
	goto c
r:
	f = 363
	g = 0
	goto a
i:
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bP = m.G12
	if au == bP {
		goto J
	}
	bQ = m.G29
	if au != bQ {
		goto K
	}
J:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av <= 1073741823 {
		goto L
	}
	d = e
	S = 0
	z = 0
j:
	aA = b + 60
	c = 0
	l = S
M:
	if z != 0 {
		goto N
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bT != bU {
		goto O
	}
	if aB <= l {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(bV+l<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aC < 1073741824 {
		ab = Z
		aE = aC
		goto s
	}
	ac = Z
t:
	u = ac
	bk = l + 1
P:
	if c == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if x != u {
		c = u
		l = bk
		goto M
	}
	cj = m.G23
	bn = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < bn {
		goto Q
	}
	ck = m.G23
	*(*int32)(unsafe.Add(a, uint32(ck))) = bn + 1
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	cl = m.G23
	if bo <= 1073741823 {
		goto R
	}
	v = cl
	w = u
	goto f
S:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto T
	}
	bM = m.G17
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, as, bN)
	a = m.M
	if bO == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	at = Fn1720(m, X)
	a = m.M
	if at == 0 {
		goto r
	}
	e = at
	goto i
U:
	if k == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
l:
	ao = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[29])))
	X = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[40])))
	bI = *(*int32)(unsafe.Add(a, uint32(X)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bH, X, bI)
	a = m.M
	if y == 0 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ap {
		e = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ap + 1
	e = y
	goto i
p:
	if l2 != 1 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	x = N
	goto l
q:
	bC = m.G1
	bD = Fn1806(m, l3, l1+l2<<2, b+56, b+52, l2, V, bC+55200)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bD < 0 {
		goto U
	}
	if l2 != 0 {
		x = k
		goto l
	}
	if k != 0 {
		x = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 55200
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 102944
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, L+102398, b+32)
	a = m.M
	goto b
H:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	goto q
m:
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		f = I
		g = J
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		f = I
		g = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	f = I
	g = J
	goto a
h:
	if E == 0 {
		f = F
		g = G
		goto a
	}
	H = E
	I = F
	J = G
	goto m
u:
	aj = 363
	ak = 0
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		E = q
		F = aj
		G = ak
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		E = q
		F = aj
		G = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	E = q
	F = aj
	G = ak
	goto h
v:
	if 1073741823 < Y {
		d = P
		S = Q
		z = R
		goto j
	}
	az = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		d = P
		S = Q
		z = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = P
	S = Q
	z = R
	goto j
K:
	q = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if q == 0 {
		goto u
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+112))
	if ay == 0 {
		goto u
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	P = q
	Q = -1
	Y = bS
	R = ay
	goto v
L:
	aw = av + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	ax = 0
	P = e
	Q = ax
	Y = aw
	R = ax
	goto v
g:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aJ = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[29])))
	ad = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[41])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, ad, b0)
	a = m.M
	if A == 0 {
		goto X
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		i = A
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
	i = A
x:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b5 = m.G28
	if b4 == b5 {
		goto Y
	}
	aR = -2147483647
	r = 0
	B = i
	aS = aA
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	h = Fn1714(m, B, aS, aR)
	a = m.M
	if r == 0 {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if h != 0 {
		goto aa
	}
	f = 369
	g = c
	goto a
N:
	aF = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aF != 0 {
		u = aF
		bk = l
		goto P
	}
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto g
	}
	bW = m.G30
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = Fn1741(m, aG, bX)
	a = m.M
	if bY != 0 {
		goto ab
	}
	H = d
	I = 363
	J = c
	goto m
s:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE + 1
	ac = ab
	goto t
O:
	if aB <= l {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+16+l<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		ac = aa
		goto t
	}
	ab = aa
	aE = aD
	goto s
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
X:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto z
	}
	b1 = m.G17
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aL, b2)
	a = m.M
	if b3 != 0 {
		goto ac
	}
	f = 369
	g = c
	goto a
z:
	aM = Fn1720(m, ad)
	a = m.M
	if aM != 0 {
		i = aM
		goto x
	}
	f = 369
	g = c
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
Y:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aN {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aN + 1
ad:
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aO {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aO + 1
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aR = 2
	r = af
	B = ae
	aS = b + 56
	goto Z
aa:
	b6 = m.G23
	if h == b6 {
		goto B
	}
	b7 = m.G24
	if h == b7 {
		goto B
	}
	b8 = m.G5
	if h != b8 {
		goto af
	}
B:
	b9 = m.G23
	aY = base.B2i32(h == b9)
ag:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if aY == 0 {
		goto ah
	}
	a1 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[29])))
	ag = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[42])))
	cb = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ca, ag, cb)
	a = m.M
	if C == 0 {
		goto ai
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		j = C
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a2 + 1
	j = C
D:
	cf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cg = m.G28
	if cf == cg {
		goto aj
	}
	bc = -2147483647
	s = 0
	D = j
	bd = aA
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = Fn1714(m, D, bd, bc)
	a = m.M
	if s == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	if t != 0 {
		goto al
	}
	f = 370
	g = c
	goto a
af:
	aX = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto ag
	}
	E = h
	F = 369
	G = c
	goto h
ah:
	a5 = m.G24
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		n = a5
		o = c
		goto c
	}
	a7 = m.G24
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	n = a7
	o = c
	goto c
ai:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto F
	}
	cc = m.G17
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, a3, cd)
	a = m.M
	if ce != 0 {
		goto am
	}
	f = 370
	g = c
	goto a
F:
	a4 = Fn1720(m, ag)
	a = m.M
	if a4 != 0 {
		j = a4
		goto D
	}
	f = 370
	g = c
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aj:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a8 + 1
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a9 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a9 + 1
ao:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto G
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	bc = 2
	s = ai
	D = ah
	bd = b + 56
	goto ak
al:
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[43])))
	T = m.Env.PyObject_RichCompare(m, t, ci, int32(2))
	a = m.M
	if T == 0 {
		H = t
		I = 370
		J = c
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		n = T
		o = c
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		n = T
		o = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = T
	o = c
	goto c
R:
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	cm = m.G23
	if bp != 0 {
		v = cm
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cn = m.G23
	v = cn
	w = u
	goto f
}
func Fn2875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, b, h, bq, q, r, l, br, bs, W, bt, X, bu, Y, s, Z int32
	var bv, aa, bw, ab, t, ac, bx, ad, by, ae, u, af, bz, ag, bA, ah int32
	var v, ai, bB, aj, bC, ak, w, al, bD, am, bE, an, x, ao, bF, ap int32
	var bG, aq, y, ar, bH, as, bI, at, z, au, bJ, av, bK, aw, A, ax int32
	var bL, ay, bM, az, B, aA, bN, aB, bO, aC, C, aD, bP, aE, bQ, aF int32
	var bR, c, bS, aG, bT, aH, bU, aI, bV, aJ, bW, aK, bX, aL, bY, aM int32
	var bZ, aN, b0, aO, b1, aP, b2, aQ, b3, d, aR, n, b4, b5, b6, D int32
	var E, o, aS, aT, aU, aV, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, aW, b7, S, b8, k, aX, aY, b9, ca, cb, aZ, f, cc, cd int32
	var T, U, a0, a1, a2, a3, e, g, a4, a5, a6, ce, i, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, V, p, bl, bm, bn int32
	var bo int32
	var j, cf, cg, ch, ci, cj, ck int64
	_ = b6
	bp = m.G0
	b = bp - 144
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	h = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bq
	cf = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	if l3 == 0 {
		goto g
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < q {
		D = q
		goto b
	}
	if r == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	l = 0
	br = m.G1
	bs = Fn2834(m, l3, l1+l2<<2, b+80, l, b+32, l, r, br+70706, l)
	a = m.M
	if bs < l {
		D = q
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if W != 0 {
		s = W
		goto o
	}
	bt = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < X {
		goto p
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = X + 1
p:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	s = Y
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Z != 0 {
		t = Z
		goto q
	}
	bv = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aa {
		goto r
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aa + 1
r:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	t = ab
q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ac != 0 {
		u = ac
		goto s
	}
	bx = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ad {
		goto t
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ad + 1
t:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	u = ae
s:
	af = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if af != 0 {
		v = af
		goto u
	}
	bz = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ag {
		goto v
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ag + 1
v:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	v = ah
u:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ai != 0 {
		w = ai
		goto w
	}
	bB = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aj {
		goto x
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = aj + 1
x:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	w = ak
w:
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al != 0 {
		x = al
		goto y
	}
	bD = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < am {
		goto z
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = am + 1
z:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	x = an
y:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao != 0 {
		y = ao
		goto A
	}
	bF = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ap {
		goto B
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = ap + 1
B:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	y = aq
A:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar != 0 {
		z = ar
		goto C
	}
	bH = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < as {
		goto D
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = as + 1
D:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	z = at
C:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au != 0 {
		A = au
		goto E
	}
	bJ = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < av {
		goto F
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = av + 1
F:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	A = aw
E:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ax != 0 {
		B = ax
		goto G
	}
	bL = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ay {
		goto H
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = ay + 1
H:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	B = az
G:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA != 0 {
		C = aA
		goto I
	}
	bN = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aB {
		goto J
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aB + 1
J:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	C = aC
I:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD != 0 {
		F = t
		G = aD
		H = s
		I = u
		J = v
		K = w
		L = x
		N = y
		O = z
		P = A
		Q = B
		R = C
		goto i
	}
	bP = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aE {
		goto K
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aE + 1
K:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	F = t
	G = aF
	H = s
	I = u
	J = v
	K = w
	L = x
	N = y
	O = z
	P = A
	Q = B
	R = C
i:
	aW = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[51])))
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[52])))
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, b7, S, b8)
	a = m.M
	if k == 0 {
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		f = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aX + 1
	f = k
j:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cd = m.G28
	if cc == cd {
		goto M
	}
	e = 0
	g = f
	a4 = b + 80 | 4
	a5 = -2147483648
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	a6 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	i = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[54])))
	if i == 0 {
		goto O
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a7 + 1
P:
	a8 = m.Env.PyObject_Vectorcall(m, g, a4, a5, i)
	a = m.M
	if e == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if a8 == 0 {
		goto a
	}
	bk = a8
Q:
	V = 0
R:
	p = *(*int32)(unsafe.Add(a, uint32(b+32+V)))
	if p == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	bn = V + 4
	if bn != 48 {
		V = bn
		goto R
	}
	bo = bk
S:
	m.G0 = b + 144
	return bo
b:
	E = D
T:
	o = *(*int32)(unsafe.Add(a, uint32(b+32+E)))
	if o == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	aU = E + 4
	if aU != 48 {
		E = aU
		goto T
	}
	aV = m.G1
	Fn2729(m, aV+70680, 785, aV+2572)
	a = m.M
	bo = 0
	goto S
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70706
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, n+102398, b)
	a = m.M
	D = aR
	goto b
g:
	if l2 != 0 {
		goto h
	}
	bR = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bR)))
	if c < 1073741824 {
		goto U
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bS
V:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bT
W:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bU
X:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
Y:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bW
Z:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX
aa:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bY
ab:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
ac:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
ad:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
ae:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2
m:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	F = d
	G = d
	H = d
	I = d
	J = d
	K = d
	L = d
	N = d
	O = d
	P = d
	Q = d
	R = d
	goto i
af:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c + 11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	if c == 1073741813 {
		goto m
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = c + 12
	goto m
ag:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = c + 10
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	if c < 1073741814 {
		goto af
	}
	goto ae
ah:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = c + 9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	if c != 1073741815 {
		goto ag
	}
	goto ad
ai:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	if c < 1073741816 {
		goto ah
	}
	goto ac
aj:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	if c != 1073741817 {
		goto ai
	}
	goto ab
ak:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	if c < 1073741818 {
		goto aj
	}
	goto aa
al:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	if c != 1073741819 {
		goto ak
	}
	goto Z
am:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	if c < 1073741820 {
		goto al
	}
	goto Y
an:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	if c != 1073741821 {
		goto am
	}
	goto X
ao:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	if c < 1073741822 {
		goto an
	}
	goto W
U:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	if c != 1073741823 {
		goto ao
	}
	goto V
a:
	bj = m.G1
	Fn2729(m, bj+70680, 826, bj+2572)
	a = m.M
	bk = 0
	goto Q
L:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto ap
	}
	b9 = m.G17
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aY, ca)
	a = m.M
	if cb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aZ = Fn2745(m, S)
	a = m.M
	if aZ == 0 {
		goto a
	}
	f = aZ
	goto j
M:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a0 + 1
aq:
	a1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a1 + 1
ar:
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
	e = U
	g = T
	a4 = b + 80
	a5 = 1
	goto N
O:
	if e == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn2882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, h, br, t, u, n, bs, bt, Z, bu, aa, bv, ab, v, ac int32
	var bw, ad, bx, ae, w, af, by, ag, bz, ah, x, ai, bA, aj, bB, ak int32
	var y, al, bC, am, bD, an, z, ao, bE, ap, bF, aq, A, ar, bG, as int32
	var bH, at, B, au, bI, av, bJ, aw, C, ax, bK, o, ay, D, az, bL int32
	var aA, bM, aB, E, aC, bN, aD, bO, aE, F, aF, bP, aG, bQ, aH, bR int32
	var c, bS, aI, bT, aJ, bU, aK, bV, aL, bW, aM, bX, aN, bY, aO, bZ int32
	var b0, b1, p, aP, b2, j, b3, aQ, b4, aR, b5, d, aS, q, b6, b7 int32
	var b8, G, H, r, aT, aU, aV, aW, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, aX, b9, V, ca, l, aY, aZ, cb, cc, cd, a0, f int32
	var ce, cf, W, X, a1, a2, a3, a4, e, g, a5, a6, a7, cg, i, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, Y, s, bm int32
	var bn, bo, bp int32
	var k, ch, ci, cj, ck, cl, cm int64
	_ = b8
	bq = m.G0
	b = bq - 144
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	h = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	ch = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	if l3 == 0 {
		goto g
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < t {
		G = t
		goto b
	}
	if u == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	n = 0
	bs = m.G1
	bt = Fn2834(m, l3, l1+l2<<2, b+80, n, b+32, n, u, bs+70967, n)
	a = m.M
	if bt < n {
		G = t
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Z != 0 {
		v = Z
		goto p
	}
	bu = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < aa {
		goto q
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = aa + 1
q:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	v = ab
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ac != 0 {
		w = ac
		goto r
	}
	bw = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ad {
		goto s
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ad + 1
s:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	w = ae
r:
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if af != 0 {
		x = af
		goto t
	}
	by = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ag {
		goto u
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ag + 1
u:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	x = ah
t:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ai != 0 {
		y = ai
		goto v
	}
	bA = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aj {
		goto w
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aj + 1
w:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	y = ak
v:
	al = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if al != 0 {
		z = al
		goto x
	}
	bC = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < am {
		goto y
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = am + 1
y:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	z = an
x:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao != 0 {
		A = ao
		goto z
	}
	bE = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ap {
		goto A
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = ap + 1
A:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	A = aq
z:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar != 0 {
		B = ar
		goto B
	}
	bG = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < as {
		goto C
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = as + 1
C:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	B = at
B:
	au = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au != 0 {
		C = au
		goto D
	}
	bI = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < av {
		goto E
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = av + 1
E:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	C = aw
D:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ax != 0 {
		D = ax
		goto F
	}
	bK = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[62])))
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	D = o
F:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az != 0 {
		E = az
		goto H
	}
	bL = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aA {
		goto I
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = aA + 1
I:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	E = aB
H:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC != 0 {
		F = aC
		goto J
	}
	bN = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aD {
		goto K
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aD + 1
K:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	F = aE
J:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aF != 0 {
		I = v
		J = aF
		K = D
		L = w
		N = x
		O = y
		P = z
		Q = A
		R = B
		S = C
		T = E
		U = F
		goto i
	}
	bP = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aG {
		goto L
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aG + 1
L:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	I = v
	J = aH
	K = D
	L = w
	N = x
	O = y
	P = z
	Q = A
	R = B
	S = C
	T = E
	U = F
i:
	aX = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[51])))
	V = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[52])))
	ca = *(*int32)(unsafe.Add(a, uint32(V)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, b9, V, ca)
	a = m.M
	if l == 0 {
		goto M
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		f = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aY + 1
	f = l
j:
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = m.G28
	if ce == cf {
		goto N
	}
	e = 0
	g = f
	a5 = b + 80 | 4
	a6 = -2147483648
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	a7 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cg
	i = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[64])))
	if i == 0 {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a8 + 1
Q:
	a9 = m.Env.PyObject_Vectorcall(m, g, a5, a6, i)
	a = m.M
	if e == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if a9 == 0 {
		goto a
	}
	bl = a9
R:
	Y = 0
S:
	s = *(*int32)(unsafe.Add(a, uint32(b+32+Y)))
	if s == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
d:
	bo = Y + 4
	if bo != 48 {
		Y = bo
		goto S
	}
	bp = bl
T:
	m.G0 = b + 144
	return bp
b:
	H = G
U:
	r = *(*int32)(unsafe.Add(a, uint32(b+32+H)))
	if r == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	aV = H + 4
	if aV != 48 {
		H = aV
		goto U
	}
	aW = m.G1
	Fn2729(m, aW+70941, 1230, aW+2572)
	a = m.M
	bp = 0
	goto T
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 70967
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21592
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, q+102398, b)
	a = m.M
	G = aS
	goto b
g:
	if l2 != 0 {
		goto h
	}
	bR = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bR)))
	if c < 1073741824 {
		goto V
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bS
W:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bT
X:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bU
Y:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
Z:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bW
aa:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX
ab:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bY
m:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b0
	b1 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[62])))
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aP + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	b2 = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b2)))
	if j < 1073741824 {
		goto ad
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
ae:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
n:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	I = d
	J = d
	K = p
	L = d
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	goto i
af:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	if c == 1073741817 {
		goto m
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c + 8
	goto m
ag:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	if c < 1073741818 {
		goto af
	}
	goto ab
ah:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	if c != 1073741819 {
		goto ag
	}
	goto aa
ai:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	if c < 1073741820 {
		goto ah
	}
	goto Z
aj:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	if c != 1073741821 {
		goto ai
	}
	goto Y
ak:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	if c < 1073741822 {
		goto aj
	}
	goto X
V:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	if c != 1073741823 {
		goto ak
	}
	goto W
al:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = j + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	if 1073741821 < j {
		goto n
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = j + 3
	goto n
ad:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	if j != 1073741823 {
		goto al
	}
	goto ae
a:
	bk = m.G1
	Fn2729(m, bk+70941, 1273, bk+2572)
	a = m.M
	bl = 0
	goto R
M:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto am
	}
	cb = m.G17
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aZ, cc)
	a = m.M
	if cd == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	a0 = Fn2745(m, V)
	a = m.M
	if a0 == 0 {
		goto a
	}
	f = a0
	goto j
N:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a1 + 1
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a2 + 1
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	e = X
	g = W
	a5 = b + 80
	a6 = 1
	goto O
P:
	if e == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn2908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, b, q, bq, P, Q, ac, R, ad, S, br, bs, ae, bt, af, bu int32
	var ag, r, ah, bv, ai, bw, aj, s, ak, bx, al, by, am, t, an, bz int32
	var ao, bA, ap, u, bB, T, bC, U, aq, V, ar, bD, k, bE, as, at int32
	var bF, au, bG, bH, av, W, bI, bJ, l, v, bK, bL, bM, w, x, y int32
	var z, aw, bN, bO, bP, X, bQ, n, ax, ay, bR, bS, bT, az, c, Y int32
	var d, aA, bU, bV, bW, bX, bY, bZ, b0, b1, Z, aa, aB, aC, aD, aE int32
	var g, e, aF, aG, aH, b2, i, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, A, aS, aT, h, f, aU, aV, aW, aX, j, aY, o, B, aZ, a0 int32
	var C, a1, a2, D, a3, a4, E, a5, a6, F, a7, a8, G, a9, ba, bb int32
	var H, b3, b4, b5, I, bc, bd, J, be, bf, K, bg, bh, L, bi, bj int32
	var N, bk, bl, O, bm, bn, bo, p int32
	var ab, b6, b7, b8 int64
	_, _ = bM, b5
	bp = m.G0
	b = bp - 128
	m.G0 = b
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	q = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	b6 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b8
	if l3 == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 38088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21592
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, v+102398, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	bo = m.G1
	Fn2729(m, bo+38062, 2474, bo+2572)
	a = m.M
	p = 0
d:
	m.G0 = b + 128
	return p
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 38088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 21592
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, H+102398, b+32)
	a = m.M
	goto f
e:
	aw = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[51])))
	X = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[52])))
	bQ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bP, X, bQ)
	a = m.M
	if n == 0 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		c = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ax + 1
	c = n
v:
	Y = 2511
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		h = c
		f = Y
		goto a
	}
	aA = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[69])))
	bV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[70])))
	bW = m.Env.PyDict_SetItem(m, d, bU, bV)
	a = m.M
	if bW < 0 {
		h = c
		f = Y
		goto a
	}
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[71])))
	bZ = m.Env.PyDict_SetItem(m, d, bY, bO)
	a = m.M
	if bZ < 0 {
		h = c
		f = Y
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G28
	if b0 == b1 {
		goto G
	}
	g = c
	e = 0
	aF = b + 96 | 4
	aG = -2147483648
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aH = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	i = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[73])))
	if i == 0 {
		goto I
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aI + 1
J:
	aJ = m.Env.PyObject_Vectorcall(m, g, aF, aG, i)
	a = m.M
	if e == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if aJ != 0 {
		o = aJ
		goto K
	}
	j = 2509
b:
	aY = m.G1
	Fn2729(m, aY+38062, j, aY+2572)
	a = m.M
	o = 0
K:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G == 0 {
		p = o
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		p = o
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	p = o
	goto d
r:
	if l2 != 2 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	bD = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	if k < 1073741824 {
		goto N
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
O:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	bF = *(*int32)(unsafe.Add(a, uint32(at)))
	W = bF
P:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	if 1073741823 < W {
		goto z
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = W + 1
z:
	l = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	w = l
	x = l
	y = l
	z = l
	goto e
s:
	S = 0
	br = m.G1
	bs = Fn2834(m, l3, l1+l2<<2, b+96, S, b+64, l2, P, br+38088, S)
	a = m.M
	if bs < S {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae != 0 {
		r = ae
		goto Q
	}
	bt = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < af {
		goto R
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = af + 1
R:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	r = ag
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah != 0 {
		s = ah
		goto S
	}
	bv = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ai {
		goto T
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ai + 1
T:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	s = aj
S:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak != 0 {
		t = ak
		goto U
	}
	bx = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < al {
		goto V
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = al + 1
V:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	t = am
U:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an != 0 {
		u = an
		goto W
	}
	bz = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ao {
		goto X
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ao + 1
X:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	u = ap
W:
	if 1 < uint32(l2) {
		w = u
		x = r
		y = s
		z = t
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bB == 0 {
		bb = l2
		goto u
	}
	T = l2 + 1
	if T == 2 {
		w = u
		x = r
		y = s
		z = t
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+64+T<<2)))
	if bC == 0 {
		bb = T
		goto u
	}
	w = u
	x = r
	y = s
	z = t
	goto e
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ad {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ad + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	goto s
D:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	goto t
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = k + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	if k < 1073741822 {
		goto ab
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	goto z
N:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	if k != 1073741823 {
		goto aa
	}
	goto O
ab:
	bH = m.G5
	av = k + 3
	*(*int32)(unsafe.Add(a, uint32(bH))) = av
	W = av
	goto P
F:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto A
	}
	bR = m.G17
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, ay, bS)
	a = m.M
	if bT != 0 {
		goto ac
	}
	j = 2509
	goto b
A:
	az = Fn2745(m, X)
	a = m.M
	if az != 0 {
		c = az
		goto v
	}
	j = 2509
	goto b
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
a:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if d == 0 {
		j = f
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		j = f
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		j = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = f
	goto b
G:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC + 1
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto C
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	g = Z
	e = aa
	aF = b + 96
	aG = 1
	goto H
I:
	A = 2509
	if e == 0 {
		h = g
		f = A
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		h = g
		f = A
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		h = g
		f = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = g
	f = A
	goto a
}
func Fn2912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, b, q, bq, P, Q, ac, R, ad, S, br, bs, ae, bt, af, bu int32
	var ag, r, ah, bv, ai, bw, aj, s, ak, bx, al, by, am, t, an, bz int32
	var ao, bA, ap, u, bB, T, bC, U, aq, V, ar, bD, k, bE, as, at int32
	var bF, au, bG, bH, av, W, bI, bJ, l, v, bK, bL, bM, w, x, y int32
	var z, aw, bN, bO, bP, X, bQ, n, ax, ay, bR, bS, bT, az, c, Y int32
	var d, aA, bU, bV, bW, bX, bY, bZ, b0, b1, Z, aa, aB, aC, aD, aE int32
	var g, e, aF, aG, aH, b2, i, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, A, aS, aT, h, f, aU, aV, aW, aX, j, aY, o, B, aZ, a0 int32
	var C, a1, a2, D, a3, a4, E, a5, a6, F, a7, a8, G, a9, ba, bb int32
	var H, b3, b4, b5, I, bc, bd, J, be, bf, K, bg, bh, L, bi, bj int32
	var N, bk, bl, O, bm, bn, bo, p int32
	var ab, b6, b7, b8 int64
	_, _ = bM, b5
	bp = m.G0
	b = bp - 128
	m.G0 = b
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	q = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	b6 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b8
	if l3 == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 37384
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21592
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, v+102398, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	bo = m.G1
	Fn2729(m, bo+37358, 2611, bo+2572)
	a = m.M
	p = 0
d:
	m.G0 = b + 128
	return p
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 37384
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 21592
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, H+102398, b+32)
	a = m.M
	goto f
e:
	aw = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[51])))
	X = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[52])))
	bQ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bP, X, bQ)
	a = m.M
	if n == 0 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		c = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ax + 1
	c = n
v:
	Y = 2646
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		h = c
		f = Y
		goto a
	}
	aA = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[69])))
	bV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[70])))
	bW = m.Env.PyDict_SetItem(m, d, bU, bV)
	a = m.M
	if bW < 0 {
		h = c
		f = Y
		goto a
	}
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[71])))
	bZ = m.Env.PyDict_SetItem(m, d, bY, bO)
	a = m.M
	if bZ < 0 {
		h = c
		f = Y
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G28
	if b0 == b1 {
		goto G
	}
	g = c
	e = 0
	aF = b + 96 | 4
	aG = -2147483648
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aH = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	i = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[73])))
	if i == 0 {
		goto I
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aI + 1
J:
	aJ = m.Env.PyObject_Vectorcall(m, g, aF, aG, i)
	a = m.M
	if e == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if aJ != 0 {
		o = aJ
		goto K
	}
	j = 2644
b:
	aY = m.G1
	Fn2729(m, aY+37358, j, aY+2572)
	a = m.M
	o = 0
K:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G == 0 {
		p = o
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		p = o
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	p = o
	goto d
r:
	if l2 != 2 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	bD = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	if k < 1073741824 {
		goto N
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
O:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	bF = *(*int32)(unsafe.Add(a, uint32(at)))
	W = bF
P:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	if 1073741823 < W {
		goto z
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = W + 1
z:
	l = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	w = l
	x = l
	y = l
	z = l
	goto e
s:
	S = 0
	br = m.G1
	bs = Fn2834(m, l3, l1+l2<<2, b+96, S, b+64, l2, P, br+37384, S)
	a = m.M
	if bs < S {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae != 0 {
		r = ae
		goto Q
	}
	bt = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < af {
		goto R
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = af + 1
R:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	r = ag
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah != 0 {
		s = ah
		goto S
	}
	bv = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ai {
		goto T
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ai + 1
T:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	s = aj
S:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak != 0 {
		t = ak
		goto U
	}
	bx = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < al {
		goto V
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = al + 1
V:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	t = am
U:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an != 0 {
		u = an
		goto W
	}
	bz = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ao {
		goto X
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ao + 1
X:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	u = ap
W:
	if 1 < uint32(l2) {
		w = u
		x = r
		y = s
		z = t
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bB == 0 {
		bb = l2
		goto u
	}
	T = l2 + 1
	if T == 2 {
		w = u
		x = r
		y = s
		z = t
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+64+T<<2)))
	if bC == 0 {
		bb = T
		goto u
	}
	w = u
	x = r
	y = s
	z = t
	goto e
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ad {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ad + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	goto s
D:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	goto t
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = k + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	if k < 1073741822 {
		goto ab
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	goto z
N:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	if k != 1073741823 {
		goto aa
	}
	goto O
ab:
	bH = m.G5
	av = k + 3
	*(*int32)(unsafe.Add(a, uint32(bH))) = av
	W = av
	goto P
F:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto A
	}
	bR = m.G17
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, ay, bS)
	a = m.M
	if bT != 0 {
		goto ac
	}
	j = 2644
	goto b
A:
	az = Fn2745(m, X)
	a = m.M
	if az != 0 {
		c = az
		goto v
	}
	j = 2644
	goto b
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
a:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if d == 0 {
		j = f
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		j = f
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		j = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = f
	goto b
G:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC + 1
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto C
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	g = Z
	e = aa
	aF = b + 96
	aG = 1
	goto H
I:
	A = 2644
	if e == 0 {
		h = g
		f = A
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		h = g
		f = A
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		h = g
		f = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = g
	f = A
	goto a
}
func Fn2917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, b, q, bq, P, Q, ac, R, ad, S, br, bs, ae, bt, af, bu int32
	var ag, r, ah, bv, ai, bw, aj, s, ak, bx, al, by, am, t, an, bz int32
	var ao, bA, ap, u, bB, T, bC, U, aq, V, ar, bD, k, bE, as, at int32
	var bF, au, bG, bH, av, W, bI, bJ, l, v, bK, bL, bM, w, x, y int32
	var z, aw, bN, bO, bP, X, bQ, n, ax, ay, bR, bS, bT, az, c, Y int32
	var d, aA, bU, bV, bW, bX, bY, bZ, b0, b1, Z, aa, aB, aC, aD, aE int32
	var g, e, aF, aG, aH, b2, i, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, A, aS, aT, h, f, aU, aV, aW, aX, j, aY, o, B, aZ, a0 int32
	var C, a1, a2, D, a3, a4, E, a5, a6, F, a7, a8, G, a9, ba, bb int32
	var H, b3, b4, b5, I, bc, bd, J, be, bf, K, bg, bh, L, bi, bj int32
	var N, bk, bl, O, bm, bn, bo, p int32
	var ab, b6, b7, b8 int64
	_, _ = bM, b5
	bp = m.G0
	b = bp - 128
	m.G0 = b
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	q = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	b6 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b8
	if l3 == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 37620
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21592
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, v+102398, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	bo = m.G1
	Fn2729(m, bo+37594, 2774, bo+2572)
	a = m.M
	p = 0
d:
	m.G0 = b + 128
	return p
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 37620
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 21592
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, H+102398, b+32)
	a = m.M
	goto f
e:
	aw = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[51])))
	X = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[52])))
	bQ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bP, X, bQ)
	a = m.M
	if n == 0 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		c = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ax + 1
	c = n
v:
	Y = 2814
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		h = c
		f = Y
		goto a
	}
	aA = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[69])))
	bV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[70])))
	bW = m.Env.PyDict_SetItem(m, d, bU, bV)
	a = m.M
	if bW < 0 {
		h = c
		f = Y
		goto a
	}
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[71])))
	bZ = m.Env.PyDict_SetItem(m, d, bY, bO)
	a = m.M
	if bZ < 0 {
		h = c
		f = Y
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G28
	if b0 == b1 {
		goto G
	}
	g = c
	e = 0
	aF = b + 96 | 4
	aG = -2147483648
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aH = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	i = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[76])))
	if i == 0 {
		goto I
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aI + 1
J:
	aJ = m.Env.PyObject_Vectorcall(m, g, aF, aG, i)
	a = m.M
	if e == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if aJ != 0 {
		o = aJ
		goto K
	}
	j = 2812
b:
	aY = m.G1
	Fn2729(m, aY+37594, j, aY+2572)
	a = m.M
	o = 0
K:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G == 0 {
		p = o
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		p = o
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	p = o
	goto d
r:
	if l2 != 2 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	bD = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	if k < 1073741824 {
		goto N
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
O:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	bF = *(*int32)(unsafe.Add(a, uint32(at)))
	W = bF
P:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	if 1073741823 < W {
		goto z
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = W + 1
z:
	l = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	w = l
	x = l
	y = l
	z = l
	goto e
s:
	S = 0
	br = m.G1
	bs = Fn2834(m, l3, l1+l2<<2, b+96, S, b+64, l2, P, br+37620, S)
	a = m.M
	if bs < S {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae != 0 {
		r = ae
		goto Q
	}
	bt = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < af {
		goto R
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = af + 1
R:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	r = ag
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah != 0 {
		s = ah
		goto S
	}
	bv = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ai {
		goto T
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ai + 1
T:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	s = aj
S:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak != 0 {
		t = ak
		goto U
	}
	bx = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < al {
		goto V
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = al + 1
V:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	t = am
U:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an != 0 {
		u = an
		goto W
	}
	bz = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ao {
		goto X
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ao + 1
X:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	u = ap
W:
	if 1 < uint32(l2) {
		w = u
		x = r
		y = s
		z = t
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bB == 0 {
		bb = l2
		goto u
	}
	T = l2 + 1
	if T == 2 {
		w = u
		x = r
		y = s
		z = t
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+64+T<<2)))
	if bC == 0 {
		bb = T
		goto u
	}
	w = u
	x = r
	y = s
	z = t
	goto e
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ad {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ad + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	goto s
D:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	goto t
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = k + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	if k < 1073741822 {
		goto ab
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	goto z
N:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	if k != 1073741823 {
		goto aa
	}
	goto O
ab:
	bH = m.G5
	av = k + 3
	*(*int32)(unsafe.Add(a, uint32(bH))) = av
	W = av
	goto P
F:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto A
	}
	bR = m.G17
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, ay, bS)
	a = m.M
	if bT != 0 {
		goto ac
	}
	j = 2812
	goto b
A:
	az = Fn2745(m, X)
	a = m.M
	if az != 0 {
		c = az
		goto v
	}
	j = 2812
	goto b
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
a:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if d == 0 {
		j = f
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		j = f
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		j = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = f
	goto b
G:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC + 1
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto C
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	g = Z
	e = aa
	aF = b + 96
	aG = 1
	goto H
I:
	A = 2812
	if e == 0 {
		h = g
		f = A
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		h = g
		f = A
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		h = g
		f = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = g
	f = A
	goto a
}
func Fn3066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bk, b, bl, E, F, N, bm, bn, i, v, bo, bp, bq, w, O int32
	var c, br, P, bs, Q, bt, x, bu, bv, bw, R, S, bx, j, T, U int32
	var V, by, W, bz, X, bA, bB, d, y, Y, Z, bC, G, bD, r, aa int32
	var ab, bE, bF, bG, ac, h, bH, ad, bI, ae, bJ, bK, g, af, ag, bL int32
	var ah, bM, ai, bN, bO, l, bP, bQ, H, I, aj, ak, al, am, s, n int32
	var an, ao, t, ap, aq, ar, as, at, au, av, bR, bS, z, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, bT, aH, bU, bV, aI, bW, aJ, bX int32
	var aK, bY, bZ, k, b0, b1, aL, aM, aN, b2, aO, b3, aP, b4, b5, f int32
	var aQ, aR, aS, b6, b7, A, aT, J, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, o, p, a3, K, a4, a5, a6, a7, a8, a9, ba, bb, B, C, bc int32
	var bd, be, bf, e, bg, q, D, bh, bi, bj, u int32
	var b8 int64
	_, _ = bq, bw
	L = 0
	bk = m.G0
	b = bk - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	bl = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	if l3 == L {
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
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 47552
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 102944
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, x+102398, b)
	a = m.M
b:
	bj = m.G1
	Fn3000(m, bj+47371, 166, bj+1307)
	a = m.M
	u = 0
c:
	m.G0 = b + 64
	return u
l:
	if j != 0 {
		goto E
	}
	e = 176
a:
	bg = m.G1
	Fn3000(m, bg+47371, e, bg+1307)
	a = m.M
	q = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		u = q
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		u = q
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		u = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = q
	goto c
F:
	bx = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	j = bx
	goto l
G:
	if i == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
d:
	br = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[78])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if Q == 0 {
		goto F
	}
	bt = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	j = bt
	goto l
j:
	if l2 != 1 {
		goto D
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	c = w
	goto d
k:
	bm = m.G1
	bn = Fn3046(m, l3, l1+l2<<2, b+56, b+52, l2, E, bm+47552)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bn < 0 {
		goto G
	}
	if l2 != 0 {
		c = i
		goto d
	}
	if i != 0 {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 47552
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 102944
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, v+102398, b+32)
	a = m.M
	goto b
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	goto k
E:
	T = m.Env.PyObject_Size(m, j)
	a = m.M
	if T != -1 {
		goto J
	}
	B = j
	C = 176
K:
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		e = C
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		e = C
		goto a
	}
	be = B
	bf = C
L:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	e = bf
	goto a
J:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if T < 1 {
		goto o
	}
	by = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[79])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if X == 0 {
		goto M
	}
	bA = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	d = bA
N:
	y = 177
	if d == 0 {
		e = y
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
O:
	Z = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[81])))
	G = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[82])))
	bD = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bC, G, bD)
	a = m.M
	if r == 0 {
		goto P
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		h = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aa + 1
	h = r
p:
	bH = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[83])))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if ae == 0 {
		goto Q
	}
	bJ = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, h, ad)
	a = m.M
	g = bJ
R:
	if g == 0 {
		a2 = h
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bL = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[78])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ai == 0 {
		goto S
	}
	bN = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	l = bN
T:
	if l != 0 {
		goto U
	}
	o = 0
	p = g
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto e
	}
	K = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		a5 = K
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto e
	}
	a5 = a4
V:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if o == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	if p == 0 {
		e = y
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		e = y
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	bb = 177
	if ba != 0 {
		e = bb
		goto a
	}
	be = p
	bf = bb
	goto L
q:
	o = a2
	p = 0
	goto s
t:
	a2 = 0
	goto q
o:
	bW = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[79])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aK == 0 {
		goto W
	}
	bY = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	k = bY
X:
	if k != 0 {
		goto Y
	}
	e = 181
	goto a
M:
	bB = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	d = bB
	goto N
P:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto Z
	}
	bE = m.G17
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ab, bF)
	a = m.M
	if bG == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ac = Fn3002(m, G)
	a = m.M
	if ac == 0 {
		goto t
	}
	h = ac
	goto p
Q:
	bK = m.Env.PyObject_GetAttr(m, h, ad)
	a = m.M
	g = bK
	goto R
S:
	bO = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	l = bO
	goto T
U:
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = m.G28
	if bP == bQ {
		goto aa
	}
	s = g
	n = 0
	an = b + 60
	ao = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	t = Fn3005(m, s, an, ao)
	a = m.M
	if n == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if t != 0 {
		goto ac
	}
	av = 0
	o = av
	p = av
	goto s
aa:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
ae:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	s = H
	n = I
	an = b + 56
	ao = 2
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	z = m.Env.PyObject_VectorcallMethod(m, bS, b+56, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if z == 0 {
		e = y
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto A
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[85])))
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[78])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aH == 0 {
		goto af
	}
	bU = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, aF)
	a = m.M
	aI = bU
ag:
	if 0 <= aI {
		goto o
	}
	e = 178
	goto a
af:
	bV = m.Env.PyObject_SetAttr(m, c, aG, aF)
	a = m.M
	aI = bV
	goto ag
W:
	bZ = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	k = bZ
	goto X
Y:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[80])))
	aL = m.Env.PyObject_HasAttrWithError(m, k, b1)
	a = m.M
	if aL == -1 {
		B = k
		C = 181
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if aL == 0 {
		goto h
	}
	b2 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[79])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aP == 0 {
		goto ah
	}
	b4 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	f = b4
ai:
	aQ = 182
	if f == 0 {
		e = aQ
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aR + 1
aj:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	A = m.Env.PyObject_VectorcallMethod(m, b7, b+56, int32(-2147483647), aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto i
	}
	J = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		aV = J
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU
ak:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if A == 0 {
		e = aQ
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		q = aZ
		goto m
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	q = a1
	goto m
ah:
	b5 = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	f = b5
	goto ai
}
func Fn3411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, e, ba, Z, E, F, aa, G, ab, H, ac, I, ad, J, ae int32
	var K, af, L, ag, N, ah, bb, bc, bd, be, ai, bf, bg, bh, bi, aj int32
	var bj, bk, bl, bm, ak, bn, bo, al, h, am, d, bp, O, bq, P, br int32
	var Q, bs, R, an, S, ao, T, ap, U, aq, V, ar, W, as, X, at int32
	var Y, au, bt, bu, av, bv, bw, bx, by, aw, bz, bA, bB, bC, ax, bD int32
	var bE, ay, i, az, f, bF, aA, aB, bG, bH, bI, c, bJ, bK, bL, bM int32
	var bN, bO, bP, j, k, aC, aD, l, aE, aF, n, aG, aH, o, aI, aJ int32
	var p, aK, aL, q, aM, aN, r, aO, aP, s, aQ, aR, t, u, bQ, bR int32
	var bS, v, aS, aT, w, aU, aV, x, aW, aX, y, aY, aZ, z, a0, a1 int32
	var A, a2, a3, B, a4, a5, C, a6, a7, a8, g int32
	var D, bT, bU, bV, bW int64
	_, _, _ = bF, bI, bS
	a9 = m.G0
	b = a9 - 144
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	e = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	bT = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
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
		goto B
	case 8:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 21592
	bF = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto I
	}
	aA = f + 4913
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 4 {
		goto K
	}
	aB = 8
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, f+102398, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if A == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if B == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if C == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	a8 = m.G1
	Fn3161(m, a8+74542, 1850, a8+811)
	a = m.M
	g = 0
c:
	m.G0 = b + 144
	return g
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21592
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, u+102398, b+32)
	a = m.M
	goto e
a:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	j = Fn3412(m, bJ, bK, bL, bM, bN, bO, bP, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if k == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if l == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	n = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if n == 0 {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto o
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	o = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if o == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if p == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if q == 0 {
		goto r
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	r = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if r == 0 {
		goto s
	}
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if s == 0 {
		g = j
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		g = j
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		g = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = j
	goto c
t:
	switch l2 + -4 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto M
	default:
		goto H
	}
u:
	bb = m.G1
	bc = Fn3268(m, l3, l1+l2<<2, b+64, b+112, l2, E, bb+78734)
	a = m.M
	if bc < 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bd != 0 {
		goto N
	}
	be = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ai {
		goto O
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ai + 1
O:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bg
N:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bh != 0 {
		goto P
	}
	bi = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < aj {
		goto Q
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = aj + 1
Q:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bk
P:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bl != 0 {
		goto R
	}
	bm = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ak {
		goto S
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = ak + 1
S:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bo
R:
	al = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if al != 0 {
		d = al
		goto T
	}
	h = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = am + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	d = h
T:
	if 3 < uint32(l2) {
		c = d
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bp != 0 {
		goto V
	}
	t = l2
	goto d
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto u
w:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	goto v
x:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	goto w
y:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	goto x
z:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	goto y
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	goto z
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	goto A
G:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F
	goto B
V:
	O = l2 + 1
	if O == 4 {
		c = d
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b+112+O<<2)))
	if bq == 0 {
		t = O
		goto d
	}
	P = l2 + 2
	if P == 4 {
		c = d
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+112+P<<2)))
	if br == 0 {
		t = P
		goto d
	}
	Q = l2 + 3
	if Q == 4 {
		c = d
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b+112+Q<<2)))
	if bs == 0 {
		t = Q
		goto d
	}
	c = d
	goto a
C:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	bt = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bt != 0 {
		goto ai
	}
	bu = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < av {
		goto aj
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = av + 1
aj:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
ai:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bx != 0 {
		goto ak
	}
	by = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < aw {
		goto al
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = aw + 1
al:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bA
ak:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bB != 0 {
		goto am
	}
	bC = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ax {
		goto an
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ax + 1
an:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bE
am:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ay != 0 {
		c = ay
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = az + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	c = i
	goto a
D:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	goto C
E:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	goto D
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	goto E
M:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	goto F
I:
	aA = f + 5666
	goto J
K:
	aB = 4
	goto L
}
func Fn4820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, b, U, be, u, V, J, W, K, X, bf, bg, L, Y, N, Z int32
	var v, bh, bi, bj, bk, bl, aa, O, P, ab, bm, ac, ad, Q, j, k int32
	var bn, bo, bp, bq, ae, af, br, bs, bt, R, bu, n, ag, ah, bv, bw int32
	var bx, ai, d, by, aj, bz, ak, bA, bB, e, w, al, bC, bD, S, T int32
	var am, an, ao, ap, o, l, aq, ar, g, as, at, au, av, aw, x, ax int32
	var bE, ay, az, p, bF, bG, aA, aB, aC, aD, aE, aF, aG, f, aH, q int32
	var y, z, A, B, bH, c, bI, aI, C, aJ, aK, aL, aM, aN, aO, bJ int32
	var bK, aP, bL, bM, bN, r, aQ, aR, aS, aT, bO, bP, aU, D, aV, aW int32
	var aX, aY, aZ, h, a0, a1, i, E, a2, a3, F, a4, a5, s, G, bQ int32
	var bR, bS, H, a6, a7, I, a8, a9, ba, t int32
	var bT, bb, bc int64
	_, _, _, _ = bj, bF, bP, bS
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	U = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	bT = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto m
	}
	V = l1 + l2<<2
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 43302
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21592
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, v+102398, b)
	a = m.M
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	if a9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	ba = m.G1
	Fn4721(m, ba+43295, 69, ba+2237)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 43302
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 21592
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, G+102398, b+32)
	a = m.M
	goto b
G:
	s = j + 2
	goto a
H:
	s = j + 3
	goto a
e:
	af = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[93])))
	R = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[94])))
	bu = *(*int32)(unsafe.Add(a, uint32(R)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bt, R, bu)
	a = m.M
	if n == 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		d = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	d = n
o:
	by = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[95])))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if ak == 0 {
		goto J
	}
	bA = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, d, aj)
	a = m.M
	e = bA
K:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto L
	}
	if 1073741823 < w {
		goto p
	}
	al = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = m.G28
	if bC == bD {
		goto M
	}
	o = e
	l = 0
	aq = b + 68
	ar = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	g = Fn4720(m, o, aq, ar)
	a = m.M
	if l == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if g == 0 {
		goto i
	}
	aw = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[96])))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[97])))
	if ax < 1 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bE != 16 {
		goto r
	}
	ay = m.G1
	az = ax + -1
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[97]))) = az
	p = *(*int32)(unsafe.Add(a, uint32(ay+904724+az<<2)+552))
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(p))) = bb
	bF = m.Env.PyObject_Init(m, p, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	f = p
O:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aH + 1
P:
	q = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[98])))
	z = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	A = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[100])))
	B = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101])))
	bH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102])))
	c = m.Env.X_PyObject_GC_New(m, bH)
	a = m.M
	if c == 0 {
		r = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	bI = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bI + 2499
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aI + 1
Q:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(C)
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	if z == C {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	if A == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A
	if y == 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	if B == 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aM + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(bK)
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	if bJ == aP {
		goto R
	}
	bL = m.G1
	bM = m.G35
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+45484)
	a = m.M
S:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aZ = m.G1
	Fn4721(m, aZ+43295, 72, aZ+2237)
	a = m.M
	h = 0
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		i = h
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		i = h
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = h
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		t = i
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		t = i
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		t = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = i
	goto d
y:
	aa = (2 - l2) & 3
	if aa == 0 {
		Q = l2
		goto T
	}
	O = l2
	P = b + 56 + l2<<2
	ab = aa
U:
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if bm == 0 {
		s = O
		goto a
	}
	ac = O + 1
	ad = ab + -1
	if ad != 0 {
		O = ac
		P = P + 4
		ab = ad
		goto U
	}
	Q = ac
T:
	if uint32(l2+1) < 3 {
		goto e
	}
	j = Q
	k = b + 56 + Q<<2
V:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if bn == 0 {
		s = j
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bo != 0 {
		goto W
	}
	s = j + 1
	goto a
D:
	bk = m.G1
	bl = Fn4805(m, l3, V, b+64, b+56, l2, u, bk+43302)
	a = m.M
	if bl < 0 {
		goto b
	}
	goto y
m:
	if l2 != 2 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Y + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Z {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Z + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto e
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bf = m.G1
	bg = Fn4805(m, l3, V, b+64, b+56, l2, u, bf+43302)
	a = m.M
	if bg < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto y
E:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto n
W:
	bp = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bp == 0 {
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bq == 0 {
		goto H
	}
	ae = j + 4
	if ae != 2 {
		j = ae
		k = k + 16
		goto V
	}
	goto e
R:
	bO = m.G5
	bP = Fn4737(m, c, bO, b+64)
	a = m.M
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aU)
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == aU {
		goto S
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		h = D
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		h = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = D
	goto f
j:
	aQ = m.G1
	Fn4721(m, aQ+25183, 72, aQ+2237)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	aT = m.G1
	Fn4721(m, aT+43295, 72, aT+2237)
	a = m.M
	h = 0
	goto f
A:
	i = 0
	goto k
i:
	aG = m.G1
	Fn4721(m, aG+43295, 71, aG+2237)
	a = m.M
	goto A
I:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto ab
	}
	bv = m.G17
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, ah, bw)
	a = m.M
	if bx == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	ai = Fn4724(m, R)
	a = m.M
	if ai == 0 {
		goto i
	}
	d = ai
	goto o
J:
	bB = m.Env.PyObject_GetAttr(m, d, aj)
	a = m.M
	e = bB
	goto K
L:
	if 1073741823 < w {
		goto B
	}
	aE = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aF = m.G1
	Fn4721(m, aF+43295, 71, aF+2237)
	a = m.M
	goto A
M:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
ac:
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ad:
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
	o = S
	l = T
	aq = b + 64
	ar = 3
	goto N
r:
	bG = *(*int32)(unsafe.Add(a, uint32(x)+152))
	aA = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if aA != 0 {
		f = aA
		goto O
	}
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		r = aB
		goto j
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	r = aD
	goto j
}
func Fn5092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, P, b, g, l, Q, n, o, h, p, q, r, i, s, t, R int32
	var j, e, c, u, S, v, w, x, y, z, A, B, C, D, E, F int32
	var G, k, H, I, d, J, K, L, N, f int32
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[103])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, Q)
	a = m.M
	if n != 0 {
		goto h
	}
	o = 6
i:
	if n == -1 {
		goto j
	}
	h = o
k:
	if h == 0 {
		goto l
	}
	switch h + -5 {
	default:
	case 1:
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q <= 1073741823 {
		goto n
	}
	return 0
b:
	return f
e:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	f = N
	goto b
c:
	j = 0
	e = m.Env.PyFrozenDict_New(m, j)
	a = m.M
	if e == j {
		f = j
		goto b
	}
	c = m.Env.PyList_New(m, l2)
	a = m.M
	if c != 0 {
		goto o
	}
	d = 0
d:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		f = d
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		f = d
		goto b
	}
	L = e
	N = d
	goto e
f:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto c
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto c
p:
	return b
l:
	p = l + -1
	if p != 0 {
		g = g + 4
		l = p
		goto g
	}
	goto p
h:
	o = 0
	goto i
j:
	h = 5
	goto k
n:
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = 0
	if r == i {
		L = b
		N = i
		goto e
	}
	f = i
	goto b
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, S, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
s:
	if l2 == 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
t:
	if l2 == 3 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
u:
	if l2 == 4 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
v:
	if l2 == 5 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
a:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, P, e, c, int32(0))
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		d = k
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		d = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto d
}
func Fn6057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, ag, br, y, ah, L, ai, N, aj, O, bs, bt, P, ak, Q int32
	var al, z, bu, bv, bw, R, bx, by, am, S, T, an, bz, ao, ap, U int32
	var l, n, bA, bB, bC, bD, aq, A, o, p, bE, V, f, bF, ar, W int32
	var as, X, at, bG, B, g, h, bH, au, bI, av, bJ, bK, c, aw, ax int32
	var ay, az, bL, bM, bN, bO, i, aA, aB, aC, C, aD, aE, aF, aG, aH int32
	var aI, Y, bP, bQ, bR, aJ, Z, aa, aK, bS, bT, ab, bU, aL, bV, aM int32
	var bW, bX, e, ac, bY, aN, bZ, aO, b0, b1, j, aP, aQ, k, aR, aS int32
	var aT, b2, aU, b3, b4, b5, b6, ad, b7, b8, s, aV, aW, aX, ae, aY int32
	var aZ, q, r, D, a0, a1, a2, t, u, v, E, a3, a4, F, a5, a6 int32
	var a7, a8, a9, ba, bb, af, bc, bd, be, bf, bg, d, G, bh, bi, H int32
	var bj, bk, w, I, b9, ca, cb, J, bl, bm, K, bn, bo, bp, x int32
	var cc int64
	_, _, _ = bw, b6, cb
	bq = m.G0
	b = bq - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ag = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br
	cc = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	if l3 == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto q
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto r
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 83425
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 21592
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, z+102398, b+16)
	a = m.M
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bp = m.G1
	Fn5790(m, bp+83356, 702, bp+1713)
	a = m.M
	x = 0
f:
	m.G0 = b + 112
	return x
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 83425
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 21592
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, I+102398, b+48)
	a = m.M
	goto d
F:
	w = l + 2
	goto b
G:
	w = l + 3
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(p)+92))
	V = bE
H:
	f = *(*int32)(unsafe.Add(a, uint32(V)))
	if f == 0 {
		goto I
	}
	bF = m.G5
	if f != bF {
		goto J
	}
I:
	ar = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if ar != 0 {
		V = ar
		goto H
	}
	W = 0
	B = W
	g = W
	h = W
K:
	bH = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[106])))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if av == 0 {
		goto L
	}
	bJ = m.T0[av].(func(*base.Module, int32, int32) int32)(m, o, au)
	a = m.M
	c = bJ
M:
	if c == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+52))
	ay = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	if ay == 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if az == 0 {
		goto t
	}
	bL = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	i = bL
u:
	if i == 0 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+92))
	C = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = B
	if C == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	if g == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if h == 0 {
		d = i
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		d = i
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI == 0 {
		bf = i
		bg = h
		goto w
	}
	d = i
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H == 0 {
		x = d
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		x = d
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		x = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = d
	goto f
x:
	am = (2 - l2) & 3
	if am == 0 {
		U = l2
		goto N
	}
	S = l2
	T = b + 88 + l2<<2
	an = am
O:
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	if bz == 0 {
		w = S
		goto b
	}
	ao = S + 1
	ap = an + -1
	if ap != 0 {
		S = ao
		T = T + 4
		an = ap
		goto O
	}
	U = ao
N:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = U
	n = b + 88 + U<<2
P:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if bA == 0 {
		w = l
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bB != 0 {
		goto Q
	}
	w = l + 1
	goto b
C:
	R = 0
	bx = m.G1
	by = Fn5908(m, l3, ah, b+72, R, b+88, l2, y, bx+83425, R)
	a = m.M
	if by < R {
		goto d
	}
	goto x
q:
	if l2 != 2 {
		goto E
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	goto g
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	O = 0
	bs = m.G1
	bt = Fn5908(m, l3, ah, b+72, O, b+88, l2, y, bs+83425, O)
	a = m.M
	if bt < O {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto x
D:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	goto r
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bC == 0 {
		goto F
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bD == 0 {
		goto G
	}
	aq = l + 4
	if aq != 2 {
		l = aq
		n = n + 16
		goto P
	}
	goto g
J:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as + 1
V:
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
W:
	bG = m.Env.PyException_GetTraceback(m, f)
	a = m.M
	B = f
	g = X
	h = bG
	goto K
L:
	bK = m.Env.PyObject_GetAttr(m, o, au)
	a = m.M
	c = bK
	goto M
w:
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	d = bf
	goto a
s:
	Fn5765(m, c)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	bP = m.G31
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn5943(m, p, bQ)
	a = m.M
	if bR != 0 {
		goto X
	}
	Fn5944(m, p, g, B, h)
	a = m.M
	aJ = 0
	a2 = 704
	t = aJ
	u = Y
	v = aJ
Y:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a9 {
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	bb = m.G1
	Fn5790(m, bb+83356, a2, bb+1713)
	a = m.M
	af = 0
	if v == af {
		d = af
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bc {
		d = af
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bd
	be = 0
	if bd != 0 {
		d = be
		goto a
	}
	bf = be
	bg = v
	goto w
t:
	if ax == 0 {
		goto Z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if bM != 0 {
		bN = Fn5798(m, c, A)
		a = m.M
		i = bN
		goto u
	}
Z:
	bO = Fn5799(m, c, A)
	a = m.M
	i = bO
	goto u
X:
	Z = m.G1
	Fn5790(m, Z+83356, 704, Z+1713)
	a = m.M
	Fn5973(m, p, b+104, b+108, b+100)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[107])))
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aK {
		ab = aa
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aK + 1
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[107])))
	ab = bT
aa:
	bU = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[108])))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aM == 0 {
		goto ab
	}
	bW = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, o, aL)
	a = m.M
	e = bW
ac:
	ac = 0
	if e != 0 {
		goto ad
	}
	q = 0
	r = ac
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn5944(m, p, g, B, h)
	a = m.M
	if D == 0 {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	a2 = 707
	t = q
	u = r
	v = ab
	goto Y
ab:
	bX = m.Env.PyObject_GetAttr(m, o, aL)
	a = m.M
	e = bX
	goto ac
ad:
	bY = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[109])))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aO == 0 {
		goto ae
	}
	b0 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	j = b0
af:
	if j == 0 {
		q = e
		r = ac
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	k = Fn6058(m, ab, j, A)
	a = m.M
	if k != 0 {
		goto ag
	}
	q = 0
	r = j
	goto c
ae:
	b1 = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	j = b1
	goto af
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b2 = m.G11
	if aT != b2 {
		aU = m.G1
		b3 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = aU + 21735
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
		b4 = m.G15
		b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
		b6 = m.Env.PyErr_Format(m, b5, aU+21363, b)
		a = m.M
		q = k
		r = ac
		goto c
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	b7 = m.G4
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	s = Fn5785(m, b8, b+76, -2147483647, ad)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aX = 0
	if s == aX {
		q = ad
		r = aX
		goto c
	}
	ae = 0
	Fn5824(m, s, ae, ae)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	q = ae
	r = 0
	goto c
}
func Fn8378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, bo, b, bp, ai, aj, aq, ak, bq, br, z, O, bs, bt, bu, P int32
	var ar, g, bv, as, bw, at, bx, Q, by, bz, bA, au, av, bB, w, aw int32
	var bC, ax, bD, ay, bE, bF, c, az, A, aA, aB, bG, aC, bH, aD, bI int32
	var bJ, d, aE, bK, bL, bM, bN, aF, aG, aH, B, aI, aJ, x, I, al int32
	var e, bO, bP, bQ, aK, aL, aM, bR, am, R, aN, f, aO, bS, bT, aP int32
	var bU, aQ, bV, bW, i, C, bX, aR, bY, aS, bZ, b0, k, an, b1, aT int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, S, ao, h, cd, H int32
	var T, ce, cf, cg, aU, j, ch, U, ci, cj, ck, aV, q, cl, V, cm int32
	var cn, co, aW, y, W, cp, cq, cr, cs, aX, ct, cu, cv, cw, X, Y int32
	var Z, aa, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var ab, J, K, L, r, s, l, t, n, u, v, o, p, bc, ac, ad int32
	var ae, af, ag, bd, be, D, E, F, G, bf, bg, bh, bi, bj, bk, ah int32
	var bl, bm, bn, N int32
	var cx int64
	_, _ = bu, bA
	ap = 0
	bo = m.G0
	b = bo - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	bp = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	if l3 == ap {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto c
	}
	if ai == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 102944
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, Q+102398, b)
	a = m.M
c:
	bn = m.G1
	Fn8113(m, bn+85805, 313, bn+2298)
	a = m.M
	N = 0
d:
	m.G0 = b + 96
	return N
n:
	aw = 0
	if w != 0 {
		goto E
	}
	az = 0
F:
	A = 0
	r = az
	s = A
	l = A
	t = A
	n = A
	u = 314
	v = A
	o = A
	p = A
a:
	Fn8074(m, r)
	a = m.M
	Fn8074(m, t)
	a = m.M
	Fn8074(m, s)
	a = m.M
	Fn8074(m, v)
	a = m.M
	bc = m.G1
	Fn8113(m, bc+85805, u, bc+2298)
	a = m.M
	if l == 0 {
		D = n
		E = aw
		F = o
		G = p
		goto f
	}
	ac = l
	ad = n
	ae = aw
	af = o
	ag = p
G:
	bd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bd {
		D = ad
		E = ae
		F = af
		G = ag
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = be
	if be != 0 {
		D = ad
		E = ae
		F = af
		G = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	D = ad
	E = ae
	F = af
	G = ag
f:
	if G == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	if D == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	if F == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ah == 0 {
		N = E
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bl {
		N = E
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bm
	if bm != 0 {
		N = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	N = E
	goto d
H:
	bB = m.Env.PyObject_GetAttr(m, g, as)
	a = m.M
	w = bB
	goto n
I:
	if z == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
j:
	bv = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[111])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if at == 0 {
		goto H
	}
	bx = m.T0[at].(func(*base.Module, int32, int32) int32)(m, g, as)
	a = m.M
	w = bx
	goto n
l:
	if l2 != 1 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	g = P
	goto j
m:
	ak = 0
	bq = m.G1
	br = Fn8310(m, l3, l1+l2<<2, b+64, ak, b+60, l2, ai, bq+86199, ak)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if br < ak {
		goto I
	}
	if l2 != 0 {
		g = z
		goto j
	}
	if z != 0 {
		g = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 102944
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, O+102398, b+32)
	a = m.M
	goto c
C:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aq {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aq + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto m
L:
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	bG = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[113])))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aD == 0 {
		goto M
	}
	bI = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, g, aC)
	a = m.M
	d = bI
N:
	if d != 0 {
		goto O
	}
	aE = 0
	J = aE
	K = aE
e:
	L = 0
	r = J
	s = L
	l = c
	t = K
	n = L
	u = 315
	v = L
	o = L
	p = L
	goto a
E:
	bC = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[112])))
	bD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ay == 0 {
		goto P
	}
	bE = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, w, ax)
	a = m.M
	c = bE
Q:
	if c != 0 {
		goto L
	}
	az = w
	goto F
P:
	bF = m.Env.PyObject_GetAttr(m, w, ax)
	a = m.M
	c = bF
	goto Q
M:
	bJ = m.Env.PyObject_GetAttr(m, g, aC)
	a = m.M
	d = bJ
	goto N
O:
	bK = m.G23
	if d == bK {
		goto p
	}
	bL = m.G24
	if d == bL {
		goto p
	}
	bM = m.G5
	if d != bM {
		goto R
	}
p:
	bN = m.G23
	aH = base.B2i32(d == bN)
S:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH != 0 {
		goto T
	}
	if 1073741823 < B {
		goto q
	}
	aI = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aJ = 0
	x = m.Env.PyList_New(m, aJ)
	a = m.M
	if x != 0 {
		goto U
	}
	J = aJ
	K = 0
	goto e
R:
	aF = 0
	aG = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aF <= aG {
		aH = aG
		goto S
	}
	J = d
	K = aF
	goto e
b:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bP = m.G12
	if bO != bP {
		goto r
	}
	bQ = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, e)
	a = m.M
	if bQ == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK <= 1073741823 {
		goto V
	}
	f = e
k:
	aO = 0
	bS = m.Env.PyList_Sort(m, f)
	a = m.M
	if aO <= bS {
		goto W
	}
	J = f
	K = aO
	goto e
s:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = al
	goto b
U:
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		e = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
	if I == 1073741823 {
		e = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I
	if I != 0 {
		e = x
		goto b
	}
	al = x
	goto s
T:
	if 1073741823 < B {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
	if B == 1073741823 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		al = d
		goto s
	}
	e = d
	goto b
t:
	if 1073741823 < am {
		f = R
		goto k
	}
	aN = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		f = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = R
	goto k
r:
	aM = m.Env.PySequence_List(m, e)
	a = m.M
	if aM != 0 {
		goto X
	}
	J = 0
	K = e
	goto e
V:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	am = aL
	R = e
	goto t
X:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	am = bR
	R = aM
	goto t
W:
	bT = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[114])))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aQ == 0 {
		goto Y
	}
	bV = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, g, aP)
	a = m.M
	i = bV
Z:
	C = 0
	if i != 0 {
		goto aa
	}
	bb = 0
ab:
	ab = 0
	r = bb
	s = ab
	l = c
	t = ab
	n = ab
	u = 316
	v = C
	o = ab
	p = f
	goto a
Y:
	bW = m.Env.PyObject_GetAttr(m, g, aP)
	a = m.M
	i = bW
	goto Z
aa:
	bX = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[115])))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aS == 0 {
		goto ac
	}
	bZ = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, g, aR)
	a = m.M
	k = bZ
ad:
	if k != 0 {
		goto ae
	}
	bb = i
	goto ab
ac:
	b0 = m.Env.PyObject_GetAttr(m, g, aR)
	a = m.M
	k = b0
	goto ad
ae:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G11
	if an != b1 {
		goto af
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		h = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
	h = c
u:
	cd = m.G1
	H = 317
	T = m.Env.PyObject_Repr(m, i)
	a = m.M
	if T == 0 {
		goto v
	}
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[116])))
	cf = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cg = m.G11
	if cf == cg {
		j = T
		goto ag
	}
	aU = Fn8379(m, T, ce)
	a = m.M
	if aU == 0 {
		goto v
	}
	j = aU
ag:
	ch = m.G1
	U = m.Env.PyObject_Repr(m, k)
	a = m.M
	if U != 0 {
		goto ah
	}
	r = j
	s = 0
	l = c
	t = h
	n = i
	u = H
	v = C
	o = k
	p = f
	goto a
af:
	b2 = m.G25
	if an != b2 {
		goto ai
	}
	b3 = m.G25
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+44))
	b5 = m.T0[b4].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	S = b5
w:
	if S != 0 {
		h = S
		goto u
	}
	ao = 0
	r = ao
	s = ao
	l = c
	t = ao
	n = i
	u = 317
	v = C
	o = k
	p = f
	goto a
ai:
	b6 = m.G22
	if an == b6 {
		b7 = m.G22
		b8 = *(*int32)(unsafe.Add(a, uint32(b7)+44))
		b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		S = b9
		goto w
	}
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[116])))
	cc = m.Env.PyObject_Format(m, c, cb)
	a = m.M
	S = cc
	goto w
v:
	ba = 0
	r = ba
	s = ba
	l = c
	t = h
	n = i
	u = H
	v = C
	o = k
	p = f
	goto a
ah:
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[116])))
	cj = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ck = m.G11
	if cj == ck {
		q = U
		goto x
	}
	aV = Fn8379(m, U, ci)
	a = m.M
	if aV != 0 {
		q = aV
		goto x
	}
	r = j
	s = 0
	l = c
	t = h
	n = i
	u = H
	v = C
	o = k
	p = f
	goto a
x:
	cl = m.G1
	V = m.Env.PyObject_Repr(m, f)
	a = m.M
	if V == 0 {
		r = j
		s = q
		l = c
		t = h
		n = i
		u = H
		v = C
		o = k
		p = f
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[116])))
	cn = *(*int32)(unsafe.Add(a, uint32(V)+4))
	co = m.G11
	if cn == co {
		y = V
		goto aj
	}
	aW = Fn8379(m, V, cm)
	a = m.M
	if aW == 0 {
		r = j
		s = q
		l = c
		t = h
		n = i
		u = H
		v = C
		o = k
		p = f
		goto a
	}
	y = aW
aj:
	W = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	aX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ct = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	X = 25
	Y = 31
	Z = 2
	aa = 7
	aY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	a1 = Fn8311(m, b+64, 8, ct+cu+cv+cw+24, aX<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(aX)>>(uint(Z)%32))&aa|(aY<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(aY)>>(uint(Z)%32))&aa)|(aZ<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(aZ)>>(uint(Z)%32))&aa)|(a0<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(a0)>>(uint(Z)%32))&aa))
	a = m.M
	if a1 == 0 {
		r = j
		s = q
		l = c
		t = h
		n = i
		u = H
		v = y
		o = k
		p = f
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	ac = c
	ad = i
	ae = a1
	af = k
	ag = f
	goto G
}
func Fn9687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, bn, b, e, ae, bo, x, af, L, ag, N, ah, bp, bq, O, ai int32
	var P, aj, y, br, bs, bt, bu, bv, ak, Q, R, al, bw, am, an, S int32
	var j, k, bx, by, bz, bA, ao, ap, bB, l, bC, T, bD, o, aq, ar int32
	var bE, bF, bG, as, g, d, at, au, bH, bI, bJ, av, aw, bK, bL, bM int32
	var U, bN, bO, bP, bQ, bR, bS, ax, V, bT, ay, bU, az, bV, bW, aA int32
	var bX, bY, bZ, b0, aB, c, aC, aD, aE, aF, aG, aH, W, b1, b2, f int32
	var aI, aJ, aK, aL, X, b3, b4, n, aM, Y, aN, aO, aP, b5, b6, p int32
	var aQ, aR, b7, b8, aS, aT, aU, aV, aW, aX, aY, aZ, a0, z, A, Z int32
	var aa, B, ab, ac, a1, a2, q, r, s, t, a3, a4, h, C, u, a5 int32
	var a6, a7, ad, D, E, a8, a9, i, F, ba, bb, G, bc, bd, be, bf int32
	var v, H, b9, ca, cb, I, bg, bh, J, bi, bj, bk, bl, bm, w int32
	var cc int64
	_, _ = bt, cb
	K = 0
	bn = m.G0
	b = bn - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == K {
		w = K
		goto b
	}
	ae = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	cc = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	if l3 == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto o
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto p
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 40566
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 21592
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+102398, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bm = m.G1
	Fn9551(m, bm+40557, 398, bm+1909)
	a = m.M
	w = K
b:
	m.G0 = b + 80
	return w
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 40566
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 21592
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, H+102398, b+32)
	a = m.M
	goto c
I:
	v = j + 2
	goto a
J:
	v = j + 3
	goto a
e:
	ap = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[123])))
	T = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[124])))
	bD = *(*int32)(unsafe.Add(a, uint32(T)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bC, T, bD)
	a = m.M
	if o == 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		g = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aq + 1
	g = o
r:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto L
	}
	at = 0
	z = at
	A = at
i:
	Z = z
	aa = A
	B = g
	ab = 410
	ac = 0
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	if Z == 0 {
		h = aa
		C = ab
		u = ac
		goto j
	}
	q = Z
	r = aa
	s = ab
	t = ac
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		h = r
		C = s
		u = t
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		h = r
		C = s
		u = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = r
	C = s
	u = t
j:
	if h == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	a7 = m.G1
	Fn9551(m, a7+40557, C, a7+1909)
	a = m.M
	ad = 0
	if u == ad {
		i = ad
		goto f
	}
	D = ad
	E = u
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		i = D
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		i = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	i = D
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= be {
		w = i
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		w = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	w = i
	goto b
u:
	ak = (2 - l2) & 3
	if ak == 0 {
		S = l2
		goto O
	}
	Q = l2
	R = b + 72 + l2<<2
	al = ak
P:
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	if bw == 0 {
		v = Q
		goto a
	}
	am = Q + 1
	an = al + -1
	if an != 0 {
		Q = am
		R = R + 4
		al = an
		goto P
	}
	S = am
O:
	if uint32(l2+1) < 3 {
		goto e
	}
	j = S
	k = b + 72 + S<<2
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if bx == 0 {
		v = j
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if by != 0 {
		goto R
	}
	v = j + 1
	goto a
F:
	bu = m.G1
	bv = Fn9625(m, l3, af, b+56, e, b+72, l2, x, bu+40566, 1)
	a = m.M
	if bv < 0 {
		goto c
	}
	goto u
o:
	if l2 != 2 {
		goto H
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto e
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	bp = m.G1
	bq = Fn9625(m, l3, af, b+56, e, b+72, l2, x, bp+40566, 1)
	a = m.M
	if bq < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto u
G:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto p
R:
	bz = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bz == 0 {
		goto I
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bA == 0 {
		goto J
	}
	ao = j + 4
	if ao != 2 {
		j = ao
		k = k + 16
		goto Q
	}
	goto e
v:
	z = a0
	A = d
	goto i
g:
	z = d
	A = V
	goto i
w:
	aZ = m.G1
	Fn9551(m, aZ+40557, 410, aZ+1909)
	a = m.M
	i = 0
	goto f
K:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto W
	}
	bE = m.G17
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ar, bF)
	a = m.M
	if bG == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	as = Fn9545(m, T)
	a = m.M
	if as == 0 {
		goto w
	}
	g = as
	goto r
L:
	au = 0
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[125])))
	bJ = m.Env.PyDict_SetItem(m, d, bI, bB)
	a = m.M
	if bJ < au {
		a0 = au
		goto v
	}
	av = 0
	aw = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[126])))
	bL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[127])))
	bM = m.Env.PyDict_SetItem(m, d, bK, bL)
	a = m.M
	if bM < av {
		a0 = av
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(U)+84))
	bO = m.G33
	if U == bO {
		goto x
	}
	if bN&536870912 != 0 {
		goto x
	}
	bP = m.G33
	bQ = m.Env.PyType_IsSubtype(m, U, bP)
	a = m.M
	if bQ == 0 {
		goto X
	}
x:
	bR = Fn9681(m, d, e)
	a = m.M
	ax = bR
Y:
	V = 0
	if ax < V {
		goto g
	}
	bT = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[128])))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bU)+64))
	if az == 0 {
		goto Z
	}
	bV = m.G1
	bW = m.Env.Py_EnterRecursiveCall(m, bV+10679)
	a = m.M
	if bW != 0 {
		goto g
	}
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, g, ay, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aA != 0 {
		c = aA
		goto y
	}
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX != 0 {
		goto g
	}
	bY = m.G1
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	m.Env.PyErr_SetString(m, b0, bY+42561)
	a = m.M
	z = d
	A = V
	goto i
X:
	bS = Fn9682(m, d, e)
	a = m.M
	ax = bS
	goto Y
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aH + 1
ab:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	f = m.Env.PyObject_VectorcallMethod(m, b2, b+56, int32(-2147483647), W)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	aK = 411
	if f != 0 {
		goto ac
	}
	q = c
	r = W
	s = aK
	t = c
	goto t
Z:
	aB = m.Env.PyObject_Call(m, g, ay, d)
	a = m.M
	if aB == 0 {
		goto g
	}
	c = aB
	goto y
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
ad:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	n = m.Env.PyObject_VectorcallMethod(m, b4, b+56, int32(-2147483647), X)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto n
	}
	Y = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		aO = Y
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN
ae:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if n == 0 {
		q = c
		r = X
		s = aK
		t = c
		goto t
	}
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[131])))
	p = m.Env.PyUnicode_Join(m, b6, n)
	a = m.M
	if p == 0 {
		Z = c
		aa = 0
		B = n
		ab = 411
		ac = c
		goto M
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aS = m.Env.PyObject_VectorcallMethod(m, b8, b+56, int32(-2147483646), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if aS != 0 {
		aY = aS
		goto af
	}
	aX = m.G1
	Fn9551(m, aX+40557, 411, aX+1909)
	a = m.M
	aY = 0
af:
	D = aY
	E = c
	goto N
}
func Fn9965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, bK, b, am, s, bL, R, n, bM, an, S, ao, T, ap, bN, C int32
	var c, d, aq, bO, U, bP, u, ar, as, bQ, bR, bS, V, e, at, bT int32
	var W, bU, v, au, av, bV, bW, bX, X, g, bY, bZ, t, w, aw, ax int32
	var Y, Z, ay, az, D, h, E, o, aA, i, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, b0, b1, b2, b3, p, aK, aL, aM, aN, aO, F, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, G, aY, aZ, aa, a0, b4, H, q, j int32
	var b5, a1, b6, b7, b8, b9, ca, ab, a2, ac, a3, cb, a4, ad, a5, cc int32
	var cd, ae, I, ce, af, cf, x, a6, a7, cg, ch, ci, a8, f, cj, ck int32
	var y, z, a9, ba, ag, ah, bb, bc, J, k, K, r, bd, A, be, bf int32
	var bg, bh, ai, bi, bj, aj, bk, bl, ak, bm, bn, bo, L, bp, bq, br int32
	var bs, bt, bu, bv, B, bw, N, bx, by, bz, bA, bB, bC, O, bD, bE int32
	var P, bF, bG, Q, bH, bI, bJ, l int32
	al = 0
	bK = m.G0
	b = bK - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	am = b + 16
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(s)+92))
	R = bL
J:
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	if n == 0 {
		goto K
	}
	bM = m.G5
	if n != bM {
		goto L
	}
K:
	an = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if an != 0 {
		R = an
		goto J
	}
	S = 0
	C = S
	c = S
	d = S
M:
	aq = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[133])))
	U = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[134])))
	bP = *(*int32)(unsafe.Add(a, uint32(U)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bO, U, bP)
	a = m.M
	if u == 0 {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ar + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	e = u
P:
	at = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[133])))
	W = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[135])))
	bU = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bT, W, bU)
	a = m.M
	if v == 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	g = v
S:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = m.G28
	if bY == bZ {
		goto T
	}
	D = am
	h = 0
	E = -2147483648
	o = g
f:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn9722(m, o, D, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if h == aA {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	if i == aF {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+56))
	if aI == 0 {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aJ == 0 {
		goto x
	}
	b0 = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, e, i)
	a = m.M
	p = b0
y:
	if p == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aO = *(*int32)(unsafe.Add(a, uint32(s)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = C
	if F == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if c == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if d == 0 {
		l = p
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		l = p
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU == 0 {
		bv = p
		goto B
	}
	l = p
a:
	m.G0 = b + 32
	return l
L:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
U:
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
V:
	bN = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	C = n
	c = T
	d = bN
	goto M
b:
	bw = *(*int32)(unsafe.Add(a, uint32(s)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = C
	if N == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if O == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		goto n
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Q == 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	bJ = m.G1
	Fn9710(m, bJ+66555, B, bJ+2355)
	a = m.M
	l = 0
	goto a
p:
	B = 1617
	goto b
B:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = bv
	goto a
c:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == aX {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+88))
	b4 = m.G31
	H = 1615
	if a0 == aa {
		B = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b4)))
	if q == j {
		goto r
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b5)+84))
	if a1&67108864 == 0 {
		goto W
	}
	b6 = Fn9727(m, q, j)
	a = m.M
	ae = b6
C:
	if ae == 0 {
		B = H
		goto b
	}
r:
	I = m.G1
	Fn9710(m, I+66555, 1615, I+2355)
	a = m.M
	Fn9711(m, s, b+20, b+24, b+28)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[133])))
	af = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	cf = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ce, af, cf)
	a = m.M
	if x == 0 {
		goto X
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		f = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a6 + 1
	f = x
D:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ck = m.G28
	if cj == ck {
		goto Y
	}
	J = am
	k = 0
	K = -2147483648
	r = f
s:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	A = Fn9722(m, r, J, K)
	a = m.M
	if k == bd {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if A == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
F:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
G:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
H:
	bo = *(*int32)(unsafe.Add(a, uint32(s)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = C
	if L == 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto u
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	if c == 0 {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto v
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if d == 0 {
		l = A
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		l = A
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		l = A
		goto a
	}
	bv = A
	goto B
N:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto Z
	}
	bQ = m.G17
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, as, bR)
	a = m.M
	if bS == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	V = Fn9729(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	if V == 0 {
		goto c
	}
	e = V
	goto P
d:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
Q:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto I
	}
	bV = m.G17
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, av, bW)
	a = m.M
	if bX != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto d
I:
	X = Fn9729(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	if X == 0 {
		goto d
	}
	g = X
	goto S
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
T:
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	Y = 1
	Z = b + 12
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		D = Z
		h = w
		E = Y
		o = t
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		D = Z
		h = w
		E = Y
		o = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	D = Z
	h = w
	E = Y
	o = t
	goto f
x:
	if aH == 0 {
		goto ad
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if b1 != 0 {
		b2 = Fn9816(m, e, i)
		a = m.M
		p = b2
		goto y
	}
ad:
	b3 = Fn9817(m, e, i)
	a = m.M
	p = b3
	goto y
W:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+84))
	if -1 < b8 {
		goto e
	}
	if -1 < a1 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if b9&1073741824 == 0 {
		goto e
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if ca&64 == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if ab == 0 {
		goto ae
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if a2 < 1 {
		B = H
		goto b
	}
	ac = ab + 16
	a3 = a2
af:
	cb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cb == j {
		goto r
	}
	a4 = a3 + -1
	if a4 == 0 {
		B = H
		goto b
	}
	ac = ac + 4
	a3 = a4
	goto af
e:
	cd = m.Env.PyErr_GivenExceptionMatches(m, q, j)
	a = m.M
	ae = cd
	goto C
ae:
	ad = q
ag:
	if ad == 0 {
		goto ah
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+128))
	if a5 != j {
		ad = a5
		goto ag
	}
	goto r
ah:
	cc = m.G20
	ae = base.B2i32(j == cc)
	goto C
X:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto ai
	}
	cg = m.G17
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, a7, ch)
	a = m.M
	if ci == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	a8 = Fn9729(m, af)
	a = m.M
	if a8 == 0 {
		goto p
	}
	f = a8
	goto D
Y:
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a9 + 1
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ba + 1
ak:
	ag = 1
	ah = b + 12
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		J = ah
		k = z
		K = ag
		r = y
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		J = ah
		k = z
		K = ag
		r = y
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	J = ah
	k = z
	K = ag
	r = y
	goto s
}
func Fn10510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, b, h, V, J, K, W, bn, bo, u, X, Y, x, Z, v, o int32
	var bp, bq, br, y, bs, bt, bu, aa, ab, ac, ad, ae, af, z, L, bv int32
	var bw, bx, ag, ah, by, bz, i, ai, aj, bA, ak, bB, al, bC, bD, d int32
	var am, an, g, bE, ao, bF, ap, bG, bH, aq, bI, bJ, bK, bL, ar, f int32
	var as, at, au, av, p, bM, N, q, bN, aw, O, ax, P, ay, bO, r int32
	var c, e, bP, az, bQ, aA, bR, bS, j, bT, aB, bU, aC, bV, bW, aD int32
	var A, aE, aF, aG, aH, aI, aJ, aK, aL, w, bX, s, l, bY, aM, bZ int32
	var b0, b1, b2, b3, Q, aN, aO, R, b4, aP, S, aQ, b5, b6, T, b7 int32
	var B, aR, C, aS, aT, aU, D, aV, aW, aX, aY, aZ, a0, a1, E, a2 int32
	var a3, a4, a5, a6, a7, a8, b8, a9, ba, U, F, bb, t, bc, bd, be int32
	var bf, bg, bh, n, k, G, bi, bj, bk, bl, H, I int32
	_ = bu
	bm = m.G0
	b = bm - 48
	m.G0 = b
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto I
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	if l3 == V {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J <= -1 {
		goto c
	}
	if J == 0 {
		goto s
	}
	if l2 != 1 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	bn = m.G1
	bo = Fn10470(m, l3, l1+l2<<2, b+36, h, b+32, 0, J, bn+93135, 1)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if -1 < bo {
		v = u
		goto u
	}
	if u == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
c:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto v
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	ac = m.G1
	Fn10340(m, ac+93110, 286, ac+2409)
	a = m.M
I:
	H = 0
	I = b
h:
	m.G0 = I + 48
	return H
a:
	G = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if G == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		H = n
		I = k
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		H = n
		I = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	H = n
	I = k
	goto h
w:
	bh = m.G1
	Fn10340(m, bh+93110, 287, bh+2409)
	a = m.M
	n = 0
	k = b
	goto a
K:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ae = b + 40
	af = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[137])))
	L = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[138])))
	if L != bv {
		goto M
	}
	ag = 24
N:
	ah = *(*int32)(unsafe.Add(a, uint32(z+ag)))
	if ah == 0 {
		goto x
	}
	by = m.T0[ah].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, ae, -2147483646, 0)
	a = m.M
	i = by
O:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto y
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if i == 0 {
		goto w
	}
	bA = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[139])))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if al == 0 {
		goto P
	}
	bC = m.T0[al].(func(*base.Module, int32, int32) int32)(m, i, ak)
	a = m.M
	d = bC
Q:
	if d == 0 {
		t = i
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto z
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	g = m.Env.PyDict_Copy(m, h)
	a = m.M
	if g == 0 {
		goto R
	}
	bE = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[140])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bF)+64))
	if ap == 0 {
		goto S
	}
	bG = m.G1
	bH = m.Env.Py_EnterRecursiveCall(m, bG+10679)
	a = m.M
	if bH != 0 {
		t = g
		goto d
	}
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, d, ao, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aq != 0 {
		f = aq
		goto A
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		t = g
		goto d
	}
	bJ = m.G1
	bK = m.G16
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+42561)
	a = m.M
	t = g
d:
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if d == 0 {
		goto j
	}
R:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	bg = m.G1
	Fn10340(m, bg+93110, 287, bg+2409)
	a = m.M
	n = 0
	k = b
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 93135
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 102944
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, y+102398, b)
	a = m.M
	goto c
u:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto K
	}
	bp = m.G1
	bq = m.G6
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetString(m, br, bp+42410)
	a = m.M
	goto w
s:
	if l2 != 1 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	v = x
	goto u
x:
	bz = m.Env.PyObject_VectorcallDict(m, z, ae, int32(-2147483646), int32(0))
	a = m.M
	i = bz
	goto O
M:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bw&8 == 0 {
		goto x
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ag = bx
	goto N
P:
	bD = m.Env.PyObject_GetAttr(m, i, ak)
	a = m.M
	d = bD
	goto Q
A:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto C
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto D
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(p)+92))
	N = bM
U:
	q = *(*int32)(unsafe.Add(a, uint32(N)))
	if q == 0 {
		goto V
	}
	bN = m.G5
	if q != bN {
		goto W
	}
V:
	aw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aw != 0 {
		N = aw
		goto U
	}
	O = 0
	r = O
	c = O
	e = O
X:
	bP = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[141])))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aA == 0 {
		goto Y
	}
	bR = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, v, az)
	a = m.M
	j = bR
Z:
	if j == 0 {
		goto e
	}
	bT = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[141])))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bU)+76))
	if aC == 0 {
		goto aa
	}
	bV = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, f, aB, j)
	a = m.M
	aD = bV
ab:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if aD < 0 {
		goto ac
	}
	if 1073741823 < A {
		goto E
	}
	aE = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if c == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if r == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	if e == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto b
	}
ad:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9 <= 1073741823 {
		goto ae
	}
	n = f
	k = b
	goto a
S:
	ar = m.Env.PyObject_Call(m, d, ao, g)
	a = m.M
	if ar == 0 {
		t = g
		goto d
	}
	f = ar
	goto A
W:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
af:
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ay + 1
ag:
	bO = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	r = q
	c = P
	e = bO
	goto X
Y:
	bS = m.Env.PyObject_GetAttr(m, v, az)
	a = m.M
	j = bS
	goto Z
F:
	if 1073741823 < U {
		n = F
		k = b
		goto a
	}
	bb = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		n = F
		k = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = F
	k = b
	goto a
e:
	w = *(*int32)(unsafe.Add(a, uint32(p)+88))
	bX = m.G4
	if w == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(w)+4))
	l = *(*int32)(unsafe.Add(a, uint32(bX)))
	if s != l {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = 0
	C = w
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+92))
	D = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = r
	if D == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	if c == 0 {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if e == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 == 0 {
		goto ad
	}
	goto b
aa:
	bW = m.Env.PyObject_SetAttr(m, f, aB, j)
	a = m.M
	aD = bW
	goto ab
ac:
	if 1073741823 < A {
		goto e
	}
	aL = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	E = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = r
	if E == 0 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	if c == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto r
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	a8 = m.G1
	Fn10340(m, a8+93110, 289, a8+2409)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	U = b8
	F = 0
	goto F
ah:
	bY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bY)+84))
	if aM&67108864 == 0 {
		goto aj
	}
	bZ = Fn10487(m, s, l)
	a = m.M
	T = bZ
G:
	if T == 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	B = b7
H:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = aR
	if B == aR {
		goto m
	}
	C = B
	goto ai
aj:
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if -1 < b1 {
		goto g
	}
	if -1 < aM {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if b2&1073741824 == 0 {
		goto g
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if b3&64 == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if Q == 0 {
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aN < 1 {
		goto f
	}
	aO = aN
	R = Q + 16
al:
	b4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if b4 == l {
		B = w
		goto H
	}
	aP = aO + -1
	if aP == 0 {
		goto f
	}
	aO = aP
	R = R + 4
	goto al
g:
	b6 = m.Env.PyErr_GivenExceptionMatches(m, s, l)
	a = m.M
	T = b6
	goto G
ak:
	S = s
am:
	if S == 0 {
		goto an
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aQ != l {
		S = aQ
		goto am
	}
	B = w
	goto H
an:
	b5 = m.G20
	T = base.B2i32(l == b5)
	goto G
ae:
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	U = ba
	F = f
	goto F
}
func Fn10511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, b, h, V, J, K, W, bn, bo, u, X, Y, x, Z, v, o int32
	var bp, bq, br, y, bs, bt, bu, aa, ab, ac, ad, ae, af, z, L, bv int32
	var bw, bx, ag, ah, by, bz, i, ai, aj, bA, ak, bB, al, bC, bD, d int32
	var am, an, g, bE, ao, bF, ap, bG, bH, aq, bI, bJ, bK, bL, ar, f int32
	var as, at, au, av, p, bM, N, q, bN, aw, O, ax, P, ay, bO, r int32
	var c, e, bP, az, bQ, aA, bR, bS, j, bT, aB, bU, aC, bV, bW, aD int32
	var A, aE, aF, aG, aH, aI, aJ, aK, aL, w, bX, s, l, bY, aM, bZ int32
	var b0, b1, b2, b3, Q, aN, aO, R, b4, aP, S, aQ, b5, b6, T, b7 int32
	var B, aR, C, aS, aT, aU, D, aV, aW, aX, aY, aZ, a0, a1, E, a2 int32
	var a3, a4, a5, a6, a7, a8, b8, a9, ba, U, F, bb, t, bc, bd, be int32
	var bf, bg, bh, n, k, G, bi, bj, bk, bl, H, I int32
	_ = bu
	bm = m.G0
	b = bm - 48
	m.G0 = b
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto I
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	if l3 == V {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J <= -1 {
		goto c
	}
	if J == 0 {
		goto s
	}
	if l2 != 1 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	bn = m.G1
	bo = Fn10470(m, l3, l1+l2<<2, b+36, h, b+32, 0, J, bn+62185, 1)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if -1 < bo {
		v = u
		goto u
	}
	if u == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
c:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto v
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	ac = m.G1
	Fn10340(m, ac+62160, 294, ac+2409)
	a = m.M
I:
	H = 0
	I = b
h:
	m.G0 = I + 48
	return H
a:
	G = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if G == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		H = n
		I = k
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		H = n
		I = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	H = n
	I = k
	goto h
w:
	bh = m.G1
	Fn10340(m, bh+62160, 295, bh+2409)
	a = m.M
	n = 0
	k = b
	goto a
K:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ae = b + 40
	af = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[137])))
	L = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[138])))
	if L != bv {
		goto M
	}
	ag = 24
N:
	ah = *(*int32)(unsafe.Add(a, uint32(z+ag)))
	if ah == 0 {
		goto x
	}
	by = m.T0[ah].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, ae, -2147483646, 0)
	a = m.M
	i = by
O:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto y
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if i == 0 {
		goto w
	}
	bA = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[142])))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if al == 0 {
		goto P
	}
	bC = m.T0[al].(func(*base.Module, int32, int32) int32)(m, i, ak)
	a = m.M
	d = bC
Q:
	if d == 0 {
		t = i
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto z
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	g = m.Env.PyDict_Copy(m, h)
	a = m.M
	if g == 0 {
		goto R
	}
	bE = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[140])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bF)+64))
	if ap == 0 {
		goto S
	}
	bG = m.G1
	bH = m.Env.Py_EnterRecursiveCall(m, bG+10679)
	a = m.M
	if bH != 0 {
		t = g
		goto d
	}
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, d, ao, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aq != 0 {
		f = aq
		goto A
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		t = g
		goto d
	}
	bJ = m.G1
	bK = m.G16
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+42561)
	a = m.M
	t = g
d:
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if d == 0 {
		goto j
	}
R:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	bg = m.G1
	Fn10340(m, bg+62160, 295, bg+2409)
	a = m.M
	n = 0
	k = b
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 62185
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 102944
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, y+102398, b)
	a = m.M
	goto c
u:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto K
	}
	bp = m.G1
	bq = m.G6
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetString(m, br, bp+42410)
	a = m.M
	goto w
s:
	if l2 != 1 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	v = x
	goto u
x:
	bz = m.Env.PyObject_VectorcallDict(m, z, ae, int32(-2147483646), int32(0))
	a = m.M
	i = bz
	goto O
M:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bw&8 == 0 {
		goto x
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ag = bx
	goto N
P:
	bD = m.Env.PyObject_GetAttr(m, i, ak)
	a = m.M
	d = bD
	goto Q
A:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto C
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto D
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(p)+92))
	N = bM
U:
	q = *(*int32)(unsafe.Add(a, uint32(N)))
	if q == 0 {
		goto V
	}
	bN = m.G5
	if q != bN {
		goto W
	}
V:
	aw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aw != 0 {
		N = aw
		goto U
	}
	O = 0
	r = O
	c = O
	e = O
X:
	bP = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[141])))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aA == 0 {
		goto Y
	}
	bR = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, v, az)
	a = m.M
	j = bR
Z:
	if j == 0 {
		goto e
	}
	bT = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[141])))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bU)+76))
	if aC == 0 {
		goto aa
	}
	bV = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, f, aB, j)
	a = m.M
	aD = bV
ab:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if aD < 0 {
		goto ac
	}
	if 1073741823 < A {
		goto E
	}
	aE = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if c == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if r == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	if e == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto b
	}
ad:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9 <= 1073741823 {
		goto ae
	}
	n = f
	k = b
	goto a
S:
	ar = m.Env.PyObject_Call(m, d, ao, g)
	a = m.M
	if ar == 0 {
		t = g
		goto d
	}
	f = ar
	goto A
W:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
af:
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ay + 1
ag:
	bO = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	r = q
	c = P
	e = bO
	goto X
Y:
	bS = m.Env.PyObject_GetAttr(m, v, az)
	a = m.M
	j = bS
	goto Z
F:
	if 1073741823 < U {
		n = F
		k = b
		goto a
	}
	bb = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		n = F
		k = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = F
	k = b
	goto a
e:
	w = *(*int32)(unsafe.Add(a, uint32(p)+88))
	bX = m.G4
	if w == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(w)+4))
	l = *(*int32)(unsafe.Add(a, uint32(bX)))
	if s != l {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = 0
	C = w
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+92))
	D = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = r
	if D == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	if c == 0 {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if e == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 == 0 {
		goto ad
	}
	goto b
aa:
	bW = m.Env.PyObject_SetAttr(m, f, aB, j)
	a = m.M
	aD = bW
	goto ab
ac:
	if 1073741823 < A {
		goto e
	}
	aL = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	E = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = r
	if E == 0 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	if c == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto r
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	a8 = m.G1
	Fn10340(m, a8+62160, 297, a8+2409)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	U = b8
	F = 0
	goto F
ah:
	bY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bY)+84))
	if aM&67108864 == 0 {
		goto aj
	}
	bZ = Fn10487(m, s, l)
	a = m.M
	T = bZ
G:
	if T == 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	B = b7
H:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = aR
	if B == aR {
		goto m
	}
	C = B
	goto ai
aj:
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if -1 < b1 {
		goto g
	}
	if -1 < aM {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if b2&1073741824 == 0 {
		goto g
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if b3&64 == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if Q == 0 {
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aN < 1 {
		goto f
	}
	aO = aN
	R = Q + 16
al:
	b4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if b4 == l {
		B = w
		goto H
	}
	aP = aO + -1
	if aP == 0 {
		goto f
	}
	aO = aP
	R = R + 4
	goto al
g:
	b6 = m.Env.PyErr_GivenExceptionMatches(m, s, l)
	a = m.M
	T = b6
	goto G
ak:
	S = s
am:
	if S == 0 {
		goto an
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aQ != l {
		S = aQ
		goto am
	}
	B = w
	goto H
an:
	b5 = m.G20
	T = base.B2i32(l == b5)
	goto G
ae:
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	U = ba
	F = f
	goto F
}
func Fn10793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, ad, ba, A, ae, L, af, N, ag, bb, bc, O, ah, P, ai int32
	var B, bd, be, bf, bg, bh, aj, Q, R, ak, bi, al, am, S, i, j int32
	var bj, bk, bl, bm, an, ao, C, f, bn, T, bo, q, ap, aq, bp, bq int32
	var br, ar, g, as, at, au, bs, av, bt, aw, bu, bv, d, U, D, bw int32
	var ax, bx, ay, by, bz, c, r, bA, az, bB, bC, bD, V, bE, bF, bG int32
	var aA, bH, bI, bJ, aB, bK, s, W, bL, aC, X, aD, aE, aF, aG, t int32
	var aH, Y, Z, aa, bM, bN, ab, aI, bO, ac, bP, bQ, bR, aJ, bS, bT int32
	var bU, bV, bW, aK, bX, bY, aL, bZ, b0, b1, b2, b3, aM, b4, b5, b6 int32
	var b7, b8, b9, aN, ca, E, aO, cb, cc, aP, cd, u, aQ, aR, ce, cf int32
	var k, aS, e, aT, aU, aV, aW, aX, aY, v, w, x, aZ, cg, F, G int32
	var l, n, a0, a1, h, H, a2, a3, y, I, ch, ci, cj, J, a4, a5 int32
	var K, a6, a7, a8, z int32
	var ck int64
	var cl, cm, o, p float64
	_, _ = bf, cj
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	ck = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	if l3 == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto p
	}
	ae = l1 + l2<<2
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
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 72539
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21592
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, B+102398, b)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	a8 = m.G1
	Fn10645(m, a8+72529, 299, a8+2510)
	a = m.M
	z = 0
g:
	m.G0 = b + 80
	return z
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 72539
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 21592
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, I+102398, b+32)
	a = m.M
	goto e
D:
	y = i + 2
	goto d
E:
	y = i + 3
	goto d
h:
	ao = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[145])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[146])))
	bo = *(*int32)(unsafe.Add(a, uint32(T)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bn, T, bo)
	a = m.M
	if q == 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		g = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
	g = q
r:
	as = m.Env.PyObject_IsInstance(m, C, g)
	a = m.M
	if as != -1 {
		goto G
	}
	v = g
	w = 0
	x = 300
i:
	Fn10620(m, v)
	a = m.M
	Fn10620(m, w)
	a = m.M
	aZ = m.G1
	Fn10645(m, aZ+72529, x, aZ+2510)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = cg
	G = 0
s:
	if F == 0 {
		h = G
		goto l
	}
	l = F
	n = G
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		h = n
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		h = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		z = h
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		z = h
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a3
	if a3 != 0 {
		z = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = h
	goto g
t:
	aj = (2 - l2) & 3
	if aj == 0 {
		S = l2
		goto H
	}
	Q = l2
	R = b + 72 + l2<<2
	ak = aj
I:
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if bi == 0 {
		y = Q
		goto d
	}
	al = Q + 1
	am = ak + -1
	if am != 0 {
		Q = al
		R = R + 4
		ak = am
		goto I
	}
	S = al
H:
	if uint32(l2+1) < 3 {
		goto h
	}
	i = S
	j = b + 72 + S<<2
J:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if bj == 0 {
		y = i
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bk != 0 {
		goto K
	}
	y = i + 1
	goto d
A:
	bg = m.G1
	bh = Fn10745(m, l3, ae, b+56, b+72, l2, A, bg+72539)
	a = m.M
	if bh < 0 {
		goto e
	}
	goto t
p:
	if l2 != 2 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto h
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	bb = m.G1
	bc = Fn10745(m, l3, ae, b+56, b+72, l2, A, bb+72539)
	a = m.M
	if bc < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto q
K:
	bl = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bm == 0 {
		goto E
	}
	an = i + 4
	if an != 2 {
		i = an
		j = j + 16
		goto J
	}
	goto h
u:
	v = 0
	w = aX
	x = aY
	goto i
v:
	aX = 0
	aY = 300
	goto u
F:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto P
	}
	bp = m.G17
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aq, bq)
	a = m.M
	if br == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ar = Fn10651(m, T)
	a = m.M
	if ar == 0 {
		goto v
	}
	g = ar
	goto r
G:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if as == 0 {
		goto Q
	}
	bs = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[147])))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if aw == 0 {
		goto R
	}
	bu = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	d = bu
S:
	U = 0
	D = 301
	if d == U {
		aX = U
		aY = D
		goto u
	}
	bw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[147])))
	bx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ay == 0 {
		goto T
	}
	by = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, C, ax)
	a = m.M
	c = by
U:
	if c == 0 {
		v = d
		w = U
		x = D
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G22
	if r != bA {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G22
	if az != bB {
		goto W
	}
	cl = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cm = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bC = m.G23
	if base.F64_lt(cm, cl) == 0 {
		goto b
	}
	e = bC
a:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		l = f
		n = e
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		l = f
		n = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	n = e
	goto m
n:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aS + 1
	e = k
	goto a
j:
	cf = m.G24
	k = cf
	goto n
y:
	ce = m.G23
	if aR < 0 {
		k = ce
		goto n
	}
	goto j
o:
	if u == 0 {
		goto j
	}
	if s&2 != 0 {
		goto X
	}
	aQ = u
Y:
	aR = aQ
	goto y
b:
	cd = m.G24
	e = cd
	goto a
c:
	aP = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if aP != 0 {
		e = aP
		goto a
	}
	v = d
	w = c
	x = D
	goto i
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = cb - cc
	goto o
Q:
	ca = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[148])))
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		F = f
		G = E
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aO + 1
	F = f
	G = E
	goto s
R:
	bv = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	d = bv
	goto S
T:
	bz = m.Env.PyObject_GetAttr(m, C, ax)
	a = m.M
	c = bz
	goto U
V:
	bJ = m.G25
	if r != bJ {
		goto aa
	}
	if d == c {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G25
	if aB != bK {
		goto ab
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != W {
		goto ac
	}
	t = int32(uint32(s) >> 3)
ad:
	if t == 0 {
		goto j
	}
	if t == 1 {
		goto Z
	}
	aH = t<<2 + 8
	Y = t
	Z = d + aH
	aa = c + aH
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bM - bN
	if uint32(Y) < 2 {
		u = ab
		goto o
	}
	aI = -4
	if ab == 0 {
		Y = Y + -1
		Z = Z + aI
		aa = aa + aI
		goto ae
	}
	u = ab
	goto o
W:
	bD = m.G25
	if az != bD {
		goto c
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(V) {
		goto af
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = m.G23
	if base.F64_lt(o, base.F64_convert_i32_s(bE*(1-V&3))) == 0 {
		goto b
	}
	e = bF
	goto a
af:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto ag
	}
	bG = m.G23
	if base.F64_lt(o, float64(0)) == 0 {
		goto b
	}
	e = bG
	goto a
ag:
	aA = V & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto ah
	}
	if 1 < uint32(aA) {
		goto b
	}
	bH = m.G23
	if base.F64_lt(o, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = bH
	goto a
ah:
	bI = m.G23
	if aA == 0 {
		e = bI
		goto a
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto c
aa:
	bU = m.G11
	if r != bU {
		goto ai
	}
	if d == c {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G11
	if bV != bW {
		goto c
	}
	aK = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aK != -1 {
		goto z
	}
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto z
	}
	v = d
	w = c
	x = D
	goto i
ab:
	bO = m.G22
	if aB != bO {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ac) {
		goto aj
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = m.G23
	if base.F64_gt(p, base.F64_convert_i32_s(bP*(1-ac&3))) != 0 {
		e = bQ
		goto a
	}
	goto b
ac:
	bL = m.G23
	aC = 3
	X = s & aC
	aD = W & aC
	if uint32(aD) < uint32(X) {
		k = bL
		goto n
	}
	if uint32(X) < uint32(aD) {
		goto j
	}
	aE = 3
	aF = int32(uint32(s) >> (uint(aE) % 32))
	aG = (aF - int32(uint32(W)>>(uint(aE)%32))) * (1 - X)
	if aG != 0 {
		aR = aG
		goto y
	}
	t = aF
	goto ad
aj:
	if uint64(base.I64_reinterpret_f64(p)<<1) < 18437736874454810624 {
		goto ak
	}
	bR = m.G23
	if base.F64_gt(p, float64(0)) == 0 {
		goto b
	}
	e = bR
	goto a
ak:
	aJ = ac & 3
	if base.F64_ge(p, float64(0)) == 0 {
		goto al
	}
	bS = m.G23
	if 1 < uint32(aJ) {
		e = bS
		goto a
	}
	if base.F64_lt(p, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
al:
	if aJ == 0 {
		goto b
	}
	bT = m.G23
	if base.F64_gt(p, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bT
	goto a
z:
	b8 = m.G24
	b9 = m.G23
	if aK < 0 {
		goto am
	}
	aN = b8
an:
	e = aN
	goto a
ai:
	bY = m.G10
	if r != bY {
		goto ao
	}
	if d == c {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G10
	if aL != bZ {
		goto ap
	}
	b0 = Fn10794(m, d, c)
	a = m.M
	e = b0
	goto a
ao:
	b3 = m.G26
	if r != b3 {
		goto c
	}
	if d == c {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = m.G26
	if aM != b4 {
		goto aq
	}
	b5 = Fn10796(m, d, c)
	a = m.M
	e = b5
	goto a
ap:
	b1 = m.G26
	if aL != b1 {
		goto c
	}
	b2 = Fn10795(m, d, c)
	a = m.M
	e = b2
	goto a
aq:
	b6 = m.G10
	if aM != b6 {
		goto c
	}
	b7 = Fn10797(m, d, c)
	a = m.M
	e = b7
	goto a
am:
	aN = b9
	goto an
X:
	aQ = 0 - u
	goto Y
}
func Fn11140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, b, f, H, I, J, Y, K, Z, aa, by, bz, ab, bA, x, ac int32
	var y, ad, L, N, ae, bB, z, af, l, bC, ag, ah, ai, bD, bE, bF int32
	var A, aj, ak, B, al, am, an, ao, ap, p, O, q, e, aq, bG, bH int32
	var bI, bJ, c, ar, bK, bL, as, at, au, bM, P, bN, r, av, aw, bO int32
	var bP, bQ, ax, g, bR, bS, Q, R, ay, az, aA, aB, s, n, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, bT, aK, bU, S, bV, t, aL, aM, bW, bX int32
	var bY, aN, T, bZ, b0, b1, aO, b2, aP, b3, b4, aQ, aR, h, b5, aS int32
	var b6, aT, b7, b8, aU, aV, aW, b9, aX, ca, aY, cb, cc, d, aZ, u int32
	var cd, ce, U, V, a0, a1, a2, a3, v, o, a4, a5, C, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, D, bk, W, E, bl int32
	var bm, bn, bo, X, i, j, bp, bq, k, F, br, bs, G, bt, bu, bv int32
	var bw, w int32
	_, _ = bC, bF
	bx = m.G0
	b = bx - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto D
	}
	w = 0
c:
	m.G0 = b + 48
	return w
D:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	if l3 == H {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I <= -1 {
		goto b
	}
	if I == 0 {
		goto n
	}
	switch l2 + -1 {
	case 0:
		goto o
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 78734
	bC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto G
	}
	ag = l + 4913
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto I
	}
	ah = 2
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto K
	}
	ai = l + 21592
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, l+102398, b)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if B == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ap = m.G1
	Fn10991(m, ap+73285, 104, ap+2375)
	a = m.M
	w = 0
	goto c
h:
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aq = 0
	bG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[150])))
	bH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[151])))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[153])))
	c = Fn10985(m, q+843384, aq, bG, aq, bH, bI, bJ)
	a = m.M
	if c != 0 {
		goto M
	}
	ar = m.G1
	Fn10991(m, ar+73285, 105, ar+2375)
	a = m.M
	k = 0
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if F == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bs
	if bs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if G == 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= bv {
		w = k
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		w = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	w = k
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	O = p
	goto h
N:
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if A == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
n:
	switch l2 + -1 {
	case 0:
		L = H
		goto q
	case 1:
		goto O
	default:
		goto F
	}
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	aa = 0
	by = m.G1
	bz = Fn11118(m, l3, l1+l2<<2, b+40, f, b+32, aa, I, by+78734, 1)
	a = m.M
	if bz < aa {
		goto N
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ab != 0 {
		O = ab
		goto h
	}
	bA = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[149])))
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ac {
		p = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac + 1
	p = x
	goto e
E:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	goto o
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	if L != 0 {
		O = L
		goto h
	}
	bB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[149])))
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		p = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
	p = z
	goto e
O:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	L = y
	goto q
G:
	ag = l + 5666
	goto H
I:
	ah = 1
	goto J
K:
	ai = l + 102944
	goto L
M:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[154])))
	as = 0
	at = m.Env.PyObject_CallObject(m, bL, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = at
	if at == as {
		goto a
	}
	au = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[152])))
	P = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[155])))
	bN = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bM, P, bN)
	a = m.M
	if r == 0 {
		goto T
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		g = r
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = av + 1
	g = r
r:
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bS = m.G28
	if bR == bS {
		goto U
	}
	s = g
	n = 0
	aC = b + 44
	aD = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	aE = 0
	aF = Fn10989(m, s, aC, aD, aE)
	a = m.M
	if n == aE {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if aF == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = aF
	aK = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[152])))
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[156])))
	bV = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bU, S, bV)
	a = m.M
	if t == 0 {
		goto W
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		T = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aL + 1
	T = t
t:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = T
	b0 = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b0 + 6100
	b1 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[157])))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if aP == 0 {
		goto X
	}
	b3 = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, e, aO, c)
	a = m.M
	aQ = b3
Y:
	aR = 0
	if aR <= aQ {
		goto Z
	}
	D = 111
l:
	bk = m.G1
	Fn10991(m, bk+73285, D, bk+2375)
	a = m.M
	i = aR
	j = c
f:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		k = i
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = i
	goto d
u:
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto v
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	bo = m.G1
	Fn10991(m, bo+73285, bl, bo+2375)
	a = m.M
	X = 0
	if W == X {
		k = X
		goto d
	}
	i = X
	j = W
	goto f
a:
	W = 0
	E = c
	bl = 105
	goto u
T:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto aa
	}
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aw, bP)
	a = m.M
	if bQ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ax = Fn10994(m, P)
	a = m.M
	if ax == 0 {
		goto a
	}
	g = ax
	goto r
U:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ay + 1
ab:
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = az + 1
ac:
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
	s = Q
	n = R
	aC = b + 40
	aD = 2
	goto V
W:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ad
	}
	bW = m.G17
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, aM, bX)
	a = m.M
	if bY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aN = Fn10994(m, S)
	a = m.M
	if aN == 0 {
		goto a
	}
	T = aN
	goto t
X:
	b4 = m.Env.PyObject_SetAttr(m, e, aO, c)
	a = m.M
	aQ = b4
	goto Y
Z:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		D = 112
		goto l
	}
	b5 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[158])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aT == 0 {
		goto ae
	}
	b7 = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, e, aS, h)
	a = m.M
	aU = b7
af:
	if 0 <= aU {
		goto ag
	}
	W = c
	E = h
	bl = 112
	goto u
ae:
	b8 = m.Env.PyObject_SetAttr(m, e, aS, h)
	a = m.M
	aU = b8
	goto af
ag:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	b9 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[159])))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aY == 0 {
		goto ah
	}
	cb = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, e, aX)
	a = m.M
	d = cb
ai:
	aZ = 113
	if d == 0 {
		D = aZ
		goto l
	}
	u = m.Env.PyDict_Copy(m, f)
	a = m.M
	if u == 0 {
		goto aj
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G28
	if cd == ce {
		goto ak
	}
	v = d
	o = 0
	a4 = b + 44
	a5 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	C = m.Env.PyObject_VectorcallDict(m, v, a4, a5, u)
	a = m.M
	if o == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if C == 0 {
		D = aZ
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
		i = be
		j = c
		goto f
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	i = bg
	j = c
	goto f
ah:
	cc = m.Env.PyObject_GetAttr(m, e, aX)
	a = m.M
	d = cc
	goto ai
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto B
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	bj = m.G1
	Fn10991(m, bj+73285, 113, bj+2375)
	a = m.M
	i = 0
	j = c
	goto f
ak:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a0 + 1
am:
	a1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a1 + 1
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	v = U
	o = V
	a4 = b + 40
	a5 = 2
	goto al
}
func Fn11214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a9, b, ba, N, O, V, P, bb, bc, t, E, bd, be, bf, F int32
	var W, h, bg, X, bh, Y, bi, G, bj, bk, bl, Z, aa, bm, f, ab int32
	var bn, bo, c, ac, Q, ad, ae, af, bp, bq, br, bs, ag, ah, ai, H int32
	var R, bt, bu, x, aj, ak, z, e, bv, bw, al, bx, am, by, bz, g int32
	var an, ao, bA, bB, bC, i, ap, S, aq, ar, as, bD, bE, bF, bG, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, bH, aD, bI, aE, bJ, bK, l int32
	var bL, aF, bM, aG, bN, bO, u, I, A, aH, aI, aJ, aK, bP, aL, bQ int32
	var aM, bR, bS, d, bT, bU, bV, bW, aN, aO, aP, v, aQ, n, B, T int32
	var o, y, aR, w, p, q, r, C, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, J, K, a1, j, k, a2, a3, a4, a5, s, L, a6, a7, a8, D int32
	var bX int64
	_, _ = bf, bl
	U = 0
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	ba = m.G1
	bX = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	if l3 == U {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto b
	}
	if N == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 45386
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 102944
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, G+102398, b)
	a = m.M
b:
	a8 = m.G1
	Fn10991(m, a8+45332, 494, a8+2375)
	a = m.M
	D = 0
e:
	m.G0 = b + 80
	return D
q:
	if f == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto h
	}
	Q = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		ae = Q
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad
G:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if c == 0 {
		goto r
	}
	bp = m.G23
	if c == bp {
		goto s
	}
	bq = m.G24
	if c == bq {
		goto s
	}
	br = m.G5
	if c != br {
		goto H
	}
s:
	bs = m.G23
	ai = base.B2i32(c == bs)
I:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai != 0 {
		goto J
	}
	if 1073741823 < H {
		e = c
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
	e = c
t:
	bv = m.G5
	if e == bv {
		goto K
	}
	bw = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[161])))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if am == 0 {
		goto L
	}
	by = m.T0[am].(func(*base.Module, int32, int32) int32)(m, h, al)
	a = m.M
	g = by
M:
	an = 499
	if g == 0 {
		J = e
		K = an
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
N:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	i = m.Env.PyObject_VectorcallMethod(m, bC, b+64, int32(-2147483645), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto i
	}
	S = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		ar = S
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq
O:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if i == 0 {
		J = e
		K = an
		goto f
	}
	bD = m.G23
	if i == bD {
		goto u
	}
	bE = m.G24
	if i == bE {
		goto u
	}
	bF = m.G5
	if i != bF {
		goto P
	}
u:
	bG = m.G23
	ax = base.B2i32(i == bG)
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if ax != 0 {
		goto R
	}
K:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		j = aA
		k = e
		goto c
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	j = aC
	k = e
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if k == 0 {
		s = j
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		s = j
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		s = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = j
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		D = s
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a6 {
		D = s
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	if a7 != 0 {
		D = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	D = s
	goto e
S:
	bm = m.Env.PyObject_GetAttr(m, h, X)
	a = m.M
	f = bm
	goto q
T:
	if t == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
j:
	bg = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[161])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if Y == 0 {
		goto S
	}
	bi = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, h, X)
	a = m.M
	f = bi
	goto q
o:
	if l2 != 1 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	h = F
	goto j
p:
	P = 0
	bb = m.G1
	bc = Fn11118(m, l3, l1+l2<<2, b+64, P, b+60, l2, N, bb+45386, P)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bc < P {
		goto T
	}
	if l2 != 0 {
		h = t
		goto j
	}
	if t != 0 {
		h = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 45386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 102944
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, E+102398, b+32)
	a = m.M
	goto b
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto p
f:
	a1 = m.G1
	Fn10991(m, a1+45332, K, a1+2375)
	a = m.M
	j = 0
	k = J
	goto c
d:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if q == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	a0 = m.G1
	Fn10991(m, a0+45332, C, a0+2375)
	a = m.M
	j = 0
	k = e
	goto c
W:
	bP = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[164])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aM == 0 {
		goto X
	}
	bR = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	d = bR
Y:
	if d != 0 {
		goto Z
	}
	w = l
	p = 0
	q = u
	r = I
	C = A
	goto d
y:
	aK = 0
	w = aH
	p = aK
	q = aK
	r = aI
	C = aJ
	goto d
R:
	bH = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[165])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aE == 0 {
		goto aa
	}
	bJ = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	l = bJ
ab:
	if l != 0 {
		goto ac
	}
	J = e
	K = 500
	goto f
ad:
	aw = m.G1
	Fn10991(m, aw+45332, 498, aw+2375)
	a = m.M
	j = ag
	k = 0
	goto c
r:
	av = m.G1
	Fn10991(m, av+45332, 497, av+2375)
	a = m.M
	s = 0
	goto g
H:
	ag = 0
	ah = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ah < ag {
		goto ad
	}
	ai = ah
	goto I
J:
	if 1073741823 < H {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
ae:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	x = m.Env.PyObject_VectorcallMethod(m, bu, b+64, int32(-2147483647), R)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto z
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if x == 0 {
		J = R
		K = 498
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < z {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = z + 1
	if z == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = z
	if z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	e = x
	goto t
L:
	bz = m.Env.PyObject_GetAttr(m, h, al)
	a = m.M
	g = bz
	goto M
P:
	at = 0
	au = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if at <= au {
		ax = au
		goto Q
	}
	aH = i
	aI = at
	aJ = 499
	goto y
aa:
	bK = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	l = bK
	goto ab
ac:
	bL = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[166])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aG == 0 {
		goto af
	}
	bN = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	u = bN
ag:
	I = 0
	A = 500
	if u != 0 {
		goto W
	}
	aH = l
	aI = I
	aJ = A
	goto y
af:
	bO = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	u = bO
	goto ag
X:
	bS = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	d = bS
	goto Y
Z:
	bT = m.G23
	if d == bT {
		goto A
	}
	bU = m.G24
	if d == bU {
		goto A
	}
	bV = m.G5
	if d != bV {
		goto ah
	}
A:
	bW = m.G23
	aP = base.B2i32(d == bW)
ai:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP != 0 {
		goto aj
	}
	if 1073741823 < v {
		goto B
	}
	aQ = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto ak
	}
	w = l
	p = 0
	q = u
	r = I
	C = A
	goto d
ah:
	aN = 0
	aO = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aN <= aO {
		aP = aO
		goto ai
	}
	w = l
	p = aN
	q = u
	r = d
	C = A
	goto d
a:
	y = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if y != 0 {
		goto al
	}
	w = l
	p = o
	q = u
	r = I
	C = A
	goto d
C:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	o = T
	goto a
ak:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		o = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
	if B == 1073741823 {
		o = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	if B != 0 {
		o = n
		goto a
	}
	T = n
	goto C
aj:
	if 1073741823 < v {
		o = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	if v == 1073741823 {
		o = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == 0 {
		T = d
		goto C
	}
	o = d
	goto a
al:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = e
	j = y
	k = e
	goto c
}
func Fn11575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, b, c, by, ag, L, N, ah, O, ai, P, aj, Q, ak, R, al int32
	var S, am, bz, bA, bB, bC, T, an, ao, k, ap, l, aq, bD, ar, bE int32
	var as, n, at, bF, au, bG, av, o, aw, bH, ax, bI, ay, p, az, bJ int32
	var aA, bK, aB, q, bL, U, bM, V, aC, W, aD, X, aE, Y, aF, Z int32
	var aG, aa, aH, bN, bO, ab, aI, aJ, r, aK, ac, aL, bP, aM, bQ, aN int32
	var ad, aO, bR, aP, bS, aQ, ae, aR, bT, aS, bU, aT, af, aU, bV, aV int32
	var bW, aW, d, bX, aX, aY, bY, bZ, b0, e, f, g, h, i, b1, b2 int32
	var b3, s, t, aZ, a0, u, a1, a2, v, a3, a4, w, a5, a6, x, a7 int32
	var a8, y, a9, ba, z, bb, bc, A, bd, be, bf, B, b4, b5, b6, C int32
	var bg, bh, D, bi, bj, E, bk, bl, F, bm, bn, G, bo, bp, H, bq int32
	var br, I, bs, bt, J, bu, bv, bw, j int32
	var K, b7, b8, b9, ca int64
	_, _, _ = bX, b0, b6
	bx = m.G0
	b = bx - 144
	m.G0 = b
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	c = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = by
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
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
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 21592
	bX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aX = d + 4913
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	if l2 < 2 {
		goto I
	}
	aY = 6
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, d+102398, b)
	a = m.M
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto f
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if F == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if G == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if H == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if I == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if J == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	bw = m.G1
	Fn11252(m, bw+77640, 1448, bw+2891)
	a = m.M
	j = 0
c:
	m.G0 = b + 144
	return j
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21592
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, B+102398, b+32)
	a = m.M
	goto d
a:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	s = Fn11576(m, b1, b2, b3, h, f, g, e, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if u == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if v == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if w == 0 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto o
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x == 0 {
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y == 0 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto q
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if z == 0 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto r
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if A == 0 {
		j = s
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		j = s
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		j = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	j = s
	goto c
s:
	switch l2 + -2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto K
	default:
		goto F
	}
t:
	bz = m.G1
	bA = Fn11405(m, l3, l1+l2<<2, b+64, b+112, l2, L, bz+78734)
	a = m.M
	if bA < 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bB != 0 {
		goto L
	}
	bC = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[172])))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
L:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao != 0 {
		l = ao
		goto N
	}
	k = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ap + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	l = k
N:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aq != 0 {
		n = aq
		goto P
	}
	bD = m.G23
	ar = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ar {
		goto Q
	}
	bE = m.G23
	*(*int32)(unsafe.Add(a, uint32(bE))) = ar + 1
Q:
	as = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	n = as
P:
	at = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if at != 0 {
		o = at
		goto R
	}
	bF = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < au {
		goto S
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = au + 1
S:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	o = av
R:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aw != 0 {
		p = aw
		goto T
	}
	bH = m.G23
	ax = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ax {
		goto U
	}
	bI = m.G23
	*(*int32)(unsafe.Add(a, uint32(bI))) = ax + 1
U:
	ay = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	p = ay
T:
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if az != 0 {
		q = az
		goto V
	}
	bJ = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aA {
		goto W
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = aA + 1
W:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aB
	q = aB
V:
	if 1 < uint32(l2) {
		e = p
		f = n
		g = o
		h = l
		i = q
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bL == 0 {
		bf = l2
		goto z
	}
	U = l2 + 1
	if U == 2 {
		e = p
		f = n
		g = o
		h = l
		i = q
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b+112+U<<2)))
	if bM == 0 {
		bf = U
		goto z
	}
	e = p
	f = n
	g = o
	h = l
	i = q
	goto a
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	goto u
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	goto v
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	goto w
y:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	goto x
E:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	goto y
A:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	bN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bN != 0 {
		goto af
	}
	bO = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[172])))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ != 0 {
		ac = aJ
		goto ah
	}
	r = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aK + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	ac = r
ah:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aL != 0 {
		ad = aL
		goto aj
	}
	bP = m.G23
	aM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aM {
		goto ak
	}
	bQ = m.G23
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aM + 1
ak:
	aN = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aN
	ad = aN
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aO != 0 {
		ae = aO
		goto al
	}
	bR = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aP {
		goto am
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aP + 1
am:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	ae = aQ
al:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aR != 0 {
		af = aR
		goto an
	}
	bT = m.G23
	aS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aS {
		goto ao
	}
	bU = m.G23
	*(*int32)(unsafe.Add(a, uint32(bU))) = aS + 1
ao:
	aT = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	af = aT
an:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aU != 0 {
		e = af
		f = ad
		g = ae
		h = ac
		i = aU
		goto a
	}
	bV = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aV {
		goto ap
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = aV + 1
ap:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	e = af
	f = ad
	g = ae
	h = ac
	i = aW
	goto a
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	goto A
C:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aE + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	goto B
D:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	goto C
K:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	goto D
G:
	aX = d + 5666
	goto H
I:
	aY = 2
	goto J
}
func Fn11765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, b, ac, bp, A, ad, O, ae, P, af, Q, bq, br, R, ag, S int32
	var ah, B, bs, bt, bu, T, bv, bw, ai, U, V, aj, bx, ak, al, W int32
	var q, r, by, bz, bA, bB, am, c, an, d, ao, bC, X, bD, s, ap int32
	var aq, bE, bF, bG, ar, j, as, at, au, av, aw, bH, Y, bI, t, ax int32
	var ay, bJ, bK, bL, az, g, bM, aA, bN, aB, bO, bP, k, aC, aD, aE int32
	var aF, aG, aH, bQ, bR, u, v, aI, aJ, Z, aa, aK, aL, l, h, C int32
	var D, aM, aN, aO, aP, aQ, bS, aR, bT, aS, bU, bV, n, bW, bX, aT int32
	var aU, aV, aW, bY, ab, bZ, w, aX, aY, b0, b1, b2, aZ, x, a0, a1 int32
	var o, b3, a2, b4, a3, b5, b6, a4, a5, E, F, a6, a7, G, H, a8 int32
	var a9, ba, bb, e, f, bc, i, p, bd, be, I, bf, bg, J, bh, bi int32
	var y, K, b7, b8, b9, L, bj, bk, N, bl, bm, bn, z int32
	var ca int64
	_, _ = bu, b9
	bo = m.G0
	b = bo - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	ca = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	if l3 == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto m
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 60261
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21592
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, B+102398, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto h
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	if bm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	bn = m.G1
	Fn11657(m, bn+60234, 146, bn+2701)
	a = m.M
	z = 0
e:
	m.G0 = b + 80
	return z
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 60261
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 21592
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, K+102398, b+32)
	a = m.M
	goto c
E:
	y = q + 2
	goto b
F:
	y = q + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
G:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ao = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[175])))
	X = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[176])))
	bD = *(*int32)(unsafe.Add(a, uint32(X)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bC, X, bD)
	a = m.M
	if s == 0 {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		j = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
	j = s
o:
	as = m.Env.PyObject_IsInstance(m, d, j)
	a = m.M
	if as != -1 {
		goto I
	}
	G = 152
	H = j
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		e = G
		f = c
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		e = G
		f = c
		goto a
	}
	ba = G
	bb = H
K:
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	e = ba
	f = c
a:
	bc = m.G1
	Fn11657(m, bc+60234, e, bc+2701)
	a = m.M
	i = 0
	p = f
g:
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		goto p
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		z = i
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		z = i
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bi
	if bi != 0 {
		z = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = i
	goto e
q:
	ai = (2 - l2) & 3
	if ai == 0 {
		W = l2
		goto L
	}
	U = l2
	V = b + 72 + l2<<2
	aj = ai
M:
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	if bx == 0 {
		y = U
		goto b
	}
	ak = U + 1
	al = aj + -1
	if al != 0 {
		U = ak
		V = V + 4
		aj = al
		goto M
	}
	W = ak
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = W
	r = b + 72 + W<<2
N:
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if by == 0 {
		y = q
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bz != 0 {
		goto O
	}
	y = q + 1
	goto b
B:
	T = 0
	bv = m.G1
	bw = Fn11740(m, l3, ad, b+56, T, b+72, l2, A, bv+60261, T)
	a = m.M
	if bw < T {
		goto c
	}
	goto q
m:
	if l2 != 2 {
		goto D
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	goto f
n:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = 0
	bq = m.G1
	br = Fn11740(m, l3, ad, b+56, Q, b+72, l2, A, bq+60261, Q)
	a = m.M
	if br < Q {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
C:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto n
O:
	bA = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bA == 0 {
		goto E
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bB == 0 {
		goto F
	}
	am = q + 4
	if am != 2 {
		q = am
		r = r + 16
		goto N
	}
	goto f
H:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto r
	}
	bE = m.G17
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, aq, bF)
	a = m.M
	if bG != 0 {
		goto T
	}
	e = 152
	f = c
	goto a
r:
	ar = Fn11664(m, X)
	a = m.M
	if ar != 0 {
		j = ar
		goto o
	}
	e = 152
	f = c
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
I:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if as == 0 {
		goto U
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		i = d
		p = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	i = d
	p = c
	goto g
U:
	aw = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[175])))
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[177])))
	bI = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bH, Y, bI)
	a = m.M
	if t == 0 {
		goto V
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		g = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ax + 1
	g = t
t:
	bM = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[178])))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aB == 0 {
		goto W
	}
	bO = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, g, aA)
	a = m.M
	k = bO
X:
	if k != 0 {
		goto Y
	}
	G = 155
	H = g
	goto J
V:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto u
	}
	bJ = m.G17
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, ay, bK)
	a = m.M
	if bL != 0 {
		goto Z
	}
	e = 155
	f = c
	goto a
u:
	az = Fn11664(m, Y)
	a = m.M
	if az != 0 {
		g = az
		goto t
	}
	e = 155
	f = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
W:
	bP = m.Env.PyObject_GetAttr(m, g, aA)
	a = m.M
	k = bP
	goto X
Y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aE = m.Env.PyObject_IsInstance(m, d, k)
	a = m.M
	if aE != -1 {
		goto aa
	}
	E = 155
	F = k
ab:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		e = E
		f = c
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		e = E
		f = c
		goto a
	}
	ba = E
	bb = F
	goto K
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if aE != 0 {
		goto ac
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
ad:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = m.G28
	if bQ == bR {
		goto ae
	}
	l = c
	h = 0
	C = b + 60
	D = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aM = Fn11651(m, l, C, D)
	a = m.M
	if h == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if aM != 0 {
		i = aM
		p = c
		goto g
	}
	e = 156
	f = c
	goto a
ac:
	bS = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[179])))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aS == 0 {
		goto af
	}
	bU = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, d, aR)
	a = m.M
	n = bU
ag:
	if n != 0 {
		goto ah
	}
	e = 159
	f = c
	goto a
ae:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aI + 1
ai:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ + 1
aj:
	Z = 2
	aa = b + 56
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		l = u
		h = v
		C = aa
		D = Z
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		l = u
		h = v
		C = aa
		D = Z
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = u
	h = v
	C = aa
	D = Z
	goto j
af:
	bV = m.Env.PyObject_GetAttr(m, d, aR)
	a = m.M
	n = bV
	goto ag
ah:
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[180])))
	aT = m.Env.PySequence_Contains(m, n, bX)
	a = m.M
	if !(0 <= aT) {
		E = 159
		F = n
		goto ab
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if aT == 0 {
		goto ak
	}
	o = c
l:
	b3 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[181])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if a3 == 0 {
		goto al
	}
	b5 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, d, a2, o)
	a = m.M
	a4 = b5
am:
	if 0 <= a4 {
		goto an
	}
	e = 162
	f = o
	goto a
ak:
	aW = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[175])))
	ab = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[176])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bY, ab, bZ)
	a = m.M
	if w == 0 {
		goto ao
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		x = w
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aX + 1
	x = w
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		o = x
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		o = x
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = x
	goto l
ao:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto A
	}
	b0 = m.G17
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aY, b1)
	a = m.M
	if b2 != 0 {
		goto ap
	}
	e = 160
	f = c
	goto a
A:
	aZ = Fn11664(m, ab)
	a = m.M
	if aZ != 0 {
		x = aZ
		goto z
	}
	e = 160
	f = c
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
al:
	b6 = m.Env.PyObject_SetAttr(m, d, a2, o)
	a = m.M
	a4 = b6
	goto am
an:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a5 + 1
aq:
	i = d
	p = o
	goto g
}
