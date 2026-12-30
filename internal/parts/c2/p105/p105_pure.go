//go:build !arm64 && !amd64

package p105

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p104"
	"unsafe"
)

func Fn416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, x, aV, o, O, y, P, z, Q, A, R, B, S, C, aW int32
	var aX, D, T, E, U, F, V, G, W, p, aY, aZ, a0, H, a1, a2 int32
	var X, Y, I, Z, J, a3, aa, ab, K, i, j, a4, a5, a6, a7, ac int32
	var ad, f, g, h, c, q, a8, a9, k, ae, af, ba, bb, d, ag, ah int32
	var ai, aj, bc, ak, bd, al, be, bf, am, an, bg, ao, bh, ap, bi, bj int32
	var aq, bk, ar, bl, as, bm, bn, at, au, av, aw, ax, ay, az, L, aA int32
	var bo, r, N, aB, e, aC, aD, aE, aF, aG, aH, aI, aJ, l, s, bp int32
	var bq, br, t, aK, aL, u, aM, aN, v, aO, aP, w, aQ, aR, aS, n int32
	var aT, bs, bt int64
	_, _ = a0, br
	aU = m.G0
	b = aU - 112
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	x = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bs = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 9842
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21106
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, p+104387, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aS = m.G1
	Fn225(m, aS+9825, 272, aS+2828)
	a = m.M
	n = 0
e:
	m.G0 = b + 112
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 9842
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21106
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, s+104387, b+32)
	a = m.M
	goto c
A:
	l = j + 2
	goto a
B:
	l = j + 3
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	if q == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 2
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, a9, b+64, int32(-2147483644), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if k == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bb, b+64, int32(-2147483646), int32(0))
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
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if d == 0 {
		goto D
	}
	bc = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[5])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bd)+76))
	if al == 0 {
		goto E
	}
	be = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, d, ak, h)
	a = m.M
	am = be
F:
	an = 0
	if an <= am {
		goto G
	}
	L = 274
t:
	aA = m.G1
	Fn225(m, aA+9825, L, aA+2828)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	r = an
	N = bo
H:
	if 1073741823 < N {
		e = r
		goto b
	}
	aB = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		e = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = r
b:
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
	if h == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if f == 0 {
		n = e
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		n = e
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		n = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = e
	goto e
v:
	X = 0
	Y = (X - l2) & 3
	if Y == X {
		K = l2
		goto I
	}
	I = b + 96 + l2<<2
	Z = Y
	J = l2
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a3 == 0 {
		l = J
		goto a
	}
	aa = J + 1
	ab = Z + -1
	if ab != 0 {
		I = I + 4
		Z = ab
		J = aa
		goto J
	}
	K = aa
I:
	if uint32(l2+-1) < 3 {
		goto f
	}
	i = b + 96 + K<<2
	j = K
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a4 == 0 {
		l = j
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a5 != 0 {
		goto L
	}
	l = j + 1
	goto a
x:
	H = 0
	a1 = m.G1
	a2 = Fn351(m, l3, O, b+64, H, b+96, l2, o, a1+9842, H)
	a = m.M
	if a2 < H {
		goto c
	}
	goto v
l:
	if l2 != 4 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto f
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	C = 0
	aW = m.G1
	aX = Fn351(m, l3, O, b+64, C, b+96, l2, o, aW+9842, C)
	a = m.M
	if aX < C {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto v
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto n
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto o
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a6 == 0 {
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a7 == 0 {
		goto B
	}
	ac = 4
	ad = j + ac
	if ad != ac {
		i = i + 16
		j = ad
		goto K
	}
	goto f
U:
	az = au + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	r = d
	N = az
	goto H
D:
	ay = m.G1
	Fn225(m, ay+9825, 273, ay+2828)
	a = m.M
	e = 0
	goto b
C:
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
	Fn225(m, ax+9825, 273, ax+2828)
	a = m.M
	e = 0
	goto b
E:
	bf = m.Env.PyObject_SetAttr(m, d, ak, h)
	a = m.M
	am = bf
	goto F
G:
	bg = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[6])))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bh)+76))
	if ap == 0 {
		goto V
	}
	bi = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, d, ao, g)
	a = m.M
	aq = bi
W:
	if 0 <= aq {
		goto X
	}
	L = 275
	goto t
V:
	bj = m.Env.PyObject_SetAttr(m, d, ao, g)
	a = m.M
	aq = bj
	goto W
X:
	bk = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7])))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if as == 0 {
		goto Y
	}
	bm = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, d, ar, f)
	a = m.M
	at = bm
Z:
	if 0 <= at {
		goto aa
	}
	L = 276
	goto t
Y:
	bn = m.Env.PyObject_SetAttr(m, d, ar, f)
	a = m.M
	at = bn
	goto Z
aa:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if au <= 1073741823 {
		goto U
	}
	e = d
	goto b
}
func Fn1949(m *base.Module) int32 {
	a := m.M
	var S, b, w, c, r, T, U, V, W, X, Y, x, o, Z, aa, ab int32
	var ac, ad, ae, af, y, l, ag, ah, ai, aj, ak, al, am, an, z, p int32
	var ao, ap, aq, ar, as, at, au, A, s, av, aw, ax, ay, az, aA, B int32
	var d, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, C, g, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var D, q, a4, a5, a6, a7, a8, a9, ba, E, e, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, F, h, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, G, i, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, H, j, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, I, n, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, J, f, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, K, k, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, L, N, O, u, P, v, Q, R, t int32
	var cn int64
	S = m.G0
	b = S - 112
	m.G0 = b
	w = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = w
		goto b
	}
	r = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	V = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[11])))
	X = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	Y = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	x = Fn1961(m, b+60, b+64, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14]))) = x
	if x == 0 {
		goto a
	}
	o = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	y = Fn1961(m, b+56, b+64, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	z = Fn1961(m, b+52, b+64, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = z
	if z == 0 {
		goto a
	}
	p = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	at = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12])))
	au = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	A = Fn1961(m, b+48, b+64, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30]))) = A
	if A == 0 {
		goto a
	}
	s = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[11])))
	az = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32])))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	B = Fn1961(m, b+44, b+64, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34]))) = B
	if B == 0 {
		goto a
	}
	d = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	C = Fn1961(m, b+40, b+64, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))) = C
	if C == 0 {
		goto a
	}
	g = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	D = Fn1961(m, b+36, b+64, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56]))) = D
	if D == 0 {
		goto a
	}
	q = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[60])))
	E = Fn1961(m, b+32, b+64, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[61]))) = E
	if E == 0 {
		goto a
	}
	e = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	F = Fn1961(m, b+28, b+64, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	by = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	G = Fn1961(m, b+24, b+64, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	H = Fn1961(m, b+20, b+64, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80]))) = H
	if H == 0 {
		goto a
	}
	j = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	I = Fn1961(m, b+16, b+64, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84]))) = I
	if I == 0 {
		goto a
	}
	n = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	J = Fn1961(m, b+12, b+64, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89]))) = J
	if J == 0 {
		goto a
	}
	f = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b6
	cn = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = cn
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	K = Fn1961(m, b+8, b+64, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	cl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
	cm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
	L = Fn1961(m, b+4, b+64, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104]))) = L
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		t = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	u = 0
	if O == u {
		R = u
		goto c
	}
	t = u
b:
	m.G0 = b + 112
	return t
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = R
	goto b
a:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		t = w
		goto b
	}
	v = -1
	Q = P + v
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		t = v
		goto b
	}
	R = v
	goto c
}
func Fn2733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, T, a5, v, U, F, V, G, W, a6, a7, H, X, I, Y int32
	var w, a8, a9, ba, bb, bc, Z, J, K, aa, bd, ab, ac, L, p, q int32
	var be, bf, bg, bh, ad, bi, ae, bj, f, bk, af, bl, bm, c, ag, bn int32
	var N, bo, r, ah, ai, bp, bq, br, aj, g, bs, ak, bt, al, bu, bv int32
	var x, am, an, ao, h, ap, bw, bx, O, d, aq, ar, by, bz, as, at int32
	var au, bA, y, P, av, n, e, aw, ax, ay, az, bB, aA, bC, bD, Q int32
	var aB, bE, bF, bG, bH, aC, aD, z, aE, aF, aG, aH, aI, R, S, aJ int32
	var aK, aL, i, j, k, l, aM, aN, aO, aP, aQ, aR, aS, aT, s, aU int32
	var o, A, aV, aW, B, aX, aY, t, C, bI, bJ, bK, D, aZ, a0, E int32
	var a1, a2, a3, u int32
	var bL int64
	_, _ = ba, bK
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bL = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	if l3 == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto o
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto p
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 93536
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 21106
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+104387, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	a3 = m.G1
	Fn2460(m, a3+93485, 500, a3+2690)
	a = m.M
	u = 0
e:
	m.G0 = b + 80
	return u
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 93536
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21106
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, C+104387, b+32)
	a = m.M
	goto c
G:
	t = p + 2
	goto a
H:
	t = p + 3
	goto a
f:
	bi = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[107])))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if af == 0 {
		goto I
	}
	bl = m.T0[af].(func(*base.Module, int32, int32) int32)(m, f, ae)
	a = m.M
	c = bl
J:
	if c != 0 {
		goto K
	}
	s = 500
g:
	aU = m.G1
	Fn2460(m, aU+93485, s, aU+2690)
	a = m.M
	o = 0
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		u = o
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		u = o
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		u = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = o
	goto e
q:
	Z = (2 - l2) & 3
	if Z == 0 {
		L = l2
		goto L
	}
	J = l2
	K = b + 72 + l2<<2
	aa = Z
M:
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if bd == 0 {
		t = J
		goto a
	}
	ab = J + 1
	ac = aa + -1
	if ac != 0 {
		J = ab
		K = K + 4
		aa = ac
		goto M
	}
	L = ab
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = L
	q = b + 72 + L<<2
N:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if be == 0 {
		t = p
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bf != 0 {
		goto O
	}
	t = p + 1
	goto a
D:
	bb = m.G1
	bc = Fn2662(m, l3, U, b+56, b+72, l2, v, bb+93536)
	a = m.M
	if bc < 0 {
		goto c
	}
	goto q
o:
	if l2 != 2 {
		goto F
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto f
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	a6 = m.G1
	a7 = Fn2662(m, l3, U, b+56, b+72, l2, v, a6+93536)
	a = m.M
	if a7 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
E:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto p
O:
	bg = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bg == 0 {
		goto G
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bh == 0 {
		goto H
	}
	ad = p + 4
	if ad != 2 {
		p = ad
		q = q + 16
		goto N
	}
	goto f
I:
	bm = m.Env.PyObject_GetAttr(m, f, ae)
	a = m.M
	c = bm
	goto J
K:
	ag = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[108])))
	N = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[109])))
	bo = *(*int32)(unsafe.Add(a, uint32(N)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bn, N, bo)
	a = m.M
	if r == 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		g = r
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
	g = r
r:
	bs = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[110])))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if al == 0 {
		goto U
	}
	bu = m.T0[al].(func(*base.Module, int32, int32) int32)(m, g, ak)
	a = m.M
	x = bu
V:
	am = 501
	if x == 0 {
		aJ = g
		aK = am
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == 0 {
		aI = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ap + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	O = 0
	d = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483646), O)
	a = m.M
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
	if d != 0 {
		goto X
	}
	i = 0
	j = h
	k = O
	l = am
b:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if j == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if k == 0 {
		s = l
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		s = l
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		s = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = l
	goto g
s:
	aL = 0
	i = aL
	j = aJ
	k = aL
	l = aK
	goto b
x:
	aJ = 0
	aK = 501
	goto s
T:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto Y
	}
	bp = m.G17
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ai, bq)
	a = m.M
	if br == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aj = Fn2463(m, N)
	a = m.M
	if aj == 0 {
		goto x
	}
	g = aj
	goto r
U:
	bv = m.Env.PyObject_GetAttr(m, g, ak)
	a = m.M
	x = bv
	goto V
m:
	i = R
	j = S
	k = 0
	l = 500
	goto b
u:
	R = aI
	S = 0
	goto m
X:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = m.G32
	if by != bz {
		goto Z
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= 1073741823 {
		goto aa
	}
	n = d
n:
	e = m.Env.PyNumber_Add(m, h, n)
	a = m.M
	if e != 0 {
		goto ab
	}
	i = 0
	j = h
	k = n
	l = 500
	goto b
y:
	if 1073741823 < P {
		n = y
		goto n
	}
	av = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		n = y
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = y
	goto n
Z:
	au = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if au != 0 {
		goto ac
	}
	i = d
	j = h
	k = O
	l = 500
	goto b
aa:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	y = d
	P = at
	goto y
ac:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	y = au
	P = bA
	goto y
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto A
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bB)+64))
	if aA == 0 {
		goto ad
	}
	bC = m.G1
	bD = m.Env.Py_EnterRecursiveCall(m, bC+8445)
	a = m.M
	if bD != 0 {
		aI = e
		goto u
	}
	Q = 0
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, e, Q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aB != 0 {
		z = aB
		goto B
	}
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE != 0 {
		R = e
		S = Q
		goto m
	}
	bF = m.G1
	bG = m.G18
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+40250)
	a = m.M
	R = e
	S = Q
	goto m
B:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		o = z
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		o = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = z
	goto i
ad:
	aC = 0
	aD = m.Env.PyObject_Call(m, c, e, aC)
	a = m.M
	if aD != 0 {
		z = aD
		goto B
	}
	i = e
	j = 0
	k = aC
	l = 500
	goto b
}
func Fn2753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aV, b, P, q, Q, A, R, B, S, C, T, aW, aX, D, U int32
	var E, V, F, W, r, aY, aZ, a0, a1, a2, X, Y, G, H, a3, I int32
	var J, f, g, a4, a5, a6, a7, Z, aa, a8, a9, d, ba, K, bb, j int32
	var ab, ac, bc, bd, be, ad, e, bf, ae, bg, af, bh, bi, c, ag, ah int32
	var ai, bj, bk, h, aj, ak, al, bl, bm, k, am, an, bn, bo, L, N int32
	var ao, ap, aq, ar, l, as, i, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, s, aD, aE, aF, aG, aH, n, t, aI, aJ, u, aK, aL, v, aM int32
	var aN, o, w, bp, bq, br, x, aO, aP, y, aQ, aR, z, aS, aT, aU int32
	var p int32
	var bs, bt int64
	_, _ = a0, br
	O = 0
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == O {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 61352
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+104387, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn2460(m, aU+61301, 551, aU+2690)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 61352
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, w+104387, b+32)
	a = m.M
	goto c
