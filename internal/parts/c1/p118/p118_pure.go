//go:build !arm64 && !amd64

package p118

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p117"
	"unsafe"
)

func Fn421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a7, b, h, y, z, X, A, a8, a9, c, ba, Y, bb, Z, B int32
	var aa, bc, ab, bd, ac, C, ad, be, ae, bf, af, D, ag, bg, ah, bh int32
	var ai, E, aj, bi, ak, bj, al, F, am, bk, an, bl, ao, G, ap, bm int32
	var aq, bn, ar, H, as, bo, bp, bq, at, I, au, av, i, J, br, aw int32
	var bs, bt, K, bu, bv, L, bw, bx, d, by, ax, ay, bz, az, bA, bB int32
	var aA, N, bC, bD, f, aB, e, bE, aC, aD, bF, bG, bH, aE, aF, j int32
	var aG, aH, k, aI, aJ, l, aK, aL, n, aM, aN, o, aO, aP, p, aQ int32
	var aR, aS, O, P, Q, R, S, T, U, q, r, aT, aU, s, aV, aW int32
	var t, aX, aY, u, aZ, a0, v, a1, a2, w, a3, a4, x, a5, a6, g int32
	var V, bI, bJ, bK, bL int64
	_ = bH
	W = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	h = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	if l3 == W {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y <= -1 {
		goto a
	}
	if y == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 22467
	bE = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	if -1 < l2 {
		goto w
	}
	aC = e + 8377
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if -1 < l2 {
		goto y
	}
	aD = e + 29040
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, e+106044, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if j == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	aS = m.G1
	Fn277(m, aS+22437, 86, aS+2009)
	a = m.M
	g = 0
b:
	m.G0 = b + 96
	return g
i:
	q = Fn422(m, P, O, Q, S, T, U, R)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		g = q
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		g = q
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		g = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	g = q
	goto b
A:
	if c == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
q:
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	default:
		goto v
	}
r:
	A = 0
	a8 = m.G1
	a9 = Fn411(m, l3, l1+l2<<2, b+32, A, b+64, l2, y, a8+22467, A)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a9 < A {
		goto A
	}
	if c != 0 {
		B = c
		goto D
	}
	ba = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Y {
		goto E
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = Y + 1
E:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	B = Z
D:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa != 0 {
		C = aa
		goto F
	}
	bc = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ab {
		goto G
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ab + 1
G:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	C = ac
F:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad != 0 {
		D = ad
		goto H
	}
	be = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ae {
		goto I
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ae + 1
I:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	D = af
H:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag != 0 {
		E = ag
		goto J
	}
	bg = m.G14
	ah = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ah {
		goto K
	}
	bh = m.G14
	*(*int32)(unsafe.Add(a, uint32(bh))) = ah + 1
K:
	ai = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	E = ai
J:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aj != 0 {
		F = aj
		goto L
	}
	bi = m.G14
	ak = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ak {
		goto M
	}
	bj = m.G14
	*(*int32)(unsafe.Add(a, uint32(bj))) = ak + 1
M:
	al = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	F = al
L:
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if am != 0 {
		G = am
		goto N
	}
	bk = m.G14
	an = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < an {
		goto O
	}
	bl = m.G14
	*(*int32)(unsafe.Add(a, uint32(bl))) = an + 1
O:
	ao = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	G = ao
N:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap != 0 {
		O = C
		P = B
		Q = D
		R = ap
		S = E
		T = F
		U = G
		goto i
	}
	bm = m.G14
	aq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < aq {
		goto P
	}
	bn = m.G14
	*(*int32)(unsafe.Add(a, uint32(bn))) = aq + 1
P:
	ar = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	O = C
	P = B
	Q = D
	R = ar
	S = E
	T = F
	U = G
	goto i
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	goto r
p:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = m.G14
	d = *(*int32)(unsafe.Add(a, uint32(bx)))
	if d < 1073741824 {
		goto R
	}
	by = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
S:
	ay = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	N = bz
T:
	bC = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	if 1073741823 < N {
		goto s
	}
	bD = m.G14
	*(*int32)(unsafe.Add(a, uint32(bD))) = N + 1
s:
	f = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	aB = m.G5
	O = aB
	P = L
	Q = aB
	R = f
	S = f
	T = f
	U = f
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	if 1073741823 < J {
		goto U
	}
	br = m.G5
	aw = J + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = aw
	K = aw
V:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	if 1073741823 < K {
		L = i
		goto p
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = K + 1
	L = i
	goto p
B:
	bq = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bq)))
	if at < 1073741824 {
		goto W
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	L = I
	goto p
C:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = as + 1
X:
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	i = H
	J = bp
	goto t
W:
	au = m.G5
	av = at + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	i = au
	J = av
	goto t
U:
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	K = bt
	goto V
Y:
	az = m.G14
	*(*int32)(unsafe.Add(a, uint32(az))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	if d < 1073741822 {
		goto Z
	}
	bA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	goto s
R:
	ax = m.G14
	*(*int32)(unsafe.Add(a, uint32(ax))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	if d != 1073741823 {
		goto Y
	}
	goto S
Z:
	bB = m.G14
	aA = d + 3
	*(*int32)(unsafe.Add(a, uint32(bB))) = aA
	N = aA
	goto T
w:
	aC = e + 7696
	goto x
y:
	aD = e + 106664
	goto z
}
func Fn731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aO, b, aP, B, C, L, aQ, aR, i, t, aS, aT, aU, u, N int32
	var D, g, v, aV, aW, aX, O, P, E, Q, R, S, T, U, w, x int32
	var aY, V, y, aZ, a0, a1, a2, W, a3, j, X, a4, a5, Y, f, Z int32
	var F, aa, ab, ac, a6, a7, a8, a9, ba, bb, bc, bd, r, n, d, o int32
	var ad, G, ae, af, H, ag, ah, ai, aj, be, c, bf, bg, ak, bh, al int32
	var am, an, bi, ao, ap, bj, bk, aq, bl, ar, as, bm, bn, at, au, bo int32
	var av, bp, aw, bq, ax, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var e, bC, ay, az, aA, aB, aC, aD, p, z, q, I, aE, aF, aG, aH int32
	var aI, J, k, l, aJ, aK, h, A, aL, aM, aN, s int32
	var bD int64
	var bE float64
	_, _, _ = aU, aX, bz
	K = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	aP = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	if l3 == K {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 79801
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 106664
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+106044, b+16)
	a = m.M
b:
	aN = m.G1
	Fn619(m, aN+79780, 141, aN+2155)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		s = h
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		s = h
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = h
	goto e
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		h = l
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		h = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = l
	goto c
h:
	if p == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if q == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aI = m.G1
	Fn619(m, aI+79780, I, aI+2155)
	a = m.M
	J = 0
	if z == J {
		h = J
		goto c
	}
	k = z
	l = J
	goto d
x:
	aD = m.G1
	Fn619(m, aD+79780, 144, aD+2155)
	a = m.M
	k = r
	l = 0
	goto d
p:
	h = 0
	goto c
q:
	aC = m.G1
	Fn619(m, aC+79780, 142, aC+2155)
	a = m.M
	goto p
k:
	if x&w != -1 {
		goto r
	}
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto r
	}
	V = m.G1
	Fn619(m, V+79780, 142, V+2155)
	a = m.M
	goto p
y:
	if -1 < g {
		goto z
	}
	E = 3
	Q = base.I32_div_u_s(0-g, E)
	R = Q*E + g
	S = R >> 31
	w = S - Q
	x = S&E + R
	goto k
A:
	if i == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	g = m.Env.PyObject_Size(m, D)
	a = m.M
	switch g + 1 {
	case 0:
		goto q
	case 1:
		w = g
		x = g
		goto k
	default:
		goto y
	}
n:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	D = u
	goto l
o:
	aQ = m.G1
	aR = Fn705(m, l3, l1+l2<<2, b+80, b+88, l2, B, aQ+79801)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aR < 0 {
		goto A
	}
	if l2 != 0 {
		D = i
		goto l
	}
	if i != 0 {
		D = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 79801
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 106664
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+106044, b+48)
	a = m.M
	goto b
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto o
z:
	T = 3
	U = base.I32_div_u_s(g, T)
	w = U
	x = g - U*T
	goto k
r:
	y = m.Env.PyLong_FromSsize_t(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	if y == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a0 = m.G27
	if aZ != a0 {
		goto D
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5])))
	f = y
	Z = a2
E:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if F&1 == 0 {
		goto F
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aa + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	d = f
	o = f
H:
	if x == 0 {
		goto I
	}
	ad = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[5])))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= ae {
		c = G
		goto s
	}
	ah = G
	ai = ae
	aj = ad + 908140
J:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + 1
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	c = be
s:
	bf = m.G5
	if d == bf {
		goto K
	}
	bg = m.G5
	if c == bg {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ak) {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = bh * (1 - ak&3)
	if al != 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
	e = c
a:
	if e != 0 {
		goto N
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	p = bC
	z = o
	q = c
	I = 144
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	if n == 0 {
		goto x
	}
	d = n
	o = r
	goto H
O:
	ba = m.G27
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+48))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, f, Z)
	a = m.M
	r = f
	n = bd
	goto f
P:
	a7 = m.G25
	if X != a7 {
		goto Q
	}
	bE = *(*float64)(unsafe.Add(a, uint32(j)+8))
	a8 = m.Env.PyFloat_FromDouble(m, base.F64_mul(bE, float64(4)))
	a = m.M
	r = j
	n = a8
	goto f
D:
	W = 0
	a3 = Fn728(m, b+92)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if !(W <= a3) {
		p = j
		z = 0
		q = W
		I = 142
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a4 = m.G27
	a5 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[5])))
	if X != a4 {
		goto P
	}
	f = j
	Z = Y
	goto E
F:
	if F&-8 != 8 {
		goto O
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if F&2 != 0 {
		goto R
	}
	ac = ab
S:
	a6 = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ac)<<2)
	a = m.M
	r = f
	n = a6
	goto f
R:
	ac = 0 - ab
	goto S
Q:
	a9 = m.Env.PyNumber_Multiply(m, j, Y)
	a = m.M
	r = j
	n = a9
	goto f
I:
	af = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[6])))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		c = H
		goto s
	}
	ah = H
	ai = ag
	aj = af + 908132
	goto J
K:
	bA = m.G5
	bB = m.Env.PyNumber_Add(m, bA, c)
	a = m.M
	e = bB
	goto a
m:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bn)+48))
	if at == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 0 {
		goto g
	}
	bo = m.G39
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if bo != av {
		e = av
		goto a
	}
	bp = m.G39
	aw = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aw {
		goto g
	}
	bq = m.G39
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ax
	if ax != 0 {
		goto g
	}
	br = m.G39
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 43
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	bx = m.G16
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, bw+106444, b)
	a = m.M
	p = d
	z = o
	q = c
	I = 144
	goto h
t:
	bl = m.G27
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+48))
	if ar == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 0 {
		goto m
	}
	bm = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	e = bm
	goto a
L:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bk&1 == 0 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
	e = d
	goto a
M:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(an) {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = bi * (1 - an&3)
	if ao != 0 {
		goto T
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
	e = d
	goto a
T:
	bj = m.Env.PyLong_FromSsize_t(m, ao+al)
	a = m.M
	e = bj
	goto a
N:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		k = o
		l = e
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		k = o
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = o
	l = e
	goto d
}
func Fn1011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a6, b, a7, K, L, S, N, a8, a9, o, B, ba, bb, bc, C int32
	var T, d, U, D, bd, be, bf, V, W, X, c, bg, Y, bh, Z, bi int32
	var bj, t, aa, ab, ac, ad, bk, ae, bl, af, bm, bn, e, ag, ah, ai int32
	var aj, bo, bp, j, ak, O, al, am, an, ao, P, k, bq, ap, br, aq int32
	var bs, bt, p, ar, as, at, g, au, av, aw, ax, ay, l, bu, az, bv int32
	var aA, bw, bx, f, aB, aC, aD, aE, by, bz, s, aF, Q, aG, aH, aI int32
	var aJ, E, aK, aL, aM, aN, aO, aP, F, G, aQ, aR, aS, H, u, I int32
	var J, aT, aU, v, w, x, aV, aW, aX, aY, aZ, q, r, y, z, a0 int32
	var a1, n, a2, bA, h, i, a3, a4, a5, A int32
	var bB int64
	_, _ = bc, bf
	R = 0
	a6 = m.G0
	b = a6 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	a7 = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	if l3 == R {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 61050
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 106664
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, D+106044, b)
	a = m.M
b:
	a5 = m.G1
	Fn780(m, a5+60965, 555, a5+2244)
	a = m.M
	A = 0
e:
	m.G0 = b + 64
	return A
c:
	if h == 0 {
		A = i
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		A = i
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		A = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	A = i
	goto e
a:
	a2 = m.G1
	Fn780(m, a2+60965, n, a2+2244)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = bA
	i = 0
	goto c
z:
	X = 0
	c = Fn948(m, d, X, X)
	a = m.M
	if 2 < U {
		goto A
	}
	if c != 0 {
		goto B
	}
	n = 558
	goto a
C:
	if o == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
f:
	U = m.Env.PyObject_Size(m, d)
	a = m.M
	if U != -1 {
		goto z
	}
	n = 557
	goto a
l:
	if l2 != 1 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	d = C
	goto f
m:
	N = 0
	a8 = m.G1
	a9 = Fn927(m, l3, l1+l2<<2, b+56, N, b+52, l2, K, a8+61050, N)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a9 < N {
		goto C
	}
	if l2 != 0 {
		d = o
		goto f
	}
	if o != 0 {
		d = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 61050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 106664
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, B+106044, b+32)
	a = m.M
	goto b
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto m
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		n = y
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		n = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = y
	goto a
d:
	if r == 0 {
		n = q
		goto a
	}
	y = q
	z = r
	goto g
n:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	q = aY
	r = aZ
	goto d
h:
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		q = w
		r = x
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		q = w
		r = x
		goto d
	}
	aX = v
	aY = w
	aZ = x
	goto n
i:
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	if H == 0 {
		q = I
		r = J
		goto d
	}
	v = H
	w = I
	x = J
	goto h
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		q = 559
		r = G
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	aS = 559
	if aR != 0 {
		q = aS
		r = G
		goto d
	}
	aX = F
	aY = aS
	aZ = G
	goto n
q:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	h = d
	i = aP
	goto c
A:
	ad = 559
	if c == 0 {
		n = ad
		goto a
	}
	bk = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[8])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if af == 0 {
		goto F
	}
	bm = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	e = bm
G:
	if e != 0 {
		goto H
	}
	F = c
	G = 0
	goto p
B:
	bg = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[8])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if Z == 0 {
		goto I
	}
	bi = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	t = bi
J:
	if t != 0 {
		goto K
	}
	aa = 0
	H = aa
	u = c
	I = 558
	J = aa
	goto i
I:
	bj = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	t = bj
	goto J
K:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		h = d
		i = t
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		aO = c
		aP = t
		goto q
	}
	h = d
	i = t
	goto c
F:
	bn = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	e = bn
	goto G
H:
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
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 1
L:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	j = m.Env.PyObject_VectorcallMethod(m, bp, b+56, int32(-2147483647), aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto j
	}
	O = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		am = O
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto j
	}
	am = al
M:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if j == 0 {
		n = ad
		goto a
	}
	ao = 559
	P = 0
	k = Fn948(m, d, 1, P)
	a = m.M
	if k == P {
		v = j
		w = ao
		x = P
		goto h
	}
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[8])))
	br = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if aq == 0 {
		goto N
	}
	bs = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, k, ap)
	a = m.M
	p = bs
O:
	if p != 0 {
		goto P
	}
	v = j
	w = ao
	x = k
	goto h
N:
	bt = m.Env.PyObject_GetAttr(m, k, ap)
	a = m.M
	p = bt
	goto O
P:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	at = 0
	g = Fn1000(m, j, p, at)
	a = m.M
	if g == 0 {
		H = j
		u = p
		I = 559
		J = at
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	ay = 559
	l = Fn948(m, d, 2, 0)
	a = m.M
	if l == 0 {
		y = ay
		z = g
		goto g
	}
	bu = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[8])))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aA == 0 {
		goto Q
	}
	bw = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l, az)
	a = m.M
	f = bw
R:
	if f != 0 {
		goto S
	}
	F = l
	G = g
	goto p
Q:
	bx = m.Env.PyObject_GetAttr(m, l, az)
	a = m.M
	f = bx
	goto R
S:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aD + 1
T:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	s = m.Env.PyObject_VectorcallMethod(m, bz, b+56, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto k
	}
	Q = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		aH = Q
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG
U:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if s == 0 {
		y = ay
		z = g
		goto g
	}
	aJ = 0
	E = Fn1000(m, g, s, aJ)
	a = m.M
	if E == 0 {
		H = aJ
		u = s
		I = 559
		J = g
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		h = d
		i = E
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		h = d
		i = E
		goto c
	}
	aO = s
	aP = E
	goto q
}
func Fn1169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, aS, b, o, p, X, A, Y, B, Z, C, aa, D, ab, E, ac int32
	var F, ad, G, ae, H, aT, aU, I, af, J, ag, K, ah, L, ai, N int32
	var aj, O, ak, P, al, q, aV, aW, aX, Q, aY, aZ, am, an, R, S int32
	var a0, T, U, c, d, a1, a2, a3, a4, ao, e, f, g, h, i, j int32
	var k, r, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var l, s, a5, a6, a7, t, aD, aE, u, aF, aG, v, aH, aI, w, aJ int32
	var aK, x, aL, aM, y, aN, aO, z, aP, aQ, aR, n int32
	var V, a8, a9, ba, bb int64
	_, _ = aX, a7
	W = 0
	aS = m.G0
	b = aS - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	o = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == W {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto r
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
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
		goto x
	case 7:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 5496
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29040
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, q+106044, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	aR = m.G1
	Fn780(m, aR+5469, 3065, aR+2244)
	a = m.M
	n = 0
e:
	m.G0 = b + 128
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 7
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 5496
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, s+106044, b+32)
	a = m.M
	goto c
C:
	l = d + 2
	goto a
D:
	l = d + 3
	goto a
E:
	l = l2 + S
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	k = *(*int32)(unsafe.Add(a, uint32(b)+120))
	r = Fn1170(m, e, f, g, h, i, j, k)
	a = m.M
	if e == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto o
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if i == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if k == 0 {
		n = r
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		n = r
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		n = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = r
	goto e
y:
	am = 3
	an = l2 & am
	if an == am {
		U = l2
		goto F
	}
	R = b + 96 + l2<<2
	S = 0
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a0 == 0 {
		goto E
	}
	T = S + 1
	if an^T != 3 {
		R = R + 4
		S = T
		goto G
	}
	U = l2 + T
F:
	if uint32(l2+-4) < 3 {
		goto b
	}
	c = b + 96 + U<<2
	d = U
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1 == 0 {
		l = d
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if a2 != 0 {
		goto I
	}
	l = d + 1
	goto a
z:
	Q = 0
	aY = m.G1
	aZ = Fn927(m, l3, X, b+64, Q, b+96, l2, p, aY+5496, Q)
	a = m.M
	if aZ < Q {
		goto c
	}
	goto y
r:
	if l2 != 7 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	goto b
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	H = 0
	aT = m.G1
	aU = Fn927(m, l3, X, b+64, H, b+96, l2, p, aT+5496, H)
	a = m.M
	if aU < H {
		goto c
	}
	if 6 < uint32(l2) {
		goto b
	}
	goto y
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto s
u:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto t
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto u
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto v
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	goto w
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	goto x
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if a3 == 0 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if a4 == 0 {
		goto D
	}
	ao = d + 4
	if ao != 7 {
		c = c + 16
		d = ao
		goto H
	}
	goto b
	goto b
}
func Fn2046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, E, aJ, o, F, v, G, w, H, aK, aL, x, I, y, J int32
	var p, aM, aN, aO, aP, aQ, K, z, A, L, aR, N, O, B, g, h int32
	var aS, aT, aU, aV, P, e, j, f, aW, aX, aY, Q, R, S, q, C int32
	var aZ, a0, a1, T, U, a2, a3, c, V, W, X, a4, Y, a5, Z, a6 int32
	var a7, d, a8, aa, a9, ab, ba, bb, ac, bc, bd, be, bf, ad, ae, k int32
	var af, ag, bg, bh, r, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, D, at, au, av, aw, ax, ay, i, az, aA, aB, aC, l, s, bi int32
	var bj, bk, t, aD, aE, u, aF, aG, aH, n int32
	var bl int64
	_, _ = aO, bk
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bl = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto k
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 78250
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29040
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+106044, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	aH = m.G1
	Fn1914(m, aH+78184, 535, aH+2217)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 78250
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, s+106044, b+32)
	a = m.M
	goto c
