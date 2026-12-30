//go:build !arm64 && !amd64

package p100

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p99"
	"unsafe"
)

func Fn899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, X, aW, Y, K, L, Z, N, aa, O, aX, aY, ab, y, ac int32
	var P, aZ, z, a0, a1, a2, A, ad, ae, B, af, Q, R, ag, C, ah int32
	var j, a3, S, g, a4, ai, k, a5, aj, ak, al, a6, a7, a8, D, am int32
	var an, ao, T, a9, ba, E, bb, bc, p, q, ap, aq, bd, be, ar, as int32
	var d, F, at, c, bf, r, U, au, bg, av, bh, bi, bj, aw, bk, bl int32
	var bm, bn, ax, ay, bo, bp, s, h, az, bq, br, bs, bt, e, aA, aB int32
	var bu, bv, bw, aC, aD, bx, aE, aF, by, bz, bA, aG, bB, aH, aI, bC int32
	var bD, bE, bF, f, aJ, aK, aL, aM, aN, V, l, n, W, t, o, u int32
	var v, w, aO, G, H, aP, aQ, i, I, aR, aS, J, aT, aU, x int32
	var bG int64
	_, _, _ = a2, a5, a8
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bG = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto i
	}
	if K == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 92108
	a5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto A
	}
	aj = k + 6181
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 1 {
		goto C
	}
	ak = 2
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if l2 < 1 {
		goto E
	}
	al = k + 30144
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, k+122397, b)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	ao = m.G1
	Fn388(m, ao+92097, 6085, ao+2351)
	a = m.M
	x = 0
f:
	m.G0 = b + 80
	return x
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		x = i
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aT {
		x = i
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aU
	if aU != 0 {
		x = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	x = i
	goto f
p:
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aP {
		i = G
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ
	if aQ != 0 {
		i = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	i = G
	goto g
c:
	Fn368(m, t)
	a = m.M
	Fn368(m, v)
	a = m.M
	Fn368(m, u)
	a = m.M
	aO = m.G1
	Fn388(m, aO+92097, w, aO+2351)
	a = m.M
	if o == 0 {
		i = S
		goto g
	}
	G = S
	H = o
	goto p
b:
	W = 0
	t = W
	o = W
	u = W
	v = l
	w = n
	goto c
G:
	if ai == 0 {
		goto H
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	E = 6090
	bb = m.G25
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	p = Fn399(m, bc, b+60, -2147483647)
	a = m.M
	if p == T {
		l = T
		n = E
		goto b
	}
	q = 0
	Fn401(m, p, q, q)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		l = q
		n = E
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		l = q
		n = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = q
	n = E
	goto b
h:
	a3 = m.G1
	S = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[2])))
	ai = Fn558(m, g, a4)
	a = m.M
	if S <= ai {
		goto G
	}
	l = 0
	n = 6089
	goto b
m:
	switch l2 + -1 {
	case 0:
		Q = 0
		goto q
	case 1:
		goto I
	default:
		goto z
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
n:
	O = 0
	aX = m.G1
	aY = Fn524(m, l3, l1+l2<<2, b+56, O, b+72, l2, K, aX+92108, O)
	a = m.M
	if aY < O {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab != 0 {
		P = ab
		goto J
	}
	y = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	P = y
J:
	if l2 != 0 {
		j = P
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZ != 0 {
		j = P
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 92108
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 122975
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, z+122397, b+32)
	a = m.M
	goto i
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	goto n
y:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto o
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	if Q != 0 {
		j = Q
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	j = C
	goto h
I:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	Q = B
	goto q
A:
	aj = k + 7131
	goto B
C:
	ak = 1
	goto D
E:
	al = k + 122975
	goto F
H:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	be = m.G17
	if bd != be {
		goto Q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		d = g
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
	d = g
r:
	F = 6092
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if at == -1 {
		goto s
	}
	c = m.Env.PyLong_FromSsize_t(m, at*100)
	a = m.M
	if c == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bf == 0 {
		goto R
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = r & 32
	switch int32(uint32(r)>>2)&7 + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	if U == 0 {
		goto U
	}
	if r&64 != 0 {
		goto V
	}
	aw = 28
W:
	ax = d + aw
X:
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay != -1 {
		s = ay
		goto d
	}
t:
	aN = 0
	t = c
	o = d
	u = aN
	v = aN
	w = F
	goto c
Q:
	as = m.Env.PyObject_Str(m, g)
	a = m.M
	if as != 0 {
		d = as
		goto r
	}
	l = 0
	n = 6091
	goto b
s:
	V = 0
	t = V
	o = d
	u = V
	v = V
	w = F
	goto c
d:
	h = m.Env.PyUnicode_FromOrdinal(m, s)
	a = m.M
	if h == 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bq = m.G9
	if az == bq {
		goto Y
	}
	br = m.G28
	if az != br {
		goto Z
	}
Y:
	bs = Fn782(m, j, h)
	a = m.M
	e = bs
aa:
	if e != 0 {
		goto ab
	}
	t = c
	o = d
	u = 0
	v = h
	w = F
	goto c
ac:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	s = bp
	goto d
U:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ax = bn
	goto X
R:
	bk = m.G1
	bl = m.G45
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+81621)
	a = m.M
	goto t
T:
	if U == 0 {
		goto ad
	}
	if r&64 != 0 {
		goto ae
	}
	av = 28
af:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(d+av))))
	s = bh
	goto d
S:
	if U == 0 {
		goto ac
	}
	if r&64 != 0 {
		goto ag
	}
	au = 28
ah:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d+au))))
	s = bg
	goto d
ag:
	au = 20
	goto ah
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	s = bj
	goto d
ae:
	av = 20
	goto af
V:
	aw = 20
	goto W
Z:
	bt = m.Env.PyObject_GetItem(m, j, h)
	a = m.M
	e = bt
	goto aa
ab:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bu = m.G5
	if c == bu {
		goto ai
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = m.G36
	if bv != bw {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aC) {
		goto aj
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aD) {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = bx * (1 - aD&3)
	if aE != 0 {
		goto ak
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
	f = c
a:
	if f != 0 {
		goto al
	}
	t = c
	o = d
	u = e
	v = 0
	w = F
	goto c
ai:
	bE = m.G5
	bF = m.Env.PyNumber_Subtract(m, bE, e)
	a = m.M
	f = bF
	goto a
l:
	bD = Fn421(m, c, e, 0)
	a = m.M
	f = bD
	goto a
v:
	bB = m.G36
	aH = *(*int32)(unsafe.Add(a, uint32(bB)+48))
	if aH == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI == 0 {
		goto l
	}
	bC = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	f = bC
	goto a
aj:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bA&1 == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
	f = c
	goto a
ak:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = m.Env.PyLong_FromSsize_t(m, by*(1-aC&3)-aE)
	a = m.M
	f = bz
	goto a
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	G = f
	H = d
	goto p
}
func Fn1067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, K, aY, B, C, L, D, N, aZ, a0, O, a1, P, a2, Q int32
	var E, a3, t, a4, a5, a6, u, R, S, v, T, F, G, U, a7, V int32
	var a8, W, l, c, X, f, j, a9, Y, Z, aa, ba, bb, bc, w, ab int32
	var ac, ad, bd, ae, be, af, bf, bg, ag, ah, ai, n, bh, bi, bj, bk int32
	var d, bl, bm, aj, ak, x, al, bn, H, bo, o, am, an, bp, bq, br int32
	var ao, e, bs, bt, I, J, ap, aq, ar, as, p, k, at, au, av, aw int32
	var ax, ay, az, bu, bv, bw, aA, bx, aB, by, bz, aC, aD, bA, aE, bB int32
	var bC, y, aF, aG, aH, aI, aJ, aK, aL, aM, aN, q, aO, aP, g, h int32
	var aQ, aR, r, aS, i, z, aT, aU, A, aV, aW, s int32
	var bD int64
	_, _, _ = a6, a9, bc
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bD = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	if l3 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto h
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 102489
	a9 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	Y = j + 6181
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 1 {
		goto z
	}
	Z = 2
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if l2 < 1 {
		goto B
	}
	aa = j + 30144
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, j+122397, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	ad = m.G1
	Fn936(m, ad+99041, 12, ad+740)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		s = i
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		s = i
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		s = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = i
	goto c
a:
	aS = m.G1
	Fn936(m, aS+99041, r, aS+740)
	a = m.M
	i = X
	goto d
D:
	bd = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[6])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if af == 0 {
		goto E
	}
	bf = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, f)
	a = m.M
	ag = bf
F:
	if 0 <= ag {
		goto G
	}
	g = f
	h = 13
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		r = h
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		r = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = h
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = 0
	f = m.Env.PySet_New(m, X)
	a = m.M
	if f != 0 {
		goto D
	}
	r = 13
	goto a
l:
	switch l2 + -1 {
	case 0:
		F = 0
		goto o
	case 1:
		goto H
	default:
		goto w
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
m:
	aZ = m.G1
	a0 = Fn1068(m, l3, l1+l2<<2, b+56, b+72, l2, B, aZ+102489)
	a = m.M
	if a0 < 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O != 0 {
		E = O
		goto I
	}
	a1 = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < P {
		goto J
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = P + 1
J:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	E = Q
I:
	if l2 != 0 {
		l = E
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 != 0 {
		l = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122975
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+122397, b+32)
	a = m.M
	goto h
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto m
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto n
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	if F != 0 {
		l = F
		goto f
	}
	a7 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < V {
		goto N
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = V + 1
N:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	l = W
	goto f
H:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	F = v
	goto o
x:
	Y = j + 7131
	goto y
z:
	Z = 1
	goto A
B:
	aa = j + 122975
	goto C
E:
	bg = m.Env.PyObject_SetAttr(m, c, ae, f)
	a = m.M
	ag = bg
	goto F
G:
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
	n = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	d = Fn932(m, n+647576, bh, bi, bj, bk)
	a = m.M
	if d == 0 {
		r = 15
		goto a
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[11])))
	aj = 0
	ak = m.Env.PyObject_CallObject(m, bm, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ak
	x = 15
	if ak == aj {
		g = d
		h = x
		goto e
	}
	al = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[9])))
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[12])))
	bo = *(*int32)(unsafe.Add(a, uint32(H)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bn, H, bo)
	a = m.M
	if o == 0 {
		goto P
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		e = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
	e = o
q:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bt = m.G43
	if bs == bt {
		goto Q
	}
	p = e
	k = 0
	at = b + 60
	au = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	av = Fn961(m, p, at, au)
	a = m.M
	if k == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if av == 0 {
		g = d
		h = x
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = av
	bv = m.G2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bv + 424
	bw = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[13])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if aB == 0 {
		goto S
	}
	by = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, d)
	a = m.M
	aC = by
T:
	aD = 0
	if aD <= aC {
		goto U
	}
	aM = 20
V:
	aN = m.G1
	Fn936(m, aN+99041, aM, aN+740)
	a = m.M
	q = aD
s:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		i = q
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		i = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = q
	goto d
P:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto W
	}
	bp = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, an, bq)
	a = m.M
	if br == 0 {
		g = d
		h = x
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ao = Fn943(m, H)
	a = m.M
	if ao == 0 {
		g = d
		h = x
		goto e
	}
	e = ao
	goto q
Q:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + 1
X:
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + 1
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	p = I
	k = J
	at = b + 56
	au = 2
	goto R
S:
	bz = m.Env.PyObject_SetAttr(m, c, aA, d)
	a = m.M
	aC = bz
	goto T
U:
	bA = m.G5
	if l == bA {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, bC, b+56, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if y != 0 {
		goto aa
	}
	aM = 22
	goto V
g:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		q = aJ
		goto s
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	q = aL
	goto s
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto g
}
func Fn1086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, K, aT, r, L, z, N, A, O, aU, aV, B, P, C, Q int32
	var s, aW, aX, aY, aZ, a0, R, D, E, S, a1, T, U, F, e, f int32
	var a2, a3, a4, a5, V, a6, W, a7, g, a8, X, a9, ba, c, Y, Z int32
	var bb, G, bc, k, aa, ab, bd, be, bf, ac, d, bg, ad, bh, ae, bi int32
	var bj, h, bk, bl, H, I, af, ag, ah, ai, i, l, aj, ak, n, al int32
	var am, an, ao, ap, aq, bm, bn, t, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, o, aC, J, aD, aE, aF, aG, aH, aI, j, u, aJ, aK int32
	var v, aL, aM, p, w, bo, bp, bq, x, aN, aO, y, aP, aQ, aR, q int32
	var br int64
	_, _ = aY, bq
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	br = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto m
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 89977
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 30144
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, s+122397, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aR = m.G1
	Fn936(m, aR+89957, 45, aR+740)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 89977
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30144
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, w+122397, b+32)
	a = m.M
	goto c
B:
	p = e + 2
	goto b
C:
	p = e + 3
	goto b
f:
	a6 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[6])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if X == 0 {
		goto D
	}
	a9 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, g, W)
	a = m.M
	c = a9
E:
	if c == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
F:
	Z = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9])))
	G = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[12])))
	bc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bb, G, bc)
	a = m.M
	if k == 0 {
		goto G
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		d = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
	d = k
n:
	bg = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[13])))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ae == 0 {
		goto H
	}
	bi = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	h = bi
I:
	if h == 0 {
		o = d
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G43
	if bk == bl {
		goto J
	}
	i = 0
	l = d
	aj = b + 68
	ak = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	n = Fn961(m, l, aj, ak)
	a = m.M
	if i == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if n == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, bn, b+64, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if t == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		j = az
		goto v
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	j = aB
v:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		q = j
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		q = j
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		q = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = j
	goto e
w:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto L
	}
	D = l2
	E = b + 56 + l2<<2
	S = R
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a1 == 0 {
		p = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto M
	}
	F = T
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = F
	f = b + 56 + F<<2
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a2 == 0 {
		p = e
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a3 != 0 {
		goto O
	}
	p = e + 1
	goto b
y:
	aZ = m.G1
	a0 = Fn1068(m, l3, L, b+64, b+56, l2, r, aZ+89977)
	a = m.M
	if a0 < 0 {
		goto c
	}
	goto w
l:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aU = m.G1
	aV = Fn1068(m, l3, L, b+64, b+56, l2, r, aU+89977)
	a = m.M
	if aV < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto m
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a4 == 0 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a5 == 0 {
		goto C
	}
	V = e + 4
	if V != 2 {
		e = V
		f = f + 16
		goto N
	}
	goto f
D:
	ba = m.Env.PyObject_GetAttr(m, g, W)
	a = m.M
	c = ba
	goto E
a:
	aI = m.G1
	Fn936(m, aI+89957, 46, aI+740)
	a = m.M
	j = 0
	goto v
o:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto k
	}
	J = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		aE = J
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD
T:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if o == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
i:
	o = 0
	goto o
G:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto U
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ab, be)
	a = m.M
	if bf == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ac = Fn943(m, G)
	a = m.M
	if ac == 0 {
		goto i
	}
	d = ac
	goto n
H:
	bj = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	h = bj
	goto I
J:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
V:
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
W:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto x
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	i = I
	l = H
	aj = b + 64
	ak = 3
	goto K
}
func Fn1531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aQ, b, aR, B, C, K, D, aS, aT, h, s, aU, aV, aW, t int32
	var L, c, aX, N, aY, O, aZ, u, a0, a1, a2, P, Q, a3, i, R int32
	var S, a4, a5, v, a6, T, a7, a8, E, a9, U, ba, bb, j, V, W int32
	var bc, X, bd, F, be, o, Y, Z, bf, bg, bh, aa, ab, bi, bj, ac int32
	var bk, bl, p, ad, ae, af, ag, f, bm, ah, bn, ai, bo, bp, e, w int32
	var aj, bq, ak, br, al, bs, bt, k, bu, bv, G, H, am, an, ao, ap int32
	var q, aq, l, ar, g, as, at, au, av, aw, ax, ay, bw, az, bx, aA int32
	var by, bz, aB, x, aC, bA, aD, bB, aE, bC, bD, I, aF, aG, aH, aI int32
	var aJ, aK, aL, y, z, d, aM, n, A, aN, aO, aP, r int32
	var bE int64
	_, _ = aW, a2
	J = 0
	aQ = m.G0
	b = aQ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aR = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	if l3 == J {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 112200
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122975
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+122397, b)
	a = m.M
b:
	aP = m.G1
	Fn1370(m, aP+112175, 267, aP+2711)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
i:
	if i != 0 {
		goto v
	}
	d = 269
a:
	aM = m.G1
	Fn1370(m, aM+112175, d, aM+2711)
	a = m.M
	n = 0
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == 0 {
		r = n
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		r = n
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		r = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = n
	goto c
w:
	a3 = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	i = a3
	goto i
x:
	if h == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
e:
	aX = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[19])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if O == 0 {
		goto w
	}
	aZ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	i = aZ
	goto i
g:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	c = t
	goto e
h:
	D = 0
	aS = m.G1
	aT = Fn1495(m, l3, l1+l2<<2, b+56, D, b+52, l2, B, aS+112200, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aT < D {
		goto x
	}
	if l2 != 0 {
		c = h
		goto e
	}
	if h != 0 {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 112200
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122975
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, s+122397, b+32)
	a = m.M
	goto b
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto h
v:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if i == a4 {
		goto A
	}
	a6 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[19])))
	if v == 0 {
		goto B
	}
	a7 = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	E = a7
C:
	if E != 0 {
		n = E
		goto j
	}
	d = 270
	goto a
A:
	a9 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[20])))
	if v == 0 {
		goto D
	}
	ba = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	j = ba
E:
	if j != 0 {
		goto F
	}
	d = 271
	goto a
B:
	a8 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	E = a8
	goto C
D:
	bb = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	j = bb
	goto E
F:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	bc = m.G5
	if j == bc {
		goto G
	}
	X = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[22])))
	F = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[23])))
	be = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bd, F, be)
	a = m.M
	if o == 0 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		f = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Y + 1
	f = o
m:
	bm = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[24])))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ai == 0 {
		goto I
	}
	bo = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	e = bo
J:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto K
	}
	if 1073741823 < w {
		goto n
	}
	aj = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	bq = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[20])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if al == 0 {
		goto L
	}
	bs = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	k = bs
M:
	if k == 0 {
		goto N
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G43
	if bu == bv {
		goto O
	}
	q = e
	aq = b + 60
	l = 0
	ar = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	g = Fn1362(m, q, aq, ar)
	a = m.M
	if l == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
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
	ay = 272
	if g == 0 {
		d = ay
		goto a
	}
	bw = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[19])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if aA == 0 {
		goto Q
	}
	by = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, g)
	a = m.M
	aB = by
R:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if aB < 0 {
		goto S
	}
	if 1073741823 < x {
		goto q
	}
	aC = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bA = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[19])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aE == 0 {
		goto T
	}
	bC = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	I = bC
U:
	if I != 0 {
		n = I
		goto j
	}
	d = 273
	goto a
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = z
	goto a
G:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	ac = 274
	bk = m.G23
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	p = Fn1362(m, bl, b+60, -2147483647)
	a = m.M
	if p == ab {
		d = ac
		goto a
	}
	ad = 0
	Fn1403(m, p, ad, ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		d = ac
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	ag = 274
	if af == 0 {
		y = p
		z = ag
		goto d
	}
	d = ag
	goto a
H:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto r
	}
	bf = m.G11
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, Z, bg)
	a = m.M
	if bh != 0 {
		goto V
	}
	d = 272
	goto a
r:
	aa = Fn1373(m, F)
	a = m.M
	if aa != 0 {
		f = aa
		goto m
	}
	d = 272
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
I:
	bp = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	e = bp
	goto J
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ <= 1073741823 {
		goto W
	}
	d = 272
	goto a
K:
	if w <= 1073741823 {
		goto X
	}
	d = 272
	goto a
L:
	bt = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	k = bt
	goto M
O:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = am + 1
Y:
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = an + 1
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	q = G
	aq = b + 56
	l = H
	ar = 2
	goto P
Q:
	bz = m.Env.PyObject_SetAttr(m, c, az, g)
	a = m.M
	aB = bz
	goto R
S:
	if 1073741823 < x {
		d = ay
		goto a
	}
	aF = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	aG = 272
	if aF == 0 {
		y = g
		z = aG
		goto d
	}
	d = aG
	goto a
T:
	bD = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	I = bD
	goto U
X:
	aH = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	aI = 272
	if aH == 0 {
		y = f
		z = aI
		goto d
	}
	d = aI
	goto a
W:
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	aL = 272
	if aK != 0 {
		d = aL
		goto a
	}
	y = e
	z = aL
	goto d
}
func Fn1559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, N, aT, s, O, z, P, A, Q, B, aU, aV, C, R, D int32
	var S, t, aW, aX, aY, E, aZ, a0, T, F, G, U, a1, V, W, H int32
	var f, g, a2, a3, a4, a5, X, c, Y, a6, Z, a7, I, a8, i, aa int32
	var ab, a9, ba, bb, ac, e, bc, ad, bd, ae, be, bf, d, af, ag, ah int32
	var J, bg, bh, j, ai, aj, bi, bj, K, L, ak, al, am, an, h, k int32
	var ao, ap, l, aq, ar, as, at, au, av, bk, bl, aw, ax, ay, az, aA int32
	var aB, n, o, aC, aD, aE, aF, aG, aH, aI, p, u, aJ, aK, v, aL int32
	var aM, q, w, bm, bn, bo, x, aN, aO, y, aP, aQ, aR, r int32
	var bp int64
	_, _ = aY, bo
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	bp = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto m
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 104321
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30144
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+122397, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aR = m.G1
	Fn1370(m, aR+104209, 507, aR+2711)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 104321
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30144
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, w+122397, b+32)
	a = m.M
	goto b
C:
	q = f + 2
	goto a
D:
	q = f + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Z = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[22])))
	I = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[23])))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a7, I, a8)
	a = m.M
	if i == 0 {
		goto F
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		e = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	e = i
n:
	bc = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[27])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ae == 0 {
		goto G
	}
	be = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	d = be
H:
	if d == 0 {
		aB = e
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
I:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), J)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if j == 0 {
		n = J
		o = d
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G43
	if bi == bj {
		goto J
	}
	h = 0
	k = d
	ao = b + 68
	ap = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	l = Fn1362(m, k, ao, ap)
	a = m.M
	if h == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if l == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, bl, b+64, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if aw != 0 {
		p = aw
		goto L
	}
f:
	aI = m.G1
	Fn1370(m, aI+104209, 508, aI+2711)
	a = m.M
	p = 0
L:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		r = p
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		r = p
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		r = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = p
	goto d
w:
	T = (2 - l2) & 3
	if T == 0 {
		H = l2
		goto M
	}
	F = l2
	G = b + 56 + l2<<2
	U = T
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a1 == 0 {
		q = F
		goto a
	}
	V = F + 1
	W = U + -1
	if W != 0 {
		F = V
		G = G + 4
		U = W
		goto N
	}
	H = V
M:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = H
	g = b + 56 + H<<2
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a2 == 0 {
		q = f
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a3 != 0 {
		goto P
	}
	q = f + 1
	goto a
z:
	E = 0
	aZ = m.G1
	a0 = Fn1495(m, l3, O, b+64, E, b+56, l2, s, aZ+104321, E)
	a = m.M
	if a0 < E {
		goto b
	}
	goto w
l:
	if l2 != 2 {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = 0
	aU = m.G1
	aV = Fn1495(m, l3, O, b+64, B, b+56, l2, s, aU+104321, B)
	a = m.M
	if aV < B {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto w
A:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto m
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a4 == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a5 == 0 {
		goto D
	}
	X = f + 4
	if X != 2 {
		f = X
		g = g + 16
		goto O
	}
	goto e
r:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if n == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if o == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
o:
	n = aB
	o = 0
	goto r
i:
	aB = 0
	goto o
F:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto U
	}
	a9 = m.G11
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ab, ba)
	a = m.M
	if bb == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ac = Fn1373(m, I)
	a = m.M
	if ac == 0 {
		goto i
	}
	e = ac
	goto n
G:
	bf = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	d = bf
	goto H
J:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
V:
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = al + 1
W:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto y
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	h = L
	k = K
	ao = b + 64
	ap = 3
	goto K
}
func Fn2268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, I, aK, o, J, y, K, z, L, aL, aM, A, N, B, O int32
	var p, aN, aO, aP, aQ, aR, P, C, D, Q, aS, R, S, E, g, h int32
	var aT, aU, aV, aW, T, f, aX, aY, aZ, a0, U, e, V, W, q, F int32
	var a1, a2, a3, X, Y, a4, a5, c, Z, aa, ab, G, a6, ac, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, r, ad, d, ae, bi, bj, bk int32
	var af, j, k, ag, H, ah, ai, aj, ak, al, am, an, bl, bm, s, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, i, t, aA, aB, u int32
	var aC, aD, l, v, bn, bo, bp, w, aE, aF, x, aG, aH, aI, n int32
	var bq int64
	_, _ = aP, bp
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	I = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	bq = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30144
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, p+122397, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aI = m.G1
	Fn2182(m, aI+99411, 67, aI+1220)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30144
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, v+122397, b+32)
	a = m.M
	goto c
z:
	l = g + 2
	goto b
A:
	l = g + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto B
	}
	aX = m.G1
	aY = m.G6
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.Env.PyErr_SetString(m, aZ, aX+54429)
	a = m.M
a:
	az = m.G1
	Fn2182(m, az+99411, 68, az+1220)
	a = m.M
	i = 0
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		n = i
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		n = i
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		n = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = i
	goto e
m:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto C
	}
	C = l2
	D = b + 64 + l2<<2
	Q = P
D:
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if aS == 0 {
		l = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto D
	}
	E = R
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 64 + E<<2
E:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if aT == 0 {
		l = g
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aU != 0 {
		goto F
	}
	l = g + 1
	goto b
w:
	aQ = m.G1
	aR = Fn2258(m, l3, J, b+80, b+64, l2, o, aQ+102489)
	a = m.M
	if aR < 0 {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	aL = m.G1
	aM = Fn2258(m, l3, J, b+80, b+64, l2, o, aL+102489)
	a = m.M
	if aM < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	goto k
F:
	aV = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aV == 0 {
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aW == 0 {
		goto A
	}
	T = g + 4
	if T != 2 {
		g = T
		h = h + 16
		goto E
	}
	goto f
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
K:
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	V = b + 84
	W = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[32])))
	F = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[33])))
	if F != a1 {
		goto L
	}
	X = 24
M:
	Y = *(*int32)(unsafe.Add(a, uint32(q+X)))
	if Y == 0 {
		goto n
	}
	a4 = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, V, -2147483646, 0)
	a = m.M
	c = a4
N:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if c == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
O:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = m.G17
	if G != a6 {
		goto P
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		d = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
	d = e
p:
	ae = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = Fn2259(m, b+80, 3, bk+38, af<<25>>31+int32(uint32(af)>>2)&7)
	a = m.M
	if j != 0 {
		goto Q
	}
	k = d
R:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto i
	}
	H = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ai = H
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah
S:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if k == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
n:
	a5 = m.Env.PyObject_VectorcallDict(m, q, V, int32(-2147483646), int32(0))
	a = m.M
	c = a5
	goto N
L:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if a2&8 == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	X = a3
	goto M
Q:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bm, b+72, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if s == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		i = aw
		goto l
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	i = ay
	goto l
P:
	a7 = m.G36
	if G != a7 {
		goto T
	}
	a8 = m.G36
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+44))
	ba = m.T0[a9].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	r = ba
v:
	ad = 0
	if r == ad {
		k = ad
		goto R
	}
	d = r
	goto p
T:
	bb = m.G35
	if G == bb {
		bc = m.G35
		bd = *(*int32)(unsafe.Add(a, uint32(bc)+44))
		be = m.T0[bd].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		r = be
		goto v
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[37])))
	bh = m.Env.PyObject_Format(m, e, bg)
	a = m.M
	r = bh
	goto v
}
func Fn2273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, K, aN, p, L, A, N, B, O, aO, aP, C, P, D, Q int32
	var q, aQ, aR, aS, aT, aU, R, E, F, S, aV, T, U, G, h, i int32
	var aW, aX, aY, aZ, V, f, a0, a1, a2, a3, W, e, X, Y, r, H int32
	var a4, a5, a6, Z, aa, a7, a8, c, ab, ac, ad, ae, I, a9, af, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, s, ag, d, ah, bl, bm int32
	var bn, ai, k, l, aj, J, ak, al, am, t, an, ao, ap, aq, bo, bp int32
	var u, ar, as, at, au, av, aw, ax, ay, az, aA, aB, g, aC, j, v int32
	var aD, aE, w, aF, aG, n, x, bq, br, bs, y, aH, aI, z, aJ, aK int32
	var aL, o int32
	var bt int64
	_, _ = aS, bs
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	bt = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30144
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+122397, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aL = m.G1
	Fn2182(m, aL+102318, 100, aL+1220)
	a = m.M
	o = 0
e:
	m.G0 = b + 96
	return o
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30144
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, x+122397, b+32)
	a = m.M
	goto c
z:
	n = h + 2
	goto b
A:
	n = h + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto B
	}
	a0 = m.G1
	a1 = m.G6
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.Env.PyErr_SetString(m, a2, a0+54429)
	a = m.M
	g = 101
a:
	aC = m.G1
	Fn2182(m, aC+102318, g, aC+1220)
	a = m.M
	j = 0
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		o = j
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		o = j
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		o = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = j
	goto e
m:
	R = (2 - l2) & 3
	if R == 0 {
		G = l2
		goto C
	}
	E = l2
	F = b + 64 + l2<<2
	S = R
D:
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if aV == 0 {
		n = E
		goto b
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		E = T
		F = F + 4
		S = U
		goto D
	}
	G = T
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = G
	i = b + 64 + G<<2
E:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if aW == 0 {
		n = h
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aX != 0 {
		goto F
	}
	n = h + 1
	goto b
w:
	aT = m.G1
	aU = Fn2258(m, l3, L, b+80, b+64, l2, p, aT+102489)
	a = m.M
	if aU < 0 {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto f
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	aO = m.G1
	aP = Fn2258(m, l3, L, b+80, b+64, l2, p, aO+102489)
	a = m.M
	if aP < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto k
F:
	aY = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aY == 0 {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aZ == 0 {
		goto A
	}
	V = h + 4
	if V != 2 {
		h = V
		i = i + 16
		goto E
	}
	goto f
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
K:
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	X = b + 84
	Y = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[32])))
	H = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[33])))
	if H != a4 {
		goto L
	}
	Z = 24
M:
	aa = *(*int32)(unsafe.Add(a, uint32(r+Z)))
	if aa == 0 {
		goto n
	}
	a7 = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, X, -2147483646, 0)
	a = m.M
	c = a7
N:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ad = 101
	if c == 0 {
		g = ad
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
O:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a9 = m.G17
	if I != a9 {
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		d = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
	d = e
p:
	ah = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = Fn2259(m, b+80, 3, bn+50, ai<<25>>31+int32(uint32(ai)>>2)&7)
	a = m.M
	if k != 0 {
		goto Q
	}
	l = d
R:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto i
	}
	J = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		al = J
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
S:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	t = 102
	if l == 0 {
		g = t
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		g = t
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		g = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = t
	goto a
n:
	a8 = m.Env.PyObject_VectorcallDict(m, r, X, int32(-2147483646), int32(0))
	a = m.M
	c = a8
	goto N
L:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+85)))
	if a5&8 == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+28))
	Z = a6
	goto M
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bp, b+72, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if u == 0 {
		g = ad
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		j = az
		goto l
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	j = aB
	goto l
P:
	ba = m.G36
	if I != ba {
		goto T
	}
	bb = m.G36
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+44))
	bd = m.T0[bc].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	s = bd
v:
	ag = 0
	if s == ag {
		l = ag
		goto R
	}
	d = s
	goto p
T:
	be = m.G35
	if I == be {
		bf = m.G35
		bg = *(*int32)(unsafe.Add(a, uint32(bf)+44))
		bh = m.T0[bg].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		s = bh
		goto v
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[37])))
	bk = m.Env.PyObject_Format(m, e, bj)
	a = m.M
	s = bk
	goto v
}
func Fn3041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, C, ba, D, E, U, F, V, G, W, H, X, bb, bc, Y int32
	var bd, Z, be, aa, I, ab, bf, ac, bg, ad, J, ae, bh, af, bi, ag int32
	var K, bj, o, bk, bl, bm, p, ah, ai, e, q, aj, ak, r, al, am int32
	var an, s, ao, L, N, O, P, ap, bn, aq, bo, ar, Q, bp, as, bq int32
	var at, R, br, au, bs, av, f, g, h, aw, t, S, ax, bt, ay, az int32
	var i, bu, j, bv, aA, aB, aC, bw, bx, by, u, aD, aE, v, aF, aG int32
	var w, aH, aI, aJ, bz, aK, aL, aM, aN, c, aO, aP, aQ, aR, bA, k int32
	var bB, bC, bD, bE, bF, x, aS, aT, l, aU, aV, aW, aX, aY, aZ, d int32
	var y, a0, a1, z, a2, a3, A, a4, a5, B, a6, a7, n int32
	var a8, bG, bH, T int64
	_, _, _, _ = bm, bu, bv, by
	a9 = m.G0
	b = a9 - 112
	m.G0 = b
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	C = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bG = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 5520
	bv = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	aA = j + 6181
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 1 {
		goto B
	}
	aB = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	if l2 < 1 {
		goto D
	}
	aC = j + 30144
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, j+122397, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aJ = m.G1
	Fn2373(m, aJ+5495, 833, aJ+2228)
	a = m.M
	n = 0
c:
	m.G0 = b + 112
	return n
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto j
	}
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
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		n = d
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		n = d
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		n = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	n = d
	goto c
r:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	d = aZ
	goto a
l:
	aU = m.G1
	Fn2373(m, aU+5495, 833, aU+2228)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		d = 0
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	aX = 0
	if aW != 0 {
		d = aX
		goto a
	}
	aY = l
	aZ = aX
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aO {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aO + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aP + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aR + 1
I:
	bA = m.G2
	k = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	x = Fn2885(m, bB, bA+1424, bC, c, bD, bE, bF)
	a = m.M
	if x == 0 {
		l = c
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		d = x
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT == 0 {
		aY = c
		aZ = x
		goto r
	}
	d = x
	goto a
t:
	bz = *(*int32)(unsafe.Add(a, uint32(t)+152))
	aK = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if aK != 0 {
		c = aK
		goto s
	}
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		l = aL
		goto l
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	l = aN
	goto l
d:
	aw = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[45])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[46])))
	if ax < 1 {
		goto t
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bt != 24 {
		goto t
	}
	ay = m.G1
	az = ax + -1
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[46]))) = az
	i = *(*int32)(unsafe.Add(a, uint32(ay+905908+az<<2)+uint32(_consts[52])))
	T = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(i))) = T
	bu = m.Env.PyObject_Init(m, i, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	c = i
	goto s
m:
	e = 0
	switch l2 + -1 {
	case 0:
		L = e
		N = e
		O = e
		goto u
	case 1:
		am = e
		an = e
		goto v
	case 2:
		ak = e
		goto w
	case 3:
		goto J
	default:
		goto y
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	bb = m.G1
	bc = Fn2868(m, l3, l1+l2<<2, b+64, b+96, l2, D, bb+5520)
	a = m.M
	if bc < 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y != 0 {
		I = Y
		goto K
	}
	bd = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < Z {
		goto L
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = Z + 1
L:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	I = aa
K:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab != 0 {
		J = ab
		goto M
	}
	bf = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ac {
		goto N
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ac + 1
N:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	J = ad
M:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae != 0 {
		K = ae
		goto O
	}
	bh = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < af {
		goto P
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = af + 1
P:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	K = ag
O:
	if l2 != 0 {
		f = J
		g = I
		h = K
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bj != 0 {
		f = J
		g = I
		h = K
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 5520
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122975
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, o+122397, b+32)
	a = m.M
	goto e
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	goto n
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto o
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto p
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto q
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	if N != 0 {
		Q = N
		goto V
	}
	bn = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < aq {
		goto W
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = aq + 1
W:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	Q = ar
V:
	if L != 0 {
		R = L
		goto X
	}
	bp = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < as {
		goto Y
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = as + 1
Y:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	R = at
X:
	if O != 0 {
		f = R
		g = Q
		h = O
		goto d
	}
	br = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < au {
		goto Z
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = au + 1
Z:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	f = R
	g = Q
	h = av
	goto d
v:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	L = an
	N = s
	O = am
	goto u
w:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	am = ak
	an = r
	goto v
J:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	ak = q
	goto w
z:
	aA = j + 7131
	goto A
B:
	aB = 1
	goto C
D:
	aC = j + 122975
	goto E
}
func Fn3065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, a4, c, n, a5, a6, Q, a7, a8, a9, R, ba, D, bb, u, S int32
	var T, bc, bd, be, U, k, bf, V, B, W, bg, X, E, bh, Y, bi int32
	var bj, F, G, Z, aa, ab, bk, H, bl, v, ac, ad, bm, bn, bo, ae int32
	var I, af, h, bp, ag, bq, ah, br, bs, d, w, ai, aj, ak, bt, al int32
	var J, bu, am, bv, bw, i, bx, an, by, ao, bz, bA, e, ap, aq, bB int32
	var ar, K, bC, as, bD, bE, f, bF, bG, L, N, at, au, av, aw, j int32
	var ax, g, ay, bH, o, az, x, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, O, aO, aP, aQ, aR, bI, C, aS, aT, aU, aV int32
	var p, l, q, r, aW, aX, y, z, A, aY, aZ, s, t, a0, a1, b int32
	var bJ, a2, bK, a3 int32
	var bL int64
	P = 0
	a4 = m.G0
	c = a4 - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a5 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		a3 = P
	}
A:
	m.G0 = c + 32
	return a3
l:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a3 = bK
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto l
a:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bJ == 0 {
		goto c
	}
	Fn2880(m, 0)
	a = m.M
	a2 = m.G1
	Fn2373(m, a2+46427, b, a2+2228)
	a = m.M
	goto c
d:
	if t == 0 {
		b = s
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		b = s
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		b = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	b = s
	goto a
g:
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		s = z
		t = A
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		s = z
		t = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = z
	t = A
	goto d
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if p == 0 {
		s = q
		t = r
		goto d
	}
	y = p
	z = q
	A = r
	goto g
B:
	if g == 0 {
		p = j
		l = f
		q = w
		r = e
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		p = j
		l = f
		q = w
		r = e
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		p = j
		l = f
		q = w
		r = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = j
	l = f
	q = w
	r = e
	goto b
C:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
e:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		goto c
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = aR + 1
	goto c
i:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = m.Env.PyObject_IsInstance(m, bf, k)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if V == -1 {
		goto D
	}
	if 1073741823 < B {
		goto n
	}
	W = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if V == 0 {
		goto f
	}
	bg = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[57])))
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if Y == 0 {
		goto E
	}
	bi = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, E, X)
	a = m.M
	F = bi
F:
	if F != 0 {
		goto G
	}
	b = 958
	goto a
z:
	if l2 != 0 {
		goto e
	}
	b = 960
	goto a
y:
	a6 = m.G5
	if l2 == a6 {
		goto H
	}
	Q = 952
	if l2 == 0 {
		b = Q
		goto a
	}
	a7 = m.G1
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+77816)
	a = m.M
	b = Q
	goto a
H:
	R = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[53])))
	D = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[54])))
	bb = *(*int32)(unsafe.Add(a, uint32(D)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ba, D, bb)
	a = m.M
	if u == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		k = u
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
	k = u
	goto i
I:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto o
	}
	bc = m.G11
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, T, bd)
	a = m.M
	if be != 0 {
		goto J
	}
	b = 957
	goto a