D:
	o = g + 2
	goto b
E:
	o = g + 3
	goto b
F:
	o = l2 + H
	goto b
f:
	aa = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[108])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[114])))
	bb = *(*int32)(unsafe.Add(a, uint32(K)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ba, K, bb)
	a = m.M
	if j == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		e = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
	e = j
o:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[115])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto H
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	c = bh
I:
	if c == 0 {
		s = e
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	h = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	k = m.Env.PyObject_VectorcallMethod(m, bm, b+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if k == 0 {
		s = h
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G22
	if bn == bo {
		goto L
	}
	l = c
	as = b + 68
	i = 0
	at = -2147483646
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	au = Fn2447(m, l, as, at)
	a = m.M
	if i == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if au == 0 {
		goto a
	}
	n = au
N:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		p = n
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		p = n
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		p = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = n
	goto e
x:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto O
	}
	G = b + 80 + l2<<2
	H = 0
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a3 == 0 {
		goto F
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto P
	}
	J = l2 + I
O:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + J<<2
	g = J
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a4 == 0 {
		o = g
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a5 != 0 {
		goto R
	}
	o = g + 1
	goto b
A:
	a1 = m.G1
	a2 = Fn2662(m, l3, Q, b+64, b+80, l2, q, a1+61352)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto x
l:
	if l2 != 3 {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aW = m.G1
	aX = Fn2662(m, l3, Q, b+64, b+80, l2, q, aW+61352)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto x
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto m
B:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto n
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a6 == 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a7 == 0 {
		goto E
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto Q
	}
	goto f
a:
	aH = m.G1
	Fn2460(m, aH+61301, 552, aH+2690)
	a = m.M
	n = 0
	goto N
G:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto Y
	}
	bc = m.G17
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ac, bd)
	a = m.M
	if be == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ad = Fn2463(m, K)
	a = m.M
	if ad == 0 {
		goto a
	}
	e = ad
	goto o
H:
	bi = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	c = bi
	goto I
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
p:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if c == 0 {
		goto a
	}
	goto s
L:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto z
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	l = L
	as = b + 64
	i = N
	at = 3
	goto M
}
func Fn2754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aV, b, P, q, Q, A, R, B, S, C, T, aW, aX, D, U int32
	var E, V, F, W, r, aY, aZ, a0, a1, a2, X, Y, G, H, a3, I int32
	var J, f, g, a4, a5, a6, a7, Z, aa, a8, a9, d, ba, K, bb, j int32
	var ab, ac, bc, bd, be, ad, e, bf, ae, bg, af, bh, bi, c, ag, ah int32
	var ai, bj, bk, h, aj, ak, al, bl, bm, k, am, an, bn, bo, L, N int32
	var ao, ap, aq, ar, l, as, i, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, s, aD, aE, aF, aG, aH, n, t, aI, aJ, u, aK, aL, v, aM int32
	var aN, o, w, bp, bq, br, x, aO, aP, y, aQ, aR, z, aS, aT, aU int32
	var p int32
	var bs, bt int64
	_, _ = a0, br
	O = 0
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == O {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 60904
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+104387, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn2460(m, aU+60853, 554, aU+2690)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 60904
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, w+104387, b+32)
	a = m.M
	goto c
D:
	o = g + 2
	goto b
E:
	o = g + 3
	goto b
F:
	o = l2 + H
	goto b
f:
	aa = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[108])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[114])))
	bb = *(*int32)(unsafe.Add(a, uint32(K)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ba, K, bb)
	a = m.M
	if j == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		e = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
	e = j
o:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[117])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto H
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	c = bh
I:
	if c == 0 {
		s = e
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	h = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	k = m.Env.PyObject_VectorcallMethod(m, bm, b+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if k == 0 {
		s = h
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G22
	if bn == bo {
		goto L
	}
	l = c
	as = b + 68
	i = 0
	at = -2147483646
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	au = Fn2447(m, l, as, at)
	a = m.M
	if i == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if au == 0 {
		goto a
	}
	n = au
N:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		p = n
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		p = n
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		p = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = n
	goto e
x:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto O
	}
	G = b + 80 + l2<<2
	H = 0
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a3 == 0 {
		goto F
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto P
	}
	J = l2 + I
O:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + J<<2
	g = J
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a4 == 0 {
		o = g
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a5 != 0 {
		goto R
	}
	o = g + 1
	goto b
A:
	a1 = m.G1
	a2 = Fn2662(m, l3, Q, b+64, b+80, l2, q, a1+60904)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto x
l:
	if l2 != 3 {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aW = m.G1
	aX = Fn2662(m, l3, Q, b+64, b+80, l2, q, aW+60904)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto x
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto m
B:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto n
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a6 == 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a7 == 0 {
		goto E
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto Q
	}
	goto f
a:
	aH = m.G1
	Fn2460(m, aH+60853, 555, aH+2690)
	a = m.M
	n = 0
	goto N
G:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto Y
	}
	bc = m.G17
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ac, bd)
	a = m.M
	if be == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ad = Fn2463(m, K)
	a = m.M
	if ad == 0 {
		goto a
	}
	e = ad
	goto o
H:
	bi = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	c = bi
	goto I
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
p:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if c == 0 {
		goto a
	}
	goto s
L:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto z
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	l = L
	as = b + 64
	i = N
	at = 3
	goto M
}
func Fn2755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aV, b, P, q, Q, A, R, B, S, C, T, aW, aX, D, U int32
	var E, V, F, W, r, aY, aZ, a0, a1, a2, X, Y, G, H, a3, I int32
	var J, f, g, a4, a5, a6, a7, Z, aa, a8, a9, d, ba, K, bb, j int32
	var ab, ac, bc, bd, be, ad, e, bf, ae, bg, af, bh, bi, c, ag, ah int32
	var ai, bj, bk, h, aj, ak, al, bl, bm, k, am, an, bn, bo, L, N int32
	var ao, ap, aq, ar, l, as, i, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, s, aD, aE, aF, aG, aH, n, t, aI, aJ, u, aK, aL, v, aM int32
	var aN, o, w, bp, bq, br, x, aO, aP, y, aQ, aR, z, aS, aT, aU int32
	var p int32
	var bs, bt int64
	_, _ = a0, br
	O = 0
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == O {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 61092
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+104387, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn2460(m, aU+61041, 557, aU+2690)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 61092
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, w+104387, b+32)
	a = m.M
	goto c
D:
	o = g + 2
	goto b
E:
	o = g + 3
	goto b
F:
	o = l2 + H
	goto b
f:
	aa = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[108])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[114])))
	bb = *(*int32)(unsafe.Add(a, uint32(K)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ba, K, bb)
	a = m.M
	if j == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		e = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
	e = j
o:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[118])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto H
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	c = bh
I:
	if c == 0 {
		s = e
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	h = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	k = m.Env.PyObject_VectorcallMethod(m, bm, b+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if k == 0 {
		s = h
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G22
	if bn == bo {
		goto L
	}
	l = c
	as = b + 68
	i = 0
	at = -2147483646
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	au = Fn2447(m, l, as, at)
	a = m.M
	if i == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if au == 0 {
		goto a
	}
	n = au
N:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		p = n
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		p = n
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		p = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = n
	goto e
x:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto O
	}
	G = b + 80 + l2<<2
	H = 0
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a3 == 0 {
		goto F
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto P
	}
	J = l2 + I
O:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + J<<2
	g = J
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a4 == 0 {
		o = g
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a5 != 0 {
		goto R
	}
	o = g + 1
	goto b
A:
	a1 = m.G1
	a2 = Fn2662(m, l3, Q, b+64, b+80, l2, q, a1+61092)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto x
l:
	if l2 != 3 {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aW = m.G1
	aX = Fn2662(m, l3, Q, b+64, b+80, l2, q, aW+61092)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto x
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto m
B:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto n
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a6 == 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a7 == 0 {
		goto E
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto Q
	}
	goto f
a:
	aH = m.G1
	Fn2460(m, aH+61041, 558, aH+2690)
	a = m.M
	n = 0
	goto N
G:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto Y
	}
	bc = m.G17
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ac, bd)
	a = m.M
	if be == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ad = Fn2463(m, K)
	a = m.M
	if ad == 0 {
		goto a
	}
	e = ad
	goto o
H:
	bi = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	c = bi
	goto I
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
p:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if c == 0 {
		goto a
	}
	goto s
L:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto z
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	l = L
	as = b + 64
	i = N
	at = 3
	goto M
}
func Fn3098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aN, b, aO, z, A, O, aP, aQ, n, u, aR, aS, aT, v, P int32
	var e, aU, B, Q, aV, aW, d, C, R, aX, c, aY, f, aZ, a0, a1 int32
	var a2, w, a3, a4, a5, S, T, a6, D, U, V, a7, g, a8, a9, ba int32
	var bb, bc, E, W, X, bd, h, be, bf, bg, bh, bi, F, Y, Z, bj int32
	var i, bk, bl, bm, bn, bo, G, aa, ab, bp, j, bq, br, bs, bt, bu int32
	var H, ac, ad, k, bv, bw, bx, by, bz, I, ae, af, ag, ah, ai, aj int32
	var ak, bA, J, bB, r, al, am, bC, bD, bE, an, ao, ap, aq, ar, as int32
	var at, au, x, av, aw, l, bF, bG, K, L, ax, ay, az, aA, q, s int32
	var aB, aC, aD, aE, aF, aG, aH, aI, o, aJ, p, y, aK, aL, aM, t int32
	var bH int64
	_, _ = aT, a5
	N = 0
	aN = m.G0
	b = aN - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aO = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	if l3 == N {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 46947
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 104795
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, w+104387, b)
	a = m.M
c:
	aM = m.G1
	Fn3004(m, aM+46902, 99, aM+2604)
	a = m.M
	t = 0
e:
	m.G0 = b + 64
	return t
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		t = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		t = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		t = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = p
	goto e
b:
	aJ = m.G1
	Fn3004(m, aJ+46902, o, aJ+2604)
	a = m.M
	p = 0
	goto f
h:
	bF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bG = m.G22
	if bF == bG {
		goto I
	}
	q = 0
	s = l
	aB = b + 60
	aC = -2147483647
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aD = 0
	aE = Fn2997(m, s, aB, aC, aD)
	a = m.M
	if q == aD {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if aE != 0 {
		p = aE
		goto f
	}
	o = 101
	goto b
a:
	if d == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	x = 100
	if c == 0 {
		o = x
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		o = x
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		o = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = x
	goto b
o:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if D < 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	a7 = m.G25
	g = m.Env.PyObject_RichCompare(m, c, a7, int32(3))
	a = m.M
	if g == 0 {
		goto a
	}
	a8 = m.G12
	if g == a8 {
		goto q
	}
	a9 = m.G11
	if g == a9 {
		goto q
	}
	ba = m.G5
	if g != ba {
		goto K
	}
q:
	bb = m.G12
	E = base.B2i32(g == bb)
L:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto r
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if E < 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	bd = m.G23
	h = m.Env.PyObject_RichCompare(m, c, bd, int32(3))
	a = m.M
	if h == 0 {
		goto a
	}
	be = m.G12
	if h == be {
		goto s
	}
	bf = m.G11
	if h == bf {
		goto s
	}
	bg = m.G5
	if h != bg {
		goto M
	}
s:
	bh = m.G12
	F = base.B2i32(h == bh)
N:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto t
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	bj = m.G39
	i = m.Env.PyObject_RichCompare(m, c, bj, int32(3))
	a = m.M
	if i == 0 {
		goto a
	}
	bk = m.G12
	if i == bk {
		goto u
	}
	bl = m.G11
	if i == bl {
		goto u
	}
	bm = m.G5
	if i != bm {
		goto O
	}
u:
	bn = m.G12
	G = base.B2i32(i == bn)
P:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto v
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto d
	}
	bp = m.G46
	j = m.Env.PyObject_RichCompare(m, c, bp, int32(3))
	a = m.M
	if j == 0 {
		goto a
	}
	bq = m.G12
	if j == bq {
		goto w
	}
	br = m.G11
	if j == br {
		goto w
	}
	bs = m.G5
	if j != bs {
		goto Q
	}
w:
	bt = m.G12
	H = base.B2i32(j == bt)
R:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto x
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto d
	}
	k = m.Env.PyObject_RichCompare(m, c, d, int32(3))
	a = m.M
	if k == 0 {
		goto a
	}
	bv = m.G12
	if k == bv {
		goto y
	}
	bw = m.G11
	if k == bw {
		goto y
	}
	bx = m.G5
	if k != bx {
		goto S
	}
y:
	by = m.G12
	I = base.B2i32(k == by)
T:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto z
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if I < 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto A
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto B
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if I == 0 {
		goto g
	}
	ak = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[120])))
	J = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[121])))
	bB = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bA, J, bB)
	a = m.M
	if r == 0 {
		goto U
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		l = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	l = r
	goto h
V:
	a6 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	D = a6
	goto o
W:
	if n == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
k:
	aU = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		d = B
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	d = aW
X:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		c = C
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aX
Y:
	aY = m.G24
	f = m.Env.PyObject_RichCompare(m, c, aY, int32(3))
	a = m.M
	if f == 0 {
		goto a
	}
	aZ = m.G12
	if f == aZ {
		goto C
	}
	a0 = m.G11
	if f == a0 {
		goto C
	}
	a1 = m.G5
	if f != a1 {
		goto V
	}
C:
	a2 = m.G12
	D = base.B2i32(f == a2)
	goto o
l:
	if l2 != 1 {
		goto H
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	e = v
	goto k
m:
	aP = m.G1
	aQ = Fn3099(m, l3, l1+l2<<2, b+56, b+52, l2, z, aP+46947)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aQ < 0 {
		goto W
	}
	if l2 != 0 {
		e = n
		goto k
	}
	if n != 0 {
		e = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 46947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 104795
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+104387, b+32)
	a = m.M
	goto c
G:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto m
g:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		p = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = as + 1
	p = e
	goto f
d:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto D
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
K:
	bc = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	E = bc
	goto L
M:
	bi = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	F = bi
	goto N
O:
	bo = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	G = bo
	goto P
Q:
	bu = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	H = bu
	goto R
S:
	bz = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	I = bz
	goto T
U:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto E
	}
	bC = m.G17
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, am, bD)
	a = m.M
	if bE != 0 {
		goto ab
	}
	o = 101
	goto b