z:
	l = g + 2
	goto b
A:
	l = g + 3
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto B
	}
	aW = m.G1
	aX = m.G6
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+52746)
	a = m.M
a:
	ay = m.G1
	Fn1914(m, ay+78184, 536, ay+2217)
	a = m.M
	i = 0
m:
	if j == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if e == 0 {
		n = i
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		n = i
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		n = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = i
	goto e
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 56 + l2<<2
	L = K
D:
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if aR == 0 {
		l = z
		goto b
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto D
	}
	B = N
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = B
	h = b + 56 + B<<2
E:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS == 0 {
		l = g
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aT != 0 {
		goto F
	}
	l = g + 1
	goto b
w:
	aP = m.G1
	aQ = Fn2001(m, l3, F, b+64, b+56, l2, o, aP+78250)
	a = m.M
	if aQ < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aK = m.G1
	aL = Fn2001(m, l3, F, b+64, b+56, l2, o, aK+78250)
	a = m.M
	if aL < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto l
F:
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aU == 0 {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aV == 0 {
		goto A
	}
	P = g + 4
	if P != 2 {
		g = P
		h = h + 16
		goto E
	}
	goto f
B:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	R = b + 68
	S = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[17])))
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[18])))
	if C != aZ {
		goto L
	}
	T = 24
M:
	U = *(*int32)(unsafe.Add(a, uint32(q+T)))
	if U == 0 {
		goto o
	}
	a2 = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, R, -2147483646, 0)
	a = m.M
	c = a2
N:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if c == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
O:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[19])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto P
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, e, Y)
	a = m.M
	d = a6
Q:
	if d == 0 {
		goto g
	}
	a8 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[20])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a9)+64))
	if ab == 0 {
		goto R
	}
	ba = m.G1
	bb = m.Env.Py_EnterRecursiveCall(m, ba+14034)
	a = m.M
	if bb != 0 {
		goto g
	}
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, d, aa, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ac != 0 {
		k = ac
		goto q
	}
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc != 0 {
		goto g
	}
	bd = m.G1
	be = m.G24
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	m.Env.PyErr_SetString(m, bf, bd+52899)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto j
	}
	D = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		au = D
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto j
	}
	au = at
S:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if d == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
o:
	a3 = m.Env.PyObject_VectorcallDict(m, q, R, int32(-2147483646), int32(0))
	a = m.M
	c = a3
	goto N
L:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if a0&8 == 0 {
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	T = a1
	goto M
P:
	a7 = m.Env.PyObject_GetAttr(m, e, Y)
	a = m.M
	d = a7
	goto Q
q:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if r == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		i = ap
		goto m
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	i = ar
	goto m
R:
	ad = 0
	ae = m.Env.PyObject_Call(m, d, aa, ad)
	a = m.M
	if ae == ad {
		goto g
	}
	k = ae
	goto q
}
func Fn2403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aW, b, d, H, I, f, J, K, aX, C, D, L, N, O, aY int32
	var aZ, g, P, Q, R, S, T, U, V, W, X, Y, v, Z, w, a0 int32
	var a1, a2, h, a3, aa, a4, a5, a6, l, a7, ab, a8, ac, a9, ba, ad int32
	var ae, af, ag, n, bb, bc, bd, ah, ai, aj, x, E, be, bf, bg, ak int32
	var al, bh, bi, i, am, an, bj, ao, bk, ap, bl, bm, c, aq, ar, e int32
	var bn, as, F, bo, bp, at, bq, br, bs, bt, au, y, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, j, o, p, aE, aF, z, A, aG, aH, q, aI int32
	var G, aJ, t, u, aK, aL, s, aM, aN, aO, aP, aQ, B, bu, bv, bw int32
	var aR, aS, aT, aU, aV, r int32
	var bx int64
	_, _ = a2, bw
	k = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == k {
		r = k
		goto b
	}
	H = 1
	if H < l2 {
		goto x
	}
	I = H
y:
	f = m.Env.PyTuple_FromArray(m, l1+4, I+-1)
	a = m.M
	if f != 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		r = k
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K == 0 {
		aQ = k
		goto g
	}
	r = k
b:
	m.G0 = b + 80
	return r
a:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aV = m.G1
	Fn2266(m, aV+11662, 311, aV+777)
	a = m.M
	r = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 106664
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, B+106044, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = aQ
	goto b
z:
	aX = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto k
	}
	if l2 == 0 {
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
A:
	N = 1
	if l2 < N {
		goto C
	}
	O = N
D:
	aY = m.G1
	aZ = Fn2356(m, l3, l1+l2<<2, b+64, d, b+60, O, C, aY+11825, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ < 0 {
		goto E
	}
	if 0 < l2 {
		h = g
		goto e
	}
	P = (1 - l2) & 7
	if P == 0 {
		U = l2
		goto F
	}
	Q = l2
	R = P
G:
	if g == 0 {
		goto j
	}
	S = Q + 1
	T = R + -1
	if T != 0 {
		Q = S
		R = T
		goto G
	}
	U = S
F:
	if uint32(l2+6) < 7 {
		h = g
		goto e
	}
	V = U + -1
H:
	if g == 0 {
		goto j
	}
	W = V + 8
	if W != 0 {
		V = W
		goto H
	}
	h = g
e:
	a3 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[23])))
	a4 = m.Env.PyDict_Pop(m, d, aa, b+64)
	a = m.M
	if a4 != 0 {
		goto I
	}
	a5 = m.G21
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetObject(m, a6, aa)
	a = m.M
	q = 312
c:
	aI = m.G1
	Fn2266(m, aI+11662, q, aI+777)
	a = m.M
	G = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ == G {
		s = G
		goto f
	}
	t = aJ
	u = G
l:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		s = u
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		s = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	s = u
f:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		r = s
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		r = s
		goto b
	}
	aQ = s
	goto g
x:
	I = l2
	goto y
k:
	if l2 < 1 {
		goto J
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	h = v
	goto e
C:
	O = l2
	goto D
E:
	if g == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 106664
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+106044, b)
	a = m.M
	goto a
I:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		q = 312
		goto c
	}
	a7 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[24])))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if ac == 0 {
		goto L
	}
	a9 = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, h, ab, l)
	a = m.M
	ad = a9
M:
	ae = 0
	if ae <= ad {
		goto N
	}
	j = l
	o = ae
	p = 312
d:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if o == 0 {
		q = p
		goto c
	}
	z = o
	A = p
O:
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		q = A
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		q = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = A
	goto c
L:
	ba = m.Env.PyObject_SetAttr(m, h, ab, l)
	a = m.M
	ad = ba
	goto M
o:
	q = 313
	goto c
N:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		bb = m.G1
		bc = m.G6
		bd = *(*int32)(unsafe.Add(a, uint32(bc)))
		m.Env.PyErr_SetString(m, bd, bb+52746)
		a = m.M
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ai = b + 68
	aj = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[25])))
	E = *(*int32)(unsafe.Add(a, uint32(x)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[26])))
	if E != be {
		goto Q
	}
	ak = 24
R:
	al = *(*int32)(unsafe.Add(a, uint32(x+ak)))
	if al == 0 {
		goto q
	}
	bh = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, ai, -2147483646, 0)
	a = m.M
	i = bh
S:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if i == 0 {
		goto o
	}
	bj = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[27])))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ap == 0 {
		goto T
	}
	bl = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, i, ao)
	a = m.M
	c = bl
U:
	if c != 0 {
		goto V
	}
	j = i
	o = 0
	p = 313
	goto d
q:
	bi = m.Env.PyObject_VectorcallDict(m, x, ai, int32(-2147483646), int32(0))
	a = m.M
	i = bi
	goto S
Q:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if bf&8 == 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)+28))
	ak = bg
	goto R
T:
	bm = m.Env.PyObject_GetAttr(m, i, ao)
	a = m.M
	c = bm
	goto U
V:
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
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		z = c
		A = 313
		goto O
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+64))
	if as == 0 {
		goto W
	}
	F = 313
	bo = m.G1
	bp = m.Env.Py_EnterRecursiveCall(m, bo+14034)
	a = m.M
	if bp != 0 {
		j = e
		o = c
		p = F
		goto d
	}
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if at != 0 {
		y = at
		goto t
	}
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq != 0 {
		j = e
		o = c
		p = F
		goto d
	}
	br = m.G1
	bs = m.G24
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.Env.PyErr_SetString(m, bt, br+52899)
	a = m.M
	j = e
	o = c
	p = F
	goto d
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		t = h
		u = aB
		goto l
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	t = h
	u = aD
	goto l
W:
	au = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if au != 0 {
		y = au
		goto t
	}
	j = e
	o = c
	p = 313
	goto d
}
func Fn2418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aW, b, d, H, I, f, J, K, aX, C, D, L, N, O, aY int32
	var aZ, g, P, Q, R, S, T, U, V, W, X, Y, v, Z, w, a0 int32
	var a1, a2, h, a3, aa, a4, a5, a6, l, a7, ab, a8, ac, a9, ba, ad int32
	var ae, af, ag, n, bb, bc, bd, ah, ai, aj, x, E, be, bf, bg, ak int32
	var al, bh, bi, i, am, an, bj, ao, bk, ap, bl, bm, c, aq, ar, e int32
	var bn, as, F, bo, bp, at, bq, br, bs, bt, au, y, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, j, o, p, aE, aF, z, A, aG, aH, q, aI int32
	var G, aJ, t, u, aK, aL, s, aM, aN, aO, aP, aQ, B, bu, bv, bw int32
	var aR, aS, aT, aU, aV, r int32
	var bx int64
	_, _ = a2, bw
	k = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == k {
		r = k
		goto b
	}
	H = 1
	if H < l2 {
		goto x
	}
	I = H
y:
	f = m.Env.PyTuple_FromArray(m, l1+4, I+-1)
	a = m.M
	if f != 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		r = k
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K == 0 {
		aQ = k
		goto g
	}
	r = k
b:
	m.G0 = b + 80
	return r
a:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aV = m.G1
	Fn2266(m, aV+11780, 457, aV+777)
	a = m.M
	r = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 106664
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, B+106044, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = aQ
	goto b
z:
	aX = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto k
	}
	if l2 == 0 {
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
A:
	N = 1
	if l2 < N {
		goto C
	}
	O = N
D:
	aY = m.G1
	aZ = Fn2356(m, l3, l1+l2<<2, b+64, d, b+60, O, C, aY+11825, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ < 0 {
		goto E
	}
	if 0 < l2 {
		h = g
		goto e
	}
	P = (1 - l2) & 7
	if P == 0 {
		U = l2
		goto F
	}
	Q = l2
	R = P
G:
	if g == 0 {
		goto j
	}
	S = Q + 1
	T = R + -1
	if T != 0 {
		Q = S
		R = T
		goto G
	}
	U = S
F:
	if uint32(l2+6) < 7 {
		h = g
		goto e
	}
	V = U + -1
H:
	if g == 0 {
		goto j
	}
	W = V + 8
	if W != 0 {
		V = W
		goto H
	}
	h = g
e:
	a3 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[28])))
	a4 = m.Env.PyDict_Pop(m, d, aa, b+64)
	a = m.M
	if a4 != 0 {
		goto I
	}
	a5 = m.G21
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetObject(m, a6, aa)
	a = m.M
	q = 458
c:
	aI = m.G1
	Fn2266(m, aI+11780, q, aI+777)
	a = m.M
	G = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ == G {
		s = G
		goto f
	}
	t = aJ
	u = G
l:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		s = u
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		s = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	s = u
f:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		r = s
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		r = s
		goto b
	}
	aQ = s
	goto g
x:
	I = l2
	goto y
k:
	if l2 < 1 {
		goto J
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	h = v
	goto e
C:
	O = l2
	goto D
E:
	if g == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 106664
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+106044, b)
	a = m.M
	goto a
I:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		q = 458
		goto c
	}
	a7 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[29])))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if ac == 0 {
		goto L
	}
	a9 = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, h, ab, l)
	a = m.M
	ad = a9
M:
	ae = 0
	if ae <= ad {
		goto N
	}
	j = l
	o = ae
	p = 458
d:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if o == 0 {
		q = p
		goto c
	}
	z = o
	A = p
O:
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		q = A
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		q = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = A
	goto c
L:
	ba = m.Env.PyObject_SetAttr(m, h, ab, l)
	a = m.M
	ad = ba
	goto M
o:
	q = 459
	goto c
N:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		bb = m.G1
		bc = m.G6
		bd = *(*int32)(unsafe.Add(a, uint32(bc)))
		m.Env.PyErr_SetString(m, bd, bb+52746)
		a = m.M
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ai = b + 68
	aj = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[25])))
	E = *(*int32)(unsafe.Add(a, uint32(x)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[26])))
	if E != be {
		goto Q
	}
	ak = 24
R:
	al = *(*int32)(unsafe.Add(a, uint32(x+ak)))
	if al == 0 {
		goto q
	}
	bh = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, ai, -2147483646, 0)
	a = m.M
	i = bh
S:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if i == 0 {
		goto o
	}
	bj = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[27])))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ap == 0 {
		goto T
	}
	bl = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, i, ao)
	a = m.M
	c = bl
U:
	if c != 0 {
		goto V
	}
	j = i
	o = 0
	p = 459
	goto d
q:
	bi = m.Env.PyObject_VectorcallDict(m, x, ai, int32(-2147483646), int32(0))
	a = m.M
	i = bi
	goto S
Q:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if bf&8 == 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)+28))
	ak = bg
	goto R
T:
	bm = m.Env.PyObject_GetAttr(m, i, ao)
	a = m.M
	c = bm
	goto U
V:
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
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		z = c
		A = 459
		goto O
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+64))
	if as == 0 {
		goto W
	}
	F = 459
	bo = m.G1
	bp = m.Env.Py_EnterRecursiveCall(m, bo+14034)
	a = m.M
	if bp != 0 {
		j = e
		o = c
		p = F
		goto d
	}
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if at != 0 {
		y = at
		goto t
	}
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq != 0 {
		j = e
		o = c
		p = F
		goto d
	}
	br = m.G1
	bs = m.G24
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.Env.PyErr_SetString(m, bt, br+52899)
	a = m.M
	j = e
	o = c
	p = F
	goto d
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		t = h
		u = aB
		goto l
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	t = h
	u = aD
	goto l
W:
	au = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if au != 0 {
		y = au
		goto t
	}
	j = e
	o = c
	p = 459
	goto d
}
func Fn2556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, a5, b, d, a6, a7, S, a8, a9, ba, p, T, U, bb, bc, e int32
	var V, W, X, bd, be, Y, Z, aa, q, bf, ab, bg, w, D, x, y int32
	var ac, ad, E, bh, bi, F, G, ae, af, s, k, c, j, bj, bk, ag int32
	var bl, H, ah, I, ai, aj, J, K, ak, al, bm, bn, bo, am, an, ao int32
	var ap, bp, z, aq, A, ar, as, l, at, bq, br, n, au, bs, bt, av int32
	var aw, ax, ay, az, aA, B, aB, aC, bu, bv, bw, aD, bx, L, by, t int32
	var aE, aF, bz, bA, bB, aG, i, bC, bD, N, O, aH, aI, aJ, aK, u int32
	var r, aL, aM, bE, v, aN, aO, aP, aQ, aR, P, aS, aT, aU, Q, aV int32
	var aW, C, aX, aY, f, g, h, aZ, a0, a1, a2, o, bF, a3, bG, a4 int32
	R = 0
	a5 = m.G0
	b = a5 - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a6 {
	case 0:
		goto B
	case 1:
		goto C
	default:
		a4 = R
	}
D:
	m.G0 = b + 16
	return a4
k:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a4 = bG
	goto D
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2464(m, l0)
	a = m.M
	goto k
b:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bF == 0 {
		goto d
	}
	a3 = m.G1
	Fn2552(m)
	a = m.M
	Fn2454(m, a3+38388, o, a3+1298)
	a = m.M
	goto d
a:
	if h == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if g == 0 {
		o = f
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		o = f
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		o = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = f
	goto b
c:
	j = s
l:
	if k != 0 {
		goto E
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G11
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bj != bk {
		goto F
	}
	if ag <= j {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bl+j<<2)))
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if ah < 1073741824 {
		aj = ah
		J = H
		goto m
	}
	K = H
n:
	z = j + 1
	aq = K
G:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	if A == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	br = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[30])))
	if n == 0 {
		aA = l
		goto I
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = au + 1
J:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[31])))
	av = m.Env.PyObject_VectorcallMethod(m, bt, b+4, int32(-2147483647), n)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if av != 0 {
		goto K
	}
	aA = 0
I:
	f = 38
	g = aA
	h = c
	goto a
q:
	F = 37
	G = 0
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		f = F
		g = G
		h = q
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		f = F
		g = G
		h = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = F
	g = G
	h = q
	goto a
C:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+24))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	if l2 == E {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	s = bi
	k = bh
	c = ad
	goto c
B:
	a7 = m.G5
	if l2 == a7 {
		goto M
	}
	S = 32
	if l2 == 0 {
		o = S
		goto b
	}
	a8 = m.G1
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+38697)
	a = m.M
	o = S
	goto b
M:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = T + 1
N:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	e = m.Env.PyObject_VectorcallMethod(m, bc, b+4, int32(-2147483647), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto r
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if e == 0 {
		o = 37
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = m.G11
	if X == bd {
		goto O
	}
	be = m.G13
	if X != be {
		goto P
	}
O:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y <= 1073741823 {
		goto Q
	}
	s = 0
	k = 0
	c = e
	goto c
s:
	if 1073741823 < D {
		s = w
		k = x
		c = y
		goto c
	}
	ac = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		s = w
		k = x
		c = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = w
	k = x
	c = y
	goto c
P:
	q = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if q == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bf)+112))
	if ab == 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	w = -1
	D = bg
	x = ab
	y = q
	goto s
Q:
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	aa = 0
	w = aa
	D = Z
	x = aa
	y = e
	goto s
L:
	f = 40
	g = E
	h = ad
	goto a
t:
	f = 40
	g = 0
	h = c
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = z
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
e:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		goto d
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = ap + 1
	goto d
E:
	ak = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ak != 0 {
		z = j
		aq = ak
		goto G
	}
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto e
	}
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = Fn2478(m, al, bn)
	a = m.M
	if bo != 0 {
		goto R
	}
	f = 37
	g = 0
	h = c
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
	K = J
	goto n