o:
	U = Fn2376(m, D)
	a = m.M
	if U != 0 {
		k = U
		goto i
	}
	b = 957
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
j:
	bp = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[56])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ah == 0 {
		goto K
	}
	br = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, h, ag)
	a = m.M
	d = br
L:
	w = 960
	if d != 0 {
		goto M
	}
	ai = 0
	p = ai
	l = h
	q = w
	r = ai
	goto b
D:
	I = 957
	if 1073741823 < B {
		b = I
		goto a
	}
	af = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		b = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = I
	goto a
f:
	ab = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[53])))
	H = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[55])))
	bl = *(*int32)(unsafe.Add(a, uint32(H)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bk, H, bl)
	a = m.M
	if v == 0 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		h = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ac + 1
	h = v
	goto j
E:
	bj = m.Env.PyObject_GetAttr(m, E, X)
	a = m.M
	F = bj
	goto F
G:
	G = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = F
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto f
N:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto p
	}
	bm = m.G11
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ad, bn)
	a = m.M
	if bo != 0 {
		goto O
	}
	b = 960
	goto a
p:
	ae = Fn2376(m, H)
	a = m.M
	if ae != 0 {
		h = ae
		goto j
	}
	b = 960
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
K:
	bs = m.Env.PyObject_GetAttr(m, h, ag)
	a = m.M
	d = bs
	goto L
M:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bt = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[57])))
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if am == 0 {
		goto P
	}
	bv = m.T0[am].(func(*base.Module, int32, int32) int32)(m, J, al)
	a = m.M
	i = bv
Q:
	if i != 0 {
		goto R
	}
	y = d
	z = 961
	A = 0
	goto g
P:
	bw = m.Env.PyObject_GetAttr(m, J, al)
	a = m.M
	i = bw
	goto Q
R:
	bx = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[58])))
	by = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ao == 0 {
		goto S
	}
	bz = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, i, an)
	a = m.M
	e = bz
T:
	if e != 0 {
		goto U
	}
	p = d
	l = i
	q = 961
	r = 0
	goto b
S:
	bA = m.Env.PyObject_GetAttr(m, i, an)
	a = m.M
	e = bA
	goto T
U:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	bB = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[59])))
	K = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if as == 0 {
		goto V
	}
	bD = m.T0[as].(func(*base.Module, int32, int32) int32)(m, K, ar)
	a = m.M
	f = bD
W:
	if f != 0 {
		goto X
	}
	y = d
	z = 961
	A = e
	goto g
V:
	bE = m.Env.PyObject_GetAttr(m, K, ar)
	a = m.M
	f = bE
	goto W
X:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = m.G43
	if bF == bG {
		goto Y
	}
	j = d
	ax = c | 4
	g = 0
	ay = -2147483645
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	bL = *(*int64)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bL
	bH = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[60])))
	if o == 0 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = az + 1
aa:
	x = m.Env.PyObject_Vectorcall(m, j, ax, ay, o)
	a = m.M
	if g == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	aK = 960
	if x == 0 {
		b = aK
		goto a
	}
	aL = Fn2879(m, l0, x, c+28)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	if aL == 1 {
		goto C
	}
	if aL != 0 {
		b = aK
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aP
	if aP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
Y:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
ab:
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
ac:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	j = L
	ax = c
	g = N
	ay = 4
	goto Z
}
func Fn3651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aZ, b, F, G, H, R, I, S, a0, a1, T, a2, U, a3, V int32
	var l, W, a4, X, a5, Y, n, Z, a6, aa, a7, ab, o, a8, J, a9 int32
	var K, ac, L, ad, ba, f, bb, ae, bc, af, bd, p, q, be, bf, bg int32
	var g, h, i, ag, r, N, O, ah, bh, ai, aj, e, bi, bj, ak, al int32
	var am, an, c, ao, ap, aq, ar, as, bk, s, bl, bm, at, bn, t, au int32
	var av, j, aw, ax, ay, az, aA, aB, d, u, aC, aD, v, aE, aF, w int32
	var aG, aH, x, aI, aJ, y, aK, aL, aM, z, bo, bp, bq, A, aN, aO int32
	var B, aP, aQ, C, aR, aS, D, aT, aU, E, aV, aW, aX, k int32
	var aY, br, bs, bt, P int64
	_, _, _ = bg, bi, bq
	Q = 0
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	F = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == Q {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30144
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, q+122397, b)
	a = m.M
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if E == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	aX = m.G1
	Fn3437(m, aX+44436, 134, aX+976)
	a = m.M
	k = 0
b:
	m.G0 = b + 128
	return k
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30144
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, z+122397, b+32)
	a = m.M
	goto e
c:
	ag = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[64])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[65])))
	if ah < 1 {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bh != 28 {
		goto s
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[65]))) = aj
	e = *(*int32)(unsafe.Add(a, uint32(ai+914116+aj<<2)+2024))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(e))) = P
	bi = m.Env.PyObject_Init(m, e, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ao {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ao + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ap {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aq + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = as + 1
C:
	bk = m.G2
	s = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[68])))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[69])))
	t = Fn3643(m, bl, bk+2099, bm, c, at, at, bn)
	a = m.M
	if t == 0 {
		j = c
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = t
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av == 0 {
		aA = c
		aB = t
		goto t
	}
	d = t
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		k = d
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		k = d
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = d
	goto b
o:
	if l2 != 2 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	ba = m.G61
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	if f < 1073741824 {
		goto F
	}
	bb = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
G:
	bc = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
u:
	p = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	g = p
	h = p
	i = p
	goto c
p:
	a0 = m.G1
	a1 = Fn3632(m, l3, l1+l2<<2, b+64, b+96, l2, G, a0+44503)
	a = m.M
	if a1 < 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T != 0 {
		l = T
		goto H
	}
	a2 = m.G61
	U = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < U {
		goto I
	}
	a3 = m.G61
	*(*int32)(unsafe.Add(a, uint32(a3))) = U + 1
I:
	V = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	l = V
H:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W != 0 {
		n = W
		goto J
	}
	a4 = m.G61
	X = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < X {
		goto K
	}
	a5 = m.G61
	*(*int32)(unsafe.Add(a, uint32(a5))) = X + 1
K:
	Y = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	n = Y
J:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z != 0 {
		o = Z
		goto L
	}
	a6 = m.G61
	aa = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < aa {
		goto M
	}
	a7 = m.G61
	*(*int32)(unsafe.Add(a, uint32(a7))) = aa + 1
M:
	ab = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	o = ab
L:
	if 1 < uint32(l2) {
		g = n
		h = l
		i = o
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a8 == 0 {
		aM = l2
		goto r
	}
	J = l2 + 1
	if J == 2 {
		g = n
		h = l
		i = o
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if a9 == 0 {
		aM = J
		goto r
	}
	g = n
	h = l
	i = o
	goto c
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto p
v:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto q
P:
	af = m.G61
	*(*int32)(unsafe.Add(a, uint32(af))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	if 1073741821 < f {
		goto u
	}
	bd = m.G61
	*(*int32)(unsafe.Add(a, uint32(bd))) = f + 3
	goto u
F:
	ae = m.G61
	*(*int32)(unsafe.Add(a, uint32(ae))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	if f != 1073741823 {
		goto P
	}
	goto G
t:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	d = aB
	goto d
j:
	aw = m.G1
	Fn3437(m, aw+44436, 134, aw+976)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		d = 0
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	az = 0
	if ay != 0 {
		d = az
		goto d
	}
	aA = j
	aB = az
	goto t
s:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+152))
	ak = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto x
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		j = al
		goto j
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	j = an
	goto j
}
func Fn4224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aQ, b, aR, y, z, H, aS, aT, i, r, aU, aV, aW, s, I int32
	var c, aX, J, aY, K, aZ, t, a0, a1, a2, L, N, a3, k, O, P int32
	var a4, Q, a5, A, a6, n, R, S, a7, a8, a9, T, h, ba, bb, B int32
	var C, U, V, W, X, Y, o, l, Z, aa, g, ab, ac, ad, ae, af int32
	var ag, ah, bc, bd, j, ai, D, aj, ak, al, be, am, bf, an, bg, bh int32
	var ao, ap, aq, bi, ar, bj, as, bk, bl, e, bm, bn, bo, bp, at, au int32
	var av, aw, bq, ax, br, ay, bs, bt, f, az, aA, aB, bu, bv, u, aC int32
	var E, aD, aE, aF, aG, aH, bw, aI, bx, aJ, by, bz, F, v, w, aK int32
	var aL, d, aM, p, x, aN, aO, aP, q int32
	var bA int64
	_, _ = aW, a2
	G = 0
	aQ = m.G0
	b = aQ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aR = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	if l3 == G {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 10803
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122975
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+122397, b)
	a = m.M
b:
	aP = m.G1
	Fn3995(m, aP+10761, 130, aP+2258)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
k:
	if k != 0 {
		goto v
	}
	d = 132
a:
	aM = m.G1
	Fn3995(m, aM+10761, d, aM+2258)
	a = m.M
	p = 0
w:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		q = p
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		q = p
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		q = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = p
	goto d
x:
	a3 = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	k = a3
	goto k
y:
	if i == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
e:
	aX = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[71])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if K == 0 {
		goto x
	}
	aZ = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	k = aZ
	goto k
i:
	if l2 != 1 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto e
j:
	aS = m.G1
	aT = Fn4207(m, l3, l1+l2<<2, b+56, b+52, l2, y, aS+10803)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aT < 0 {
		goto y
	}
	if l2 != 0 {
		c = i
		goto e
	}
	if i != 0 {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 10803
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122975
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, r+122397, b+32)
	a = m.M
	goto b
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
v:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	a4 = m.G5
	if k != a4 {
		goto c
	}
	Q = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[72])))
	A = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[73])))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, A, a6)
	a = m.M
	if n == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		h = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
	h = n
m:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bb = m.G43
	if ba == bb {
		goto C
	}
	Y = b + 60
	o = h
	l = 0
	Z = -2147483648
D:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	g = Fn3987(m, o, Y, Z)
	a = m.M
	if l == aa {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	af = 133
	if g == 0 {
		d = af
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
E:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483647), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto g
	}
	D = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		ak = D
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj
F:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if j == 0 {
		d = af
		goto a
	}
	be = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[71])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if an == 0 {
		goto G
	}
	bg = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, j)
	a = m.M
	ao = bg
H:
	if 0 <= ao {
		goto I
	}
	v = j
	w = 133
J:
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		d = w
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		d = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = w
	goto a
c:
	bw = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[71])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aJ == 0 {
		goto K
	}
	by = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	F = by
L:
	if F != 0 {
		p = F
		goto w
	}
	d = 137
	goto a
B:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto o
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, S, a8)
	a = m.M
	if a9 != 0 {
		goto M
	}
	d = 133
	goto a
o:
	T = Fn3998(m, A)
	a = m.M
	if T != 0 {
		h = T
		goto m
	}
	d = 133
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
C:
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
O:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	Y = b + 56
	o = B
	l = C
	Z = 1
	goto D
G:
	bh = m.Env.PyObject_SetAttr(m, c, am, j)
	a = m.M
	ao = bh
	goto H
I:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	bi = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[75])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if as == 0 {
		goto P
	}
	bk = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	e = bk
Q:
	if e != 0 {
		goto R
	}
	d = 134
	goto a
P:
	bl = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	e = bl
	goto Q
R:
	bm = m.G31
	if e == bm {
		goto r
	}
	bn = m.G30
	if e == bn {
		goto r
	}
	bo = m.G5
	if e != bo {
		goto S
	}
r:
	bp = m.G31
	au = base.B2i32(e == bp)
T:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if au == 0 {
		goto c
	}
	bq = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[71])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ay == 0 {
		goto U
	}
	bs = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	f = bs
V:
	az = 135
	if f == 0 {
		d = az
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
W:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	u = m.Env.PyObject_VectorcallMethod(m, bv, b+56, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto h
	}
	E = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		aE = E
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD
X:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if u == 0 {
		d = az
		goto a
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
S:
	at = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= at {
		au = at
		goto T
	}
	v = e
	w = 134
	goto J
U:
	bt = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	f = bt
	goto V
K:
	bz = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	F = bz
	goto L
}
func Fn4747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, N, bm, O, P, Z, Q, aa, R, ab, S, ac, bn, bo, e int32
	var bp, ad, bq, ae, q, af, br, ag, bs, ah, r, ai, bt, aj, bu, ak int32
	var s, al, bv, am, bw, f, t, an, ao, u, ap, aq, ar, v, as, T int32
	var U, V, h, at, bx, au, by, av, aw, ax, ay, az, bz, aA, bA, aB int32
	var w, W, x, X, bB, aC, bC, aD, y, bD, aE, bE, i, bF, aF, aG int32
	var bG, bH, bI, aH, aI, z, aJ, aK, A, aL, aM, B, aN, aO, aP, C int32
	var D, E, aQ, j, k, l, n, aR, F, aS, bJ, aT, aU, g, bK, bL int32
	var aV, aW, aX, aY, c, aZ, a0, a1, a2, bM, G, bN, bO, a3, bP, H int32
	var a4, a5, o, a6, a7, a8, a9, ba, bb, d, I, bc, bd, J, be, bf int32
	var K, bg, bh, L, bi, bj, p int32
	var bk, bQ, bR, Y int64
	_, _, _ = bF, bI, bK
	bl = m.G0
	b = bl - 80
	m.G0 = b
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	N = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	bQ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	if l3 == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O <= -1 {
		goto a
	}
	if O == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 43555
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30144
	bF = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto A
	}
	aF = i + 6181
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 0 {
		goto C
	}
	aG = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, i+122397, b)
	a = m.M
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aP = m.G1
	Fn4407(m, aP+43533, 527, aP+2539)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
