//go:build !arm64 && !amd64

package p119

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p118"
	"unsafe"
)

func Fn491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aW, b, d, Q, aX, v, R, D, S, E, T, aY, aZ, F, U int32
	var G, V, w, a0, a1, a2, a3, a4, W, H, I, X, a5, Y, Z, J int32
	var i, j, a6, a7, a8, a9, aa, ba, e, c, ab, o, bb, bc, K, L int32
	var ac, ad, ae, af, ag, p, k, ah, f, ai, aj, ak, al, am, an, l int32
	var ao, ap, aq, bd, N, be, q, ar, as, bf, bg, bh, at, au, av, aw int32
	var ax, ay, az, n, x, bi, O, aA, bj, bk, aB, aC, aD, aE, aF, aG int32
	var bl, r, s, aH, P, aI, h, g, aJ, aK, y, aL, aM, aN, aO, t int32
	var z, bm, bn, bo, A, aP, aQ, B, aR, aS, aT, aU, aV, u int32
	var bp int64
	_, _ = a2, bo
	C = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == C {
		u = C
		goto d
	}
	Q = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	bp = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 47373
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 29282
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+107279, b)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aV = m.G1
	Fn277(m, aV+47369, 722, aV+2009)
	a = m.M
	u = C
d:
	m.G0 = b + 80
	return u
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 47373
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 29282
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+107279, b+32)
	a = m.M
	goto e
A:
	t = i + 2
	goto a
B:
	t = i + 3
	goto a
g:
	ba = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ba == c {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
D:
	o = m.Env.PyDict_Copy(m, d)
	a = m.M
	if o == 0 {
		goto E
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G32
	if bb == bc {
		goto F
	}
	ag = b + 60
	p = c
	k = 0
	ah = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	f = m.Env.PyObject_VectorcallDict(m, p, ag, ah, o)
	a = m.M
	if k == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if f != 0 {
		goto H
	}
	P = 731
r:
	aI = m.G1
	Fn277(m, aI+47369, P, aI+2009)
	a = m.M
	h = 0
	g = e
b:
	if g == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aN {
		u = h
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		u = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = h
	goto d
s:
	W = (2 - l2) & 3
	if W == 0 {
		J = l2
		goto I
	}
	H = l2
	I = b + 72 + l2<<2
	X = W
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a5 == 0 {
		t = H
		goto a
	}
	Y = H + 1
	Z = X + -1
	if Z != 0 {
		H = Y
		I = I + 4
		X = Z
		goto J
	}
	J = Y
I:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = J
	j = b + 72 + J<<2
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6 == 0 {
		t = i
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a7 != 0 {
		goto L
	}
	t = i + 1
	goto a
x:
	a3 = m.G1
	a4 = Fn411(m, l3, R, b+56, d, b+72, l2, v, a3+47373, 1)
	a = m.M
	if a4 < 0 {
		goto e
	}
	goto s
m:
	if l2 != 2 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto g
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	aY = m.G1
	aZ = Fn411(m, l3, R, b+56, d, b+72, l2, v, aY+47373, 1)
	a = m.M
	if aZ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto n
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a8 == 0 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a9 == 0 {
		goto B
	}
	aa = i + 4
	if aa != 2 {
		i = aa
		j = j + 16
		goto K
	}
	goto g
c:
	aH = m.G1
	Fn277(m, aH+47369, r, aH+2009)
	a = m.M
	h = 0
	g = s
	goto b
t:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r = aF
	s = bl
	goto c
l:
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if x == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	bi = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[2])))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		aB = O
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[2])))
	aB = bk
R:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aB
	h = x
	g = e
	goto b
u:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		h = l
		g = e
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		h = l
		g = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = l
	g = e
	goto b
S:
	ax = m.G1
	Fn277(m, ax+47369, 732, ax+2009)
	a = m.M
	goto u
E:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au <= 1073741823 {
		goto T
	}
	r = 731
	s = e
	goto c
C:
	aq = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[3])))
	N = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[4])))
	be = *(*int32)(unsafe.Add(a, uint32(N)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bd, N, be)
	a = m.M
	if q == 0 {
		goto U
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		n = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ar + 1
	n = q
	goto l
F:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
V:
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
W:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ag = b + 56
	p = K
	k = L
	ah = 2
	goto G
H:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		goto S
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
X:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = f
	goto u
U:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto w
	}
	bf = m.G20
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, as, bg)
	a = m.M
	if bh != 0 {
		goto Z
	}
	P = 734
	goto r
w:
	at = Fn278(m, N)
	a = m.M
	if at != 0 {
		n = at
		goto l
	}
	P = 734
	goto r
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
T:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	aw = 731
	if av != 0 {
		r = aw
		s = e
		goto c
	}
	aF = aw
	aG = c
	goto t
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(aC <= 1073741823) {
		r = 734
		s = e
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	aE = 734
	if aD != 0 {
		r = aE
		s = e
		goto c
	}
	aF = aE
	aG = n
	goto t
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
	bD = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[5])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 81003
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 107899
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+107279, b+16)
	a = m.M
b:
	aN = m.G1
	Fn619(m, aN+80982, 141, aN+2155)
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
	Fn619(m, aI+80982, I, aI+2155)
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
	Fn619(m, aD+80982, 144, aD+2155)
	a = m.M
	k = r
	l = 0
	goto d
p:
	h = 0
	goto c
q:
	aC = m.G1
	Fn619(m, aC+80982, 142, aC+2155)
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
	Fn619(m, V+80982, 142, V+2155)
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
	aR = Fn705(m, l3, l1+l2<<2, b+80, b+88, l2, B, aQ+81003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 81003
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 107899
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+107279, b+48)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[6])))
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
	G = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[6])))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= ae {
		c = G
		goto s
	}
	ah = G
	ai = ae
	aj = ad + 916780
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
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[6])))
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
	H = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[7])))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		c = H
		goto s
	}
	ah = H
	ai = ag
	aj = af + 916772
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
	bz = m.Env.PyErr_Format(m, by, bw+107679, b)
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
func Fn1152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aV, b, aW, G, H, R, I, aX, aY, o, y, aZ, a0, a1, z int32
	var S, c, a2, J, T, a3, a4, e, a5, a6, a7, a8, A, a9, ba, bb int32
	var U, V, W, X, Y, Z, B, K, h, bc, bd, be, bf, aa, ab, ac int32
	var ad, r, s, ae, af, ag, bg, L, bh, w, ah, ai, bi, bj, bk, aj int32
	var p, ak, al, am, an, ao, ap, t, f, aq, ar, as, at, N, q, au int32
	var av, aw, ax, bl, bm, bn, bo, bp, bq, br, u, ay, az, aA, bs, aB int32
	var aC, aD, aE, i, bt, bu, bv, bw, aF, aG, aH, aI, aJ, bx, by, aK int32
	var bz, aL, bA, bB, bC, bD, v, aM, aN, g, aO, aP, aQ, C, D, d int32
	var j, k, l, aR, bE, O, P, E, aS, n, F, aT, aU, x int32
	var bF int64
	_, _, _ = a1, bb, bp
	Q = 0
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	aW = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	if l3 == Q {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto b
	}
	if G == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A + 15757
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 107899
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, A+107279, b+16)
	a = m.M
b:
	Y = m.G1
	Fn780(m, Y+15730, 2836, Y+2244)
	a = m.M
	x = 0
e:
	m.G0 = b + 96
	return x
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		x = n
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		x = n
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	if aU != 0 {
		x = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = n
	goto e
j:
	if 1073741823 < O {
		n = E
		goto d
	}
	aS = O + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aS
	if aS != 0 {
		n = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	n = E
	goto d
a:
	Fn746(m, j)
	a = m.M
	Fn746(m, k)
	a = m.M
	aR = m.G1
	Fn780(m, aR+15730, l, aR+2244)
	a = m.M
	if d != 0 {
		goto F
	}
	n = 0
	goto d
k:
	d = e
	j = 0
	k = K
	l = B
	goto a
f:
	d = e
	j = C
	k = 0
	l = D
	goto a
l:
	if Z != 0 {
		goto G
	}
	g = e
c:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if aO <= 1073741823 {
		goto H
	}
	n = g
	goto d
I:
	W = 0
	X = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if W <= X {
		Z = X
		goto l
	}
	C = W
	D = 2838
	goto f
J:
	if o == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
g:
	a2 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[9])))
	T = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < T {
		e = J
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = T + 1
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[9])))
	e = a4
K:
	a5 = m.G26
	if c == a5 {
		goto m
	}
	a6 = m.G14
	if c == a6 {
		goto m
	}
	a7 = m.G5
	if c != a7 {
		goto I
	}
m:
	a8 = m.G26
	Z = base.B2i32(c == a8)
	goto l
h:
	if l2 != 1 {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	c = z
	goto g
i:
	I = 0
	aX = m.G1
	aY = Fn927(m, l3, l1+l2<<2, b+80, I, b+92, l2, G, aX+15757, I)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aY < I {
		goto J
	}
	if l2 != 0 {
		c = o
		goto g
	}
	if o != 0 {
		c = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 15757
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 107899
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+107279, b+48)
	a = m.M
	goto b
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	goto i
n:
	d = e
	j = aQ
	k = s
	l = B
	goto a
o:
	aQ = 0
	goto n
p:
	d = f
	j = 0
	k = q
	l = N
	goto a
G:
	B = 2838
	K = 0
	h = Fn948(m, c, -1, 1)
	a = m.M
	if h == K {
		goto k
	}
	bc = m.G26
	if h == bc {
		goto q
	}
	bd = m.G14
	if h == bd {
		goto q
	}
	be = m.G5
	if h != be {
		goto N
	}
q:
	bf = m.G26
	ab = base.B2i32(h == bf)
O:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if ab != 0 {
		goto P
	}
	g = e
	goto c
N:
	aa = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aa < 0 {
		C = h
		D = B
		goto f
	}
	ab = aa
	goto O
P:
	r = Fn948(m, c, -1, 1)
	a = m.M
	if r == 0 {
		goto k
	}
	s = Fn948(m, r, -1, 1)
	a = m.M
	if s == 0 {
		d = e
		j = r
		k = K
		l = B
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	ag = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[10])))
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[11])))
	bh = *(*int32)(unsafe.Add(a, uint32(L)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bg, L, bh)
	a = m.M
	if w == 0 {
		goto Q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		p = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ah + 1
	p = w
t:
	ak = m.Env.PySequence_Contains(m, p, s)
	a = m.M
	if ak < 0 {
		aQ = p
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if ak == 1 {
		goto R
	}
	g = e
	goto c
Q:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto S
	}
	bi = m.G20
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ai, bj)
	a = m.M
	if bk == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	aj = Fn783(m, L)
	a = m.M
	if aj == 0 {
		goto o
	}
	p = aj
	goto t
R:
	ap = 2839
	t = Fn948(m, c, -1, 1)
	a = m.M
	if t == 0 {
		C = 0
		D = ap
		goto f
	}
	f = Fn948(m, t, -1, 1)
	a = m.M
	if f == 0 {
		C = t
		D = ap
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	N = 2840
	q = Fn948(m, c, -1, 1)
	a = m.M
	if q == 0 {
		au = 0
		d = f
		j = au
		k = au
		l = N
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+56))
	if aw == 0 {
		goto T
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax != 0 {
		goto U
	}
T:
	bl = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	bm = m.G1
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, bm+72199, b)
	a = m.M
	goto p
U:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[12])))
	u = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, q, br)
	a = m.M
	if u == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aA = 0
	bs = Fn1016(m, c, -1, u, 1)
	a = m.M
	if bs < aA {
		d = f
		j = u
		k = aA
		l = N
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	aD = 2842
	aE = 0
	i = Fn948(m, c, -1, 1)
	a = m.M
	if i == 0 {
		d = f
		j = aE
		k = 0
		l = aD
		goto a
	}
	bt = m.G26
	if i == bt {
		goto A
	}
	bu = m.G14
	if i == bu {
		goto A
	}
	bv = m.G5
	if i != bv {
		goto V
	}
A:
	bw = m.G26
	aH = base.B2i32(i == bw)
W:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if aH != 0 {
		g = f
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G11
	if bx != by {
		goto X
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aK <= bz>>1 {
		goto Y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+aL<<2)))
	v = bB
C:
	if v != 0 {
		goto Z
	}
	d = f
	j = aE
	k = 0
	l = 2843
	goto a
V:
	aF = 0
	aG = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aF <= aG {
		aH = aG
		goto W
	}
	d = f
	j = i
	k = aF
	l = aD
	goto a
X:
	bD = Fn1018(m, c)
	a = m.M
	v = bD
	goto C
Y:
	bC = Fn1017(m, c)
	a = m.M
	v = bC
	goto C
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		g = f
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		g = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = f
	goto c
H:
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	O = aP
	P = g
	E = g
	goto j
F:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	O = bE
	P = d
	E = 0
	goto j
}
func Fn1280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ae, b, af, q, r, z, ag, ah, f, k, ai, aj, ak, l, A int32
	var s, B, al, t, am, h, C, n, an, ao, ap, D, E, F, aq, ar int32
	var as, G, d, at, au, u, v, H, I, J, K, g, i, L, N, c int32
	var O, P, Q, R, w, av, S, T, aw, ax, ay, az, aA, U, V, W int32
	var aB, aC, X, Y, Z, aD, x, o, aa, e, p, ab, ac, ad, j int32
	var aE int64
	_, _, _ = ak, ap, aA
	y = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	af = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	if l3 == y {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 64408
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 107899
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+107279, b+16)
	a = m.M