E:
	an = Fn3007(m, J)
	a = m.M
	if an != 0 {
		l = an
		goto h
	}
	o = 101
	goto b
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
I:
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ax + 1
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
ad:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto F
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	q = L
	s = K
	aB = b + 56
	aC = 2
	goto J
}
func Fn3252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, a3, b, a4, C, D, N, a5, a6, k, x, a7, a8, a9, y, O int32
	var c, ba, P, bb, Q, bc, bd, z, be, bf, bg, R, S, bh, bi, T int32
	var U, bj, V, bk, W, bl, bm, d, X, bn, bo, bp, bq, Y, Z, aa int32
	var ab, ac, ad, E, br, bs, p, ae, af, bt, ag, bu, bv, r, bw, g int32
	var bx, ah, by, ai, bz, bA, h, F, bB, aj, bC, ak, bD, bE, i, bF int32
	var bG, A, l, al, am, an, ao, bH, ap, G, bI, aq, ar, n, s, as int32
	var at, au, t, av, aw, ax, ay, az, aA, aB, aC, bJ, aD, bK, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, H, aN, aO, o, q, aP, aQ, aR, aS int32
	var bL, aT, bM, aU, aV, aW, I, J, K, e, f, aX, u, v, aY, aZ int32
	var j, B, a0, a1, a2, w int32
	var bN int64
	_, _ = a9, bg
	L = 0
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	a4 = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	if l3 == L {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 55324
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 104795
	be = m.G13
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+104387, b)
	a = m.M
b:
	a2 = m.G1
	Fn3157(m, a2+55276, 65, a2+1858)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
k:
	U = 0
	if U <= T {
		goto y
	}
	e = 0
	f = 66
a:
	aX = m.G1
	Fn3157(m, aX+55276, f, aX+1858)
	a = m.M
	u = U
	v = e
z:
	if v == 0 {
		j = u
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		j = u
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		j = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = u
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = j
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		w = j
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		w = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = j
	goto d
A:
	bh = m.G5
	bi = m.Env.PyObject_SetAttr(m, c, P, bh)
	a = m.M
	T = bi
	goto k
B:
	if k == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
f:
	ba = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[123])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if Q == 0 {
		goto A
	}
	bc = m.G5
	bd = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, bc)
	a = m.M
	T = bd
	goto k
i:
	if l2 != 1 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	c = y
	goto f
j:
	a5 = m.G1
	a6 = Fn3241(m, l3, l1+l2<<2, b+64, b+60, l2, C, a5+55324)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 < 0 {
		goto B
	}
	if l2 != 0 {
		c = k
		goto f
	}
	if k != 0 {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 55324
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 104795
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, x+104387, b+32)
	a = m.M
	goto b
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto j
l:
	u = p
	v = p
	goto z
y:
	bj = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[124])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if W == 0 {
		goto E
	}
	bl = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = bl
F:
	X = 67
	if d != 0 {
		goto G
	}
	e = 0
	f = X
	goto a
E:
	bm = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = bm
	goto F
G:
	bn = m.G12
	if d == bn {
		goto m
	}
	bo = m.G11
	if d == bo {
		goto m
	}
	bp = m.G5
	if d != bp {
		goto H
	}
m:
	bq = m.G12
	aa = base.B2i32(d == bq)
I:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if aa == 0 {
		goto J
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
K:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	p = m.Env.PyObject_VectorcallMethod(m, bs, b+64, int32(-2147483647), E)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if p != 0 {
		goto L
	}
	e = E
	f = 68
	goto a
g:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = J
	f = K
	goto a
e:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if h == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	bL = m.G5
	if o == 0 {
		e = bL
		f = r
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	bM = m.G5
	if 1073741823 < aT {
		e = bM
		f = r
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	aV = 72
	aW = m.G5
	if aU != 0 {
		e = aW
		f = aV
		goto a
	}
	I = o
	J = aW
	K = aV
	goto g
M:
	o = i
	q = g
	goto e
N:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	o = i
	q = A
	goto e
O:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		e = Y
		f = X
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	aM = 67
	H = 0
	if aL == H {
		I = d
		J = H
		K = aM
		goto g
	}
	e = H
	f = aM
	goto a
H:
	Y = 0
	Z = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if Z < Y {
		goto O
	}
	aa = Z
	goto I
J:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		j = aH
		goto c
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	j = aJ
	goto c
L:
	bt = m.G5
	if p == bt {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
	goto l
P:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[125])))
	r = 72
	bw = m.G5
	g = Fn3148(m, bv)
	a = m.M
	if g == 0 {
		e = bw
		f = r
		goto a
	}
	bx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[126])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ai == 0 {
		goto Q
	}
	bz = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	h = bz
R:
	F = 0
	if h == F {
		o = F
		q = g
		goto e
	}
	bB = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[127])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ak == 0 {
		goto S
	}
	bD = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	i = bD
T:
	if i == 0 {
		o = F
		q = g
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = m.G22
	if bF != bG {
		goto U
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = am + 1
W:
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bH = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[128])))
	if ap == 0 {
		goto N
	}
	ar = b + 64
	n = ap
	s = A
	as = l
	at = 2
X:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = au + 1
Y:
	t = m.Env.PyObject_Vectorcall(m, s, ar, at, n)
	a = m.M
	Fn3134(m, as)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	bJ = m.G5
	if t == 0 {
		e = bJ
		f = r
		goto a
	}
	Fn3251(m, t)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	bK = m.G5
	if 1073741823 < aD {
		e = bK
		f = r
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	aF = 72
	aG = m.G5
	if aE == 0 {
		I = t
		J = aG
		K = aF
		goto g
	}
	e = aG
	f = aF
	goto a
Q:
	bA = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	h = bA
	goto R
S:
	bE = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	i = bE
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bI = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[128])))
	if aq == G {
		goto M
	}
	ar = b + 68
	n = aq
	s = g
	as = G
	at = -2147483647
	goto X
}
func Fn3911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, O, aP, t, P, D, Q, E, R, aQ, aR, F, S, G, T int32
	var u, aS, aT, aU, aV, aW, U, H, I, V, aX, W, X, J, j, k int32
	var aY, aZ, a0, a1, Y, a2, K, Z, g, a3, aa, ab, ac, a4, a5, ad int32
	var a6, a7, a8, c, a9, ae, ba, af, bb, bc, d, ag, ah, bd, be, ai int32
	var l, aj, L, ak, al, am, bf, N, bg, an, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, v, bs, e, ao, bt, bu, bv, ap, p, w, aq int32
	var bw, bx, q, ar, as, by, x, at, bz, au, bA, bB, h, i, av, aw int32
	var ax, ay, bC, n, o, az, aA, aB, aC, aD, aE, f, y, aF, aG, z int32
	var aH, aI, r, A, bD, bE, bF, B, aJ, aK, C, aL, aM, aN, s int32
	var bG int64
	_, _ = aU, bF
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	O = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	bG = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto k
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 67287
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, u+104387, b)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	Fn3859(m, aN+66996, 40, aN+2464)
	a = m.M
	s = 0
f:
	m.G0 = b + 96
	return s
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 67287
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21106
	bD = m.G13
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, A+104387, b+32)
	a = m.M
	goto d
y:
	r = j + 2
	goto c
z:
	r = j + 3
	goto c
g:
	a2 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Z = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[131])))
	aa = m.Env.PySequence_Contains(m, g, a3)
	a = m.M
	if Z <= aa {
		goto A
	}
	aD = 54
B:
	aE = m.G1
	Fn3859(m, aE+66996, aD, aE+2464)
	a = m.M
	f = Z
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		s = f
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		s = f
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		s = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = f
	goto f
m:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto C
	}
	H = l2
	I = b + 64 + l2<<2
	V = U
D:
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if aX == 0 {
		r = H
		goto c
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto D
	}
	J = W
C:
	if uint32(l2+1) < 3 {
		goto g
	}
	j = J
	k = b + 64 + J<<2
E:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if aY == 0 {
		r = j
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aZ != 0 {
		goto F
	}
	r = j + 1
	goto c
v:
	aV = m.G1
	aW = Fn3904(m, l3, P, b+80, b+64, l2, t, aV+67287)
	a = m.M
	if aW < 0 {
		goto d
	}
	goto m
k:
	if l2 != 2 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	goto g
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	aQ = m.G1
	aR = Fn3904(m, l3, P, b+80, b+64, l2, t, aQ+67287)
	a = m.M
	if aR < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto m
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto l
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a0 == 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a1 == 0 {
		goto z
	}
	Y = j + 4
	if Y != 2 {
		j = Y
		k = k + 16
		goto E
	}
	goto g
A:
	if aa != 0 {
		goto K
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab <= 1073741823 {
		goto L
	}
	f = g
	goto a
K:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = m.G10
	a5 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[131])))
	if ac == a4 {
		goto M
	}
	a6 = m.G38
	if ac != a6 {
		goto N
	}
M:
	a7 = Fn3912(m, g, ad)
	a = m.M
	c = a7
O:
	if c != 0 {
		goto P
	}
	aD = 56
	goto B
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
	f = g
	goto a
N:
	a8 = m.Env.PyObject_GetItem(m, g, ad)
	a = m.M
	c = a8
	goto O