h:
	aR = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[80])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[81])))
	if aS < 1 {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bJ != 24 {
		goto r
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[81]))) = aU
	g = *(*int32)(unsafe.Add(a, uint32(aT+921012+aU<<2)+2516))
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(g))) = Y
	bK = m.Env.PyObject_Init(m, g, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a0 + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a1 + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a2 + 1
I:
	bM = m.G2
	G = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[82])))
	bO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[83])))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[84])))
	bP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[85])))
	H = Fn4676(m, bN, bM+2784, bO, c, a3, a3, bP)
	a = m.M
	if H == 0 {
		o = c
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		d = H
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 == 0 {
		ba = c
		bb = H
		goto s
	}
	d = H
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		p = d
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		p = d
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	p = d
	goto b
d:
	aQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	j = C
	k = D
	l = E
	n = aQ
	goto h
J:
	if e == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
m:
	f = 0
	switch l2 {
	case 0:
		goto K
	case 1:
		T = f
		U = f
		V = f
		goto t
	case 2:
		aq = f
		ar = f
		goto u
	case 3:
		ao = f
		goto v
	case 4:
		goto L
	default:
		goto z
	}
n:
	bn = m.G1
	bo = Fn4667(m, l3, l1+l2<<2, b+32, b+64, l2, O, bn+43555)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bo < 0 {
		goto J
	}
	if e != 0 {
		q = e
		goto M
	}
	bp = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ad {
		goto N
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = ad + 1
N:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	q = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af != 0 {
		r = af
		goto O
	}
	br = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ag {
		goto P
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ag + 1
P:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	r = ah
O:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai != 0 {
		s = ai
		goto Q
	}
	bt = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aj {
		goto R
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = aj + 1
R:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	s = ak
Q:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al != 0 {
		j = q
		k = s
		l = r
		n = al
		goto h
	}
	bv = m.G30
	am = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < am {
		C = q
		D = s
		E = r
		goto d
	}
	bw = m.G30
	*(*int32)(unsafe.Add(a, uint32(bw))) = am + 1
	C = q
	D = s
	E = r
	goto d
o:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto n
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto o
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	goto p
y:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto q
w:
	if W != 0 {
		y = W
		goto W
	}
	bB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aC {
		goto X
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = aC + 1
X:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	y = aD
W:
	if X != 0 {
		j = w
		k = y
		l = x
		n = X
		goto h
	}
	bD = m.G30
	aE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aE {
		C = w
		D = y
		E = x
		goto d
	}
	bE = m.G30
	*(*int32)(unsafe.Add(a, uint32(bE))) = aE + 1
	C = w
	D = y
	E = x
	goto d
x:
	bz = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aA {
		goto Y
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aA + 1
Y:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	w = ax
	W = ay
	x = aB
	X = az
	goto w
K:
	bx = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < au {
		goto Z
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = au + 1
Z:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = 0
	ax = av
	ay = aw
	az = aw
	goto x
t:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	if U == 0 {
		ax = h
		ay = T
		az = V
		goto x
	}
	w = h
	W = T
	x = U
	X = V
	goto w
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	T = ar
	U = v
	V = aq
	goto t
v:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	aq = ao
	ar = u
	goto u
L:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	ao = t
	goto v
A:
	aF = i + 7131
	goto B
C:
	aG = 0
	goto D
s:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	d = bb
	goto c
i:
	a6 = m.G1
	Fn4407(m, a6+43533, 527, a6+2539)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		d = 0
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	a9 = 0
	if a8 != 0 {
		d = a9
		goto c
	}
	ba = o
	bb = a9
	goto s
r:
	bL = *(*int32)(unsafe.Add(a, uint32(F)+152))
	aV = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if aV != 0 {
		c = aV
		goto E
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		o = aW
		goto i
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	o = aY
	goto i
}
func Fn4749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, N, bm, O, P, Z, Q, aa, R, ab, S, ac, bn, bo, e int32
	var bp, ad, bq, ae, q, af, br, ag, bs, ah, r, ai, bt, aj, bu, ak int32
	var s, al, bv, am, bw, f, t, an, ao, u, ap, aq, ar, v, as, T int32
	var U, V, h, at, bx, au, by, av, aw, ax, ay, az, bz, aA, bA, aB int32
	var w, W, x, X, bB, aC, bC, aD, y, bD, aE, bE, i, bF, aF, aG int32
	var bG, bH, bI, aH, aI, z, aJ, aK, A, aL, aM, B, aN, aO, aP, C int32
	var D, E, aQ, j, k, l, n, aR, F, aS, bJ, aT, aU, g, bK, bL int32
	var aV, aW, aX, aY, c, aZ, a0, a1, a2, bM, G, bN, bO, a3, bP, H int32
	var a4, a5, o, a6, a7, a8, a9, ba, bb, d, I, bc, bd, J, be, bf int32
	var K, bg, bh, L, bi, bj, p int32
	var bk, bQ, bR, Y int64
	_, _, _ = bF, bI, bK
	bl = m.G0
	b = bl - 80
	m.G0 = b
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	N = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	bQ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	if l3 == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O <= -1 {
		goto a
	}
	if O == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 43555
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30144
	bF = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto A
	}
	aF = i + 6181
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 0 {
		goto C
	}
	aG = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, i+122397, b)
	a = m.M
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aP = m.G1
	Fn4407(m, aP+43533, 536, aP+2539)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
h:
	aR = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[86])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[87])))
	if aS < 1 {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bJ != 24 {
		goto r
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[87]))) = aU
	g = *(*int32)(unsafe.Add(a, uint32(aT+921012+aU<<2)+2552))
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(g))) = Y
	bK = m.Env.PyObject_Init(m, g, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a0 + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a1 + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a2 + 1
I:
	bM = m.G2
	G = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[82])))
	bO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[88])))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[84])))
	bP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[85])))
	H = Fn4676(m, bN, bM+2785, bO, c, a3, a3, bP)
	a = m.M
	if H == 0 {
		o = c
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		d = H
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 == 0 {
		ba = c
		bb = H
		goto s
	}
	d = H
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		p = d
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		p = d
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	p = d
	goto b
d:
	aQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	j = C
	k = D
	l = E
	n = aQ
	goto h
J:
	if e == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
m:
	f = 0
	switch l2 {
	case 0:
		goto K
	case 1:
		T = f
		U = f
		V = f
		goto t
	case 2:
		aq = f
		ar = f
		goto u
	case 3:
		ao = f
		goto v
	case 4:
		goto L
	default:
		goto z
	}
n:
	bn = m.G1
	bo = Fn4667(m, l3, l1+l2<<2, b+32, b+64, l2, O, bn+43555)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bo < 0 {
		goto J
	}
	if e != 0 {
		q = e
		goto M
	}
	bp = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ad {
		goto N
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = ad + 1
N:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	q = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af != 0 {
		r = af
		goto O
	}
	br = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ag {
		goto P
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ag + 1
P:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	r = ah
O:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai != 0 {
		s = ai
		goto Q
	}
	bt = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aj {
		goto R
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = aj + 1
R:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	s = ak
Q:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al != 0 {
		j = q
		k = s
		l = r
		n = al
		goto h
	}
	bv = m.G30
	am = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < am {
		C = q
		D = s
		E = r
		goto d
	}
	bw = m.G30
	*(*int32)(unsafe.Add(a, uint32(bw))) = am + 1
	C = q
	D = s
	E = r
	goto d
o:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto n
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto o
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	goto p
y:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto q
w:
	if W != 0 {
		y = W
		goto W
	}
	bB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aC {
		goto X
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = aC + 1
X:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	y = aD
W:
	if X != 0 {
		j = w
		k = y
		l = x
		n = X
		goto h
	}
	bD = m.G30
	aE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aE {
		C = w
		D = y
		E = x
		goto d
	}
	bE = m.G30
	*(*int32)(unsafe.Add(a, uint32(bE))) = aE + 1
	C = w
	D = y
	E = x
	goto d
x:
	bz = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aA {
		goto Y
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aA + 1
Y:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	w = ax
	W = ay
	x = aB
	X = az
	goto w
K:
	bx = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < au {
		goto Z
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = au + 1
Z:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = 0
	ax = av
	ay = aw
	az = aw
	goto x
t:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	if U == 0 {
		ax = h
		ay = T
		az = V
		goto x
	}
	w = h
	W = T
	x = U
	X = V
	goto w
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	T = ar
	U = v
	V = aq
	goto t
v:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	aq = ao
	ar = u
	goto u
L:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	ao = t
	goto v
A:
	aF = i + 7131
	goto B
C:
	aG = 0
	goto D
s:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	d = bb
	goto c
i:
	a6 = m.G1
	Fn4407(m, a6+43533, 536, a6+2539)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		d = 0
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	a9 = 0
	if a8 != 0 {
		d = a9
		goto c
	}
	ba = o
	bb = a9
	goto s
r:
	bL = *(*int32)(unsafe.Add(a, uint32(F)+152))
	aV = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if aV != 0 {
		c = aV
		goto E
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		o = aW
		goto i
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	o = aY
	goto i
}
func Fn4751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, N, bm, O, P, Z, Q, aa, R, ab, S, ac, bn, bo, e int32
	var bp, ad, bq, ae, q, af, br, ag, bs, ah, r, ai, bt, aj, bu, ak int32
	var s, al, bv, am, bw, f, t, an, ao, u, ap, aq, ar, v, as, T int32
	var U, V, h, at, bx, au, by, av, aw, ax, ay, az, bz, aA, bA, aB int32
	var w, W, x, X, bB, aC, bC, aD, y, bD, aE, bE, i, bF, aF, aG int32
	var bG, bH, bI, aH, aI, z, aJ, aK, A, aL, aM, B, aN, aO, aP, C int32
	var D, E, aQ, j, k, l, n, aR, F, aS, bJ, aT, aU, g, bK, bL int32
	var aV, aW, aX, aY, c, aZ, a0, a1, a2, bM, G, bN, bO, a3, bP, H int32
	var a4, a5, o, a6, a7, a8, a9, ba, bb, d, I, bc, bd, J, be, bf int32
	var K, bg, bh, L, bi, bj, p int32
	var bk, bQ, bR, Y int64
	_, _, _ = bF, bI, bK
	bl = m.G0
	b = bl - 80
	m.G0 = b
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	N = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	bQ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	if l3 == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O <= -1 {
		goto a
	}
	if O == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 43555
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30144
	bF = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto A
	}
	aF = i + 6181
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 0 {
		goto C
	}
	aG = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, i+122397, b)
	a = m.M
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aP = m.G1
	Fn4407(m, aP+43533, 545, aP+2539)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
h:
	aR = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[89])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[90])))
	if aS < 1 {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bJ != 24 {
		goto r
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[90]))) = aU
	g = *(*int32)(unsafe.Add(a, uint32(aT+921012+aU<<2)+2588))
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(g))) = Y
	bK = m.Env.PyObject_Init(m, g, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a0 + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a1 + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a2 + 1
I:
	bM = m.G2
	G = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[82])))
	bO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[91])))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[84])))
	bP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[85])))
	H = Fn4676(m, bN, bM+2786, bO, c, a3, a3, bP)
	a = m.M
	if H == 0 {
		o = c
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		d = H
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 == 0 {
		ba = c
		bb = H
		goto s
	}
	d = H
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		p = d
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		p = d
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	p = d
	goto b
d:
	aQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	j = C
	k = D
	l = E
	n = aQ
	goto h
J:
	if e == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
m:
	f = 0
	switch l2 {
	case 0:
		goto K
	case 1:
		T = f
		U = f
		V = f
		goto t
	case 2:
		aq = f
		ar = f
		goto u
	case 3:
		ao = f
		goto v
	case 4:
		goto L
	default:
		goto z
	}
n:
	bn = m.G1
	bo = Fn4667(m, l3, l1+l2<<2, b+32, b+64, l2, O, bn+43555)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bo < 0 {
		goto J
	}
	if e != 0 {
		q = e
		goto M
	}
	bp = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ad {
		goto N
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = ad + 1
N:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	q = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af != 0 {
		r = af
		goto O
	}
	br = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ag {
		goto P
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ag + 1
P:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	r = ah
O:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai != 0 {
		s = ai
		goto Q
	}
	bt = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aj {
		goto R
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = aj + 1
R:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	s = ak
Q:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al != 0 {
		j = q
		k = s
		l = r
		n = al
		goto h
	}
	bv = m.G30
	am = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < am {
		C = q
		D = s
		E = r
		goto d
	}
	bw = m.G30
	*(*int32)(unsafe.Add(a, uint32(bw))) = am + 1
	C = q
	D = s
	E = r
	goto d
o:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto n
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto o
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	goto p
y:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto q
w:
	if W != 0 {
		y = W
		goto W
	}
	bB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aC {
		goto X
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = aC + 1
X:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	y = aD
W:
	if X != 0 {
		j = w
		k = y
		l = x
		n = X
		goto h
	}
	bD = m.G30
	aE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aE {
		C = w
		D = y
		E = x
		goto d
	}
	bE = m.G30
	*(*int32)(unsafe.Add(a, uint32(bE))) = aE + 1
	C = w
	D = y
	E = x
	goto d
x:
	bz = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aA {
		goto Y
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aA + 1
Y:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	w = ax
	W = ay
	x = aB
	X = az
	goto w
K:
	bx = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < au {
		goto Z
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = au + 1
Z:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = 0
	ax = av
	ay = aw
	az = aw
	goto x
t:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	if U == 0 {
		ax = h
		ay = T
		az = V
		goto x
	}
	w = h
	W = T
	x = U
	X = V
	goto w
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	T = ar
	U = v
	V = aq
	goto t
v:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	aq = ao
	ar = u
	goto u
L:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	ao = t
	goto v
A:
	aF = i + 7131
	goto B
C:
	aG = 0
	goto D
s:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	d = bb
	goto c
i:
	a6 = m.G1
	Fn4407(m, a6+43533, 545, a6+2539)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		d = 0
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	a9 = 0
	if a8 != 0 {
		d = a9
		goto c
	}
	ba = o
	bb = a9
	goto s
r:
	bL = *(*int32)(unsafe.Add(a, uint32(F)+152))
	aV = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if aV != 0 {
		c = aV
		goto E
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		o = aW
		goto i
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	o = aY
	goto i
}
func Fn6498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aS, b, aT, y, z, G, aU, aV, h, r, aW, aX, aY, s, H int32
	var c, I, aZ, A, a0, n, J, t, a1, a2, a3, K, L, N, a4, a5 int32
	var a6, O, P, g, a7, a8, B, C, Q, R, S, T, o, U, k, V int32
	var W, i, X, Y, Z, aa, a9, ab, ba, ac, bb, bc, ad, ae, af, bd int32
	var ag, be, ah, bf, bg, d, u, ai, bh, aj, bi, ak, bj, bk, l, bl int32
	var bm, j, al, am, an, ao, ap, aq, bn, ar, bo, as, bp, bq, at, au int32
	var av, br, aw, bs, ax, bt, bu, f, ay, az, aA, bv, bw, aB, aC, D int32
	var aD, aE, aF, aG, E, aH, aI, aJ, aK, v, w, aL, aM, aN, aO, e int32
	var aP, p, x, aQ, aR, q int32
	var bx int64
	_, _ = aY, a3
	F = 0
	aS = m.G0
	b = aS - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	aT = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	if l3 == F {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 109232
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122975
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+122397, b)
	a = m.M
b:
	P = m.G1
	Fn6319(m, P+108740, 162, P+2662)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		q = p
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		q = p
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = p
	goto c
a:
	aP = m.G1
	Fn6319(m, aP+108740, e, aP+2662)
	a = m.M
	p = 0
	goto j
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = m.G43
	if a7 == a8 {
		goto u
	}
	o = g
	U = b + 60
	k = 0
	V = -2147483648
v:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = Fn6312(m, o, U, V)
	a = m.M
	if k == W {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if i != 0 {
		goto w
	}
	e = 163
	goto a
x:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto l
	}
	a4 = m.G11
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, N, a5)
	a = m.M
	if a6 != 0 {
		goto y
	}
	e = 163
	goto a
z:
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	I = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[93])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[94])))
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, A, a0)
	a = m.M
	if n == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		g = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
	g = n
	goto d
h:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto f
i:
	aU = m.G1
	aV = Fn6475(m, l3, l1+l2<<2, b+56, b+52, l2, y, aU+109232)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aV < 0 {
		goto z
	}
	if l2 != 0 {
		c = h
		goto f
	}
	if h != 0 {
		c = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 109232
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122975
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+122397, b+32)
	a = m.M
	goto b
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto i
l:
	O = Fn6322(m, A)
	a = m.M
	if O != 0 {
		g = O
		goto d
	}
	e = 163
	goto a
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
u:
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
C:
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	o = B
	U = b + 56
	k = C
	V = 1
	goto v
w:
	a9 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[95])))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+76))
	if ac == 0 {
		goto E
	}
	bb = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, i)
	a = m.M
	ad = bb
F:
	if 0 <= ad {
		goto G
	}
	v = 163
	w = i
H:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		e = v
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		e = v
		goto a
	}
	aN = v
	aO = w
I:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	e = aN
	goto a
E:
	bc = m.Env.PyObject_SetAttr(m, c, ab, i)
	a = m.M
	ad = bc
	goto F
G:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	bd = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[96])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ah == 0 {
		goto J
	}
	bf = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	d = bf
K:
	u = 164
	if d == 0 {
		e = u
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
L:
	bh = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[97])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ak == 0 {
		goto M
	}
	bj = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	l = bj
N:
	if l == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	j = m.Env.PyObject_VectorcallMethod(m, bm, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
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
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if j == 0 {
		e = u
		goto a
	}
	bn = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[99])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bo)+76))
	if as == 0 {
		goto P
	}
	bp = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, j)
	a = m.M
	at = bp
Q:
	if 0 <= at {
		goto R
	}
	v = 164
	w = j
	goto H
J:
	bg = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	d = bg
	goto K
M:
	bk = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	l = bk
	goto N
O:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		e = u
		goto a
	}
	E = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		aI = E
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		e = u
		goto a
	}
	aI = aH
S:
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	aK = 164
	if aJ != 0 {
		e = aK
		goto a
	}
	aN = aK
	aO = d
	goto I
P:
	bq = m.Env.PyObject_SetAttr(m, c, ar, j)
	a = m.M
	at = bq
	goto Q
R:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	br = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[95])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ax == 0 {
		goto T
	}
	bt = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	f = bt
U:
	ay = 165
	if f == 0 {
		e = ay
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
V:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aB = m.Env.PyObject_VectorcallMethod(m, bw, b+56, int32(-2147483647), aA)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto g
	}
	D = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		aE = D
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD
W:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if aB == 0 {
		e = ay
		goto a
	}
	p = aB
	goto j
T:
	bu = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	f = bu
	goto U
}
func Fn7180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, b, r, s, ab, o, p, ac, ad, e, ae, t, af, u, g, ag int32
	var ah, ai, v, w, x, y, z, A, aj, B, h, C, i, D, ak, E int32
	var F, j, al, am, G, H, I, J, c, K, L, an, q, ao, N, ap int32
	var k, O, P, f, Q, R, S, T, U, V, d, l, W, X, Y, Z int32
	var n int32
	var aq int64
	_, _ = ai, al
	aa = m.G0
	b = aa - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	if l2 == 0 {
		goto f
	}
	o = m.Env.PyDict_Size(m, l2)
	a = m.M
	if o <= -1 {
		goto a
	}
	if o == 0 {
		goto f
	}
	p = 0
	ac = m.G1
	ad = Fn7084(m, l2, p, b+32, b+44, p, o, ac+7119)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ad < p {
		goto l
	}
	if e != 0 {
		h = e
		goto m
	}
	ae = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= t {
		goto g
	}
	A = t
n:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = A + 1
g:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	h = B
m:
	C = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[102])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[103])))
	if D < 1 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ak != 88 {
		goto h
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[103]))) = F
	j = *(*int32)(unsafe.Add(a, uint32(E+937076+F<<2)+2424))
	base.MemoryFill(m, j, int32(0), int32(88))
	al = m.Env.PyObject_Init(m, j, i)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	c = j
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < L {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
q:
	an = m.G2
	q = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[104])))
	N = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[105])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[106])))
	k = Fn7111(m, an+4347, ao, c, N, N, ap)
	a = m.M
	if k == 0 {
		f = c
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		d = k
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P == 0 {
		U = c
		V = k
		goto i
	}
	d = k
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Y {
		n = d
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	if Z != 0 {
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	n = d
e:
	m.G0 = b + 48
	return n
a:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		goto j
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
j:
	z = m.G1
	Fn6832(m, z+7103, 596, z+1435)
	a = m.M
	n = 0
	goto e
l:
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	if s < 0 {
		goto r
	}
	af = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(af)))
	if u < 1073741824 {
		A = u
		goto n
	}
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 7119
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30144
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, g+122397, b)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = V
	goto b