a:
	ad = m.G1
	Fn1193(m, ad+64391, 183, ad+2429)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == 0 {
		j = e
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		j = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = e
	goto c
j:
	if 1073741823 < x {
		e = o
		goto b
	}
	aa = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = o
	goto b
k:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aD
	o = Z
	goto j
l:
	Y = m.G1
	Fn1193(m, Y+64391, 187, Y+2429)
	a = m.M
	Z = 0
	goto k
q:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[16])))
	X = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	if X != 0 {
		Z = X
		goto k
	}
	goto l
d:
	W = m.G1
	Fn1193(m, W+64391, 185, W+2429)
	a = m.M
	e = 0
	goto b
e:
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = m.G32
	if at == au {
		goto r
	}
	g = 0
	i = d
	L = b + 76
	N = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	c = Fn1200(m, i, L, N)
	a = m.M
	if g == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if c == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if av&4 == 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(w)+56))
	if S == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T != 0 {
		goto q
	}
u:
	aw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = m.G1
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, ax+72199, b)
	a = m.M
	goto l
v:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto w
	}
	aq = m.G20
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_GivenExceptionMatches(m, F, ar)
	a = m.M
	if as == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	G = Fn1199(m, t)
	a = m.M
	if G == 0 {
		goto d
	}
	d = G
	goto e
x:
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	B = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	am = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, al, t, am)
	a = m.M
	if h == 0 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	d = h
	goto e
h:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	s = l
	goto g
i:
	ag = m.G1
	ah = Fn1234(m, l3, l1+l2<<2, b+72, b+68, l2, q, ag+64408)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah < 0 {
		goto x
	}
	if l2 != 0 {
		s = f
		goto g
	}
	if f != 0 {
		s = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 64408
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 107899
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, k+107279, b+48)
	a = m.M
	goto a
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	goto i
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
A:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
B:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto n
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	g = v
	i = u
	L = b + 72
	N = 2
	goto s
t:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(U <= 1073741823) {
		e = c
		goto b
	}
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	x = V
	o = c
	goto j
}
func Fn3506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aZ, b, a0, C, D, P, a1, a2, h, v, a3, a4, a5, w, Q int32
	var x, R, a6, E, a7, o, S, y, a8, a9, ba, T, U, V, bb, bc int32
	var bd, W, X, d, i, be, Y, bf, bg, bh, Z, bi, bj, bk, bl, p int32
	var q, aa, ab, F, G, ac, ad, g, j, z, A, e, ae, af, ag, ah int32
	var ai, aj, ak, bm, bn, bo, bp, al, am, an, ao, ap, aq, ar, as, bq int32
	var H, br, r, at, au, bs, bt, bu, av, aw, ax, ay, az, aA, aB, f int32
	var aC, bv, I, bw, s, aD, aE, bx, by, bz, aF, l, bA, bB, J, K int32
	var aG, aH, aI, aJ, aK, t, n, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, L, N, c, aW, k, B, aX, aY, u int32
	var bC int64
	_, _ = a5, ba
	O = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	a0 = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == O {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 74682
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 107899
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, y+107279, b)
	a = m.M
b:
	X = m.G1
	Fn3396(m, X+74659, 58, X+2957)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		u = k
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		u = k
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		u = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = k
	goto c
a:
	aW = m.G1
	Fn3396(m, aW+74659, c, aW+2957)
	a = m.M
	k = 0
	goto d
e:
	i = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if i == 0 {
		goto A
	}
	be = m.G33
	Y = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Y {
		goto B
	}
	bf = m.G33
	*(*int32)(unsafe.Add(a, uint32(bf))) = Y + 1
B:
	bg = m.G33
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bg
	bh = m.G42
	Z = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Z {
		goto C
	}
	bi = m.G42
	*(*int32)(unsafe.Add(a, uint32(bi))) = Z + 1
C:
	bj = m.G42
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G32
	if bk == bl {
		goto D
	}
	g = 0
	j = d
	z = b + 68
	A = -2147483646
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	e = Fn3393(m, j, z, A)
	a = m.M
	if g == 0 {
		goto g
	}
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
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ak = 59
	if e == 0 {
		c = ak
		goto a
	}
	bm = m.G26
	if e == bm {
		goto p
	}
	bn = m.G14
	if e == bn {
		goto p
	}
	bo = m.G5
	if e != bo {
		goto E
	}
p:
	bp = m.G26
	am = base.B2i32(e == bp)
F:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if am == 0 {
		goto G
	}
	ap = m.G14
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		k = ap
		goto d
	}
	ar = m.G14
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	k = ar
	goto d
H:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto r
	}
	bb = m.G20
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, V, bc)
	a = m.M
	if bd != 0 {
		goto I
	}
	c = 59
	goto a
J:
	if h == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	R = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[18])))
	E = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[19])))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a6, E, a7)
	a = m.M
	if o == 0 {
		goto H
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		d = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
	d = o
	goto e
l:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	x = w
	goto h
m:
	a1 = m.G1
	a2 = Fn3498(m, l3, l1+l2<<2, b+64, b+60, l2, C, a1+74682)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a2 < 0 {
		goto J
	}
	if l2 != 0 {
		x = h
		goto h
	}
	if h != 0 {
		x = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 74682
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 107899
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, v+107279, b+32)
	a = m.M
	goto b
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto m
r:
	W = Fn3399(m, E)
	a = m.M
	if W != 0 {
		d = W
		goto e
	}
	c = 59
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
i:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c = L
	goto a
j:
	aC = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[18])))
	I = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[20])))
	bw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bv, I, bw)
	a = m.M
	if s == 0 {
		goto M
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		l = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aD + 1
	l = s
s:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bB = m.G32
	if bA == bB {
		goto N
	}
	aK = b + 68
	t = f
	n = 0
	aL = -2147483646
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aM = Fn3393(m, t, aK, aL)
	a = m.M
	if n == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if aM != 0 {
		k = aM
		goto d
	}
	c = 61
	goto a
A:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az <= 1073741823 {
		goto P
	}
	c = 59
	goto a
D:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ab + 1
R:
	F = 3
	G = b + 64
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		g = q
		j = p
		z = G
		A = F
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		g = q
		j = p
		z = G
		A = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = q
	j = p
	z = G
	A = F
	goto f
S:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		c = ak
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	ay = 59
	if ax == 0 {
		L = ay
		N = e
		goto i
	}
	c = ay
	goto a
E:
	al = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if al < 0 {
		goto S
	}
	am = al
	goto F
G:
	as = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[18])))
	H = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[19])))
	br = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bq, H, br)
	a = m.M
	if r == 0 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		f = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
	f = r
	goto j
T:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto v
	}
	bs = m.G20
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, au, bt)
	a = m.M
	if bu != 0 {
		goto U
	}
	c = 61
	goto a
v:
	av = Fn3399(m, H)
	a = m.M
	if av != 0 {
		f = av
		goto j
	}
	c = 61
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
P:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	aB = 59
	if aA == 0 {
		L = aB
		N = d
		goto i
	}
	c = aB
	goto a
w:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if aT <= 1073741823 {
		goto V
	}
	c = 61
	goto a
M:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto W
	}
	bx = m.G20
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, aE, by)
	a = m.M
	if bz == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aF = Fn3399(m, I)
	a = m.M
	if aF == 0 {
		goto w
	}
	l = aF
	goto s
N:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aG {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aG + 1
X:
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aH + 1
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aK = b + 64
	t = J
	n = K
	aL = 3
	goto O
V:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	aV = 61
	if aU != 0 {
		c = aV
		goto a
	}
	L = aV
	N = f
	goto i
}
func Fn3676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, bc, b, u, bd, R, e, S, be, bf, bg, bh, T, bi, bj, bk int32
	var U, bl, bm, V, bn, W, X, Y, Z, n, aa, bo, bp, E, F, ab int32
	var ac, bq, z, A, B, G, H, c, ad, ae, x, I, br, C, bs, af int32
	var ag, ah, ai, bt, J, bu, y, aj, ak, bv, bw, bx, al, d, by, am int32
	var K, bz, an, bA, bB, g, ao, bC, bD, ap, bE, bF, bG, bH, bI, L int32
	var N, aq, ar, as, at, v, o, au, av, bJ, bK, bL, p, aw, bM, ax int32
	var ay, az, aA, aB, aC, aD, aE, f, O, aF, aG, aH, bN, bO, bP, bQ int32
	var aI, aJ, aK, bR, aL, bS, aM, bT, aN, bU, bV, aO, aP, aQ, aR, bW int32
	var aS, bX, aT, bY, aU, bZ, b0, aV, h, i, j, k, aW, aX, aY, aZ int32
	var a0, a1, q, r, s, t, D, a2, a3, a4, a5, a6, a7, a8, a9, w int32
	var P, b1, ba, l, bb int32
	_, _, _ = bg, bk, bG
	Q = 0
	bc = m.G0
	b = bc - 64
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bd != 0 {
		bb = Q
		goto w
	}
	if l2 != 0 {
		goto x
	}
	aY = 260
y:
	aZ = aY
	a0 = 0
z:
	a1 = 0
	q = a1
	r = aZ
	s = a0
	t = a1
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	if s == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	if q == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if t == 0 {
		w = r
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a8 {
		w = r
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		w = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	w = r
b:
	P = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b1 == P {
		l = P
		goto a
	}
	ba = m.G1
	Fn3678(m)
	a = m.M
	Fn3552(m, ba+37302, w, ba+3459)
	a = m.M
	l = P
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3565(m, l0)
	a = m.M
	bb = l
w:
	m.G0 = b + 64
	return bb
x:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	e = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if e == 0 {
		S = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = S + 99089
		be = m.G43
		bf = *(*int32)(unsafe.Add(a, uint32(be)))
		bg = m.Env.PyErr_Format(m, bf, S+10711, b)
		a = m.M
		aZ = 263
		a0 = R
		goto z
	}
	bh = m.G5
	if e == bh {
		T = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 24194
		bi = m.G4
		bj = *(*int32)(unsafe.Add(a, uint32(bi)))
		bk = m.Env.PyErr_Format(m, bj, T+107539, b+16)
		a = m.M
		aY = 263
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = m.G9
	bm = m.G1
	if U == bl {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[21])))
	bn = m.G10
	if U != bn {
		goto B
	}
A:
	W = m.Env.PyDict_Size(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		B = e
		G = W
		H = 1
		goto k
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = X + Y
	B = e
	G = W
	H = Y
k:
	if B != 0 {
		c = B
		ad = G
		ae = H
		goto l
	}
	w = 263
	goto b
l:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
C:
	I = 0
	br = Fn3677(m, c, ad, b+60, I, b+56, ae)
	a = m.M
	switch br + 1 {
	case 0:
		h = I
		i = 263
		j = x
		k = I
		goto c
	case 1:
		goto D
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bs
	if C == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[22])))
	J = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[23])))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bt, J, bu)
	a = m.M
	if y == ah {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aj {
		d = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aj + 1
	d = y
m:
	by = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[24])))
	K = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if an == 0 {
		goto F
	}
	bA = m.T0[an].(func(*base.Module, int32, int32) int32)(m, K, am)
	a = m.M
	g = bA
G:
	ao = 261
	if g != 0 {
		goto H
	}
	h = d
	i = ao
	j = x
	k = 0
c:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		q = h
		r = i
		s = j
		t = k
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		q = h
		r = i
		s = j
		t = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = h
	r = i
	s = j
	t = k
	goto e
n:
	c = n
	ad = 0
	ae = Z
	goto l
B:
	if V == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	Z = 0
	n = m.Env.PyObject_VectorcallMethod(m, V, b+44, int32(-2147483647), Z)
	a = m.M
	if n != 0 {
		goto J
	}
	w = 263
	goto b
d:
	B = z
	G = A
	H = 0
	goto k
I:
	bq = m.Env.PyObject_GetIter(m, e)
	a = m.M
	z = bq
	A = 0
	goto d
J:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bo = m.G13
	if aa == bo {
		goto n
	}
	bp = m.G11
	if aa == bp {
		goto n
	}
	E = m.Env.PyObject_GetIter(m, n)
	a = m.M
	F = 0
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		z = E
		A = F
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		z = E
		A = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	z = E
	A = F
	goto d
o:
	aV = 0
	h = aV
	i = 260
	j = x
	k = aV
	goto c
K:
	bW = m.G26
	aS = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aS {
		goto L
	}
	bX = m.G26
	*(*int32)(unsafe.Add(a, uint32(bX))) = aS + 1
L:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	bY = m.G26
	if 1073741823 < aT {
		l = bY
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	bZ = m.G26
	if aU != 0 {
		l = bZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b0 = m.G26
	l = b0
	goto a
p:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	if aO == aR {
		goto C
	}
	goto K
D:
	bR = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aL {
		goto M
	}
	bS = m.G14
	*(*int32)(unsafe.Add(a, uint32(bS))) = aL + 1
M:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = m.G14
	if 1073741823 < aM {
		l = bT
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	bU = m.G14
	if aN != 0 {
		l = bU
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bV = m.G14
	l = bV
	goto a
E:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto N
	}
	bv = m.G20
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, ak, bw)
	a = m.M
	if bx == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	al = Fn3555(m, J)
	a = m.M
	if al == 0 {
		goto o
	}
	d = al
	goto m
F:
	bB = m.Env.PyObject_GetAttr(m, K, am)
	a = m.M
	g = bB
	goto G
H:
	bC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if bD == 0 {
		ap = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 22228
		bE = m.G17
		bF = *(*int32)(unsafe.Add(a, uint32(bE)))
		bG = m.Env.PyErr_Format(m, bF, ap+68239, b+32)
		a = m.M
		h = d
		i = ao
		j = x
		k = g
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = m.G32
	if bH == bI {
		goto O
	}
	v = d
	o = 0
	au = -2147483647
	av = b + 48
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK
	bL = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[25])))
	if p != 0 {
		goto Q
	}
	aF = v
	aG = o
	aH = g