P:
	a9 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[132])))
	ba = *(*int32)(unsafe.Add(a, uint32(K)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if af == 0 {
		goto Q
	}
	bb = m.T0[af].(func(*base.Module, int32, int32) int32)(m, K, ae)
	a = m.M
	d = bb
R:
	ag = 57
	if d != 0 {
		goto S
	}
	h = 0
	i = ag
b:
	av = m.G1
	Fn3859(m, av+66996, i, av+2464)
	a = m.M
	n = 0
	o = h
n:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if o == 0 {
		f = n
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		f = n
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		f = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = n
	goto a
Q:
	bc = m.Env.PyObject_GetAttr(m, K, ae)
	a = m.M
	d = bc
	goto R
p:
	n = l
	o = l
	goto n
T:
	if 1073741823 < w {
		goto q
	}
	ax = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ay = m.G1
	Fn3859(m, ay+66996, 60, ay+2464)
	a = m.M
	bC = m.G5
	n = 0
	o = bC
	goto n
U:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aw + 1
	goto p
S:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ai = 0
	l = m.Env.PyObject_VectorcallMethod(m, be, b+80, int32(-2147483646), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto j
	}
	L = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		al = L
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto j
	}
	al = ak
W:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if l == 0 {
		h = ai
		i = ag
		goto b
	}
	bf = m.G5
	if l != bf {
		goto U
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = m.G25
	if N != bg {
		goto X
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		e = c
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
	e = c
r:
	ao = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = Fn3913(m, b+80, bv+100, ap<<25>>31+int32(uint32(ap)>>2)&7)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == 0 {
		goto T
	}
	if 1073741823 < w {
		goto s
	}
	aq = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	bw = m.G63
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	q = Fn3858(m, bx, b+76, -2147483647)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	by = m.G5
	x = 59
	if q == 0 {
		h = by
		i = x
		goto b
	}
	Fn3914(m, q)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	bz = m.G5
	if 1073741823 < at {
		h = bz
		i = x
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	bA = m.G5
	if au != 0 {
		h = bA
		i = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bB = m.G5
	h = bB
	i = x
	goto b
X:
	bh = m.G24
	if N != bh {
		goto Y
	}
	bi = m.G24
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
	bk = m.T0[bj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = bk
u:
	bs = m.G5
	if v == 0 {
		h = bs
		i = 60
		goto b
	}
	e = v
	goto r
Y:
	bl = m.G23
	if N == bl {
		bm = m.G23
		bn = *(*int32)(unsafe.Add(a, uint32(bm)+44))
		bo = m.T0[bn].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		v = bo
		goto u
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[136])))
	br = m.Env.PyObject_Format(m, c, bq)
	a = m.M
	v = br
	goto u
}
func Fn4564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bc, b, bd, S, T, ae, be, bf, l, B, bg, bh, bi, C, af int32
	var u, ag, d, ah, D, bj, bk, bl, ai, aj, bm, ak, bn, al, bo, bp int32
	var f, am, bq, br, an, ao, ap, aq, ar, E, bs, as, bt, F, U, G int32
	var H, at, I, e, v, h, g, bu, bv, au, bw, V, av, W, aw, X int32
	var ax, Y, ay, az, bx, by, bz, aA, aB, aC, aD, t, c, aE, aF, aG int32
	var bA, Z, bB, w, aH, aI, bC, bD, bE, aJ, n, aK, aL, aM, aN, aO int32
	var bF, bG, j, aP, aQ, aR, J, aS, bH, bI, i, aT, bJ, aU, K, aV int32
	var bK, bL, aW, aX, aY, aZ, a0, aa, ab, L, x, N, O, a1, a2, o int32
	var p, q, a3, a4, y, z, a5, bM, ac, P, Q, a6, r, s, a7, a8 int32
	var k, R, a9, ba, bb, A int32
	var bN int64
	_, _ = bi, bl
	ad = 0
	bc = m.G0
	b = bc - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bd = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	if l3 == ad {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto a
	}
	if S == 0 {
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
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 18647
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 104795
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, D+104387, b)
	a = m.M
a:
	bb = m.G1
	Fn4504(m, bb+18571, 72, bb+1488)
	a = m.M
	A = 0
d:
	m.G0 = b + 64
	return A
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		A = k
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a9 {
		A = k
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ba
	if ba != 0 {
		A = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	A = k
	goto d
E:
	bm = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[138])))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if al == 0 {
		goto F
	}
	bo = m.T0[al].(func(*base.Module, int32, int32) int32)(m, u, ak)
	a = m.M
	f = bo
G:
	if f != 0 {
		goto H
	}
	y = 79
	z = 0
e:
	a5 = m.G1
	Fn4504(m, a5+18571, y, a5+1488)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = bM
	P = z
	Q = 0
I:
	if 1073741823 < ac {
		r = P
		s = Q
		goto h
	}
	a6 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		r = P
		s = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = P
	s = Q
h:
	if r == 0 {
		k = s
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		k = s
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		k = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = s
	goto b
J:
	if l == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
i:
	ag = 0
	d = m.Env.PyList_New(m, ag)
	a = m.M
	if d != 0 {
		goto E
	}
	ah = m.G1
	Fn4504(m, ah+18571, 78, ah+1488)
	a = m.M
	k = ag
	goto b
l:
	if l2 != 1 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = af + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	u = C
	goto i
m:
	be = m.G1
	bf = Fn4544(m, l3, l1+l2<<2, b+56, b+52, l2, S, be+18647)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bf < 0 {
		goto J
	}
	if l2 != 0 {
		u = l
		goto i
	}
	if l != 0 {
		u = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 18647
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 104795
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, B+104387, b+32)
	a = m.M
	goto a
C:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ae + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto m
F:
	bp = m.Env.PyObject_GetAttr(m, u, ak)
	a = m.M
	f = bp
	goto G
H:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bq = m.G37
	if am == bq {
		goto M
	}
	br = m.G32
	if am != br {
		goto N
	}
M:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if an <= 1073741823 {
		goto O
	}
	I = 0
	e = f
	v = 0
j:
	h = I
	g = 0
c:
	if v != 0 {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G37
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bu != bv {
		goto Q
	}
	if au <= h {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(bw+h<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if av < 1073741824 {
		X = V
		ax = av
		goto n
	}
	Y = V
o:
	t = h + 1
	c = Y
R:
	if g == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aG = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[139])))
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[140])))
	bB = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bA, Z, bB)
	a = m.M
	if w == 0 {
		goto S
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		n = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
	n = w
p:
	aK = m.Env.PyObject_IsInstance(m, c, n)
	a = m.M
	if aK != -1 {
		goto T
	}
	aa = 80
	ab = n
q:
	L = aa
	x = ab
	N = c
	O = e
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	if O == 0 {
		y = L
		z = N
		goto e
	}
	o = L
	p = N
	q = O
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		y = o
		z = p
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		y = o
		z = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	y = o
	z = p
	goto e
t:
	o = 80
	p = c
	q = e
	goto g
u:
	if 1073741823 < U {
		I = F
		e = G
		v = H
		goto j
	}
	at = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		I = F
		e = G
		v = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	I = F
	e = G
	v = H
	goto j
N:
	aq = 0
	ar = 79
	E = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if E != 0 {
		goto U
	}
	L = ar
	x = f
	N = aq
	O = 0
	goto r
O:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	ap = 0
	F = ap
	U = ao
	G = f
	H = ap
	goto u
U:
	bs = *(*int32)(unsafe.Add(a, uint32(E)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bs)+112))
	if as == 0 {
		L = ar
		x = f
		N = aq
		O = E
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	F = -1
	U = bt
	G = E
	H = as
	goto u
f:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC <= 1073741823 {
		goto V
	}
	r = g
	s = d
	goto h
P:
	ay = m.T0[v].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ay != 0 {
		t = h
		c = ay
		goto R
	}
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto f
	}
	bx = m.G27
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn4551(m, az, by)
	a = m.M
	if bz != 0 {
		goto W
	}
	o = 79
	p = g
	q = e
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
	Y = X
	goto o
Q:
	if au <= h {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+16+h<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		Y = W
		goto o
	}
	X = W
	ax = aw
	goto n
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
V:
	aD = aC + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	ac = aD
	P = g
	Q = d
	goto I
S:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto X
	}
	bC = m.G17
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, aI, bD)
	a = m.M
	if bE == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aJ = Fn4510(m, Z)
	a = m.M
	if aJ == 0 {
		goto t
	}
	n = aJ
	goto p
T:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if aK == 0 {
		goto Y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
Z:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bG, b+56, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if j != 0 {
		goto aa
	}
	o = 81
	p = c
	q = e
	goto g
y:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	h = t
	g = c
	goto c
z:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		h = t
		g = c
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		h = t
		g = c
		goto c
	}
	a0 = j
	goto y
Y:
	i = m.Env.PyList_New(m, int32(1))
	a = m.M
	if i != 0 {
		goto ab
	}
	o = 83
	p = c
	q = e
	goto g
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR <= J {
		goto A
	}
	if J <= aR>>1 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aS + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J + 1
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bH+J<<2))) = j
	goto z
A:
	bI = m.Env.PyList_Append(m, d, j)
	a = m.M
	if bI != -1 {
		goto z
	}
	aa = 81
	ab = j
	goto q
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU <= K {
		goto B
	}
	if K <= aU>>1 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aV + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K + 1
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bK+K<<2))) = i
af:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		h = t
		g = c
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		h = t
		g = c
		goto c
	}
	a0 = i
	goto y
B:
	bL = m.Env.PyList_Append(m, d, i)
	a = m.M
	if bL != -1 {
		goto af
	}
	aa = 83
	ab = i
	goto q
}
func Fn4849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, d, b, O, P, Q, R, S, e, r, T, U, V, s, t, k int32
	var u, W, f, c, X, Y, l, v, g, w, x, Z, y, aa, z, ab int32
	var ac, n, ad, ae, A, af, B, ag, ah, ai, aj, o, h, C, D, E int32
	var F, G, H, I, i, J, K, p, ak, L, j, q int32
	_ = V
	N = m.G0
	d = N - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch O {
	case 0:
		goto j
	case 1:
		goto k
	default:
		q = 0
	}
f:
	m.G0 = d + 16
	return q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4691(m, l0)
	a = m.M
	q = j
	goto f
a:
	p = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ak == p {
		j = p
		goto b
	}
	L = m.G1
	Fn4823(m)
	a = m.M
	Fn4675(m, L+29050, 322, L+1805)
	a = m.M
	j = p
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X <= f {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(Y+f<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
m:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if g == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	y = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	z = d + 8
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[143])))
	ac = m.G24
	n = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ab != n {
		goto n
	}
	A = 24
o:
	af = m.G24
	B = *(*int32)(unsafe.Add(a, uint32(af+A)))
	if B == 0 {
		goto h
	}
	ag = m.G24
	ah = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, ag, z, -2147483646, 0)
	a = m.M
	o = ah
p:
	if o == 0 {
		i = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	q = o
	goto f
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	if l2 == u {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = W
	c = k
	goto c
j:
	P = m.G5
	if l2 == P {
		goto r
	}
	if l2 == 0 {
		goto a
	}
	Q = m.G1
	R = m.G13
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	m.Env.PyErr_SetString(m, S, Q+29677)
	a = m.M
	goto a
r:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = r + 99464
		T = m.G35
		U = *(*int32)(unsafe.Add(a, uint32(T)))
		V = m.Env.PyErr_Format(m, U, r+5851, d)
		a = m.M
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		f = s
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	f = s
	c = e
	goto c
q:
	if k == 0 {
		goto a
	}
	i = k
	goto g
l:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		j = G
		goto b
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	j = I
	goto b
h:
	ai = m.G24
	aj = m.Env.PyObject_VectorcallDict(m, ai, z, int32(-2147483646), int32(0))
	a = m.M
	o = aj
	goto p
n:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n)+85)))
	if ad&8 == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+28))
	A = ae
	goto o
}
func Fn5145(m *base.Module, l0 int32) {
	a := m.M
	var a7, a8, a9, ba, bb, bc, bd, b, N, O, c, P, Q, d, R, S int32
	var e, T, U, f, V, W, g, X, Y, h, Z, aa, i, ab, ac, j int32
	var ad, ae, k, af, ag, l, ah, ai, n, aj, ak, o, al, am, p, an int32
	var ao, q, ap, aq, r, ar, as, s, at, au, t, av, aw, u, ax, ay int32
	var v, az, aA, w, aB, aC, x, aD, aE, y, aF, aG, z, aH, aI, A int32
	var aJ, aK, B, aL, aM, C, aN, aO, D, aP, aQ, E, aR, aS, F, aT int32
	var aU, G, aV, aW, H, aX, aY, I, aZ, a0, J, a1, a2, K, a3, a4 int32
	var L, a5, a6, be, bf int32
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+196))
	if a8 == 0 {
		goto a
	}
	a9 = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if a9 != 0 {
		goto a
	}
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	if bc != ba+2687 {
		goto a
	}
	bd = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if bd != 0 {
		goto L
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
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
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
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
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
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
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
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
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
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
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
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
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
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
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aS
	if aS != 0 {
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
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		goto E
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	if aU != 0 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aW
	if aW != 0 {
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
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aY
	if aY != 0 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aZ {
		goto H
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a0
	if a0 != 0 {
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
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto I
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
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
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	if a4 != 0 {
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
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+160))
	m.T0[bf].(func(*base.Module, int32))(m, l0)
	a = m.M
L:
	return
}
func Fn5748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, R, a1, w, S, E, T, F, U, a2, a3, G, V, H, W int32
	var x, a4, a5, a6, a7, a8, X, I, J, Y, a9, Z, aa, K, k, l int32
	var ba, bb, bc, bd, ab, ac, be, n, bf, L, bg, p, ad, ae, bh, bi int32
	var bj, af, f, bk, ag, bl, ah, bm, bn, c, ai, aj, ak, bo, N, bp int32
	var q, al, am, bq, br, bs, an, d, bt, bu, O, P, ao, ap, aq, ar int32
	var g, e, as, at, Q, bv, bw, i, au, y, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, bx, by, aG, aH, aI, aJ, aK, o, j, aL, aM int32
	var aN, r, s, aO, aP, h, aQ, t, z, aR, aS, A, aT, aU, u, B int32
	var bz, bA, bB, C, aV, aW, D, aX, aY, aZ, v int32
	var bC int64
	_, _ = a6, bB
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bC = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto k
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto l
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 66301
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21106
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+104387, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aZ = m.G1
	Fn5516(m, aZ+66261, 1070, aZ+2659)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 66301
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21106
	bz = m.G13
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, B+104387, b+32)
	a = m.M
	goto c
D:
	u = k + 2
	goto b
E:
	u = k + 3
	goto b
f:
	ac = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[146])))
	L = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[147])))
	bg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bf, L, bg)
	a = m.M
	if p == 0 {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		f = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	f = p
m:
	bk = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[148])))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ah == 0 {
		goto G
	}
	bm = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	c = bm
H:
	if c != 0 {
		goto I
	}
	o = 0
	j = f
g:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	aN = 1074
	if o == 0 {
		h = aN
		goto a
	}
	r = o
	s = aN
o:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		h = s
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = s
a:
	aQ = m.G1
	Fn5516(m, aQ+66261, h, aQ+2659)
	a = m.M
	t = 0
J:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		v = t
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		v = t
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		v = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = t
	goto e
p:
	X = (2 - l2) & 3
	if X == 0 {
		K = l2
		goto K
	}
	I = l2
	J = b + 56 + l2<<2
	Y = X
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a9 == 0 {
		u = I
		goto b
	}
	Z = I + 1
	aa = Y + -1
	if aa != 0 {
		I = Z
		J = J + 4
		Y = aa
		goto L
	}
	K = Z
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = K
	l = b + 56 + K<<2
M:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if ba == 0 {
		u = k
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bb != 0 {
		goto N
	}
	u = k + 1
	goto b
A:
	a7 = m.G1
	a8 = Fn5653(m, l3, S, b+64, b+56, l2, w, a7+66301)
	a = m.M
	if a8 < 0 {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	a2 = m.G1
	a3 = Fn5653(m, l3, S, b+64, b+56, l2, w, a2+66301)
	a = m.M
	if a3 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto l
N:
	bc = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bc == 0 {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bd == 0 {
		goto E
	}
	ab = k + 4
	if ab != 2 {
		k = ab
		l = l + 16
		goto M
	}
	goto f
F:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto q
	}
	bh = m.G17
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ae, bi)
	a = m.M
	if bj != 0 {
		goto S
	}
	h = 1074
	goto a
q:
	af = Fn5519(m, L)
	a = m.M
	if af != 0 {
		f = af
		goto m
	}
	h = 1074
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
G:
	bn = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	c = bn
	goto H
I:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ak = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[146])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[149])))
	bp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bo, N, bp)
	a = m.M
	if q == 0 {
		goto T
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		d = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al + 1
	d = q
s:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G22
	if bt == bu {
		goto U
	}
	g = c
	e = 0
	as = b + 64 | 4
	at = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	Q = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	i = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[152])))
	if i == 0 {
		goto W
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = au + 1
X:
	y = m.Env.PyObject_Vectorcall(m, g, as, at, i)
	a = m.M
	if e == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if y != 0 {
		goto Y
	}
	h = 1074
	goto a
T:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto w
	}
	bq = m.G17
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, am, br)
	a = m.M
	if bs != 0 {
		goto Z
	}
	r = c
	s = 1076
	goto o
w:
	an = Fn5519(m, N)
	a = m.M
	if an != 0 {
		d = an
		goto s
	}
	r = c
	s = 1076
	goto o
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
U:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
aa:
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	g = O
	e = P
	as = b + 64
	at = 3
	goto V