c:
	Q = m.G1
	Fn6832(m, Q+7103, 596, Q+1435)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		d = 0
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	T = 0
	if S != 0 {
		d = T
		goto b
	}
	U = f
	V = T
	goto i
h:
	am = *(*int32)(unsafe.Add(a, uint32(i)+152))
	G = m.T0[am].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	if G != 0 {
		c = G
		goto o
	}
	H = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		f = H
		goto c
	}
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	f = J
	goto c
}
func Fn8406(m *base.Module, l0 int32) {
	a := m.M
	var a1, a2, a3, a4, a5, a6, a7, b, K, L, c, N, O, d, P, Q int32
	var e, R, S, f, T, U, g, V, W, h, X, Y, i, Z, aa, j int32
	var ab, ac, k, ad, ae, l, af, ag, n, ah, ai, o, aj, ak, p, al int32
	var am, q, an, ao, r, ap, aq, s, ar, as, t, at, au, u, av, aw int32
	var v, ax, ay, w, az, aA, x, aB, aC, y, aD, aE, z, aF, aG, A int32
	var aH, aI, B, aJ, aK, C, aL, aM, D, aN, aO, E, aP, aQ, F, aR int32
	var aS, G, aT, aU, H, aV, aW, I, aX, aY, a8, aZ, J, a9, a0, ba int32
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+196))
	if a2 == 0 {
		goto a
	}
	a3 = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if a3 != 0 {
		goto a
	}
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+24))
	if a6 != a4+5227 {
		goto a
	}
	a7 = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if a7 != 0 {
		goto I
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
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
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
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
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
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
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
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
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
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
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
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
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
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
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		goto F
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aU
	if aU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto H
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aY
	if aY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	a8 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[107])))
	if 7 < J {
		goto J
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if a9 != 144 {
		goto J
	}
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[107]))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(a0+947764+J<<2+952))) = l0
	return
I:
	return
J:
	ba = *(*int32)(unsafe.Add(a, uint32(aZ)+160))
	m.T0[ba].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto I
}
func Fn8811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, b, d, a2, a3, L, a4, a5, a6, N, a7, v, a8, h, a9, ba int32
	var i, O, P, Q, R, S, z, T, bb, e, j, A, U, bc, V, bd int32
	var be, bf, B, C, W, X, Y, Z, r, aa, k, ab, ac, D, ad, ae int32
	var af, ag, ah, ai, bg, aj, ak, al, l, bh, bi, bj, bk, am, an, n int32
	var ao, ap, bl, bm, aq, ar, as, E, at, au, f, av, aw, bn, F, bo int32
	var s, ax, ay, bp, bq, br, az, aA, aB, aC, g, bs, bt, G, H, aD int32
	var aE, aF, aG, t, o, aH, aI, bu, aJ, u, aK, aL, aM, aN, bv, bw int32
	var w, aO, aP, aQ, aR, aS, aT, I, aU, bx, aV, x, aW, aX, p, q int32
	var aY, aZ, c, J, by, a0, y, K int32
	a1 = m.G0
	b = a1 - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		K = 0
	}
h:
	m.G0 = b + 16
	return K
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8639(m, l0)
	a = m.M
	K = y
	goto h
a:
	J = 0
	by = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if by == J {
		y = J
		goto b
	}
	a0 = m.G1
	Fn8789(m)
	a = m.M
	Fn8628(m, a0+58222, c, a0+726)
	a = m.M
	y = J
	goto b
c:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		c = q
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = q
	goto a
i:
	bh = m.G31
	if l == bh {
		goto j
	}
	bi = m.G30
	if l == bi {
		goto j
	}
	bj = m.G5
	if l != bj {
		goto z
	}
j:
	bk = m.G31
	an = base.B2i32(l == bk)
A:
	if an == 0 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
C:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	aq = m.Env.PyObject_VectorcallMethod(m, bm, b+8, int32(-2147483647), ap)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if aq != 0 {
		goto D
	}
	c = 431
	goto a
E:
	al = 429
	if e == 0 {
		c = al
		goto a
	}
	p = e
	q = al
	goto c
F:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		c = v
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		c = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = v
	goto a
y:
	if l2 != 0 {
		goto G
	}
	c = 433
	goto a
x:
	a3 = m.G5
	if l2 == a3 {
		goto H
	}
	L = 422
	if l2 == 0 {
		c = L
		goto a
	}
	a4 = m.G1
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetString(m, a6, a4+34003)
	a = m.M
	c = L
	goto a
H:
	N = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	v = 428
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[109])))
	h = Fn8617(m, a8, b+8, 1)
	a = m.M
	if h == 0 {
		c = v
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[108])))
	i = Fn8772(m, h, ba)
	a = m.M
	if i == 0 {
		goto F
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		e = z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = bb
J:
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		V = A
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = bc
K:
	bd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(bd))) = V
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = m.G43
	if be == bf {
		goto L
	}
	r = e
	aa = b + 12
	k = 0
	ab = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	ac = 0
	D = Fn8626(m, r, aa, ab, ac)
	a = m.M
	if k == ac {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if D != 0 {
		goto N
	}
	c = 429
	goto a
L:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
O:
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
P:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	r = B
	aa = b + 8
	k = C
	ab = 2
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	l = D
	goto i
G:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = bg
	goto i
z:
	am = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= am {
		an = am
		goto A
	}
	c = 430
	goto a
e:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = m.G43
	if bs == bt {
		goto Q
	}
	t = g
	o = 0
	aH = b + 12
	aI = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	aJ = 0
	u = Fn8626(m, t, aH, aI, aJ)
	a = m.M
	if o == aJ {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if u != 0 {
		goto S
	}
	p = f
	q = 432
	goto c
B:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		y = aA
		goto b
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	y = aC
	goto b
D:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = av + 1
T:
	aw = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[111])))
	F = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[112])))
	bo = *(*int32)(unsafe.Add(a, uint32(F)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bn, F, bo)
	a = m.M
	if s == 0 {
		goto U
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		g = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ax + 1
	g = s
	goto e
U:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto s
	}
	bp = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ay, bq)
	a = m.M
	if br != 0 {
		goto V
	}
	p = f
	q = 432
	goto c
s:
	az = Fn8635(m, F)
	a = m.M
	if az != 0 {
		g = az
		goto e
	}
	p = f
	q = 432
	goto c
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
Q:
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aD {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aD + 1
W:
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aE + 1
X:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	t = G
	o = H
	aH = b + 8
	aI = 2
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	w = m.Env.PyObject_VectorcallMethod(m, bw, b+8, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	if w == 0 {
		c = 432
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aU {
		aV = I
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aU + 1
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = bx
Y:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = aV
	goto h
}
func Fn8814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bQ, c, bR, as, aa, bS, at, bT, bU, l, bV, au, bW, av, bX, bY int32
	var q, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, bZ, aH, b0, aI int32
	var b1, b2, d, aJ, b3, b4, aK, aL, aM, J, K, b5, aN, b6, ab, L int32
	var N, O, aO, b, P, I, ac, n, o, h, e, b7, b8, aP, b9, ad int32
	var aQ, ae, aR, aS, af, ag, aT, aU, ca, cb, cc, aV, aW, aX, aY, aZ int32
	var a0, a1, ah, f, a2, a3, i, a4, cd, a5, a6, g, a7, a8, a9, ba int32
	var j, bb, ce, bc, bd, k, be, bf, bg, bh, ai, bi, bj, cf, bk, cg int32
	var bl, ch, bm, ci, cj, aj, ak, al, bn, ck, cl, cm, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, am, r, s, p, t, u, v, w, by, bz int32
	var Q, R, S, T, U, V, bA, bB, x, W, X, Y, Z, bC, bD, bE int32
	var an, bF, bG, bH, bI, bJ, ao, ap, aq, ar, C, D, E, F, bK, bL int32
	var y, z, A, B, bM, bN, bO, bP, G, H int32
	_ = cm
	bQ = m.G0
	c = bQ - 16
	m.G0 = c
	bR = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[114])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if at == 0 {
		goto z
	}
	bT = m.T0[at].(func(*base.Module, int32, int32) int32)(m, l1, as)
	a = m.M
	l = bT
A:
	if l != 0 {
		goto B
	}
	bE = 495
C:
	an = 0
	bF = bE
	bG = an
	bH = an
	bI = an
D:
	bJ = m.G1
	Fn8628(m, bJ+26592, bF, bJ+726)
	a = m.M
	ao = 0
	ap = bG
	aq = bH
	ar = bI
E:
	if ap == 0 {
		y = c
		z = ao
		A = aq
		B = ar
		goto d
	}
	C = ao
	D = ap
	E = aq
	F = ar
e:
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		y = c
		z = C
		A = E
		B = F
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		y = c
		z = C
		A = E
		B = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	y = c
	z = C
	A = E
	B = F
d:
	if A == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bM {
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	if B == 0 {
		G = y
		H = z
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bO {
		G = y
		H = z
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bP
	if bP != 0 {
		G = y
		H = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	G = y
	H = z
a:
	m.G0 = G + 16
	return H
z:
	bU = m.Env.PyObject_GetAttr(m, l1, as)
	a = m.M
	l = bU
	goto A
B:
	bV = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[114])))
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if av == 0 {
		goto F
	}
	bX = m.T0[av].(func(*base.Module, int32, int32) int32)(m, l2, au)
	a = m.M
	q = bX
G:
	aw = 495
	ax = 0
	if q != 0 {
		goto H
	}
	ay = 0
	bo = l
	bp = aw
	bq = ax
	br = ay
	bs = ay
I:
	bt = 0
	r = bt
	s = bt
	p = bo
	t = bp
	u = bq
	v = br
	w = bs
b:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if r == 0 {
		x = s
		W = t
		X = u
		Y = v
		Z = w
		goto g
	}
	Q = r
	R = s
	S = t
	T = u
	U = v
	V = w
J:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bA {
		x = R
		W = S
		X = T
		Y = U
		Z = V
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bB
	if bB != 0 {
		x = R
		W = S
		X = T
		Y = U
		Z = V
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	x = R
	W = S
	X = T
	Y = U
	Z = V
g:
	if x == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	bF = W
	bG = X
	bH = Y
	bI = Z
	goto D
F:
	bY = m.Env.PyObject_GetAttr(m, l2, au)
	a = m.M
	q = bY
	goto G
n:
	am = 0
	r = bu
	s = am
	p = bv
	t = bw
	u = bx
	v = am
	w = am
	goto b
H:
	az = Fn8815(m, l, q)
	a = m.M
	if az < 0 {
		bu = q
		bv = l
		bw = aw
		bx = ax
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if az == 0 {
		goto K
	}
	aE = m.G30
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		G = c
		H = aE
		goto a
	}
	aG = m.G30
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	G = c
	H = aG
	goto a
K:
	bZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[114])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aI == 0 {
		goto L
	}
	b1 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, l1, aH)
	a = m.M
	d = b1
M:
	if d != 0 {
		goto N
	}
	bE = 498
	goto C
L:
	b2 = m.Env.PyObject_GetAttr(m, l1, aH)
	a = m.M
	d = b2
	goto M
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = m.G20
	if aJ == b3 {
		goto O
	}
	b4 = m.G21
	if aJ != b4 {
		goto P
	}
O:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK <= 1073741823 {
		goto Q
	}
	b = d
	P = 0
	I = 0
i:
	ac = 0
	n = ac
	o = P
	h = ac
	e = ac
q:
	if I != 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b7 != b8 {
		goto S
	}
	if aP <= o {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b9+o<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aQ < 1073741824 {
		aS = aQ
		af = ad
		goto r
	}
	ag = ad
s:
	ah = o + 1
	f = ag
T:
	if n == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	i = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if i != 0 {
		goto U
	}
	aj = 499
	ak = h
	al = e
t:
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 55502
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, bn+76502, c)
	a = m.M
	bo = b
	bp = aj
	bq = f
	br = ak
	bs = al
	goto I
u:
	if 1073741823 < ab {
		b = L
		P = N
		I = O
		goto i
	}
	aO = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		b = L
		P = N
		I = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = L
	P = N
	I = O
	goto i
P:
	J = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if J != 0 {
		goto V
	}
	K = 0
	Q = d
	R = K
	S = 498
	T = K
	U = K
	V = K
	goto J
Q:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	aM = 0
	ab = aL
	L = d
	N = aM
	O = aM
	goto u
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b5)+112))
	if aN == 0 {
		bu = d
		bv = J
		bw = 498
		bx = 0
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = b6
	L = J
	N = -1
	O = aN
	goto u
v:
	cf = m.G30
	bk = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < bk {
		goto W
	}
	cg = m.G30
	*(*int32)(unsafe.Add(a, uint32(cg))) = bk + 1
W:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	ch = m.G30
	if 1073741823 < bl {
		C = ch
		D = f
		E = g
		F = k
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	ci = m.G30
	if bm != 0 {
		C = ci
		D = f
		E = g
		F = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	cj = m.G30
	C = cj
	D = f
	E = g
	F = k
	goto e
c:
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
w:
	aY = m.G31
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		a1 = aY
		goto X
	}
	a0 = m.G31
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	a1 = a0
X:
	ao = a1
	ap = n
	aq = h
	ar = e
	goto E
R:
	aT = m.T0[I].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aT != 0 {
		ah = o
		f = aT
		goto T
	}
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto c
	}
	ca = m.G22
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = Fn8650(m, aU, cb)
	a = m.M
	if cc != 0 {
		goto Y
	}
	aV = 0
	r = aV
	s = aV
	p = b
	t = 498
	u = n
	v = h
	w = e
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(af))) = aS + 1
	ag = af
	goto s
S:
	if aP <= o {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b+16+o<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aR {
		ag = ae
		goto s
	}
	aS = aR
	af = ae
	goto r
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a4 + 1
Z:
	cd = m.Env.PyObject_GetOptionalAttr(m, l1, f, c+8)
	a = m.M
	if cd != 0 {
		goto aa
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a5 + 1
ab:
	g = i
ac:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if h == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if j != 0 {
		goto ad
	}
	aj = 500
	ak = g
	al = e
	goto t
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a6 != 0 {
		g = a6
		goto ac
	}
	r = i
	s = 0
	p = b
	t = 499
	u = f
	v = h
	w = e
	goto b
ad:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
ae:
	ce = m.Env.PyObject_GetOptionalAttr(m, l2, f, c+12)
	a = m.M
	if ce != 0 {
		goto af
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bc + 1
ag:
	k = j
ah:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if e == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if ai != 0 {
		goto ai
	}
	aj = 501
	ak = g
	al = k
	goto t
af:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bd != 0 {
		k = bd
		goto ah
	}
	r = 0
	s = j
	p = b
	t = 500
	u = f
	v = g
	w = e
	goto b
ai:
	if g != ai {
		goto aj
	}
	if k == ai {
		n = f
		o = ah
		h = g
		e = k
		goto q
	}
aj:
	bi = 0
	bj = Fn8815(m, g, k)
	a = m.M
	if !(bi <= bj) {
		r = bi
		s = 0
		p = b
		t = 504
		u = f
		v = g
		w = k
		goto b
	}
	if bj == 0 {
		n = f
		o = ah
		h = g
		e = k
		goto q
	}
	goto v
	goto v
}
func Fn9337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, g, aT, w, x, Q, y, R, z, S, A, T, B, U, C int32
	var V, D, aU, aV, W, aW, X, aX, Y, d, aY, aZ, Z, a0, a1, a2 int32
	var a3, aa, a4, a5, a6, E, a7, F, a8, e, G, ab, ac, H, ad, ae int32
	var af, h, ag, ah, I, ai, J, aj, K, ak, L, al, a9, am, ba, an int32
	var N, bb, ao, bc, bd, be, ap, bf, bg, f, bh, aq, ar, bi, bj, bk int32
	var c, bl, bm, i, as, j, at, au, k, av, aw, l, ax, ay, az, aA int32
	var n, aB, aC, o, aD, aE, O, p, bn, bo, bp, q, aF, aG, r, aH int32
	var aI, s, aJ, aK, t, aL, aM, u, aN, aO, v, aP, aQ, aR int32
	var P, bq, br, bs int64
	_, _, _ = bh, bk, bp
	aS = m.G0
	b = aS - 128
	m.G0 = b
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	g = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	bq = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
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
		goto u
	case 6:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 8058
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 30144
	bh = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto B
	}
	aq = f + 6181
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	if l2 < 3 {
		goto D
	}
	ar = 6
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, f+122397, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aR = m.G1
	Fn8947(m, aR+8024, 519, aR+918)
	a = m.M
c:
	m.G0 = b + 128
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 8058
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30144
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, p+122397, b+32)
	a = m.M
	goto d
