//go:build !arm64 && !amd64

package p119

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p118"
	"math"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 22487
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
	aD = e + 29060
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, e+106516, b)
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
	Fn277(m, aS+22457, 86, aS+2009)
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
	a9 = Fn411(m, l3, l1+l2<<2, b+32, A, b+64, l2, y, a8+22487, A)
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
	aD = e + 107136
	goto z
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
	bB = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 61479
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 107136
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, D+106516, b)
	a = m.M
b:
	a5 = m.G1
	Fn780(m, a5+61394, 555, a5+2244)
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
	Fn780(m, a2+61394, n, a2+2244)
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
	a9 = Fn927(m, l3, l1+l2<<2, b+56, N, b+52, l2, K, a8+61479, N)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 61479
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107136
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, B+106516, b+32)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[6])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[5])))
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
	az = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[5])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[7])))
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
func Fn1729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, O, aO, C, D, P, E, Q, F, aP, aQ, R, aR, t, S int32
	var G, aS, u, aT, aU, aV, v, T, U, w, V, H, I, W, aW, x int32
	var X, y, d, J, Y, K, aX, aY, g, Z, aZ, a0, e, aa, ab, ac int32
	var ad, a1, ae, a2, af, a3, l, a4, ag, ah, ai, a5, a6, a7, z, aj int32
	var ak, al, a8, c, a9, am, ba, an, L, bb, bc, N, ao, bd, be, bf int32
	var bg, ap, aq, n, ar, as, at, bh, h, au, bi, bj, av, aw, ax, ay int32
	var az, i, j, k, aA, aB, aC, aD, o, p, aE, q, r, aF, aG, aH int32
	var aI, f, A, aJ, aK, B, aL, aM, s int32
	var bk int64
	_, _, _ = aV, a4, a7
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	bk = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto h
	}
	if C == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 9699
	a4 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	ag = l + 7696
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto B
	}
	ah = 2
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto D
	}
	ai = l + 29060
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, l+106516, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	al = m.G1
	Fn1659(m, al+9678, 65, al+2352)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		s = f
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		s = f
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		s = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = f
	goto d
n:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if q == 0 {
		f = r
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		f = r
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		f = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = r
	goto a
b:
	aE = m.G1
	Fn1659(m, aE+9678, p, aE+2352)
	a = m.M
	q = o
	r = 0
	goto n
F:
	o = n
	p = 68
	goto b
e:
	aD = m.G1
	Fn1659(m, aD+9678, 66, aD+2352)
	a = m.M
	f = 0
	goto a
G:
	if 1073741823 < K {
		goto e
	}
	aC = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
p:
	if c != 0 {
		goto H
	}
	o = 0
	p = 67
	goto b
I:
	a8 = m.Env.PyObject_GetAttr(m, d, ae)
	a = m.M
	c = a8
	goto p
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		K = J
		goto J
	}
	Y = J + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	K = Y
J:
	aX = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aY = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[11])))
	if g == 0 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
K:
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[12])))
	e = m.Env.PyObject_VectorcallMethod(m, a0, b+64, int32(-2147483647), g)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if e == 0 {
		goto e
	}
	a1 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[13])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if af == 0 {
		goto I
	}
	a3 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, d, ae)
	a = m.M
	c = a3
	goto p
k:
	switch l2 + -1 {
	case 0:
		H = 0
		goto s
	case 1:
		goto L
	default:
		goto y
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
l:
	F = 0
	aP = m.G1
	aQ = Fn1705(m, l3, l1+l2<<2, b+64, F, b+56, l2, C, aP+9699, F)
	a = m.M
	if aQ < F {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R != 0 {
		G = R
		goto M
	}
	aR = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[10])))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	G = t
M:
	if l2 != 0 {
		y = G
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS != 0 {
		y = G
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 9699
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107136
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, u+106516, b+32)
	a = m.M
	goto h
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	goto l
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto m
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	if H != 0 {
		y = H
		goto f
	}
	aW = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[10])))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	y = x
	goto f
L:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	H = w
	goto s
z:
	ag = l + 8377
	goto A
B:
	ah = 1
	goto C
D:
	ai = l + 107136
	goto E
H:
	a9 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[14])))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(ba)+64))
	if an == 0 {
		goto T
	}
	L = 67
	bb = m.G1
	bc = m.Env.Py_EnterRecursiveCall(m, bb+14034)
	a = m.M
	if bc == 0 {
		goto U
	}
	i = c
	j = L
	k = 0
g:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if aA <= 1073741823 {
		goto V
	}
	o = k
	p = j
	goto b
t:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bh = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[15])))
	if h == 0 {
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
Y:
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[16])))
	av = m.Env.PyObject_VectorcallMethod(m, bj, b+64, int32(-2147483646), h)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if av == 0 {
		goto F
	}
	q = n
	r = av
	goto n
T:
	ap = 0
	aq = m.Env.PyObject_Call(m, c, am, ap)
	a = m.M
	if aq != 0 {
		n = aq
		goto t
	}
	i = c
	j = 67
	k = ap
	goto g
U:
	N = 0
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, N)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ao != 0 {
		n = ao
		goto t
	}
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd != 0 {
		i = c
		j = L
		k = N
		goto g
	}
	be = m.G1
	bf = m.G24
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+53068)
	a = m.M
	i = c
	j = L
	k = N
	goto g
X:
	i = e
	j = 68
	k = n
	goto g
V:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		o = k
		p = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = k
	p = j
	goto b
}
func Fn1749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, d, p, f, q, ah, ai, aj, r, ak, al, b, s, t, c, u int32
	var am, an, ao, v, ap, h, aq, ar, as, w, at, x, y, au, av, aw int32
	var ax, z, A, ay, B, C, az, D, aA, E, aB, F, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, k, aM, G, aN, H, I, J, aO, K, L int32
	var aP, aQ, N, aR, O, P, aS, aT, Q, aU, R, S, T, aV, aW, U int32
	var V, aX, W, aY, X, aZ, Y, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, e, Z, ba, aa, ab, ac, i, j, l, ad, g int32
	var bb, bc, ae, n, bd, af, o, be float64
	_, _, _, _ = aj, ao, aK, a8
	ag = m.G0
	d = ag - 80
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if f != 0 {
		goto q
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 46373
	ah = m.G17
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, q+67619, d)
	a = m.M
d:
	ac = m.G1
	Fn1659(m, ac+4383, 137, ac+2352)
	a = m.M
	g = 0
b:
	m.G0 = d + 80
	return g
l:
	if 1073741823 < l {
		g = j
		goto b
	}
	ad = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		g = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	j = b
	l = i
	goto l
q:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
r:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l1
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = f
	b = m.Env.PyObject_VectorcallMethod(m, al, d+72, int32(-2147483646), int32(0))
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto m
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if b == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if c != 0 {
		goto s
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u + 46373
	am = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, u+67619, d+16)
	a = m.M
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto d
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = m.G25
	if v != ap {
		goto t
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G25
	if h != aq {
		goto u
	}
	bb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ar = m.Env.PyFloat_FromDouble(m, base.F64_add(bb, bc))
	a = m.M
	e = ar
a:
	if e == 0 {
		goto c
	}
	Z = e
v:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	j = Z
	l = ba
	goto l
t:
	aL = m.G27
	if v != aL {
		goto w
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = m.G27
	if k != aM {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(G) {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = aN * (1 - G&3)
	if H != 0 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I < 1073741824 {
		T = I
		goto n
	}
o:
	Z = c
	goto v
u:
	as = m.G27
	if h != as {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(w) {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = at * (1 - w&3)
	if x != 0 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y <= 1073741823 {
		goto D
	}
	g = b
	goto b
A:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if aw&1 == 0 {
		goto h
	}
	ax = m.G25
	z = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	if z == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto h
	}
	ay = m.T0[A].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	e = ay
	goto a
i:
	bd = *(*float64)(unsafe.Add(a, uint32(b)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(n, bd))
	a = m.M
	e = av
	goto a
B:
	ae = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(ae, float64(-1)) != 0 {
		n = ae
		goto i
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au != 0 {
		goto c
	}
	n = float64(-1)
	goto i
C:
	n = base.F64_convert_i32_s(x)
	goto i
D:
	i = y + 1
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if B == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		goto e
	}
	az = m.G39
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	if az != D {
		e = D
		goto a
	}
	aA = m.G39
	E = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < E {
		goto e
	}
	aB = m.G39
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = F
	if F != 0 {
		goto e
	}
	aC = m.G39
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 43
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aE
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 72
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, aH+106916, d+32)
	a = m.M
	goto c
w:
	a9 = m.Env.PyNumber_Add(m, b, c)
	a = m.M
	e = a9
	goto a
j:
	U = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if U == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		goto f
	}
	aX = m.G39
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	if aX != W {
		e = W
		goto a
	}
	aY = m.G39
	X = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < X {
		goto f
	}
	aZ = m.G39
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Y
	if Y != 0 {
		goto f
	}
	a0 = m.G39
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 43
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d + 72
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, a5+106916, d+48)
	a = m.M
	goto c
k:
	be = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aW = m.Env.PyFloat_FromDouble(m, base.F64_add(o, be))
	a = m.M
	e = aW
	goto a
E:
	af = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	if base.F64_ne(af, float64(-1)) != 0 {
		o = af
		goto k
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV != 0 {
		goto c
	}
	o = float64(-1)
	goto k
F:
	o = base.F64_convert_i32_s(R)
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	goto o
x:
	aT = m.G25
	if k != aT {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(Q) {
		goto E
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = aU * (1 - Q&3)
	if R != 0 {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= S {
		goto o
	}
	T = S
	goto n
p:
	aR = m.G27
	O = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	if O == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto j
	}
	aS = m.T0[P].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	e = aS
	goto a
y:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aQ&1 == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N <= 1073741823 {
		goto G
	}
	g = b
	goto b
z:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(J) {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = aO * (1 - J&3)
	if K != 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L <= 1073741823 {
		goto I
	}
	g = b
	goto b
H:
	aP = m.Env.PyLong_FromSsize_t(m, K+H)
	a = m.M
	e = aP
	goto a
I:
	i = L + 1
	goto g
G:
	i = N + 1
	goto g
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
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bl = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[19])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 78722
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29060
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+106516, b)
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
	Fn1914(m, aH+78656, 535, aH+2217)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 78722
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, s+106516, b+32)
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
	m.Env.PyErr_SetString(m, aY, aW+52915)
	a = m.M
a:
	ay = m.G1
	Fn1914(m, ay+78656, 536, ay+2217)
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
	aQ = Fn2001(m, l3, F, b+64, b+56, l2, o, aP+78722)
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
	aL = Fn2001(m, l3, F, b+64, b+56, l2, o, aK+78722)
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
	q = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[21])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[22])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[23])))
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
	m.Env.PyErr_SetString(m, bf, bd+53068)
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
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107136
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, B+106516, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = aQ
	goto b