R:
	h = aF
	i = 260
	j = aG
	k = aH
	goto c
O:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
S:
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
T:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	v = L
	o = N
	au = 2
	av = b + 44
	goto P
U:
	bN = m.G26
	if f == bN {
		goto s
	}
	bO = m.G14
	if f == bO {
		goto s
	}
	bP = m.G5
	if f != bP {
		goto V
	}
s:
	bQ = m.G26
	aO = base.B2i32(f == bQ)
	goto p
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aw + 1
W:
	bM = m.Env.PyObject_Vectorcall(m, v, av, au, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	if o == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if f != 0 {
		goto U
	}
	O = 0
	aF = O
	aG = O
	aH = O
	goto R
V:
	aI = 0
	aJ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aI <= aJ {
		aO = aJ
		goto p
	}
	aK = 0
	h = aK
	i = 260
	j = aK
	k = aI
	goto c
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
	aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	br = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[27])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 27888
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29282
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+107279, b)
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
	Fn4659(m, aR+27861, 165, aR+1823)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 27888
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 29282
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, z+107279, b+32)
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
	X = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[28])))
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
	Fn4659(m, aI+27861, o, aI+1823)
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
	a0 = Fn4926(m, l3, N, b+64, b+56, l2, u, aZ+27888)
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
	aV = Fn4926(m, l3, N, b+64, b+56, l2, u, aU+27888)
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
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[29])))
	J = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[30])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[31])))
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
	an = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[32])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[32])))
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
	bD = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 56470
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 107899
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, C+107279, b)
	a = m.M
b:
	aZ = m.G1
	Fn5720(m, aZ+56448, 535, aZ+1906)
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
	Fn5720(m, aW+56448, g, aW+1906)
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
	S = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[34])))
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
	a3 = Fn5817(m, l3, l1+l2<<2, b+64, b+60, l2, E, a2+56470)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 56470
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 107899
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, A+107279, b+32)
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
	be = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[35])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[36])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[37])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[35])))
	H = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[38])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[35])))
	I = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[36])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[39])))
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
func Fn5948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, B, a5, C, D, T, a6, a7, h, a8, U, a9, V, E, W int32
	var ba, X, bb, Y, F, Z, bc, aa, bd, ab, G, ac, be, ad, bf, ae int32
	var H, af, I, ag, ah, J, p, bg, ai, bh, bi, bj, q, bk, aj, bl int32
	var K, bm, i, bn, ak, al, bo, bp, bq, am, an, r, ao, ap, s, aq int32
	var ar, t, as, at, au, L, N, O, P, av, br, Q, bs, j, aw, ax int32
	var bt, bu, bv, ay, d, bw, az, bx, aA, by, bz, f, u, aB, bA, bB int32
	var k, l, aC, aD, R, S, aE, aF, c, e, v, w, bC, g, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, n, x, aV int32
	var aW, y, aX, aY, z, aZ, a0, A, a1, a2, o int32
	var a3, bD, bE int64
	_ = bq
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	B = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bD = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bE
	if l3 == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C <= -1 {
		goto b
	}
	if C == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 27929
	bn = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	if -1 < l2 {
		goto z
	}
	ak = i + 8549
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if -1 < l2 {
		goto B
	}
	al = i + 29282
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, i+107279, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if t == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	au = m.G1
	Fn5882(m, au+27905, 2391, au+1538)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
g:
	av = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[43])))
	Q = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[44])))
	bs = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, br, Q, bs)
	a = m.M
	if j == 0 {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		d = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aw + 1
	d = j
q:
	bw = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[45])))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aA == 0 {
		goto E
	}
	by = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	f = by
F:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto G
	}
	if 1073741823 < u {
		goto r
	}
	aB = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bB = m.G32
	if bA == bB {
		goto H
	}
	c = 0
	e = f
	v = b + 48 | 4
	w = -2147483648
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	bC = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[46])))
	if g == 0 {
		goto I
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aG + 1
J:
	aH = m.Env.PyObject_Vectorcall(m, e, v, w, g)
	a = m.M
	if c == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if aH == 0 {
		goto a
	}
	n = aH
K:
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if x == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if y == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if z == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A == 0 {
		o = n
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		o = n
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = n
	goto c
L:
	if h == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
o:
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		goto y
	}
p:
	a6 = m.G1
	a7 = Fn5937(m, l3, l1+l2<<2, b+48, b+32, l2, C, a6+27929)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a7 < 0 {
		goto L
	}
	if h != 0 {
		E = h
		goto O
	}
	a8 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < U {
		goto P
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = U + 1
P:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	E = V
O:
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if W != 0 {
		F = W
		goto Q
	}
	ba = m.G26
	X = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < X {
		goto R
	}
	bb = m.G26
	*(*int32)(unsafe.Add(a, uint32(bb))) = X + 1
R:
	Y = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	F = Y
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Z != 0 {
		G = Z
		goto S
	}
	bc = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < aa {
		goto T
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = aa + 1
T:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	G = ab
S:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ac != 0 {
		L = E
		N = ac
		O = F
		P = G
		goto g
	}
	be = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ad {
		goto U
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ad + 1
U:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	L = E
	N = ae
	O = F
	P = G
	goto g
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	goto p
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	bg = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ai {
		goto W
	}
	bh = m.G26
	*(*int32)(unsafe.Add(a, uint32(bh))) = ai + 1
W:
	bi = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	bj = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(bj)))
	if q < 1073741824 {
		goto X
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
u:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	bm = m.G26
	L = p
	N = K
	O = bm
	P = K
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
	p = J
	goto m
M:
	I = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		p = I
		goto m
	}
	ah = ag
	J = I
	goto v
N:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if af < 1073741824 {
		ah = af
		J = H
		goto v
	}
	p = H
	goto m
X:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	if q == 1073741823 {
		goto u
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = q + 2
	goto u
z:
	ak = i + 7868
	goto A
B:
	al = i + 107899
	goto C
a:
	aU = m.G1
	Fn5882(m, aU+27905, 2514, aU+1538)
	a = m.M
	n = 0
	goto K
D:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto Y
	}
	bt = m.G20
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, ax, bu)
	a = m.M
	if bv == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ay = Fn5889(m, Q)
	a = m.M
	if ay == 0 {
		goto a
	}
	d = ay
	goto q
E:
	bz = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	f = bz
	goto F
w:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto a
G:
	if 1073741823 < u {
		goto a
	}
	aS = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto a
	}
	aT = d
	goto w
H:
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aC + 1
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
aa:
	R = 1
	S = b + 48
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		c = l
		e = k
		v = S
		w = R
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		c = l
		e = k
		v = S
		w = R
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = l
	e = k
	v = S
	w = R
	goto h
I:
	if c == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR == 0 {
		aT = e
		goto w
	}
	goto a
	goto a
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
	bE = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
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
	a0 = Fn6687(m, l3, l1+l2<<2, b+64, h, b+112, h, B, aZ+66220, h)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am + 66220
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, am+97391, b+48)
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
	Fn6255(m, ar+66204, 358, ar+2714)
	a = m.M
	aX = 0
G:
	m.G0 = b + 160
	return aX
E:
	as = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[54])))
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[55])))
	if at < 1 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bx != 68 {
		goto i
	}
	au = m.G1
	av = at + -1
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[55]))) = av
	x = *(*int32)(unsafe.Add(a, uint32(au+965924+av<<2)+uint32(_consts[56])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[57])))
	bC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	bD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[60])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 66220
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 29282
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+107279, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 66220
	bq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, C+97391, b)
	a = m.M
	goto b
j:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	f = aS
	goto a
d:
	aO = m.G1
	Fn6255(m, aO+66204, 358, aO+2714)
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
	aN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	bB = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[62])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 17873
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 29282
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, u+107279, b+16)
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
	Fn6255(m, aL+17857, 983, aL+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 17873
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 29282
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, A+107279, b+48)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[63])))
	N = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[64])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[65])))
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
	Fn6255(m, az+17857, e, az+2714)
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
	aU = Fn6687(m, l3, T, b+80, I, b+72, l2, t, aT+17873, I)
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
	aP = Fn6687(m, l3, T, b+80, F, b+72, l2, t, aO+17873, F)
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
	m.Env.PyErr_SetString(m, be, bc+67955)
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
	m.Env.PyErr_SetString(m, bm, bk+67955)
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
	bw = m.Env.PyErr_Format(m, bv, bt+59551, b)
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
func Fn6865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, a2, d, b, a3, a4, R, a5, a6, a7, n, S, T, a8, a9, g int32
	var U, V, W, ba, bb, X, Y, Z, aa, x, bc, ab, bd, y, z, A int32
	var F, ac, ad, ae, af, G, be, bf, s, c, h, i, bg, bh, ag, bi int32
	var H, ah, I, ai, aj, J, K, ak, al, bj, bk, bl, am, an, ao, ap int32
	var bm, t, aq, B, ar, as, at, bn, L, bo, u, au, av, bp, bq, br int32
	var aw, j, bs, ax, ay, az, o, aA, aB, bt, bu, v, aC, aD, aE, aF int32
	var aG, aH, N, aI, aJ, C, aK, aL, aM, bv, O, bw, w, aN, aO, bx int32
	var by, bz, aP, k, bA, aQ, aR, aS, D, aT, bB, bC, bD, aU, P, aV int32
	var bE, aW, p, q, r, aX, aY, e, f, aZ, a0, l, bF, a1, bG, E int32
	Q = 0
	a2 = m.G0
	d = a2 - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a3 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
		E = Q
	}
g:
	m.G0 = d + 16
	return E
k:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = bG
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto k
b:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bF == 0 {
		goto d
	}
	Fn6696(m, 0)
	a = m.M
	a1 = m.G1
	Fn6255(m, a1+15460, l, a1+2714)
	a = m.M
	goto d
a:
	if f == 0 {
		l = e
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		l = e
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		l = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = e
	goto b
e:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		e = q
		f = r
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		e = q
		f = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = q
	f = r
	goto a
c:
	i = s
D:
	if h != 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = m.G11
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bg != bh {
		goto F
	}
	if ag <= i {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bi+i<<2)))
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if ah < 1073741824 {
		aj = ah
		J = H
		goto l
	}
	K = H
m:
	t = i + 1
	aq = K
G:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	if B == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	at = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[63])))
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[66])))
	bo = *(*int32)(unsafe.Add(a, uint32(L)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bn, L, bo)
	a = m.M
	if u == 0 {
		goto H
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		j = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
	j = u
n:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = m.Env.PyObject_IsInstance(m, bs, j)
	a = m.M
	if ax != -1 {
		goto I
	}
	p = j
	q = 2136
	r = c
	goto e
i:
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = bf
	c = G
	h = be
	goto c
C:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if l2 != 0 {
		G = af
		goto i
	}
	e = 2141
	f = af
	goto a
B:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if l2 != 0 {
		G = ae
		goto i
	}
	e = 2139
	f = ae
	goto a
A:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if l2 != 0 {
		G = ad
		goto i
	}
	e = 2137
	f = ad
	goto a
z:
	a4 = m.G5
	if l2 == a4 {
		goto J
	}
	R = 2134
	if l2 == 0 {
		l = R
		goto b
	}
	a5 = m.G1
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.Env.PyErr_SetString(m, a7, a5+38944)
	a = m.M
	l = R
	goto b
J:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
K:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	g = m.Env.PyObject_VectorcallMethod(m, a9, d+4, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto o
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if g == 0 {
		l = 2135
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ba = m.G11
	if W == ba {
		goto L
	}
	bb = m.G13
	if W != bb {
		goto M
	}
L:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X <= 1073741823 {
		goto N
	}
	s = 0
	c = g
	h = 0
	goto c
p:
	if 1073741823 < F {
		s = y
		c = z
		h = A
		goto c
	}
	ac = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		s = y
		c = z
		h = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = y
	c = z
	h = A
	goto c
M:
	aa = 2135
	x = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if x != 0 {
		goto O
	}
	p = g
	q = aa
	r = 0
	goto e
N:
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	Z = 0
	y = Z
	z = g
	A = Z
	F = Y
	goto p
O:
	bc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bc)+112))
	if ab == 0 {
		p = g
		q = aa
		r = x
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	y = -1
	z = x
	A = ab
	F = bd
	goto p
P:
	aM = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[63])))
	O = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[68])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bv, O, bw)
	a = m.M
	if w == 0 {
		goto Q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		k = w
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aN + 1
	k = w
q:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aQ = m.Env.PyObject_IsInstance(m, bA, k)
	a = m.M
	if aQ != -1 {
		goto R
	}
	p = k
	q = 2138
	r = c
	goto e
S:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
f:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		goto d
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = ap + 1
	goto d
E:
	ak = m.T0[h].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ak != 0 {
		t = i
		aq = ak
		goto G
	}
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto f
	}
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = Fn6292(m, al, bk)
	a = m.M
	if bl != 0 {
		goto T
	}
	e = 2135
	f = c
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
	K = J
	goto m
F:
	if ag <= i {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		K = I
		goto m
	}
	aj = ai
	J = I
	goto l
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
H:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto s
	}
	bp = m.G20
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, av, bq)
	a = m.M
	if br != 0 {
		goto U
	}
	e = 2136
	f = c
	goto a