W:
	if e == 0 {
		o = g
		j = d
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		o = g
		j = d
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		o = g
		j = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = g
	j = d
	goto g
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aG = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if aG != 0 {
		t = aG
		goto J
	}
	h = 1079
	goto a
}
func Fn5749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, R, a1, w, S, E, T, F, U, a2, a3, G, V, H, W int32
	var x, a4, a5, a6, a7, a8, X, I, J, Y, a9, Z, aa, K, k, l int32
	var ba, bb, bc, bd, ab, ac, be, n, bf, L, bg, p, ad, ae, bh, bi int32
	var bj, af, f, bk, ag, bl, ah, bm, bn, c, ai, aj, ak, bo, N, bp int32
	var q, al, am, bq, br, bs, an, d, bt, bu, O, P, ao, ap, aq, ar int32
	var g, e, as, at, Q, bv, bw, i, au, y, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, bx, by, aG, aH, aI, aJ, aK, o, j, aL, aM int32
	var aN, r, s, aO, aP, h, aQ, t, z, aR, aS, A, aT, aU, u, B int32
	var bz, bA, bB, C, aV, aW, D, aX, aY, aZ, v int32
	var bC int64
	_, _ = a6, bB
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bC = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto k
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto l
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 69068
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21106
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+104387, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aZ = m.G1
	Fn5516(m, aZ+69028, 1081, aZ+2659)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 69068
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21106
	bz = m.G13
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, B+104387, b+32)
	a = m.M
	goto c
D:
	u = k + 2
	goto b
E:
	u = k + 3
	goto b
f:
	ac = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[146])))
	L = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[147])))
	bg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bf, L, bg)
	a = m.M
	if p == 0 {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		f = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	f = p
m:
	bk = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[148])))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ah == 0 {
		goto G
	}
	bm = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	c = bm
H:
	if c != 0 {
		goto I
	}
	o = 0
	j = f
g:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	aN = 1085
	if o == 0 {
		h = aN
		goto a
	}
	r = o
	s = aN
o:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		h = s
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = s
a:
	aQ = m.G1
	Fn5516(m, aQ+69028, h, aQ+2659)
	a = m.M
	t = 0
J:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		v = t
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		v = t
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		v = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = t
	goto e
p:
	X = (2 - l2) & 3
	if X == 0 {
		K = l2
		goto K
	}
	I = l2
	J = b + 56 + l2<<2
	Y = X
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a9 == 0 {
		u = I
		goto b
	}
	Z = I + 1
	aa = Y + -1
	if aa != 0 {
		I = Z
		J = J + 4
		Y = aa
		goto L
	}
	K = Z
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = K
	l = b + 56 + K<<2
M:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if ba == 0 {
		u = k
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bb != 0 {
		goto N
	}
	u = k + 1
	goto b
A:
	a7 = m.G1
	a8 = Fn5653(m, l3, S, b+64, b+56, l2, w, a7+69068)
	a = m.M
	if a8 < 0 {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	a2 = m.G1
	a3 = Fn5653(m, l3, S, b+64, b+56, l2, w, a2+69068)
	a = m.M
	if a3 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto l
N:
	bc = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bc == 0 {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bd == 0 {
		goto E
	}
	ab = k + 4
	if ab != 2 {
		k = ab
		l = l + 16
		goto M
	}
	goto f
F:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto q
	}
	bh = m.G17
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ae, bi)
	a = m.M
	if bj != 0 {
		goto S
	}
	h = 1085
	goto a
q:
	af = Fn5519(m, L)
	a = m.M
	if af != 0 {
		f = af
		goto m
	}
	h = 1085
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
G:
	bn = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	c = bn
	goto H
I:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ak = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[146])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[149])))
	bp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bo, N, bp)
	a = m.M
	if q == 0 {
		goto T
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		d = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al + 1
	d = q
s:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G22
	if bt == bu {
		goto U
	}
	g = c
	e = 0
	as = b + 64 | 4
	at = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	Q = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	i = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[152])))
	if i == 0 {
		goto W
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = au + 1
X:
	y = m.Env.PyObject_Vectorcall(m, g, as, at, i)
	a = m.M
	if e == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if y != 0 {
		goto Y
	}
	h = 1085
	goto a
T:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto w
	}
	bq = m.G17
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, am, br)
	a = m.M
	if bs != 0 {
		goto Z
	}
	r = c
	s = 1087
	goto o
w:
	an = Fn5519(m, N)
	a = m.M
	if an != 0 {
		d = an
		goto s
	}
	r = c
	s = 1087
	goto o
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
U:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
aa:
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	g = O
	e = P
	as = b + 64
	at = 3
	goto V
W:
	if e == 0 {
		o = g
		j = d
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		o = g
		j = d
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		o = g
		j = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = g
	j = d
	goto g
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aG = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if aG != 0 {
		t = aG
		goto J
	}
	h = 1090
	goto a
}
func Fn6027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aS, b, R, r, S, B, T, C, U, D, V, aT, aU, E, W int32
	var F, X, G, Y, s, aV, aW, aX, aY, aZ, Z, aa, H, I, a0, J int32
	var K, i, j, a1, a2, a3, a4, ab, e, d, ac, a5, a6, ad, a7, a8 int32
	var a9, c, ba, l, bb, bc, L, bd, be, bf, bg, f, bh, bi, bj, bk int32
	var bl, N, ae, af, n, ag, ah, ai, bm, bn, aj, bo, ak, al, am, an int32
	var ao, ap, aq, g, ar, bp, bq, O, P, as, at, au, av, k, o, aw int32
	var ax, t, ay, az, aA, aB, aC, aD, aE, h, u, aF, aG, v, aH, aI int32
	var w, aJ, aK, p, x, br, bs, bt, y, aL, aM, z, aN, aO, A, aP int32
	var aQ, aR, q int32
	var bu, bv int64
	_, _ = aX, bt
	Q = 0
	aS = m.G0
	b = aS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == Q {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto o
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21106
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+104387, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	aR = m.G1
	Fn5905(m, aR+88811, 376, aR+1278)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21106
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, x+104387, b+32)
	a = m.M
	goto b
D:
	p = j + 2
	goto a
E:
	p = j + 3
	goto a
F:
	p = l2 + I
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = m.G10
	a6 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[157])))
	if ac == a5 {
		goto G
	}
	a7 = m.G38
	if ac != a7 {
		goto H
	}
G:
	a8 = Fn5972(m, d, ad)
	a = m.M
	c = a8
I:
	if c == 0 {
		goto r
	}
	ba = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[158])))
	bb = m.G5
	if l != bb {
		goto J
	}
	bc = m.G5
	if c != bc {
		goto f
	}
	n = 1
g:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if n == 0 {
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G10
	bn = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[159])))
	if ai == bm {
		goto L
	}
	bo = m.G38
	if ai != bo {
		goto M
	}
L:
	ak = Fn5972(m, d, aj)
	a = m.M
	if ak != 0 {
		g = ak
		goto h
	}
r:
	aq = m.G1
	Fn5905(m, aq+88811, 382, aq+1278)
	a = m.M
N:
	h = 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		q = h
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		q = h
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		q = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = h
	goto d
t:
	Z = 3
	aa = l2 & Z
	if aa == Z {
		K = l2
		goto O
	}
	H = b + 80 + l2<<2
	I = 0
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a0 == 0 {
		goto F
	}
	J = I + 1
	if aa^J != 3 {
		H = H + 4
		I = J
		goto P
	}
	K = l2 + J
O:
	if uint32(l2) < 3 {
		goto e
	}
	i = b + 80 + K<<2
	j = K
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a1 == 0 {
		p = j
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a2 != 0 {
		goto R
	}
	p = j + 1
	goto a
A:
	aY = m.G1
	aZ = Fn5962(m, l3, S, b+64, b+80, l2, r, aY+89259)
	a = m.M
	if aZ < 0 {
		goto b
	}
	goto t
o:
	if l2 != 3 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aT = m.G1
	aU = Fn5962(m, l3, S, b+64, b+80, l2, r, aT+89259)
	a = m.M
	if aU < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto t
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto p
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto q
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a3 == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a4 == 0 {
		goto E
	}
	ab = j + 4
	if ab != 3 {
		i = i + 16
		j = ab
		goto Q
	}
	goto e
H:
	a9 = m.Env.PyObject_GetItem(m, d, ad)
	a = m.M
	c = a9
	goto I
h:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
Y:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = m.G22
	if bp == bq {
		goto Z
	}
	k = 0
	o = e
	aw = b + 68
	ax = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	t = Fn5898(m, o, aw, ax)
	a = m.M
	if k == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if t != 0 {
		goto ab
	}
	aC = m.G1
	Fn5905(m, aC+88811, 383, aC+1278)
	a = m.M
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		h = t
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		h = t
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = t
	goto k
M:
	ap = m.Env.PyObject_GetItem(m, d, aj)
	a = m.M
	if ap != 0 {
		g = ap
		goto h
	}
	goto r
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ao = m.G1
	Fn5905(m, ao+88811, 382, ao+1278)
	a = m.M
	goto N
f:
	f = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if f == 0 {
		goto v
	}
	bh = m.G12
	if f == bh {
		goto x
	}
	bi = m.G11
	if f == bi {
		goto x
	}
	bj = m.G5
	if f != bj {
		goto ac
	}
x:
	bk = m.G12
	N = base.B2i32(f == bk)
ad:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if N < 0 {
		goto v
	}
	n = N
	goto g
J:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G23
	if L == bd {
		goto f
	}
	be = m.G24
	if L != be {
		goto ae
	}
	if c != l {
		goto f
	}
	n = 1
	goto g
ae:
	bf = m.G25
	if L != bf {
		goto f
	}
	if c == l {
		n = 1
		goto g
	}
	bg = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(bg != 0)
	goto g
ac:
	bl = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	N = bl
	goto ad
K:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		g = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
	g = d
	goto h
Z:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = as + 1
af:
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
ag:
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
	k = P
	o = O
	aw = b + 64
	ax = 2
	goto aa
}
func Fn6049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aS, b, R, r, S, B, T, C, U, D, V, aT, aU, E, W int32
	var F, X, G, Y, s, aV, aW, aX, aY, aZ, Z, aa, H, I, a0, J int32
	var K, i, j, a1, a2, a3, a4, ab, e, d, ac, a5, a6, ad, a7, a8 int32
	var a9, c, ba, l, bb, bc, L, bd, be, bf, bg, f, bh, bi, bj, bk int32
	var bl, N, ae, af, n, ag, ah, ai, bm, bn, aj, bo, ak, al, am, an int32
	var ao, ap, aq, g, ar, bp, bq, O, P, as, at, au, av, k, o, aw int32
	var ax, t, ay, az, aA, aB, aC, aD, aE, h, u, aF, aG, v, aH, aI int32
	var w, aJ, aK, p, x, br, bs, bt, y, aL, aM, z, aN, aO, A, aP int32
	var aQ, aR, q int32
	var bu, bv int64
	_, _ = aX, bt
	Q = 0
	aS = m.G0
	b = aS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == Q {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto o
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21106
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+104387, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	aR = m.G1
	Fn5905(m, aR+88746, 594, aR+1278)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21106
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, x+104387, b+32)
	a = m.M
	goto b
D:
	p = j + 2
	goto a
E:
	p = j + 3
	goto a
F:
	p = l2 + I
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = m.G10
	a6 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[157])))
	if ac == a5 {
		goto G
	}
	a7 = m.G38
	if ac != a7 {
		goto H
	}
G:
	a8 = Fn5972(m, d, ad)
	a = m.M
	c = a8
I:
	if c == 0 {
		goto r
	}
	ba = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[158])))
	bb = m.G5
	if l != bb {
		goto J
	}
	bc = m.G5
	if c != bc {
		goto f
	}
	n = 1
g:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if n == 0 {
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G10
	bn = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[159])))
	if ai == bm {
		goto L
	}
	bo = m.G38
	if ai != bo {
		goto M
	}
L:
	ak = Fn5972(m, d, aj)
	a = m.M
	if ak != 0 {
		g = ak
		goto h
	}
r:
	aq = m.G1
	Fn5905(m, aq+88746, 600, aq+1278)
	a = m.M
N:
	h = 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		q = h
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		q = h
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		q = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = h
	goto d
t:
	Z = 3
	aa = l2 & Z
	if aa == Z {
		K = l2
		goto O
	}
	H = b + 80 + l2<<2
	I = 0
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a0 == 0 {
		goto F
	}
	J = I + 1
	if aa^J != 3 {
		H = H + 4
		I = J
		goto P
	}
	K = l2 + J