F:
	if ag <= j {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		K = I
		goto n
	}
	aj = ai
	J = I
	goto m
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
K:
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = av
	if B == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+87)))
	if bw&16 == 0 {
		j = z
		goto l
	}
	aD = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[33])))
	L = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[34])))
	by = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bx, L, by)
	a = m.M
	if t == 0 {
		goto S
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		i = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aE + 1
	i = t
w:
	bC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bD = m.G32
	if bC == bD {
		goto T
	}
	u = i
	r = 0
	aL = -2147483647
	aM = b + 8
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	bE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	v = Fn2476(m, u, aM, aL)
	a = m.M
	if r == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aR = 40
	P = 0
	if v == P {
		f = aR
		g = P
		h = c
		goto a
	}
	aS = Fn2551(m, l0, v, b+12)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if aS == 1 {
		goto u
	}
	if aS != 0 {
		f = aR
		g = P
		h = c
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = z
	goto l
S:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto V
	}
	bz = m.G20
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aF, bA)
	a = m.M
	if bB == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aG = Fn2477(m, L)
	a = m.M
	if aG == 0 {
		goto t
	}
	i = aG
	goto w
T:
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aH + 1
W:
	aI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aI {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aI + 1
X:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	u = N
	r = O
	aL = 2
	aM = b + 4
	goto U
	goto u
}
func Fn2571(m *base.Module) int32 {
	a := m.M
	var az, b, v, aA, w, c, aB, aC, aD, x, y, aE, z, e, aF, aG int32
	var A, f, aH, aI, B, g, aJ, aK, C, h, aL, aM, D, i, aN, aO int32
	var E, j, aP, aQ, F, k, aR, aS, G, l, aT, aU, H, I, aV, J int32
	var n, aW, aX, K, L, aY, N, O, P, aZ, Q, R, a0, S, d, a1 int32
	var a2, a3, T, o, a4, a5, U, V, a6, W, X, a7, Y, Z, a8, aa int32
	var ab, ac, a9, ba, ad, bb, ae, af, ag, ah, ai, bc, bd, aj, be, bf int32
	var ak, bg, al, bh, bi, bj, p, bk, bl, am, bm, an, bn, ao, bo, ap int32
	var bp, aq, q, bq, ar, as, br, at, r, bs, bt, au, s, bu, bv, av int32
	var t, bw, bx, aw, u, by, bz, ax, ay int32
	var bA, bB, bC, bD int64
	az = m.G0
	b = az - 32
	m.G0 = b
	v = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[36]))) = w
	if w == 0 {
		goto a
	}
	c = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	x = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))) = B
	if B == 0 {
		goto a
	}
	g = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49]))) = C
	if C == 0 {
		goto a
	}
	h = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51]))) = D
	if D == 0 {
		goto a
	}
	i = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54]))) = E
	if E == 0 {
		goto a
	}
	j = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57]))) = F
	if F == 0 {
		goto a
	}
	k = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60]))) = G
	if G == 0 {
		goto a
	}
	l = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	H = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[65]))) = J
	if J == 0 {
		goto a
	}
	n = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[62])))
	N = m.G5
	O = m.Env.PySlice_New(m, aY, N, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[68]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[70]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[71]))) = S
	if S == 0 {
		goto a
	}
	d = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	T = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))) = T
	if T == 0 {
		goto a
	}
	o = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[78]))) = U
	if U == 0 {
		goto a
	}
	V = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	W = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[79]))) = W
	if W == 0 {
		goto a
	}
	X = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	Y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[80]))) = Y
	if Y == 0 {
		goto a
	}
	Z = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	aa = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[81]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[83]))) = ac
	if ac == 0 {
		goto a
	}
	a9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	ad = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	ae = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[85]))) = ae
	if ae == 0 {
		goto a
	}
	af = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[87]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	ai = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[89]))) = ai
	if ai == 0 {
		goto a
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	bd = m.G1
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[90]))) = aj
	if aj == 0 {
		goto a
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bf = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	ak = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	al = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[92]))) = al
	if al == 0 {
		goto a
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	bj = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	p = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	am = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[93]))) = am
	if am == 0 {
		goto a
	}
	bm = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	an = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	ao = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[94]))) = ao
	if ao == 0 {
		goto a
	}
	bo = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	ap = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	aq = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[95]))) = aq
	if aq == 0 {
		goto a
	}
	q = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	bD = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	ar = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[98]))) = ar
	if ar == 0 {
		goto a
	}
	as = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	at = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[99]))) = at
	if at == 0 {
		goto a
	}
	r = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	au = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101]))) = au
	if au == 0 {
		goto a
	}
	s = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[102]))) = av
	if av == 0 {
		goto a
	}
	t = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	aw = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104]))) = aw
	if aw == 0 {
		goto a
	}
	u = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	ax = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[105]))) = ax
	if ax != 0 {
		ay = 0
		goto b
	}
a:
	ay = -1
b:
	m.G0 = b + 32
	return ay
}
func Fn2730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, C, aO, D, v, w, E, x, F, y, aP, aQ, G, k, H int32
	var z, aR, l, aS, aT, aU, n, I, J, o, K, A, B, L, p, N int32
	var i, aV, O, c, aW, P, aX, g, aY, Q, R, S, aZ, a0, a1, q int32
	var T, U, V, a2, W, X, e, a3, Y, a4, Z, a5, a6, aa, ab, ac int32
	var a7, ad, a8, ae, a9, ba, bb, bc, af, bd, ag, be, ah, bf, bg, bh int32
	var bi, ai, bj, aj, bk, ak, bl, bm, bn, bo, al, bp, am, bq, an, br int32
	var bs, bt, bu, ao, ap, bv, aq, bw, ar, bx, by, bz, bA, as, f, bB int32
	var at, bC, au, bD, bE, av, aw, ax, ay, az, aA, bF, aB, bG, bH, aC int32
	var aD, aE, aF, r, s, aG, aH, d, aI, h, t, aJ, aK, u, aL, aM int32
	var j int32
	var bI int64
	_, _, _ = aU, aY, a1
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bI = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 86521
	aY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	Q = g + 7696
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l2 < 1 {
		goto t
	}
	R = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if l2 < 1 {
		goto v
	}
	S = g + 29040
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, g+106044, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	V = m.G1
	Fn2591(m, V+86088, 156, V+2886)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
k:
	X = 0
	if X <= W {
		goto x
	}
	d = 157
a:
	aI = m.G1
	Fn2591(m, aI+86088, d, aI+2886)
	a = m.M
	h = X
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = h
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		j = h
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = h
	goto c
y:
	a2 = m.Env.PyObject_SetAttr(m, c, O, i)
	a = m.M
	W = a2
	goto k
d:
	aV = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[39])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if P == 0 {
		goto y
	}
	aX = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, i)
	a = m.M
	W = aX
	goto k
h:
	switch l2 + -1 {
	case 0:
		A = 0
		goto m
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	y = 0
	aP = m.G1
	aQ = Fn2694(m, l3, l1+l2<<2, b+56, y, b+72, l2, v, aP+86521, y)
	a = m.M
	if aQ < y {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G != 0 {
		z = G
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(D)+8))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	z = k
A:
	if l2 != 0 {
		i = z
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aR != 0 {
		i = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106664
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, l+106044, b+32)
	a = m.M
	goto e
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto i
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto j
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if A != 0 {
		i = A
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(D)+8))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	i = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	A = o
	goto m
r:
	Q = g + 8377
	goto s
t:
	R = 1
	goto u
v:
	S = g + 106664
	goto w
x:
	e = m.Env.PyList_New(m, int32(0))
	a = m.M
	if e == 0 {
		d = 158
		goto a
	}
	a3 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[108])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+76))
	if Z == 0 {
		goto H
	}
	a5 = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, c, Y, e)
	a = m.M
	aa = a5
I:
	if 0 <= aa {
		goto J
	}
	r = 158
	s = e
K:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		d = r
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = r
	goto a
H:
	a6 = m.Env.PyObject_SetAttr(m, c, Y, e)
	a = m.M
	aa = a6
	goto I
J:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	a7 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[109])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if ae == 0 {
		goto L
	}
	a9 = m.G5
	ba = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, a9)
	a = m.M
	af = ba
M:
	if 0 <= af {
		goto N
	}
	d = 159
	goto a
L:
	bb = m.G5
	bc = m.Env.PyObject_SetAttr(m, c, ad, bb)
	a = m.M
	af = bc
	goto M
N:
	bd = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[110])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if ah == 0 {
		goto O
	}
	bf = m.G5
	bg = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, bf)
	a = m.M
	ai = bg
P:
	if 0 <= ai {
		goto Q
	}
	d = 160
	goto a
O:
	bh = m.G5
	bi = m.Env.PyObject_SetAttr(m, c, ag, bh)
	a = m.M
	ai = bi
	goto P
Q:
	bj = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[111])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if ak == 0 {
		goto R
	}
	bl = m.G5
	bm = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, bl)
	a = m.M
	al = bm
S:
	if 0 <= al {
		goto T
	}
	d = 161
	goto a
R:
	bn = m.G5
	bo = m.Env.PyObject_SetAttr(m, c, aj, bn)
	a = m.M
	al = bo
	goto S
T:
	bp = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[112])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if an == 0 {
		goto U
	}
	br = m.G5
	bs = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, br)
	a = m.M
	ao = bs
V:
	ap = 163
	if ao < 0 {
		d = ap
		goto a
	}
	bv = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[113])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if ar == 0 {
		goto W
	}
	bx = m.G5
	by = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, bx)
	a = m.M
	as = by
X:
	if as < 0 {
		d = ap
		goto a
	}
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f != 0 {
		goto Y
	}
	d = 164
	goto a
U:
	bt = m.G5
	bu = m.Env.PyObject_SetAttr(m, c, am, bt)
	a = m.M
	ao = bu
	goto V
W:
	bz = m.G5
	bA = m.Env.PyObject_SetAttr(m, c, aq, bz)
	a = m.M
	as = bA
	goto X
Y:
	bB = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[114])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	if au == 0 {
		goto Z
	}
	bD = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, c, at, f)
	a = m.M
	av = bD
aa:
	if 0 <= av {
		goto ab
	}
	r = 164
	s = f
	goto K
Z:
	bE = m.Env.PyObject_SetAttr(m, c, at, f)
	a = m.M
	av = bE
	goto aa
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[56])))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[115])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bF)+76))
	if aB == 0 {
		goto ac
	}
	bG = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, az)
	a = m.M
	aC = bG
ad:
	if 0 <= aC {
		goto ae
	}
	d = 166
	goto a
ac:
	bH = m.Env.PyObject_SetAttr(m, c, aA, az)
	a = m.M
	aC = bH
	goto ad
ae:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		h = aD
		goto l
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	h = aF
	goto l
}
func Fn2791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, L, aP, C, D, N, E, O, F, aQ, aR, P, aS, Q, aT int32
	var R, G, aU, q, aV, aW, aX, r, S, T, s, U, H, I, V, aY int32
	var W, aZ, X, f, a0, Y, a1, Z, a2, a3, e, a4, a5, a6, d, n int32
	var aa, ab, ac, a7, ad, a8, ae, a9, i, g, h, ba, bb, bc, j, bd int32
	var af, ag, ah, be, bf, bg, t, ai, aj, ak, al, am, an, u, J, bh int32
	var bi, bj, ao, ap, bk, bl, c, aq, ar, as, at, bm, bn, v, au, K int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, bo, aE, bp, bq, w, x, y int32
	var z, aF, k, l, o, aG, aH, aI, aJ, A, aK, aL, B, aM, aN, p int32
	var br int64
	_, _, _ = aX, bd, bg
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	L = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	br = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto f
	}
	if C == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 86521
	bd = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	af = j + 7696
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto A
	}
	ag = 2
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto C
	}
	ah = j + 29040
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, j+106044, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ak = m.G1
	Fn2591(m, ak+82693, 991, ak+2886)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
h:
	if l == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		p = k
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		p = k
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		p = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = k
	goto b
c:
	aF = m.G1
	Fn2591(m, aF+82693, x, aF+2886)
	a = m.M
	k = 0
	l = y
	o = z
	goto h
d:
	x = 993
	y = 0
	z = w
	goto c
E:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = m.G5
	if 1073741823 < aD {
		w = bo
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	bp = m.G5
	if aE != 0 {
		w = bp
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bq = m.G5
	w = bq
	goto d
F:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	am = b + 68
	an = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[116])))
	J = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[117])))
	if J != bh {
		goto H
	}
	ao = 24
I:
	ap = *(*int32)(unsafe.Add(a, uint32(u+ao)))
	if ap == 0 {
		goto q
	}
	bk = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, am, -2147483646, 0)
	a = m.M
	c = bk
J:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	as = 995
	if c == 0 {
		x = as
		y = i
		z = g
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bn, b+64, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto k
	}
	K = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		aw = K
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto k
	}
	aw = av
L:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if v == 0 {
		x = as
		y = i
		z = g
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		k = aA
		l = i
		o = g
		goto h
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	k = aC
	l = i
	o = g
	goto h
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
M:
	a1 = m.G5
	if f != a1 {
		i = 0
		g = f
		goto N
	}
	Z = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[120])))
	e = Fn2580(m, a3, b+64, 1)
	a = m.M
	a4 = m.G5
	if e == 0 {
		w = a4
		goto d
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[119])))
	d = Fn2581(m, e, a6)
	a = m.M
	if d == 0 {
		goto E
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
O:
	a7 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ad {
		goto u
	}
	a8 = m.G5
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ae
	if ae != 0 {
		goto u
	}
	a9 = m.G5
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
u:
	i = d
	g = d
N:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto F
	}
	ba = m.G1
	bb = m.G6
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+52746)
	a = m.M
	x = 995
	y = i
	z = g
	goto c
m:
	switch l2 + -1 {
	case 0:
		H = 0
		goto v
	case 1:
		goto P
	default:
		goto x
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
n:
	F = 0
	aQ = m.G1
	aR = Fn2694(m, l3, l1+l2<<2, b+64, F, b+56, l2, C, aQ+86521, F)
	a = m.M
	if aR < F {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P != 0 {
		G = P
		goto Q
	}
	aS = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Q {
		goto R
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q + 1
R:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	G = R
Q:
	if l2 != 0 {
		f = G
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU != 0 {
		f = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106664
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, q+106044, b+32)
	a = m.M
	goto f
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	goto n
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto o
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	if H != 0 {
		f = H
		goto e
	}
	aY = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < W {
		goto V
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = W + 1
V:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	f = X
	goto e
P:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	H = s
	goto v
y:
	af = j + 8377
	goto z
A:
	ag = 1
	goto B
C:
	ah = j + 106664
	goto D
q:
	bl = m.Env.PyObject_VectorcallDict(m, u, am, int32(-2147483646), int32(0))
	a = m.M
	c = bl
	goto J
H:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bi&8 == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ao = bj
	goto I
}
func Fn4468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aQ, b, T, s, U, D, V, E, W, F, X, aR, aS, G, Y int32
	var H, Z, I, aa, t, aT, aU, aV, aW, aX, ab, ac, J, K, aY, L int32
	var N, i, j, aZ, a0, a1, a2, ad, O, f, a3, a4, ae, a5, d, a6 int32
	var a7, c, n, af, ag, ah, a8, ai, a9, aj, ba, bb, k, bc, bd, o int32
	var p, ak, al, P, Q, am, an, u, e, g, v, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, w, aA, aB, aC, R, l, aD, aE, h int32
	var x, aF, aG, y, aH, aI, q, z, be, bf, bg, A, aJ, aK, B, aL int32
	var aM, C, aN, aO, aP, r int32
	var bh, bi int64
	_, _ = aV, bg
	S = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == S {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto p
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 96100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29040
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, t+106044, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	aP = m.G1
	Fn4343(m, aP+96066, 149, aP+2051)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 96100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 29040
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+106044, b+32)
	a = m.M
	goto b
z:
	q = j + 2
	goto a
A:
	q = j + 3
	goto a
B:
	q = l2 + K
	goto a
e:
	O = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[124])))
	ae = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[125])))
	d = Fn4332(m, a4, b+64, ae, a5, ae)
	a = m.M
	if d == 0 {
		goto f
	}
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[123])))
	c = Fn4333(m, d, a7)
	a = m.M
	if c == 0 {
		goto C
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
D:
	a8 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[126])))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if aj == 0 {
		goto E
	}
	ba = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	k = ba
F:
	if k == 0 {
		goto G
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G32
	if bc == bd {
		goto H
	}
	u = b + 68
	e = 0
	g = c
	v = -2147483647
k:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ao = Fn4342(m, g, u, v)
	a = m.M
	if e == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if ao == 0 {
		goto g
	}
	w = ao
I:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		l = w
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		l = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = w
m:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		h = l
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		h = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = l
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		r = h
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		r = h
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		r = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = h
	goto d
v:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		N = l2
		goto J
	}
	J = b + 80 + l2<<2
	K = 0
K:
	aY = *(*int32)(unsafe.Add(a, uint32(J)))
	if aY == 0 {
		goto B
	}
	L = K + 1
	if ac^L != 3 {
		J = J + 4
		K = L
		goto K
	}
	N = l2 + L
J:
	if uint32(l2) < 3 {
		goto e
	}
	i = b + 80 + N<<2
	j = N
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aZ == 0 {
		q = j
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a0 != 0 {
		goto M
	}
	q = j + 1
	goto a
w:
	aW = m.G1
	aX = Fn4449(m, l3, U, b+64, b+80, l2, s, aW+96100)
	a = m.M
	if aX < 0 {
		goto b
	}
	goto v
p:
	if l2 != 3 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto e
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	aR = m.G1
	aS = Fn4449(m, l3, U, b+64, b+80, l2, s, aR+96100)
	a = m.M
	if aS < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto v
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto q
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto r
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a1 == 0 {
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a2 == 0 {
		goto A
	}
	ad = j + 4
	if ad != 3 {
		i = i + 16
		j = ad
		goto L
	}
	goto e
f:
	aC = m.G1
	Fn4343(m, aC+96066, 153, aC+2051)
	a = m.M
	R = 0
	if f == R {
		h = R
		goto n
	}
	l = R
	goto m
g:
	az = m.G1
	Fn4343(m, az+96066, 155, az+2051)
	a = m.M
	w = 0
	goto I
G:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
C:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
E:
	bb = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	k = bb
	goto F
H:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = al + 1
U:
	P = 2
	Q = b + 64
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		u = Q
		e = p
		g = o
		v = P
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		u = Q
		e = p
		g = o
		v = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = Q
	e = p
	g = o
	v = P
	goto k
}
func Fn4932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, L, aT, u, N, C, O, D, P, aU, aV, E, Q, F, R int32
	var v, aW, aX, aY, aZ, a0, S, G, H, T, a1, U, V, I, i, j int32
	var a2, a3, a4, a5, W, a6, X, Y, e, a7, Z, a8, a9, k, aa, ab int32
	var ba, ac, bb, J, bc, p, ad, ae, bd, be, bf, af, c, bg, ag, bh int32
	var ah, bi, bj, d, w, ai, bk, bl, l, f, aj, ak, al, am, bm, an int32
	var K, bn, ao, q, ap, g, aq, r, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, n, aE, aF, aG, aH, o, aI, h, x, aJ, aK int32
	var y, aL, aM, s, z, bo, bp, bq, A, aN, aO, B, aP, aQ, aR, t int32
	var br int64
	_, _ = aY, bq
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	L = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	br = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto m
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto n
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 27646
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29040
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+106044, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aR = m.G1
	Fn4659(m, aR+27619, 165, aR+1823)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 27646
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 29040
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, z+106044, b+32)
	a = m.M
	goto c
z:
	s = i + 2
	goto a
A:
	s = i + 3
	goto a
f:
	a6 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[129])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if Z == 0 {
		goto B
	}
	a8 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, e, X)
	a = m.M
	k = a8
C:
	if k != 0 {
		goto D
	}
	o = 166
b:
	aI = m.G1
	Fn4659(m, aI+27619, o, aI+1823)
	a = m.M
	h = 0
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = h
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		t = h
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		t = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = h
	goto e