z:
	aX = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[25])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[26])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107136
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+106516, b)
	a = m.M
	goto a
I:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		q = 312
		goto c
	}
	a7 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[27])))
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
		m.Env.PyErr_SetString(m, bd, bb+52915)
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
	x = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[28])))
	E = *(*int32)(unsafe.Add(a, uint32(x)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[29])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[30])))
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
	m.Env.PyErr_SetString(m, bt, br+53068)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107136
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, B+106516, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = aQ
	goto b
z:
	aX = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[25])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107136
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+106516, b)
	a = m.M
	goto a
I:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		q = 458
		goto c
	}
	a7 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[32])))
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
		m.Env.PyErr_SetString(m, bd, bb+52915)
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
	x = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[28])))
	E = *(*int32)(unsafe.Add(a, uint32(x)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[29])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[30])))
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
	m.Env.PyErr_SetString(m, bt, br+53068)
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
	Fn2454(m, a3+38492, o, a3+1298)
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
	n = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[33])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[34])))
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
	m.Env.PyErr_SetString(m, ba, a8+38801)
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
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[35])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[36])))
	L = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[37])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39]))) = w
	if w == 0 {
		goto a
	}
	c = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	x = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[45]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49]))) = B
	if B == 0 {
		goto a
	}
	g = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52]))) = C
	if C == 0 {
		goto a
	}
	h = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54]))) = D
	if D == 0 {
		goto a
	}
	i = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57]))) = E
	if E == 0 {
		goto a
	}
	j = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60]))) = F
	if F == 0 {
		goto a
	}
	k = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63]))) = G
	if G == 0 {
		goto a
	}
	l = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	H = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[66]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[68]))) = J
	if J == 0 {
		goto a
	}
	n = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[65])))
	N = m.G5
	O = m.Env.PySlice_New(m, aY, N, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[71]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[73]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[74]))) = S
	if S == 0 {
		goto a
	}
	d = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	T = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78]))) = T
	if T == 0 {
		goto a
	}
	o = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))) = U
	if U == 0 {
		goto a
	}
	V = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	W = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[82]))) = W
	if W == 0 {
		goto a
	}
	X = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	Y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[83]))) = Y
	if Y == 0 {
		goto a
	}
	Z = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	aa = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[84]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[86]))) = ac
	if ac == 0 {
		goto a
	}
	a9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	ad = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	ae = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[88]))) = ae
	if ae == 0 {
		goto a
	}
	af = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[90]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	ai = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[92]))) = ai
	if ai == 0 {
		goto a
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	bd = m.G1
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[93]))) = aj
	if aj == 0 {
		goto a
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bf = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	ak = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	al = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[95]))) = al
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
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	am = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96]))) = am
	if am == 0 {
		goto a
	}
	bm = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	an = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	ao = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[97]))) = ao
	if ao == 0 {
		goto a
	}
	bo = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	ap = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	aq = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[98]))) = aq
	if aq == 0 {
		goto a
	}
	q = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	bD = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	ar = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101]))) = ar
	if ar == 0 {
		goto a
	}
	as = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	at = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[102]))) = at
	if at == 0 {
		goto a
	}
	r = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	au = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104]))) = au
	if au == 0 {
		goto a
	}
	s = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105]))) = av
	if av == 0 {
		goto a
	}
	t = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	aw = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[107]))) = aw
	if aw == 0 {
		goto a
	}
	u = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	ax = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[108]))) = ax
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
	aO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bI = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[110])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 86993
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
	S = g + 29060
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, g+106516, b)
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
	Fn2591(m, V+86560, 156, V+2886)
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
	Fn2591(m, aI+86560, d, aI+2886)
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
	O = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[42])))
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
	aQ = Fn2694(m, l3, l1+l2<<2, b+56, y, b+72, l2, v, aP+86993, y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107136
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, l+106516, b+32)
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
	S = g + 107136
	goto w
x:
	e = m.Env.PyList_New(m, int32(0))
	a = m.M
	if e == 0 {
		d = 158
		goto a
	}
	a3 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[111])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[112])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[113])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[114])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[115])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[116])))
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
	at = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[117])))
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
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[59])))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[118])))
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
func Fn2759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bu, f, c, bv, bw, ah, bx, by, bz, bA, ai, R, bB, aj, bC, bD int32
	var d, ak, bE, bF, al, am, an, G, bG, ao, bH, H, I, J, S, ap int32
	var aq, T, bI, bJ, w, o, g, p, i, bK, bL, ar, bM, U, as, V int32
	var at, W, au, X, av, aw, bN, bO, bP, q, ax, ay, az, aA, aB, aC int32
	var b, aD, h, aE, bQ, bR, aF, aG, K, aH, bS, aI, Y, aJ, aK, x int32
	var bT, bU, bV, bW, aL, aM, bX, bY, bZ, L, aN, Z, aO, aP, aQ, aa int32
	var y, z, aR, aS, e, aT, aU, b0, ab, j, A, b1, b2, aV, aW, aX int32
	var aY, aZ, B, C, N, a0, a1, O, a2, a3, ac, a4, b3, a5, P, a6 int32
	var a7, a8, a9, ba, bb, bc, b4, bd, be, b5, b6, b7, k, l, ad, ae int32
	var bf, bg, D, E, F, bh, bi, bj, bk, r, s, t, u, v, bl, bm int32
	var bn, bo, bp, bq, br, bs, n, af, b8, bt, Q, ag int32
	_, _, _ = bW, bZ, b7
	bu = m.G0
	f = bu - 48
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bv {
	case 0:
		goto D
	case 1:
		goto E
	default:
		ag = 0
	}
o:
	m.G0 = f + 48
	return ag
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2602(m, l0)
	a = m.M
	ag = Q
	goto o
a:
	af = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b8 == af {
		Q = af
		goto d
	}
	bt = m.G1
	Fn2761(m)
	a = m.M
	Fn2591(m, bt+91229, n, bt+2886)
	a = m.M
	Q = af
	goto d
h:
	if s == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if t == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	if u == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	if v == 0 {
		n = r
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		n = r
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		n = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = r
	goto a
p:
	r = bh
	s = bi
	t = bj
	u = bk
	v = 0
	goto h
c:
	bh = D
	bi = E
	bj = F
	bk = 0
	goto p
b:
	ad = 471
	ae = 0
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		D = ad
		E = l
		F = ae
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		D = ad
		E = l
		F = ae
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	D = ad
	E = l
	F = ae
	goto c
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bQ = m.G13
	if aE == bQ {
		goto F
	}
	bR = m.G11
	if aE != bR {
		goto G
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aF != 2 {
		x = aF
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		aI = aG
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aH + 1
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aI = bS
H:
	Y = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aJ <= 1073741823 {
		aP = aJ
		aQ = K
		aa = Y
		goto s
	}
	y = K
	z = Y
t:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		B = y
		C = z
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS == 0 {
		aX = b
		aY = y
		aZ = z
		goto u
	}
	B = y
	C = z
e:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	if N == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	if O == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a4 {
		a5 = ac
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a4 + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = b3
I:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ag = a5
	goto o
f:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		Q = az
		goto d
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	Q = aB
	goto d
J:
	av = m.T0[o].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if av != 0 {
		aC = w
		b = av
		aD = o
		h = g
		goto q
	}
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		q = g
		goto f
	}
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = Fn2615(m, aw, bO)
	a = m.M
	if bP != 0 {
		goto K
	}
	D = 471
	E = g
	F = 0
	goto c
w:
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bL = m.G11
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bK != bL {
		goto L
	}
	if ar <= p {
		q = i
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bM+p<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if as < 1073741824 {
		W = U
		au = as
		goto x
	}
	X = U
y:
	aC = p + 1
	b = X
	aD = 0
	h = i
	goto q
g:
	if o != 0 {
		goto J
	}
	p = w
	i = g
	goto w
E:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	if l2 == T {
		goto M
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = bJ
	o = bI
	g = aq
	goto g
D:
	bw = m.G5
	if l2 == bw {
		goto N
	}
	ah = 470
	if l2 == 0 {
		n = ah
		goto a
	}
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+38801)
	a = m.M
	n = ah
	goto a
N:
	bA = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[111])))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aj == 0 {
		goto O
	}
	bC = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, R, ai)
	a = m.M
	d = bC
P:
	if d != 0 {
		goto Q
	}
	n = 471
	goto a