a:
	bl = m.G57
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	i = 0
	Fn8996(m, bm, i, i, i)
	a = m.M
	as = m.G1
	Fn8947(m, as+8024, 522, as+918)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if j == i {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if k == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if n == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
o:
	e = 1
	switch l2 + -3 {
	case 0:
		ah = e
		I = 0
		ai = e
		goto w
	case 1:
		ae = e
		af = e
		goto x
	case 2:
		ac = e
		goto y
	case 3:
		goto F
	default:
		goto A
	}
p:
	D = 0
	aU = m.G1
	aV = Fn9245(m, l3, l1+l2<<2, b+64, D, b+96, l2, w, aU+8058, D)
	a = m.M
	if aV < D {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W != 0 {
		d = W
		goto G
	}
	aW = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < X {
		goto H
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = X + 1
H:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	d = Y
G:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aY != 0 {
		goto I
	}
	aZ = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Z {
		goto J
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = Z + 1
J:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a2 != 0 {
		goto K
	}
	a3 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < aa {
		goto L
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = aa + 1
L:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
K:
	if 2 < uint32(l2) {
		c = d
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 != 0 {
		goto M
	}
	O = l2
	goto j
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto q
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto r
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto s
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	goto t
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	goto u
M:
	E = l2 + 1
	if E == 3 {
		c = d
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if a7 == 0 {
		O = E
		goto j
	}
	F = l2 + 2
	if F == 3 {
		c = d
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if a8 == 0 {
		O = F
		goto j
	}
	c = d
	goto a
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	if I != 0 {
		N = I
		goto W
	}
	a9 = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < am {
		goto X
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = am + 1
X:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	N = an
W:
	if ah == 0 {
		goto Y
	}
	bb = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ao {
		goto Z
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ao + 1
Z:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
Y:
	if ai == 0 {
		c = N
		goto a
	}
	be = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ap {
		goto aa
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ap + 1
aa:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bg
	c = N
	goto a
x:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	ah = af
	I = h
	ai = ae
	goto w
y:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	ae = ac
	af = 0
	goto x
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	ac = 0
	goto y
B:
	aq = f + 7131
	goto C
D:
	ar = 3
	goto E
}
func Fn9896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aO, b, aP, A, B, O, aQ, aR, g, r, aS, aT, aU, s, P int32
	var C, Q, aV, aW, c, R, t, aX, aY, aZ, S, T, U, a0, V, a1 int32
	var W, a2, a3, d, D, E, F, a4, X, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, u, Y, Z, bg, bh, k, G, aa, ab, H, bi, bj int32
	var l, ac, bk, ad, bl, bm, v, ae, af, ag, ah, I, ai, aj, ak, al int32
	var am, an, bn, J, bo, n, ao, ap, bp, bq, br, aq, h, i, ar, as int32
	var at, au, f, bs, bt, K, L, av, aw, ax, ay, az, o, aA, bu, aB int32
	var w, aC, aD, aE, aF, e, x, aG, aH, p, aI, y, aJ, aK, j, z int32
	var aL, aM, aN, q int32
	var bv int64
	_, _ = aU, aZ
	N = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aP = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == N {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 49736
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122975
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, t+122397, b)
	a = m.M
b:
	aN = m.G1
	Fn9856(m, aN+49717, 20, aN+1890)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		q = j
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		q = j
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		q = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = j
	goto c
y:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
z:
	a0 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[121])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if W == 0 {
		goto A
	}
	a2 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = a2
B:
	D = 0
	E = 24
	if d == D {
		h = E
		i = D
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = m.G17
	if F != a4 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
E:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[123])))
	k = Fn9898(m, b+92, bh)
	a = m.M
	if k == 0 {
		h = E
		i = D
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	H = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	if l == 0 {
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		ad = l
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	bk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ad = bk
G:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[127])))
	v = m.Env.PyObject_VectorcallMethod(m, bm, b+64, int32(-2147483645), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if v != 0 {
		goto H
	}
	p = 23
f:
	aI = m.G1
	Fn9856(m, aI+49717, p, aI+1890)
	a = m.M
	y = 0
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		j = y
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		j = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = y
	goto d
J:
	if g == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[120])))
	c = Fn9852(m, aW)
	a = m.M
	if c != 0 {
		goto y
	}
	R = m.G1
	Fn9856(m, R+49717, 22, R+1890)
	a = m.M
	j = Q
	goto d
j:
	if l2 != 1 {
		goto x
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	C = s
	goto g
k:
	aQ = m.G1
	aR = Fn9897(m, l3, l1+l2<<2, b+64, b+60, l2, A, aQ+49736)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR < 0 {
		goto J
	}
	if l2 != 0 {
		C = g
		goto g
	}
	if g != 0 {
		C = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 49736
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122975
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, r+122397, b+32)
	a = m.M
	goto b
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto k
A:
	a3 = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = a3
	goto B
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		p = e
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		p = e
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		p = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = e
	goto f
h:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bt = m.G43
	if bs == bt {
		goto M
	}
	az = b + 68
	o = f
	aA = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	bu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	aB = Fn9854(m, o, az, aA)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if aB != 0 {
		y = aB
		goto I
	}
	e = 27
	goto a
e:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if i == 0 {
		e = h
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		e = h
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		e = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = h
	goto a
C:
	a5 = m.G36
	if F != a5 {
		goto O
	}
	a6 = m.G36
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
	a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = a8
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	if u != 0 {
		goto E
	}
	h = E
	i = d
	goto e
O:
	a9 = m.G35
	if F == a9 {
		ba = m.G35
		bb = *(*int32)(unsafe.Add(a, uint32(ba)+44))
		bc = m.T0[bb].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		u = bc
		goto s
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[122])))
	bf = m.Env.PyObject_Format(m, d, be)
	a = m.M
	u = bf
	goto s
F:
	h = 23
	i = k
	goto e
H:
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	an = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[128])))
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[129])))
	bo = *(*int32)(unsafe.Add(a, uint32(J)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bn, J, bo)
	a = m.M
	if n == am {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		f = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
	f = n
	goto h
P:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto u
	}
	bp = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ap, bq)
	a = m.M
	if br != 0 {
		goto Q
	}
	e = 27
	goto a
u:
	aq = Fn9862(m, J)
	a = m.M
	if aq != 0 {
		f = aq
		goto h
	}
	e = 27
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
M:
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < av {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = av + 1
R:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
S:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	az = b + 64
	o = L
	aA = 2
	goto N
}
func Fn9904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aW, b, aX, B, C, K, aY, aZ, g, v, a0, a1, a2, w, L int32
	var l, N, a3, D, a4, n, O, x, a5, a6, a7, P, Q, R, a8, a9 int32
	var ba, S, T, h, bb, U, V, W, X, Y, Z, aa, bc, E, bd, o int32
	var ab, ac, be, bf, bg, ad, i, ae, af, ag, ah, bh, F, bi, p, ai int32
	var aj, bj, bk, bl, ak, al, am, an, j, ao, ap, aq, ar, bm, G, bn int32
	var q, as, at, bo, bp, bq, au, d, br, av, bs, aw, bt, bu, f, y int32
	var ax, bv, bw, H, I, ay, az, aA, aB, r, k, aC, aD, bx, z, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, s, t, aP, aQ, aR, aS int32
	var c, aT, e, A, aU, aV, u int32
	var by int64
	_, _ = a2, a7
	J = 0
	aW = m.G0
	b = aW - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aX = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	if l3 == J {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 77652
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 122975
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, x+122397, b)
	a = m.M
c:
	T = m.G1
	Fn9856(m, T+77633, 41, T+1890)
	a = m.M
	u = 0
d:
	m.G0 = b + 64
	return u
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == 0 {
		u = e
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		u = e
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		u = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = e
	goto d
a:
	aT = m.G1
	Fn9856(m, aT+77633, c, aT+1890)
	a = m.M
	e = 0
	goto b
f:
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	U = m.Env.PySequence_Contains(m, h, bb)
	a = m.M
	if 0 <= U {
		goto A
	}
	s = 43
	t = h
k:
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		c = s
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		c = s
		goto a
	}
	aR = s
	aS = t
B:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	c = aR
	goto a
C:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto l
	}
	a8 = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, R, a9)
	a = m.M
	if ba != 0 {
		goto D
	}
	c = 43
	goto a
E:
	if g == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
g:
	N = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[128])))
	D = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[131])))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a3, D, a4)
	a = m.M
	if n == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		h = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	h = n
	goto f
i:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	l = w
	goto g
j:
	aY = m.G1
	aZ = Fn9897(m, l3, l1+l2<<2, b+56, b+52, l2, B, aY+77652)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aZ < 0 {
		goto E
	}
	if l2 != 0 {
		l = g
		goto g
	}
	if g != 0 {
		l = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 77652
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 122975
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, v+122397, b+32)
	a = m.M
	goto c
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto j
l:
	S = Fn9862(m, D)
	a = m.M
	if S != 0 {
		h = S
		goto f
	}
	c = 43
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
A:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if U != 1 {
		goto H
	}
	X = m.G31
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		e = X
		goto b
	}
	Z = m.G31
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	e = Z
	goto b
H:
	aa = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[128])))
	E = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[132])))
	bd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bc, E, bd)
	a = m.M
	if o == 0 {
		goto I
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		i = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	i = o
n:
	ae = m.Env.PyObject_IsInstance(m, l, i)
	a = m.M
	if ae != -1 {
		goto J
	}
	s = 46
	t = i
	goto k
I:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto o
	}
	be = m.G11
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ac, bf)
	a = m.M
	if bg != 0 {
		goto K
	}
	c = 46
	goto a
o:
	ad = Fn9862(m, E)
	a = m.M
	if ad != 0 {
		i = ad
		goto n
	}
	c = 46
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
J:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if ae == 0 {
		goto L
	}
	ah = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[128])))
	F = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[131])))
	bi = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bh, F, bi)
	a = m.M
	if p == 0 {
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		j = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ai + 1
	j = p
q:
	ao = m.Env.PyObject_Size(m, j)
	a = m.M
	if ao != -1 {
		goto N
	}
	s = 50
	t = j
	goto k
L:
	al = m.G30
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		e = al
		goto b
	}
	an = m.G30
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	e = an
	goto b
M:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto r
	}
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, aj, bk)
	a = m.M
	if bl != 0 {
		goto O
	}
	c = 50
	goto a
r:
	ak = Fn9862(m, F)
	a = m.M
	if ak != 0 {
		j = ak
		goto q
	}
	c = 50
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
N:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if 99 < ao {
		goto e
	}
	ar = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[128])))
	G = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[131])))
	bn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bm, G, bn)
	a = m.M
	if q == 0 {
		goto P
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		d = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	d = q
t:
	br = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[133])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if aw == 0 {
		goto Q
	}
	bt = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, d, av)
	a = m.M
	f = bt
R:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto S
	}
	if 1073741823 < y {
		goto u
	}
	ax = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bw = m.G43
	if bv == bw {
		goto T
	}
	r = f
	k = 0
	aC = b + 60
	aD = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	bx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	z = Fn9854(m, r, aC, aD)
	a = m.M
	if k == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if z != 0 {
		goto V
	}
	c = 51
	goto a
S:
	if y <= 1073741823 {
		goto W
	}
	c = 51
	goto a
e:
	aK = m.G31
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		e = aK
		goto b
	}
	aM = m.G31
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	e = aM
	goto b
P:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bo = m.G11
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, at, bp)
	a = m.M
	if bq != 0 {
		goto X
	}
	c = 51
	goto a
w:
	au = Fn9862(m, G)
	a = m.M
	if au != 0 {
		d = au
		goto t
	}
	c = 51
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
Q:
	bu = m.Env.PyObject_GetAttr(m, d, av)
	a = m.M
	f = bu
	goto R
T:
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = az + 1
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	r = H
	k = I
	aC = b + 56
	aD = 2
	goto U
V:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
W:
	aN = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	aO = 51
	if aN != 0 {
		c = aO
		goto a
	}
	aR = aO
	aS = d
	goto B
}
func Fn10605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aR, b, aS, y, z, G, aT, aU, i, p, aV, aW, aX, q, H int32
	var c, aY, I, aZ, J, a0, r, a1, a2, a3, K, L, a4, j, a5, a6 int32
	var N, O, P, Q, a7, a8, R, a9, ba, k, S, T, U, V, bb, W int32
	var bc, X, bd, be, d, Y, bf, bg, Z, A, bh, aa, ab, bi, bj, bk int32
	var bl, bm, bn, bo, bp, ac, ad, bq, f, ae, af, br, ag, bs, ah, bt int32
	var bu, ai, aj, ak, bv, al, bw, am, bx, by, g, bz, an, ao, bA, bB int32
	var bC, bD, ap, s, aq, ar, bE, as, bF, at, bG, bH, h, au, av, aw int32
	var bI, bJ, t, ax, B, ay, az, aA, aB, aC, aD, aE, aF, u, v, aG int32
	var aH, w, x, aI, aJ, C, D, e, aK, E, aL, l, n, aM, aN, aO int32
	var o int32
	var bK, bL, bM, aP, aQ int64
	var bN, bO float64
	_, _ = aX, a3
	F = 0
	aR = m.G0
	b = aR - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	aS = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	if l3 == F {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 77174
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 122975
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, r+122397, b)
	a = m.M
b:
	aO = m.G1
	Fn10459(m, aO+77153, 220, aO+1733)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
k:
	if j != 0 {
		goto t
	}
	e = 234
a:
	aK = m.G1
	Fn10459(m, aK+77153, e, aK+1733)
	a = m.M
	E = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL == E {
		o = E
		goto d
	}
	l = aL
	n = E
l:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		o = n
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = n
	goto d
u:
	a4 = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	j = a4
	goto k
v:
	if i == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
e:
	aY = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[135])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if J == 0 {
		goto u
	}
	a0 = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	j = a0
	goto k
i:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = H + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto e
j:
	aT = m.G1
	aU = Fn10565(m, l3, l1+l2<<2, b+56, b+52, l2, y, aT+77174)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU < 0 {
		goto v
	}
	if l2 != 0 {
		c = i
		goto e
	}
	if i != 0 {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 77174
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 122975
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, p+122397, b+32)
	a = m.M
	goto b
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
t:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[136])))
	N = Fn10584(m, j, a6)
	a = m.M
	if 0 <= N {
		goto y
	}
	w = j
	x = 234
z:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		e = x
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		e = x
		goto a
	}
	C = w
	D = x
m:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	e = D
	goto a
y:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if N == 0 {
		goto A
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	R = 235
	a9 = m.G25
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	k = Fn10456(m, ba, b+60, -2147483647)
	a = m.M
	if k == Q {
		e = R
		goto a
	}
	S = 0
	Fn10491(m, k, S, S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		e = R
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	V = 235
	if U != 0 {
		e = V
		goto a
	}
	C = k
	D = V
	goto m
A:
	bb = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[135])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if X == 0 {
		goto B
	}
	bd = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	d = bd
C:
	if d != 0 {
		goto D
	}
	e = 236
	goto a
B:
	be = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	d = be
	goto C
D:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G36
	bg = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[137])))
	if Y != bf {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A&1 == 0 {
		goto F
	}
	bh = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	f = bh
c:
	if f != 0 {
		goto G
	}
	w = d
	x = 236
	goto z
H:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aa != 0 {
		goto I
	}
	ad = ac
J:
	bq = m.Env.PyLong_FromLong(m, ad+-1)
	a = m.M
	f = bq
	goto c
E:
	bn = m.G35
	if Y != bn {
		goto K
	}
	bN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bo = m.Env.PyFloat_FromDouble(m, base.F64_add(bN, float64(-1)))
	a = m.M
	f = bo
	goto c
F:
	aa = A & 2
	ab = int32(uint32(A) >> 3)
	if ab == 1 {
		goto H
	}
	if ab != 2 {
		goto L
	}
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	aP = bL<<30 | bM
	if aa != 0 {
		goto M
	}
	aQ = aP
N:
	bi = m.Env.PyLong_FromLongLong(m, aQ+-1)
	a = m.M
	f = bi
	goto c
L:
	bj = m.G36
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+48))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bm = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	f = bm
	goto c
M:
	aQ = 0 - aP
	goto N
K:
	bp = m.Env.PyNumber_InPlaceSubtract(m, d, Z)
	a = m.M
	f = bp
	goto c
I:
	ad = 0 - ac
	goto J
G:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	br = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[135])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bs)+76))
	if ah == 0 {
		goto O
	}
	bt = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, f)
	a = m.M
	ai = bt
P:
	if 0 <= ai {
		goto Q
	}
	u = f
	v = 236
R:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		e = v
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH == 0 {
		C = u
		D = v
		goto m
	}
	e = v
	goto a
O:
	bu = m.Env.PyObject_SetAttr(m, c, ag, f)
	a = m.M
	ai = bu
	goto P
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bv = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[135])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if am == 0 {
		goto S
	}
	bx = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	g = bx
T:
	if g != 0 {
		goto U
	}
	e = 237
	goto a
S:
	by = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	g = by
	goto T
U:
	bz = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[136])))
	if g != an {
		goto V
	}
	s = 1
f:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if s == 0 {
		goto g
	}
	bE = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[138])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if at == 0 {
		goto W
	}
	bG = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	h = bG
X:
	au = 238
	if h == 0 {
		e = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av + 1
Y:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	t = m.Env.PyObject_VectorcallMethod(m, bJ, b+56, int32(-2147483647), aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto h
	}
	B = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		az = B
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto h
	}
	az = ay
Z:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if t == 0 {
		e = au
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		l = c
		n = aD
		goto l
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	l = c
	n = aF
	goto l
V:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = m.G36
	if ao == bA {
		bB = *(*int32)(unsafe.Add(a, uint32(g)+8))
		s = bB & 1
		goto f
	}
	bC = m.G35
	if ao == bC {
		bO = *(*float64)(unsafe.Add(a, uint32(g)+8))
		s = base.F64_eq(bO, float64(0))
		goto f
	}
	bD = m.Env.PyObject_RichCompare(m, g, an, int32(2))
	a = m.M
	ap = Fn10589(m, bD)
	a = m.M
	if 0 <= ap {
		s = ap
		goto f
	}
	u = g
	v = 237
	goto R
W:
	bH = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	h = bH
	goto X
}
func Fn11247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aQ, b, L, C, D, N, E, O, F, P, aR, aS, Q, aT, R int32
	var aU, S, p, aV, G, aW, q, T, H, I, U, J, V, aX, W, aY int32
	var X, l, aZ, Y, Z, a0, a1, a2, g, a3, aa, n, c, a4, ab, a5 int32
	var a6, i, ac, ad, ae, a7, r, a8, af, a9, ba, e, ag, ah, ai, aj int32
	var bb, bc, bd, be, j, ak, al, bf, am, bg, bh, k, an, ao, bi, bj int32
	var ap, bk, aq, bl, bm, d, ar, as, bn, bo, at, au, K, av, aw, ax int32
	var ay, s, t, az, aA, h, aB, f, u, aC, aD, v, aE, aF, w, aG int32
	var aH, aI, x, bp, bq, br, y, aJ, aK, z, aL, aM, A, aN, aO, aP int32
	var o int32
	var bs, bt int64
	_, _, _ = aZ, a2, br
	B = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == B {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto f
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 47837
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30144
	aZ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto x
	}
	Y = l + 6181
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 2 {
		goto z
	}
	Z = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, l+122397, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aP = m.G1
	Fn11106(m, aP+47808, 488, aP+2201)
	a = m.M
	o = 0
e:
	m.G0 = b + 96
	return o
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 47837
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30144
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, x+122397, b+32)
	a = m.M
	goto f
c:
	a3 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[143])))
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ab == 0 {
		goto B
	}
	a5 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	i = a5
C:
	if i != 0 {
		goto D
	}
	h = 489
a:
	aB = m.G1
	Fn11106(m, aB+47808, h, aB+2201)
	a = m.M
	f = 0
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		o = f
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		o = f
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		o = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = f
	goto e
l:
	switch l2 + -2 {
	case 0:
		H = B
		goto q
	case 1:
		goto E
	default:
		goto w
	}