O:
	if uint32(l2) < 3 {
		goto e
	}
	i = b + 80 + K<<2
	j = K
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a1 == 0 {
		p = j
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a2 != 0 {
		goto R
	}
	p = j + 1
	goto a
A:
	aY = m.G1
	aZ = Fn5962(m, l3, S, b+64, b+80, l2, r, aY+89259)
	a = m.M
	if aZ < 0 {
		goto b
	}
	goto t
o:
	if l2 != 3 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aT = m.G1
	aU = Fn5962(m, l3, S, b+64, b+80, l2, r, aT+89259)
	a = m.M
	if aU < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto t
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto p
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto q
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a3 == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a4 == 0 {
		goto E
	}
	ab = j + 4
	if ab != 3 {
		i = i + 16
		j = ab
		goto Q
	}
	goto e
H:
	a9 = m.Env.PyObject_GetItem(m, d, ad)
	a = m.M
	c = a9
	goto I
h:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
Y:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = m.G22
	if bp == bq {
		goto Z
	}
	k = 0
	o = e
	aw = b + 68
	ax = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	t = Fn5898(m, o, aw, ax)
	a = m.M
	if k == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if t != 0 {
		goto ab
	}
	aC = m.G1
	Fn5905(m, aC+88746, 601, aC+1278)
	a = m.M
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		h = t
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		h = t
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = t
	goto k
M:
	ap = m.Env.PyObject_GetItem(m, d, aj)
	a = m.M
	if ap != 0 {
		g = ap
		goto h
	}
	goto r
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ao = m.G1
	Fn5905(m, ao+88746, 600, ao+1278)
	a = m.M
	goto N
f:
	f = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if f == 0 {
		goto v
	}
	bh = m.G12
	if f == bh {
		goto x
	}
	bi = m.G11
	if f == bi {
		goto x
	}
	bj = m.G5
	if f != bj {
		goto ac
	}
x:
	bk = m.G12
	N = base.B2i32(f == bk)
ad:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if N < 0 {
		goto v
	}
	n = N
	goto g
J:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G23
	if L == bd {
		goto f
	}
	be = m.G24
	if L != be {
		goto ae
	}
	if c != l {
		goto f
	}
	n = 1
	goto g
ae:
	bf = m.G25
	if L != bf {
		goto f
	}
	if c == l {
		n = 1
		goto g
	}
	bg = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(bg != 0)
	goto g
ac:
	bl = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	N = bl
	goto ad
K:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		g = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
	g = d
	goto h
Z:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = as + 1
af:
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
ag:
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
	k = P
	o = O
	aw = b + 64
	ax = 2
	goto aa
}
func Fn6160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, e, aN, A, B, J, C, K, aO, aP, L, aQ, N, aR, O int32
	var g, aS, aT, P, aU, aV, aW, aX, Q, aY, aZ, a0, a1, R, a2, a3 int32
	var a4, a5, S, a6, a7, a8, a9, T, ba, bb, bc, D, bd, E, U, F int32
	var V, be, c, bf, W, X, bg, Y, bh, bi, Z, G, bj, bk, aa, h int32
	var bl, bm, bn, bo, bp, H, bq, br, ab, bs, bt, I, bu, bv, ac, d int32
	var bw, ad, bx, i, ae, af, j, ag, ah, ai, aj, k, ak, al, l, am int32
	var an, n, ao, ap, o, aq, ar, by, p, as, bz, at, bA, bB, au, q int32
	var bC, bD, bE, r, av, aw, s, ax, ay, t, az, aA, u, aB, aC, v int32
	var aD, aE, w, aF, aG, x, aH, aI, y, aJ, aK, aL, f int32
	var z, bF, bG, bH, bI int64
	_, _ = bn, bE
	aM = m.G0
	b = aM - 144
	m.G0 = b
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	e = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	bF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto d
	}
	if A == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 33060
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, h+104387, b)
	a = m.M
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if t == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if u == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if y == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aL = m.G1
	Fn6105(m, aL+32961, 140, aL+2765)
	a = m.M
	f = 0
b:
	m.G0 = b + 144
	return f
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 33060
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21106
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, q+104387, b+32)
	a = m.M
	goto d
c:
	bw = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ad {
		goto A
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ad + 1
A:
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if i == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if j == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	k = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if k == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if l == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if n == 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	o = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if o == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	by = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if p == 0 {
		f = by
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	bz = m.G5
	if 1073741823 < as {
		f = bz
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	bA = m.G5
	if at != 0 {
		f = bA
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bB = m.G5
	f = bB
	goto b
w:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	if 1073741823 < H {
		goto B
	}
	br = m.G5
	ab = H + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = ab
	I = ab
C:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	if 1073741823 < I {
		goto D
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = I + 1
D:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ac
	d = ac
	goto c
x:
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	H = bp
	goto w
r:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	be = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(be)))
	if c < 1073741824 {
		goto G
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
H:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	bg = *(*int32)(unsafe.Add(a, uint32(X)))
	G = bg
I:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bj
	if 1073741823 < G {
		goto x
	}
	bk = m.G5
	aa = G + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = aa
	H = aa
	goto w
s:
	aO = m.G1
	aP = Fn6151(m, l3, l1+l2<<2, b+64, b+112, l2, A, aO+33060)
	a = m.M
	if aP < 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if L != 0 {
		g = L
		goto J
	}
	aQ = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < N {
		goto K
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = N + 1
K:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	g = O
J:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aS != 0 {
		goto L
	}
	aT = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < P {
		goto M
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = P + 1
M:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
L:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aW != 0 {
		goto N
	}
	aX = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < Q {
		goto O
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = Q + 1
O:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a0 != 0 {
		goto P
	}
	a1 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < R {
		goto Q
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = R + 1
Q:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a4 != 0 {
		goto R
	}
	a5 = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < S {
		goto S
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = S + 1
S:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a8 != 0 {
		goto T
	}
	a9 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < T {
		goto U
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = T + 1
U:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bb
T:
	if 1 < uint32(l2) {
		d = g
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bc == 0 {
		au = l2
		goto u
	}
	D = l2 + 1
	if D == 2 {
		d = g
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+112+D<<2)))
	if bd == 0 {
		au = D
		goto u
	}
	d = g
	goto c
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < K {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = K + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto s
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < J {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = J + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	goto t
X:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	if c < 1073741822 {
		goto Y
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	goto x
G:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	if c != 1073741823 {
		goto X
	}
	goto H
Y:
	bi = m.G5
	Z = c + 3
	*(*int32)(unsafe.Add(a, uint32(bi))) = Z
	G = Z
	goto I
B:
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	I = bt
	goto C
}
func Fn6529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a2, b, S, s, T, B, U, C, V, D, W, a3, a4, E, X int32
	var F, Y, G, Z, t, a5, a6, a7, a8, a9, aa, ab, H, I, ba, J int32
	var K, f, g, bb, bc, bd, be, ac, c, ad, ae, bf, L, bg, j, af int32
	var ag, bh, bi, bj, ah, d, bk, ai, bl, aj, bm, bn, e, ak, al, bo int32
	var bp, N, O, am, an, ao, ap, h, k, aq, ar, as, l, at, au, av int32
	var aw, bq, br, P, Q, ax, ay, az, aA, aB, n, i, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, o, aK, aL, aM, aN, aO, p, u, aP, aQ, v, aR int32
	var aS, w, aT, aU, q, x, bs, bt, bu, y, aV, aW, z, aX, aY, A int32
	var aZ, a0, a1, r int32
	var bv, bw int64
	_, _ = a7, bu
	R = 0
	a2 = m.G0
	b = a2 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == R {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto n
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21106
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+104387, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a1 = m.G1
	Fn6406(m, a1+88985, 1025, a1+1553)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21106
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+104387, b+32)
	a = m.M
	goto b
D:
	q = g + 2
	goto a
E:
	q = g + 3
	goto a
F:
	q = l2 + I
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
G:
	ae = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[167])))
	L = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[168])))
	bg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bf, L, bg)
	a = m.M
	if j == 0 {
		goto H
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		d = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = af + 1
	d = j
q:
	bk = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[169])))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if aj == 0 {
		goto I
	}
	bm = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	e = bm
J:
	if e == 0 {
		o = d
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = m.G22
	if bo == bp {
		goto K
	}
	h = 0
	k = e
	aq = b + 68
	ar = -2147483648
L:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	l = Fn6392(m, k, aq, ar)
	a = m.M
	if h == as {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if l == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G22
	if bq == br {
		goto M
	}
	aB = b + 68
	n = c
	i = 0
	aC = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aD = Fn6392(m, n, aB, aC)
	a = m.M
	if i == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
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
	if aD != 0 {
		p = aD
		goto O
	}
f:
	aO = m.G1
	Fn6406(m, aO+88985, 1027, aO+1553)
	a = m.M
	p = 0
O:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		r = p
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		r = p
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		r = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = p
	goto d
w:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		K = l2
		goto P
	}
	H = b + 80 + l2<<2
	I = 0
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == 0 {
		goto F
	}
	J = I + 1
	if ab^J != 3 {
		H = H + 4
		I = J
		goto Q
	}
	K = l2 + J
P:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + K<<2
	g = K
R:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if bb == 0 {
		q = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bc != 0 {
		goto S
	}
	q = g + 1
	goto a
A:
	a8 = m.G1
	a9 = Fn6510(m, l3, T, b+64, b+80, l2, s, a8+89259)
	a = m.M
	if a9 < 0 {
		goto b
	}
	goto w
n:
	if l2 != 3 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	a3 = m.G1
	a4 = Fn6510(m, l3, T, b+64, b+80, l2, s, a3+89259)
	a = m.M
	if a4 < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto w
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto o
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto p
S:
	bd = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bd == 0 {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if be == 0 {
		goto E
	}
	ac = g + 4
	if ac != 3 {
		f = f + 16
		g = ac
		goto R
	}
	goto e
r:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if o == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
j:
	o = 0
	goto r
H:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto Z
	}
	bh = m.G17
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ag, bi)
	a = m.M
	if bj == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ah = Fn6409(m, L)
	a = m.M
	if ah == 0 {
		goto j
	}
	d = ah
	goto q
I:
	bn = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	e = bn
	goto J
K:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto y
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	h = O
	k = N
	aq = b + 64
	ar = 1
	goto L
M:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ay + 1
ad:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aB = b + 64
	n = P
	i = Q
	aC = 2
	goto N
}
func Fn6545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, b, Q, a0, r, R, E, S, F, T, a1, a2, G, U, H, V int32
	var s, a3, a4, a5, a6, a7, W, I, J, X, a8, Y, Z, K, i, j int32
	var a9, ba, bb, bc, aa, c, ab, ac, bd, be, f, ad, ae, bf, bg, bh int32
	var bi, af, ag, ah, ai, bj, bk, k, bl, bm, n, aj, ak, al, am, bn int32
	var an, bo, ao, bp, bq, e, ap, aq, ar, br, bs, g, as, L, at, au int32
	var av, bt, bu, bv, bw, aw, ax, ay, az, aA, aB, bx, by, l, bz, bA int32
	var o, aC, aD, aE, aF, aG, aH, aI, aJ, t, u, aK, aL, v, w, aM int32
	var aN, d, aO, x, y, aP, aQ, N, bB, O, z, P, aR, h, A, aS int32
	var aT, p, B, bC, bD, bE, C, aU, aV, D, aW, aX, aY, q int32
	var bF int64
	_, _ = a5, bE
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	bF = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto k
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto l
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 4210
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21106
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, s+104387, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	aY = m.G1
	Fn6406(m, aY+4186, 1338, aY+1553)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 4210
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21106
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, B+104387, b+32)
	a = m.M
	goto c
A:
	p = i + 2
	goto b
B:
	p = i + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
C:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, be, b+56, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if f != 0 {
		goto D
	}
	d = 1340
a:
	aO = m.G1
	Fn6406(m, aO+4186, d, aO+1553)
	a = m.M
	N = c
E:
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	O = N
	z = 0
	P = bB
F:
	if 1073741823 < P {
		h = z
		goto g
	}
	aR = P + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aR
	if aR != 0 {
		h = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = z
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		q = h
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		q = h
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = h
	goto e
n:
	W = (2 - l2) & 3
	if W == 0 {
		K = l2
		goto G
	}
	I = l2
	J = b + 72 + l2<<2
	X = W
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a8 == 0 {
		p = I
		goto b
	}
	Y = I + 1
	Z = X + -1
	if Z != 0 {
		I = Y
		J = J + 4
		X = Z
		goto H
	}
	K = Y
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = K
	j = b + 72 + K<<2
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9 == 0 {
		p = i
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ba != 0 {
		goto J
	}
	p = i + 1
	goto b
x:
	a6 = m.G1
	a7 = Fn6510(m, l3, R, b+56, b+72, l2, r, a6+4210)
	a = m.M
	if a7 < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a1 = m.G1
	a2 = Fn6510(m, l3, R, b+56, b+72, l2, r, a1+4210)
	a = m.M
	if a2 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto l
J:
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bb == 0 {
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bc == 0 {
		goto B
	}
	aa = i + 4
	if aa != 2 {
		i = aa
		j = j + 16
		goto I
	}
	goto f
h:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6406(m, aP+4186, x, aP+1553)
	a = m.M
	if aQ != 0 {
		N = aQ
		goto E
	}
	h = 0
	goto g
D:
	bf = m.G12
	if f == bf {
		goto o
	}
	bg = m.G11
	if f == bg {
		goto o
	}
	bh = m.G5
	if f != bh {
		goto O
	}
o:
	bi = m.G12
	ag = base.B2i32(f == bi)
P:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if ag == 0 {
		goto Q
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[173])))
	k = Fn6391(m, bk)
	a = m.M
	if k != 0 {
		goto R
	}
	d = 1341
	goto a
q:
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		d = v
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN == 0 {
		x = v
		y = w
		goto h
	}
	d = v
	goto a
O:
	af = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= af {
		ag = af
		goto P
	}
	v = 1340
	w = f
	goto q
r:
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		d = t
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		d = t
		goto a
	}
	x = t
	y = u
	goto h
s:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if az != 0 {
		goto S
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[173])))
	l = Fn6391(m, by)
	a = m.M
	if l != 0 {
		goto T
	}
	d = 1343
	goto a
U:
	ax = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	ay = 1341
	if ax != 0 {
		d = ay
		goto a
	}
	x = ay
	y = n
	goto h
Q:
	bn = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[174])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ao == 0 {
		goto V
	}
	bp = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	e = bp
W:
	ap = 1342
	if e == 0 {
		d = ap
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
X:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	g = m.Env.PyObject_VectorcallMethod(m, bs, b+56, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto j
	}
	L = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		au = L
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto j
	}
	au = at
Y:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if g == 0 {
		d = ap
		goto a
	}
	bt = m.G12
	if g == bt {
		goto u
	}
	bu = m.G11
	if g == bu {
		goto u
	}
	bv = m.G5
	if g != bv {
		goto Z
	}
u:
	bw = m.G12
	az = base.B2i32(g == bw)
	goto s
R:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[175])))
	n = Fn6404(m, k, bm, 0)
	a = m.M
	if n == 0 {
		v = 1341
		w = k
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto v
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	al = 0
	Fn6447(m, n, al, al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if am <= 1073741823 {
		goto U
	}
	d = 1341
	goto a
V:
	bq = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	e = bq
	goto W
Z:
	aw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aw {
		az = aw
		goto s
	}
	t = 1342
	u = g
	goto r
S:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI <= 1073741823 {
		goto aa
	}
	h = c
	goto g
T:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[176])))
	o = Fn6404(m, l, bA, 0)
	a = m.M
	if o == 0 {
		t = 1343
		u = l
		goto r
	}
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
	aE = 0
	Fn6447(m, o, aE, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(aF <= 1073741823) {
		d = 1343
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	aH = 1343
	if aG != 0 {
		d = aH
		goto a
	}
	x = aH
	y = o
	goto h
aa:
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	O = c
	z = c
	P = aJ
	goto F
}
func Fn6588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bf, b, bg, U, V, ak, bh, bi, k, D, bj, bk, bl, E, al int32
	var i, am, F, bm, bn, an, bo, W, c, bp, ao, bq, ap, br, G, bs int32
	var bt, bu, aq, ar, bv, d, X, bw, as, at, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, H, bI, Y, I, au, f, av, bJ, bK, aw, ax int32
	var ay, az, bL, v, Z, aA, aB, q, bM, J, bN, aa, bO, aC, aD, bP int32
	var bQ, g, bR, aE, bS, aF, bT, bU, e, aG, ab, ac, bV, aH, aI, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, K, b7, L, ad, aJ, h int32
	var aK, aL, b8, b9, ca, ae, af, ag, ah, aM, N, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, w, r, x, y, z, A, a1 int32
	var a2, O, P, Q, R, S, a3, a4, l, n, o, p, a5, a6, a7, a8 int32
	var s, B, a9, ai, t, u, ba, bb, j, T, bc, bd, be, C int32
	var cb int64
	_, _ = bl, bu
	aj = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	bg = m.G1
	cb = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == aj {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto a
	}
	if U == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 57067
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 104795
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, G+104387, b)
	a = m.M
a:
	be = m.G1
	Fn6406(m, be+57034, 1997, be+1553)
	a = m.M
	C = 0
d:
	m.G0 = b + 80
	return C
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		C = j
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		C = j
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		C = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	C = j
	goto d
e:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		j = t
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		j = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = t
	goto b
c:
	a9 = m.G1
	Fn6406(m, a9+57034, B, a9+1553)
	a = m.M
	ai = 0
	if s == ai {
		j = ai
		goto b
	}
	t = ai
	u = s
	goto e
f:
	if p == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if n == 0 {
		s = l
		B = o
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		s = l
		B = o
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		s = l
		B = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = l
	B = o
	goto c
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a3 {
		l = O
		n = P
		o = R
		p = S
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a4
	if a4 != 0 {
		l = O
		n = P
		o = R
		p = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = O
	n = P
	o = R
	p = S
	goto f
g:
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
	if y == 0 {
		l = w
		n = x
		o = z
		p = A
		goto f
	}
	O = w
	P = x
	Q = y
	R = z
	S = A
	goto o
q:
	a0 = 0
	w = aW
	r = aX
	x = aY
	y = a0
	z = aZ
	A = a0
	goto g
r:
	aV = 0
	O = c
	P = aV
	Q = f
	R = 2005
	S = aV
	goto o
s:
	j = 0
	goto b
t:
	aU = m.G1
	Fn6406(m, aU+57034, 2004, aU+1553)
	a = m.M
	goto s
F:
	if W == 0 {
		goto G
	}
	aW = an
	aX = W
	aY = 0
	aZ = 2004
	goto q
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto H
	}
	s = c
	B = 2005
	goto c
I:
	bv = m.Env.PyObject_GetAttr(m, i, ao)
	a = m.M
	d = bv
	goto u
J:
	if k == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	am = m.Env.PyObject_Size(m, i)
	a = m.M
	if am == -1 {
		goto t
	}
	F = m.Env.PyLong_FromSsize_t(m, am+-10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	if F == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bn = m.G24
	if bm == bn {
		c = F
		goto K
	}
	an = 0
	bo = Fn6589(m, b+76)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bo < an {
		goto F
	}
	c = W
K:
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[178])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ap == 0 {
		goto I
	}
	br = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, i, ao)
	a = m.M
	d = br
	goto u
m:
	if l2 != 1 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	i = E
	goto j
n:
	bh = m.G1
	bi = Fn6510(m, l3, l1+l2<<2, b+64, b+60, l2, U, bh+57067)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bi < 0 {
		goto J
	}
	if l2 != 0 {
		i = k
		goto j
	}
	if k != 0 {
		i = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 57067
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 104795
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, D+104387, b+32)
	a = m.M
	goto a
D:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto n
H:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G25
	if X != bw {
		goto N
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= 1073741823 {
		goto O
	}
	f = d
k:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+87)))
	if bK&1 == av {
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = int32(uint32(aw) >> 3)
	switch ax {
	case 0:
		J = ax
		goto v
	case 1:
		goto Q
	default:
	}
	bL = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	q = bL
h:
	if q != -1 {
		J = q
		goto v
	}
R:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM != 0 {
		goto r
	}
	J = -1
v:
	bN = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[179])))
	bO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bO)+52))
	if aC == 0 {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if aD == 0 {
		goto w
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, aa, J)
	a = m.M
	g = bP
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	if g == 0 {
		goto r
	}
	bR = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[180])))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aF == 0 {
		goto T
	}
	bT = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, i, aE)
	a = m.M
	e = bT
U:
	aG = 0
	ab = 2005
	if e != 0 {
		goto V
	}
	w = c
	r = g
	x = 0
	y = f
	z = ab
	A = aG
	goto g
x:
	if 1073741823 < Y {
		f = I
		goto k
	}
	au = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		f = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = I
	goto k
N:
	bx = m.G24
	if X != bx {
		goto W
	}
	by = m.G24
	bz = *(*int32)(unsafe.Add(a, uint32(by)+44))
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = bA
y:
	if H != 0 {
		goto X
	}
	aW = c
	aX = d
	aY = 0
	aZ = 2005
	goto q
O:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	Y = at
	I = d
	goto x
W:
	bB = m.G23
	if X == bB {
		bC = m.G23
		bD = *(*int32)(unsafe.Add(a, uint32(bC)+44))
		bE = m.T0[bD].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		H = bE
		goto y
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[181])))
	bH = m.Env.PyObject_Format(m, d, bG)
	a = m.M
	H = bH
	goto y
X:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = bI
	I = H
	goto x
P:
	v = m.Env.PyNumber_Index(m, c)
	a = m.M
	if v == 0 {
		goto R
	}
	Z = Fn6515(m, v)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		q = Z
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		q = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = Z
	goto h
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aw&2 != 0 {
		goto Y
	}
	az = ay
Z:
	q = az
	goto h
Y:
	az = 0 - ay
	goto Z
w:
	bQ = Fn6590(m, aa, J)
	a = m.M
	g = bQ
	goto S
T:
	bU = m.Env.PyObject_GetAttr(m, i, aE)
	a = m.M
	e = bU
	goto U
V:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = m.G25
	if ac != bV {
		goto aa
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH <= 1073741823 {
		goto ab
	}
	h = e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = 25
	af = 31
	ag = 2
	ah = 7
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	N = Fn6531(m, b+64, 3, b8+b9+ca, aL<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aL)>>(uint(ag)%32))&ah|(aK<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aK)>>(uint(ag)%32))&ah)|(aM<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aM)>>(uint(ag)%32))&ah))
	a = m.M
	if N == 0 {
		w = c
		r = g
		x = h
		y = f
		z = ab
		A = aG
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		t = N
		u = c
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		t = N
		u = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = N
	u = c
	goto e
B:
	if 1073741823 < ad {
		h = L
		goto l
	}
	aJ = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		h = L
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = L
	goto l
aa:
	bW = m.G24
	if ac != bW {
		goto ac
	}
	bX = m.G24
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	K = bZ
C:
	if K != 0 {
		goto ad
	}
	w = c
	r = g
	x = 0
	y = f
	z = ab
	A = e
	goto g
ab:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	L = e
	ad = aI
	goto B
ac:
	b0 = m.G23
	if ac == b0 {
		b1 = m.G23
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
		b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		K = b3
		goto C
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[181])))
	b6 = m.Env.PyObject_Format(m, e, b5)
	a = m.M
	K = b6
	goto C
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	L = K
	ad = b7
	goto B
G:
	aT = m.G1
	Fn6406(m, aT+57034, 2004, aT+1553)
	a = m.M
	goto s
}
func Fn6974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, P int32
	var Q, al, am, an, ao, e, c, ap, aq, bm, f, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH, r int32
	var aI, aJ, s, aK, aL, t, aM, aN, j, u, bn, bo, bp, v, aO, aP int32
	var w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bq, br, bs int64
	_, _, _ = a5, bf, bp
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 94623
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 21106
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+104387, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	Fn6807(m, aY+94376, 306, aY+839)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 94623
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 21106
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, u+104387, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 32053
	bd = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+50000, b)
	a = m.M
f:
	aD = m.G1
	Fn6807(m, aD+94376, 306, aD+839)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	L = b + 112 + l2<<2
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
	g = b + 112 + O<<2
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
	a7 = Fn6927(m, l3, S, b+80, b+112, l2, l, a6+94623)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn6927(m, l3, S, b+80, b+112, l2, l, a1+94623)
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
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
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
	bh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G22
	if bk == bl {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bm = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[185])))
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
	ap = b + 80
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
func Fn6975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, P int32
	var Q, al, am, an, ao, e, c, ap, aq, bm, f, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH, r int32
	var aI, aJ, s, aK, aL, t, aM, aN, j, u, bn, bo, bp, v, aO, aP int32
	var w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bq, br, bs int64
	_, _, _ = a5, bf, bp
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 93960
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 21106
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+104387, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	Fn6807(m, aY+93788, 308, aY+839)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 93960
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 21106
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, u+104387, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 32053
	bd = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+50000, b)
	a = m.M
f:
	aD = m.G1
	Fn6807(m, aD+93788, 308, aD+839)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	L = b + 112 + l2<<2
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
	g = b + 112 + O<<2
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
	a7 = Fn6927(m, l3, S, b+80, b+112, l2, l, a6+93960)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn6927(m, l3, S, b+80, b+112, l2, l, a1+93960)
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
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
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
	bh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G22
	if bk == bl {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bm = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[186])))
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
	ap = b + 80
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
func Fn6976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, P int32
	var Q, al, am, an, ao, e, c, ap, aq, bm, f, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH, r int32
	var aI, aJ, s, aK, aL, t, aM, aN, j, u, bn, bo, bp, v, aO, aP int32
	var w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bq, br, bs int64
	_, _, _ = a5, bf, bp
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 93417
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 21106
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+104387, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	Fn6807(m, aY+93245, 310, aY+839)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 93417
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 21106
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, u+104387, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 32053
	bd = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+50000, b)
	a = m.M
f:
	aD = m.G1
	Fn6807(m, aD+93245, 310, aD+839)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	L = b + 112 + l2<<2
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
	g = b + 112 + O<<2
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
	a7 = Fn6927(m, l3, S, b+80, b+112, l2, l, a6+93417)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn6927(m, l3, S, b+80, b+112, l2, l, a1+93417)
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
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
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
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G22
	if bk == bl {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bm = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[187])))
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
	ap = b + 80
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
func Fn6987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, P int32
	var Q, al, am, an, ao, e, c, ap, aq, bm, f, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH, r int32
	var aI, aJ, s, aK, aL, t, aM, aN, j, u, bn, bo, bp, v, aO, aP int32
	var w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bq, br, bs int64
	_, _, _ = a5, bf, bp
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 93779
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 21106
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+104387, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	Fn6807(m, aY+93665, 345, aY+839)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 93779
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 21106
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, u+104387, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 32053
	bd = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+50000, b)
	a = m.M
f:
	aD = m.G1
	Fn6807(m, aD+93665, 345, aD+839)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	L = b + 112 + l2<<2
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
	g = b + 112 + O<<2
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
	a7 = Fn6927(m, l3, S, b+80, b+112, l2, l, a6+93779)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn6927(m, l3, S, b+80, b+112, l2, l, a1+93779)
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
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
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
	bh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G22
	if bk == bl {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bm = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[188])))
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
	ap = b + 80
	aq = 2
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
func Fn6988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, P int32
	var Q, al, am, an, ao, e, c, ap, aq, bm, f, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH, r int32
	var aI, aJ, s, aK, aL, t, aM, aN, j, u, bn, bo, bp, v, aO, aP int32
	var w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bq, br, bs int64
	_, _, _ = a5, bf, bp
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 93236
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 21106
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+104387, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	Fn6807(m, aY+93122, 347, aY+839)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 93236
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 21106
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, u+104387, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 32053
	bd = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+50000, b)
	a = m.M
f:
	aD = m.G1
	Fn6807(m, aD+93122, 347, aD+839)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	L = b + 112 + l2<<2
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
	g = b + 112 + O<<2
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
	a7 = Fn6927(m, l3, S, b+80, b+112, l2, l, a6+93236)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn6927(m, l3, S, b+80, b+112, l2, l, a1+93236)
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
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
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
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G22
	if bk == bl {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bm = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[189])))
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
	ap = b + 80
	aq = 2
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
func Fn6989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, P int32
	var Q, al, am, an, ao, e, c, ap, aq, bm, f, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH, r int32
	var aI, aJ, s, aK, aL, t, aM, aN, j, u, bn, bo, bp, v, aO, aP int32
	var w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bq, br, bs int64
	_, _, _ = a5, bf, bp
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 92546
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 21106
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+104387, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	Fn6807(m, aY+92432, 349, aY+839)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 92546
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 21106
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, u+104387, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 32053
	bd = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+50000, b)
	a = m.M