O:
	bD = m.Env.PyObject_GetAttr(m, R, ai)
	a = m.M
	d = bD
	goto P
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = m.G11
	if ak == bE {
		goto R
	}
	bF = m.G13
	if ak != bF {
		goto S
	}
R:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al <= 1073741823 {
		goto T
	}
	p = 0
	i = d
	goto w
z:
	if 1073741823 < S {
		w = H
		o = I
		g = J
		goto g
	}
	ap = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		w = H
		o = I
		g = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	w = H
	o = I
	g = J
	goto g
S:
	G = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if G != 0 {
		goto U
	}
	k = d
	l = 0
	goto b
T:
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	an = 0
	H = an
	I = an
	J = d
	S = am
	goto z
U:
	bG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bG)+112))
	if ao == 0 {
		k = d
		l = G
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	H = -1
	I = ao
	J = G
	S = bH
	goto z
M:
	D = 472
	E = aq
	F = T
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
	X = W
	goto y
L:
	if ar <= p {
		q = i
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(i+p<<2+16)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		X = V
		goto y
	}
	W = V
	au = at
	goto x
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	q = g
	goto f
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	bb = 471
	bc = 0
	b4 = Fn2729(m)
	a = m.M
	if b4 != 0 {
		bh = bb
		bi = h
		bj = j
		bk = bc
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a8
	bd = m.G1
	if j != 0 {
		goto V
	}
	be = 29060
W:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bd + be
	b5 = m.G34
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, bd+55638, f+32)
	a = m.M
	r = bb
	s = h
	t = j
	u = bc
	v = 0
	goto h
u:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	B = aY
	C = aZ
	goto e
G:
	e = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if e == 0 {
		k = b
		l = h
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
C:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	j = m.T0[ab].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto X
	}
	a8 = 0
	goto A
s:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aP + 1
	y = aQ
	z = aa
	goto t
Y:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aN {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aN + 1
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741824 <= aO {
		y = L
		z = Z
		goto t
	}
	aP = aO
	aQ = L
	aa = Z
	goto s
r:
	if x < 3 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	bT = m.G1
	bU = m.G34
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, bT+106600, f)
	a = m.M
	k = b
	l = h
	goto b
F:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK == 2 {
		goto Y
	}
	x = aK
	goto r
aa:
	if x < 0 {
		k = b
		l = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	aL = m.G1
	if x == 1 {
		goto ab
	}
	aM = 29060
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aL + aM
	bX = m.G34
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, aL+55638, f+16)
	a = m.M
	k = b
	l = h
	goto b
ab:
	aM = 107136
	goto ac
X:
	A = m.T0[ab].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if A == 0 {
		a8 = 1
		goto A
	}
	b1 = m.T0[ab].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b2 = Fn2728(m, b1, 2)
	a = m.M
	if !(0 <= b2) {
		r = 471
		s = h
		t = j
		u = A
		v = e
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		B = j
		C = A
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		B = j
		C = A
		goto e
	}
	aX = e
	aY = j
	aZ = A
	goto u
V:
	be = 107136
	goto W
}
func Fn2895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aQ, b, L, z, A, N, B, O, C, P, D, aR, aS, Q, aT int32
	var R, aU, S, p, aV, E, aW, q, T, F, G, U, H, V, aX, W int32
	var aY, X, h, aZ, Y, Z, a0, a1, a2, i, c, aa, a3, ab, a4, I int32
	var a5, j, ac, ad, a6, a7, a8, ae, d, a9, ba, J, K, af, ag, ah int32
	var ai, aj, k, f, ak, g, al, am, an, ao, bb, e, ap, bc, bd, aq int32
	var ar, as, at, au, av, aw, l, ax, ay, az, aA, aB, n, r, aC, aD int32
	var s, aE, aF, t, aG, aH, aI, u, be, bf, bg, v, aJ, aK, w, aL int32
	var aM, x, aN, aO, aP, o int32
	var bh, bi int64
	_, _, _ = aZ, a2, bg
	y = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == y {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 29227
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29060
	aZ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	Y = h + 7696
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 2 {
		goto D
	}
	Z = 3
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, h+106516, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aP = m.G1
	Fn2841(m, aP+29207, 56, aP+2281)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 29227
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29060
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+106516, b+32)
	a = m.M
	goto e
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ab = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[121])))
	I = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[122])))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a4, I, a5)
	a = m.M
	if j == 0 {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		d = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + 1
	d = j
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G32
	if a9 == ba {
		goto H
	}
	aj = b + 68
	k = d
	f = 0
	ak = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	g = Fn2848(m, k, aj, ak)
	a = m.M
	if f == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if g == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bb = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[123])))
	if e == 0 {
		l = g
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ap + 1
J:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[124])))
	aq = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483646), e)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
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
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if aq != 0 {
		n = aq
		goto K
	}
d:
	aB = m.G1
	Fn2841(m, aB+29207, 64, aB+2281)
	a = m.M
	n = 0
K:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		o = n
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		o = n
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = n
	goto c
l:
	switch l2 + -2 {
	case 0:
		F = y
		goto w
	case 1:
		goto L
	default:
		goto A
	}
m:
	D = 0
	aR = m.G1
	aS = Fn2888(m, l3, l1+l2<<2, b+64, D, b+80, l2, z, aR+29227, D)
	a = m.M
	if aS < D {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		p = Q
		goto M
	}
	aT = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < R {
		goto N
	}
	aU = m.G14
	*(*int32)(unsafe.Add(a, uint32(aU))) = R + 1
N:
	S = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	p = S
M:
	if 1 < uint32(l2) {
		i = p
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aV == 0 {
		aI = l2
		goto p
	}
	E = l2 + 1
	if E == 2 {
		i = p
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+80+E<<2)))
	if aW == 0 {
		aI = E
		goto p
	}
	i = p
	goto a
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto o
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	if F != 0 {
		i = F
		goto a
	}
	aX = m.G14
	W = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < W {
		goto T
	}
	aY = m.G14
	*(*int32)(unsafe.Add(a, uint32(aY))) = W + 1
T:
	X = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	i = X
	goto a
L:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	F = q
	goto w
B:
	Y = h + 8377
	goto C
D:
	Z = 2
	goto E
s:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if l == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
i:
	l = 0
	goto s
G:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto V
	}
	a6 = m.G20
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ad, a7)
	a = m.M
	if a8 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ae = Fn2847(m, I)
	a = m.M
	if ae == 0 {
		goto i
	}
	d = ae
	goto q
H:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
W:
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
X:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto y
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aj = b + 64
	k = J
	f = K
	ak = 2
	goto I
}
func Fn2901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aM, b, L, y, z, N, A, O, B, P, C, aN, aO, aP, aQ int32
	var Q, aR, aS, aT, D, aU, E, R, S, F, T, G, U, aV, V, aW int32
	var aX, h, aY, W, X, aZ, a0, a1, Y, a2, a3, a4, H, a5, i, Z int32
	var aa, a6, a7, a8, ab, d, a9, ac, ba, ad, bb, bc, f, o, ae, bd int32
	var be, j, k, af, ag, I, J, ah, ai, e, c, p, q, bf, bg, g int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, l int32
	var r, ay, az, s, aA, aB, t, aC, aD, aE, u, bh, bi, bj, v, aF int32
	var aG, w, aH, aI, x, aJ, aK, aL, n int32
	var bk, bl int64
	_, _, _ = aY, a1, bj
	K = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	L = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	if l3 == K {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 64873
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29060
	aY = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	W = h + 7696
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 2 {
		goto B
	}
	X = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, h+106516, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aL = m.G1
	Fn2841(m, aL+64419, 123, aL+2281)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 64873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29060
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+106516, b+32)
	a = m.M
	goto e
b:
	Y = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[121])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[127])))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a4, H, a5)
	a = m.M
	if i == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		d = i
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	d = i
r:
	a9 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[124])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ad == 0 {
		goto E
	}
	bb = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	f = bb
F:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto G
	}
	if 1073741823 < o {
		goto s
	}
	ae = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = m.G32
	if bd == be {
		goto H
	}
	e = f
	c = 0
	p = b + 80 | 4
	q = -2147483646
h:
	bf = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bg = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[123])))
	if g == 0 {
		goto I
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aj + 1
J:
	ak = m.Env.PyObject_Vectorcall(m, e, p, q, g)
	a = m.M
	if c == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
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
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if ak == 0 {
		goto a
	}
	l = ak
K:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		n = l
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		n = l
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		n = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = l
	goto d
m:
	switch l2 + -2 {
	case 0:
		S = 1
		goto v
	case 1:
		goto L
	default:
		goto y
	}
n:
	C = 0
	aN = m.G1
	aO = Fn2888(m, l3, l1+l2<<2, b+80, C, b+64, l2, y, aN+64873, C)
	a = m.M
	if aO < C {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP != 0 {
		goto M
	}
	aQ = m.G26
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Q {
		goto N
	}
	aR = m.G26
	*(*int32)(unsafe.Add(a, uint32(aR))) = Q + 1
N:
	aS = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
M:
	if 1 < uint32(l2) {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aT == 0 {
		aE = l2
		goto q
	}
	D = l2 + 1
	if D == 2 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+64+D<<2)))
	if aU == 0 {
		aE = D
		goto q
	}
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto n
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto o
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto p
v:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	if S == 0 {
		goto b
	}
	aV = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < V {
		goto T
	}
	aW = m.G26
	*(*int32)(unsafe.Add(a, uint32(aW))) = V + 1
T:
	aX = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	goto b
L:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	S = 0
	goto v
z:
	W = h + 8377
	goto A
B:
	X = 2
	goto C