s:
	aw = Fn6258(m, L)
	a = m.M
	if aw != 0 {
		j = aw
		goto n
	}
	e = 2136
	f = c
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
I:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if ax == 0 {
		goto P
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA + 1
V:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	v = m.Env.PyObject_VectorcallMethod(m, bu, d+4, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	aE = 2137
	if v == 0 {
		e = aE
		f = c
		goto a
	}
	aF = Fn6866(m, l0, v, d+12)
	a = m.M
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
	if aF == 1 {
		goto S
	}
	if aF != 0 {
		e = aE
		f = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	i = t
	goto D
Q:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto x
	}
	bx = m.G20
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, aO, by)
	a = m.M
	if bz != 0 {
		goto W
	}
	e = 2138
	f = c
	goto a
x:
	aP = Fn6258(m, O)
	a = m.M
	if aP != 0 {
		k = aP
		goto q
	}
	e = 2138
	f = c
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
R:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if aQ == 0 {
		goto X
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aT + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bB
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[70])))
	aU = m.Env.PyObject_VectorcallMethod(m, bD, d+4, int32(-2147483646), int32(0))
	a = m.M
	Fn6160(m, D)
	a = m.M
	if aU != 0 {
		goto Z
	}
	e = 2139
	f = c
	goto a
X:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aV {
		aW = P
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aV + 1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = bE
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	E = aW
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	E = aU
	goto g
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
	bQ = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[71])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 67355
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 107899
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, x+107279, b)
	a = m.M
a:
	aJ = m.G1
	Fn7703(m, aJ+67332, 184, aJ+2629)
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
	l = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[73])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[72])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[74])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[75])))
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
	W = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[72])))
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
	aN = Fn7780(m, l3, l1+l2<<2, b+64, b+60, l2, F, aM+67355)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 67355
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107899
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+107279, b+32)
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
	Fn7703(m, aE+67332, r, aE+2629)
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
	aB = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[74])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[76])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[76])))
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
func Fn8486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aX, b, aY, B, C, O, D, aZ, a0, i, w, a1, a2, a3, x int32
	var P, g, h, y, a4, a5, a6, Q, R, S, a7, E, a8, n, T, U int32
	var a9, ba, bb, V, e, bc, W, bd, X, be, bf, c, Y, Z, aa, ab int32
	var ac, bg, F, bh, o, ad, ae, bi, bj, bk, af, d, ag, G, bl, bm int32
	var p, ah, ai, bn, bo, H, I, aj, ak, al, am, q, k, an, ao, ap int32
	var r, aq, ar, as, at, au, av, bp, bq, l, aw, ax, ay, az, aA, aB int32
	var aC, br, bs, bt, aD, aE, aF, z, aG, J, K, L, s, f, t, u int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, j, A int32
	var aV, aW, v int32
	var bu int64
	_, _ = a3, a6
	N = 0
	aX = m.G0
	b = aX - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aY = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == N {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 49851
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 107899
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, y+107279, b)
	a = m.M
a:
	aT = m.G1
	Fn8167(m, aT+49835, 383, aT+1010)
	a = m.M
	v = 0
c:
	m.G0 = b + 64
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == 0 {
		v = j
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		v = j
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		v = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = j
	goto c
b:
	aU = m.G1
	Fn8167(m, aU+49835, 384, aU+1010)
	a = m.M
	j = 0
	goto d
C:
	S = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[78])))
	E = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[79])))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a7, E, a8)
	a = m.M
	if n == 0 {
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		e = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
	e = n
o:
	bc = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[80])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if X == 0 {
		goto E
	}
	be = m.T0[X].(func(*base.Module, int32, int32) int32)(m, e, W)
	a = m.M
	c = be
F:
	if c != 0 {
		goto G
	}
	Y = 0
	J = Y
	K = Y
	L = e
p:
	s = J
	f = K
	t = L
	u = 0
H:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto q
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if u == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	if f == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if t == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if s == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
I:
	if i == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto C
	}
	goto b
m:
	if l2 != 1 {
		goto B
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	g = x
	goto j
n:
	D = 0
	aZ = m.G1
	a0 = Fn8404(m, l3, l1+l2<<2, b+56, D, b+52, l2, B, aZ+49851, D)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 < D {
		goto I
	}
	if l2 != 0 {
		g = i
		goto j
	}
	if i != 0 {
		g = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 49851
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107899
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, w+107279, b+32)
	a = m.M
	goto a
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto n
e:
	aG = 0
	J = aG
	K = z
	L = aG
	goto p
k:
	z = 0
	goto e
D:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto L
	}
	a9 = m.G20
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, U, ba)
	a = m.M
	if bb == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	V = Fn8170(m, E)
	a = m.M
	if V == 0 {
		goto k
	}
	e = V
	goto o
E:
	bf = m.Env.PyObject_GetAttr(m, e, W)
	a = m.M
	c = bf
	goto F
G:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
M:
	ac = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[78])))
	F = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[81])))
	bh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bg, F, bh)
	a = m.M
	if o == 0 {
		goto N
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		d = o
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	d = o
s:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
O:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	p = m.Env.PyObject_VectorcallMethod(m, bm, b+56, int32(-2147483647), G)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if p == 0 {
		J = d
		K = c
		L = G
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G32
	if bn == bo {
		goto P
	}
	q = d
	k = 0
	an = b + 60
	ao = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	ap = 0
	r = Fn8160(m, q, an, ao, ap)
	a = m.M
	if k == ap {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if r == 0 {
		z = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto y
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if l == 0 {
		goto k
	}
	aC = 0
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[82])))
	bt = m.Env.PyDict_SetItem(m, h, bs, l)
	a = m.M
	if aC <= bt {
		goto R
	}
	aD = 0
	s = aC
	f = aD
	t = aD
	u = l
	goto H
N:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto S
	}
	bi = m.G20
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ae, bj)
	a = m.M
	if bk == 0 {
		z = c
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	af = Fn8170(m, F)
	a = m.M
	if af == 0 {
		z = c
		goto e
	}
	d = af
	goto s
P:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
T:
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
U:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto z
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	q = H
	k = I
	an = b + 56
	ao = 2
	goto Q
R:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		j = h
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	j = h
	goto d
}
func Fn8642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bs, t, bt, ab, C, ac, b, c, ad, bu, bv, bw, ae, af, ag, H int32
	var ah, bx, by, I, ai, D, aj, ak, bz, al, J, bA, am, bB, bC, h int32
	var K, u, bD, an, bE, ao, bF, bG, ap, bH, bI, bJ, bK, aq, ar, r int32
	var as, at, bL, au, bM, av, bN, bO, l, aw, ax, bP, ay, bQ, az, bR int32
	var bS, aA, bT, bU, bV, bW, aB, aC, s, aD, aE, bX, L, bY, N, aF int32
	var aG, E, aH, aI, i, j, k, aJ, aK, aL, aM, aN, aO, aP, aQ, v int32
	var bZ, y, O, b0, d, b1, e, b2, b3, b4, b5, aR, b6, aS, P, aT int32
	var Q, R, aU, aV, S, aW, b7, z, aX, T, U, aY, b8, aZ, V, w int32
	var b9, ca, cb, F, W, a0, X, a1, cc, a2, Y, a3, cd, a4, A, Z int32
	var ce, aa, cf, n, a5, a6, cg, a7, f, a8, g, a9, ba, bb, bc, B int32
	var bd, be, bf, bg, o, p, q, bh, bi, bj, bk, bl, bm, bn, ch, ci int32
	var x, cj, ck, bo, bp, bq, G, br int32
	_ = bw
	bs = m.G0
	t = bs - 32
	m.G0 = t
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bt != 0 {
		br = 0
		goto D
	}
	ab = 163
	if l2 == 0 {
		v = ab
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = 0
	b = m.Env.PyList_New(m, ac)
	a = m.M
	if b == ac {
		v = ab
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if c != 0 {
		goto E
	}
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ad + 99089
	bu = m.G43
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, ad+10711, t+16)
	a = m.M
	ae = 0
	i = 164
	j = ae
	k = ae
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	if c == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if j == 0 {
		v = i
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		v = i
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		v = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = i
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bZ == 0 {
		goto F
	}
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if O != 0 {
		goto G
	}
	d = 0
H:
	b1 = m.G15
	e = *(*int32)(unsafe.Add(a, uint32(b1)))
	if d == e {
		n = O
		goto I
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	if -1 < b3 {
		goto k
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if b4&64 == 0 {
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b5)+84))
	if -1 < aR {
		goto t
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if b6&64 == 0 {
		goto t
	}
	aS = 1
	if d == e {
		z = aS
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if P == 0 {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if 1 <= aT {
		goto K
	}
	aX = 0
L:
	aa = aX
u:
	if aa == 0 {
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(y)+88))
	n = cf
I:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = a5
	if n != 0 {
		goto M
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+92))
	cg = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	o = a7
	p = cg
	q = a5
d:
	if p == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if q == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if o == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn + 49557
	ch = m.G6
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	x = m.Env.PyObject_CallFunction(m, ci, bn+29282, t)
	a = m.M
	if x != 0 {
		goto N
	}
	Fn8526(m, n)
	a = m.M
g:
	bq = m.G1
	Fn8538(m, bq+37302, v, bq+2696)
	a = m.M
F:
	G = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8548(m, l0)
	a = m.M
	br = G
D:
	m.G0 = t + 32
	return br
E:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
O:
	ag = -1
	H = 0
P:
	ah = ag + 1
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx <= ah {
		goto Q
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(by+H)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
R:
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = I
	if D == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	bz = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[84])))
	J = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if am == 0 {
		goto S
	}
	bB = m.T0[am].(func(*base.Module, int32, int32) int32)(m, J, al)
	a = m.M
	h = bB
T:
	K = 0
	u = 163
	if h != 0 {
		goto U
	}
	i = u
	j = 0
	k = K
	goto a
q:
	i = u
	j = 0
	k = h
	goto a
h:
	i = u
	j = 0
	k = l
	goto a
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		G = b
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		G = b
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = b
	goto o
S:
	bC = m.Env.PyObject_GetAttr(m, J, al)
	a = m.M
	h = bC
	goto T
U:
	bD = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[85])))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bE)+64))
	if ao == 0 {
		goto V
	}
	bF = m.G1
	bG = m.Env.Py_EnterRecursiveCall(m, bF+14230)
	a = m.M
	if bG != 0 {
		goto q
	}
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, h, an, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ap != 0 {
		r = ap
		goto v
	}
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH != 0 {
		goto q
	}
	bI = m.G1
	bJ = m.G24
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+53532)
	a = m.M
	goto q
v:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	bL = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[84])))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if av == 0 {
		goto W
	}
	bN = m.T0[av].(func(*base.Module, int32, int32) int32)(m, r, au)
	a = m.M
	l = bN
X:
	if l != 0 {
		goto Y
	}
	i = u
	j = r
	k = K
	goto a
V:
	aq = 0
	ar = m.Env.PyObject_Call(m, h, an, aq)
	a = m.M
	if ar != 0 {
		r = ar
		goto v
	}
	i = u
	j = aq
	k = h
	goto a
W:
	bO = m.Env.PyObject_GetAttr(m, r, au)
	a = m.M
	l = bO
	goto X
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	bP = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[86])))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bQ)+64))
	if az == 0 {
		goto Z
	}
	bR = m.G1
	bS = m.Env.Py_EnterRecursiveCall(m, bR+14230)
	a = m.M
	if bS != 0 {
		goto h
	}
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, l, ay, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aA != 0 {
		s = aA
		goto y
	}
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT != 0 {
		goto h
	}
	bU = m.G1
	bV = m.G24
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	m.Env.PyErr_SetString(m, bW, bU+53532)
	a = m.M
	goto h
y:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto z
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bX <= L {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L + 1
	bY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bY+L<<2))) = s
	E = 0
r:
	if E == 0 {
		ag = ah
		H = H + 4
		goto P
	}
	i = u
	j = s
	k = K
	goto a
Z:
	aB = 0
	aC = m.Env.PyObject_Call(m, l, ay, aB)
	a = m.M
	if aC == aB {
		goto h
	}
	s = aC
	goto y
aa:
	N = m.Env.PyList_Append(m, b, s)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		E = N
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		E = N
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	E = N
	goto r
G:
	b0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d = b0
	goto H
k:
	ce = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	aa = ce
	goto u
t:
	if aR&67108864 == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= T {
		goto ab
	}
	Z = 0
A:
	aa = Z
	goto u
c:
	aX = z
	goto L
J:
	S = d
ac:
	if S == 0 {
		goto ad
	}
	aW = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aW != e {
		S = aW
		goto ac
	}
	z = aS
	goto c
K:
	Q = P + 16
	R = aT + -1
ae:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	aV = base.B2i32(aU == e)
	if aU == e {
		z = aV
		goto c
	}
	if R != 0 {
		Q = Q + 4
		R = R + -1
		goto ae
	}
	z = aV
	goto c
ad:
	b7 = m.G23
	z = base.B2i32(e == b7)
	goto c
ab:
	U = e + 16
	aY = T
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if d == b8 {
		goto ag
	}
	aZ = aY + -1
	if aZ != 0 {
		U = U + 4
		aY = aZ
		goto af
	}
	V = 0