o:
	S = (2 - l2) & 3
	if S == 0 {
		I = l2
		goto E
	}
	G = l2
	H = b + 56 + l2<<2
	T = S
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a1 == 0 {
		s = G
		goto a
	}
	U = G + 1
	V = T + -1
	if V != 0 {
		G = U
		H = H + 4
		T = V
		goto F
	}
	I = U
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = I
	j = b + 56 + I<<2
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a2 == 0 {
		s = i
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a3 != 0 {
		goto H
	}
	s = i + 1
	goto a
w:
	aZ = m.G1
	a0 = Fn4926(m, l3, N, b+64, b+56, l2, u, aZ+27646)
	a = m.M
	if a0 < 0 {
		goto c
	}
	goto o
m:
	if l2 != 2 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aU = m.G1
	aV = Fn4926(m, l3, N, b+64, b+56, l2, u, aU+27646)
	a = m.M
	if aV < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a4 == 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a5 == 0 {
		goto A
	}
	W = i + 4
	if W != 2 {
		i = W
		j = j + 16
		goto G
	}
	goto f
B:
	a9 = m.Env.PyObject_GetAttr(m, e, X)
	a = m.M
	k = a9
	goto C
D:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ba = m.G5
	if k != ba {
		goto M
	}
	ac = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[130])))
	J = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[131])))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bb, J, bc)
	a = m.M
	if p == 0 {
		goto N
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		c = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	c = p
q:
	bg = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[132])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ah == 0 {
		goto O
	}
	bi = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	d = bi
P:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto Q
	}
	if 1073741823 < w {
		goto r
	}
	ai = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G32
	if bk != bl {
		goto R
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
S:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bm = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[133])))
	if an == 0 {
		goto U
	}
	q = l
	ap = b + 64
	g = an
	aq = 2
	r = f
V:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
W:
	as = m.Env.PyObject_Vectorcall(m, q, ap, aq, g)
	a = m.M
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if as != 0 {
		h = as
		goto i
	}
l:
	o = 167
	goto b
v:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto l
g:
	aE = 167
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		o = aE
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		o = aE
		goto b
	}
	aH = n
	goto v
X:
	n = d
	goto g
Q:
	aC = 167
	if 1073741823 < w {
		o = aC
		goto b
	}
	aD = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aH = c
		goto v
	}
	o = aC
	goto b
U:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		n = l
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		n = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = l
	goto g
M:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		h = e
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
	h = e
	goto i
N:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto Y
	}
	bd = m.G20
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ae, be)
	a = m.M
	if bf == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	af = Fn4666(m, J)
	a = m.M
	if af == 0 {
		goto l
	}
	c = af
	goto q
O:
	bj = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	d = bj
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	bn = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[133])))
	if ao == K {
		goto X
	}
	q = d
	ap = b + 68
	g = ao
	aq = -2147483647
	r = K
	goto V
}
func Fn5027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, c, a8, q, r, L, a9, ba, bb, N, bc, bd, O, P, w, be int32
	var Q, b, C, R, l, bf, bg, S, bh, D, T, E, U, F, V, G int32
	var W, X, bi, bj, bk, Y, Z, aa, ab, ac, ad, ae, x, af, ag, ah int32
	var bl, H, bm, u, ai, aj, bn, bo, bp, ak, e, bq, br, I, J, al int32
	var am, an, ao, v, ap, aq, s, bs, ar, d, as, at, au, av, aw, bt int32
	var bu, bv, bw, ax, ay, az, aA, aB, bx, aC, K, by, aD, bz, bA, f int32
	var y, bB, aE, bC, aF, bD, bE, h, aG, aH, bF, z, aI, bG, bH, bI int32
	var bJ, aJ, bK, aK, bL, bM, g, bN, aL, bO, aM, bP, bQ, t, aN, aO int32
	var aP, aQ, aR, aS, bR, aT, bS, aU, bT, aV, bU, bV, aW, A, B, aX int32
	var i, j, k, n, aY, aZ, a0, a1, a2, a3, o, bW, a4, a5, p, a6 int32
	_, _ = bb, bI
	a7 = m.G0
	c = a7 - 32
	m.G0 = c
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if a8 != 0 {
		a6 = 0
		goto z
	}
	if l2 != 0 {
		goto A
	}
	o = 1198
a:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bW != 0 {
		goto B
	}
	p = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	a6 = p
z:
	m.G0 = c + 32
	return a6
A:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = L + 97854
		a9 = m.G43
		ba = *(*int32)(unsafe.Add(a, uint32(a9)))
		bb = m.Env.PyErr_Format(m, ba, L+10539, c)
		a = m.M
		o = 1199
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bc = m.G11
	if N == bc {
		goto C
	}
	bd = m.G13
	if N != bd {
		goto D
	}
C:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		P = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
	P = 0
E:
	b = r
	C = P
	R = 0
F:
	l = R
G:
	if C != 0 {
		goto H
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = m.G11
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bf != bg {
		goto I
	}
	if S <= l {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(bh+l<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if T < 1073741824 {
		F = D
		V = T
		goto i
	}
	G = D
j:
	ad = G
	ae = l + 1
J:
	x = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ad
	if x == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	ah = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[130])))
	H = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[134])))
	bm = *(*int32)(unsafe.Add(a, uint32(H)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bl, H, bm)
	a = m.M
	if u == 0 {
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		e = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	e = u
k:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G32
	if bq == br {
		goto L
	}
	v = e
	ap = -2147483647
	aq = c + 28
	s = 0
M:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	bs = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bs
	ar = 0
	d = Fn4655(m, v, aq, ap, ar)
	a = m.M
	if s == ar {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aw = 1197
	if d == 0 {
		A = aw
		B = b
		goto d
	}
	bt = m.G26
	if d == bt {
		goto m
	}
	bu = m.G14
	if d == bu {
		goto m
	}
	bv = m.G5
	if d != bv {
		goto N
	}
m:
	bw = m.G26
	az = base.B2i32(d == bw)
O:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if az == 0 {
		goto o
	}
	bx = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[135])))
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	by = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aD == 0 {
		goto P
	}
	bz = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, K, aC)
	a = m.M
	f = bz
Q:
	y = 1198
	if f == 0 {
		A = y
		B = b
		goto d
	}
	bB = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[136])))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aF == 0 {
		goto R
	}
	bD = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, f, aE)
	a = m.M
	h = bD
S:
	if h != 0 {
		goto T
	}
	i = 0
	j = f
	k = y
	n = b
e:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if j == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if i == 0 {
		o = k
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		o = k
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		o = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = k
	goto a
d:
	aX = 0
	i = aX
	j = aX
	k = A
	n = B
	goto e
q:
	A = 1199
	B = aW
	goto d
D:
	w = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if w == 0 {
		o = 1199
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(be)+112))
	if Q == 0 {
		aW = w
		goto q
	}
	b = w
	C = Q
	R = -1
	goto F
r:
	A = 1197
	B = b
	goto d
s:
	i = h
	j = 0
	k = y
	n = b
	goto e
U:
	bR = m.G26
	aT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aT {
		goto V
	}
	bS = m.G26
	*(*int32)(unsafe.Add(a, uint32(bS))) = aT + 1
V:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	bT = m.G26
	if 1073741823 < aU {
		p = bT
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	bU = m.G26
	if aV != 0 {
		p = bU
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	bV = m.G26
	p = bV
	goto b
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto t
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
t:
	aa = m.G14
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		p = aa
		goto b
	}
	ac = m.G14
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	p = ac
	goto b
H:
	W = m.T0[C].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if W != 0 {
		ad = W
		ae = l
		goto J
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto c
	}
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = Fn4694(m, X, bj)
	a = m.M
	if bk == 0 {
		aW = b
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
	G = F
	goto j
I:
	if S <= l {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+16+l<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		G = E
		goto j
	}
	F = E
	V = U
	goto i
K:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto W
	}
	bn = m.G20
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, aj, bo)
	a = m.M
	if bp == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ak = Fn4666(m, H)
	a = m.M
	if ak == 0 {
		goto r
	}
	e = ak
	goto k
L:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
X:
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = am + 1
Y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	v = I
	ap = 2
	aq = c + 24
	s = J
	goto M
N:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ay < ax {
		i = ax
		j = d
		k = aw
		n = b
		goto e
	}
	az = ay
	goto O
o:
	goto U
P:
	bA = m.Env.PyObject_GetAttr(m, K, aC)
	a = m.M
	f = bA
	goto Q
R:
	bE = m.Env.PyObject_GetAttr(m, f, aE)
	a = m.M
	h = bE
	goto S
T:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	z = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if z == 0 {
		aI = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI + 75481
		bG = m.G17
		bH = *(*int32)(unsafe.Add(a, uint32(bG)))
		bI = m.Env.PyErr_Format(m, bH, aI+67147, c+16)
		a = m.M
		goto s
	}
	bJ = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[135])))
	bK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if aK == 0 {
		goto Z
	}
	bL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, z, aJ)
	a = m.M
	g = bL
aa:
	if g == 0 {
		goto s
	}
	bN = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[136])))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aM == 0 {
		goto ab
	}
	bP = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, g, aL)
	a = m.M
	t = bP
ac:
	if t == 0 {
		i = h
		j = g
		k = y
		n = b
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if h == t {
		l = ae
		goto G
	}
	goto o
Z:
	bM = m.Env.PyObject_GetAttr(m, z, aJ)
	a = m.M
	g = bM
	goto aa
ab:
	bQ = m.Env.PyObject_GetAttr(m, g, aL)
	a = m.M
	t = bQ
	goto ac
B:
	a4 = 0
	Fn4949(m, a4)
	a = m.M
	a5 = m.G1
	Fn4659(m, a5+37055, o, a5+1823)
	a = m.M
	p = a4
	goto b
}
func Fn5853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, a0, b, a1, E, F, Q, a2, a3, h, A, a4, a5, a6, B, R int32
	var o, a7, S, a8, T, a9, C, ba, bb, bc, U, V, bd, d, W, be int32
	var G, bf, r, X, Y, bg, bh, bi, Z, e, bj, aa, bk, ab, bl, bm int32
	var i, ac, ad, ae, af, ag, ah, ai, aj, bn, H, bo, s, ak, al, bp int32
	var bq, br, am, an, ao, ap, c, aq, bs, I, bt, t, ar, as, bu, bv int32
	var bw, at, f, bx, au, by, av, bz, bA, p, aw, ax, bB, bC, J, K int32
	var ay, az, aA, aB, u, q, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, L, N, aN, aO, aP, O, v, w, x, y, aQ, aR, j, k, l int32
	var aS, aT, aU, aV, g, aW, n, D, aX, aY, aZ, z int32
	var bD int64
	_, _ = a6, bc
	P = 0
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	a1 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == P {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 55577
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 106664
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, C+106044, b)
	a = m.M
b:
	aZ = m.G1
	Fn5720(m, aZ+55555, 535, aZ+1906)
	a = m.M
	z = 0
c:
	m.G0 = b + 80
	return z
k:
	if d != 0 {
		goto D
	}
	g = 538
a:
	aW = m.G1
	Fn5720(m, aW+55555, g, aW+1906)
	a = m.M
	n = 0
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		z = n
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		z = n
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		z = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	z = n
	goto c
E:
	bd = m.Env.PyObject_GetAttr(m, o, S)
	a = m.M
	d = bd
	goto k
F:
	if h == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
e:
	a7 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[138])))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if T == 0 {
		goto E
	}
	a9 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, o, S)
	a = m.M
	d = a9
	goto k
i:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	o = B
	goto e
j:
	a2 = m.G1
	a3 = Fn5817(m, l3, l1+l2<<2, b+64, b+60, l2, E, a2+55577)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a3 < 0 {
		goto F
	}
	if l2 != 0 {
		o = h
		goto e
	}
	if h != 0 {
		o = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 55577
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 106664
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, A+106044, b+32)
	a = m.M
	goto b
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto j
D:
	W = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[139])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[140])))
	bf = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, be, G, bf)
	a = m.M
	if r == 0 {
		goto I
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		e = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
	e = r
l:
	bj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[141])))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ab == 0 {
		goto J
	}
	bl = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, e, aa)
	a = m.M
	i = bl
K:
	if i != 0 {
		goto L
	}
	L = 0
	N = e
M:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aP = 538
	O = 0
	if N == O {
		j = aP
		k = L
		l = O
		goto f
	}
	v = aP
	w = L
	x = N
	y = O
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		j = v
		k = w
		l = y
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		j = v
		k = w
		l = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = v
	k = w
	l = y
f:
	if k == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if l == 0 {
		g = j
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		g = j
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		g = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = j
	goto a
o:
	L = aM
	N = 0
	goto M
p:
	aM = 0
	goto o
I:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto N
	}
	bg = m.G20
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, Y, bh)
	a = m.M
	if bi == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Z = Fn5723(m, G)
	a = m.M
	if Z == 0 {
		goto p
	}
	e = Z
	goto l
J:
	bm = m.Env.PyObject_GetAttr(m, e, aa)
	a = m.M
	i = bm
	goto K
L:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ae = m.Env.PyObject_IsInstance(m, d, i)
	a = m.M
	if ae == -1 {
		aM = i
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if ae == 0 {
		goto O
	}
	aj = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[139])))
	H = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[142])))
	bo = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bn, H, bo)
	a = m.M
	if s == 0 {
		goto P
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		c = s
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
	c = s
t:
	aq = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[139])))
	I = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[140])))
	bt = *(*int32)(unsafe.Add(a, uint32(I)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bs, I, bt)
	a = m.M
	if t == 0 {
		goto Q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		f = t
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	f = t
u:
	bx = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[143])))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if av == 0 {
		goto R
	}
	bz = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	p = bz
S:
	if p != 0 {
		goto T
	}
	v = 539
	w = 0
	x = c
	y = f
	goto n
O:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		n = an
		goto d
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	n = ap
	goto d
P:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto v
	}
	bp = m.G20
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, al, bq)
	a = m.M
	if br != 0 {
		goto U
	}
	g = 539
	goto a
v:
	am = Fn5723(m, H)
	a = m.M
	if am != 0 {
		c = am
		goto t
	}
	g = 539
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
w:
	aL = 0
	v = 539
	w = aL
	x = c
	y = aL
	goto n
Q:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto V
	}
	bu = m.G20
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, as, bv)
	a = m.M
	if bw == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	at = Fn5723(m, I)
	a = m.M
	if at == 0 {
		goto w
	}
	f = at
	goto u
R:
	bA = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	p = bA
	goto S
T:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G32
	if bB == bC {
		goto W
	}
	u = c
	q = 0
	aC = b + 68
	aD = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	aE = Fn5718(m, u, aC, aD)
	a = m.M
	if q == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if aE != 0 {
		n = aE
		goto d
	}
	g = 539
	goto a
W:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = az + 1
Z:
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
	u = J
	q = K
	aC = b + 64
	aD = 3
	goto X
}
func Fn5902(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, x, y, a4, z, A, c, B, C, a5, D, E, d, F, G, a6 int32
	var H, I, e, J, K, a7, L, N, f, O, P, a8, Q, R, g, S int32
	var T, a9, U, V, h, W, X, ba, Y, Z, i, aa, ab, bb, ac, ad int32
	var j, ae, af, bc, ag, ah, k, ai, aj, bd, ak, al, l, am, an, be int32
	var ao, ap, n, aq, ar, bf, as, at, o, au, av, bg, aw, ax, p, ay int32
	var az, bh, aA, aB, q, aC, aD, bi, aE, aF, r, aG, aH, bj, aI, aJ int32
	var s, aK, aL, bk, aM, aN, t, aO, aP, bl, aQ, aR, u, aS, aT, bm int32
	var aU, aV, v, aW, aX, bn, aY, aZ, w, a0, a1, bo, a2, a3 int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
	} else {
		a4 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a4))) = y + 1
	}
	if b == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = A
			if A != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
	} else {
		a5 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a5))) = C + 1
	}
	if c == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = E
			if E != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
	} else {
		a6 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a6))) = G + 1
	}
	if d == 0 {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = I
			if I != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
	} else {
		a7 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a7))) = K + 1
	}
	if e == 0 {
	} else {
		L = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = N
			if N != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
	} else {
		a8 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a8))) = P + 1
	}
	if f == 0 {
	} else {
		Q = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = R
			if R != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = S
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
	} else {
		a9 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a9))) = T + 1
	}
	if g == 0 {
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < U {
		} else {
			V = U + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = V
			if V != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
	} else {
		ba = m.G5
		*(*int32)(unsafe.Add(a, uint32(ba))) = X + 1
	}
	if h == 0 {
	} else {
		Y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < Y {
		} else {
			Z = Y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = Z
			if Z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
	} else {
		bb = m.G5
		*(*int32)(unsafe.Add(a, uint32(bb))) = ab + 1
	}
	if i == 0 {
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ac {
		} else {
			ad = ac + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = ad
			if ad != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
	} else {
		bc = m.G5
		*(*int32)(unsafe.Add(a, uint32(bc))) = af + 1
	}
	if j == 0 {
	} else {
		ag = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < ag {
		} else {
			ah = ag + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = ah
			if ah != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
	} else {
		bd = m.G5
		*(*int32)(unsafe.Add(a, uint32(bd))) = aj + 1
	}
	if k == 0 {
	} else {
		ak = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < ak {
		} else {
			al = ak + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = al
			if al != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
	} else {
		be = m.G5
		*(*int32)(unsafe.Add(a, uint32(be))) = an + 1
	}
	if l == 0 {
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < ao {
		} else {
			ap = ao + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ap
			if ap != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
	} else {
		bf = m.G5
		*(*int32)(unsafe.Add(a, uint32(bf))) = ar + 1
	}
	if n == 0 {
	} else {
		as = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < as {
		} else {
			at = as + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = at
			if at != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = au
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
	} else {
		bg = m.G5
		*(*int32)(unsafe.Add(a, uint32(bg))) = av + 1
	}
	if o == 0 {
	} else {
		aw = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aw {
		} else {
			ax = aw + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ax
			if ax != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
	} else {
		bh = m.G5
		*(*int32)(unsafe.Add(a, uint32(bh))) = az + 1
	}
	if p == 0 {
	} else {
		aA = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aA {
		} else {
			aB = aA + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aB
			if aB != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
	} else {
		bi = m.G5
		*(*int32)(unsafe.Add(a, uint32(bi))) = aD + 1
	}
	if q == 0 {
	} else {
		aE = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aE {
		} else {
			aF = aE + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aF
			if aF != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
	} else {
		bj = m.G5
		*(*int32)(unsafe.Add(a, uint32(bj))) = aH + 1
	}
	if r == 0 {
	} else {
		aI = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aI {
		} else {
			aJ = aI + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aJ
			if aJ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
	} else {
		bk = m.G5
		*(*int32)(unsafe.Add(a, uint32(bk))) = aL + 1
	}
	if s == 0 {
	} else {
		aM = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < aM {
		} else {
			aN = aM + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = aN
			if aN != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
	} else {
		bl = m.G5
		*(*int32)(unsafe.Add(a, uint32(bl))) = aP + 1
	}
	if t == 0 {
	} else {
		aQ = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < aQ {
		} else {
			aR = aQ + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = aR
			if aR != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
	} else {
		bm = m.G5
		*(*int32)(unsafe.Add(a, uint32(bm))) = aT + 1
	}
	if u == 0 {
	} else {
		aU = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < aU {
		} else {
			aV = aU + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = aV
			if aV != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
	} else {
		bn = m.G5
		*(*int32)(unsafe.Add(a, uint32(bn))) = aX + 1
	}
	if v == 0 {
	} else {
		aY = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < aY {
		} else {
			aZ = aY + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = aZ
			if aZ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
	} else {
		bo = m.G5
		*(*int32)(unsafe.Add(a, uint32(bo))) = a1 + 1
	}
	if w == 0 {
	} else {
		a2 = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < a2 {
		} else {
			a3 = a2 + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = a3
			if a3 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, w)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5995(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, x, y, a4, z, A, c, B, C, a5, D, E, d, F, G, a6 int32
	var H, I, e, J, K, a7, L, N, f, O, P, a8, Q, R, g, S int32
	var T, a9, U, V, h, W, X, ba, Y, Z, i, aa, ab, bb, ac, ad int32
	var j, ae, af, bc, ag, ah, k, ai, aj, bd, ak, al, l, am, an, be int32
	var ao, ap, n, aq, ar, bf, as, at, o, au, av, bg, aw, ax, p, ay int32
	var az, bh, aA, aB, q, aC, aD, bi, aE, aF, r, aG, aH, bj, aI, aJ int32
	var s, aK, aL, bk, aM, aN, t, aO, aP, bl, aQ, aR, u, aS, aT, bm int32
	var aU, aV, v, aW, aX, bn, aY, aZ, w, a0, a1, bo, a2, a3 int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
	} else {
		a4 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a4))) = y + 1
	}
	if b == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = A
			if A != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
	} else {
		a5 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a5))) = C + 1
	}
	if c == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = E
			if E != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
	} else {
		a6 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a6))) = G + 1
	}
	if d == 0 {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = I
			if I != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
	} else {
		a7 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a7))) = K + 1
	}
	if e == 0 {
	} else {
		L = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = N
			if N != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
	} else {
		a8 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a8))) = P + 1
	}
	if f == 0 {
	} else {
		Q = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = R
			if R != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = S
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
	} else {
		a9 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a9))) = T + 1
	}
	if g == 0 {
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < U {
		} else {
			V = U + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = V
			if V != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
	} else {
		ba = m.G5
		*(*int32)(unsafe.Add(a, uint32(ba))) = X + 1
	}
	if h == 0 {
	} else {
		Y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < Y {
		} else {
			Z = Y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = Z
			if Z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
	} else {
		bb = m.G5
		*(*int32)(unsafe.Add(a, uint32(bb))) = ab + 1
	}
	if i == 0 {
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ac {
		} else {
			ad = ac + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = ad
			if ad != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
	} else {
		bc = m.G5
		*(*int32)(unsafe.Add(a, uint32(bc))) = af + 1
	}
	if j == 0 {
	} else {
		ag = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < ag {
		} else {
			ah = ag + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = ah
			if ah != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
	} else {
		bd = m.G5
		*(*int32)(unsafe.Add(a, uint32(bd))) = aj + 1
	}
	if k == 0 {
	} else {
		ak = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < ak {
		} else {
			al = ak + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = al
			if al != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
	} else {
		be = m.G5
		*(*int32)(unsafe.Add(a, uint32(be))) = an + 1
	}
	if l == 0 {
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < ao {
		} else {
			ap = ao + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ap
			if ap != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
	} else {
		bf = m.G5
		*(*int32)(unsafe.Add(a, uint32(bf))) = ar + 1
	}
	if n == 0 {
	} else {
		as = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < as {
		} else {
			at = as + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = at
			if at != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = au
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
	} else {
		bg = m.G5
		*(*int32)(unsafe.Add(a, uint32(bg))) = av + 1
	}
	if o == 0 {
	} else {
		aw = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aw {
		} else {
			ax = aw + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ax
			if ax != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
	} else {
		bh = m.G5
		*(*int32)(unsafe.Add(a, uint32(bh))) = az + 1
	}
	if p == 0 {
	} else {
		aA = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aA {
		} else {
			aB = aA + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aB
			if aB != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
	} else {
		bi = m.G5
		*(*int32)(unsafe.Add(a, uint32(bi))) = aD + 1
	}
	if q == 0 {
	} else {
		aE = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aE {
		} else {
			aF = aE + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aF
			if aF != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
	} else {
		bj = m.G5
		*(*int32)(unsafe.Add(a, uint32(bj))) = aH + 1
	}
	if r == 0 {
	} else {
		aI = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aI {
		} else {
			aJ = aI + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aJ
			if aJ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
	} else {
		bk = m.G5
		*(*int32)(unsafe.Add(a, uint32(bk))) = aL + 1
	}
	if s == 0 {
	} else {
		aM = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < aM {
		} else {
			aN = aM + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = aN
			if aN != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
	} else {
		bl = m.G5
		*(*int32)(unsafe.Add(a, uint32(bl))) = aP + 1
	}
	if t == 0 {
	} else {
		aQ = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < aQ {
		} else {
			aR = aQ + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = aR
			if aR != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
	} else {
		bm = m.G5
		*(*int32)(unsafe.Add(a, uint32(bm))) = aT + 1
	}
	if u == 0 {
	} else {
		aU = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < aU {
		} else {
			aV = aU + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = aV
			if aV != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
	} else {
		bn = m.G5
		*(*int32)(unsafe.Add(a, uint32(bn))) = aX + 1
	}
	if v == 0 {
	} else {
		aY = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < aY {
		} else {
			aZ = aY + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = aZ
			if aZ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
	} else {
		bo = m.G5
		*(*int32)(unsafe.Add(a, uint32(bo))) = a1 + 1
	}
	if w == 0 {
	} else {
		a2 = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < a2 {
		} else {
			a3 = a2 + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = a3
			if a3 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, w)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6446(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, x, y, a4, z, A, c, B, C, a5, D, E, d, F, G, a6 int32
	var H, I, e, J, K, a7, L, N, f, O, P, a8, Q, R, g, S int32
	var T, a9, U, V, h, W, X, ba, Y, Z, i, aa, ab, bb, ac, ad int32
	var j, ae, af, bc, ag, ah, k, ai, aj, bd, ak, al, l, am, an, be int32
	var ao, ap, n, aq, ar, bf, as, at, o, au, av, bg, aw, ax, p, ay int32
	var az, bh, aA, aB, q, aC, aD, bi, aE, aF, r, aG, aH, bj, aI, aJ int32
	var s, aK, aL, bk, aM, aN, t, aO, aP, bl, aQ, aR, u, aS, aT, bm int32
	var aU, aV, v, aW, aX, bn, aY, aZ, w, a0, a1, bo, a2, a3 int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
	} else {
		a4 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a4))) = y + 1
	}
	if b == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = A
			if A != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
	} else {
		a5 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a5))) = C + 1
	}
	if c == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = E
			if E != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
	} else {
		a6 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a6))) = G + 1
	}
	if d == 0 {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = I
			if I != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
	} else {
		a7 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a7))) = K + 1
	}
	if e == 0 {
	} else {
		L = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = N
			if N != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
	} else {
		a8 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a8))) = P + 1
	}
	if f == 0 {
	} else {
		Q = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = R
			if R != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = S
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
	} else {
		a9 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a9))) = T + 1
	}
	if g == 0 {
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < U {
		} else {
			V = U + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = V
			if V != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
	} else {
		ba = m.G5
		*(*int32)(unsafe.Add(a, uint32(ba))) = X + 1
	}
	if h == 0 {
	} else {
		Y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < Y {
		} else {
			Z = Y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = Z
			if Z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
	} else {
		bb = m.G5
		*(*int32)(unsafe.Add(a, uint32(bb))) = ab + 1
	}
	if i == 0 {
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ac {
		} else {
			ad = ac + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = ad
			if ad != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
	} else {
		bc = m.G5
		*(*int32)(unsafe.Add(a, uint32(bc))) = af + 1
	}
	if j == 0 {
	} else {
		ag = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < ag {
		} else {
			ah = ag + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = ah
			if ah != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
	} else {
		bd = m.G5
		*(*int32)(unsafe.Add(a, uint32(bd))) = aj + 1
	}
	if k == 0 {
	} else {
		ak = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < ak {
		} else {
			al = ak + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = al
			if al != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
	} else {
		be = m.G5
		*(*int32)(unsafe.Add(a, uint32(be))) = an + 1
	}
	if l == 0 {
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < ao {
		} else {
			ap = ao + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ap
			if ap != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
	} else {
		bf = m.G5
		*(*int32)(unsafe.Add(a, uint32(bf))) = ar + 1
	}
	if n == 0 {
	} else {
		as = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < as {
		} else {
			at = as + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = at
			if at != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = au
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
	} else {
		bg = m.G5
		*(*int32)(unsafe.Add(a, uint32(bg))) = av + 1
	}
	if o == 0 {
	} else {
		aw = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aw {
		} else {
			ax = aw + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ax
			if ax != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
	} else {
		bh = m.G5
		*(*int32)(unsafe.Add(a, uint32(bh))) = az + 1
	}
	if p == 0 {
	} else {
		aA = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aA {
		} else {
			aB = aA + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aB
			if aB != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
	} else {
		bi = m.G5
		*(*int32)(unsafe.Add(a, uint32(bi))) = aD + 1
	}
	if q == 0 {
	} else {
		aE = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aE {
		} else {
			aF = aE + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aF
			if aF != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
	} else {
		bj = m.G5
		*(*int32)(unsafe.Add(a, uint32(bj))) = aH + 1
	}
	if r == 0 {
	} else {
		aI = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aI {
		} else {
			aJ = aI + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aJ
			if aJ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
	} else {
		bk = m.G5
		*(*int32)(unsafe.Add(a, uint32(bk))) = aL + 1
	}
	if s == 0 {
	} else {
		aM = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < aM {
		} else {
			aN = aM + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = aN
			if aN != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
	} else {
		bl = m.G5
		*(*int32)(unsafe.Add(a, uint32(bl))) = aP + 1
	}
	if t == 0 {
	} else {
		aQ = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < aQ {
		} else {
			aR = aQ + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = aR
			if aR != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
	} else {
		bm = m.G5
		*(*int32)(unsafe.Add(a, uint32(bm))) = aT + 1
	}
	if u == 0 {
	} else {
		aU = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < aU {
		} else {
			aV = aU + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = aV
			if aV != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
	} else {
		bn = m.G5
		*(*int32)(unsafe.Add(a, uint32(bn))) = aX + 1
	}
	if v == 0 {
	} else {
		aY = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < aY {
		} else {
			aZ = aY + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = aZ
			if aZ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
	} else {
		bo = m.G5
		*(*int32)(unsafe.Add(a, uint32(bo))) = a1 + 1
	}
	if w == 0 {
	} else {
		a2 = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < a2 {
		} else {
			a3 = a2 + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = a3
			if a3 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, w)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aY, b, d, B, h, aZ, a0, H, a1, I, a2, J, i, K, a3 int32
	var L, a4, N, j, O, a5, P, a6, Q, k, R, a7, S, a8, T, l int32
	var U, a9, V, ba, W, n, X, bb, Y, bc, Z, o, aa, bd, ab, be int32
	var ac, p, ad, bf, ae, bg, af, q, ag, bh, ah, bi, ai, r, aj, bj int32
	var ak, bk, al, s, t, am, bl, bm, bn, bo, bp, C, bq, br, bs, bt int32
	var an, u, bu, bv, bw, D, E, v, ao, ap, aq, ar, as, w, at, bx int32
	var au, av, x, by, bz, aw, ax, ay, az, c, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, bA, y, bB, bC, aL, bD, z, aM, aN, e, aO int32
	var aP, aQ, aR, aS, aT, f, F, A, aU, aV, aW, aX int32
	var g, bE, bF, bG, bH, bI, bJ int64
	_, _, _, _ = bp, bt, bw, by
	G = 0
	aY = m.G0
	b = aY - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = G
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	d = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	if l3 == G {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto f
	}
	if l2 != 0 {
		goto g
	}
	h = 0
	aZ = m.G1
	a0 = Fn6687(m, l3, l1+l2<<2, b+64, h, b+112, h, B, aZ+65171, h)
	a = m.M
	if a0 < h {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H != 0 {
		i = H
		goto k
	}
	a1 = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < I {
		goto l
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = I + 1
l:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	i = J
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if K != 0 {
		j = K
		goto m
	}
	a3 = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < L {
		goto n
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = L + 1
n:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	j = N
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if O != 0 {
		k = O
		goto o
	}
	a5 = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < P {
		goto p
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = P + 1
p:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	k = Q
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if R != 0 {
		l = R
		goto q
	}
	a7 = m.G26
	S = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < S {
		goto r
	}
	a8 = m.G26
	*(*int32)(unsafe.Add(a, uint32(a8))) = S + 1
r:
	T = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	l = T
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if U != 0 {
		n = U
		goto s
	}
	a9 = m.G14
	V = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < V {
		goto t
	}
	ba = m.G14
	*(*int32)(unsafe.Add(a, uint32(ba))) = V + 1
t:
	W = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	n = W
s:
	X = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if X != 0 {
		o = X
		goto u
	}
	bb = m.G14
	Y = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Y {
		goto v
	}
	bc = m.G14
	*(*int32)(unsafe.Add(a, uint32(bc))) = Y + 1
v:
	Z = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	o = Z
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aa != 0 {
		p = aa
		goto w
	}
	bd = m.G14
	ab = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ab {
		goto x
	}
	be = m.G14
	*(*int32)(unsafe.Add(a, uint32(be))) = ab + 1
x:
	ac = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ac
	p = ac
w:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ad != 0 {
		q = ad
		goto y
	}
	bf = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ae {
		goto z
	}
	bg = m.G26
	*(*int32)(unsafe.Add(a, uint32(bg))) = ae + 1
z:
	af = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = af
	q = af
y:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ag != 0 {
		r = ag
		goto A
	}
	bh = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ah {
		goto B
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ah + 1
B:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	r = ai
A:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aj != 0 {
		s = aj
		goto C
	}
	bj = m.G14
	ak = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ak {
		goto D
	}
	bk = m.G14
	*(*int32)(unsafe.Add(a, uint32(bk))) = ak + 1
D:
	al = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	s = al
C:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t != 0 {
		goto E
	}
	am = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am + 65171
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, am+96156, b+48)
	a = m.M
	D = 0
h:
	E = D
F:
	v = *(*int32)(unsafe.Add(a, uint32(b+112+E)))
	if v == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
c:
	aq = E + 4
	if aq != 44 {
		E = aq
		goto F
	}
	ar = m.G1
	Fn6255(m, ar+65155, 358, ar+2714)
	a = m.M
	aX = 0
G:
	m.G0 = b + 160
	return aX
E:
	as = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[151])))
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[152])))
	if at < 1 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bx != 68 {
		goto i
	}
	au = m.G1
	av = at + -1
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[152]))) = av
	x = *(*int32)(unsafe.Add(a, uint32(au+957284+av<<2)+uint32(_consts[153])))
	base.MemoryFill(m, x, int32(0), int32(68))
	by = m.Env.PyObject_Init(m, x, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, x)
	a = m.M
	c = x
H:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aA + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aB + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aC + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aE + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aG + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aH + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aI + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aK + 1
S:
	bA = m.G2
	y = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[154])))
	bC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[155])))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[156])))
	bD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[157])))
	z = Fn6695(m, bB, bA+3517, bC, c, aL, aL, bD)
	a = m.M
	if z == 0 {
		e = c
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		f = z
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN == 0 {
		aS = z
		aT = c
		goto j
	}
	f = z
a:
	F = 0
T:
	A = *(*int32)(unsafe.Add(a, uint32(b+112+F)))
	if A == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	aW = F + 4
	if aW != 44 {
		F = aW
		goto T
	}
	aX = f
	goto G
g:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 65171
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 29040
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+106044, b+16)
	a = m.M
	D = an
	goto h
b:
	D = 0
	goto h
f:
	if l2 != 0 {
		goto g
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 65171
	bq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, C+96156, b)
	a = m.M
	goto b
j:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	f = aS
	goto a
d:
	aO = m.G1
	Fn6255(m, aO+65155, 358, aO+2714)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		f = 0
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	aR = 0
	if aQ != 0 {
		f = aR
		goto a
	}
	aS = aR
	aT = e
	goto j
i:
	bz = *(*int32)(unsafe.Add(a, uint32(w)+152))
	aw = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if aw != 0 {
		c = aw
		goto H
	}
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		e = ax
		goto d
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	e = az
	goto d
}
func Fn6797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, S, aN, t, T, D, U, E, V, F, aO, aP, G, W, H int32
	var X, u, aQ, aR, aS, I, aT, aU, Y, J, K, Z, aV, aa, ab, L int32
	var j, k, aW, aX, aY, aZ, ac, f, ad, g, ae, a0, N, a1, n, af int32
	var ag, a2, a3, a4, ah, i, o, a5, a6, c, ai, aj, ak, al, am, an int32
	var p, ao, ap, v, q, aq, ar, a7, a8, a9, ba, as, at, bb, bc, bd int32
	var be, bf, bg, bh, au, av, bi, aw, l, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, O, ax, ay, d, e, az, P, w, bx int32
	var aA, aB, x, Q, R, aC, h, y, aD, aE, z, aF, aG, r, A, by int32
	var bz, bA, B, aH, aI, C, aJ, aK, aL, s int32
	var bB int64
	_, _, _ = aS, bw, bA
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	bB = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	if l3 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto j
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 17657
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 29040
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, u+106044, b+16)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	aL = m.G1
	Fn6255(m, aL+17641, 983, aL+2714)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 17657
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 29040
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, A+106044, b+48)
	a = m.M
	goto c
y:
	r = j + 2
	goto b
z:
	r = j + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
A:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ae = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[160])))
	N = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[161])))
	a1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a0, N, a1)
	a = m.M
	if n == 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		i = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	i = n
l:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		p = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	c = m.Env.PyObject_VectorcallMethod(m, a6, b+80, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if c != 0 {
		goto C
	}
	d = 0
	e = 986
a:
	az = m.G1
	Fn6255(m, az+17641, e, az+2714)
	a = m.M
	P = 0
	w = d
D:
	if w == 0 {
		h = P
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	x = P
	Q = w
	R = bx
E:
	if 1073741823 < R {
		h = x
		goto g
	}
	aC = R + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC
	if aC != 0 {
		h = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	h = x
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		s = h
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		s = h
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = h
	goto e
q:
	Y = (2 - l2) & 3
	if Y == 0 {
		L = l2
		goto F
	}
	J = l2
	K = b + 72 + l2<<2
	Z = Y
G:
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if aV == 0 {
		r = J
		goto b
	}
	aa = J + 1
	ab = Z + -1
	if ab != 0 {
		J = aa
		K = K + 4
		Z = ab
		goto G
	}
	L = aa
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = L
	k = b + 72 + L<<2
H:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if aW == 0 {
		r = j
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aX != 0 {
		goto I
	}
	r = j + 1
	goto b
v:
	I = 0
	aT = m.G1
	aU = Fn6687(m, l3, T, b+80, I, b+72, l2, t, aT+17657, I)
	a = m.M
	if aU < I {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
k:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = 0
	aO = m.G1
	aP = Fn6687(m, l3, T, b+80, F, b+72, l2, t, aO+17657, F)
	a = m.M
	if aP < F {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto k
I:
	aY = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aY == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if aZ == 0 {
		goto z
	}
	ac = j + 4
	if ac != 2 {
		j = ac
		k = k + 16
		goto H
	}
	goto f
N:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA <= 1073741823 {
		goto O
	}
	h = c
	goto g
C:
	a7 = m.G26
	if g == a7 {
		goto r
	}
	a8 = m.G14
	if g == a8 {
		goto r
	}
	a9 = m.G5
	if g != a9 {
		goto P
	}
r:
	ba = m.G26
	at = base.B2i32(g == ba)
Q:
	if at == 0 {
		goto N
	}
	bb = m.G5
	if c != bb {
		goto R
	}
	bc = m.G1
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+66863)
	a = m.M
	bf = m.G5
	d = bf
	e = 987
	goto a
m:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	v = 986
	q = 0
	if p == q {
		d = q
		e = v
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		d = q
		e = v
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		d = q
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = q
	e = v
	goto a
B:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto S
	}
	a2 = m.G20
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, ag, a3)
	a = m.M
	if a4 == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ah = Fn6258(m, N)
	a = m.M
	if ah != 0 {
		i = ah
		goto l
	}
T:
	p = 0
	goto m
P:
	as = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= as {
		at = as
		goto Q
	}
	d = c
	e = 987
	goto a
R:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = m.G9
	if bg != bh {
		goto U
	}
	au = m.Env.PyDict_Copy(m, c)
	a = m.M
	if au != 0 {
		l = au
		goto t
	}
	d = c
	e = 987
	goto a
t:
	bj = m.G5
	if g != bj {
		goto V
	}
	bk = m.G1
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+66863)
	a = m.M
u:
	O = 987
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		d = c
		e = O
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		d = c
		e = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = c
	e = O
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	bi = m.G9
	aw = Fn6235(m, bi, b+84, -2147483647, av)
	a = m.M
	if aw != 0 {
		l = aw
		goto t
	}
	d = c
	e = 987
	goto a
V:
	bn = m.Env.PyDict_Update(m, l, g)
	a = m.M
	if -1 < bn {
		P = l
		w = c
		goto D
	}
	bo = m.G4
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_ExceptionMatches(m, bp)
	a = m.M
	if bq == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	bt = m.G1
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, bt+58502, b)
	a = m.M
	goto u
O:
	aB = aA + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	x = c
	Q = c
	R = aB
	goto E
}
func Fn7787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aK, b, aL, F, G, T, aM, aN, k, u, aO, aP, aQ, v, U int32
	var w, H, V, aR, c, aS, W, aT, X, aU, x, aV, aW, aX, Y, Z int32
	var aY, f, aa, I, aZ, l, a0, a1, J, a2, a3, a4, i, a5, a6, a7 int32
	var a8, a9, K, ab, ac, ad, ae, ba, n, af, ag, bb, y, bc, ah, bd int32
	var be, d, o, L, bf, ai, aj, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, z, ak, br, A, N, al, g, bs, am, bt, an, bu, bv, e int32
	var O, bw, ao, ap, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, B int32
	var bI, C, P, aq, h, bJ, bK, ar, bL, bM, as, at, au, av, aw, D int32
	var ax, ay, az, aA, bN, aB, bO, bP, Q, R, aC, aD, p, q, r, s int32
	var aE, j, aF, aG, E, aH, aI, aJ, t int32
	var bQ int64
	_, _ = aQ, aX
	S = 0
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	aL = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	if l3 == S {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 66306
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 106664
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, x+106044, b)
	a = m.M
a:
	aJ = m.G1
	Fn7703(m, aJ+66283, 184, aJ+2629)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
m:
	aa = 188
	I = 0
	if f == I {
		R = aa
		goto g
	}
	aZ = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[165])))
	a0 = m.G5
	if l != a0 {
		goto z
	}
	a1 = m.G5
	if f != a1 {
		goto d
	}
	n = 0
e:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if n == 0 {
		goto A
	}
	bc = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[164])))
	if y == 0 {
		goto B
	}
	bd = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	d = bd
C:
	o = 187
	if d == 0 {
		R = o
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G33
	if L != bf {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai <= 1073741823 {
		goto E
	}
	g = d
h:
	bs = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[166])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if an == 0 {
		goto F
	}
	bu = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	e = bu
G:
	if e == 0 {
		aC = g
		aD = o
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = m.G33
	if O != bw {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if ao <= 1073741823 {
		goto I
	}
	h = e
i:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+16))
	at = 25
	au = 31
	av = 2
	aw = 7
	D = Fn7788(m, b+64, bL+bM+1, as<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(as)>>(uint(av)%32))&aw|(ar<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(ar)>>(uint(av)%32))&aw))
	a = m.M
	if D == 0 {
		p = g
		q = h
		r = o
		s = I
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		j = D
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		j = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = D
f:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		t = j
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		t = j
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aI
	if aI != 0 {
		t = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = j
	goto c
J:
	aY = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	f = aY
	goto m
K:
	if k == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	H = *(*int32)(unsafe.Add(a, uint32(w)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		c = H
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
	aR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = aR
L:
	aS = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[164])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if X == 0 {
		goto J
	}
	aU = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	f = aU
	goto m
k:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	w = v
	goto j
l:
	aM = m.G1
	aN = Fn7780(m, l3, l1+l2<<2, b+64, b+60, l2, F, aM+66306)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN < 0 {
		goto K
	}
	if l2 != 0 {
		w = k
		goto j
	}
	if k != 0 {
		w = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 66306
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 106664
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+106044, b+32)
	a = m.M
	goto a
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto l
b:
	Fn7687(m, s)
	a = m.M
	Fn7687(m, p)
	a = m.M
	Fn7687(m, q)
	a = m.M
	aE = m.G1
	Fn7703(m, aE+66283, r, aE+2629)
	a = m.M
	j = 0
	goto f
o:
	p = aC
	q = 0
	r = aD
	s = I
	goto b
g:
	aC = 0
	aD = R
	goto o
O:
	ba = m.Env.PyUnicode_Equal(m, f, l)
	a = m.M
	n = base.B2i32(ba == 0)
	goto e
d:
	i = m.Env.PyObject_RichCompare(m, f, l, int32(3))
	a = m.M
	if i != 0 {
		goto P
	}
	ae = 0
Q:
	p = ae
	q = 0
	r = aa
	s = f
	goto b
z:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = m.G25
	if J == a2 {
		goto d
	}
	a3 = m.G27
	if J != a3 {
		goto R
	}
	if f != l {
		goto d
	}
	n = 0
	goto e
R:
	a4 = m.G33
	if J != a4 {
		goto d
	}
	if f != l {
		goto O
	}
	n = 0
	goto e
P:
	a5 = m.G26
	if i == a5 {
		goto r
	}
	a6 = m.G14
	if i == a6 {
		goto r
	}
	a7 = m.G5
	if i != a7 {
		goto S
	}
r:
	a8 = m.G26
	K = base.B2i32(i == a8)
T:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	ad = 0
	if ad <= K {
		n = K
		goto e
	}
	ae = ad
	goto Q
S:
	a9 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	K = a9
	goto T
A:
	bN = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[166])))
	if y == 0 {
		goto U
	}
	bO = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, aB)
	a = m.M
	Q = bO
V:
	if Q != 0 {
		j = Q
		goto f
	}
	R = 189
	goto g
B:
	be = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	d = be
	goto C
t:
	if 1073741823 < N {
		g = A
		goto h
	}
	al = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		g = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = A
	goto h
D:
	bg = m.G27
	if L != bg {
		goto W
	}
	bh = m.G27
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+44))
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = bj
u:
	if z != 0 {
		goto X
	}
	ak = 0
	p = ak
	q = ak
	r = o
	s = d
	goto b
E:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	A = d
	N = aj
	goto t
W:
	bk = m.G25
	if L == bk {
		bl = m.G25
		bm = *(*int32)(unsafe.Add(a, uint32(bl)+44))
		bn = m.T0[bm].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		z = bn
		goto u
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[168])))
	bq = m.Env.PyObject_Format(m, d, bp)
	a = m.M
	z = bq
	goto u
X:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	A = z
	N = br
	goto t
F:
	bv = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	e = bv
	goto G
v:
	if 1073741823 < P {
		h = C
		goto i
	}
	aq = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		h = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = C
	goto i
H:
	bx = m.G27
	if O != bx {
		goto Y
	}
	by = m.G27
	bz = *(*int32)(unsafe.Add(a, uint32(by)+44))
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = bA
w:
	if B != 0 {
		goto Z
	}
	p = g
	q = 0
	r = o
	s = e
	goto b
I:
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	C = e
	P = ap
	goto v
Y:
	bB = m.G25
	if O == bB {
		bC = m.G25
		bD = *(*int32)(unsafe.Add(a, uint32(bC)+44))
		bE = m.T0[bD].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		B = bE
		goto w
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[168])))
	bH = m.Env.PyObject_Format(m, e, bG)
	a = m.M
	B = bH
	goto w
Z:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	C = B
	P = bI
	goto v
U:
	bP = m.Env.PyObject_GetAttr(m, c, aB)
	a = m.M
	Q = bP
	goto V
}
func Fn7997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, h, aN, G, H, L, aO, aP, N, aQ, O, aR, P, i, aS int32
	var j, k, l, n, Q, o, I, R, aT, S, T, p, aU, J, aV, aW int32
	var aX, aY, q, aZ, a0, a1, r, a2, a3, a4, a5, U, V, W, X, c int32
	var Y, Z, aa, ab, ac, ad, a6, e, a7, a8, a9, ba, bb, s, ae, af int32
	var f, ag, ah, ai, aj, ak, al, d, t, am, an, u, ao, ap, v, aq int32
	var ar, w, as, at, x, au, av, y, aw, ax, z, ay, bc, bd, be, bf int32
	var bg, A, az, aA, B, aB, aC, C, aD, aE, D, aF, aG, E, aH, aI int32
	var F, aJ, aK, aL, g int32
	var K, bh, bi, bj int64
	_, _, _, _, _ = aU, aY, a1, a4, bg
	aM = m.G0
	b = aM - 160
	m.G0 = b
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	h = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	bh = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	if l3 == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 94152
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 106664
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, q+106044, b+16)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if B == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if C == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if D == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if E == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if F == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	aL = m.G1
	Fn7830(m, aL+93153, 241, aL+2662)
	a = m.M
	g = 0
d:
	m.G0 = b + 160
	return g
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if A == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
e:
	ay = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay + 94152
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, ay+96156, b+80)
	a = m.M
	goto a
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if w == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if x == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if y == 0 {
		g = d
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		g = d
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		g = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = d
	goto d
s:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = ak
	goto b
p:
	ag = m.G1
	Fn7830(m, ag+93153, 241, ag+2662)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		d = 0
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	aj = 0
	if ai != 0 {
		d = aj
		goto b
	}
	ak = aj
	al = f
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = I
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = k
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
C:
	a6 = m.G2
	e = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	s = Fn7975(m, a7, a6+4487, a8, c, a9, ba, bb)
	a = m.M
	if s == 0 {
		f = c
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = s
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ak = s
		al = c
		goto s
	}
	d = s
	goto b
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		f = V
		goto p
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	f = X
	goto p
D:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 94152
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 106664
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, r+106044, b+48)
	a = m.M
	goto a
q:
	if l2 != 1 {
		goto w
	}
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 94152
	aV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, J+96156, b)
	a = m.M
	goto a
r:
	aO = m.G1
	aP = Fn7962(m, l3, l1+l2<<2, b+96, b+128, l2, G, aO+94152)
	a = m.M
	if aP < 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if N != 0 {
		i = N
		goto E
	}
	aQ = m.G14
	O = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < O {
		goto F
	}
	aR = m.G14
	*(*int32)(unsafe.Add(a, uint32(aR))) = O + 1
F:
	P = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	i = P
E:
	if l2 != 0 {
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aS == 0 {
		goto D
	}
G:
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if j != 0 {
		goto H
	}
	z = b + 96 | 4
	goto e
v:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	goto r
H:
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if k == 0 {
		z = b + 96 | 8
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if l == 0 {
		z = b + 96 | 12
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if n == 0 {
		z = b + 112
		goto e
	}
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[179])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[180])))
	if R < 1 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aT != 196 {
		goto u
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[180]))) = T
	p = *(*int32)(unsafe.Add(a, uint32(S+972564+T<<2)+1912))
	base.MemoryFill(m, p, int32(0), int32(196))
	aU = m.Env.PyObject_Init(m, p, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
	goto t
}
func Fn8667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, p, D, h, E, F, G, q, H, I, J, K, e, i, L int32
	var r, j, s, t, u, v, f, w, k, l, n, N, O, o, x, P int32
	var Q, R, g, y, z, S, T, c, A, b, U int32
	var d float64
	B = m.G5
	if l1 == B {
		goto f
	}
	C = m.G14
	if l0 == l1 {
		b = C
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = m.G25
	if p != D {
		goto h
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = m.G26
	if base.F64_lt(d, base.F64_convert_i32_s(E*(1-h&3))) != 0 {
		b = F
		goto a
	}
c:
	U = m.G14
	return U
a:
	return b
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	return c
b:
	T = m.G14
	c = T
	goto d
g:
	S = m.G26
	if z < 0 {
		c = S
		goto d
	}
	goto b
e:
	if g == 0 {
		goto b
	}
	if e&2 != 0 {
		goto j
	}
	y = g
k:
	z = y
	goto g
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = Q - R
	goto e
f:
	P = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	b = P
	goto a
h:
	K = m.G27
	if p != K {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != i {
		goto m
	}
	f = int32(uint32(e) >> 3)
n:
	if f == 0 {
		goto b
	}
	if f == 1 {
		goto l
	}
	w = f<<2 + 8
	k = l0 + w
	l = l1 + w
	n = f
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	o = N - O
	if uint32(n) < 2 {
		g = o
		goto e
	}
	x = -4
	if o == 0 {
		k = k + x
		l = l + x
		n = n + -1
		goto o
	}
	g = o
	goto e
i:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto p
	}
	G = m.G26
	if base.F64_lt(d, float64(0)) == 0 {
		goto c
	}
	b = G
	goto a
p:
	q = h & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto q
	}
	if 1 < uint32(q) {
		goto c
	}
	H = m.G26
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = H
		goto a
	}
r:
	J = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	return J
q:
	I = m.G26
	if q == 0 {
		b = I
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto r
m:
	L = m.G26
	r = 3
	j = e & r
	s = i & r
	if uint32(s) < uint32(j) {
		c = L
		goto d
	}
	if uint32(j) < uint32(s) {
		goto b
	}
	t = 3
	u = int32(uint32(e) >> (uint(t) % 32))
	v = (u - int32(uint32(i)>>(uint(t)%32))) * (1 - j)
	if v != 0 {
		z = v
		goto g
	}
	f = u
	goto n
j:
	y = 0 - g
	goto k
}
func Fn9031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, K, aP, p, L, x, N, y, O, z, aQ, aR, A, P, B int32
	var Q, q, aS, aT, aU, C, aV, aW, R, D, E, S, aX, T, U, F int32
	var g, h, aY, aZ, a0, a1, V, W, r, X, a2, a3, a4, G, Y, a5 int32
	var c, H, a6, Z, a7, aa, a8, a9, e, ba, ab, bb, ac, bc, bd, i int32
	var be, bf, I, J, ad, ae, af, ag, j, ah, l, ai, d, aj, ak, al int32
	var am, an, ao, ap, aq, bg, ar, bh, as, bi, bj, bk, bl, at, bm, bn int32
	var bo, au, av, k, aw, ax, ay, az, aA, aB, aC, aD, aE, f, s, aF int32
	var aG, t, aH, aI, n, u, bp, bq, br, v, aJ, aK, w, aL, aM, aN int32
	var o int32
	var bs int64
	var bt float64
	_, _, _ = aU, a4, br
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	bs = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	if l3 == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto m
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto n
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 91308
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 29040
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+106044, b+16)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aN = m.G1
	Fn8824(m, aN+91285, 216, aN+1770)
	a = m.M
	o = 0
e:
	m.G0 = b + 96
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 91308
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 29040
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, u+106044, b+48)
	a = m.M
	goto c
x:
	n = g + 2
	goto b
y:
	n = g + 3
	goto b
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	r = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if r != 0 {
		goto z
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 45992
	a2 = m.G17
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, X+67147, b)
	a = m.M
a:
	aE = m.G1
	Fn8824(m, aE+91285, 217, aE+1770)
	a = m.M
	f = 0
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = f
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		o = f
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		o = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = f
	goto e
o:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto A
	}
	D = l2
	E = b + 72 + l2<<2
	S = R
B:
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if aX == 0 {
		n = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto B
	}
	F = T
A:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = F
	h = b + 72 + F<<2
C:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if aY == 0 {
		n = g
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aZ != 0 {
		goto D
	}
	n = g + 1
	goto b
u:
	C = 0
	aV = m.G1
	aW = Fn8985(m, l3, L, b+80, C, b+72, l2, p, aV+91308, C)
	a = m.M
	if aW < C {
		goto c
	}
	goto o
m:
	if l2 != 2 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aQ = m.G1
	aR = Fn8985(m, l3, L, b+80, z, b+72, l2, p, aQ+91308, z)
	a = m.M
	if aR < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto n
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a0 == 0 {
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a1 == 0 {
		goto y
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto C
	}
	goto f
z:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		c = r
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	c = a5
I:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a6 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[183])))
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if aa == 0 {
		goto J
	}
	a8 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, G, Z)
	a = m.M
	e = a8
K:
	if e == 0 {
		goto p
	}
	ba = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[183])))
	bb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ac == 0 {
		goto L
	}
	bc = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, H, ab)
	a = m.M
	i = bc
M:
	if i == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G32
	if be == bf {
		goto N
	}
	j = 0
	ah = b + 84
	l = c
	ai = -2147483646
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	d = Fn8812(m, l, ah, ai)
	a = m.M
	if j == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if d == 0 {
		goto a
	}
	bg = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[184])))
	bh = m.G26
	if d == ar {
		k = bh
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G27
	if as != bi {
		goto P
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	bk = m.G14
	bl = m.G26
	if bj&1 != 0 {
		goto Q
	}
	at = bk
R:
	k = at
k:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		f = k
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		f = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = k
	goto h
J:
	a9 = m.Env.PyObject_GetAttr(m, G, Z)
	a = m.M
	e = a9
	goto K
p:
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
	if e == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
L:
	bd = m.Env.PyObject_GetAttr(m, H, ab)
	a = m.M
	i = bd
	goto M
N:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
S:
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
T:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = J
	ah = b + 80
	l = I
	ai = 3
	goto O
U:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
P:
	bm = m.G25
	if as != bm {
		goto V
	}
	bt = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bn = m.G14
	bo = m.G26
	if base.F64_eq(bt, float64(0)) != 0 {
		goto W
	}
	au = bn
X:
	k = au
	goto k
Q:
	at = bl
	goto R
V:
	av = m.Env.PyObject_RichCompare(m, d, ar, int32(2))
	a = m.M
	if av == 0 {
		goto U
	}
	k = av
	goto k
W:
	au = bo
	goto X
}
func Fn9388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, N, aQ, D, E, O, F, P, aR, aS, aT, aU, Q, aV, aW int32
	var aX, q, aY, aZ, a0, r, R, S, G, T, U, H, V, a1, W, a2 int32
	var a3, s, c, X, e, Y, a4, a5, a6, j, a7, Z, aa, ab, a8, a9 int32
	var ba, t, ac, ad, ae, af, ag, ah, bb, bc, bd, be, bf, f, ai, aj int32
	var ak, al, u, am, bg, bh, bi, an, bj, d, bk, bl, v, k, ao, ap int32
	var aq, ar, bm, bn, as, bo, I, bp, at, au, l, g, n, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, J, K, w, L, aE, aF, x, y, z, aG int32
	var aH, h, i, aI, o, A, aJ, aK, B, aL, aM, C, aN, aO, p int32
	var bq int64
	_, _, _, _, _, _ = a0, a6, a7, ba, bd, bi
	aP = m.G0
	b = aP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	N = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	bq = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	if l3 == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 53547
	a7 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	Z = j + 7696
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if l2 < 1 {
		goto z
	}
	aa = 2
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	if l2 < 1 {
		goto B
	}
	ab = j + 29040
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, j+106044, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ae = m.G1
	Fn9168(m, ae+53512, 428, ae+3054)
	a = m.M
	p = 0
c:
	m.G0 = b + 128
	return p
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		p = o
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		p = o
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = o
	goto c
a:
	aI = m.G1
	Fn9168(m, aI+53512, h, aI+3054)
	a = m.M
	o = 0
	A = i
	goto l
D:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ag != 0 {
		goto F
	}
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah + 8974
	bb = m.G17
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, ah+67147, b+48)
	a = m.M
	J = 0
	K = 429
	w = e
	L = c
G:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if J == 0 {
		h = K
		i = L
		goto a
	}
	x = J
	y = K
	z = L
H:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		h = y
		i = z
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		h = y
		i = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = y
	i = z
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
I:
	e = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if e != 0 {
		goto D
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 58888
	a4 = m.G17
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, Y+67147, b+32)
	a = m.M
	h = 429
	i = c
	goto a
i:
	switch l2 + -1 {
	case 0:
		U = 1
		goto o
	case 1:
		goto J
	default:
		goto w
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
j:
	aR = m.G1
	aS = Fn9319(m, l3, l1+l2<<2, b+112, b+104, l2, D, aR+53547)
	a = m.M
	if aS < 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT != 0 {
		goto K
	}
	aU = m.G14
	Q = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Q {
		goto L
	}
	aV = m.G14
	*(*int32)(unsafe.Add(a, uint32(aV))) = Q + 1
L:
	aW = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
K:
	if l2 != 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q + 53547
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q + 106664
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, q+106044, b+80)
	a = m.M
	goto e
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto j
v:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto k
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	if U == 0 {
		goto d
	}
	a1 = m.G14
	W = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < W {
		goto P
	}
	a2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a2))) = W + 1
P:
	a3 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto d
J:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	U = 0
	goto o
x:
	Z = j + 8377
	goto y
z:
	aa = 1
	goto A
B:
	ab = j + 106664
	goto C
p:
	h = 430
	i = f
	goto a
R:
	x = d
	y = 430
	z = f
	goto H
F:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	f = m.Env.PyObject_VectorcallMethod(m, bf, b+112, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if f == 0 {
		h = 429
		i = c
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	u = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if u == 0 {
		am = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = am + 7252
		bg = m.G17
		bh = *(*int32)(unsafe.Add(a, uint32(bg)))
		bi = m.Env.PyErr_Format(m, bh, am+67147, b+64)
		a = m.M
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		d = u
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
	bj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d = bj
S:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G32
	if bk != bl {
		goto T
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ao + 1
U:
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ap + 1
V:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bm = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	bn = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[188])))
	if as == 0 {
		goto W
	}
	au = b + 112
	l = k
	g = as
	n = v
	av = 2
X:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
Y:
	ax = m.Env.PyObject_Vectorcall(m, n, au, av, g)
	a = m.M
	if l == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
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
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if ax == 0 {
		goto p
	}
	o = ax
	A = f
	goto l
W:
	J = v
	K = 430
	w = k
	L = f
	goto G
T:
	bo = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	bp = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[188])))
	if at == I {
		goto R
	}
	au = b + 116
	l = I
	g = at
	n = d
	av = -2147483647
	goto X
}
func Fn9940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, w, aN, x, y, N, z, O, A, P, B, Q, aO, aP, R int32
	var aQ, i, S, f, aR, C, aS, D, aT, j, T, E, F, U, G, V int32
	var H, W, aU, k, X, g, aV, Y, Z, aW, aX, aY, e, aZ, aa, I int32
	var a0, ab, a1, a2, a3, ac, c, ad, a4, ae, a5, a6, af, a7, ag, a8 int32
	var a9, ah, ai, ba, aj, bb, ak, bc, bd, al, be, am, bf, an, bg, bh int32
	var ao, ap, aq, ar, J, as, bi, l, K, at, d, n, au, av, o, aw int32
	var ax, p, ay, az, q, aA, aB, L, r, bj, bk, bl, s, aC, aD, t int32
	var aE, aF, u, aG, aH, v, aI, aJ, aK, h int32
	var aL, bm, bn int64
	_, _, _ = aV, aY, bl
	aM = m.G0
	b = aM - 112
	m.G0 = b
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	w = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	bm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	if l3 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 81225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29040
	aV = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto w
	}
	Y = g + 7696
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 3 {
		goto y
	}
	Z = 4
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, g+106044, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aK = m.G1
	Fn9901(m, aK+80958, 26, aK+3230)
	a = m.M
	h = 0
c:
	m.G0 = b + 112
	return h
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 81225
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29040
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, r+106044, b+32)
	a = m.M
	goto e
a:
	aZ = m.G27
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ab = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ab {
		goto A
	}
	a1 = m.G27
	*(*int32)(unsafe.Add(a, uint32(a1))) = ab + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[193])))
	ac = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	c = m.Env.PyObject_VectorcallMethod(m, a3, b+64, int32(-2147483645), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		goto r
	}
	a4 = m.G27
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ae
	if ae != 0 {
		goto r
	}
	a5 = m.G27
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
r:
	if c == 0 {
		goto B
	}
	a6 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[194])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if ag == 0 {
		goto C
	}
	a8 = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, af, I)
	a = m.M
	ah = a8
D:
	ai = 0
	if ai <= ah {
		goto E
	}
	J = 28
s:
	as = m.G1
	Fn9901(m, as+80958, J, as+3230)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	l = ai
	K = bi
F:
	if 1073741823 < K {
		d = l
		goto d
	}
	at = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		d = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = l
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		h = d
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		h = d
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = d
	goto c
m:
	switch l2 + -3 {
	case 0:
		E = 0
		goto t
	case 1:
		goto G
	default:
		goto v
	}
n:
	aO = m.G1
	aP = Fn9941(m, l3, l1+l2<<2, b+64, b+96, l2, x, aO+81225)
	a = m.M
	if aP < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R != 0 {
		f = R
		goto H
	}
	aQ = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[192])))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	f = i
H:
	if 2 < uint32(l2) {
		e = f
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aR != 0 {
		goto J
	}
	L = l2
	goto i
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto n
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto o
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto p
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto q
J:
	C = l2 + 1
	if C == 3 {
		e = f
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aS == 0 {
		L = C
		goto i
	}
	D = l2 + 2
	if D == 3 {
		e = f
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+D<<2)))
	if aT == 0 {
		L = D
		goto i
	}
	e = f
	goto a
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if E != 0 {
		e = E
		goto a
	}
	aU = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[192])))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	e = k
	goto a
G:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	E = j
	goto t
w:
	Y = g + 8377
	goto x
y:
	Z = 3
	goto z
T:
	ar = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	l = c
	K = ar
	goto F
B:
	aq = m.G1
	Fn9901(m, aq+80958, 27, aq+3230)
	a = m.M
	d = 0
	goto d
C:
	a9 = m.Env.PyObject_SetAttr(m, c, af, I)
	a = m.M
	ah = a9
	goto D
E:
	ba = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[195])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if ak == 0 {
		goto U
	}
	bc = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, aa)
	a = m.M
	al = bc
V:
	if 0 <= al {
		goto W
	}
	J = 29
	goto s
U:
	bd = m.Env.PyObject_SetAttr(m, c, aj, aa)
	a = m.M
	al = bd
	goto V
W:
	be = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[196])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if an == 0 {
		goto X
	}
	bg = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, e)
	a = m.M
	ao = bg
Y:
	if 0 <= ao {
		goto Z
	}
	J = 30
	goto s
X:
	bh = m.Env.PyObject_SetAttr(m, c, am, e)
	a = m.M
	ao = bh
	goto Y
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap <= 1073741823 {
		goto T
	}
	d = c
	goto d
}
func Fn10221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, c, d, aM, aN, D, aO, aP, aQ, aR, E, v, aS, F, aT, aU int32
	var g, aV, aW, G, H, I, J, K, aX, aY, q, L, N, j, O, aZ int32
	var a0, a1, h, P, Q, a2, a3, a4, a5, R, S, a6, T, w, a7, U int32
	var a8, a9, i, ba, bb, V, W, X, Y, Z, bc, bd, r, aa, ab, f int32
	var ac, be, ad, x, bf, ae, bg, bh, k, bi, bj, e, af, ag, ah, ai int32
	var aj, s, ak, al, bk, bl, bm, bn, am, y, an, ao, ap, aq, ar, n int32
	var bo, bp, bq, br, as, at, au, av, aw, l, ax, ay, bs, bt, az, aA int32
	var aB, z, aC, aD, A, aE, bu, aF, t, aG, aH, o, p, aI, aJ, b int32
	var B, bv, aK, u, C int32
	aL = m.G0
	c = aL - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aM {
	case 0:
		goto v
	case 1:
		goto w
	default:
		C = 0
	}
i:
	m.G0 = c + 16
	return C
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10009(m, l0)
	a = m.M
	C = u
	goto i
a:
	B = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bv == B {
		u = B
		goto c
	}
	aK = m.G1
	Fn10205(m)
	a = m.M
	Fn9992(m, aK+71213, b, aK+1036)
	a = m.M
	u = B
	goto c
f:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		b = p
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	b = p
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ac + 1
x:
	be = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[200])))
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ae == 0 {
		goto y
	}
	bg = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, x, ad)
	a = m.M
	k = bg
z:
	if k == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	e = m.Env.PyObject_VectorcallMethod(m, bj, c+8, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if e != 0 {
		goto B
	}
	b = 1139
	goto a
l:
	if S == 0 {
		goto b
	}
	a6 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[197])))
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if U == 0 {
		goto C
	}
	a8 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, w, T)
	a = m.M
	i = a8
D:
	if i != 0 {
		goto E
	}
	b = 1137
	goto a
w:
	if l2 != 0 {
		goto b
	}
	b = 1142
	goto a
v:
	aN = m.G5
	if l2 == aN {
		goto F
	}
	D = 1133
	if l2 == 0 {
		b = D
		goto a
	}
	aO = m.G1
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+38697)
	a = m.M
	b = D
	goto a
F:
	aR = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[197])))
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if F == 0 {
		goto G
	}
	aT = m.T0[F].(func(*base.Module, int32, int32) int32)(m, v, E)
	a = m.M
	g = aT
H:
	if g != 0 {
		goto I
	}
	b = 1134
	goto a
G:
	aU = m.Env.PyObject_GetAttr(m, v, E)
	a = m.M
	g = aU
	goto H
I:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[198])))
	G = Fn10122(m, g, aW)
	a = m.M
	if !(0 <= G) {
		o = g
		p = 1134
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto m
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if G == 0 {
		goto d
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	K = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[203])))
	q = Fn9976(m, aY, c+12, -2147483647, J)
	a = m.M
	if q != 0 {
		goto J
	}
	b = 1135
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	h = m.Env.PyObject_VectorcallMethod(m, a1, c+8, int32(-2147483646), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if h != 0 {
		goto L
	}
	b = 1136
	goto a
J:
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	a2 = m.G26
	if h == a2 {
		goto o
	}
	a3 = m.G14
	if h == a3 {
		goto o
	}
	a4 = m.G5
	if h != a4 {
		goto M
	}
o:
	a5 = m.G26
	S = base.B2i32(h == a5)
	goto l
M:
	R = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= R {
		S = R
		goto l
	}
	b = 1137
	goto a
C:
	a9 = m.Env.PyObject_GetAttr(m, w, T)
	a = m.M
	i = a9
	goto D
E:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[198])))
	V = Fn10122(m, i, bb)
	a = m.M
	if !(0 <= V) {
		o = i
		p = 1137
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if V == 0 {
		goto b
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	Z = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[203])))
	r = Fn9976(m, bd, c+12, -2147483647, Y)
	a = m.M
	if r == 0 {
		b = 1138
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
y:
	bh = m.Env.PyObject_GetAttr(m, x, ad)
	a = m.M
	k = bh
	goto z
q:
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
		goto N
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = m.G26
	if n == bo {
		goto s
	}
	bp = m.G14
	if n == bp {
		goto s
	}
	bq = m.G5
	if n != bq {
		goto O
	}
s:
	br = m.G26
	aw = base.B2i32(n == br)
P:
	if aw == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ax + 1
Q:
	ay = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	az = m.Env.PyObject_VectorcallMethod(m, bt, c+8, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if az != 0 {
		goto R
	}
	b = 1141
	goto a
A:
	y = 1139
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		b = y
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		b = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = y
	goto a
B:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
S:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	if s == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	bk = m.G26
	if e == bk {
		goto u
	}
	bl = m.G14
	if e == bl {
		goto u
	}
	bm = m.G5
	if e != bm {
		goto T
	}
u:
	bn = m.G26
	ap = base.B2i32(e == bn)
	goto q
T:
	am = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= am {
		ap = am
		goto q
	}
	o = e
	p = 1139
	goto f
N:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		u = at
		goto c
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	u = av
	goto c
O:
	as = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= as {
		aw = as
		goto P
	}
	b = 1140
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		aF = A
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aE + 1
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = bu
U:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	C = aF
	goto i
R:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
}
func Fn10657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, P, aR, t, Q, D, R, E, S, aS, aT, F, T, G, U int32
	var u, aU, aV, aW, aX, aY, V, H, I, W, aZ, X, Y, J, j, k int32
	var a0, a1, a2, a3, Z, a4, aa, a5, c, a6, ab, a7, a8, d, a9, ac int32
	var ba, ad, bb, bc, f, ae, af, ag, bd, K, be, q, ah, ai, bf, bg int32
	var bh, aj, e, bi, ak, bj, al, bk, bl, l, am, an, ao, ap, aq, ar int32
	var bm, bn, h, as, bo, bp, n, at, au, bq, br, bs, av, aw, v, ax int32
	var ay, az, aA, w, L, N, aB, aC, x, y, aD, aE, g, aF, O, aG int32
	var o, p, aH, aI, i, z, aJ, aK, r, A, bt, bu, bv, B, aL, aM int32
	var C, aN, aO, aP, s int32
	var bw int64
	_, _ = aW, bv
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	bw = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto j
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto k
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 18118
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29040
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+106044, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	aP = m.G1
	Fn10582(m, aP+18091, 230, aP+3015)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 18118
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29040
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, A+106044, b+32)
	a = m.M
	goto c
C:
	r = j + 2
	goto b
D:
	r = j + 3
	goto b
f:
	a4 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[209])))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ab == 0 {
		goto E
	}
	a7 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	d = a7
F:
	if d != 0 {
		goto G
	}
	g = 237
a:
	aF = m.G1
	Fn10582(m, aF+18091, g, aF+3015)
	a = m.M
	O = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG == O {
		i = O
		goto h
	}
	o = O
	p = aG
i:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		i = o
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		i = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = o
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		s = i
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		s = i
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		s = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = i
	goto e
l:
	V = (2 - l2) & 3
	if V == 0 {
		J = l2
		goto H
	}
	H = l2
	I = b + 72 + l2<<2
	W = V
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if aZ == 0 {
		r = H
		goto b
	}
	X = H + 1
	Y = W + -1
	if Y != 0 {
		H = X
		I = I + 4
		W = Y
		goto I
	}
	J = X
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = J
	k = b + 72 + J<<2
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a0 == 0 {
		r = j
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a1 != 0 {
		goto K
	}
	r = j + 1
	goto b
z:
	aX = m.G1
	aY = Fn10638(m, l3, Q, b+56, b+72, l2, t, aX+18118)
	a = m.M
	if aY < 0 {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto f
k:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	aS = m.G1
	aT = Fn10638(m, l3, Q, b+56, b+72, l2, t, aS+18118)
	a = m.M
	if aT < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto k
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a2 == 0 {
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a3 == 0 {
		goto D
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto J
	}
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	d = a8
	goto F
G:
	a9 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[210])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ad == 0 {
		goto P
	}
	bb = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	f = bb
Q:
	if f == 0 {
		v = d
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ag = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[211])))
	K = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[212])))
	be = *(*int32)(unsafe.Add(a, uint32(K)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bd, K, be)
	a = m.M
	if q == 0 {
		goto R
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		e = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ah + 1
	e = q
o:
	bi = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[209])))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if al == 0 {
		goto S
	}
	bk = m.T0[al].(func(*base.Module, int32, int32) int32)(m, e, ak)
	a = m.M
	l = bk
T:
	if l == 0 {
		v = e
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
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
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if f != l {
		goto U
	}
	bm = m.G71
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	Fn10649(m, bn)
	a = m.M
	g = 238
	goto a
P:
	bc = m.Env.PyObject_GetAttr(m, d, ac)
	a = m.M
	f = bc
	goto Q
s:
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		g = y
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		g = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	g = y
	goto a
t:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if L == 0 {
		g = N
		goto a
	}
	x = L
	y = N
	goto s
v:
	w = f
	L = 0
	N = aA
	goto t
w:
	aA = 237
	goto v
m:
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	az = 237
	if f == 0 {
		g = az
		goto a
	}
	aA = az
	goto v
R:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto V
	}
	bf = m.G20
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, ai, bg)
	a = m.M
	if bh == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aj = Fn10599(m, K)
	a = m.M
	if aj == 0 {
		goto w
	}
	e = aj
	goto o
S:
	bl = m.Env.PyObject_GetAttr(m, e, ak)
	a = m.M
	l = bl
	goto T
U:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		g = 239
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, bp, b+56, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto y
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if n == 0 {
		x = h
		y = 239
		goto s
	}
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[213])))
	bs = m.Env.PyDict_SetItem(m, h, br, n)
	a = m.M
	if !(0 <= bs) {
		w = n
		L = h
		N = 239
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		o = h
		p = c
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		o = h
		p = c
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = h
	p = c
	goto i
}
func Fn10902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, N, aW, t, O, B, P, C, Q, D, aX, aY, E, R, F int32
	var S, u, aZ, a0, a1, G, a2, a3, T, H, I, U, a4, V, W, J int32
	var k, l, a5, a6, a7, a8, X, c, Y, a9, ba, Z, bb, aa, bc, bd int32
	var d, be, f, ab, bf, bg, e, ac, ad, ae, af, ag, ah, ai, v, aj int32
	var bh, ak, al, g, bi, bj, am, an, ao, ap, aq, ar, as, at, au, av int32
	var h, aw, bk, p, bl, bm, bn, bo, bp, w, ax, ay, az, aA, q, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, i, aK, K, aL, n, o, aM, aN int32
	var j, x, aO, aP, r, y, bq, br, bs, z, aQ, aR, A, aS, aT, aU int32
	var s int32
	var bt, L int64
	_, _, _ = a1, bi, bs
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	bt = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto k
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 18898
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29040
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+106044, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aU = m.G1
	Fn10704(m, aU+18869, 116, aU+3421)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 18898
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29040
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, y+106044, b+32)
	a = m.M
	goto c
z:
	r = k + 2
	goto b
A:
	r = k + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ba = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[216])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if aa == 0 {
		goto C
	}
	bc = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	d = bc
D:
	if d == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	be = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[217])))
	if f == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
E:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[218])))
	e = m.Env.PyObject_VectorcallMethod(m, bg, b+64, int32(-2147483646), f)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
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
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if e != 0 {
		goto F
	}
	i = 120
a:
	aK = m.G1
	Fn10704(m, aK+18869, i, aK+3421)
	a = m.M
	K = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aL == K {
		j = K
		goto h
	}
	n = aL
	o = K
i:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		j = o
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		j = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = o
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = j
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		s = j
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		s = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = j
	goto e