a:
	ax = m.G1
	Fn2841(m, ax+64419, 124, ax+2281)
	a = m.M
	l = 0
	goto K
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto V
	}
	a6 = m.G20
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, aa, a7)
	a = m.M
	if a8 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ab = Fn2847(m, H)
	a = m.M
	if ab == 0 {
		goto a
	}
	d = ab
	goto r
E:
	bc = m.Env.PyObject_GetAttr(m, d, ac)
	a = m.M
	f = bc
	goto F
w:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto a
G:
	if 1073741823 < o {
		goto a
	}
	av = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto a
	}
	aw = d
	goto w
H:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
W:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
X:
	I = 3
	J = b + 80
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		e = j
		c = k
		p = J
		q = I
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		e = j
		c = k
		p = J
		q = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = j
	c = k
	p = J
	q = I
	goto h
I:
	if c == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		aw = e
		goto w
	}
	goto a
	goto a
}
func Fn2902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aM, b, L, y, z, N, A, O, B, P, C, aN, aO, aP, aQ int32
	var Q, aR, aS, aT, D, aU, E, R, S, F, T, G, U, aV, V, aW int32
	var aX, h, aY, W, X, aZ, a0, a1, Y, a2, a3, a4, H, a5, i, Z int32
	var aa, a6, a7, a8, ab, d, a9, ac, ba, ad, bb, bc, f, o, ae, bd int32
	var be, j, k, af, ag, I, J, ah, ai, e, c, p, q, bf, bg, g int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, l int32
	var r, ay, az, s, aA, aB, t, aC, aD, aE, u, bh, bi, bj, v, aF int32
	var aG, w, aH, aI, x, aJ, aK, aL, n int32
	var bk, bl int64
	_, _, _ = aY, a1, bj
	K = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	L = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	if l3 == K {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 24072
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29060
	aY = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	W = h + 7696
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 2 {
		goto B
	}
	X = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, h+106516, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aL = m.G1
	Fn2841(m, aL+24041, 126, aL+2281)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 24072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29060
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+106516, b+32)
	a = m.M
	goto e
b:
	Y = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[121])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[127])))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a4, H, a5)
	a = m.M
	if i == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		d = i
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	d = i
r:
	a9 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[128])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ad == 0 {
		goto E
	}
	bb = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	f = bb
F:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto G
	}
	if 1073741823 < o {
		goto s
	}
	ae = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = m.G32
	if bd == be {
		goto H
	}
	e = f
	c = 0
	p = b + 80 | 4
	q = -2147483646
h:
	bf = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bg = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[123])))
	if g == 0 {
		goto I
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aj + 1
J:
	ak = m.Env.PyObject_Vectorcall(m, e, p, q, g)
	a = m.M
	if c == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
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
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if ak == 0 {
		goto a
	}
	l = ak
K:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		n = l
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		n = l
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		n = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = l
	goto d
m:
	switch l2 + -2 {
	case 0:
		S = 1
		goto v
	case 1:
		goto L
	default:
		goto y
	}
n:
	C = 0
	aN = m.G1
	aO = Fn2888(m, l3, l1+l2<<2, b+80, C, b+64, l2, y, aN+24072, C)
	a = m.M
	if aO < C {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP != 0 {
		goto M
	}
	aQ = m.G26
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Q {
		goto N
	}
	aR = m.G26
	*(*int32)(unsafe.Add(a, uint32(aR))) = Q + 1
N:
	aS = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
M:
	if 1 < uint32(l2) {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aT == 0 {
		aE = l2
		goto q
	}
	D = l2 + 1
	if D == 2 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+64+D<<2)))
	if aU == 0 {
		aE = D
		goto q
	}
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto n
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto o
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto p
v:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	if S == 0 {
		goto b
	}
	aV = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < V {
		goto T
	}
	aW = m.G26
	*(*int32)(unsafe.Add(a, uint32(aW))) = V + 1
T:
	aX = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	goto b
L:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	S = 0
	goto v
z:
	W = h + 8377
	goto A
B:
	X = 2
	goto C
a:
	ax = m.G1
	Fn2841(m, ax+24041, 127, ax+2281)
	a = m.M
	l = 0
	goto K
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto V
	}
	a6 = m.G20
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, aa, a7)
	a = m.M
	if a8 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ab = Fn2847(m, H)
	a = m.M
	if ab == 0 {
		goto a
	}
	d = ab
	goto r
E:
	bc = m.Env.PyObject_GetAttr(m, d, ac)
	a = m.M
	f = bc
	goto F
w:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto a
G:
	if 1073741823 < o {
		goto a
	}
	av = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto a
	}
	aw = d
	goto w
H:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
W:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
X:
	I = 3
	J = b + 80
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		e = j
		c = k
		p = J
		q = I
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		e = j
		c = k
		p = J
		q = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = j
	c = k
	p = J
	q = I
	goto h
I:
	if c == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		aw = e
		goto w
	}
	goto a
	goto a
}
func Fn4003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, z, aW, l, V, A, W, B, X, C, Y, D, Z, E, aX int32
	var aY, F, aa, G, ab, H, ac, I, ad, n, aZ, a0, a1, J, a2, a3 int32
	var ae, af, K, ag, L, a4, ah, ai, N, f, g, a5, a6, a7, a8, aj int32
	var ak, al, o, O, P, Q, R, am, a9, an, ao, e, ba, bb, ap, aq int32
	var ar, as, c, at, au, av, aw, bc, h, bd, be, bf, bg, bh, p, ax int32
	var ay, S, az, i, aA, T, aB, aC, d, q, aD, aE, r, aF, aG, s int32
	var aH, aI, t, aJ, aK, j, u, bi, bj, bk, v, aL, aM, w, aN, aO int32
	var x, aP, aQ, y, aR, aS, aT, k int32
	var aU, bl, bm, U int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94624
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+106516, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aT = m.G1
	Fn3811(m, aT+94555, 1207, aT+1634)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 94624
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29060
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+106516, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	al = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[132])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[133])))
	if am < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 28 {
		goto r
	}
	an = m.G1
	ao = am + -1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[133]))) = ao
	e = *(*int32)(unsafe.Add(a, uint32(an+938036+ao<<2)+2492))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	U = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(e))) = U
	ba = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = av + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aw {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aw + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	p = Fn3990(m, bd, bc+2017, be, c, bf, bg, bh)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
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
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = S
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < az {
		d = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = az + 1
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		k = d
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	ae = 0
	af = (ae - l2) & 3
	if af == ae {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ag = af
	L = l2
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == 0 {
		j = L
		goto a
	}
	ah = L + 1
	ai = ag + -1
	if ai != 0 {
		K = K + 4
		ag = ai
		L = ah
		goto F
	}
	N = ah
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + N<<2
	g = N
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a5 == 0 {
		j = g
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a6 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	J = 0
	a2 = m.G1
	a3 = Fn3972(m, l3, V, b+64, J, b+96, l2, l, a2+94624, J)
	a = m.M
	if a3 < J {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aX = m.G1
	aY = Fn3972(m, l3, V, b+64, E, b+96, l2, l, aX+94624, E)
	a = m.M
	if aY < E {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a7 == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a8 == 0 {
		goto y
	}
	aj = 4
	ak = g + aj
	if ak != aj {
		f = f + 16
		g = ak
		goto G
	}
	goto e
j:
	aA = m.G1
	Fn3811(m, aA+94555, 1207, aA+1634)
	a = m.M
	T = 0
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		d = T
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		d = T
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = T
	goto f
r:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ap = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ap != 0 {
		c = ap
		goto z
	}
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		i = aq
		goto j
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	i = as
	goto j
}
func Fn5131(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G67
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G67
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn5693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aM, b, Q, p, R, A, S, B, T, C, U, aN, aO, D, V int32
	var E, W, F, X, q, aP, aQ, aR, aS, aT, Y, Z, G, H, aU, I int32
	var J, g, h, aV, aW, aX, aY, aa, ab, i, aZ, K, a0, k, ac, ad int32
	var a1, a2, a3, ae, c, a4, af, a5, ag, a6, a7, d, r, ah, a8, a9 int32
	var L, N, ai, aj, ak, al, j, l, am, an, ba, bb, ao, s, ap, aq int32
	var ar, as, at, au, bc, bd, av, aw, O, ax, e, ay, f, t, az, aA int32
	var u, aB, aC, v, aD, aE, n, w, be, bf, bg, x, aF, aG, y, aH int32
	var aI, z, aJ, aK, aL, o int32
	var bh, bi int64
	_, _ = aR, bg
	P = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == P {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 63671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29060
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, q+106516, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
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
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aL = m.G1
	Fn5594(m, aL+63595, 34, aL+1976)
	a = m.M
	o = 0
e:
	m.G0 = b + 96
	return o
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 63671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29060
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, w+106516, b+32)
	a = m.M
	goto c
z:
	n = h + 2
	goto b
A:
	n = h + 3
	goto b
B:
	n = l2 + H
	goto b
f:
	ab = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[141])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[142])))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, K, a0)
	a = m.M
	if k == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		c = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	c = k
p:
	a4 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[143])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ag == 0 {
		goto D
	}
	a6 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	d = a6
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto F
	}
	if 1073741823 < r {
		goto q
	}
	ah = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G32
	if a8 == a9 {
		goto G
	}
	j = 0
	l = d
	am = b + 68
	an = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	ao = 0
	s = Fn5607(m, l, am, an, ao)
	a = m.M
	if j == ao {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if s != 0 {
		goto I
	}
	e = 36
a:
	ay = m.G1
	Fn5594(m, ay+63595, e, ay+1976)
	a = m.M
	f = 0
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		o = f
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		o = f
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		o = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = f
	goto e
s:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		J = l2
		goto J
	}
	G = b + 80 + l2<<2
	H = 0
K:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if aU == 0 {
		goto B
	}
	I = H + 1
	if Z^I != 3 {
		G = G + 4
		H = I
		goto K
	}
	J = l2 + I
J:
	if uint32(l2) < 3 {
		goto f
	}
	g = b + 80 + J<<2
	h = J
L:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if aV == 0 {
		n = h
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aW != 0 {
		goto M
	}
	n = h + 1
	goto b
w:
	aS = m.G1
	aT = Fn5685(m, l3, R, b+64, b+80, l2, p, aS+63671)
	a = m.M
	if aT < 0 {
		goto c
	}
	goto s
m:
	if l2 != 3 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aN = m.G1
	aO = Fn5685(m, l3, R, b+64, b+80, l2, p, aN+63671)
	a = m.M
	if aO < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto o
M:
	aX = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aX == 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aY == 0 {
		goto A
	}
	aa = h + 4
	if aa != 3 {
		g = g + 16
		h = aa
		goto L
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto t
	}
	a1 = m.G20
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, ad, a2)
	a = m.M
	if a3 != 0 {
		goto T
	}
	e = 36
	goto a
t:
	ae = Fn5615(m, K)
	a = m.M
	if ae != 0 {
		c = ae
		goto p
	}
	e = 36
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
D:
	a7 = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	d = a7
	goto E
F:
	O = 36
	if 1073741823 < r {
		e = O
		goto a
	}
	ax = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		e = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = O
	goto a
G:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
V:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	j = N
	l = L
	am = b + 64
	an = 2
	goto H
I:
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
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bd = m.G33
	if bc != bd {
		goto W
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		f = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
	f = i
	goto j
W:
	aw = m.Env.PyObject_Str(m, i)
	a = m.M
	if aw != 0 {
		f = aw
		goto j
	}
	e = 40
	goto a
}
func Fn6862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, A, aW, n, T, B, U, C, V, D, W, E, X, F, aX int32
	var aY, G, Y, H, Z, I, aa, J, ab, o, aZ, a0, a1, K, a2, a3 int32
	var ac, ad, L, ae, N, a4, af, ag, O, f, g, a5, a6, a7, a8, ah int32
	var ai, aj, p, P, Q, R, S, ak, a9, al, am, c, ba, bb, an, ao int32
	var ap, aq, d, ar, as, at, au, bc, i, bd, be, bf, bg, bh, q, av int32
	var aw, j, ax, ay, az, aA, aB, aC, e, r, aD, aE, s, aF, aG, t int32
	var aH, aI, u, aJ, aK, k, v, bi, bj, bk, w, aL, aM, x, aN, aO int32
	var y, aP, aQ, z, aR, aS, aT, l int32
	var aU, bl, bm, h int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	A = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto n
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77054
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29060
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, o+106516, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	aT = m.G1
	Fn6255(m, aT+77022, 2096, aT+2714)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 77054
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29060
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, v+106516, b+32)
	a = m.M
	goto b
x:
	k = g + 2
	goto a
y:
	k = g + 3
	goto a
e:
	aj = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[148])))
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[149])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a9 != 52 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[149]))) = am
	c = *(*int32)(unsafe.Add(a, uint32(al+960100+am<<2)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	ba = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
z:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = S
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = R
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Q
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = P
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
D:
	bc = m.G2
	i = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	q = Fn6695(m, bd, bc+3530, be, d, bf, bg, bh)
	a = m.M
	if q == 0 {
		j = d
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		e = q
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw == 0 {
		aB = d
		aC = q
		goto s
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		l = e
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		l = e
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = e
	goto d
t:
	ac = 0
	ad = (ac - l2) & 3
	if ad == ac {
		O = l2
		goto E
	}
	L = b + 96 + l2<<2
	ae = ad
	N = l2
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a4 == 0 {
		k = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto F
	}
	O = af
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + O<<2
	g = O
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a5 == 0 {
		k = g
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a6 != 0 {
		goto H
	}
	k = g + 1
	goto a
u:
	K = 0
	a2 = m.G1
	a3 = Fn6687(m, l3, T, b+64, K, b+96, l2, n, a2+77054, K)
	a = m.M
	if a3 < K {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = 0
	aX = m.G1
	aY = Fn6687(m, l3, T, b+64, F, b+96, l2, n, aX+77054, F)
	a = m.M
	if aY < F {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a7 == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a8 == 0 {
		goto y
	}
	ah = 4
	ai = g + ah
	if ai != ah {
		f = f + 16
		g = ai
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	e = aC
	goto f
j:
	ax = m.G1
	Fn6255(m, ax+77022, 2096, ax+2714)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		e = 0
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	aA = 0
	if az != 0 {
		e = aA
		goto f
	}
	aB = j
	aC = aA
	goto s
r:
	bb = *(*int32)(unsafe.Add(a, uint32(p)+152))
	an = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if an != 0 {
		d = an
		goto z
	}
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		j = ao
		goto j
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	j = aq
	goto j
}
func Fn6908(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G67
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G67
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn7556(m *base.Module, l0 int32) int32 {
	a := m.M
	var aJ, c, aK, K, aL, aM, aN, L, N, k, l, O, P, Q, R, S int32
	var T, t, aO, aP, aQ, aR, u, U, v, V, aS, w, aT, x, aU, W int32
	var y, X, Y, z, Z, aa, A, n, B, C, ab, aV, ac, ad, o, aW int32
	var p, aX, ae, af, ag, ah, D, E, aY, aZ, a0, ai, a1, aj, i, ak int32
	var al, am, an, a2, a3, ao, a4, d, a5, a6, a7, F, a8, a9, ba, bb int32
	var G, bc, bd, ap, be, bf, e, H, aq, ar, bg, bh, f, as, bi, bj int32
	var bk, at, bl, bm, bn, q, bo, bp, bq, br, g, bs, j, au, bt, bu int32
	var bv, av, aw, h, ax, bw, bx, by, ay, az, aA, aB, r, aC, aD, b int32
	var bz, aE, bA, bB, I, aF, s, bC, aG, aH, bD, bE, bF, bG, bH, bI int32
	var aI, J int32
	_, _ = aS, bs
	aJ = m.G0
	c = aJ - 256
	m.G0 = c
	aK = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[156])))
	if K == 0 {
		goto i
	}
	if K != l0 {
		goto j
	}
	J = 0
e:
	m.G0 = c + 256
	return J
i:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 1
k:
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[156]))) = l0
	k = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[157]))) = k
	l = 0
	if k == l {
		b = l
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
l:
	P = m.G1
	Q = m.Env.PyImport_AddModuleRef(m, P+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[158]))) = Q
	if Q == 0 {
		b = l
		goto a
	}
	R = m.G1
	S = m.Env.PyImport_AddModuleRef(m, R+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[159]))) = S
	if S == 0 {
		b = l
		goto a
	}
	T = 0
	t = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[156])))
	aP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[158])))
	aQ = m.Env.PyObject_SetAttrString(m, aO, t+88284, aP)
	a = m.M
	if aQ < T {
		b = T
		goto a
	}
	aR = m.G7
	u = *(*int32)(unsafe.Add(a, uint32(aR)))
	if u&-65536 == 51314688 {
		goto m
	}
	U = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(u) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(u)>>(uint(U)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v + 21914
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v + 57881
	V = c + 48
	aS = m.Env.PyOS_snprintf(m, V, int32(200), v+79303, c+U)
	a = m.M
	w = 0
	aT = m.Env.PyErr_WarnEx(m, w, V, int32(1))
	a = m.M
	if aT < w {
		b = w
		goto a
	}
m:
	x = 0
	aU = m.G1
	W = m.Env.PyTuple_New(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[160]))) = W
	if W == x {
		b = x
		goto a
	}
	y = 0
	X = m.G1
	Y = m.Env.PyBytes_FromStringAndSize(m, X+107136, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[161]))) = Y
	if Y == y {
		b = y
		goto a
	}
	z = 0
	Z = m.G1
	aa = m.Env.PyUnicode_FromStringAndSize(m, Z+107136, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[162]))) = aa
	if aa == z {
		b = z
		goto a
	}
	A = 0
	n = A
	B = A
	C = A
n:
	ab = m.G1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ab+432736+n))))
	ac = aV & 63
	ad = 0
	o = m.Env.PyUnicode_DecodeUTF8(m, ab+432864+B, ac, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	if o == ad {
		p = o
		goto f
	}
	if uint32(C) < 6 {
		p = o
		goto f
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	p = aW
f:
	if p != 0 {
		goto o
	}
	b = 0
a:
	bz = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[156])))
	if aE == 0 {
		goto p
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[157])))
	if b^1|base.B2i32(bB == 0) != 0 {
		s = aE
		goto q
	}
	I = m.G1
	Fn7561(m, I+21909, 1, I+1790)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[156])))
	if aF == 0 {
		goto b
	}
	s = aF
q:
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[156]))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b:
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[156])))
	if bI != 0 {
		goto r
	}
	aI = -1
s:
	J = aI
	goto e
j:
	aL = m.G1
	aM = m.G6
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+102255)
	a = m.M
	J = -1
	goto e
t:
	ag = m.G1
	ah = m.Env.PyBytes_FromStringAndSize(m, ag+432864+ae, int32(49))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[163]))) = ah
	D = 0
	if ah == D {
		b = D
		goto a
	}
	E = 92
u:
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+973092+E)))
	a0 = m.Env.PyObject_Hash(m, aZ)
	a = m.M
	if a0 == -1 {
		b = D
		goto a
	}
	ai = E + 4
	if ai != 216 {
		E = ai
		goto u
	}
	a1 = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	aj = 1
	i = m.Env.PyTuple_Pack(m, aj, c)
	a = m.M
	if i == 0 {
		goto v
	}
	ak = m.G1
	al = Fn7557(m, 0, ak+828912, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[164]))) = al
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		ao = al
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[164])))
	ao = a3