ah:
	w = *(*int32)(unsafe.Add(a, uint32(e+16+V<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+84))
	if -1 < ca {
		goto e
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if cb&64 == 0 {
		goto e
	}
	F = 1
	if d == w {
		A = F
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if W == 0 {
		goto ai
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if a0 < 1 {
		goto e
	}
	X = W + 16
	a1 = a0
aj:
	cc = *(*int32)(unsafe.Add(a, uint32(X)))
	if cc == w {
		A = F
		goto f
	}
	a2 = a1 + -1
	if a2 == 0 {
		goto e
	}
	X = X + 4
	a1 = a2
	goto aj
ag:
	Z = 1
	goto A
f:
	Z = A
	goto A
ak:
	A = 0
	goto f
e:
	a4 = V + 1
	if a4 != T {
		V = a4
		goto ah
	}
	goto ak
ai:
	Y = d
al:
	if Y == 0 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+128))
	if a3 != w {
		Y = a3
		goto al
	}
	A = F
	goto f
am:
	cd = m.G23
	if w == cd {
		A = F
		goto f
	}
	goto e
M:
	f = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a8 + 1
an:
	g = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	if g == 0 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a9 + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ba + 1
ao:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bb + 1
ap:
	bc = *(*int32)(unsafe.Add(a, uint32(y)+92))
	B = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = n
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	if g == 0 {
		o = 0
		p = B
		q = f
		goto d
	}
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		o = g
		p = B
		q = f
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		o = g
		p = B
		q = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = g
	p = B
	q = f
	goto d
C:
	if g != 0 {
		goto aq
	}
	o = 0
	p = B
	q = f
	goto d
N:
	m.Env.PyException_SetCause(m, x, n)
	a = m.M
	cj = m.G6
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	m.Env.PyErr_SetObject(m, ck, x)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
}
func Fn8672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, z, P, a5, Q, R, p, a6, a7, S, T, U, V, W, c, X int32
	var Y, Z, u, a8, a9, ba, bb, d, G, H, aa, bc, ab, I, bd, ac int32
	var be, bf, j, bg, bh, q, ad, ae, bi, bj, k, af, ag, bk, ah, bl int32
	var ai, bm, bn, aj, ak, al, am, bo, an, J, bp, ao, bq, br, e, bs int32
	var ap, bt, aq, bu, bv, ar, as, at, au, v, bw, bx, by, bz, b, bA int32
	var av, K, bB, aw, bC, bD, l, bE, bF, r, ax, ay, bG, bH, n, az int32
	var aA, bI, aB, bJ, aC, bK, bL, aD, aE, aF, bM, aG, L, bN, aH, bO int32
	var bP, f, bQ, aI, bR, aJ, bS, bT, aK, aL, aM, A, aN, aO, B, C int32
	var D, aP, aQ, g, h, i, aR, aS, aT, aU, aV, w, x, aW, N, E int32
	var F, aX, s, t, aY, aZ, a0, a1, o, y, a2, a3 int32
	var a4 int64
	_ = a6
	O = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[87])))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[88])))
	if P < 1 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if a5 != 20 {
		goto e
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[88]))) = R
	p = *(*int32)(unsafe.Add(a, uint32(Q+989124+R<<2)+2088))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(p))) = a4
	a6 = m.Env.PyObject_Init(m, p, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < X {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = X + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z + 1
v:
	u = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[89])))
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[90])))
	ba = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[91])))
	bb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92])))
	d = Fn8662(m, u+854400, 0, a8, c, a9, ba, bb)
	a = m.M
	if d != 0 {
		goto w
	}
	G = 697
	H = c
f:
	aa = m.G1
	Fn8677(m, aa+22573, G, aa+1614)
	a = m.M
	o = H
	y = 0
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	return y
w:
	bc = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[93])))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ac == 0 {
		goto x
	}
	be = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, I, ab)
	a = m.M
	j = be
y:
	if j != 0 {
		goto z
	}
	N = 708
h:
	E = 0
	F = N
d:
	aX = m.G1
	Fn8677(m, aX+22573, F, aX+1614)
	a = m.M
	s = E
	t = 0
i:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		o = c
		y = t
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		o = c
		y = t
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		o = c
		y = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = c
	y = t
	goto b
e:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+152))
	S = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if S != 0 {
		c = S
		goto s
	}
	T = 616
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		G = T
		H = U
		goto f
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	G = T
	H = W
	goto f
x:
	bf = m.Env.PyObject_GetAttr(m, I, ab)
	a = m.M
	j = bf
	goto y
z:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[94])))
	q = m.Env.PyNumber_Add(m, bh, j)
	a = m.M
	if q != 0 {
		goto A
	}
	g = 0
	h = j
	i = 708
a:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		w = g
		x = i
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		w = g
		x = i
		goto c
	}
	aT = g
	aU = h
	aV = i
B:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	w = aT
	x = aV
c:
	aW = m.G1
	Fn8677(m, aW+22573, x, aW+1614)
	a = m.M
	s = w
	t = 0
	goto i
A:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[94])))
	k = m.Env.PyNumber_Add(m, q, bj)
	a = m.M
	if k != 0 {
		goto C
	}
	B = 0
	C = q
	D = 708
D:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		w = B
		x = D
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		w = B
		x = D
		goto c
	}
	aT = B
	aU = C
	aV = D
	goto B
C:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bk = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[93])))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if ai == 0 {
		goto E
	}
	bm = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, d, ah, k)
	a = m.M
	aj = bm
F:
	ak = 0
	if ak <= aj {
		goto G
	}
	g = ak
	h = k
	i = 708
	goto a
E:
	bn = m.Env.PyObject_SetAttr(m, d, ah, k)
	a = m.M
	aj = bn
	goto F
G:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	bo = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[95])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ao == 0 {
		goto H
	}
	bq = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, J, an)
	a = m.M
	e = bq
I:
	if e != 0 {
		goto J
	}
	N = 709
	goto h
H:
	br = m.Env.PyObject_GetAttr(m, J, an)
	a = m.M
	e = br
	goto I
J:
	bs = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[95])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+76))
	if aq == 0 {
		goto K
	}
	bu = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, d, ap, e)
	a = m.M
	ar = bu
L:
	as = 0
	if as <= ar {
		goto M
	}
	g = as
	h = e
	i = 709
	goto a
K:
	bv = m.Env.PyObject_SetAttr(m, d, ap, e)
	a = m.M
	ar = bv
	goto L
M:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	v = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[96])))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[90])))
	by = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	bz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	b = Fn8662(m, v+854416, 0, bw, c, bx, by, bz)
	a = m.M
	if b == 0 {
		N = 711
		goto h
	}
	bA = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[93])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aw == 0 {
		goto N
	}
	bC = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, K, av)
	a = m.M
	l = bC
O:
	if l != 0 {
		goto P
	}
	E = b
	F = 721
	goto d
N:
	bD = m.Env.PyObject_GetAttr(m, K, av)
	a = m.M
	l = bD
	goto O
P:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[98])))
	r = m.Env.PyNumber_Add(m, bF, l)
	a = m.M
	if r == 0 {
		g = b
		h = l
		i = 721
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[94])))
	n = m.Env.PyNumber_Add(m, r, bH)
	a = m.M
	if n == 0 {
		B = b
		C = r
		D = 721
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bI = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[93])))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ)+76))
	if aC == 0 {
		goto Q
	}
	bK = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, b, aB, n)
	a = m.M
	aD = bK
R:
	if 0 <= aD {
		goto S
	}
	g = b
	h = n
	i = 721
	goto a
Q:
	bL = m.Env.PyObject_SetAttr(m, b, aB, n)
	a = m.M
	aD = bL
	goto R
S:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	bM = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[95])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aH == 0 {
		goto T
	}
	bO = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, L, aG)
	a = m.M
	f = bO
U:
	if f != 0 {
		goto V
	}
	E = b
	F = 722
	goto d
T:
	bP = m.Env.PyObject_GetAttr(m, L, aG)
	a = m.M
	f = bP
	goto U
V:
	bQ = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[95])))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if aJ == 0 {
		goto W
	}
	bS = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, b, aI, f)
	a = m.M
	aK = bS
X:
	if 0 <= aK {
		goto Y
	}
	g = b
	h = f
	i = 722
	goto a
W:
	bT = m.Env.PyObject_SetAttr(m, b, aI, f)
	a = m.M
	aK = bT
	goto X
Y:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		E = b
		F = 724
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = d
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = b
	s = b
	t = A
	goto i
}
func Fn9121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, a5, b, W, q, G, H, X, I, Y, J, Z, K, a6, a7, aa int32
	var r, ab, L, ac, s, ad, N, a8, t, a9, ba, bb, u, ae, af, v int32
	var ag, ah, w, ai, O, P, Q, aj, x, ak, R, y, al, z, A, am int32
	var bc, bd, S, be, k, an, j, bf, ao, ap, aq, bg, bh, bi, B, ar int32
	var as, C, at, au, av, aw, bj, bk, bl, ax, c, ay, bm, T, bn, l int32
	var az, aA, bo, bp, bq, aB, d, br, bs, U, V, aC, aD, aE, aF, e int32
	var f, aG, aH, bt, i, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, h, g, aU, aV, aW, aX, aY, n, D, aZ, a0, E, a1, a2, F int32
	var a3, a4, o int32
	var bu, bv int64
	_, _, _ = bb, bf, bi
	p = 0
	a5 = m.G0
	b = a5 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	W = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == p {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto f
	}
	if G == 0 {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 20546
	bf = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	ao = j + 7868
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	if l2 < 1 {
		goto E
	}
	ap = 3
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	if l2 < 1 {
		goto G
	}
	aq = j + 29282
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, j+107279, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	av = m.G1
	Fn8953(m, av+20536, 65, av+1770)
	a = m.M
	o = 0
d:
	m.G0 = b + 112
	return o
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		o = n
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		o = n
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	o = n
	goto d
a:
	aY = m.G1
	Fn8953(m, aY+20536, 76, aY+1770)
	a = m.M
	n = 0
	goto q
k:
	ay = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[101])))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[103])))
	bn = *(*int32)(unsafe.Add(a, uint32(T)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bm, T, bn)
	a = m.M
	if l == 0 {
		goto I
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		d = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
	d = l
r:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = m.G32
	if br == bs {
		goto J
	}
	e = 0
	f = c
	aG = b + 80 | 4
	aH = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	bt = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[104])))
	if i == 0 {
		goto L
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aI + 1
M:
	aJ = m.Env.PyObject_Vectorcall(m, f, aG, aH, i)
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
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if aJ == 0 {
		goto a
	}
	n = aJ
	goto q
N:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto O
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, aw, bk)
	a = m.M
	if bl == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ax = Fn8951(m, S)
	a = m.M
	if ax == 0 {
		goto a
	}
	c = ax
	goto k
e:
	am = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bd = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[101])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[102])))
	be = *(*int32)(unsafe.Add(a, uint32(S)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bd, S, be)
	a = m.M
	if k == 0 {
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		c = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
	c = k
	goto k
m:
	switch l2 + -1 {
	case 0:
		O = 0
		P = p
		goto v
	case 1:
		ah = p
		goto w
	case 2:
		goto P
	default:
		goto B
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
n:
	K = 0
	a6 = m.G1
	a7 = Fn9114(m, l3, l1+l2<<2, b+80, K, b+64, l2, G, a6+20546, K)
	a = m.M
	if a7 < K {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa != 0 {
		L = aa
		goto Q
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	L = r
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac != 0 {
		N = ac
		goto S
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	N = s
S:
	if l2 != 0 {
		z = L
		A = N
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a8 != 0 {
		z = L
		A = N
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 20546
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107899
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, t+107279, b+32)
	a = m.M
	goto f
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	goto n
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	goto o
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto p
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	if O != 0 {
		R = O
		goto Y
	}
	x = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	R = x
Y:
	if P != 0 {
		z = R
		A = P
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = R
	A = y
	goto e
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	O = w
	P = ah
	goto v
P:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	ah = v
	goto w
C:
	ao = j + 8549
	goto D
E:
	ap = 1
	goto F
G:
	aq = j + 107899
	goto H
b:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if g == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
I:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto y
	}
	bo = m.G20
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aA, bp)
	a = m.M
	if bq != 0 {
		goto ad
	}
	h = c
	g = 0
	goto b
y:
	aB = Fn8951(m, T)
	a = m.M
	if aB != 0 {
		d = aB
		goto r
	}
	h = c
	g = 0
	goto b
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aC + 1
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
af:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	e = V
	f = U
	aG = b + 80
	aH = 2
	goto K
L:
	if e == 0 {
		h = f
		g = d
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		h = f
		g = d
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		h = f
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	g = d
	goto b
}
func Fn9160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	bs = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[106])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 92543
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 29282
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+107279, b+16)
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
	Fn8953(m, aN+92520, 216, aN+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 92543
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 29282
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, u+107279, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 46496
	a2 = m.G17
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, X+68239, b)
	a = m.M
a:
	aE = m.G1
	Fn8953(m, aE+92520, 217, aE+1770)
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
	aW = Fn9114(m, l3, L, b+80, C, b+72, l2, p, aV+92543, C)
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
	aR = Fn9114(m, l3, L, b+80, z, b+72, l2, p, aQ+92543, z)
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
	Z = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[107])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[107])))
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
	d = Fn8941(m, l, ah, ai)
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
	ar = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[108])))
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
func Fn9517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	bq = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[110])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 54180
	a7 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	Z = j + 7868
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
	ab = j + 29282
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, j+107279, b)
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
	Fn9297(m, ae+54145, 428, ae+3054)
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
	Fn9297(m, aI+54145, h, aI+3054)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah + 9146
	bb = m.G17
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, ah+68239, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 59937
	a4 = m.G17
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, Y+68239, b+32)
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
	aS = Fn9448(m, l3, l1+l2<<2, b+112, b+104, l2, D, aR+54180)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q + 54180
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q + 107899
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, q+107279, b+80)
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
	Z = j + 8549
	goto y
z:
	aa = 1
	goto A