f:
	aD = m.G1
	Fn6807(m, aD+92432, 349, aD+839)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	L = b + 112 + l2<<2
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
	g = b + 112 + O<<2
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
	a7 = Fn6927(m, l3, S, b+80, b+112, l2, l, a6+92546)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn6927(m, l3, S, b+80, b+112, l2, l, a1+92546)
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
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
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
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G22
	if bk == bl {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bm = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[190])))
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
	ap = b + 80
	aq = 2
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
func Fn7636(m *base.Module) int32 {
	a := m.M
	var V, b, w, d, p, W, X, Y, Z, aa, ab, x, l, ac, ad, y int32
	var ae, af, ag, ah, z, q, ai, aj, ak, al, am, an, A, h, ao, ap int32
	var aq, ar, as, at, au, av, B, i, aw, ax, ay, az, aA, aB, aC, aD int32
	var C, j, aE, aF, aG, aH, aI, aJ, aK, aL, D, r, aM, aN, aO, aP int32
	var aQ, aR, E, s, aS, aT, aU, aV, aW, F, n, aX, aY, G, aZ, a0 int32
	var a1, a2, H, e, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, I, k, bk, bl, bm, bn, bo, bp, bq, br, J int32
	var o, bs, bt, bu, bv, bw, bx, K, c, by, bz, bA, bB, bC, bD, L int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, N int32
	var f, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var O, g, b8, b9, ca, cb, cc, cd, ce, cf, P, Q, R, u, S, v int32
	var T, U, t int32
	var cg, ch, ci, cj int64
	V = m.G0
	b = V - 144
	m.G0 = b
	w = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		t = w
		goto b
	}
	p = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[194])))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[195])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[196])))
	x = Fn7650(m, b+60, b+64, Z, aa, ab, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[197]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	ae = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[194])))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201])))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[202])))
	z = Fn7650(m, b+56, b+64, af, ag, ah, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203]))) = z
	if z == 0 {
		goto a
	}
	q = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[194])))
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[207])))
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[208])))
	A = Fn7650(m, b+52, b+64, al, am, an, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[209]))) = A
	if A == 0 {
		goto a
	}
	h = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	B = Fn7650(m, b+48, b+64, at, au, av, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215]))) = B
	if B == 0 {
		goto a
	}
	i = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[194])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[218])))
	C = Fn7650(m, b+44, b+64, aB, aC, aD, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219]))) = C
	if C == 0 {
		goto a
	}
	j = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221])))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[222])))
	D = Fn7650(m, b+40, b+64, aJ, aK, aL, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223]))) = D
	if D == 0 {
		goto a
	}
	r = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[194])))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[227])))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[228])))
	E = Fn7650(m, b+36, b+64, aP, aQ, aR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[229]))) = E
	if E == 0 {
		goto a
	}
	s = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[227])))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[231])))
	F = Fn7650(m, b+32, b+64, aU, aV, aW, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[232]))) = F
	if F == 0 {
		goto a
	}
	n = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	G = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[194])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[227])))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[234])))
	H = Fn7650(m, b+28, b+64, a0, a1, a2, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[235]))) = H
	if H == 0 {
		goto a
	}
	e = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	cg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = cg
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	I = Fn7650(m, b+24, b+64, bh, bi, bj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252]))) = I
	if I == 0 {
		goto a
	}
	k = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[255])))
	br = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[256])))
	J = Fn7650(m, b+20, b+64, bp, bq, br, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[257]))) = J
	if J == 0 {
		goto a
	}
	o = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	ch = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[194])))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[259])))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[260])))
	K = Fn7650(m, b+16, b+64, bv, bw, bx, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[261]))) = K
	if K == 0 {
		goto a
	}
	c = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[273])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[274])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	N = Fn7650(m, b+12, b+64, bR, bQ, bP, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[276]))) = N
	if N == 0 {
		goto a
	}
	f = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284])))
	O = Fn7650(m, b+8, b+64, b5, b6, b7, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[285]))) = O
	if O == 0 {
		goto a
	}
	g = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b9
	ci = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cb
	cj = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[289])))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[290])))
	P = Fn7650(m, b+4, b+64, cd, ce, cf, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[291]))) = P
	if P == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		t = 0
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	u = 0
	if R == u {
		U = u
		goto c
	}
	t = u
b:
	m.G0 = b + 144
	return t
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = U
	goto b
a:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		t = w
		goto b
	}
	v = -1
	T = S + v
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		t = v
		goto b
	}
	U = v
	goto c
}
func Fn8112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bd, b, be, J, K, af, bf, bg, i, x, bh, bi, bj, y, ag int32
	var j, L, k, bk, N, l, bl, ah, O, z, bm, bn, bo, ai, aj, ak int32
	var P, al, bp, q, e, f, am, bq, Q, br, r, an, ao, bs, bt, bu int32
	var ap, c, aq, ar, as, at, bv, bw, bx, by, n, au, av, aw, A, ax int32
	var ay, az, aA, aB, aC, aD, R, bz, bA, bB, aE, S, bC, g, bD, bE int32
	var s, t, aF, aG, T, U, aH, aI, o, B, C, u, h, aJ, aK, V int32
	var aL, bF, bG, p, bH, aM, aN, aO, W, aP, aQ, X, aR, aS, Y, aT int32
	var aU, aV, Z, aa, ab, D, aW, aX, v, ac, aY, E, aZ, a0, F, a1 int32
	var a2, a3, a4, a5, ad, G, H, a6, a7, a8, a9, d, I, ba, bb, bc int32
	var w int32
	var bI int64
	_, _ = bj, bo
	ae = 0
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	be = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	if l3 == ae {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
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
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 49498
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 104795
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+104387, b)
	a = m.M
a:
	bc = m.G1
	Fn7978(m, bc+49471, 139, bc+1015)
	a = m.M
	w = 0
c:
	m.G0 = b + 80
	return w
n:
	am = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[293])))
	Q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[294])))
	br = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bq, Q, br)
	a = m.M
	if r == 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		c = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	c = r
o:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if as == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto p
	}
	bv = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	n = bv
q:
	if n == 0 {
		aD = c
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = q
	if A == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
d:
	if e == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if f == 0 {
		d = n
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		d = n
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC == 0 {
		a8 = n
		a9 = f
		goto t
	}
	d = n
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		w = d
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		w = d
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		w = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	w = d
	goto c
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
F:
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
G:
	bp = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	q = l
	e = P
	f = bp
	goto n
H:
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
f:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(k)+92))
	N = bk
I:
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if l == 0 {
		goto J
	}
	bl = m.G5
	if l != bl {
		goto E
	}
J:
	ah = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ah != 0 {
		N = ah
		goto I
	}
	O = 0
	q = O
	e = O
	f = O
	goto n
l:
	if l2 != 1 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	j = y
	goto f
m:
	bf = m.G1
	bg = Fn8079(m, l3, l1+l2<<2, b+56, b+52, l2, J, bf+49498)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bg < 0 {
		goto H
	}
	if l2 != 0 {
		j = i
		goto f
	}
	if i != 0 {
		j = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 49498
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 104795
	bh = m.G13
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, x+104387, b+32)
	a = m.M
	goto a
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto m
t:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	d = a8
	goto b
r:
	Fn7958(m, aD)
	a = m.M
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	bz = m.G51
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = Fn8088(m, k, bA)
	a = m.M
	if bB != 0 {
		goto M
	}
	Fn8090(m, k, e, q, f)
	a = m.M
	aE = 0
	v = aE
	ac = aE
	aY = 142
N:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if v == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	a5 = m.G1
	Fn7978(m, a5+49471, aY, a5+1015)
	a = m.M
	ad = 0
	if ac == ad {
		d = ad
		goto b
	}
	G = ad
	H = ac
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		d = G
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		d = G
		goto b
	}
	a8 = G
	a9 = H
	goto t
D:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto P
	}
	bs = m.G17
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ao, bt)
	a = m.M
	if bu == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ap = Fn7981(m, Q)
	a = m.M
	if ap != 0 {
		c = ap
		goto o
	}
Q:
	aD = 0
	goto r
p:
	if ar == 0 {
		goto R
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bw != 0 {
		bx = Fn7982(m, c, j)
		a = m.M
		n = bx
		goto q
	}
R:
	by = Fn7983(m, c, j)
	a = m.M
	n = by
	goto q
M:
	S = m.G1
	Fn7978(m, S+49471, 142, S+1015)
	a = m.M
	Fn8089(m, k, b+72, b+76, b+68)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[295])))
	g = Fn7970(m, bC)
	a = m.M
	if g == 0 {
		aV = R
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = m.G22
	if bD == bE {
		goto S
	}
	o = g
	B = b + 60
	C = -2147483647
	u = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	h = Fn7984(m, o, B, C, 0)
	a = m.M
	Fn7958(m, u)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	V = 0
	if h == V {
		aV = V
		goto u
	}
	aL = 145
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[294])))
	p = Fn7970(m, bG)
	a = m.M
	if p == 0 {
		Z = V
		aa = h
		ab = aL
		goto w
	}
	bH = m.Env.PyObject_SetItem(m, p, j, h)
	a = m.M
	if 0 <= bH {
		goto T
	}
	Z = p
	aa = h
	ab = aL
w:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8090(m, k, e, q, f)
	a = m.M
	if D == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	v = Z
	ac = aa
	aY = ab
	goto N
u:
	Z = aV
	aa = 0
	ab = 144
	goto w
S:
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aF + 1
U:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aG + 1
V:
	T = 2
	U = b + 56
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		o = s
		B = U
		C = T
		u = t
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		o = s
		B = U
		C = T
		u = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = s
	B = U
	C = T
	u = t
	goto j
T:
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
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aO + 1
W:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn8090(m, k, e, q, f)
	a = m.M
	G = h
	H = h
	goto O
}
func Fn8872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, h, aU, R, i, A, S, aV, aW, B, T, C, D, E, U int32
	var V, F, G, W, aX, X, Y, aY, aZ, H, Z, I, aa, a0, ab, a1 int32
	var a2, ac, a3, ad, a4, ae, j, a5, a6, af, a7, a8, a9, J, ag, ba int32
	var bb, ah, bc, bd, be, bf, ai, bg, bh, aj, ak, K, L, bi, al, am int32
	var N, c, d, bj, bk, bl, bm, an, O, ao, bn, k, bo, ap, bp, bq int32
	var P, aq, br, l, bs, ar, bt, as, e, bu, at, bv, n, au, av, aw int32
	var ax, o, ay, az, p, aA, aB, q, aC, aD, bw, r, aE, bx, aF, by int32
	var bz, s, bA, bB, bC, f, t, bD, bE, bF, u, aG, aH, v, aI, aJ int32
	var w, aK, aL, x, aM, aN, y, aO, aP, z, aQ, aR, aS, g int32
	var Q, bG, bH, bI int64
	_, _ = bC, bF
	aT = m.G0
	b = aT - 128
	m.G0 = b
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	h = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	bG = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 40659
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104795
	bA = m.G13
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, s+104387, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aS = m.G1
	Fn8637(m, aS+40642, 945, aS+2181)
	a = m.M
	g = 0
d:
	m.G0 = b + 128
	return g
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 40659
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104795
	bD = m.G13
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, t+104387, b+32)
	a = m.M
	goto b
w:
	f = c + 2
	goto a
x:
	f = c + 3
	goto a
e:
	bu = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < at {
		goto y
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = at + 1
y:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	bw = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if r == 0 {
		g = bw
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	bx = m.G5
	if 1073741823 < aE {
		g = bx
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	by = m.G5
	if aF != 0 {
		g = by
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bz = m.G5
	g = bz
	goto d
o:
	if l2 != 1 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ao {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ao + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	bn = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(bn)))
	if k < 1073741824 {
		goto A
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
r:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	P = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	br = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(br)))
	if l < 1073741824 {
		goto C
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bs
s:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	e = as
	goto e
p:
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+87)))
	if aW&4 == 0 {
		goto D
	}
	B = l2 << 2
	T = l1 + B
	C = b + 64 + B
	D = 0
E:
	E = D << 2
	U = *(*int32)(unsafe.Add(a, uint32(l3+16+E)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if V == 0 {
		goto F
	}
	F = b + 96 + B
	G = C + 4
	W = V
G:
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if aX == U {
		goto H
	}
	X = 4
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if Y != 0 {
		F = F + X
		G = G + X
		W = Y
		goto G
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aY = m.G1
	aZ = Fn8770(m, U, b+64, C, b+124, aY+40659)
	a = m.M
	switch aZ + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto I
	}
t:
	ab = D + 1
	if ab != i {
		D = ab
		goto E
	}
J:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac != 0 {
		j = ac
		goto K
	}
	a3 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ad {
		goto L
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ad + 1
L:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	j = ae
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a5 != 0 {
		goto M
	}
	a6 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < af {
		goto N
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = af + 1
N:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a9 != 0 {
		goto O
	}
	J = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
O:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ba != 0 {
		goto Q
	}
	bb = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ah {
		goto R
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ah + 1
R:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
Q:
	be = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if be != 0 {
		goto S
	}
	bf = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ai {
		goto T
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ai + 1
T:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
S:
	if 0 < l2 {
		e = j
		goto e
	}
	aj = (1 - l2) & 3
	if aj == 0 {
		N = l2
		goto U
	}
	ak = aj
	K = l2
	L = b + 96 + l2<<2
V:
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if bi == 0 {
		f = K
		goto a
	}
	al = K + 1
	am = ak + -1
	if am != 0 {
		ak = am
		K = al
		L = L + 4
		goto V
	}
	N = al
U:
	if uint32(l2+2) < 3 {
		e = j
		goto e
	}
	c = N
	d = b + 96 + N<<2
W:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if bj == 0 {
		f = c
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bk != 0 {
		goto X
	}
	f = c + 1
	goto a
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto p
D:
	a1 = m.G1
	a2 = Fn8772(m, l3, b+64, b+96, l2, i, a1+40659, 1)
	a = m.M
	if a2 < 0 {
		goto b
	}
	goto J
I:
	I = *(*int32)(unsafe.Add(a, uint32(T+E)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+a0<<2))) = I
	goto t
H:
	H = *(*int32)(unsafe.Add(a, uint32(T+E)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	goto t
X:
	bl = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bl == 0 {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bm == 0 {
		goto x
	}
	an = c + 4
	if an != 1 {
		c = an
		d = d + 16
		goto W
	}
	e = j
	goto e
A:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	if k == 1073741823 {
		goto r
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = k + 2
	goto r
C:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	if l == 1073741823 {
		goto s
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = l + 2
	goto s
}