w:
	if ao != 0 {
		goto y
	}
v:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 != 0 {
		b = aj
		goto a
	}
y:
	d = 1
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 != 0 {
		b = d
		goto a
	}
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[165])))
	if a7 == 0 {
		goto z
	}
	F = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[156])))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[166])))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[167])))
	bb = m.Env.PyObject_SetAttr(m, a8, a9, ba)
	a = m.M
	if bb < 0 {
		b = d
		goto a
	}
z:
	G = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if G == 0 {
		b = d
		goto a
	}
	bc = m.G1
	bd = m.Env.PyDict_GetItemString(m, G, bc+21914)
	a = m.M
	if bd != 0 {
		goto A
	}
	ap = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[156])))
	bf = m.Env.PyDict_SetItemString(m, G, ap+21914, be)
	a = m.M
	if bf < 0 {
		b = d
		goto a
	}
A:
	e = m.G1
	H = m.G9
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168]))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169]))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170]))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171]))) = e + 973300
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172]))) = e + 973280
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173]))) = e + 973268
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aq
	ar = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175]))) = ar
	if ar == 0 {
		b = d
		goto a
	}
	bg = Fn7558(m)
	a = m.M
	if bg < 0 {
		b = d
		goto a
	}
	bh = Fn7559(m)
	a = m.M
	if bh < 0 {
		b = d
		goto a
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		b = d
		goto a
	}
	as = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[176])))
	bj = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[177])))
	bk = m.Env.PyDict_SetItem(m, f, bi, bj)
	a = m.M
	if bk < 0 {
		goto c
	}
	at = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[178])))
	bm = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[179])))
	bn = m.Env.PyDict_SetItem(m, f, bl, bm)
	a = m.M
	if bn < 0 {
		goto c
	}
	q = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[180])))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[181])))
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157])))
	br = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[182])))
	g = Fn7560(m, bo, bp, bq, br)
	a = m.M
	if g == 0 {
		goto c
	}
	bs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = f
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
	if j == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if j != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	au = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[157])))
	bu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[180])))
	bv = m.Env.PyDict_SetItem(m, bt, bu, g)
	a = m.M
	if bv < 0 {
		r = g
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b = d
		goto a
	}
	ax = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[157])))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[183])))
	by = m.Env.PyDict_SetItem(m, bw, bx, h)
	a = m.M
	if by < 0 {
		r = h
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
o:
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(aX+973092+n+92))) = p
	ae = B + ac
	af = C + 1
	if af != 30 {
		n = n + 4
		B = ae
		C = af
		goto n
	}
	goto t
g:
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		b = d
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		b = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	b = d
	goto a
c:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		b = d
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		b = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = d
	goto a
p:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD != 0 {
		goto b
	}
	bE = m.G1
	bF = m.G3
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.Env.PyErr_SetString(m, bG, bE+21909)
	a = m.M
	goto b
r:
	aI = 0
	goto s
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
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	bh = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 94624
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 107136
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, q+106516, b+16)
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
	Fn7830(m, aL+93625, 241, aL+2662)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay + 94624
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, ay+96628, b+80)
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
	Fn7830(m, ag+93625, 241, ag+2662)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 94624
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 107136
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, r+106516, b+48)
	a = m.M
	goto a
q:
	if l2 != 1 {
		goto w
	}
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 94624
	aV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, J+96628, b)
	a = m.M
	goto a
r:
	aO = m.G1
	aP = Fn7962(m, l3, l1+l2<<2, b+96, b+128, l2, G, aO+94624)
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
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[194])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[195])))
	if R < 1 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aT != 196 {
		goto u
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[195]))) = T
	p = *(*int32)(unsafe.Add(a, uint32(S+975380+T<<2)+1912))
	base.MemoryFill(m, p, int32(0), int32(196))
	aU = m.Env.PyObject_Init(m, p, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
	goto t
}
func Fn8776(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G67
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G67
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn9978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	bm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[198])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 81697
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29060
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
	aY = m.Env.PyErr_Format(m, aX, g+106516, b)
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
	Fn9939(m, aK+81430, 26, aK+3230)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 81697
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29060
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, r+106516, b+32)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[200])))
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
	af = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[201])))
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
	Fn9939(m, as+81430, J, as+3230)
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
	aP = Fn9979(m, l3, l1+l2<<2, b+64, b+96, l2, x, aO+81697)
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
	i = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[199])))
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
	k = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[199])))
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
	Fn9939(m, aq+81430, 27, aq+3230)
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
	aj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[202])))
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
	am = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[203])))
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
func Fn10259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10047(m, l0)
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
	Fn10243(m)
	a = m.M
	Fn10030(m, aK+71685, b, aK+1036)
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
	ad = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[207])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[208])))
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
	T = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[204])))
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
	m.Env.PyErr_SetString(m, aQ, aO+38801)
	a = m.M
	b = D
	goto a
F:
	aR = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[204])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[205])))
	G = Fn10160(m, g, aW)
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
	aX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[210])))
	q = Fn10014(m, aY, c+12, -2147483647, J)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[206])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[205])))
	V = Fn10160(m, i, bb)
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
	bc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[210])))
	r = Fn10014(m, bd, c+12, -2147483647, Y)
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
	bs = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[213])))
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
func Fn10695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	bw = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[215])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 18138
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29060
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+106516, b)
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
	Fn10620(m, aP+18111, 230, aP+3015)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 18138
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29060
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, A+106516, b+32)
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
	aa = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[216])))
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
	Fn10620(m, aF+18111, g, aF+3015)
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
	aY = Fn10676(m, l3, Q, b+56, b+72, l2, t, aX+18138)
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
	aT = Fn10676(m, l3, Q, b+56, b+72, l2, t, aS+18138)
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
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[217])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[218])))
	K = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[219])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[216])))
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
	Fn10687(m, bn)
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
	aj = Fn10637(m, K)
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
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[216])))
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[220])))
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
func Fn10940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	bt = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[222])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 18918
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29060
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+106516, b)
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
	Fn10742(m, aU+18889, 116, aU+3421)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 18918
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29060
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, y+106516, b+32)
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
	Z = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[223])))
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
	f = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[224])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[225])))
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
	Fn10742(m, aK+18889, i, aK+3421)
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
	a3 = Fn10931(m, l3, O, b+64, G, b+56, l2, t, a2+18918, G)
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
	aY = Fn10931(m, l3, O, b+64, D, b+56, l2, t, aX+18918, D)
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
	Fn10742(m, aC+34189, aB, aC+3421)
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
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[226])))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[227])))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[228])))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[229])))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[230])))
	w = Fn10942(m, bl, bk+6093, bm, h, bn, bo, bp)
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
	v = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[231])))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[232])))
	if aj < 1 {
		goto P
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bh == 28 {
		ak = m.G1
		al = aj + -1
		*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[232]))) = al
		g = *(*int32)(unsafe.Add(a, uint32(ak+1017588+al<<2)+3400))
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
func Fn10988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aR, b, aS, A, B, L, C, aT, aU, h, t, aV, aW, aX, u int32
	var N, d, O, aY, D, aZ, o, P, v, a0, a1, a2, Q, R, S, a3 int32
	var a4, a5, T, U, e, a6, V, a7, W, a8, a9, c, w, X, ba, bb int32
	var bc, bd, Y, Z, aa, be, E, ab, bf, bg, i, bh, bi, F, G, ac int32
	var ad, ae, af, p, ag, n, ah, ai, f, aj, ak, al, am, an, ao, ap int32
	var x, aq, bj, ar, as, j, bk, bl, at, au, av, aw, ax, ay, az, aA int32
	var aB, k, aC, bm, q, bn, bo, bp, bq, br, y, aD, aE, aF, aG, r int32
	var aH, aI, aJ, aK, aL, aM, aN, H, I, g, aO, l, z, aP, aQ, s int32
	var bs, J int64
	_, _, _ = aX, a2, bk
	K = 0
	aR = m.G0
	b = aR - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	aS = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if l3 == K {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 6902
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107136
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, v+106516, b)
	a = m.M
b:
	U = m.G1
	Fn10742(m, U+6871, 365, U+3421)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		s = l
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		s = l
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		s = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = l
	goto c
a:
	aO = m.G1
	Fn10742(m, aO+6871, g, aO+3421)
	a = m.M
	l = 0
	goto d
e:
	a6 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[236])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if W == 0 {
		goto x
	}
	a8 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	c = a8
y:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto z
	}
	if 1073741823 < w {
		goto m
	}
	X = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ba = m.G26
	if d == ba {
		goto n
	}
	bb = m.G14
	if d == bb {
		goto n
	}
	bc = m.G5
	if d != bc {
		goto A
	}
n:
	bd = m.G26
	Z = base.B2i32(d == bd)
B:
	if Z == 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		i = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
	i = d
f:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = m.G32
	if bh == bi {
		goto D
	}
	p = c
	ag = b + 60
	n = 0
	ah = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	ai = 0
	f = Fn10734(m, p, ag, ah, ai)
	a = m.M
	if n == ai {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if f != 0 {
		goto F
	}
	g = 369
	goto a
G:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto q
	}
	a3 = m.G20
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, S, a4)
	a = m.M
	if a5 != 0 {
		goto H
	}
	g = 369
	goto a