B:
	ab = j + 107899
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
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[111])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = am + 7323
		bg = m.G17
		bh = *(*int32)(unsafe.Add(a, uint32(bg)))
		bi = m.Env.PyErr_Format(m, bh, am+68239, b+64)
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
	as = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[112])))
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
	at = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[112])))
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
func Fn9734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, U, aZ, u, V, F, W, G, X, a0, a1, H, Y, I, Z int32
	var v, a2, a3, a4, a5, a6, aa, J, K, ab, a7, ac, ad, L, l, n int32
	var a8, a9, ba, bb, ae, e, c, af, bc, bd, be, bf, ag, ah, ai, N int32
	var j, aj, w, ak, al, O, i, p, am, bg, x, an, ao, bh, P, bi int32
	var q, ap, aq, bj, bk, bl, ar, f, bm, bn, Q, R, as, at, au, av int32
	var r, o, aw, ax, bo, bp, y, ay, az, aA, aB, aC, aD, g, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, d, h, aN, bq, S, T, z, aO, k int32
	var A, aP, aQ, B, aR, aS, s, C, br, bs, bt, D, aT, aU, E, aV int32
	var aW, aX, t int32
	var bu int64
	_, _ = a4, bt
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	U = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto n
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto o
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 46395
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29282
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+107279, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aX = m.G1
	Fn9637(m, aX+46389, 164, aX+2456)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 46395
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 29282
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, C+107279, b+32)
	a = m.M
	goto c
A:
	s = l + 2
	goto b
B:
	s = l + 3
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
C:
	bc = m.G26
	if e == bc {
		goto p
	}
	bd = m.G14
	if e == bd {
		goto p
	}
	be = m.G5
	if e != be {
		goto D
	}
p:
	bf = m.G26
	ah = base.B2i32(e == bf)
E:
	if ah != 0 {
		goto F
	}
	g = c
g:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		k = g
		goto i
	}
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	S = g
	T = aF
	z = g
G:
	if 1073741823 < T {
		k = z
		goto i
	}
	aO = T + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aO
	if aO != 0 {
		k = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	k = z
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		t = k
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		t = k
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		t = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = k
	goto e
q:
	aa = (2 - l2) & 3
	if aa == 0 {
		L = l2
		goto H
	}
	J = l2
	K = b + 56 + l2<<2
	ab = aa
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a7 == 0 {
		s = J
		goto b
	}
	ac = J + 1
	ad = ab + -1
	if ad != 0 {
		J = ac
		K = K + 4
		ab = ad
		goto I
	}
	L = ac
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = L
	n = b + 56 + L<<2
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a8 == 0 {
		s = l
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a9 != 0 {
		goto K
	}
	s = l + 1
	goto b
x:
	a5 = m.G1
	a6 = Fn9716(m, l3, V, b+64, b+56, l2, u, a5+46395)
	a = m.M
	if a6 < 0 {
		goto c
	}
	goto q
n:
	if l2 != 2 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto f
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	a0 = m.G1
	a1 = Fn9716(m, l3, V, b+64, b+56, l2, u, a0+46395)
	a = m.M
	if a1 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto o
K:
	ba = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ba == 0 {
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bb == 0 {
		goto B
	}
	ae = l + 4
	if ae != 2 {
		l = ae
		n = n + 16
		goto J
	}
	goto f
a:
	aN = m.G1
	Fn9637(m, aN+46389, h, aN+2456)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	S = d
	T = bq
	z = 0
	goto G
D:
	ag = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ag {
		ah = ag
		goto E
	}
	d = c
	h = 166
	goto a
k:
	d = i
	h = 168
	goto a
r:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	d = aK
	h = aM
	goto a
P:
	if x <= 1073741823 {
		goto Q
	}
	d = i
	h = al
	goto a
R:
	if 1073741823 < w {
		d = c
		h = ai
		goto a
	}
	aG = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	aH = 166
	if aG == 0 {
		aK = c
		aL = j
		aM = aH
		goto r
	}
	d = c
	h = aH
	goto a
F:
	ai = 166
	N = 0
	j = Fn9724(m, e, N, N)
	a = m.M
	if j == N {
		d = c
		h = ai
		goto a
	}
	aj = Fn9735(m, j, c)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj < 0 {
		goto R
	}
	if 1073741823 < w {
		goto s
	}
	ak = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if aj == 0 {
		g = c
		goto g
	}
	al = 167
	O = 0
	i = Fn9724(m, e, O, O)
	a = m.M
	if i == O {
		d = c
		h = al
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	if p == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	am = 0
	bg = Fn9725(m, e, am, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg < am {
		goto P
	}
	if 1073741823 < x {
		goto t
	}
	an = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ao = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[115])))
	P = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[116])))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bh, P, bi)
	a = m.M
	if q == 0 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		f = q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
	f = q
u:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = m.G32
	if bm == bn {
		goto T
	}
	r = f
	o = 0
	aw = b + 68
	ax = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	y = Fn9636(m, r, aw, ax)
	a = m.M
	if o == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if y == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		g = i
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		g = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = i
	goto g
S:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto V
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, aq, bk)
	a = m.M
	if bl == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ar = Fn9646(m, P)
	a = m.M
	if ar == 0 {
		goto k
	}
	f = ar
	goto u
T:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
W:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
X:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	r = Q
	o = R
	aw = b + 64
	ax = 3
	goto U
Q:
	aI = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	aJ = 167
	if aI != 0 {
		d = i
		h = aJ
		goto a
	}
	aK = i
	aL = c
	aM = aJ
	goto r
}
func Fn9747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, U, aZ, u, V, F, W, G, X, a0, a1, H, Y, I, Z int32
	var v, a2, a3, a4, a5, a6, aa, J, K, ab, a7, ac, ad, L, l, n int32
	var a8, a9, ba, bb, ae, e, c, af, bc, bd, be, bf, ag, ah, ai, N int32
	var j, aj, w, ak, al, O, i, p, am, bg, x, an, ao, bh, P, bi int32
	var q, ap, aq, bj, bk, bl, ar, f, bm, bn, Q, R, as, at, au, av int32
	var r, o, aw, ax, bo, bp, y, ay, az, aA, aB, aC, aD, g, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, d, h, aN, bq, S, T, z, aO, k int32
	var A, aP, aQ, B, aR, aS, s, C, br, bs, bt, D, aT, aU, E, aV int32
	var aW, aX, t int32
	var bu int64
	_, _ = a4, bt
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	U = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto n
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto o
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5241
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29282
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+107279, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aX = m.G1
	Fn9637(m, aX+5235, 204, aX+2456)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 5241
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 29282
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, C+107279, b+32)
	a = m.M
	goto c
A:
	s = l + 2
	goto b
B:
	s = l + 3
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
C:
	bc = m.G26
	if e == bc {
		goto p
	}
	bd = m.G14
	if e == bd {
		goto p
	}
	be = m.G5
	if e != be {
		goto D
	}
p:
	bf = m.G26
	ah = base.B2i32(e == bf)
E:
	if ah != 0 {
		goto F
	}
	g = c
g:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		k = g
		goto i
	}
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	S = g
	T = aF
	z = g
G:
	if 1073741823 < T {
		k = z
		goto i
	}
	aO = T + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aO
	if aO != 0 {
		k = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	k = z
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		t = k
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		t = k
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		t = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = k
	goto e
q:
	aa = (2 - l2) & 3
	if aa == 0 {
		L = l2
		goto H
	}
	J = l2
	K = b + 56 + l2<<2
	ab = aa
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a7 == 0 {
		s = J
		goto b
	}
	ac = J + 1
	ad = ab + -1
	if ad != 0 {
		J = ac
		K = K + 4
		ab = ad
		goto I
	}
	L = ac
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = L
	n = b + 56 + L<<2
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a8 == 0 {
		s = l
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a9 != 0 {
		goto K
	}
	s = l + 1
	goto b
x:
	a5 = m.G1
	a6 = Fn9716(m, l3, V, b+64, b+56, l2, u, a5+5241)
	a = m.M
	if a6 < 0 {
		goto c
	}
	goto q
n:
	if l2 != 2 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto f
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	a0 = m.G1
	a1 = Fn9716(m, l3, V, b+64, b+56, l2, u, a0+5241)
	a = m.M
	if a1 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto o
K:
	ba = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ba == 0 {
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bb == 0 {
		goto B
	}
	ae = l + 4
	if ae != 2 {
		l = ae
		n = n + 16
		goto J
	}
	goto f
a:
	aN = m.G1
	Fn9637(m, aN+5235, h, aN+2456)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	S = d
	T = bq
	z = 0
	goto G
D:
	ag = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ag {
		ah = ag
		goto E
	}
	d = c
	h = 206
	goto a
k:
	d = i
	h = 208
	goto a
r:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	d = aK
	h = aM
	goto a
P:
	if x <= 1073741823 {
		goto Q
	}
	d = i
	h = al
	goto a
R:
	if 1073741823 < w {
		d = c
		h = ai
		goto a
	}
	aG = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	aH = 206
	if aG == 0 {
		aK = c
		aL = j
		aM = aH
		goto r
	}
	d = c
	h = aH
	goto a
F:
	ai = 206
	N = 0
	j = Fn9724(m, e, N, N)
	a = m.M
	if j == N {
		d = c
		h = ai
		goto a
	}
	aj = Fn9735(m, c, j)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj < 0 {
		goto R
	}
	if 1073741823 < w {
		goto s
	}
	ak = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if aj == 0 {
		g = c
		goto g
	}
	al = 207
	O = 0
	i = Fn9724(m, e, O, O)
	a = m.M
	if i == O {
		d = c
		h = al
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	if p == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	am = 0
	bg = Fn9725(m, e, am, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg < am {
		goto P
	}
	if 1073741823 < x {
		goto t
	}
	an = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ao = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[115])))
	P = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[118])))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bh, P, bi)
	a = m.M
	if q == 0 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		f = q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
	f = q
u:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = m.G32
	if bm == bn {
		goto T
	}
	r = f
	o = 0
	aw = b + 68
	ax = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	y = Fn9636(m, r, aw, ax)
	a = m.M
	if o == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if y == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		g = i
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		g = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = i
	goto g
S:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto V
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, aq, bk)
	a = m.M
	if bl == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ar = Fn9646(m, P)
	a = m.M
	if ar == 0 {
		goto k
	}
	f = ar
	goto u
T:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
W:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
X:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	r = Q
	o = R
	aw = b + 64
	ax = 3
	goto U
Q:
	aI = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	aJ = 207
	if aI != 0 {
		d = i
		h = aJ
		goto a
	}
	aK = i
	aL = c
	aM = aJ
	goto r
}
func Fn10325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aK, b, aL, x, y, J, z, aM, aN, h, q, aO, aP, aQ, r int32
	var K, g, L, aR, A, aS, n, N, s, aT, aU, aV, O, P, Q, aW int32
	var aX, aY, R, d, aZ, S, a0, T, a1, a2, e, t, U, a3, a4, B int32
	var C, V, W, X, Y, o, Z, j, aa, D, c, ab, ac, ad, ae, a5 int32
	var af, ag, a6, a7, a8, a9, ba, ah, ai, aj, ak, E, al, k, bb, F int32
	var am, bc, bd, an, be, bf, bg, u, ao, ap, aq, ar, as, at, bh, au int32
	var bi, av, bj, bk, l, aw, ax, bl, bm, ay, bn, az, bo, bp, bq, br int32
	var aA, aB, aC, G, aD, aE, i, aF, bs, H, v, aG, f, w, aH, aI int32
	var aJ, p int32
	var bt int64
	var bu float64
	_, _ = aQ, aV
	I = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aL = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	if l3 == I {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 6060
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107899
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, s+107279, b)
	a = m.M
b:
	aJ = m.G1
	Fn10121(m, aJ+6048, 856, aJ+1036)
	a = m.M
	p = 0
e:
	m.G0 = b + 64
	return p
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		p = f
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		p = f
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = f
	goto e
m:
	if 1073741823 < H {
		f = v
		goto c
	}
	aG = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		f = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = v
	goto c
a:
	aF = m.G1
	Fn10121(m, aF+6048, i, aF+1036)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	H = bs
	v = 0
	goto m
x:
	G = 862
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		i = G
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		i = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = G
	goto a
d:
	bh = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[123])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if av == 0 {
		goto y
	}
	bj = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	l = bj
z:
	if l != 0 {
		goto A
	}
	i = 864
	goto a
n:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
B:
	k = m.Env.PyList_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto x
	}
	bb = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[124])))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		an = F
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = am + 1
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[124])))
	an = bd
C:
	be = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(be))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bg, b+56, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if u != 0 {
		goto D
	}
	i = 862
	goto a
f:
	if E == 0 {
		goto d
	}
	goto n
g:
	ak = m.G1
	Fn10121(m, ak+6048, 859, ak+1036)
	a = m.M
	f = 0
	goto c
h:
	aZ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[122])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if T == 0 {
		goto E
	}
	a1 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	e = a1
F:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto G
	}
	if 1073741823 < t {
		goto q
	}
	U = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = m.G32
	if a3 == a4 {
		goto H
	}
	o = e
	Z = b + 60
	j = 0
	aa = -2147483648
I:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	c = Fn10105(m, o, Z, aa, D)
	a = m.M
	if j == D {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if c == 0 {
		goto g
	}
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[126])))
	if g == af {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = m.G27
	if ag != a6 {
		goto J
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a7&-6 != 8 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = base.B2i32(a8 == 11)
	goto f
K:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto L
	}
	aW = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, Q, aX)
	a = m.M
	if aY == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	R = Fn10124(m, A)
	a = m.M
	if R == 0 {
		goto g
	}
	d = R
	goto h
M:
	if h == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