m:
	aR = m.G1
	aS = Fn11177(m, l3, l1+l2<<2, b+64, b+80, l2, C, aR+47837)
	a = m.M
	if aS < 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		p = Q
		goto F
	}
	aT = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < R {
		goto G
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = R + 1
G:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	p = S
F:
	if 1 < uint32(l2) {
		g = p
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aV == 0 {
		aI = l2
		goto p
	}
	G = l2 + 1
	if G == 2 {
		g = p
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+80+G<<2)))
	if aW == 0 {
		aI = G
		goto p
	}
	g = p
	goto c
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	goto m
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto n
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto o
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	if H != 0 {
		g = H
		goto c
	}
	aX = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < W {
		goto M
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = W + 1
M:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	g = X
	goto c
E:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	H = q
	goto q
x:
	Y = l + 7131
	goto y
z:
	Z = 2
	goto A
B:
	a6 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	i = a6
	goto C
D:
	ac = m.Env.PySequence_Contains(m, i, n)
	a = m.M
	if 0 <= ac {
		goto O
	}
	s = i
	t = 489
P:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		h = t
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		h = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = t
	goto a
O:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ac != 1 {
		goto Q
	}
	a8 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[143])))
	if r == 0 {
		goto R
	}
	a9 = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	e = a9
S:
	if e != 0 {
		goto T
	}
	h = 490
	goto a
Q:
	bf = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[144])))
	if r == 0 {
		goto U
	}
	bg = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	k = bg
V:
	if k != 0 {
		goto W
	}
	h = 491
	goto a
R:
	ba = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	e = ba
	goto S
T:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	if ai == 0 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj == 0 {
		goto s
	}
	bb = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, n)
	a = m.M
	j = bb
t:
	if j != 0 {
		goto X
	}
	s = e
	t = 490
	goto P
s:
	if ah == 0 {
		goto Y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if bc != 0 {
		bd = Fn11248(m, e, n)
		a = m.M
		j = bd
		goto t
	}
Y:
	be = Fn11249(m, e, n)
	a = m.M
	j = be
	goto t
X:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		f = j
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		f = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
	goto b
U:
	bh = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	k = bh
	goto V
W:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	bi = m.G5
	if k == bi {
		goto Z
	}
	bj = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[144])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aq == 0 {
		goto aa
	}
	bl = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	d = bl
ab:
	ar = 492
	if d == 0 {
		h = ar
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	at = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483645), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto k
	}
	K = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		aw = K
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto k
	}
	aw = av
ad:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if at != 0 {
		f = at
		goto b
	}
	h = ar
	goto a
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ay + 1
	f = g
	goto b
aa:
	bm = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	d = bm
	goto ab
}
func Fn11257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aX, b, aY, F, G, S, aZ, a0, h, u, a1, a2, a3, v, T int32
	var c, a4, U, a5, V, a6, w, a7, a8, a9, W, X, ba, f, Y, bb int32
	var H, bc, p, Z, aa, bd, be, bf, ab, g, bg, ac, bh, ad, bi, bj int32
	var i, ae, af, ag, ah, ai, aj, ak, al, am, bk, an, bl, ao, bm, bn int32
	var d, I, bo, ap, aq, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var x, bA, J, y, ar, e, as, bB, bC, bD, at, j, au, av, aw, ax int32
	var bE, bF, q, bG, bH, z, ay, az, aA, aB, aC, aD, r, aE, aF, aG int32
	var K, L, N, aH, aI, aJ, aK, s, A, O, P, Q, aL, aM, aN, aO int32
	var B, C, D, aP, aQ, k, l, aR, n, o, aS, aT, E, aU, aV, aW int32
	var t int32
	var bI int64
	_, _ = a3, a9
	R = 0
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	aY = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == R {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 6058
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 122975
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, w+122397, b)
	a = m.M
a:
	aW = m.G1
	Fn11106(m, aW+6029, 552, aW+2201)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
l:
	if f != 0 {
		goto D
	}
	k = 0
	l = 553
b:
	aR = m.G1
	Fn11106(m, aR+6029, l, aR+2201)
	a = m.M
	n = k
	o = 0
m:
	if n == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		t = o
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		t = o
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		t = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = o
	goto c
E:
	ba = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	f = ba
	goto l
F:
	if h == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	a4 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[147])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if V == 0 {
		goto E
	}
	a6 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	f = a6
	goto l
j:
	if l2 != 1 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	c = v
	goto e
k:
	aZ = m.G1
	a0 = Fn11177(m, l3, l1+l2<<2, b+64, b+52, l2, F, aZ+6058)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 < 0 {
		goto F
	}
	if l2 != 0 {
		c = h
		goto e
	}
	if h != 0 {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 6058
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122975
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, u+122397, b+32)
	a = m.M
	goto a
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto k
D:
	Y = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[148])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[149])))
	bc = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bb, H, bc)
	a = m.M
	if p == 0 {
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		g = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
	g = p
n:
	bg = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[150])))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ad == 0 {
		goto J
	}
	bi = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, g, ac)
	a = m.M
	i = bi
K:
	ae = 553
	if i == 0 {
		K = g
		L = f
		N = ae
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	ah = 0
	ai = Fn11229(m, f, i)
	a = m.M
	if ai < ah {
		aH = ah
		aI = f
		aJ = i
		aK = ae
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if ai != 0 {
		goto L
	}
	r = 0
g:
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		n = r
		o = aE
		goto m
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	n = r
	o = aG
	goto m
s:
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		k = C
		l = D
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		k = C
		l = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = C
	l = D
	goto b
t:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if s == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	if O == 0 {
		k = P
		l = Q
		goto b
	}
	B = O
	C = P
	D = Q
	goto s
p:
	s = aH
	A = aI
	O = aJ
	P = 0
	Q = aK
	goto t
f:
	aH = K
	aI = L
	aJ = 0
	aK = N
	goto p
v:
	K = 0
	L = f
	N = 553
	goto f
I:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto M
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, aa, be)
	a = m.M
	if bf == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ab = Fn11122(m, H)
	a = m.M
	if ab == 0 {
		goto v
	}
	g = ab
	goto n
J:
	bj = m.Env.PyObject_GetAttr(m, g, ac)
	a = m.M
	i = bj
	goto K
L:
	bk = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[151])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ao == 0 {
		goto N
	}
	bm = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	d = bm
O:
	if d != 0 {
		goto P
	}
	k = 0
	l = 556
	goto b
N:
	bn = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	d = bn
	goto O
P:
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G17
	if I != bo {
		goto Q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap <= 1073741823 {
		goto R
	}
	e = d
i:
	as = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = Fn11188(m, b+64, 3, bD+69, at<<25>>31+int32(uint32(at)>>2)&7)
	a = m.M
	if j != 0 {
		goto S
	}
	K = 0
	L = e
	N = 555
	goto f
w:
	if 1073741823 < J {
		e = y
		goto i
	}
	ar = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		e = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = y
	goto i
Q:
	bp = m.G36
	if I != bp {
		goto T
	}
	bq = m.G36
	br = *(*int32)(unsafe.Add(a, uint32(bq)+44))
	bs = m.T0[br].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	x = bs
x:
	if x != 0 {
		goto U
	}
	B = d
	C = 0
	D = 556
	goto s
R:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	J = aq
	y = d
	goto w
T:
	bt = m.G35
	if I == bt {
		bu = m.G35
		bv = *(*int32)(unsafe.Add(a, uint32(bu)+44))
		bw = m.T0[bv].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		x = bw
		goto x
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[154])))
	bz = m.Env.PyObject_Format(m, d, by)
	a = m.M
	x = bz
	goto x
U:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	J = bA
	y = x
	goto w
S:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	bE = m.G81
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	q = Fn11117(m, bF, b+60, -2147483647)
	a = m.M
	if q == 0 {
		s = ax
		A = c
		O = 0
		P = j
		Q = 559
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	z = m.Env.PyObject_VectorcallMethod(m, bH, b+56, int32(-2147483646), int32(0))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto z
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if z == 0 {
		k = j
		l = 559
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		r = j
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		r = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = j
	goto g
}
func Fn11270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, L, aT, s, N, B, O, C, P, aU, aV, D, Q, E, R int32
	var t, aW, aX, aY, aZ, a0, S, F, G, T, a1, U, V, H, h, i int32
	var a2, a3, a4, a5, W, c, X, a6, Y, a7, I, a8, l, Z, aa, a9 int32
	var ba, bb, ab, e, bc, ac, bd, ad, be, bf, j, ae, af, bg, bh, u int32
	var ag, ah, ai, aj, ak, al, bi, am, bj, an, bk, bl, k, ao, ap, bm int32
	var bn, aq, bo, ar, bp, bq, d, as, at, br, bs, v, au, J, av, aw int32
	var ax, ay, az, aA, aB, aC, n, aD, aE, w, aF, aG, f, aH, K, aI int32
	var o, p, aJ, aK, g, x, aL, aM, q, y, bt, bu, bv, z, aN, aO int32
	var A, aP, aQ, aR, r int32
	var bw int64
	_, _ = aY, bv
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bw = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto k
	}
	N = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 8820
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30144
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+122397, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aR = m.G1
	Fn11106(m, aR+8791, 679, aR+2201)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 8820
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30144
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+122397, b+32)
	a = m.M
	goto c
A:
	q = h + 2
	goto b
B:
	q = h + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[148])))
	I = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[149])))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a7, I, a8)
	a = m.M
	if l == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		e = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Z + 1
	e = l
m:
	bc = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[158])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ad == 0 {
		goto E
	}
	be = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, ac)
	a = m.M
	j = be
F:
	if j == 0 {
		n = e
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bh, b+56, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if u != 0 {
		goto G
	}
	f = 680
a:
	aH = m.G1
	Fn11106(m, aH+8791, f, aH+2201)
	a = m.M
	K = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aI == K {
		g = K
		goto h
	}
	o = K
	p = aI
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		g = o
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		g = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = o
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		r = g
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		r = g
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = g
	goto e
s:
	S = (2 - l2) & 3
	if S == 0 {
		H = l2
		goto H
	}
	F = l2
	G = b + 72 + l2<<2
	T = S
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a1 == 0 {
		q = F
		goto b
	}
	U = F + 1
	V = T + -1
	if V != 0 {
		F = U
		G = G + 4
		T = V
		goto I
	}
	H = U
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = H
	i = b + 72 + H<<2
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a2 == 0 {
		q = h
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a3 != 0 {
		goto K
	}
	q = h + 1
	goto b
x:
	aZ = m.G1
	a0 = Fn11177(m, l3, N, b+56, b+72, l2, s, aZ+8820)
	a = m.M
	if a0 < 0 {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aU = m.G1
	aV = Fn11177(m, l3, N, b+56, b+72, l2, s, aU+8820)
	a = m.M
	if aV < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto l
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a4 == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a5 == 0 {
		goto B
	}
	W = h + 4
	if W != 2 {
		h = W
		i = i + 16
		goto J
	}
	goto f
n:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	w = 680
	if n == 0 {
		f = w
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		f = w
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		f = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = w
	goto a
u:
	n = 0
	goto n
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto P
	}
	a9 = m.G11
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, aa, ba)
	a = m.M
	if bb == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ab = Fn11122(m, I)
	a = m.M
	if ab == 0 {
		goto u
	}
	e = ab
	goto m
E:
	bf = m.Env.PyObject_GetAttr(m, e, ac)
	a = m.M
	j = bf
	goto F
G:
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	bi = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[144])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if an == 0 {
		goto Q
	}
	bk = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	k = bk
R:
	if k != 0 {
		goto S
	}
	f = 681
	goto a
Q:
	bl = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	k = bl
	goto R
S:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	bm = m.G5
	if k == bm {
		goto i
	}
	bn = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[144])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ar == 0 {
		goto T
	}
	bp = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	d = bp
U:
	as = 682
	if d == 0 {
		f = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	v = m.Env.PyObject_VectorcallMethod(m, bs, b+56, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto j
	}
	J = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		aw = J
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto j
	}
	aw = av
W:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if v == 0 {
		f = as
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		o = aA
		p = c
		goto r
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	o = aC
	p = c
	goto r
T:
	bq = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	d = bq
	goto U
}
func Fn11470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aO, b, S, n, T, y, U, z, V, A, W, B, aP, aQ, C int32
	var X, D, Y, E, Z, o, aR, aS, aT, F, aU, aV, aa, ab, G, H int32
	var aW, I, J, f, g, aX, aY, aZ, a0, ac, a1, a2, h, c, ad, ae int32
	var a3, a4, a5, a6, a7, af, K, a8, ag, ah, a9, ba, bb, bc, ai, bd int32
	var aj, be, bf, L, bg, bh, ak, N, al, am, an, ao, bi, ap, bj, aq int32
	var bk, bl, O, d, bm, ar, bn, bo, p, as, at, au, av, bp, bq, P int32
	var Q, br, aw, ax, i, j, ay, az, q, aA, e, r, aB, aC, s, aD int32
	var aE, t, aF, aG, k, u, bs, bt, bu, v, aH, aI, w, aJ, aK, x int32
	var aL, aM, aN, l int32
	var bv, bw int64
	var bx, by float64
	_, _ = aT, bu
	R = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == R {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto m
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86872
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, o+122397, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aN = m.G1
	Fn11333(m, aN+86828, 64, aN+1070)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 86872
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30144
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, u+122397, b+32)
	a = m.M
	goto b
A:
	k = g + 2
	goto a
B:
	k = g + 3
	goto a
C:
	k = l2 + H
	goto a
e:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[163])))
	if c == ad {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G36
	if ae != a3 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4&-6 != 8 {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = base.B2i32(a5 == 1)
q:
	if K != 0 {
		goto p
	}
E:
	a8 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[164])))
	if c == ag {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G36
	if ah != a9 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba&-6 != 8 {
		goto G
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = base.B2i32(bb == 2)
s:
	if N != 0 {
		goto r
	}
G:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		e = al
		goto f
	}
	an = m.G5
	ao = am + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	P = an
	Q = ao
H:
	br = m.G5
	if 1073741823 < Q {
		i = P
		j = br
		goto t
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = Q + 1
	i = P
	j = aw
t:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		e = j
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		e = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = j
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		l = e
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		l = e
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = e
	goto d
u:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		J = l2
		goto I
	}
	G = b + 80 + l2<<2
	H = 0
J:
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if aW == 0 {
		goto C
	}
	I = H + 1
	if ab^I != 3 {
		G = G + 4
		H = I
		goto J
	}
	J = l2 + I
I:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
K:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX == 0 {
		k = g
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aY != 0 {
		goto L
	}
	k = g + 1
	goto a
x:
	F = 0
	aU = m.G1
	aV = Fn11460(m, l3, T, b+64, F, b+80, l2, n, aU+86872, F)
	a = m.M
	if aV < F {
		goto b
	}
	goto u
m:
	if l2 != 3 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aP = m.G1
	aQ = Fn11460(m, l3, T, b+64, B, b+80, l2, n, aP+86872, B)
	a = m.M
	if aQ < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto u
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto n
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto o
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aZ == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a0 == 0 {
		goto B
	}
	ac = g + 4
	if ac != 3 {
		f = f + 16
		g = ac
		goto K
	}
	goto e
g:
	aA = m.G1
	Fn11333(m, aA+86828, q, aA+1070)
	a = m.M
	e = 0
	goto f
S:
	ax = m.G1
	Fn11333(m, ax+86828, 72, ax+1070)
	a = m.M
	i = d
	j = 0
	goto t
v:
	bm = m.G5
	if d == bm {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	p = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if p == 0 {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bp = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	P = d
	Q = bq
	goto H
r:
	bi = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[166])))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if aq == 0 {
		goto U
	}
	bk = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, ap)
	a = m.M
	O = bk
V:
	if O != 0 {
		d = O
		goto v
	}
	q = 68
	goto g
F:
	bg = m.G35
	if ah != bg {
		goto W
	}
	by = *(*float64)(unsafe.Add(a, uint32(c)+8))
	N = base.F64_eq(by, float64(2))
	goto s
p:
	bc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[167])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aj == 0 {
		goto X
	}
	be = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, h, ai)
	a = m.M
	L = be
Y:
	if L != 0 {
		d = L
		goto v
	}
	q = 66
	goto g
D:
	a6 = m.G35
	if ae == a6 {
		bx = *(*float64)(unsafe.Add(a, uint32(c)+8))
		K = base.F64_eq(bx, float64(1))
		goto q
	}
	a7 = m.Env.PyObject_RichCompare(m, c, ad, int32(2))
	a = m.M
	af = Fn11471(m, a7)
	a = m.M
	if 0 <= af {
		K = af
		goto q
	}
	q = 65
	goto g
X:
	bf = m.Env.PyObject_GetAttr(m, h, ai)
	a = m.M
	L = bf
	goto Y
W:
	bh = m.Env.PyObject_RichCompare(m, c, ag, int32(2))
	a = m.M
	ak = Fn11471(m, bh)
	a = m.M
	if 0 <= ak {
		N = ak
		goto s
	}
	q = 67
	goto g
U:
	bl = m.Env.PyObject_GetAttr(m, h, ap)
	a = m.M
	O = bl
	goto V
}
func Fn12590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, R, aV, o, S, B, T, C, U, D, aW, aX, E, V, F int32
	var W, p, aY, aZ, a0, G, a1, a2, X, H, I, Y, a3, Z, aa, J int32
	var h, i, a4, a5, a6, a7, ab, a8, ac, ad, c, a9, ae, ba, bb, e int32
	var af, ag, bc, bd, ah, f, ai, K, aj, ak, al, be, am, an, L, ao int32
	var bf, ap, bg, aq, bh, bi, d, q, bj, bk, bl, bm, ar, as, at, au int32
	var r, bn, bo, s, av, aw, ax, ay, bp, bq, t, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, j, N, O, aJ, k, u, br, P, Q, v, aK int32
	var g, w, aL, aM, x, aN, aO, l, y, bs, bt, bu, z, aP, aQ, A int32
	var aR, aS, aT, n int32
	var bv int64
	_, _ = a0, bu
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	R = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	bv = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	if l3 == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto d
	}
	if o == 0 {
		goto l
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 56439
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30144
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, p+122397, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aT = m.G1
	Fn12445(m, aT+56396, 136, aT+854)
	a = m.M
	n = 0
f:
	m.G0 = b + 80
	return n
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 56439
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30144
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, y+122397, b+32)
	a = m.M
	goto d
y:
	l = h + 2
	goto a
z:
	l = h + 3
	goto a
g:
	a8 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[170])))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ae == 0 {
		goto A
	}
	ba = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	e = ba
B:
	af = 138
	if e != 0 {
		goto C
	}
	N = 0
	O = af
n:
	aJ = m.G1
	Fn12445(m, aJ+56396, O, aJ+854)
	a = m.M
	k = N
	u = 0