I:
	if h == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	O = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[234])))
	D = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[235])))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aY, D, aZ)
	a = m.M
	if o == 0 {
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		e = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1
	e = o
	goto e
k:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	d = u
	goto h
l:
	C = 0
	aT = m.G1
	aU = Fn10931(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aT+6902, C)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU < C {
		goto I
	}
	if l2 != 0 {
		d = h
		goto h
	}
	if h != 0 {
		d = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 6902
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107136
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+106516, b+32)
	a = m.M
	goto b
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto l
q:
	T = Fn10749(m, D)
	a = m.M
	if T != 0 {
		e = T
		goto e
	}
	g = 369
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
x:
	a9 = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	c = a9
	goto y
i:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	g = I
	goto a
j:
	aH = 368
	aI = m.G1
	Fn10742(m, aI+33806, aH, aI+3421)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		g = aH
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	aN = 368
	if aM != 0 {
		g = aN
		goto a
	}
	H = f
	I = aN
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
L:
	bm = m.G2
	q = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[226])))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[240])))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[228])))
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[241])))
	br = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[230])))
	y = Fn10942(m, bn, bm+6098, bo, k, bp, bq, br)
	a = m.M
	if y == 0 {
		r = k
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		l = y
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		l = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = y
	goto d
M:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az <= 1073741823 {
		goto N
	}
	g = 369
	goto a
z:
	if w <= 1073741823 {
		goto O
	}
	g = 369
	goto a
A:
	Y = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if Y < 0 {
		goto M
	}
	Z = Y
	goto B
C:
	be = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[237])))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		i = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[237])))
	i = bg
	goto f
D:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
P:
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto u
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	p = F
	ag = b + 56
	n = G
	ah = 2
	goto E
F:
	ap = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[238])))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[239])))
	if aq < 1 {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bj == 28 {
		ar = m.G1
		as = aq + -1
		*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[239]))) = as
		j = *(*int32)(unsafe.Add(a, uint32(ar+1017588+as<<2)+3688))
		*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
		J = 0
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = J
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = J
		*(*int64)(unsafe.Add(a, uint32(j))) = J
		bk = m.Env.PyObject_Init(m, j, x)
		a = m.M
		m.Env.PyObject_GC_Track(m, j)
		a = m.M
		k = j
		goto s
	}
R:
	bl = *(*int32)(unsafe.Add(a, uint32(x)+152))
	at = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if at != 0 {
		k = at
		goto s
	}
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		r = au
		goto j
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	r = aw
	goto j
O:
	ax = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	ay = 369
	if ax == 0 {
		H = e
		I = ay
		goto i
	}
	g = ay
	goto a
N:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	aB = 369
	if aA != 0 {
		g = aB
		goto a
	}
	H = c
	I = aB
	goto i
}
func Fn11062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[242])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 59650
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107136
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+106516, b)
	a = m.M
a:
	aN = m.G1
	Fn10742(m, aN+59622, 957, aN+3421)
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
	Fn10742(m, aO+59622, 965, aO+3421)
	a = m.M
	h = 0
	goto b
z:
	a3 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[243])))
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
	X = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[244])))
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
	m.Env.PyErr_SetString(m, bE, bC+53068)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[245])))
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
	aU = Fn10931(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aT+59650, A)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 59650
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107136
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, r+106516, b+32)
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
	Fn10742(m, aI+59622, E, aI+3421)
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
	Fn10742(m, aH+59622, p, aH+3421)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[243])))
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
	ai = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[246])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[247])))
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
	as = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[243])))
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
	au = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[248])))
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
	m.Env.PyErr_SetString(m, by, bw+53068)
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
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[247])))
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
func Fn12124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aH, b, aI, x, y, C, aJ, aK, i, r, aL, aM, aN, s, D int32
	var e, E, aO, F, aP, G, aQ, t, aR, aS, aT, H, I, aU, g, J int32
	var aV, aW, K, L, N, O, P, aX, u, z, Q, c, aY, R, aZ, S int32
	var a0, a1, h, a2, a3, T, U, V, W, a4, v, A, X, d, a5, a6 int32
	var Y, a7, Z, aa, ab, a8, ac, ad, a9, ba, ae, bb, af, ag, bc, bd int32
	var ah, ai, be, aj, bf, ak, bg, al, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, f, am, an, ao, ap, bs, bt, aq, ar, as, at, au, j int32
	var k, l, n, av, aw, ax, ay, az, aA, aB, aC, o, aD, p, w, aE int32
	var aF, aG, q int32
	var bu int64
	_, _, _ = aN, aT, bp
	B = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	aI = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	if l3 == B {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 18274
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 107136
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+106516, b+16)
	a = m.M
b:
	aG = m.G1
	Fn11799(m, aG+18251, 750, aG+1278)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
n:
	J = 752
	if g != 0 {
		goto A
	}
	O = 0
B:
	P = 0
	j = P
	k = O
	l = P
	n = J
o:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if k == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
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
	if l == 0 {
		o = n
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		o = n
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = n
d:
	aD = m.G1
	Fn11799(m, aD+18251, o, aD+1278)
	a = m.M
	p = 0
C:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		q = p
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		q = p
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
D:
	aU = m.Env.PyObject_GetAttr(m, e, F)
	a = m.M
	g = aU
	goto n
E:
	if i == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
j:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
F:
	aO = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[250])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if G == 0 {
		goto D
	}
	aQ = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	g = aQ
	goto n
l:
	if l2 != 1 {
		goto z
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	e = s
	goto j
m:
	aJ = m.G1
	aK = Fn11985(m, l3, l1+l2<<2, b+72, b+68, l2, x, aJ+18274)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aK < 0 {
		goto E
	}
	if l2 != 0 {
		e = i
		goto j
	}
	if i != 0 {
		e = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 18274
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 107136
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+106516, b+48)
	a = m.M
	goto b
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	goto m
e:
	aY = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[251])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if S == 0 {
		goto I
	}
	a0 = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	h = a0
J:
	if h != 0 {
		goto K
	}
	W = 0
L:
	j = c
	k = W
	l = 0
	n = 753
	goto o
q:
	if 1073741823 < z {
		c = u
		goto e
	}
	Q = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		c = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = u
	goto e
M:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	u = N
	z = aX
	goto q
A:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = m.G27
	if aV != aW {
		goto N
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K <= 1073741823 {
		goto O
	}
	c = g
	goto e
N:
	N = m.Env.PyNumber_Long(m, g)
	a = m.M
	if N != 0 {
		goto M
	}
	O = g
	goto B
O:
	L = K + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	u = g
	z = L
	goto q
I:
	a1 = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	h = a1
	goto J
f:
	a5 = m.G5
	if c == a5 {
		goto P
	}
	a6 = m.G5
	if d == a6 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(Y) {
		goto Q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = a7 * (1 - Y&3)
	if Z != 0 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
	f = d
a:
	if f == 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	aq = m.Env.PyObject_VectorcallMethod(m, bt, b+72, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if aq != 0 {
		p = aq
		goto C
	}
	o = 752
	goto d
w:
	if 1073741823 < A {
		d = v
		goto f
	}
	X = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		d = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = v
	goto f
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	v = V
	A = a4
	goto w
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = m.G27
	if a2 != a3 {
		goto T
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if T <= 1073741823 {
		goto U
	}
	d = h
	goto f
T:
	V = m.Env.PyNumber_Long(m, h)
	a = m.M
	if V != 0 {
		goto S
	}
	W = h
	goto L
U:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	v = h
	A = U
	goto w
r:
	j = c
	k = 0
	l = d
	n = J
	goto o
P:
	bq = m.G5
	br = m.Env.PyNumber_Or(m, bq, d)
	a = m.M
	f = br
	goto a
k:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+48))
	if ah == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+60))
	if ai == 0 {
		goto g
	}
	be = m.G39
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if be != aj {
		f = aj
		goto a
	}
	bf = m.G39
	ak = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ak {
		goto g
	}
	bg = m.G39
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = al
	if al != 0 {
		goto g
	}
	bh = m.G39
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 124
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, bm+106916, b)
	a = m.M
	goto r
x:
	bb = m.G27
	af = *(*int32)(unsafe.Add(a, uint32(bb)+48))
	if af == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+60))
	if ag == 0 {
		goto k
	}
	bc = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	f = bc
	goto a
Q:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ba&1 == 0 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
	f = c
	goto a
R:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ab) {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = a8 * (1 - ab&3)
	if ac != 0 {
		goto V
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	f = c
	goto a
V:
	a9 = m.Env.PyLong_FromSsize_t(m, ac|Z)
	a = m.M
	f = a9
	goto a
}
func Fn12129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aL, b, aM, C, D, J, aN, aO, i, s, aP, aQ, aR, t, K int32
	var h, aS, L, aT, N, aU, u, aV, aW, aX, O, P, aY, f, aZ, a0 int32
	var Q, R, S, a1, v, E, T, c, a2, U, a3, V, a4, a5, g, a6 int32
	var a7, W, X, Y, a8, w, F, Z, e, a9, ba, aa, ab, bb, ac, ad int32
	var bc, bd, be, ae, bf, af, ag, bg, bh, ah, ai, bi, aj, bj, ak, bk int32
	var al, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, d, am, an, ao int32
	var ap, aq, bw, bx, l, G, ar, as, at, by, bz, bA, bB, bC, bD, bE int32
	var bF, au, av, bG, n, aw, x, y, H, ax, ay, o, p, z, A, az int32
	var aA, j, aB, aC, aD, q, aE, aF, k, B, aG, aH, aI, r int32
	var bH, bI, bJ, aJ, aK int64
	var bK float64
	_, _, _ = aR, aX, bt
	I = 0
	aL = m.G0
	b = aL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	aM = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	if l3 == I {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 24934
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 107136
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+106516, b+16)
	a = m.M
b:
	aI = m.G1
	Fn11799(m, aI+24911, 771, aI+1278)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
q:
	if f == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a0 = m.G27
	if aZ != a0 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q <= 1073741823 {
		goto B
	}
	c = f
h:
	a2 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[250])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if V == 0 {
		goto C
	}
	a4 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, h, U)
	a = m.M
	g = a4