j:
	L = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[120])))
	A = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[121])))
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aR, A, aS)
	a = m.M
	if n == 0 {
		goto K
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		d = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
	d = n
	goto h
k:
	if l2 != 1 {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	g = r
	goto j
l:
	z = 0
	aM = m.G1
	aN = Fn10222(m, l3, l1+l2<<2, b+56, z, b+52, l2, x, aM+6060, z)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < z {
		goto M
	}
	if l2 != 0 {
		g = h
		goto j
	}
	if h != 0 {
		g = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 6060
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107899
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, q+107279, b+32)
	a = m.M
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto l
E:
	a2 = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	e = a2
	goto F
G:
	if 1073741823 < t {
		goto s
	}
	ai = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aj = m.G1
	Fn10121(m, aj+6048, 859, aj+1036)
	a = m.M
	f = 0
	goto c
H:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
P:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
Q:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto t
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	o = B
	Z = b + 56
	j = C
	aa = 1
	goto I
J:
	a9 = m.G25
	if ag == a9 {
		bu = *(*float64)(unsafe.Add(a, uint32(g)+8))
		E = base.F64_eq(bu, float64(11))
		goto f
	}
	ba = m.Env.PyObject_RichCompare(m, g, af, int32(2))
	a = m.M
	ah = Fn10241(m, ba)
	a = m.M
	if 0 <= ah {
		E = ah
		goto f
	}
	i = 861
	goto a
D:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
y:
	bk = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	l = bk
	goto z
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	bl = m.G5
	if l == bl {
		goto R
	}
	bm = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[123])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if az == 0 {
		goto S
	}
	bo = m.G26
	bp = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, bo)
	a = m.M
	aA = bp
T:
	if !(0 <= aA) {
		i = 865
		goto a
	}
R:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB <= 1073741823 {
		goto U
	}
	f = c
	goto c
S:
	bq = m.G26
	br = m.Env.PyObject_SetAttr(m, c, ay, bq)
	a = m.M
	aA = br
	goto T
U:
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	H = aC
	v = c
	goto m
}
func Fn11039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, z, aW, r, R, A, S, B, T, C, U, D, V, E, aX int32
	var aY, F, W, G, X, H, Y, I, Z, s, aZ, a0, a1, J, a2, a3 int32
	var aa, ab, K, ac, L, a4, ad, ae, N, g, h, a5, a6, a7, a8, af int32
	var ag, j, k, l, d, n, a9, ba, c, O, ah, P, bb, e, ai, bc int32
	var bd, t, aj, ak, al, am, an, ao, ap, aq, be, ar, bf, as, bg, bh int32
	var o, at, au, av, aw, ax, ay, Q, az, aA, aB, aC, i, aD, aE, f int32
	var aF, aG, aH, aI, aJ, aK, p, u, bi, bj, bk, v, aL, aM, w, aN int32
	var aO, x, aP, aQ, y, aR, aS, aT, q int32
	var aU, bl, bm int64
	_, _ = a1, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29282
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, s+107279, b)
	a = m.M
d:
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
	Fn10833(m, aT+83927, 214, aT+3421)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29282
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+107279, b+32)
	a = m.M
	goto c
A:
	p = h + 2
	goto b
B:
	p = h + 3
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[130])))
	c = Fn10825(m, ba, b+68, -2147483647, n)
	a = m.M
	if c == n {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		P = O
		goto C
	}
	ah = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	P = ah
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bb = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[131])))
	if e == 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 1
E:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[132])))
	t = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483647), e)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if t == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	be = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[133])))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if as == 0 {
		goto F
	}
	bg = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, ar)
	a = m.M
	o = bg
G:
	if o != 0 {
		goto H
	}
	at = m.G1
	Fn10833(m, at+83927, 216, at+3421)
	a = m.M
	i = 0
j:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		f = i
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		f = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = i
k:
	if l == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if j == 0 {
		q = f
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		q = f
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		q = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = f
	goto e
v:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		N = l2
		goto I
	}
	K = b + 96 + l2<<2
	ac = ab
	L = l2
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == 0 {
		p = L
		goto b
	}
	ad = L + 1
	ae = ac + -1
	if ae != 0 {
		K = K + 4
		ac = ae
		L = ad
		goto J
	}
	N = ad
I:
	if uint32(l2+-1) < 3 {
		goto f
	}
	g = b + 96 + N<<2
	h = N
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a5 == 0 {
		p = h
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a6 != 0 {
		goto L
	}
	p = h + 1
	goto b
x:
	J = 0
	a2 = m.G1
	a3 = Fn11022(m, l3, R, b+64, J, b+96, l2, r, a2+87756, J)
	a = m.M
	if a3 < J {
		goto c
	}
	goto v
n:
	if l2 != 4 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto f
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aX = m.G1
	aY = Fn11022(m, l3, R, b+64, E, b+96, l2, r, aX+87756, E)
	a = m.M
	if aY < E {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto v
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a7 == 0 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a8 == 0 {
		goto B
	}
	af = 4
	ag = h + af
	if ag != af {
		g = g + 16
		h = ag
		goto K
	}
	goto f
a:
	aC = m.G1
	Fn10833(m, aC+83927, 215, aC+3421)
	a = m.M
	if d == 0 {
		f = n
		goto k
	}
	i = n
	goto j
D:
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		aA = Q
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto a
	}
	aA = az
U:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
F:
	bh = m.Env.PyObject_GetAttr(m, d, ar)
	a = m.M
	o = bh
	goto G
H:
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		i = aw
		goto j
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	i = ay
	goto j
}
func Fn11253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, J, aM, p, K, x, L, y, N, aN, O, aO, z, P, A int32
	var Q, q, aP, aQ, aR, aS, R, aT, S, B, C, T, aU, U, V, D int32
	var h, i, aV, aW, aX, aY, W, k, j, g, aZ, a0, a1, X, Y, Z int32
	var r, E, a2, a3, a4, aa, ab, a5, a6, d, ac, ad, ae, a7, a8, e int32
	var af, F, ag, ah, ai, G, a9, ba, c, aj, ak, bb, bc, l, bd, be int32
	var s, al, am, an, ao, ap, aq, ar, as, at, au, H, av, aw, ax, ay int32
	var bf, az, t, I, aA, aB, f, aC, aD, aE, aF, n, u, bg, bh, bi int32
	var v, aG, aH, w, aI, aJ, aK, o int32
	var bj int64
	_, _ = aR, bi
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	bj = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto k
	}
	K = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 82427
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29282
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, q+107279, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aK = m.G1
	Fn11201(m, aK+82366, 78, aK+1381)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 82427
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29282
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+107279, b+32)
	a = m.M
	goto c
y:
	n = h + 2
	goto b
z:
	n = h + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto A
	}
	aZ = m.G1
	a0 = m.G6
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	m.Env.PyErr_SetString(m, a1, aZ+53379)
	a = m.M
m:
	aB = m.G1
	Fn11201(m, aB+82366, 79, aB+1381)
	a = m.M
	f = 0
g:
	if j == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if k == 0 {
		o = f
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		o = f
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		o = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = f
	goto e
n:
	S = (2 - l2) & 3
	if S == 0 {
		D = l2
		goto B
	}
	B = l2
	C = b + 56 + l2<<2
	T = S
C:
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if aU == 0 {
		n = B
		goto b
	}
	U = B + 1
	V = T + -1
	if V != 0 {
		B = U
		C = C + 4
		T = V
		goto C
	}
	D = U
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = D
	i = b + 56 + D<<2
D:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if aV == 0 {
		n = h
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aW != 0 {
		goto E
	}
	n = h + 1
	goto b
v:
	aS = m.G1
	R = 0
	aT = Fn11247(m, l3, K, b+64, b+56, l2, p, aS+82427, R)
	a = m.M
	if aT < R {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto f
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aN = m.G1
	O = 0
	aO = Fn11247(m, l3, K, b+64, b+56, l2, p, aN+82427, O)
	a = m.M
	if aO < O {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto l
E:
	aX = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aX == 0 {
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aY == 0 {
		goto z
	}
	W = h + 4
	if W != 2 {
		h = W
		i = i + 16
		goto D
	}
	goto f
A:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = b + 68
	Z = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[136])))
	E = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[137])))
	if E != a2 {
		goto K
	}
	aa = 24
L:
	ab = *(*int32)(unsafe.Add(a, uint32(r+aa)))
	if ab == 0 {
		goto o
	}
	a5 = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, Y, -2147483646, 0)
	a = m.M
	d = a5
M:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if d == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto j
	}
	F = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		ah = F
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag
O:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if e == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[139])))
	c = Fn11198(m, ba, b+68, -2147483647)
	a = m.M
	if c == G {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[139])))
	l = Fn11198(m, bc, b+68, -2147483647)
	a = m.M
	if l == ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if s == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at <= 1073741823 {
		goto R
	}
	f = e
	goto g
o:
	a6 = m.Env.PyObject_VectorcallDict(m, r, Y, int32(-2147483646), int32(0))
	a = m.M
	d = a6
	goto M
K:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if a3&8 == 0 {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aa = a4
	goto L
u:
	if 1073741823 < I {
		f = t
		goto g
	}
	aA = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		f = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = t
	goto g
R:
	az = at + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	t = e
	I = az
	goto u
a:
	ay = m.G1
	Fn11201(m, ay+82366, 80, ay+1381)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	t = G
	I = bf
	goto u
Q:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto a
	}
	H = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		aw = H
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto a
	}
	aw = av
S:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn11347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, J, aR, n, K, w, L, x, N, aS, aT, y, O, z, P int32
	var o, aU, aV, aW, aX, aY, Q, A, B, R, aZ, S, T, C, h, i int32
	var a0, a1, a2, a3, U, a4, V, D, E, a5, a6, W, a7, a8, a9, ba int32
	var e, bb, X, bc, Y, bd, be, d, bf, Z, bg, aa, bh, bi, ab, bj int32
	var bk, bl, bm, ac, ad, j, ae, af, ag, ah, p, F, bn, bo, bp, ai int32
	var aj, bq, br, c, ak, al, am, an, bs, bt, ao, ap, aq, G, H, ar int32
	var as, f, bu, at, bv, bw, au, bx, by, bz, bA, av, aw, q, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, I, aG, g, r, aH, aI, s, aJ, aK int32
	var k, t, bB, bC, bD, u, aL, aM, v, aN, aO, aP, l int32
	var bE int64
	_, _ = aW, bD
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	bE = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto l
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto m
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 65493
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29282
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, o+107279, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aP = m.G1
	Fn11293(m, aP+64965, 32, aP+1572)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 65493
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29282
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, t+107279, b+32)
	a = m.M
	goto c
A:
	k = h + 2
	goto b
B:
	k = h + 3
	goto b
f:
	a4 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[143])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a5 = m.G33
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if W == 0 {
		goto C
	}
	a7 = m.G33
	a8 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, a7, V)
	a = m.M
	e = a8
D:
	if e == 0 {
		goto a
	}
	bb = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[144])))
	bc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if Y == 0 {
		goto E
	}
	bd = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, D, X)
	a = m.M
	d = bd
F:
	if d == 0 {
		goto g
	}
	bf = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[145])))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	if aa == 0 {
		goto G
	}
	bh = m.G1
	bi = m.Env.Py_EnterRecursiveCall(m, bh+14230)
	a = m.M
	if bi != 0 {
		goto g
	}
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, d, Z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ab != 0 {
		j = ab
		goto n
	}
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj != 0 {
		goto g
	}
	bk = m.G1
	bl = m.G24
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+53532)
	a = m.M
g:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if d == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto a
	}
	I = d
p:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a:
	aG = m.G1
	Fn11293(m, aG+64965, 34, aG+1572)
	a = m.M
	g = 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		l = g
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		l = g
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		l = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = g
	goto e
q:
	Q = (2 - l2) & 3
	if Q == 0 {
		C = l2
		goto H
	}
	A = l2
	B = b + 56 + l2<<2
	R = Q
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aZ == 0 {
		k = A
		goto b
	}
	S = A + 1
	T = R + -1
	if T != 0 {
		A = S
		B = B + 4
		R = T
		goto I
	}
	C = S
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = C
	i = b + 56 + C<<2
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a0 == 0 {
		k = h
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a1 != 0 {
		goto K
	}
	k = h + 1
	goto b
x:
	aX = m.G1
	aY = Fn11340(m, l3, K, b+64, b+56, l2, n, aX+65493)
	a = m.M
	if aY < 0 {
		goto c
	}
	goto q
l:
	if l2 != 2 {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto f
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aS = m.G1
	aT = Fn11340(m, l3, K, b+64, b+56, l2, n, aS+65493)
	a = m.M
	if aT < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
y:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto m
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a2 == 0 {
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a3 == 0 {
		goto B
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto J
	}
	goto f
C:
	a9 = m.G33
	ba = m.Env.PyObject_GetAttr(m, a9, V)
	a = m.M
	e = ba
	goto D
E:
	be = m.Env.PyObject_GetAttr(m, D, X)
	a = m.M
	d = be
	goto F
n:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ag = b + 68
	ah = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[146])))
	F = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[147])))
	if F != bn {
		goto P
	}
	ai = 24
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(p+ai)))
	if aj == 0 {
		goto s
	}
	bq = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, ag, -2147483646, 0)
	a = m.M
	c = bq
R:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if c == 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = m.G13
	if bs != bt {
		goto S
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		f = c
		goto T
	}
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	H = ap
	ar = c
U:
	if 1073741823 < H {
		goto v
	}
	as = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	f = ar
T:
	bu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bu)+64))
	if at == 0 {
		goto V
	}
	bv = m.G1
	bw = m.Env.Py_EnterRecursiveCall(m, bv+14230)
	a = m.M
	if bw != 0 {
		goto k
	}
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, E, f, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if au != 0 {
		q = au
		goto w
	}
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx != 0 {
		goto k
	}
	by = m.G1
	bz = m.G24
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+53532)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB == 0 {
		I = f
		goto p
	}
	goto a
G:
	ac = 0
	ad = m.Env.PyObject_Call(m, d, Z, ac)
	a = m.M
	if ad == ac {
		goto g
	}
	j = ad
	goto n
s:
	br = m.Env.PyObject_VectorcallDict(m, p, ag, int32(-2147483646), int32(0))
	a = m.M
	c = br
	goto R
P:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if bo&8 == 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)+28))
	ai = bp
	goto Q
W:
	if 1073741823 < G {
		goto a
	}
	az = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto a
	}
	I = c
	goto p
S:
	aq = m.Env.PySequence_Tuple(m, c)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq == 0 {
		goto W
	}
	H = G
	ar = aq
	goto U
w:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		g = q
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		g = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = q
	goto i
V:
	av = 0
	aw = m.Env.PyObject_Call(m, E, f, av)
	a = m.M
	if aw == av {
		goto k
	}
	q = aw
	goto w
}
func Fn12171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, V, a5, u, W, F, X, G, Y, a6, a7, H, Z, I, aa int32
	var v, a8, a9, ba, bb, bc, ab, J, K, ac, bd, ad, ae, L, j, k int32
	var be, bf, bg, bh, af, c, ag, l, bi, ah, bj, ai, bk, aj, bl, bm int32
	var n, ak, w, al, am, bn, N, bo, p, an, ao, bp, bq, br, ap, aq int32
	var ar, as, g, bs, bt, O, P, at, au, av, aw, o, q, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, d, aG, aH, aI, Q, R, r, bu, aJ, bv int32
	var aK, bw, bx, h, x, aL, aM, aN, aO, aP, aQ, aR, aS, e, f, aT int32
	var S, y, by, z, T, U, aU, i, A, aV, aW, B, aX, aY, s, C int32
	var bz, bA, bB, D, aZ, a0, E, a1, a2, a3, t int32
	var bC int64
	_, _ = ba, bB
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bC = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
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
		goto x
	case 1:
		goto m
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 4832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29282
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+107279, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	a3 = m.G1
	Fn11890(m, a3+4807, 525, a3+1278)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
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
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 4832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 29282
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, C+107279, b+32)
	a = m.M
	goto c
A:
	s = j + 2
	goto b
B:
	s = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
C:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+84))
	if ah&150994944 == 0 {
		goto D
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[150])))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto E
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l, ai)
	a = m.M
	n = bl
F:
	ak = 537
	if n == 0 {
		e = ak
		f = c
		goto a
	}
	w = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if w == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
H:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = c
	S = w
	y = c
n:
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	z = S
	T = y
	U = by
I:
	if 1073741823 < U {
		i = z
		goto h
	}
	aU = U + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aU
	if aU != 0 {
		i = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	i = z
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		t = i
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		t = i
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		t = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = i
	goto e
o:
	ab = (2 - l2) & 3
	if ab == 0 {
		L = l2
		goto J
	}
	J = l2
	K = b + 72 + l2<<2
	ac = ab
K:
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if bd == 0 {
		s = J
		goto b
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		J = ad
		K = K + 4
		ac = ae
		goto K
	}
	L = ad
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = L
	k = b + 72 + L<<2
L:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be == 0 {
		s = j
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bf != 0 {
		goto M
	}
	s = j + 1
	goto b
x:
	bb = m.G1
	bc = Fn12076(m, l3, W, b+56, b+72, l2, u, bb+4832)
	a = m.M
	if bc < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto f
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	a6 = m.G1
	a7 = Fn12076(m, l3, W, b+56, b+72, l2, u, a6+4832)
	a = m.M
	if a7 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto m
M:
	bg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bg == 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bh == 0 {
		goto B
	}
	af = j + 4
	if af != 2 {
		j = af
		k = k + 16
		goto L
	}
	goto f
a:
	aT = m.G1
	Fn11890(m, aT+4807, e, aT+1278)
	a = m.M
	S = 0
	y = f
	goto n
p:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	e = aQ
	f = aR
	goto a
q:
	aG = m.Env.PyObject_Size(m, d)
	a = m.M
	if aG != -1 {
		goto R
	}
	e = 545
	f = d
	goto a
j:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = m.G32
	if bs == bt {
		goto S
	}
	o = 0
	q = g
	ax = b + 60
	ay = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	az = Fn11883(m, q, ax, ay)
	a = m.M
	if o == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if az != 0 {
		goto U
	}
	e = 542
	f = c
	goto a
G:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		e = ak
		f = c
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	as = 537
	if ar == 0 {
		aQ = as
		aR = c
		aS = n
		goto p
	}
	e = as
	f = c
	goto a
D:
	if ah&67108864 != 0 {
		d = c
		goto q
	}
	am = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[151])))
	N = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[152])))
	bo = *(*int32)(unsafe.Add(a, uint32(N)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bn, N, bo)
	a = m.M
	if p == 0 {
		goto V
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		g = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	g = p
	goto j
E:
	bm = m.Env.PyObject_GetAttr(m, l, ai)
	a = m.M
	n = bm
	goto F
V:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto s
	}
	bp = m.G20
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ao, bq)
	a = m.M
	if br != 0 {
		goto W
	}
	e = 542
	f = c
	goto a
s:
	ap = Fn11897(m, N)
	a = m.M
	if ap != 0 {
		g = ap
		goto j
	}
	e = 542
	f = c
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
S:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
X:
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
Y:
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
	o = P
	q = O
	ax = b + 56
	ay = 2
	goto T
U:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	d = az
	goto q
R:
	if aG < 2 {
		goto Z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH <= 1073741823 {
		goto aa
	}
	i = d
	goto h
Z:
	Q = 547
	R = 0
	r = Fn12172(m, d, R, R)
	a = m.M
	if r == R {
		e = Q
		f = d
		goto a
	}
	bu = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[150])))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aK == 0 {
		goto ab
	}
	bw = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l, aJ)
	a = m.M
	h = bw
ac:
	if h == 0 {
		goto v
	}
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if x == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = r
	S = x
	y = d
	goto n
aa:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	z = d
	T = d
	U = aI
	goto I
ab:
	bx = m.Env.PyObject_GetAttr(m, l, aJ)
	a = m.M
	h = bx
	goto ac
v:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if h == 0 {
		e = Q
		f = d
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		e = Q
		f = d
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	aP = 547
	if aO != 0 {
		e = aP
		f = d
		goto a
	}
	aQ = aP
	aR = d
	aS = h
	goto p
}
func Fn12312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, a1, b, a2, K, L, W, a3, a4, o, A, a5, a6, a7, B, X int32
	var q, Y, C, Z, a8, aa, ab, w, a9, D, ba, bb, bc, ac, ad, ae int32
	var bd, af, ag, ah, ai, aj, ak, al, c, am, be, E, bf, an, bg, ao int32
	var bh, bi, g, F, ap, bj, bk, aq, bl, ar, bm, bn, N, bo, as, O int32
	var bp, at, bq, br, e, bs, G, bt, au, bu, av, bv, bw, f, bx, aw int32
	var ax, ay, H, az, by, aA, aB, r, bz, bA, aC, aD, aE, aF, h, aG int32
	var aH, bB, x, bC, bD, bE, bF, bG, d, aI, aJ, aK, aL, bH, bI, P int32
	var bJ, bK, bL, bM, y, aM, aN, aO, bN, aP, bO, bP, aQ, bQ, Q, I int32
	var aR, bR, aS, bS, bT, R, i, j, k, l, n, aT, S, T, U, s int32
	var t, u, aU, aV, v, p, aW, aX, J, aY, aZ, z int32
	var bU, a0 int64
	_, _, _, _, _ = a7, a9, bc, bz, bQ
	V = 0
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	a2 = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	if l3 == V {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 77520
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 107899
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, D+107279, b)
	a = m.M
b:
	al = m.G1
	Fn11890(m, al+77429, 2051, al+1278)
	a = m.M
	z = 0
c:
	m.G0 = b + 80
	return z
d:
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		z = p
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aY {
		z = p
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aZ
	if aZ != 0 {
		z = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = p
	goto c
e:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		v = t
		p = u
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		v = t
		p = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	v = t
	p = u
	goto d
l:
	if S == 0 {
		v = T
		p = U
		goto d
	}
	s = S
	t = T
	u = U
	goto e
a:
	Fn11849(m, j)
	a = m.M
	Fn11849(m, l)
	a = m.M
	aT = m.G1
	Fn11890(m, aT+77429, n, aT+1278)
	a = m.M
	S = i
	T = k
	U = 0
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		E = q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = be
u:
	bf = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[156])))
	bg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ao == 0 {
		goto v
	}
	bh = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, E, an)
	a = m.M
	g = bh
w:
	F = 0
	if g != 0 {
		goto x
	}
	ap = 0
	i = ap
	j = ap
	k = c
	l = F
	n = 2060
	goto a
n:
	ae = 0
	bd = *(*int32)(unsafe.Add(a, uint32(C)+152))
	af = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, C, ae)
	a = m.M
	if af != 0 {
		c = af
		goto m
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		aj = ag
		goto y
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	aj = ai
y:
	ak = 0
	i = ak
	j = ae
	k = aj
	l = ak
	n = 2051
	goto a
z:
	if o == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
f:
	Y = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[154])))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[155])))
	if Z < 1 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if a8 != 12 {
		goto n
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[155]))) = ab
	w = *(*int32)(unsafe.Add(a, uint32(aa+1033060+ab<<2)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	a9 = m.Env.PyObject_Init(m, w, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, w)
	a = m.M
	c = w
	goto m
i:
	if l2 != 1 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	q = B
	goto f
j:
	a3 = m.G1
	a4 = Fn12076(m, l3, l1+l2<<2, b+64, b+76, l2, K, a3+77520)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a4 < 0 {
		goto z
	}
	if l2 != 0 {
		q = o
		goto f
	}
	if o != 0 {
		q = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 77520
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 107899
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, A+107279, b+32)
	a = m.M
	goto b
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = W + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto j
v:
	bi = m.Env.PyObject_GetAttr(m, E, an)
	a = m.M
	g = bi
	goto w
x:
	bj = m.G5
	if g == bj {
		goto C
	}
	bk = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[167])))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ar == 0 {
		goto D
	}
	bm = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, g, aq)
	a = m.M
	N = bm
E:
	if N != 0 {
		S = g
		T = c
		U = N
		goto l
	}
	i = g
	j = 0
	k = c
	l = F
	n = 2062
	goto a
C:
	bo = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[157])))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(O)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if at == 0 {
		goto F
	}
	bq = m.T0[at].(func(*base.Module, int32, int32) int32)(m, O, as)
	a = m.M
	e = bq
G:
	bs = m.G5
	G = 2063
	if e != 0 {
		goto H
	}
	i = bs
	j = 0
	k = c
	l = F
	n = G
	goto a
D:
	bn = m.Env.PyObject_GetAttr(m, g, aq)
	a = m.M
	N = bn
	goto E
F:
	br = m.Env.PyObject_GetAttr(m, O, as)
	a = m.M
	e = br
	goto G
H:
	bt = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[158])))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if av == 0 {
		goto I
	}
	bv = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	f = bv
J:
	bx = m.G5
	if f == 0 {
		i = bx
		j = e
		k = c
		l = F
		n = G
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ay = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[159])))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[160])))
	if az < 1 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if by != 20 {
		goto p
	}
	aA = m.G1
	aB = az + -1
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[160]))) = aB
	r = *(*int32)(unsafe.Add(a, uint32(aA+1033060+aB<<2)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(r))) = a0
	bz = m.Env.PyObject_Init(m, r, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, r)
	a = m.M
	h = r
K:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
L:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
M:
	bB = m.G2
	x = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[161])))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[162])))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[163])))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[164])))
	bG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[165])))
	d = Fn12095(m, bC, bB+6833, bD, h, bE, bF, bG)
	a = m.M
	if d == 0 {
		y = h
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(bI)
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	if bH == P {
		goto N
	}
	bJ = m.G1
	bK = m.G34
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+58699)
	a = m.M
	bM = m.G5
	i = bM
	j = d
	k = c
	l = P
	n = G
	goto a
I:
	bw = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	f = bw
	goto J
h:
	i = R
	j = 0
	k = c
	l = f
	n = aM
	goto a
N:
	aQ = m.G5
	bQ = Fn11906(m, d, aQ, b+64)
	a = m.M
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(Q)
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == Q {
		i = aQ
		j = d
		k = c
		l = Q
		n = G
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = m.G5
	if 1073741823 < aR {
		s = bR
		t = c
		u = I
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	bS = m.G5
	if aS != 0 {
		s = bS
		t = c
		u = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bT = m.G5
	s = bT
	t = c
	u = I
	goto e
g:
	aM = 2063
	aN = m.G1
	Fn11890(m, aN+36719, aM, aN+1278)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	bN = m.G5
	if 1073741823 < aO {
		R = bN
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	bO = m.G5
	if aP != 0 {
		R = bO
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	bP = m.G5
	R = bP
	goto h
p:
	bA = *(*int32)(unsafe.Add(a, uint32(H)+152))
	aC = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if aC != 0 {
		h = aC
		goto K
	}
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		y = aD
		goto g
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	y = aF
	goto g
}
func Fn12322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bz = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[153])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 78268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107899
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+107279, b)
	a = m.M
b:
	aQ = m.G1
	Fn11890(m, aQ+78246, 2165, aQ+1278)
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
	Q = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[170])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[171])))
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
	L = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[169])))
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
	aV = Fn12076(m, l3, l1+l2<<2, b+56, b+52, l2, w, aU+78268)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 78268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107899
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, s+107279, b+32)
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
	Fn11890(m, aN+78246, f, aN+1278)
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
	aq = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[169])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[172])))
	p = Fn12323(m, g, bw)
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
	aA = Fn11883(m, q, ay, az)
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
	ab = Fn12105(m, bl)
	a = m.M
	if ab < 0 {
		goto M
	}
	n = ab
	goto d
D:
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[151])))
	C = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[173])))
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
	ak = Fn11897(m, C)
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