q:
	T = (2 - l2) & 3
	if T == 0 {
		J = l2
		goto G
	}
	H = l2
	I = b + 56 + l2<<2
	U = T
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a4 == 0 {
		r = H
		goto b
	}
	V = H + 1
	W = U + -1
	if W != 0 {
		H = V
		I = I + 4
		U = W
		goto H
	}
	J = V
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = J
	l = b + 56 + J<<2
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a5 == 0 {
		r = k
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a6 != 0 {
		goto J
	}
	r = k + 1
	goto b
w:
	G = 0
	a2 = m.G1
	a3 = Fn10893(m, l3, O, b+64, G, b+56, l2, t, a2+18898, G)
	a = m.M
	if a3 < G {
		goto c
	}
	goto q
k:
	if l2 != 2 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = 0
	aX = m.G1
	aY = Fn10893(m, l3, O, b+64, D, b+56, l2, t, aX+18898, D)
	a = m.M
	if aY < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a7 == 0 {
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a8 == 0 {
		goto A
	}
	X = k + 4
	if X != 2 {
		k = X
		l = l + 16
		goto I
	}
	goto f
C:
	bd = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	d = bd
	goto D
r:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	i = aI
	goto a
j:
	aB = 119
	aC = m.G1
	Fn10704(m, aC+34123, aB, aC+3421)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		i = aB
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 119
	if aG != 0 {
		i = aH
		goto a
	}
	aI = aH
	aJ = e
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
O:
	bk = m.G2
	p = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[219])))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[220])))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[221])))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[222])))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[223])))
	w = Fn10904(m, bl, bk+6062, bm, h, bn, bo, bp)
	a = m.M
	if w == 0 {
		q = h
		goto j
	}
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
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		n = c
		o = w
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		n = c
		o = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = c
	o = w
	goto i
m:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	as = 120
	if d == 0 {
		i = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		i = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	av = 120
	if au != 0 {
		i = av
		goto a
	}
	aI = av
	aJ = d
	goto r
F:
	ai = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[224])))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[225])))
	if aj < 1 {
		goto P
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bh == 28 {
		ak = m.G1
		al = aj + -1
		*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[225]))) = al
		g = *(*int32)(unsafe.Add(a, uint32(ak+1014372+al<<2)+3400))
		*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
		L = 0
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = L
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = L
		*(*int64)(unsafe.Add(a, uint32(g))) = L
		bi = m.Env.PyObject_Init(m, g, v)
		a = m.M
		m.Env.PyObject_GC_Track(m, g)
		a = m.M
		h = g
		goto t
	}
P:
	bj = *(*int32)(unsafe.Add(a, uint32(v)+152))
	am = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if am != 0 {
		h = am
		goto t
	}
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		q = an
		goto j
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	q = ap
	goto j
}
func Fn11024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aR, b, aS, y, z, J, A, aT, aU, n, r, aV, aW, aX, s int32
	var K, i, L, N, aY, aZ, j, O, P, t, a0, a1, a2, Q, R, a3 int32
	var S, a4, T, a5, a6, d, B, U, V, W, a7, X, a8, Y, a9, ba int32
	var Z, bb, aa, ab, k, ac, ad, bc, ae, bd, af, be, bf, e, ag, ah int32
	var bg, ai, bh, aj, bi, bj, ak, bk, al, am, u, an, ao, ap, bl, bm int32
	var aq, c, ar, bn, as, bo, at, bp, bq, f, br, au, bs, av, C, bt int32
	var bu, aw, bv, bw, bx, by, ax, v, ay, az, aA, aB, bz, bA, aC, aD int32
	var aE, o, l, p, aF, aG, aH, D, E, aI, F, bB, G, H, w, aJ int32
	var aK, bC, bD, bE, g, aL, aM, aN, aO, h, x, aP, aQ, q int32
	var bF int64
	_, _ = aX, a2
	I = 0
	aR = m.G0
	b = aR - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aS = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	if l3 == I {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 59221
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 106664
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+106044, b)
	a = m.M
a:
	aN = m.G1
	Fn10704(m, aN+59193, 957, aN+3421)
	a = m.M
	q = 0
e:
	m.G0 = b + 64
	return q
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		q = h
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		q = h
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = h
	goto e
f:
	aO = m.G1
	Fn10704(m, aO+59193, 965, aO+3421)
	a = m.M
	h = 0
	goto b
z:
	a3 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[227])))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if T == 0 {
		goto A
	}
	a5 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, j, S)
	a = m.M
	d = a5
B:
	B = 0
	U = 965
	if d == B {
		o = B
		l = j
		p = U
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	a7 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[228])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a8)+64))
	if Y == 0 {
		goto C
	}
	a9 = m.G1
	ba = m.Env.Py_EnterRecursiveCall(m, a9+14034)
	a = m.M
	if ba != 0 {
		g = d
		goto d
	}
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, d, X, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Z != 0 {
		k = Z
		goto l
	}
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb != 0 {
		g = d
		goto d
	}
	aK = d
D:
	bC = m.G1
	bD = m.G24
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+52899)
	a = m.M
	g = aK
d:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto f
E:
	if n == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
g:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
F:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	j = m.Env.PyObject_VectorcallMethod(m, aZ, b+56, int32(-2147483647), N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if j != 0 {
		goto z
	}
	goto f
i:
	if l2 != 1 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	i = s
	goto g
j:
	A = 0
	aT = m.G1
	aU = Fn10893(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aT+59221, A)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU < A {
		goto E
	}
	if l2 != 0 {
		i = n
		goto g
	}
	if n != 0 {
		i = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 59221
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 106664
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, r+106044, b+32)
	a = m.M
	goto a
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
A:
	a6 = m.Env.PyObject_GetAttr(m, j, S)
	a = m.M
	d = a6
	goto B
n:
	if 1073741823 < H {
		h = w
		goto b
	}
	aJ = H + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	if aJ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	h = w
	goto b
o:
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	G = F
	H = bB
	w = 0
	goto n
h:
	aI = m.G1
	Fn10704(m, aI+59193, E, aI+3421)
	a = m.M
	F = D
	goto o
c:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto p
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aH = m.G1
	Fn10704(m, aH+59193, p, aH+3421)
	a = m.M
	if o != 0 {
		F = o
		goto o
	}
	h = 0
	goto b
l:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bc = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[227])))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if af == 0 {
		goto I
	}
	be = m.T0[af].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	e = be
J:
	if e == 0 {
		o = B
		l = k
		p = U
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bg = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[230])))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bh)+64))
	if aj == 0 {
		goto K
	}
	bi = m.G1
	bj = m.Env.Py_EnterRecursiveCall(m, bi+14034)
	a = m.M
	if bj != 0 {
		g = e
		goto d
	}
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, e, ai, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ak != 0 {
		u = ak
		goto s
	}
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		aK = e
		goto D
	}
	g = e
	goto d
C:
	aa = 0
	ab = m.Env.PyObject_Call(m, d, X, aa)
	a = m.M
	if ab == aa {
		g = d
		goto d
	}
	k = ab
	goto l
I:
	bf = m.Env.PyObject_GetAttr(m, k, ae)
	a = m.M
	e = bf
	goto J
s:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ap = 967
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[231])))
	aq = m.Env.PySequence_Contains(m, u, bm)
	a = m.M
	if 0 <= aq {
		goto L
	}
	D = u
	E = ap
	goto h
K:
	al = 0
	am = m.Env.PyObject_Call(m, e, ai, al)
	a = m.M
	if am == al {
		g = e
		goto d
	}
	u = am
	goto s
L:
	c = u
	ar = aq
M:
	if ar != 1 {
		goto N
	}
	bn = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[227])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if at == 0 {
		goto O
	}
	bp = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	f = bp
P:
	if f != 0 {
		goto Q
	}
	D = c
	E = 968
	goto h
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD <= 1073741823 {
		goto R
	}
	h = c
	goto b
S:
	D = v
	E = ap
	goto h
O:
	bq = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	f = bq
	goto P
Q:
	br = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[232])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bs)+64))
	if av == 0 {
		goto T
	}
	C = 968
	bt = m.G1
	bu = m.Env.Py_EnterRecursiveCall(m, bt+14034)
	a = m.M
	if bu != 0 {
		o = c
		l = f
		p = C
		goto c
	}
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, f, au, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aw != 0 {
		v = aw
		goto u
	}
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv != 0 {
		o = c
		l = f
		p = C
		goto c
	}
	bw = m.G1
	bx = m.G24
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	m.Env.PyErr_SetString(m, by, bw+52899)
	a = m.M
	o = c
	l = f
	p = C
	goto c
u:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[231])))
	aC = m.Env.PySequence_Contains(m, v, bA)
	a = m.M
	if 0 <= aC {
		c = v
		ar = aC
		goto M
	}
	goto S
T:
	ax = m.Env.PyObject_Call(m, f, au, int32(0))
	a = m.M
	if ax != 0 {
		v = ax
		goto u
	}
	o = c
	l = f
	p = 968
	goto c
R:
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	G = c
	H = aE
	w = c
	goto n
}
func Fn12193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aS, b, aT, w, x, J, aU, aV, i, s, aW, aX, aY, t, K int32
	var h, aZ, L, a0, N, a1, u, a2, a3, a4, O, P, a5, c, y, a6 int32
	var a7, a8, Q, z, R, S, T, U, a9, ba, bb, bc, bd, V, W, be int32
	var bf, l, A, X, B, Y, d, bg, Z, aa, bh, bi, bj, bk, bl, ab int32
	var n, ac, ad, ae, af, ag, ah, bm, C, bn, o, ai, aj, bo, bp, bq int32
	var ak, al, am, an, ao, ap, e, br, aq, bs, ar, bt, bu, g, bv, bw int32
	var p, as, at, bx, by, D, E, au, av, aw, ax, k, q, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, F, G, f, aN int32
	var j, v, aO, aP, aQ, r int32
	var bz, bA, bB, aR, H int64
	var bC float64
	_, _ = aY, a4
	I = 0
	aS = m.G0
	b = aS - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aT = m.G1
	bz = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	if l3 == I {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 77066
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 106664
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+106044, b)
	a = m.M
b:
	aQ = m.G1
	Fn11761(m, aQ+77044, 2165, aQ+1278)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
n:
	y = 2174
	if c == 0 {
		f = y
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G27
	a8 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[235])))
	if a6 != a7 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z&1 == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		d = c
		goto A
	}
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	X = c
	B = S
B:
	if 1073741823 < B {
		goto o
	}
	Y = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	d = X
A:
	bg = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[236])))
	if d != Z {
		goto C
	}
	n = 0
d:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if n == 0 {
		goto D
	}
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		j = ae
		goto g
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	j = ag
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		r = j
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		r = j
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		r = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = j
	goto c
E:
	a5 = m.Env.PyObject_GetAttr(m, h, L)
	a = m.M
	c = a5
	goto n
F:
	if i == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
h:
	aZ = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[234])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if N == 0 {
		goto E
	}
	a1 = m.T0[N].(func(*base.Module, int32, int32) int32)(m, h, L)
	a = m.M
	c = a1
	goto n
l:
	if l2 != 1 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	h = t
	goto h
m:
	aU = m.G1
	aV = Fn11947(m, l3, l1+l2<<2, b+56, b+52, l2, w, aU+77066)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aV < 0 {
		goto F
	}
	if l2 != 0 {
		h = i
		goto h
	}
	if i != 0 {
		h = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 77066
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 106664
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, s+106044, b+32)
	a = m.M
	goto b
x:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto m
a:
	aN = m.G1
	Fn11761(m, aN+77044, f, aN+1278)
	a = m.M
	j = 0
	goto g
i:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	f = G
	goto a
j:
	br = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[234])))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ar == 0 {
		goto I
	}
	bt = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	g = bt
J:
	if g == 0 {
		goto q
	}
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[237])))
	p = Fn12194(m, g, bw)
	a = m.M
	if p == 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = m.G32
	if bx == by {
		goto K
	}
	k = 0
	q = e
	ay = b + 60
	az = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aA = Fn11754(m, q, ay, az)
	a = m.M
	if k == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if aA != 0 {
		j = aA
		goto g
	}
	f = 2176
	goto a
M:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		f = y
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	ap = 2174
	if ao == 0 {
		F = d
		G = ap
		goto i
	}
	f = ap
	goto a
N:
	if 1073741823 < A {
		f = y
		goto a
	}
	al = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	am = 2174
	if al == 0 {
		F = c
		G = am
		goto i
	}
	f = am
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == 0 {
		goto N
	}
	X = l
	B = A
	goto B
O:
	bf = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	l = bf
	goto e
f:
	be = m.Env.PyNumber_Rshift(m, c, Q)
	a = m.M
	l = be
	goto e
z:
	T = z & 2
	U = int32(uint32(z) >> 3)
	if U == 1 {
		goto P
	}
	if U != 2 {
		goto Q
	}
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aR = bA<<30 | bB
	if T != 0 {
		goto R
	}
	H = aR
S:
	if H < 0 {
		goto f
	}
	a9 = m.Env.PyLong_FromLongLong(m, int64(uint64(H)>>32))
	a = m.M
	l = a9
	goto e
P:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != 0 {
		goto T
	}
	W = V
U:
	if 0 <= W {
		goto O
	}
	goto f
Q:
	ba = m.G27
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+48))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+48))
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	l = bd
	goto e
R:
	H = 0 - aR
	goto S
T:
	W = 0 - V
	goto U
C:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = m.G27
	if aa != bh {
		goto V
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bi&-6 == 8 {
		goto W
	}
	n = 1
	goto d
V:
	bk = m.G25
	if aa != bk {
		goto X
	}
	bC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	n = base.F64_ne(bC, float64(65535))
	goto d
W:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = base.B2i32(bj != 65535)
	goto d
X:
	bl = m.Env.PyObject_RichCompare(m, d, Z, int32(3))
	a = m.M
	ab = Fn11976(m, bl)
	a = m.M
	if ab < 0 {
		goto M
	}
	n = ab
	goto d
D:
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[238])))
	C = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[239])))
	bn = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bm, C, bn)
	a = m.M
	if o == 0 {
		goto Y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		e = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ai + 1
	e = o
	goto j
Y:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto u
	}
	bo = m.G20
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aj, bp)
	a = m.M
	if bq != 0 {
		goto Z
	}
	f = 2176
	goto a
u:
	ak = Fn11768(m, C)
	a = m.M
	if ak != 0 {
		e = ak
		goto j
	}
	f = 2176
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
I:
	bu = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	g = bu
	goto J
q:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aJ = 2176
	if g == 0 {
		f = aJ
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		f = aJ
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	aM = 2176
	if aL != 0 {
		f = aM
		goto a
	}
	F = g
	G = aM
	goto i
K:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
aa:
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = av + 1
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	k = E
	q = D
	ay = b + 56
	az = 2
	goto L
}
func Fn12199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aQ, b, aR, E, F, K, aS, aT, p, x, aU, aV, aW, y, L int32
	var j, v, aX, aY, aZ, z, a0, a1, a2, N, O, P, e, Q, a3, G int32
	var a4, R, H, a5, a6, I, S, a7, a8, a9, ba, T, U, k, V, W int32
	var bb, X, bc, Y, bd, be, q, Z, aa, r, ab, ac, bf, ad, A, bg int32
	var bh, bi, ae, d, af, ag, bj, ah, bk, ai, bl, bm, c, aj, bn, ak int32
	var al, am, B, bo, bp, an, ao, bq, br, bs, bt, s, bu, bv, l, ap int32
	var aq, ar, as, bw, bx, at, by, bz, au, av, aw, ax, ay, C, az, aA int32
	var aB, aC, aD, n, h, o, aE, aF, aG, aH, f, i, g, aI, aJ, aK int32
	var aL, u, aM, t, D, aN, aO, aP, w int32
	var bA int64
	_, _ = aW, a2
	J = 0
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	aR = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == J {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 89210
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 106664
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, z+106044, b)
	a = m.M
b:
	aP = m.G1
	Fn11761(m, aP+89154, 2221, aP+1278)
	a = m.M
	w = 0
e:
	m.G0 = b + 80
	return w
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		w = t
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		w = t
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
		w = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = t
	goto e
c:
	aM = m.G1
	Fn11761(m, aM+89154, u, aM+1278)
	a = m.M
	t = 0
	goto f
A:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
B:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		aD = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	a3 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[240])))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	R = *(*int32)(unsafe.Add(a, uint32(a4)+64))
	if R == 0 {
		goto D
	}
	H = 2222
	a5 = m.G1
	a6 = m.Env.Py_EnterRecursiveCall(m, a5+14034)
	a = m.M
	if a6 != 0 {
		aG = e
		aH = H
		goto m
	}
	I = 0
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, G, e, I)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		k = S
		goto n
	}
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 != 0 {
		f = I
		i = e
		g = H
		goto d
	}
	a8 = m.G1
	a9 = m.G24
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+52899)
	a = m.M
	f = I
	i = e
	g = H
d:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if f == 0 {
		u = g
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		u = g
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		u = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = g
	goto c
E:
	if p == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto A
	}
	aX = m.G1
	aY = m.G6
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.Env.PyErr_SetString(m, aZ, aX+52746)
	a = m.M
	u = 2222
	goto c
j:
	if l2 != 1 {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	j = y
	goto g
k:
	aS = m.G1
	aT = Fn11947(m, l3, l1+l2<<2, b+64, b+60, l2, E, aS+89210)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT < 0 {
		goto E
	}
	if l2 != 0 {
		j = p
		goto g
	}
	if p != 0 {
		j = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 89210
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 106664
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, x+106044, b+32)
	a = m.M
	goto b
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto k
m:
	f = 0
	i = aG
	g = aH
	goto d
a:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if n == 0 {
		u = o
		goto c
	}
	aG = n
	aH = o
	goto m
l:
	n = 0
	h = aD
	o = 2222
	goto a
n:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto q
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bb = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[241])))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if Y == 0 {
		goto H
	}
	bd = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, k, X)
	a = m.M
	q = bd
I:
	if q == 0 {
		aD = k
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	r = Fn11754(m, q, b+64|4, -2147483648)
	a = m.M
	if r != 0 {
		goto J
	}
	f = 0
	i = q
	g = 2222
	goto d
D:
	T = 0
	U = m.Env.PyObject_Call(m, G, e, T)
	a = m.M
	if U != 0 {
		k = U
		goto n
	}
	f = T
	i = e
	g = 2222
	goto d
H:
	be = m.Env.PyObject_GetAttr(m, k, X)
	a = m.M
	q = be
	goto I
J:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	bf = m.G1
	ad = 2222
	A = m.Env.PyObject_Str(m, r)
	a = m.M
	if A == 0 {
		n = 0
		h = r
		o = ad
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[242])))
	bh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bi = m.G33
	if bh == bi {
		d = A
		goto t
	}
	ae = Fn11948(m, A, bg)
	a = m.M
	if ae != 0 {
		d = ae
		goto t
	}
	n = 0
	h = r
	o = ad
	goto a
t:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	bj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[243])))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ai == 0 {
		goto K
	}
	bl = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, j, ah)
	a = m.M
	c = bl
L:
	if c != 0 {
		goto M
	}
	f = 0
	i = d
	g = 2223
	goto d
K:
	bm = m.Env.PyObject_GetAttr(m, j, ah)
	a = m.M
	c = bm
	goto L
M:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if bn&1 == 0 {
		goto N
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		s = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
	s = c
h:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[244])))
	l = m.Env.PyObject_Format(m, s, bv)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if l != 0 {
		goto O
	}
	n = d
	h = c
	o = 2223
	goto a
N:
	al = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	if al == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)+64))
	if am == 0 {
		goto i
	}
	B = m.T0[am].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if B == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bp = m.G27
	if bo == bp {
		s = B
		goto h
	}
	an = Fn12073(m, B)
	a = m.M
	if an != 0 {
		s = an
		goto h
	}
	n = d
	h = c
	o = 2223
	goto a
i:
	ao = 2223
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq != 0 {
		n = d
		h = c
		o = ao
		goto a
	}
	br = m.G1
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.Env.PyErr_SetString(m, bt, br+76905)
	a = m.M
	n = d
	h = c
	o = ao
	goto a
O:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+16))
	av = 25
	aw = 31
	ax = 2
	ay = 7
	C = Fn11991(m, b+64, 3, by+bz+1, au<<(uint(av)%32)>>(uint(aw)%32)+int32(uint32(au)>>(uint(ax)%32))&ay|(at<<(uint(av)%32)>>(uint(aw)%32)+int32(uint32(at)>>(uint(ax)%32))&ay))
	a = m.M
	if C == 0 {
		f = l
		i = d
		g = 2222
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		t = C
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		t = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = C
	goto f
}