o:
	if k == 0 {
		g = u
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	P = k
	Q = br
	v = u
D:
	if 1073741823 < Q {
		g = v
		goto h
	}
	aK = Q + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aK
	if aK != 0 {
		g = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	g = v
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		n = g
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		n = g
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		n = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = g
	goto f
p:
	X = (2 - l2) & 3
	if X == 0 {
		J = l2
		goto E
	}
	H = l2
	I = b + 72 + l2<<2
	Y = X
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a3 == 0 {
		l = H
		goto a
	}
	Z = H + 1
	aa = Y + -1
	if aa != 0 {
		H = Z
		I = I + 4
		Y = aa
		goto F
	}
	J = Z
E:
	if uint32(l2+1) < 3 {
		goto g
	}
	h = J
	i = b + 72 + J<<2
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a4 == 0 {
		l = h
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a5 != 0 {
		goto H
	}
	l = h + 1
	goto a
v:
	G = 0
	a1 = m.G1
	a2 = Fn12564(m, l3, S, b+56, G, b+72, l2, o, a1+56439, G)
	a = m.M
	if a2 < G {
		goto d
	}
	goto p
l:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto g
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aW = m.G1
	aX = Fn12564(m, l3, S, b+56, D, b+72, l2, o, aW+56439, D)
	a = m.M
	if aX < D {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a6 == 0 {
		goto y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a7 == 0 {
		goto z
	}
	ab = h + 4
	if ab != 2 {
		h = ab
		i = i + 16
		goto G
	}
	goto g
A:
	bb = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	e = bb
	goto B
C:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	ah = 0
	f = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483646), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto k
	}
	K = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		ak = K
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj
N:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if f == 0 {
		N = ah
		O = af
		goto n
	}
	be = m.G5
	if f != be {
		goto O
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		g = am
		goto h
	}
	L = m.G5
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = ao
	P = L
	Q = ao
	v = L
	goto D
O:
	bf = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[172])))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if aq == 0 {
		goto P
	}
	bh = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, f, ap)
	a = m.M
	d = bh
Q:
	q = 141
	if d == 0 {
		j = q
		goto b
	}
	bj = m.G31
	if d == bj {
		goto q
	}
	bk = m.G30
	if d == bk {
		goto q
	}
	bl = m.G5
	if d != bl {
		goto R
	}
q:
	bm = m.G31
	as = base.B2i32(d == bm)
S:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if as == 0 {
		goto T
	}
	if 1073741823 < r {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bo, b+56, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if s != 0 {
		goto V
	}
	j = 142
b:
	N = f
	O = j
	goto n
P:
	bi = m.Env.PyObject_GetAttr(m, f, ap)
	a = m.M
	d = bi
	goto Q
W:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		j = q
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		j = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = q
	goto b
R:
	ar = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ar < 0 {
		goto W
	}
	as = ar
	goto S
c:
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF <= 1073741823 {
		goto X
	}
	k = f
	u = aE
	goto o
t:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto c
T:
	if 1073741823 < r {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	t = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if t != 0 {
		goto Z
	}
	j = 144
	goto b
V:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay == 0 {
		aD = s
		goto t
	}
	goto c
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto c
	}
	aD = t
	goto t
X:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	k = f
	u = aG
	goto o
}
func Fn13158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aU, b, aV, A, B, F, C, aW, aX, k, r, aY, aZ, a0, s int32
	var G, c, a1, H, a2, I, a3, t, a4, a5, a6, J, K, a7, f, L int32
	var N, O, a8, a9, u, P, D, Q, R, S, T, U, ba, V, bb, W int32
	var bc, bd, be, bf, X, Y, Z, aa, bg, ab, bh, bi, ac, bj, ad, bk int32
	var ae, bl, bm, g, p, bn, af, bo, ag, bp, bq, d, ah, br, ai, bs int32
	var bt, bu, bv, v, aj, ak, bw, w, al, am, an, e, bx, ao, by, ap int32
	var bz, bA, aq, bB, ar, bC, bD, as, l, at, au, av, aw, bE, ax, bF int32
	var ay, bG, bH, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, bI, i int32
	var j, aK, aL, x, y, aM, aN, n, aO, aP, h, aQ, o, z, aR, aS int32
	var aT, q int32
	var bJ int64
	_, _ = a0, a6
	E = 0
	aU = m.G0
	b = aU - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aV = m.G1
	bJ = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	if l3 == E {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 84852
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122975
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+122397, b)
	a = m.M
b:
	aT = m.G1
	Fn13086(m, aT+84806, 124, aT+1308)
	a = m.M
	q = 0
e:
	m.G0 = b + 64
	return q
k:
	L = 125
	if f == 0 {
		h = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
v:
	O = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	u = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483646), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto f
	}
	D = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		R = D
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto f
	}
	R = Q
w:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if u == 0 {
		h = L
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	ba = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[179])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if W == 0 {
		goto x
	}
	bc = m.G30
	bd = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, bc)
	a = m.M
	X = bd
y:
	if 0 <= X {
		goto z
	}
	h = 126
a:
	aQ = m.G1
	Fn13086(m, aQ+84806, h, aQ+1308)
	a = m.M
	o = 0
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		q = o
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		q = o
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		q = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = o
	goto e
A:
	a7 = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	f = a7
	goto k
B:
	if k == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
g:
	a1 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[176])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if I == 0 {
		goto A
	}
	a3 = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	f = a3
	goto k
i:
	if l2 != 1 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto g
j:
	C = 0
	aW = m.G1
	aX = Fn13133(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aW+84852, C)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aX < C {
		goto B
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 84852
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122975
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+122397, b+32)
	a = m.M
	goto b
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
x:
	be = m.G30
	bf = m.Env.PyObject_SetAttr(m, c, V, be)
	a = m.M
	X = bf
	goto y
z:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[177])))
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[180])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bg)+76))
	if ab == 0 {
		goto E
	}
	bh = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, Z)
	a = m.M
	ac = bh
F:
	if 0 <= ac {
		goto G
	}
	h = 127
	goto a
E:
	bi = m.Env.PyObject_SetAttr(m, c, aa, Z)
	a = m.M
	ac = bi
	goto F
G:
	bj = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[181])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ae == 0 {
		goto H
	}
	bl = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	g = bl
I:
	p = 128
	if g == 0 {
		h = p
		goto a
	}
	bn = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[182])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ag == 0 {
		goto J
	}
	bp = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	d = bp
K:
	if d != 0 {
		goto L
	}
	ah = 0
	i = ah
	j = ah
c:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if i == 0 {
		n = j
		goto h
	}
	x = i
	y = j
M:
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		n = y
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		n = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = y
h:
	if n == 0 {
		h = p
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		h = p
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		h = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = p
	goto a
H:
	bm = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	g = bm
	goto I
J:
	bq = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	d = bq
	goto K
L:
	br = m.G1
	ai = m.G5
	bs = m.G10
	if d != ai {
		goto N
	}
	aG = ai
	aH = br + 76398
	aI = 0
	aJ = bs
O:
	bI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.Env.PyErr_SetString(m, bI, aH)
	a = m.M
	i = aG
	j = aI
	goto c
N:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = m.G9
	if bt != bu {
		goto P
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if bv != 1 {
		goto Q
	}
	e = d
d:
	bx = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[183])))
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(by)+64))
	if ap == 0 {
		goto R
	}
	bz = m.G1
	bA = m.Env.Py_EnterRecursiveCall(m, bz+19140)
	a = m.M
	if bA == 0 {
		goto S
	}
	i = 0
	j = e
	goto c
o:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = an
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bw = m.G9
	w = Fn13089(m, bw, b+60, -2147483647)
	a = m.M
	if w != 0 {
		goto T
	}
	i = d
	j = 0
	goto c
Q:
	v = m.Env.PyDict_Copy(m, d)
	a = m.M
	if v == 0 {
		i = d
		j = 0
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		e = v
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak == 0 {
		an = v
		goto o
	}
	e = v
	goto d
T:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		e = w
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		e = w
		goto d
	}
	an = w
	goto o
p:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bE = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[184])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bF)+76))
	if ay == 0 {
		goto U
	}
	bG = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, l)
	a = m.M
	az = bG
V:
	aA = 0
	if az < aA {
		x = l
		y = aA
		goto M
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		o = aD
		goto m
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	o = aF
	goto m
R:
	as = m.Env.PyObject_Call(m, g, ao, e)
	a = m.M
	if as != 0 {
		l = as
		goto p
	}
	i = 0
	j = e
	goto c
S:
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, g, ao, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aq != 0 {
		l = aq
		goto p
	}
	bB = m.G1
	ar = 0
	bC = m.G12
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD != 0 {
		i = ar
		j = e
		goto c
	}
	aG = ar
	aH = bB + 55227
	aI = e
	aJ = bC
	goto O
U:
	bH = m.Env.PyObject_SetAttr(m, c, ax, l)
	a = m.M
	az = bH
	goto V
}
func Fn13540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, H, I, J, aX, aY, aZ, K, L, a0, a1, u, N, a2, q int32
	var O, a3, a4, a5, z, P, Q, h, R, n, S, T, a6, A, a7, r int32
	var U, v, a8, a9, ba, V, W, bb, bc, bd, X, f, be, Y, bf, Z int32
	var bg, bh, c, aa, ab, bi, ac, bj, ad, bk, bl, d, bm, bn, B, C int32
	var ae, af, ag, ah, g, ai, e, aj, bo, bp, j, ak, o, al, am, an int32
	var ao, ap, aq, ar, as, at, bq, br, bs, i, bt, bu, D, E, au, av int32
	var aw, ax, s, ay, F, az, t, aA, aB, aC, aD, aE, bv, aF, aG, aH int32
	var aI, aJ, aK, k, p, aL, aM, w, aN, aO, aP, aQ, x, G, aR, l int32
	var aS, aT, aU, aV, y int32
	_, _ = a5, ba
	aW = m.G0
	b = aW - 64
	m.G0 = b
	if l3 == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto k
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if aX&4 == I {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)+52))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	K = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, l3, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	q = K
e:
	if q == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 91938
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, O+122931, b+32)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a:
	V = m.G1
	Fn13446(m, V+91902, 203, V+2762)
	a = m.M
	y = 0
f:
	m.G0 = b + 64
	return y
b:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		y = l
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		y = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	y = l
	goto f
m:
	if 1073741823 < G {
		l = x
		goto b
	}
	aR = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		l = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	l = x
	goto b
g:
	l = 0
	goto b
n:
	aQ = m.G1
	Fn13446(m, aQ+91902, 221, aQ+2762)
	a = m.M
	goto g
h:
	be = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[187])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if Z == 0 {
		goto x
	}
	bg = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, f, Y)
	a = m.M
	c = bg
y:
	if c != 0 {
		goto z
	}
	k = f
	p = 0
c:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if p == 0 {
		goto i
	}
	w = p
A:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aP = m.G1
	Fn13446(m, aP+91902, 221, aP+2762)
	a = m.M
	goto g
B:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto C
	}
	bb = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, W, bc)
	a = m.M
	if bd == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	X = Fn13448(m, A)
	a = m.M
	if X == 0 {
		goto n
	}
	f = X
	goto h
k:
	if l2 != 2 {
		goto D
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
E:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
F:
	T = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[185])))
	A = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[186])))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a6, A, a7)
	a = m.M
	if r == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		f = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = U + 1
	f = r
	goto h
w:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	a0 = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if a0 == L {
		goto a
	}
	a1 = m.Env.PyDict_Next(m, l3, b+44, b+48, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a1 != 1 {
		q = u
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		q = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q = a2
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 91938
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30144
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+122397, b)
	a = m.M
	goto a
x:
	bh = m.Env.PyObject_GetAttr(m, f, Y)
	a = m.M
	c = bh
	goto y
z:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bi = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[188])))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ad == 0 {
		goto G
	}
	bk = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, h, ac)
	a = m.M
	d = bk
H:
	if d == 0 {
		w = c
		goto A
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G43
	if bm == bn {
		goto I
	}
	g = c
	ai = b + 48 | 4
	e = 0
	aj = -2147483646
J:
	bo = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	bp = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[189])))
	if j == 0 {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
L:
	o = m.Env.PyObject_Vectorcall(m, g, ai, aj, j)
	a = m.M
	if e == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if o != 0 {
		goto M
	}
	at = m.G1
	Fn13446(m, at+91902, 221, at+2762)
	a = m.M
	goto g
G:
	bl = m.Env.PyObject_GetAttr(m, h, ac)
	a = m.M
	d = bl
	goto H
I:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ae + 1
N:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
O:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	g = B
	ai = b + 48
	e = C
	aj = 3
	goto J
K:
	if e == 0 {
		k = d
		p = g
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		k = d
		p = g
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		k = d
		p = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = d
	p = g
	goto c
M:
	bq = m.G5
	if o == bq {
		goto P
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[190])))
	i = Fn13436(m, bs)
	a = m.M
	if i == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bu = m.G43
	if bt == bu {
		goto Q
	}
	s = i
	ay = b + 52
	F = 0
	az = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	t = Fn13443(m, s, ay, az, 0)
	a = m.M
	Fn13425(m, F)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if t == 0 {
		goto d
	}
	Fn13514(m, t, 0)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	aE = m.G1
	Fn13446(m, aE+91902, 223, aE+2762)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	x = 0
	G = bv
	goto m
P:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		l = aF
		goto b
	}
	aH = m.G5
	aI = aG + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	x = aH
	G = aI
	goto m
Q:
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
S:
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = av + 1
T:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	s = D
	ay = b + 48
	F = E
	az = 2
	goto R
}
func Fn13708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aT, b, aU, C, D, Q, aV, aW, i, v, aX, aY, aZ, w, R int32
	var E, S, a0, F, a1, o, T, x, a2, a3, a4, U, V, W, a5, a6 int32
	var a7, X, d, a8, Y, a9, Z, ba, bb, c, y, aa, ab, bc, G, bd int32
	var p, ac, ad, be, bf, bg, ae, k, bh, bi, H, I, af, ag, ah, ai int32
	var l, q, aj, ak, f, al, am, an, ao, ap, aq, ar, bj, J, bk, r int32
	var as, at, bl, bm, bn, au, av, aw, ax, ay, az, e, bo, aA, bp, aB int32
	var bq, br, n, z, aC, aD, aE, aF, bs, K, bt, s, aG, aH, bu, bv int32
	var bw, aI, L, aJ, j, aK, bx, t, aL, aM, g, aN, aO, N, A, O int32
	var aP, h, B, aQ, aR, aS, u int32
	var by int64
	_, _ = aZ, a4
	P = 0
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aU = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == P {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 84667
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 122975
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, x+122397, b)
	a = m.M
b:
	aS = m.G1
	Fn13657(m, aS+84635, 58, aS+1691)
	a = m.M
	u = 0
e:
	m.G0 = b + 80
	return u
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		u = h
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		u = h
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		u = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = h
	goto e
n:
	if 1073741823 < N {
		h = A
		goto d
	}
	aP = N + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aP
	if aP != 0 {
		h = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = A
	goto d
f:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		h = g
		goto d
	}
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	N = aO
	A = g
	O = g
	goto n
g:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		g = t
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		g = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = t
	goto f
a:
	aK = m.G1
	Fn13657(m, aK+84635, j, aK+1691)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	N = bx
	A = 0
	O = f
	goto n
h:
	bo = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[195])))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aB == 0 {
		goto C
	}
	bq = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	n = bq
D:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		goto E
	}
	if 1073741823 < z {
		goto o
	}
	aC = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if f == n {
		goto F
	}
	g = f
	goto f
q:
	h = 0
	goto d
r:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	az = m.G1
	Fn13657(m, az+84635, 59, az+1691)
	a = m.M
	goto q
c:
	aw = m.G1
	Fn13657(m, aw+84635, 59, aw+1691)
	a = m.M
	goto q
i:
	a8 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[194])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if Z == 0 {
		goto G
	}
	ba = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	c = ba
H:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto I
	}
	if 1073741823 < y {
		goto t
	}
	aa = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ab = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[192])))
	G = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[196])))
	bd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, G, bd)
	a = m.M
	if p == 0 {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		k = p
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ac + 1
	k = p
u:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = m.G43
	if bh == bi {
		goto K
	}
	l = 0
	q = c
	aj = b + 68
	ak = -2147483646
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	f = Fn13652(m, q, aj, ak)
	a = m.M
	if l == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if f == 0 {
		goto c
	}
	ar = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[192])))
	J = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[193])))
	bk = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bj, J, bk)
	a = m.M
	if r == 0 {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		e = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
	e = r
	goto h
N:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto O
	}
	a5 = m.G11
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, W, a6)
	a = m.M
	if a7 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	X = Fn13659(m, F)
	a = m.M
	if X == 0 {
		goto c
	}
	d = X
	goto i
P:
	if i == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
k:
	S = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[192])))
	F = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[193])))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a0, F, a1)
	a = m.M
	if o == 0 {
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		d = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T + 1
	d = o
	goto i
l:
	if l2 != 1 {
		goto B
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	E = w
	goto k
m:
	aV = m.G1
	aW = Fn13703(m, l3, l1+l2<<2, b+64, b+60, l2, C, aV+84667)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aW < 0 {
		goto P
	}
	if l2 != 0 {
		E = i
		goto k
	}
	if i != 0 {
		E = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 84667
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 122975
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, v+122397, b+32)
	a = m.M
	goto b
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto m
G:
	bb = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	c = bb
	goto H
I:
	if 1073741823 < y {
		goto c
	}
	av = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
J:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto S
	}
	be = m.G11
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ad, bf)
	a = m.M
	if bg == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ae = Fn13659(m, G)
	a = m.M
	if ae == 0 {
		goto r
	}
	k = ae
	goto u
K:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
T:
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
U:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto x
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	l = I
	q = H
	aj = b + 64
	ak = 3
	goto L
M:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto y
	}
	bl = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, at, bm)
	a = m.M
	if bn != 0 {
		goto V
	}
	j = 60
	goto a
y:
	au = Fn13659(m, J)
	a = m.M
	if au != 0 {
		e = au
		goto h
	}
	j = 60
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
C:
	br = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	n = br
	goto D
E:
	L = 60
	if 1073741823 < z {
		j = L
		goto a
	}
	aJ = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		j = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = L
	goto a
F:
	aF = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[192])))
	K = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[195])))
	bt = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bs, K, bt)
	a = m.M
	if s == 0 {
		goto W
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		t = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aG + 1
	t = s
	goto g
W:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto z
	}
	bu = m.G11
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, aH, bv)
	a = m.M
	if bw != 0 {
		goto X
	}
	j = 61
	goto a
z:
	aI = Fn13659(m, K)
	a = m.M
	if aI != 0 {
		t = aI
		goto g
	}
	j = 61
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
}