D:
	if g != 0 {
		goto E
	}
	z = 0
	A = c
F:
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		j = z
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		j = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	j = z
i:
	if j == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	aD = m.G1
	Fn11799(m, aD+24911, 774, aD+1278)
	a = m.M
	k = 0
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if B == 0 {
		r = k
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		r = k
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		r = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	r = k
	goto e
G:
	aY = m.Env.PyObject_GetAttr(m, h, L)
	a = m.M
	f = aY
	goto q
H:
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
k:
	aS = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[253])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if N == 0 {
		goto G
	}
	aU = m.T0[N].(func(*base.Module, int32, int32) int32)(m, h, L)
	a = m.M
	f = aU
	goto q
o:
	if l2 != 1 {
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	h = t
	goto k
p:
	aN = m.G1
	aO = Fn11985(m, l3, l1+l2<<2, b+80, b+92, l2, C, aN+24934)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aO < 0 {
		goto H
	}
	if l2 != 0 {
		h = i
		goto k
	}
	if i != 0 {
		h = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 24934
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 107136
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106516, b+48)
	a = m.M
	goto b
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	goto p
l:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		k = q
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		k = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = q
	goto j
c:
	if p == 0 {
		j = o
		goto i
	}
	z = o
	A = p
	goto F
r:
	H = 0
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		o = H
		p = x
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		o = H
		p = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	o = H
	p = x
	goto c
s:
	x = 0
	y = aw
	goto r
t:
	if 1073741823 < E {
		c = v
		goto h
	}
	T = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		c = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = v
	goto h
A:
	S = m.Env.PyNumber_Long(m, f)
	a = m.M
	if S == 0 {
		aw = f
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	v = S
	E = a1
	goto t
B:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	v = f
	E = R
	goto t
C:
	a5 = m.Env.PyObject_GetAttr(m, h, U)
	a = m.M
	g = a5
	goto D
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = m.G27
	if a6 != a7 {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if W <= 1073741823 {
		goto L
	}
	e = g
m:
	a9 = m.G5
	if c == a9 {
		goto M
	}
	ba = m.G5
	if e == ba {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aa) {
		goto N
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ab) {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = bb * (1 - ab&3)
	if ac != 0 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	d = c
a:
	if d == 0 {
		o = e
		p = c
		goto c
	}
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
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G27
	bx = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[254])))
	if aq != bw {
		goto P
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G&1 == 0 {
		goto Q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		q = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ar + 1
	q = l
	goto l
x:
	if 1073741823 < F {
		e = w
		goto m
	}
	Z = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		e = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = w
	goto m
K:
	Y = m.Env.PyNumber_Long(m, g)
	a = m.M
	if Y == 0 {
		x = c
		y = g
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	w = Y
	F = a8
	goto x
L:
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	w = g
	F = X
	goto x
M:
	bu = m.G5
	bv = m.Env.PyNumber_Subtract(m, bu, e)
	a = m.M
	d = bv
	goto a
n:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+48))
	if ah == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if ai == 0 {
		goto g
	}
	bi = m.G39
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if bi != aj {
		d = aj
		goto a
	}
	bj = m.G39
	ak = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ak {
		goto g
	}
	bk = m.G39
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = al
	if al != 0 {
		goto g
	}
	bl = m.G39
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 45
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+106916, b)
	a = m.M
	o = e
	p = c
	goto c
u:
	bf = m.G27
	af = *(*int32)(unsafe.Add(a, uint32(bf)+48))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ag == 0 {
		goto n
	}
	bg = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	d = bg
	goto a
N:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if be&1 == 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
	d = c
	goto a
O:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = m.Env.PyLong_FromSsize_t(m, bc*(1-aa&3)-ac)
	a = m.M
	d = bd
	goto a
d:
	if n != 0 {
		q = n
		goto l
	}
	aw = d
	goto s
R:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if as != 0 {
		goto S
	}
	av = au
T:
	bG = m.Env.PyLong_FromLong(m, av+1)
	a = m.M
	n = bG
	goto d
P:
	bD = m.G25
	if aq != bD {
		goto U
	}
	bK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bE = m.Env.PyFloat_FromDouble(m, base.F64_add(bK, float64(1)))
	a = m.M
	n = bE
	goto d
Q:
	as = G & 2
	at = int32(uint32(G) >> 3)
	if at == 1 {
		goto R
	}
	if at != 2 {
		goto V
	}
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	aJ = bI<<30 | bJ
	if as != 0 {
		goto W
	}
	aK = aJ
X:
	by = m.Env.PyLong_FromLongLong(m, aK+1)
	a = m.M
	n = by
	goto d
V:
	bz = m.G27
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+48))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	n = bC
	goto d
W:
	aK = 0 - aJ
	goto X
U:
	bF = m.Env.PyNumber_Add(m, d, l)
	a = m.M
	n = bF
	goto d
S:
	av = 0 - au
	goto T
}
func Fn12214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aG, b, aH, y, z, F, aI, aJ, j, t, aK, aL, aM, u, G int32
	var c, aN, H, aO, I, aP, v, aQ, aR, aS, J, K, aT, n, aU, k int32
	var aV, aW, aX, L, N, O, w, A, aY, aZ, a0, P, Q, a1, a2, d int32
	var R, S, T, U, B, a3, a4, V, W, C, X, Y, Z, aa, D, a5 int32
	var a6, ab, ac, ad, ae, h, a7, af, a8, ag, a9, ba, e, bb, bc, bd int32
	var be, ah, ai, aj, ak, bf, bg, f, bh, al, bi, am, bj, bk, g, an int32
	var ao, ap, aq, ar, as, at, au, av, l, aw, ax, q, r, ay, o, p int32
	var az, aA, aB, aC, i, x, aD, aE, aF, s int32
	var bl int64
	_, _ = aM, aS
	E = 0
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aH = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == E {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 89682
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107136
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, v+106516, b)
	a = m.M
a:
	aF = m.G1
	Fn11799(m, aF+89060, 1998, aF+1278)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
k:
	if n == 0 {
		goto y
	}
	aU = m.G5
	if n != aU {
		goto z
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto A
	}
	aV = m.G1
	aW = m.G6
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+52915)
	a = m.M
	q = 2001
	r = 0
e:
	ay = m.G1
	Fn11799(m, ay+89060, q, ay+1278)
	a = m.M
	o = r
	p = 0
l:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if o == 0 {
		i = p
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		i = p
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = p
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = i
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		s = i
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		s = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = i
	goto d
B:
	aT = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	n = aT
	goto k
C:
	if j == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
g:
	aN = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[255])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if I == 0 {
		goto B
	}
	aP = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	n = aP
	goto k
i:
	if l2 != 1 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	c = u
	goto g
j:
	aI = m.G1
	aJ = Fn11985(m, l3, l1+l2<<2, b+64, b+60, l2, y, aI+89682)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ < 0 {
		goto C
	}
	if l2 != 0 {
		c = j
		goto g
	}
	if j != 0 {
		c = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 89682
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107136
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, t+106516, b+32)
	a = m.M
	goto a
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto j
n:
	o = h
	p = h
	goto l
o:
	a7 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[257])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ag == 0 {
		goto F
	}
	a9 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	e = a9
G:
	if e == 0 {
		goto b
	}
	bb = m.G26
	if e == bb {
		goto p
	}
	bc = m.G14
	if e == bc {
		goto p
	}
	bd = m.G5
	if e != bd {
		goto H
	}
p:
	be = m.G26
	ai = base.B2i32(e == be)
I:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if ai == 0 {
		goto J
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[258])))
	f = m.Env.PyNumber_Add(m, h, bg)
	a = m.M
	if f == 0 {
		goto b
	}
	bh = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[257])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if am == 0 {
		goto K
	}
	bj = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	g = bj
L:
	if g == 0 {
		l = f
		goto c
	}
	an = 0
	ao = Fn12027(m, f, g, an)
	a = m.M
	if ao == an {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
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
	o = h
	p = ao
	goto l
y:
	ae = m.G1
	Fn11799(m, ae+89060, 1999, ae+1278)
	a = m.M
	i = 0
	goto f
z:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
N:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483647), D)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if ab != 0 {
		h = ab
		goto o
	}
	q = 2003
	r = D
	goto e
A:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	N = b + 68
	O = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[259])))
	A = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[260])))
	if A != aY {
		goto P
	}
	P = 24
Q:
	Q = *(*int32)(unsafe.Add(a, uint32(w+P)))
	if Q == 0 {
		goto u
	}
	a1 = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, N, -2147483646, 0)
	a = m.M
	d = a1
R:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto v
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	T = 2001
	if d != 0 {
		goto S
	}
	q = T
	r = 0
	goto e
u:
	a2 = m.Env.PyObject_VectorcallDict(m, w, N, int32(-2147483646), int32(0))
	a = m.M
	d = a2
	goto R
P:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+85)))
	if aZ&8 == 0 {
		goto u
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	P = a0
	goto Q
S:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
T:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	V = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483647), B)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto h
	}
	C = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		Y = C
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto h
	}
	Y = X
U:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if V == 0 {
		q = T
		r = B
		goto e
	}
	h = V
	goto o
F:
	ba = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	e = ba
	goto G
b:
	q = 2004
	r = h
	goto e
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
H:
	ah = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ah < 0 {
		l = e
		goto c
	}
	ai = ah
	goto I
M:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		l = f
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		l = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = f
	goto c
J:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = at + 1
	goto n
K:
	bk = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	g = bk
	goto L
}
func Fn12371(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G67
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G67
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
