//go:build !arm64 && !amd64

package p117

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p116"
	"unsafe"
)

func Fn1326(m *base.Module) int32 {
	a := m.M
	var v, b, e, w, i, j, x, k, c, y, z, A, B, C, D, E int32
	var F, G, l, d, H, I, J, n, o, K, p, f, L, N, q, O int32
	var P, r, g, s, h, Q, t, u int32
	var R, S, T, U int64
	v = m.G0
	b = v - 48
	m.G0 = b
	e = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	R = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	i = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = k
	if k == 0 {
		goto a
	}
	c = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	l = m.Env.PyTuple_FromArray(m, b, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = l
	if l == 0 {
		goto a
	}
	d = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	n = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17]))) = p
	if p == 0 {
		goto a
	}
	f = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))) = q
	if q == 0 {
		goto a
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = m.G1
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[21]))) = r
	if r == 0 {
		goto a
	}
	g = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	s = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	U = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = t
	if t != 0 {
		u = 0
		goto b
	}
a:
	u = -1
b:
	m.G0 = b + 48
	return u
}
func Fn1551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a0, b, a1, D, E, T, a2, a3, l, F, U, G, V, n, a4 int32
	var W, X, a5, a6, a7, Y, Z, H, aa, y, I, p, J, ab, a8, K int32
	var a9, q, ac, ad, ba, bb, bc, ae, c, af, bd, L, be, r, ag, ah int32
	var bf, bg, bh, ai, e, bi, bj, z, h, aj, ak, al, am, bk, an, N int32
	var bl, ao, i, s, t, ap, aq, ar, d, as, at, au, av, aw, ax, ay int32
	var az, bm, aA, bn, O, bo, u, aB, aC, bp, bq, br, aD, aE, aF, o int32
	var j, aG, aH, aI, aJ, aK, aL, f, aM, A, aN, aO, bs, P, bt, v int32
	var aP, aQ, bu, bv, bw, aR, aS, aT, Q, aU, k, aV, bx, R, by, B int32
	var w, aW, g, C, aX, aY, aZ, x int32
	var bz int64
	_ = a7
	S = 0
	a0 = m.G0
	b = a0 - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	a1 = m.G1
	bz = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	if l3 == S {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D <= -1 {
		goto b
	}
	if D == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 49618
	a4 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	if -1 < l2 {
		goto F
	}
	W = n + 6849
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if -1 < l2 {
		goto H
	}
	X = n + 27185
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, n+122245, b)
	a = m.M
b:
	aZ = m.G1
	Fn1506(m, aZ+49586, 24, aZ+3853)
	a = m.M
	x = 0
c:
	m.G0 = b + 48
	return x
m:
	ab = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[29])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[30])))
	a9 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a8, K, a9)
	a = m.M
	if q == 0 {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		c = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
	c = q
n:
	af = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[29])))
	L = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[31])))
	be = *(*int32)(unsafe.Add(a, uint32(L)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bd, L, be)
	a = m.M
	if r == 0 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		e = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
	e = r
o:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G27
	if bi != bj {
		goto L
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aj + 1
M:
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ak + 1
N:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	bk = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[32])))
	if an == 0 {
		goto O
	}
	i = an
	s = z
	t = h
	ap = b + 32
	aq = 2
P:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
Q:
	d = m.Env.PyObject_Vectorcall(m, s, ap, aq, i)
	a = m.M
	if t == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d == 0 {
		goto h
	}
	bm = m.G5
	if d == bm {
		goto R
	}
	aA = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[29])))
	O = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[33])))
	bo = *(*int32)(unsafe.Add(a, uint32(O)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bn, O, bo)
	a = m.M
	if u == 0 {
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		f = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aB + 1
	f = u
t:
	aM = m.Env.PyObject_IsInstance(m, d, f)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM == -1 {
		goto T
	}
	if 1073741823 < A {
		goto u
	}
	aN = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if aM != 0 {
		goto U
	}
R:
	aO = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[29])))
	P = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[34])))
	bt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bs, P, bt)
	a = m.M
	if v == 0 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		R = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aP + 1
	R = v
v:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	B = by
	w = R
w:
	if 1073741823 < B {
		g = w
		goto d
	}
	aW = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		g = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = w
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C == 0 {
		x = g
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		x = g
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		x = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	x = g
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	J = p
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
	p = y
	goto e
W:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741824 <= aa {
		p = H
		goto e
	}
	y = H
	I = aa
	goto i
X:
	if l == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
k:
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto W
	default:
		goto E
	}
l:
	a2 = m.G1
	a3 = Fn1546(m, l3, l1+l2<<2, b+32, b+28, l2, D, a2+49618)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a3 < 0 {
		goto X
	}
	if l != 0 {
		J = l
		goto m
	}
	F = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if U < 1073741824 {
		y = F
		I = U
		goto i
	}
	p = F
	goto e
D:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	goto l
Y:
	G = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if V < 1073741824 {
		y = G
		I = V
		goto i
	}
	p = G
	goto e
F:
	W = n + 6388
	goto G
H:
	X = n + 122704
	goto I
a:
	aV = m.G1
	Fn1506(m, aV+49586, k, aV+3853)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	B = bx
	w = 0
	goto w
T:
	Q = 35
	if 1073741823 < A {
		k = Q
		goto a
	}
	aU = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		k = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = Q
	goto a
U:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS <= 1073741823 {
		goto aa
	}
	g = d
	goto d
x:
	g = 0
	goto d
h:
	aL = m.G1
	Fn1506(m, aL+49586, 34, aL+3853)
	a = m.M
	goto x
J:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto ab
	}
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, ad, bb)
	a = m.M
	if bc == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	ae = Fn1508(m, K)
	a = m.M
	if ae == 0 {
		goto h
	}
	c = ae
	goto n
f:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if j == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aK = m.G1
	Fn1506(m, aK+49586, 34, aK+3853)
	a = m.M
	goto x
K:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto z
	}
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, ah, bg)
	a = m.M
	if bh != 0 {
		goto ac
	}
	o = c
	j = 0
	goto f
z:
	ai = Fn1508(m, L)
	a = m.M
	if ai != 0 {
		e = ai
		goto o
	}
	o = c
	j = 0
	goto f
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
O:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	o = z
	j = e
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	bl = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[32])))
	if ao == N {
		o = c
		j = e
		goto f
	}
	i = ao
	s = c
	t = N
	ap = b + 36
	aq = -2147483647
	goto P
S:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto B
	}
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aC, bq)
	a = m.M
	if br != 0 {
		goto ad
	}
	k = 35
	goto a
B:
	aD = Fn1508(m, O)
	a = m.M
	if aD != 0 {
		f = aD
		goto t
	}
	k = 35
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
V:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto C
	}
	bu = m.G13
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, aQ, bv)
	a = m.M
	if bw != 0 {
		goto ae
	}
	k = 36
	goto a
C:
	aR = Fn1508(m, P)
	a = m.M
	if aR != 0 {
		R = aR
		goto v
	}
	k = 36
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aa:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	B = aT
	w = d
	goto w
}
func Fn2090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bc, c, bd, q, k, N, be, bf, bg, O, bh, bi, P, Q, x, bj int32
	var R, b, z, S, T, i, bk, bl, U, bm, A, V, B, W, C, X int32
	var D, Y, Z, bn, bo, bp, aa, ab, ac, ad, ae, af, ag, y, ah, ai int32
	var aj, bq, E, br, r, ak, al, bs, bt, bu, am, g, bv, an, bw, ao int32
	var bx, by, d, ap, aq, s, bz, bA, bB, e, ar, bC, as, at, bD, bE int32
	var bF, bG, bH, t, au, F, av, aw, ax, bI, bJ, G, H, ay, az, aA int32
	var aB, aC, u, l, aD, f, aE, aF, aG, aH, aI, aJ, bK, bL, bM, bN int32
	var aK, aL, aM, aN, aO, bO, aP, bP, aQ, bQ, aR, bR, bS, I, J, aS int32
	var v, aT, aU, aV, aW, aX, n, o, w, p, h, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, K, a7, a8, a9, L, bT, ba, j, bb int32
	_, _ = bg, bF
	bc = m.G0
	c = bc - 32
	m.G0 = c
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bd != 0 {
		bb = 0
		goto x
	}
	if l2 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if k != 0 {
		goto y
	}
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 115234
	be = m.G41
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, N+8717, c)
	a = m.M
a:
	L = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bT == L {
		j = L
		goto b
	}
	ba = m.G1
	Fn2086(m)
	a = m.M
	Fn1979(m, ba+35496, 100, ba+1287)
	a = m.M
	j = L
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1990(m, l0)
	a = m.M
	bb = j
x:
	m.G0 = c + 32
	return bb
y:
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bh = m.G28
	if O == bh {
		goto z
	}
	bi = m.G29
	if O != bi {
		goto A
	}
z:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		Q = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	Q = 0
B:
	b = k
	z = Q
	S = 0
C:
	T = c + 28
	i = S
D:
	if z != 0 {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bl = m.G28
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bk != bl {
		goto F
	}
	if U <= i {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(bm+i<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if V < 1073741824 {
		C = A
		X = V
		goto l
	}
	D = A
m:
	af = D
	ag = i + 1
G:
	y = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = af
	if y == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	aj = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[35])))
	E = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[36])))
	br = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bq, E, br)
	a = m.M
	if r == 0 {
		goto H
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		g = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
	g = r
n:
	bv = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[37])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ao == 0 {
		goto I
	}
	bx = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, g, an)
	a = m.M
	d = bx
J:
	if d != 0 {
		goto K
	}
	aU = g
	aV = 0
	aW = b
L:
	aX = 0
	n = aU
	o = aV
	w = aW
	p = aX
	h = aX
o:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if o == 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if p == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	if h == 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto a
	}
	K = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		a8 = K
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto a
	}
	a8 = a7
M:
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
c:
	aT = 0
	aU = aT
	aV = aT
	aW = v
	goto L
A:
	x = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if x == 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	R = *(*int32)(unsafe.Add(a, uint32(bj)+112))
	if R == 0 {
		v = x
		goto c
	}
	b = x
	z = R
	S = -1
	goto C
i:
	aS = 0
	n = aS
	o = I
	w = b
	p = J
	h = aS
	goto o
N:
	bO = m.G22
	aP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aP {
		goto O
	}
	bP = m.G22
	*(*int32)(unsafe.Add(a, uint32(bP))) = aP + 1
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	bQ = m.G22
	if 1073741823 < aQ {
		j = bQ
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	bR = m.G22
	if aR != 0 {
		j = bR
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	bS = m.G22
	j = bS
	goto b
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	ac = m.G21
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		j = ac
		goto b
	}
	ae = m.G21
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	j = ae
	goto b
E:
	Y = m.T0[z].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if Y != 0 {
		af = Y
		ag = i
		goto G
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto d
	}
	bn = m.G18
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = Fn2001(m, Z, bo)
	a = m.M
	if bp == 0 {
		v = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
	D = C
	goto m
F:
	if U <= i {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+16+i<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		D = B
		goto m
	}
	C = B
	X = W
	goto l
H:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto P
	}
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, al, bt)
	a = m.M
	if bu == 0 {
		v = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	am = Fn1982(m, E)
	a = m.M
	if am == 0 {
		v = b
		goto c
	}
	g = am
	goto n
I:
	by = m.Env.PyObject_GetAttr(m, g, an)
	a = m.M
	d = by
	goto J
K:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	bz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bz
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[38])))
	e = Fn1970(m, bB, T, -2147483647)
	a = m.M
	if e == s {
		I = s
		J = d
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	as = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if as == 0 {
		at = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = at + 63762
		bD = m.G11
		bE = *(*int32)(unsafe.Add(a, uint32(bD)))
		bF = m.Env.PyErr_Format(m, bE, at+61685, c+16)
		a = m.M
		n = 0
		o = s
		w = b
		p = d
		h = e
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	t = m.Env.PyObject_VectorcallMethod(m, bH, c+24, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto j
	}
	F = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		aw = F
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto j
	}
	aw = av
R:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if t == 0 {
		I = s
		J = d
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G27
	if bI == bJ {
		goto S
	}
	aC = -2147483647
	u = d
	l = 0
	aD = T
T:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	f = Fn1970(m, u, aD, aC)
	a = m.M
	if l == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if f == 0 {
		v = b
		goto c
	}
	bK = m.G22
	if f == bK {
		goto u
	}
	bL = m.G21
	if f == bL {
		goto u
	}
	bM = m.G5
	if f != bM {
		goto U
	}
u:
	bN = m.G22
	aM = base.B2i32(f == bN)
V:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if aM == 0 {
		i = ag
		goto D
	}
	goto N
S:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
W:
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = az + 1
X:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aC = 2
	u = G
	l = H
	aD = c + 24
	goto T
U:
	aK = 0
	aL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aL < aK {
		I = f
		J = aK
		goto i
	}
	aM = aL
	goto V
}
func Fn2579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, O, aA, p, P, v, Q, w, R, x, aB, aC, y, S, z int32
	var T, q, aD, aE, aF, A, aG, aH, U, B, C, V, aI, W, X, D int32
	var f, g, aJ, aK, aL, aM, Y, c, d, i, aN, Z, aO, aP, aQ, E int32
	var aR, aS, aa, aT, aU, ab, aV, r, F, ac, ad, ae, af, j, aW, ag int32
	var G, H, I, aX, aY, J, ah, aZ, K, a0, a1, ai, a2, a3, a4, a5 int32
	var a6, a7, a8, aj, a9, ba, ak, bb, L, bc, bd, be, bf, bg, al, bh int32
	var bi, bj, bk, bl, bm, am, bn, bo, bp, bq, br, bs, an, ao, N, bt int32
	var bu, h, ap, e, aq, ar, as, at, k, s, bv, bw, bx, t, au, av int32
	var u, aw, ax, ay, l int32
	var by int64
	var bz, bA, n, o float64
	_, _ = aF, bx
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	by = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	if l3 == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto e
	}
	if p == 0 {
		goto m
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto n
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 44487
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+122245, b)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ay = m.G1
	Fn2452(m, ay+44478, 35, ay+2445)
	a = m.M
	l = 0
g:
	m.G0 = b + 80
	return l
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 44487
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, s+122245, b+32)
	a = m.M
	goto e
t:
	k = f + 2
	goto d
u:
	k = f + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = m.G25
	if i != aN {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = m.G25
	if Z != aO {
		goto w
	}
	bz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aP = m.G22
	if base.F64_ne(bA, bz) != 0 {
		goto b
	}
	e = aP
a:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c == 0 {
		l = e
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		l = e
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		l = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = e
	goto g
p:
	U = (2 - l2) & 3
	if U == 0 {
		D = l2
		goto x
	}
	B = l2
	C = b + 72 + l2<<2
	V = U
y:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if aI == 0 {
		k = B
		goto d
	}
	W = B + 1
	X = V + -1
	if X != 0 {
		B = W
		C = C + 4
		V = X
		goto y
	}
	D = W
x:
	if uint32(l2+1) < 3 {
		goto h
	}
	f = D
	g = b + 72 + D<<2
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ == 0 {
		k = f
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aK != 0 {
		goto A
	}
	k = f + 1
	goto d
q:
	A = 0
	aG = m.G1
	aH = Fn2566(m, l3, P, b+56, A, b+72, l2, p, aG+44487, A)
	a = m.M
	if aH < A {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto h
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	aB = m.G1
	aC = Fn2566(m, l3, P, b+56, x, b+72, l2, p, aB+44487, x)
	a = m.M
	if aC < x {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto n
A:
	aL = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aL == 0 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aM == 0 {
		goto u
	}
	Y = f + 4
	if Y != 2 {
		f = Y
		g = g + 16
		goto z
	}
	goto h
j:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 1
	e = h
	goto a
k:
	bu = m.G21
	h = bu
	goto j
l:
	bt = m.G22
	if N == 0 {
		h = bt
		goto j
	}
	goto k
c:
	an = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if an != 0 {
		e = an
		goto a
	}
	ao = m.G1
	Fn2452(m, ao+44478, 37, ao+2445)
	a = m.M
	e = 0
	goto a
F:
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = br - bs
	goto l
G:
	bl = m.G31
	if i != bl {
		goto c
	}
	bm = m.G22
	if d == c {
		e = bm
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G31
	if am != bn {
		goto H
	}
	bo = Fn2581(m, d, c)
	a = m.M
	e = bo
	goto a
I:
	bj = m.G31
	if ak != bj {
		goto c
	}
	bk = Fn2580(m, d, c)
	a = m.M
	e = bk
	goto a
b:
	bi = m.G21
	e = bi
	goto a
v:
	aT = m.G24
	if i != aT {
		goto J
	}
	aU = m.G22
	if d == c {
		e = aU
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G24
	if ab != aV {
		goto K
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != F {
		goto L
	}
	j = int32(uint32(r) >> 3)
M:
	aW = m.G22
	if j == 0 {
		h = aW
		goto j
	}
	if j == 1 {
		goto F
	}
	ag = j<<2 + 8
	G = j
	H = d + ag
	I = c + ag
N:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aX - aY
	if uint32(G) < 2 {
		N = J
		goto l
	}
	ah = -4
	if J == 0 {
		G = G + -1
		H = H + ah
		I = I + ah
		goto N
	}
	N = J
	goto l
w:
	aQ = m.G24
	if Z != aQ {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(E) {
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = m.G22
	if base.F64_ne(n, base.F64_convert_i32_s(aR*(1-E&3))) != 0 {
		goto b
	}
	e = aS
	goto a
O:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(n)<<1) {
		goto b
	}
	aa = E & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto P
	}
	if 1 < uint32(aa) {
		goto b
	}
	if base.F64_lt(n, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
P:
	if aa == 0 {
		goto b
	}
	if base.F64_gt(n, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
J:
	a2 = m.G26
	if i != a2 {
		goto Q
	}
	a3 = m.G22
	if d == c {
		e = a3
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G26
	if a4 != a5 {
		goto c
	}
	a6 = m.G21
	a7 = m.G22
	a8 = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if a8 != 0 {
		goto R
	}
	aj = a6
S:
	e = aj
	goto a
K:
	aZ = m.G25
	if ab != aZ {
		goto c
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(K) {
		goto T
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = m.G22
	if base.F64_ne(o, base.F64_convert_i32_s(a0*(1-K&3))) != 0 {
		goto b
	}
	e = a1
	goto a
L:
	ac = 3
	ad = r & ac
	if ad != F&ac {
		goto k
	}
	ae = 3
	af = int32(uint32(r) >> (uint(ae) % 32))
	if base.B2i32(af-int32(uint32(F)>>(uint(ae)%32)) != 0)&base.B2i32(ad != 1) != 0 {
		goto k
	}
	j = af
	goto M
T:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(o)<<1) {
		goto b
	}
	ai = K & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto U
	}
	if 1 < uint32(ai) {
		goto b
	}
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
U:
	if ai == 0 {
		goto b
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Q:
	a9 = m.G30
	if i != a9 {
		goto G
	}
	ba = m.G22
	if d == c {
		e = ba
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G30
	if ak != bb {
		goto I
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != bc {
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bd != be {
		goto b
	}
	bf = m.G22
	if L == 1 {
		e = bf
		goto a
	}
	bg = m.G22
	al = 16
	bh = m.Env.Memcmp(m, d+al, c+al, L)
	a = m.M
	if bh == 0 {
		e = bg
		goto a
	}
	goto b
R:
	aj = a7
	goto S
H:
	bp = m.G30
	if am != bp {
		goto c
	}
	bq = Fn2582(m, d, c)
	a = m.M
	e = bq
	goto a
}
func Fn2659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, a0, g, G, H, e, I, a1, c, J, h, K, L, x, N, a2 int32
	var O, P, o, a3, y, a4, a5, a6, Q, a7, R, S, T, U, V, W int32
	var X, b, Y, Z, a8, k, a9, ba, bb, bc, aa, ab, d, B, ac, bd int32
	var ad, be, ae, bf, af, bg, bh, ag, ah, ai, p, bi, bj, bk, bl, q int32
	var bm, aj, bn, ak, bo, bp, al, C, am, bq, an, br, f, ao, ap, bs int32
	var aq, bt, ar, bu, bv, as, z, D, at, au, av, aw, r, bw, bx, by int32
	var bz, s, bA, ax, bB, ay, bC, bD, az, E, aA, aB, aC, aD, aE, aF int32
	var aG, aH, t, u, aI, aJ, A, aK, aL, aM, aN, v, aO, i, j, aP int32
	var aQ, l, n, aR, aS, aT, aU, aV, aW, aX, aY, w int32
	var aZ int64
	_, _ = a3, a6
	F = 0
	a0 = m.G0
	g = a0 - 32
	m.G0 = g
	G = 2
	if G < l2 {
		goto x
	}
	H = G
y:
	e = m.Env.PyTuple_FromArray(m, l1+8, H+-2)
	a = m.M
	if e == 0 {
		w = F
		goto c
	}
	if l3 == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto g
	}
	if I == 0 {
		goto f
	}
	a1 = m.G1
	Fn2647(m, a1+92332, l3)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q < 1073741824 {
		goto z
	}
h:
	X = m.G1
	Fn2452(m, X+88851, 287, X+2445)
	a = m.M
	w = F
c:
	m.G0 = g + 32
	return w
x:
	H = l2
	goto y
d:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aX {
		w = n
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		w = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	w = n
	goto c
l:
	l = aQ
	n = 0
	goto d
a:
	aP = m.G1
	Fn2452(m, aP+88851, i, aP+2445)
	a = m.M
	aQ = j
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		k = e
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = a8
B:
	a9 = m.G22
	if k == a9 {
		goto n
	}
	ba = m.G21
	if k == ba {
		goto n
	}
	bb = m.G5
	if k != bb {
		goto C
	}
n:
	bc = m.G22
	ab = base.B2i32(k == bc)
D:
	d = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ab != 0 {
		goto E
	}
	if d != 0 {
		goto F
	}
	i = 289
	j = b
	goto a
z:
	W = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto h
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+152))
	R = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if R != 0 {
		b = R
		goto m
	}
	S = 287
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		i = S
		j = T
		goto a
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	i = S
	j = V
	goto a
f:
	if l2 < 2 {
		goto G
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
H:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
I:
	L = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[42])))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[43])))
	if N < 1 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if a2 != 16 {
		goto o
	}
	O = m.G1
	P = N + -1
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[43]))) = P
	o = *(*int32)(unsafe.Add(a, uint32(O+915796+P<<2)+1568))
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(o))) = aZ
	a3 = m.Env.PyObject_Init(m, o, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	b = o
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 92332
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y + 6849
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y + 27185
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, y+122245, g)
	a = m.M
	goto g
C:
	aa = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= aa {
		ab = aa
		goto D
	}
	i = 288
	j = b
	goto a
b:
	aO = m.G1
	Fn2452(m, aO+88851, v, aO+2445)
	a = m.M
	aQ = b
	goto l
p:
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	v = aN
	goto b
q:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		v = A
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		v = A
		goto b
	}
	aM = d
	aN = A
	goto p
e:
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		l = b
		n = u
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		l = b
		n = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = b
	n = u
	goto d
r:
	aH = m.G1
	Fn2452(m, aH+88851, aG, aH+2445)
	a = m.M
	t = aF
	u = 0
	goto e
J:
	if 1073741823 < z {
		v = 294
		goto b
	}
	aD = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	aE = 294
	if aD != 0 {
		v = aE
		goto b
	}
	aM = f
	aN = aE
	goto p
s:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		t = E
		u = aA
		goto e
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	t = E
	u = aC
	goto e
E:
	if d != 0 {
		goto K
	}
	i = 294
	j = b
	goto a
F:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		ad = B
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = bd
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	be = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[44])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if af == 0 {
		goto M
	}
	bg = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, d)
	a = m.M
	ag = bg
N:
	if 0 <= ag {
		goto O
	}
	A = 289
	goto q
M:
	bh = m.Env.PyObject_SetAttr(m, c, ae, d)
	a = m.M
	ag = bh
	goto N
O:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	p = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	q = Fn2444(m, p+768972, bi, b, bj, bk, bl)
	a = m.M
	if q == 0 {
		i = 290
		j = b
		goto a
	}
	bm = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[49])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if ak == 0 {
		goto P
	}
	bo = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, q)
	a = m.M
	al = bo
Q:
	if 0 <= al {
		E = q
		goto s
	}
	aF = q
	aG = 292
	goto r
P:
	bp = m.Env.PyObject_SetAttr(m, c, aj, q)
	a = m.M
	al = bp
	goto Q
K:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		an = C
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = am + 1
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = bq
R:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = an
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = m.Env.PyNumber_Add(m, d, br)
	a = m.M
	if f == 0 {
		A = 294
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bs = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[44])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+76))
	if ar == 0 {
		goto S
	}
	bu = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, f)
	a = m.M
	as = bu
T:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if as < 0 {
		goto J
	}
	if 1073741823 < z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
U:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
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
	r = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45])))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[46])))
	by = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[47])))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	s = Fn2444(m, r+768988, bw, b, bx, by, bz)
	a = m.M
	if s != 0 {
		goto V
	}
	i = 295
	j = b
	goto a
S:
	bv = m.Env.PyObject_SetAttr(m, c, aq, f)
	a = m.M
	as = bv
	goto T
V:
	bA = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[49])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if ay == 0 {
		goto W
	}
	bC = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, s)
	a = m.M
	az = bC
X:
	if 0 <= az {
		E = s
		goto s
	}
	aF = s
	aG = 297
	goto r
W:
	bD = m.Env.PyObject_SetAttr(m, c, ax, s)
	a = m.M
	az = bD
	goto X
}
func Fn2669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, aV, b, d, aW, aX, x, aY, aZ, a0, R, g, S, a1, a2, a3 int32
	var a4, T, a5, a6, a7, U, a8, a9, V, ba, W, X, Y, Z, h, aa int32
	var ab, bb, bc, y, z, ac, ad, bd, o, p, k, A, B, ae, af, be int32
	var bf, bg, ag, ah, ai, c, C, D, bh, bi, bj, bk, bl, E, aj, bm int32
	var ak, F, al, bn, am, an, bo, G, bp, H, ao, bq, I, br, bs, J int32
	var ap, K, aq, ar, bt, q, as, at, au, av, aw, f, bu, bv, ax, L int32
	var ay, N, az, aA, aB, bw, r, bx, aC, aD, s, by, aE, aF, aG, bz int32
	var bA, l, bB, bC, bD, O, i, bE, bF, n, bG, bH, bI, P, j, bJ int32
	var bK, aH, bL, bM, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, bN, t int32
	var aS, aT, e, bO, bP, u, bQ, aU, v, Q int32
	_, _ = a3, a7
	w = 0
	aV = m.G0
	b = aV - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aW {
	case 0:
		goto u
	case 1:
		goto v
	default:
		Q = w
	}
j:
	m.G0 = b + 48
	return Q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2466(m, l0)
	a = m.M
	Q = v
	goto j
a:
	Fn2427(m, e)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2427(m, bO)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn2427(m, bP)
	a = m.M
	u = 0
	Fn2427(m, u)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bQ == u {
		v = u
		goto b
	}
	aU = m.G1
	Fn2652(m)
	a = m.M
	Fn2452(m, aU+35496, 332, aU+2445)
	a = m.M
	v = u
	goto b
k:
	if D == 0 {
		goto w
	}
	bh = m.Env.PyDict_Size(m, c)
	a = m.M
	if C == bh {
		goto x
	}
	bi = m.G1
	bj = m.G6
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.Env.PyErr_SetString(m, bk, bi+48271)
	a = m.M
	q = -1
e:
	switch q + 1 {
	case 0:
		e = c
		goto a
	case 1:
		goto f
	default:
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bx
	if r == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = by
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	if s == aE {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = m.Env.PyObject_Str(m, bA)
	a = m.M
	if l != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = c
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	c = ag
	C = ah
	D = ai
	goto k
n:
	ag = h
	ah = 0
	ai = Z
	goto m
v:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	be = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	if l2 == af {
		e = ae
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c = ae
	C = bg
	D = bf
	goto k
u:
	aX = m.G5
	if l2 == aX {
		goto z
	}
	x = 0
	if l2 == x {
		e = x
		goto a
	}
	aY = m.G1
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	m.Env.PyErr_SetString(m, a0, aY+36199)
	a = m.M
	e = x
	goto a
z:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == 0 {
		S = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = S + 115234
		a1 = m.G41
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
		a3 = m.Env.PyErr_Format(m, a2, S+8717, b)
		a = m.M
		e = R
		goto a
	}
	a4 = m.G5
	if g == a4 {
		T = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 19817
		a5 = m.G4
		a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
		a7 = m.Env.PyErr_Format(m, a6, T+122409, b+16)
		a = m.M
		e = 0
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = m.G9
	a9 = m.G1
	if U == a8 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[52])))
	ba = m.G33
	if U != ba {
		goto B
	}
A:
	W = m.Env.PyDict_Size(m, g)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X <= 1073741823 {
		goto C
	}
	k = g
	A = W
	B = 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if k != 0 {
		ag = k
		ah = A
		ai = B
		goto m
	}
	e = 0
	goto a
B:
	if V == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Z = 0
	h = m.Env.PyObject_VectorcallMethod(m, V, b+20, int32(-2147483647), Z)
	a = m.M
	if h != 0 {
		goto E
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	e = aa
	goto a
C:
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = X + Y
	k = g
	A = W
	B = Y
	goto o
c:
	k = o
	A = p
	B = 0
	goto o
D:
	bd = m.Env.PyObject_GetIter(m, g)
	a = m.M
	o = bd
	p = 0
	goto c
E:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bb = m.G29
	if ab == bb {
		goto n
	}
	bc = m.G28
	if ab == bc {
		goto n
	}
	y = m.Env.PyObject_GetIter(m, h)
	a = m.M
	z = 0
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		o = y
		p = z
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		o = y
		p = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = y
	p = z
	goto c
d:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+87)))
	if bv&4 == 0 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ax != 2 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
H:
	N = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < az {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = az + 1
I:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	goto l
f:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		v = au
		goto b
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	v = aw
	goto b
w:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G29
	if an != bo {
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp <= G {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(c+G<<2+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if ao < 1073741824 {
		K = H
		aq = ao
		goto r
	}
	f = H
	goto d
x:
	bl = m.Env.PyDict_Next(m, c, b+40, b+20, b+44)
	a = m.M
	if bl == 0 {
		q = 0
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aj {
		ak = E
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aj + 1
	bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = bm
K:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < al {
		am = F
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = al + 1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	am = bn
L:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	q = 1
	goto e
M:
	ar = m.Env.PyIter_Next(m, c)
	a = m.M
	if ar != 0 {
		f = ar
		goto d
	}
	bt = Fn2670(m)
	a = m.M
	q = bt
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
	f = K
	goto d
J:
	bq = m.G28
	if an != bq {
		goto M
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br <= I {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I + 1
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(bs+I<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741824 <= ap {
		f = J
		goto d
	}
	K = J
	aq = ap
	goto r
F:
	bw = Fn2672(m, f, b+36, b+32)
	a = m.M
	if bw != 0 {
		e = c
		goto a
	}
	goto l
G:
	if ax < 0 {
		e = c
		goto a
	}
	Fn2671(m, f)
	a = m.M
	e = c
	goto a
y:
	bB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[51])))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bD = m.G26
	if bC != bD {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	i = l
O:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = m.Env.PyObject_Repr(m, bF)
	a = m.M
	if n != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	e = c
	goto a
N:
	O = Fn2656(m, l, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	if O == 0 {
		e = c
		goto a
	}
	i = O
	goto O
P:
	bG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[51])))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bI = m.G26
	if bH != bI {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	j = n
R:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aJ = 25
	aK = 31
	aL = 2
	aM = 7
	aN = Fn2657(m, b+20, 3, bL+bM+1, aI<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(aI)>>(uint(aL)%32))&aM|(aH<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(aH)>>(uint(aL)%32))&aM))
	a = m.M
	if aN == 0 {
		e = c
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto s
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto t
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C
	bN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bN
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Q = aN
	goto j
Q:
	P = Fn2656(m, n, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	if P == 0 {
		e = c
		goto a
	}
	j = P
	goto R
}
func Fn3005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, R, aS, r, S, B, T, C, U, D, aT, aU, E, V, F int32
	var W, s, aV, aW, aX, G, aY, aZ, X, H, I, Y, a0, Z, aa, J int32
	var i, j, a1, a2, a3, a4, ab, c, ac, g, ad, a5, K, a6, n, ae int32
	var af, a7, a8, a9, ag, d, ba, ah, bb, ai, bc, bd, e, t, aj, be int32
	var bf, L, N, ak, al, am, an, k, o, ao, ap, aq, u, ar, as, at int32
	var au, av, aw, bg, bh, bi, ax, bj, bk, ay, az, aA, aB, aC, l, aD int32
	var aE, O, aF, f, aG, bl, v, P, Q, aH, h, w, aI, aJ, x, aK int32
	var aL, p, y, bm, bn, bo, z, aM, aN, A, aO, aP, aQ, q int32
	var bp int64
	_, _ = aX, bo
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bp = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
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
	S = l1 + l2<<2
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 62846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27185
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+122245, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aQ = m.G1
	Fn2709(m, aQ+62833, 1267, aQ+4148)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 62846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27185
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, y+122245, b+32)
	a = m.M
	goto c
y:
	p = i + 2
	goto b
z:
	p = i + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
A:
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[56])))
	K = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[57])))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, K, a6)
	a = m.M
	if n == 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		d = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
	d = n
m:
	ba = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[58])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ai == 0 {
		goto C
	}
	bc = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	e = bc
D:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto E
	}
	if 1073741823 < t {
		goto n
	}
	aj = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = m.G27
	if be == bf {
		goto F
	}
	k = 0
	o = e
	ao = b + 68
	ap = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aq = 0
	u = Fn2720(m, o, ao, ap, aq)
	a = m.M
	if k == aq {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if u != 0 {
		goto H
	}
	f = 1277
a:
	aG = m.G1
	Fn2709(m, aG+62833, f, aG+4148)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	v = 0
	P = c
	Q = bl
I:
	if 1073741823 < Q {
		h = v
		goto i
	}
	aH = Q + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	if aH != 0 {
		h = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		q = h
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		q = h
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = h
	goto e
p:
	X = (2 - l2) & 3
	if X == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 56 + l2<<2
	Y = X
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a0 == 0 {
		p = H
		goto b
	}
	Z = H + 1
	aa = Y + -1
	if aa != 0 {
		H = Z
		I = I + 4
		Y = aa
		goto K
	}
	J = Z
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 56 + J<<2
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		p = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto M
	}
	p = i + 1
	goto b
v:
	G = 0
	aY = m.G1
	aZ = Fn2835(m, l3, S, b+64, G, b+56, l2, r, aY+62846, G)
	a = m.M
	if aZ < G {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = 0
	aT = m.G1
	aU = Fn2835(m, l3, S, b+64, D, b+56, l2, r, aT+62846, D)
	a = m.M
	if aU < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto z
	}
	ab = i + 4
	if ab != 2 {
		i = ab
		j = j + 16
		goto L
	}
	goto f
B:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto q
	}
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, af, a8)
	a = m.M
	if a9 != 0 {
		goto R
	}
	f = 1277
	goto a
q:
	ag = Fn2728(m, K)
	a = m.M
	if ag != 0 {
		d = ag
		goto m
	}
	f = 1277
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	bd = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	e = bd
	goto D
E:
	O = 1277
	if 1073741823 < t {
		f = O
		goto a
	}
	aF = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		f = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = O
	goto a
F:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
S:
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
T:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	k = N
	o = L
	ao = b + 64
	ap = 3
	goto G
H:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[59])))
	bi = m.Env.PyObject_HasAttrWithError(m, c, bh)
	a = m.M
	switch bi + 1 {
	case 0:
		f = 1278
		goto a
	case 1:
		goto U
	default:
		l = c
	}
V:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if aD <= 1073741823 {
		goto W
	}
	h = l
	goto i
U:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ay = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	if ay == 0 {
		f = 1279
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	l = ay
	goto V
W:
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	v = l
	P = l
	Q = aE
	goto I
}
func Fn3006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, R, aS, r, S, B, T, C, U, D, aT, aU, E, V, F int32
	var W, s, aV, aW, aX, G, aY, aZ, X, H, I, Y, a0, Z, aa, J int32
	var i, j, a1, a2, a3, a4, ab, c, ac, g, ad, a5, K, a6, n, ae int32
	var af, a7, a8, a9, ag, d, ba, ah, bb, ai, bc, bd, e, t, aj, be int32
	var bf, L, N, ak, al, am, an, k, o, ao, ap, aq, u, ar, as, at int32
	var au, av, aw, bg, bh, bi, ax, bj, bk, ay, az, aA, aB, aC, l, aD int32
	var aE, O, aF, f, aG, bl, v, P, Q, aH, h, w, aI, aJ, x, aK int32
	var aL, p, y, bm, bn, bo, z, aM, aN, A, aO, aP, aQ, q int32
	var bp int64
	_, _ = aX, bo
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bp = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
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
	S = l1 + l2<<2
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 67444
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27185
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+122245, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aQ = m.G1
	Fn2709(m, aQ+67431, 1282, aQ+4148)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 67444
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27185
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, y+122245, b+32)
	a = m.M
	goto c
y:
	p = i + 2
	goto b
z:
	p = i + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
A:
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[56])))
	K = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[57])))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, K, a6)
	a = m.M
	if n == 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		d = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
	d = n
m:
	ba = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[60])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ai == 0 {
		goto C
	}
	bc = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	e = bc
D:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto E
	}
	if 1073741823 < t {
		goto n
	}
	aj = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = m.G27
	if be == bf {
		goto F
	}
	k = 0
	o = e
	ao = b + 68
	ap = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aq = 0
	u = Fn2720(m, o, ao, ap, aq)
	a = m.M
	if k == aq {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if u != 0 {
		goto H
	}
	f = 1292
a:
	aG = m.G1
	Fn2709(m, aG+67431, f, aG+4148)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	v = 0
	P = c
	Q = bl
I:
	if 1073741823 < Q {
		h = v
		goto i
	}
	aH = Q + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	if aH != 0 {
		h = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		q = h
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		q = h
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = h
	goto e
p:
	X = (2 - l2) & 3
	if X == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 56 + l2<<2
	Y = X
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a0 == 0 {
		p = H
		goto b
	}
	Z = H + 1
	aa = Y + -1
	if aa != 0 {
		H = Z
		I = I + 4
		Y = aa
		goto K
	}
	J = Z
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 56 + J<<2
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		p = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto M
	}
	p = i + 1
	goto b
v:
	G = 0
	aY = m.G1
	aZ = Fn2835(m, l3, S, b+64, G, b+56, l2, r, aY+67444, G)
	a = m.M
	if aZ < G {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = 0
	aT = m.G1
	aU = Fn2835(m, l3, S, b+64, D, b+56, l2, r, aT+67444, D)
	a = m.M
	if aU < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto z
	}
	ab = i + 4
	if ab != 2 {
		i = ab
		j = j + 16
		goto L
	}
	goto f
B:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto q
	}
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, af, a8)
	a = m.M
	if a9 != 0 {
		goto R
	}
	f = 1292
	goto a
q:
	ag = Fn2728(m, K)
	a = m.M
	if ag != 0 {
		d = ag
		goto m
	}
	f = 1292
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	bd = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	e = bd
	goto D
E:
	O = 1292
	if 1073741823 < t {
		f = O
		goto a
	}
	aF = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		f = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = O
	goto a
F:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
S:
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
T:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	k = N
	o = L
	ao = b + 64
	ap = 3
	goto G
H:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[59])))
	bi = m.Env.PyObject_HasAttrWithError(m, c, bh)
	a = m.M
	switch bi + 1 {
	case 0:
		f = 1293
		goto a
	case 1:
		goto U
	default:
		l = c
	}
V:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if aD <= 1073741823 {
		goto W
	}
	h = l
	goto i
U:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ay = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	if ay == 0 {
		f = 1294
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	l = ay
	goto V
W:
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	v = l
	P = l
	Q = aE
	goto I
}
func Fn3033(m *base.Module) int32 {
	a := m.M
	var T, b, w, c, s, U, V, W, X, Y, x, o, Z, aa, ab, ac int32
	var ad, ae, y, p, af, ag, ah, ai, aj, ak, z, q, al, am, an, ao int32
	var ap, aq, A, f, ar, as, at, au, av, aw, ax, ay, az, B, g, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, C, r, aJ, aK, aL, aM, aN, aO int32
	var D, e, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, E, k int32
	var a1, a2, a3, a4, a5, a6, a7, a8, F, h, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, G, i, bi, bj, bk, bl, bm, bn, bo, bp, bq, H, d int32
	var br, bs, bt, bu, bv, bw, bx, by, I, bz, bA, bB, bC, J, l, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, K, n, bL, bM, bN, bO, bP, bQ, bR int32
	var L, j, bS, bT, bU, bV, bW, bX, bY, bZ, b0, N, O, P, u, Q int32
	var v, R, S, t int32
	T = m.G0
	b = T - 112
	m.G0 = b
	w = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = w
		goto b
	}
	s = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	X = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[64])))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
	x = Fn3046(m, b+60, b+64, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66]))) = x
	if x == 0 {
		goto a
	}
	o = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	y = Fn3046(m, b+56, b+64, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))) = y
	if y == 0 {
		goto a
	}
	p = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	z = Fn3046(m, b+52, b+64, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78]))) = z
	if z == 0 {
		goto a
	}
	q = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[80])))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[81])))
	A = Fn3046(m, b+48, b+64, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[82]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	B = Fn3046(m, b+44, b+64, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))) = B
	if B == 0 {
		goto a
	}
	g = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	C = Fn3046(m, b+40, b+64, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92]))) = C
	if C == 0 {
		goto a
	}
	r = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[96])))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97])))
	D = Fn3046(m, b+36, b+64, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[98]))) = D
	if D == 0 {
		goto a
	}
	e = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	E = Fn3046(m, b+32, b+64, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108]))) = E
	if E == 0 {
		goto a
	}
	k = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	F = Fn3046(m, b+28, b+64, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	G = Fn3046(m, b+24, b+64, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	H = Fn3046(m, b+20, b+64, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127]))) = H
	if H == 0 {
		goto a
	}
	d = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	J = Fn3046(m, b+16, b+64, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137]))) = J
	if J == 0 {
		goto a
	}
	l = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140])))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[141])))
	K = Fn3046(m, b+12, b+64, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142]))) = K
	if K == 0 {
		goto a
	}
	n = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144])))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	L = Fn3046(m, b+8, b+64, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146]))) = L
	if L == 0 {
		goto a
	}
	j = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	N = Fn3046(m, b+4, b+64, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152]))) = N
	if N == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		t = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	u = 0
	if P == u {
		S = u
		goto c
	}
	t = u
b:
	m.G0 = b + 112
	return t
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = S
	goto b
a:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		t = w
		goto b
	}
	v = -1
	R = Q + v
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		t = v
		goto b
	}
	S = v
	goto c
}
func Fn3614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, K, aM, t, L, A, N, B, O, aN, aO, C, P, D, Q int32
	var u, aP, aQ, aR, aS, aT, R, E, F, S, aU, T, U, G, l, n int32
	var aV, aW, aX, aY, V, aZ, W, e, d, a0, X, a1, a2, c, Y, a3 int32
	var p, a4, a5, H, a6, a7, a8, a9, g, ba, bb, bc, bd, be, I, Z int32
	var aa, q, ab, ac, v, bf, ad, bg, ae, bh, bi, f, bj, af, bk, ag int32
	var bl, bm, o, bn, bo, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, h, ax, ay, az, aA, aB, J, i, j, aC, aD int32
	var k, w, aE, aF, r, x, bp, bq, br, y, aG, aH, z, aI, aJ, aK int32
	var s int32
	var bs int64
	_, _ = aR, br
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	bs = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 54693
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27185
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, u+122245, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aK = m.G1
	Fn3370(m, aK+54675, 1455, aK+3301)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 54693
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27185
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, x+122245, b+32)
	a = m.M
	goto c
B:
	r = l + 2
	goto b
C:
	r = l + 3
	goto b
f:
	aZ = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[155])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if X == 0 {
		goto D
	}
	a1 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	c = a1
E:
	Y = 1459
	if c == 0 {
		h = Y
		goto a
	}
	a3 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[156])))
	a4 = m.G5
	if p != a4 {
		goto F
	}
	a5 = m.G5
	if c != a5 {
		goto g
	}
	q = 1
h:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == 0 {
		goto G
	}
	if 1073741823 < v {
		i = e
		j = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	i = e
	j = d
i:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		k = i
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		k = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = i
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		s = k
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		s = k
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		s = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	s = k
	goto e
o:
	R = (2 - l2) & 3
	if R == 0 {
		G = l2
		goto H
	}
	E = l2
	F = b + 56 + l2<<2
	S = R
I:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if aU == 0 {
		r = E
		goto b
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		E = T
		F = F + 4
		S = U
		goto I
	}
	G = T
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = G
	n = b + 56 + G<<2
J:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if aV == 0 {
		r = l
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aW != 0 {
		goto K
	}
	r = l + 1
	goto b
y:
	aS = m.G1
	aT = Fn3462(m, l3, L, b+64, b+56, l2, t, aS+54693)
	a = m.M
	if aT < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aN = m.G1
	aO = Fn3462(m, l3, L, b+64, b+56, l2, t, aN+54693)
	a = m.M
	if aO < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
K:
	aX = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aX == 0 {
		goto B
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if aY == 0 {
		goto C
	}
	V = l + 4
	if V != 2 {
		l = V
		n = n + 16
		goto J
	}
	goto f
D:
	a2 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	c = a2
	goto E
p:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3370(m, aA+54675, az, aA+3301)
	a = m.M
	J = 0
	if aB == J {
		k = J
		goto k
	}
	i = J
	j = aB
	goto i
a:
	ax = m.G1
	Fn3370(m, ax+54675, h, ax+3301)
	a = m.M
	i = 0
	j = d
	goto i
q:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	at = 1462
	if f == 0 {
		h = at
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		h = at
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	aw = 1462
	if av == 0 {
		ay = f
		az = aw
		goto p
	}
	h = aw
	goto a
s:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		h = Y
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	aq = 1459
	if ap != 0 {
		h = aq
		goto a
	}
	ay = c
	az = aq
	goto p
g:
	g = m.Env.PyObject_RichCompare(m, c, p, int32(2))
	a = m.M
	if g == 0 {
		goto s
	}
	ba = m.G22
	if g == ba {
		goto t
	}
	bb = m.G21
	if g == bb {
		goto t
	}
	bc = m.G5
	if g != bc {
		goto P
	}
t:
	bd = m.G22
	I = base.B2i32(g == bd)
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto u
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if I < 0 {
		goto s
	}
	q = I
	goto h
F:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G25
	if H == a6 {
		goto g
	}
	a7 = m.G24
	if H != a7 {
		goto R
	}
	if c != p {
		goto g
	}
	q = 1
	goto h
R:
	a8 = m.G26
	if H != a8 {
		goto g
	}
	if c == p {
		q = 1
		goto h
	}
	a9 = m.Env.PyUnicode_Equal(m, c, p)
	a = m.M
	q = base.B2i32(a9 != 0)
	goto h
P:
	be = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	I = be
	goto Q
G:
	if 1073741823 < v {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
S:
	bf = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[155])))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ae == 0 {
		goto T
	}
	bh = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, d, ad)
	a = m.M
	f = bh
U:
	if f == 0 {
		goto q
	}
	bj = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[157])))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ag == 0 {
		goto V
	}
	bl = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, d, af)
	a = m.M
	o = bl
W:
	if o == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ah = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if ah == 0 {
		goto X
	}
	i = ah
	j = d
	goto i
T:
	bi = m.Env.PyObject_GetAttr(m, d, ad)
	a = m.M
	f = bi
	goto U
V:
	bm = m.Env.PyObject_GetAttr(m, d, af)
	a = m.M
	o = bm
	goto W
X:
	h = 1462
	goto a
}
func Fn3982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aP, b, aQ, F, G, O, aR, aS, k, A, aT, aU, aV, B, P int32
	var r, Q, C, R, aW, S, T, s, aX, D, aY, aZ, a0, U, V, a1 int32
	var W, X, Y, Z, aa, ab, c, ac, ad, a2, H, a3, t, ae, af, a4 int32
	var a5, a6, ag, h, a7, a8, I, J, ah, ai, aj, ak, u, n, al, am int32
	var a9, e, an, ao, ap, aq, o, d, ar, ba, bb, bc, as, bd, be, bf int32
	var at, bg, bh, bi, v, bj, bk, bl, bm, p, w, bn, bo, K, L, au int32
	var av, aw, ax, ay, x, q, az, i, aA, aB, aC, aD, aE, aF, y, aG int32
	var aH, aI, aJ, f, g, aK, j, l, aL, aM, E, aN, aO, z int32
	var bp int64
	_, _, _ = aV, aX, a0
	N = 0
	aP = m.G0
	b = aP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aQ = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == N {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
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
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 42937
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 122704
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, D+122245, b)
	a = m.M
b:
	ab = m.G1
	Fn3913(m, ab+42906, 77, ab+3408)
	a = m.M
	z = 0
e:
	m.G0 = b + 64
	return z
c:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		z = j
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		z = j
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aO
	if aO != 0 {
		z = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	z = j
	goto e
a:
	aK = m.G1
	Fn3913(m, aK+42906, f, aK+3408)
	a = m.M
	j = 0
	l = g
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
y:
	ad = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[162])))
	H = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[163])))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, a2, H, a3)
	a = m.M
	if t == 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		h = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
	h = t
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = m.G27
	if a7 == a8 {
		goto A
	}
	u = h
	n = 0
	al = b + 60
	am = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	e = Fn3906(m, u, al, am)
	a = m.M
	if n == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	o = 80
	if e == 0 {
		f = o
		g = c
		goto a
	}
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto d
	}
	ar = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[164])))
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[165])))
	bc = m.Env.PyDict_SetItem(m, d, ba, bb)
	a = m.M
	if bc < 0 {
		goto d
	}
	as = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[166])))
	be = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[167])))
	bf = m.Env.PyDict_SetItem(m, d, bd, be)
	a = m.M
	if bf < 0 {
		goto d
	}
	at = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[168])))
	bh = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[169])))
	bi = m.Env.PyDict_SetItem(m, d, bg, bh)
	a = m.M
	if bi < 0 {
		goto d
	}
	v = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[170])))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[162])))
	bm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[172])))
	p = Fn3911(m, v+786944, bj, c, bk, bl, bm)
	a = m.M
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = d
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	if w == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = m.G27
	if bn == bo {
		goto C
	}
	ay = b + 60
	x = e
	q = 0
	az = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	i = Fn3906(m, x, ay, az)
	a = m.M
	if q == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	if i == 0 {
		f = o
		g = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= y {
		j = i
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 1
	if y == 1073741823 {
		j = i
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	if y != 0 {
		j = i
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = i
	l = c
	goto c
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+152))
	W = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if W != 0 {
		c = W
		goto m
	}
	X = 77
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		f = X
		g = Y
		goto a
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	f = X
	g = aa
	goto a
E:
	if k == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
i:
	Q = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[160])))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[161])))
	if R < 1 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aW != 12 {
		goto r
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[161]))) = T
	s = *(*int32)(unsafe.Add(a, uint32(S+931108+T<<2)+476))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	aX = m.Env.PyObject_Init(m, s, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	c = s
	goto m
j:
	if l2 != 1 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	r = B
	goto i
k:
	aR = m.G1
	aS = Fn3964(m, l3, l1+l2<<2, b+56, b+52, l2, F, aR+42937)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aS < 0 {
		goto E
	}
	if l2 != 0 {
		r = k
		goto i
	}
	if k != 0 {
		r = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 42937
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 122704
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, A+122245, b+32)
	a = m.M
	goto b
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto k
z:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto s
	}
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, af, a5)
	a = m.M
	if a6 != 0 {
		goto H
	}
	f = 80
	g = c
	goto a
s:
	ag = Fn3915(m, H)
	a = m.M
	if ag != 0 {
		h = ag
		goto n
	}
	f = 80
	g = c
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
A:
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
I:
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
J:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	u = I
	n = J
	al = b + 56
	am = 2
	goto B
d:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if d == 0 {
		f = o
		g = c
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		f = o
		g = c
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		f = o
		g = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = o
	g = c
	goto a
C:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
K:
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < av {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = av + 1
L:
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
	ay = b + 56
	x = K
	q = L
	az = 2
	goto D
}
func Fn4228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aX, b, e, D, E, h, F, G, aY, x, y, H, I, J, aZ int32
	var a0, f, K, L, N, O, P, Q, R, S, s, T, d, U, a1, V int32
	var a2, W, a3, t, a4, a5, a6, X, Y, a7, c, Z, aa, a8, z, a9 int32
	var o, ab, ac, ba, bb, bc, ad, g, bd, be, A, B, ae, af, ag, ah int32
	var p, l, ai, aj, n, ak, al, am, an, bf, j, ao, bg, bh, u, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, q, aC, C, aD int32
	var aE, aF, aG, aH, aI, r, aJ, aK, v, aL, aM, aN, aO, aP, aQ, aR int32
	var w, bi, bj, bk, aS, aT, aU, aV, aW, k int32
	var bl int64
	_, _ = a6, bk
	i = 0
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == i {
		k = i
		goto b
	}
	D = 1
	if D < l2 {
		goto z
	}
	E = D
A:
	h = m.Env.PyTuple_FromArray(m, l1+4, E+-1)
	a = m.M
	if h != 0 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		k = i
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G == 0 {
		aR = i
		goto i
	}
	k = i
b:
	m.G0 = b + 80
	return k
a:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aW = m.G1
	Fn4137(m, aW+86683, 118, aW+2021)
	a = m.M
	k = i
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 122704
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, w+122245, b+32)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = aR
	goto b
B:
	aY = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto m
	}
	if l2 == 0 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
C:
	I = 1
	if l2 < I {
		goto E
	}
	J = I
F:
	aZ = m.G1
	a0 = Fn4214(m, l3, l1+l2<<2, b+64, e, b+60, J, x, aZ+92332, 1)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a0 < 0 {
		goto G
	}
	if 0 < l2 {
		d = f
		goto d
	}
	K = (1 - l2) & 7
	if K == 0 {
		Q = l2
		goto H
	}
	L = l2
	N = K
I:
	if f == 0 {
		goto l
	}
	O = L + 1
	P = N + -1
	if P != 0 {
		L = O
		N = P
		goto I
	}
	Q = O
H:
	if uint32(l2+6) < 7 {
		d = f
		goto d
	}
	R = Q + -1
J:
	if f == 0 {
		goto l
	}
	S = R + 8
	if S != 0 {
		R = S
		goto J
	}
	d = f
d:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
K:
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[174])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto L
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	c = a3
M:
	if c == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
N:
	aa = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[175])))
	z = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[176])))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a8, z, a9)
	a = m.M
	if o == 0 {
		goto O
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		g = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	g = o
n:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	be = m.G27
	if bd == be {
		goto P
	}
	p = g
	l = 0
	ai = b + 68
	aj = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	n = Fn4136(m, p, ai, aj)
	a = m.M
	if l == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bf = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[177])))
	if j == 0 {
		q = n
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
R:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[178])))
	u = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483646), j)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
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
		goto c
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
		r = az
		goto v
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	r = aB
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		k = r
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		k = r
		goto b
	}
	aR = r
	goto i
z:
	E = l2
	goto A
L:
	a7 = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	c = a7
	goto M
G:
	if f == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122704
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+122245, b)
	a = m.M
	goto a
m:
	if l2 < 1 {
		goto S
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	d = s
	goto d
E:
	J = l2
	goto F
c:
	aI = m.G1
	Fn4137(m, aI+86683, 121, aI+2021)
	a = m.M
	r = 0
	goto v
p:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto h
	}
	C = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		aE = C
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD
U:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if q == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
f:
	q = 0
	goto p
O:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto V
	}
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, ac, bb)
	a = m.M
	if bc == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ad = Fn4139(m, z)
	a = m.M
	if ad == 0 {
		goto f
	}
	g = ad
	goto n
P:
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ae + 1
W:
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = af + 1
X:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto y
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	p = A
	l = B
	ai = b + 64
	aj = 3
	goto Q
}
func Fn4491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, J, aO, s, K, z, L, A, N, aP, aQ, B, O, C, P int32
	var t, aR, aS, aT, aU, aV, Q, D, E, R, aW, S, T, F, f, g int32
	var aX, aY, aZ, a0, U, V, a1, e, a2, G, a3, i, W, X, a4, a5 int32
	var a6, Y, c, Z, j, aa, a7, a8, k, ab, ac, ad, ae, l, af, ag int32
	var ah, ai, aj, a9, ba, H, I, ak, al, am, an, n, h, ao, ap, bb int32
	var bc, o, aq, ar, as, at, au, av, aw, bd, be, bf, ax, ay, az, aA int32
	var aB, p, aC, aD, d, u, aE, aF, v, aG, aH, q, w, bg, bh, bi int32
	var x, aI, aJ, y, aK, aL, aM, r int32
	var bj int64
	_, _ = aT, bi
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	bj = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto m
	}
	K = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 73178
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27185
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+122245, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aM = m.G1
	Fn4444(m, aM+73138, 28, aM+2932)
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
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 73178
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, w+122245, b+32)
	a = m.M
	goto b
z:
	q = f + 2
	goto a
A:
	q = f + 3
	goto a
e:
	V = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[181])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[182])))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a2, G, a3)
	a = m.M
	if i == 0 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		c = i
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	c = i
o:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
C:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		l = e
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	aa = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	k = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if k != 0 {
		goto E
	}
	l = 0
D:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if l == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	aj = m.G1
	Fn4444(m, aj+73138, 29, aj+2932)
	a = m.M
	d = 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		r = d
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		r = d
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		r = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = d
	goto d
s:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto F
	}
	D = l2
	E = b + 56 + l2<<2
	R = Q
G:
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if aW == 0 {
		q = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto G
	}
	F = S
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = F
	g = b + 56 + F<<2
H:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if aX == 0 {
		q = f
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aY != 0 {
		goto I
	}
	q = f + 1
	goto a
w:
	aU = m.G1
	aV = Fn4485(m, l3, K, b+64, b+56, l2, s, aU+73178)
	a = m.M
	if aV < 0 {
		goto b
	}
	goto s
m:
	if l2 != 2 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto e
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aP = m.G1
	aQ = Fn4485(m, l3, K, b+64, b+56, l2, s, aP+73178)
	a = m.M
	if aQ < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto n
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aZ == 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a0 == 0 {
		goto A
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto H
	}
	goto e
j:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		d = p
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		d = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = p
	goto f
N:
	aB = m.G1
	Fn4444(m, aB+73138, 30, aB+2932)
	a = m.M
	p = aw
	goto j
k:
	aA = m.G1
	Fn4444(m, aA+73138, 29, aA+2932)
	a = m.M
	d = 0
	goto f
B:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto O
	}
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, X, a5)
	a = m.M
	if a6 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	Y = Fn4446(m, G)
	a = m.M
	if Y == 0 {
		goto k
	}
	c = Y
	goto o
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G27
	if a9 == ba {
		goto P
	}
	n = c
	h = 0
	ao = b + 68
	ap = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	o = Fn4447(m, n, ao, ap)
	a = m.M
	if h == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if o == 0 {
		goto k
	}
	aw = 0
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[186])))
	bf = m.Env.PyObject_SetItem(m, o, be, a1)
	a = m.M
	if bf < aw {
		goto N
	}
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		p = ax
		goto j
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	p = az
	goto j
P:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ak + 1
R:
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
S:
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
	n = H
	h = I
	ao = b + 64
	ap = 3
	goto Q
}
func Fn4608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, Q, aX, t, R, C, S, D, T, aY, aZ, E, U, F, V int32
	var u, a0, a1, a2, a3, a4, W, G, H, X, a5, Y, Z, I, h, i int32
	var a6, a7, a8, a9, aa, ba, ab, o, j, bb, ac, bc, bd, c, ad, be int32
	var J, bf, p, ae, af, bg, bh, bi, ag, d, bj, ah, bk, ai, bl, bm int32
	var g, aj, ak, al, am, an, ao, ap, aq, bn, ar, bo, as, bp, bq, e int32
	var br, at, bs, au, bt, bu, f, av, aw, bv, ax, bw, ay, bx, by, az int32
	var aA, aB, aC, aD, aE, aF, K, L, N, v, O, q, P, aG, aH, aI int32
	var aJ, w, x, aK, aL, k, aM, bz, l, n, aN, aO, y, aP, aQ, r int32
	var z, bA, bB, bC, A, aR, aS, B, aT, aU, aV, s int32
	var bD int64
	_, _ = a2, bC
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	bD = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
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
	R = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 48960
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27185
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+122245, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aV = m.G1
	Fn4561(m, aV+48907, 25, aV+2802)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 48960
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27185
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, z+122245, b+32)
	a = m.M
	goto c
z:
	r = h + 2
	goto a
A:
	r = h + 3
	goto a
f:
	ba = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[189])))
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ac == 0 {
		goto B
	}
	bc = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, j, ab)
	a = m.M
	c = bc
C:
	if c != 0 {
		goto D
	}
	k = 26
b:
	aM = m.G1
	Fn4561(m, aM+48907, k, aM+2802)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = bz
	n = 0
n:
	if l == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		s = n
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		s = n
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		s = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = n
	goto e
o:
	W = (2 - l2) & 3
	if W == 0 {
		I = l2
		goto E
	}
	G = l2
	H = b + 72 + l2<<2
	X = W
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a5 == 0 {
		r = G
		goto a
	}
	Y = G + 1
	Z = X + -1
	if Z != 0 {
		G = Y
		H = H + 4
		X = Z
		goto F
	}
	I = Y
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = I
	i = b + 72 + I<<2
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a6 == 0 {
		r = h
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a7 != 0 {
		goto H
	}
	r = h + 1
	goto a
w:
	a3 = m.G1
	a4 = Fn4602(m, l3, R, b+56, b+72, l2, t, a3+48960)
	a = m.M
	if a4 < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto f
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aY = m.G1
	aZ = Fn4602(m, l3, R, b+56, b+72, l2, t, aY+48960)
	a = m.M
	if aZ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a9 == 0 {
		goto A
	}
	aa = h + 4
	if aa != 2 {
		h = aa
		i = i + 16
		goto G
	}
	goto f
B:
	bd = m.Env.PyObject_GetAttr(m, j, ab)
	a = m.M
	c = bd
	goto C
D:
	ad = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[190])))
	J = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[191])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, be, J, bf)
	a = m.M
	if p == 0 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		d = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	d = p
p:
	bj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[192])))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ai == 0 {
		goto N
	}
	bl = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	g = bl
O:
	aj = 26
	if g == 0 {
		K = c
		L = d
		N = aj
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	am = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	if am != -1 {
		goto P
	}
	v = c
	O = g
	q = 0
	P = aj
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if q == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if O == 0 {
		k = P
		goto b
	}
	w = O
	x = P
R:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		k = x
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		k = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = x
	goto b
j:
	v = K
	O = 0
	q = L
	P = N
	goto Q
s:
	K = c
	L = 0
	N = 26
	goto j
M:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto S
	}
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, af, bh)
	a = m.M
	if bi == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ag = Fn4563(m, J)
	a = m.M
	if ag == 0 {
		goto s
	}
	d = ag
	goto p
N:
	bm = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	g = bm
	goto O
P:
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
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if am == 0 {
		goto g
	}
	bn = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[189])))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if as == 0 {
		goto T
	}
	bp = m.T0[as].(func(*base.Module, int32, int32) int32)(m, j, ar)
	a = m.M
	e = bp
U:
	if e != 0 {
		goto V
	}
	k = 27
	goto b
g:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		l = o
		n = aD
		goto n
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	l = o
	n = aF
	goto n
T:
	bq = m.Env.PyObject_GetAttr(m, j, ar)
	a = m.M
	e = bq
	goto U
V:
	br = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[193])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if au == 0 {
		goto W
	}
	bt = m.T0[au].(func(*base.Module, int32, int32) int32)(m, e, at)
	a = m.M
	f = bt
X:
	if f != 0 {
		goto Y
	}
	w = e
	x = 27
	goto R
W:
	bu = m.Env.PyObject_GetAttr(m, e, at)
	a = m.M
	f = bu
	goto X
Y:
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
	bv = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[189])))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if ay == 0 {
		goto Z
	}
	bx = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, o, ax, f)
	a = m.M
	az = bx
aa:
	aA = 0
	if aA <= az {
		goto ab
	}
	K = f
	L = aA
	N = 27
	goto j
Z:
	by = m.Env.PyObject_SetAttr(m, o, ax, f)
	a = m.M
	az = by
	goto aa
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto g
}
func Fn4613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aK, b, aL, B, C, L, aM, aN, i, r, aO, aP, aQ, s, N int32
	var D, O, aR, E, aS, l, P, t, aT, aU, aV, Q, R, S, aW, aX int32
	var aY, T, e, aZ, U, a0, V, a1, a2, d, u, W, a3, a4, n, a5 int32
	var a6, F, G, X, Y, Z, aa, k, o, ab, ac, c, ad, ae, af, ag int32
	var ah, ai, aj, ak, a7, a8, f, al, am, a9, ba, bb, bc, an, ao, ap int32
	var aq, ar, as, at, au, av, H, bd, aw, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, v, j, bp, bq, w, ax, ay, az, aA, g, aB, aC int32
	var x, y, aD, aE, p, aF, br, z, I, J, aG, h, A, aH, aI, aJ int32
	var q int32
	var bs int64
	_, _ = aQ, aV
	K = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	aL = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if l3 == K {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 24633
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122704
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, t+122245, b)
	a = m.M
a:
	aJ = m.G1
	Fn4561(m, aJ+24597, 51, aJ+2802)
	a = m.M
	q = 0
e:
	m.G0 = b + 64
	return q
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == 0 {
		q = h
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		q = h
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = h
	goto e
l:
	if 1073741823 < I {
		h = z
		goto c
	}
	aG = I + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		h = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	h = z
	goto c
d:
	aF = m.G1
	Fn4561(m, aF+24597, p, aF+2802)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	z = 0
	I = br
	J = c
	goto l
m:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		p = x
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		p = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = x
	goto d
n:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if at != 0 {
		goto C
	}
	g = c
f:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		h = g
		goto c
	}
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	z = g
	I = aC
	J = g
	goto l
p:
	h = 0
	goto c
D:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	as = m.G1
	Fn4561(m, as+24597, 53, as+2802)
	a = m.M
	goto p
b:
	ap = m.G1
	Fn4561(m, ap+24597, 53, ap+2802)
	a = m.M
	goto p
g:
	aZ = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[196])))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if V == 0 {
		goto E
	}
	a1 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	d = a1
F:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto G
	}
	if 1073741823 < u {
		goto r
	}
	W = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[197])))
	n = m.Env.PyUnicode_Join(m, a4, D)
	a = m.M
	if n == 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G27
	if a5 == a6 {
		goto H
	}
	k = 0
	o = d
	ab = b + 60
	ac = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	c = Fn4564(m, o, ab, ac)
	a = m.M
	if k == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if c == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
J:
	ak = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, a8, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if f != 0 {
		goto K
	}
	p = 54
	goto d
L:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto M
	}
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, S, aX)
	a = m.M
	if aY == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	T = Fn4563(m, E)
	a = m.M
	if T == 0 {
		goto b
	}
	e = T
	goto g
N:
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
i:
	O = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[190])))
	E = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[195])))
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aR, E, aS)
	a = m.M
	if l == 0 {
		goto L
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		e = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	e = l
	goto g
j:
	if l2 != 1 {
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	D = s
	goto i
k:
	aM = m.G1
	aN = Fn4602(m, l3, l1+l2<<2, b+56, b+52, l2, B, aM+24633)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < 0 {
		goto N
	}
	if l2 != 0 {
		D = i
		goto i
	}
	if i != 0 {
		D = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 24633
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122704
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, r+122245, b+32)
	a = m.M
	goto a
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto k
E:
	a2 = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	d = a2
	goto F
G:
	if 1073741823 < u {
		goto b
	}
	ao = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
H:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
R:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto v
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	k = G
	o = F
	ab = b + 56
	ac = 2
	goto I
K:
	a9 = m.G22
	if f == a9 {
		goto w
	}
	ba = m.G21
	if f == ba {
		goto w
	}
	bb = m.G5
	if f != bb {
		goto S
	}
w:
	bc = m.G22
	at = base.B2i32(f == bc)
	goto n
S:
	an = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= an {
		at = an
		goto n
	}
	x = 54
	y = f
	goto m
C:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G26
	if H != bd {
		goto T
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		j = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
	j = c
x:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[200])))
	w = m.Env.PyUnicode_Concat(m, bq, j)
	a = m.M
	if w != 0 {
		goto U
	}
	x = 58
	y = j
	goto m
T:
	be = m.G24
	if H != be {
		goto V
	}
	bf = m.G24
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+44))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = bh
y:
	if v != 0 {
		j = v
		goto x
	}
	p = 58
	goto d
V:
	bi = m.G25
	if H == bi {
		bj = m.G25
		bk = *(*int32)(unsafe.Add(a, uint32(bj)+44))
		bl = m.T0[bk].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		v = bl
		goto y
	}
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[201])))
	bo = m.Env.PyObject_Format(m, c, bn)
	a = m.M
	v = bo
	goto y
U:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		g = w
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		g = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = w
	goto f
}
func Fn4762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, a3, g, U, a4, a5, n, a6, a7, c, q, V, W, X, a8, O int32
	var a9, r, Y, Z, ba, bb, bc, aa, C, D, b, ab, ac, ad, ae, e int32
	var af, ag, ah, P, s, ai, bd, E, be, bf, F, aj, Q, bg, d, ak int32
	var G, bh, bi, bj, bk, f, al, bl, bm, am, an, i, ao, ap, aq, bn int32
	var bo, bp, t, bq, br, bs, bt, j, u, bu, bv, bw, ar, bx, by, as int32
	var at, au, av, aw, bz, ax, R, bA, bB, bC, ay, az, bD, bE, h, v int32
	var aA, aB, aC, aD, aE, aF, aG, bF, bG, bH, aH, S, T, aI, aJ, aK int32
	var aL, aM, aN, o, H, I, J, K, L, aO, aP, w, x, y, z, A int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, k, l, aY, p, B, aZ, a0, a1 int32
	var a2 int32
	N = 0
	a3 = m.G0
	g = a3 - 16
	m.G0 = g
	U = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[203])))
	n = Fn4645(m, a5, g, 1, N, N)
	a = m.M
	if n != 0 {
		goto y
	}
	k = 98
	l = 0
a:
	aY = m.G1
	Fn4655(m, aY+20641, k, aY+2246)
	a = m.M
	p = N
	B = l
z:
	if B == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
b:
	if p == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	m.G0 = g + 16
	return p
y:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[202])))
	c = Fn4646(m, n, a7)
	a = m.M
	if c != 0 {
		goto A
	}
	ab = n
	ac = 98
B:
	aK = ab
	aL = ac
	aM = 0
C:
	aN = 0
	o = aK
	H = aL
	I = 0
	J = aN
	K = aM
	L = aN
d:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	w = H
	x = J
	y = K
	z = I
	A = L
D:
	if y == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	if z == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	if x == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	if A == 0 {
		k = w
		l = c
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		k = w
		l = c
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		k = w
		l = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	k = w
	l = c
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 1
G:
	e = Fn4648(m, b)
	a = m.M
	if e != 0 {
		goto H
	}
	aK = b
	aL = D
	aM = b
	goto C
A:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	if q == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	X = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[204])))
	O = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[205])))
	a9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a8, O, a9)
	a = m.M
	if r == 0 {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		C = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	C = r
n:
	D = 100
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b != 0 {
		goto E
	}
	ab = C
	ac = D
	goto B
I:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto o
	}
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, Z, bb)
	a = m.M
	if bc != 0 {
		goto J
	}
	k = 100
	l = c
	goto a
o:
	aa = Fn4658(m, O)
	a = m.M
	if aa != 0 {
		C = aa
		goto n
	}
	k = 100
	l = c
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
H:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= ah {
		goto K
	}
	Q = 0
L:
	bg = m.G8
	if Q != 0 {
		goto M
	}
	d = bg
N:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
O:
	G = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[206])))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[207])))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[208])))
	bk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[209])))
	f = Fn4650(m, d, e, bh, bi, bj, bk)
	a = m.M
	if f != 0 {
		goto P
	}
	aI = 0
	aJ = b
Q:
	o = d
	H = D
	I = e
	J = aI
	K = aJ
	L = 0
	goto d
i:
	o = d
	H = 103
	I = e
	J = f
	K = S
	L = T
	goto d
q:
	S = i
	T = ap
	goto i
R:
	bF = m.G1
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+24229)
	a = m.M
	aH = 0
	w = 100
	x = aH
	y = b
	z = e
	A = aH
	goto D
K:
	P = e + 16
	s = 0
	ai = ah
S:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	E = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if s != 0 {
		goto T
	}
	F = E
r:
	aj = ai + -1
	if aj != 0 {
		P = P + 4
		s = F
		ai = aj
		goto S
	}
	Q = F
	goto L
T:
	be = m.Env.PyType_IsSubtype(m, s, E)
	a = m.M
	if be != 0 {
		F = s
		goto r
	}
	bf = m.Env.PyType_IsSubtype(m, E, s)
	a = m.M
	if bf == 0 {
		goto R
	}
	F = E
	goto r
M:
	d = Q
	goto N
P:
	if e == b {
		goto U
	}
	al = 0
	bl = m.G1
	bm = m.Env.PyDict_SetItemString(m, f, bl+95045, b)
	a = m.M
	if !(al <= bm) {
		o = d
		H = D
		I = e
		J = f
		K = b
		L = al
		goto d
	}
U:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		ao = 0
		S = ao
		T = ao
		goto i
	}
	ap = 0
	aq = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[210])))
	bo = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[211])))
	bp = m.Env.PyDict_SetItem(m, i, bn, bo)
	a = m.M
	if bp < ap {
		goto q
	}
	t = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[212])))
	br = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[208])))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[204])))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[213])))
	j = Fn4653(m, t+798188, bq, br, bs, bt)
	a = m.M
	if j == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = i
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	if u == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = m.G9
	bw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[214])))
	if bu != bv {
		goto V
	}
	bx = m.Env.PyDict_SetItem(m, f, ar, j)
	a = m.M
	as = bx
W:
	at = 0
	if at <= as {
		goto X
	}
	S = at
	T = j
	goto i
V:
	by = m.Env.PyObject_SetItem(m, f, ar, j)
	a = m.M
	as = by
	goto W
X:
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
	aw = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	ax = g | 4
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[215])))
	if R != bA {
		goto Y
	}
	ay = 24
Z:
	az = *(*int32)(unsafe.Add(a, uint32(d+ay)))
	if az == 0 {
		goto u
	}
	bD = m.T0[az].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, ax, -2147483645, 0)
	a = m.M
	h = bD
aa:
	if h != 0 {
		goto ab
	}
	aI = f
	aJ = 0
	goto Q
u:
	bE = m.Env.PyObject_VectorcallDict(m, d, ax, int32(-2147483645), int32(0))
	a = m.M
	h = bE
	goto aa
Y:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(R)+85)))
	if bB&8 == 0 {
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(R)+28))
	ay = bC
	goto Z
ab:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	if v == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ac:
	p = h
	B = c
	goto z
}
func Fn5232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aM, b, aN, x, y, J, aO, aP, i, p, aQ, aR, aS, q, K int32
	var z, j, aT, aU, aV, r, aW, aX, aY, L, N, O, P, Q, s, A int32
	var aZ, a0, a1, R, S, a2, a3, d, T, U, V, W, X, a4, a5, t int32
	var Y, B, Z, aa, ab, ac, ad, ae, a6, C, a7, n, af, ag, a8, a9 int32
	var ba, ah, e, bb, ai, bc, aj, bd, be, g, u, ak, bf, bg, D, E int32
	var al, am, an, ao, ap, h, f, aq, bh, bi, F, bj, bk, k, ar, v int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, G, aD, aE, aF, H int32
	var aG, aH, c, aI, l, w, aJ, aK, aL, o int32
	var bl int64
	_, _ = aS, aY
	I = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aN = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == I {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 93705
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 122704
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+122245, b)
	a = m.M
b:
	aL = m.G1
	Fn4944(m, aL+93590, 526, aL+3579)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		o = l
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		o = l
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		o = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = l
	goto c
a:
	aI = m.G1
	Fn4944(m, aI+93590, c, aI+3579)
	a = m.M
	l = 0
	goto d
w:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	P = b + 68
	Q = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[217])))
	A = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[218])))
	if A != aZ {
		goto y
	}
	R = 24
z:
	S = *(*int32)(unsafe.Add(a, uint32(s+R)))
	if S == 0 {
		goto k
	}
	a2 = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, P, -2147483646, 0)
	a = m.M
	d = a2
A:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	V = 527
	if d == 0 {
		c = V
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
B:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, a5, b+64, int32(-2147483647), X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto e
	}
	B = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		aa = B
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z
C:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if t == 0 {
		c = V
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	ae = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[220])))
	C = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[221])))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a6, C, a7)
	a = m.M
	if n == 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		e = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	e = n
n:
	bb = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[222])))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if aj == 0 {
		goto E
	}
	bd = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	g = bd
F:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto G
	}
	if 1073741823 < u {
		goto o
	}
	ak = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = m.G27
	if bf == bg {
		goto H
	}
	ap = b + 64 | 4
	h = g
	f = 0
	aq = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bh = m.G60
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	F = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	k = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[225])))
	if k == 0 {
		goto J
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
K:
	v = m.Env.PyObject_Vectorcall(m, h, ap, aq, k)
	a = m.M
	if f == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if v != 0 {
		goto L
	}
	c = 528
	goto a
M:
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
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto w
	}
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+50908)
	a = m.M
	c = 527
	goto a
i:
	if l2 != 1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	z = q
	goto g
j:
	aO = m.G1
	aP = Fn5146(m, l3, l1+l2<<2, b+64, b+60, l2, x, aO+93705)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP < 0 {
		goto M
	}
	if l2 != 0 {
		z = i
		goto g
	}
	if i != 0 {
		z = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 93705
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 122704
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, p+122245, b+32)
	a = m.M
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto j
k:
	a3 = m.Env.PyObject_VectorcallDict(m, s, P, int32(-2147483646), int32(0))
	a = m.M
	d = a3
	goto A
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+85)))
	if a0&8 == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	R = a1
	goto z
D:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto r
	}
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ag, a9)
	a = m.M
	if ba != 0 {
		goto P
	}
	c = 528
	goto a
r:
	ah = Fn4947(m, C)
	a = m.M
	if ah != 0 {
		e = ah
		goto n
	}
	c = 528
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
E:
	be = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	g = be
	goto F
J:
	if f == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	H = 528
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		c = H
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		c = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = H
	goto a
G:
	G = 528
	if 1073741823 < u {
		c = G
		goto a
	}
	aD = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		c = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = G
	goto a
H:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
Q:
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = am + 1
R:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ap = b + 64
	h = D
	f = E
	aq = 3
	goto I
L:
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		l = aA
		goto d
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	l = aC
	goto d
}
func Fn5329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, J, aN, q, K, z, L, A, N, aO, aP, B, O, C, P int32
	var r, aQ, aR, aS, aT, aU, Q, D, E, R, aV, S, T, F, g, h int32
	var aW, aX, aY, aZ, U, a0, c, V, a1, a2, j, W, X, Y, a3, G int32
	var a4, k, Z, aa, a5, a6, a7, ab, e, a8, ac, a9, ad, ba, bb, d int32
	var s, ae, af, bc, bd, l, ag, ah, be, bf, H, I, ai, aj, ak, al int32
	var n, am, i, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var t, aA, aB, aC, f, u, aD, aE, v, aF, aG, o, w, bg, bh, bi int32
	var x, aH, aI, y, aJ, aK, aL, p int32
	var bj int64
	_, _ = aS, bi
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	bj = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 82450
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27185
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+122245, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aL = m.G1
	Fn4944(m, aL+82399, 1921, aL+3579)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 82450
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, w+122245, b+32)
	a = m.M
	goto c
y:
	o = g + 2
	goto b
z:
	o = g + 3
	goto b
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, a2, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if j == 0 {
		goto B
	}
	Y = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[220])))
	G = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[229])))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a3, G, a4)
	a = m.M
	if k == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		e = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	e = k
n:
	a8 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[230])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ad == 0 {
		goto D
	}
	ba = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, ac)
	a = m.M
	d = ba
E:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto F
	}
	if 1073741823 < s {
		goto o
	}
	ae = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483646), int32(0))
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
	if l == 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G27
	if be == bf {
		goto I
	}
	n = d
	am = b + 60
	i = 0
	an = -2147483647
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ao = Fn4931(m, n, am, an)
	a = m.M
	if i == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if ao == 0 {
		goto a
	}
	t = ao
K:
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		f = t
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		f = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = f
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		p = f
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto e
s:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto L
	}
	D = l2
	E = b + 72 + l2<<2
	R = Q
M:
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if aV == 0 {
		o = D
		goto b
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto M
	}
	F = S
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = F
	h = b + 72 + F<<2
N:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if aW == 0 {
		o = g
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aX != 0 {
		goto O
	}
	o = g + 1
	goto b
v:
	aT = m.G1
	aU = Fn5146(m, l3, K, b+56, b+72, l2, q, aT+82450)
	a = m.M
	if aU < 0 {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aO = m.G1
	aP = Fn5146(m, l3, K, b+56, b+72, l2, q, aO+82450)
	a = m.M
	if aP < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto l
O:
	aY = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aY == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aZ == 0 {
		goto z
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto N
	}
	goto f
B:
	aC = m.G1
	Fn4944(m, aC+82399, 1923, aC+3579)
	a = m.M
	f = 0
	goto i
a:
	az = m.G1
	Fn4944(m, az+82399, 1925, az+3579)
	a = m.M
	t = 0
	goto K
C:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto T
	}
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, aa, a6)
	a = m.M
	if a7 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ab = Fn4947(m, G)
	a = m.M
	if ab == 0 {
		goto a
	}
	e = ab
	goto n
D:
	bb = m.Env.PyObject_GetAttr(m, e, ac)
	a = m.M
	d = bb
	goto E
t:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto a
H:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto a
	}
	ay = d
	goto t
F:
	if 1073741823 < s {
		goto a
	}
	av = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av == 0 {
		ay = e
		goto t
	}
	goto a
I:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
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
	n = H
	am = b + 56
	i = I
	an = 2
	goto J
}
func Fn5394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, N, aQ, q, O, B, P, C, Q, aR, aS, D, R, E, S int32
	var r, aT, aU, aV, aW, aX, T, F, G, U, aY, V, W, H, i, j int32
	var aZ, a0, a1, a2, X, I, s, Y, a3, a4, Z, a5, a6, a7, g, a8 int32
	var aa, a9, ab, ba, bb, f, ac, bc, t, ad, ae, bd, J, be, l, af int32
	var ag, bf, bg, bh, ah, ai, aj, ak, c, bi, al, bj, am, bk, bl, d int32
	var u, an, bm, bn, K, L, ao, ap, aq, ar, as, k, n, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, e, aD, v, aE, aF, h, w, aG, aH int32
	var x, aI, aJ, o, y, bo, bp, bq, z, aK, aL, A, aM, aN, aO, p int32
	var br int64
	_, _ = aV, bq
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	br = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto k
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto l
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 82867
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27185
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, r+122245, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aO = m.G1
	Fn4944(m, aO+82818, 2905, aO+3579)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 82867
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27185
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, y+122245, b+32)
	a = m.M
	goto c
x:
	o = i + 2
	goto b
y:
	o = i + 3
	goto b
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a3 = m.G9
	a4 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[234])))
	if Y == a3 {
		goto z
	}
	a5 = m.G33
	if Y != a5 {
		goto A
	}
z:
	a6 = Fn4930(m, s, Z)
	a = m.M
	g = a6
B:
	if g == 0 {
		goto C
	}
	a8 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[235])))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ab == 0 {
		goto D
	}
	ba = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, I, aa)
	a = m.M
	f = ba
E:
	ac = 2911
	if f == 0 {
		e = ac
		goto a
	}
	bc = m.Env.PyObject_SetItem(m, f, g, s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if bc < 0 {
		goto F
	}
	if 1073741823 < t {
		goto m
	}
	ad = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ae = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[220])))
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[229])))
	be = *(*int32)(unsafe.Add(a, uint32(J)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bd, J, be)
	a = m.M
	if l == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		c = l
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	c = l
n:
	bi = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[236])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if am == 0 {
		goto H
	}
	bk = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	d = bk
I:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto J
	}
	if 1073741823 < u {
		goto o
	}
	an = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G27
	if bm == bn {
		goto K
	}
	as = b + 60
	k = 0
	n = d
	at = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	au = Fn4931(m, n, as, at)
	a = m.M
	if k == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if au != 0 {
		v = au
		goto M
	}
	e = 2912
a:
	aD = m.G1
	Fn4944(m, aD+82818, e, aD+3579)
	a = m.M
	v = 0
M:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		h = v
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		h = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		p = h
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		p = h
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		p = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = h
	goto e
q:
	T = (2 - l2) & 3
	if T == 0 {
		H = l2
		goto N
	}
	F = l2
	G = b + 72 + l2<<2
	U = T
O:
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if aY == 0 {
		o = F
		goto b
	}
	V = F + 1
	W = U + -1
	if W != 0 {
		F = V
		G = G + 4
		U = W
		goto O
	}
	H = V
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = H
	j = b + 72 + H<<2
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aZ == 0 {
		o = i
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a0 != 0 {
		goto Q
	}
	o = i + 1
	goto b
u:
	aW = m.G1
	aX = Fn5146(m, l3, O, b+56, b+72, l2, q, aW+82867)
	a = m.M
	if aX < 0 {
		goto c
	}
	goto q
k:
	if l2 != 2 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aR = m.G1
	aS = Fn5146(m, l3, O, b+56, b+72, l2, q, aR+82867)
	a = m.M
	if aS < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto l
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a1 == 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a2 == 0 {
		goto y
	}
	X = i + 4
	if X != 2 {
		i = X
		j = j + 16
		goto P
	}
	goto f
A:
	a7 = m.Env.PyObject_GetItem(m, s, Z)
	a = m.M
	g = a7
	goto B
r:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	e = aC
	goto a
C:
	ak = m.G1
	Fn4944(m, ak+82818, 2910, ak+3579)
	a = m.M
	h = 0
	goto i
D:
	bb = m.Env.PyObject_GetAttr(m, I, aa)
	a = m.M
	f = bb
	goto E
F:
	if 1073741823 < t {
		e = ac
		goto a
	}
	ai = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	aj = 2911
	if ai == 0 {
		aB = f
		aC = aj
		goto r
	}
	e = aj
	goto a
G:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, ag, bg)
	a = m.M
	if bh != 0 {
		goto V
	}
	e = 2912
	goto a
s:
	ah = Fn4947(m, J)
	a = m.M
	if ah != 0 {
		c = ah
		goto n
	}
	e = 2912
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
H:
	bl = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	d = bl
	goto I
J:
	if u <= 1073741823 {
		goto W
	}
	e = 2912
	goto a
K:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
X:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	as = b + 56
	k = L
	n = K
	at = 2
	goto L
W:
	az = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	aA = 2912
	if az != 0 {
		e = aA
		goto a
	}
	aB = c
	aC = aA
	goto r
}
func Fn6387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aM, b, N, q, O, B, P, C, Q, D, R, aN, aO, E, S int32
	var F, T, G, U, r, aP, aQ, aR, aS, aT, V, W, H, I, aU, J int32
	var K, j, k, aV, aW, aX, aY, X, aZ, Y, e, g, f, a0, Z, a1 int32
	var a2, aa, ab, a3, a4, a5, a6, ac, ad, ae, a7, af, a8, ag, a9, ba int32
	var d, n, c, bb, ah, bc, ai, bd, be, aj, ak, al, bf, am, bg, an int32
	var bh, bi, h, bj, ao, bk, ap, bl, bm, aq, ar, as, at, au, av, s int32
	var t, aw, ax, i, ay, l, u, az, aA, v, aB, aC, w, aD, aE, o int32
	var x, bn, bo, bp, y, aF, aG, z, aH, aI, A, aJ, aK, aL, p int32
	var bq, br int64
	_, _ = aR, bp
	L = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == L {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27185
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+122245, b)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aL = m.G1
	Fn6343(m, aL+89500, 32, aL+3353)
	a = m.M
	p = 0
f:
	m.G0 = b + 96
	return p
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27185
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+122245, b+32)
	a = m.M
	goto d
w:
	o = k + 2
	goto b
x:
	o = k + 3
	goto b
y:
	o = l2 + I
	goto b
g:
	aZ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[239])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if Z == 0 {
		goto z
	}
	a1 = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, f, Y, g)
	a = m.M
	aa = a1
A:
	ab = 0
	if ab <= aa {
		goto B
	}
	i = 33
a:
	ay = m.G1
	Fn6343(m, ay+89500, i, ay+3353)
	a = m.M
	l = ab
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		p = l
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		p = l
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		p = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = l
	goto f
p:
	V = 3
	W = l2 & V
	if W == V {
		K = l2
		goto C
	}
	H = b + 80 + l2<<2
	I = 0
D:
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if aU == 0 {
		goto y
	}
	J = I + 1
	if W^J != 3 {
		H = H + 4
		I = J
		goto D
	}
	K = l2 + J
C:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + K<<2
	k = K
E:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if aV == 0 {
		o = k
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aW != 0 {
		goto F
	}
	o = k + 1
	goto b
t:
	aS = m.G1
	aT = Fn6388(m, l3, O, b+64, b+80, l2, q, aS+92332)
	a = m.M
	if aT < 0 {
		goto d
	}
	goto p
l:
	if l2 != 3 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto g
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aN = m.G1
	aO = Fn6388(m, l3, O, b+64, b+80, l2, q, aN+92332)
	a = m.M
	if aO < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto p
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto m
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto n
F:
	aX = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aX == 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aY == 0 {
		goto x
	}
	X = k + 4
	if X != 3 {
		j = j + 16
		k = X
		goto E
	}
	goto g
z:
	a2 = m.Env.PyObject_SetAttr(m, f, Y, g)
	a = m.M
	aa = a2
	goto A
B:
	a3 = m.G22
	if e == a3 {
		goto q
	}
	a4 = m.G21
	if e == a4 {
		goto q
	}
	a5 = m.G5
	if e != a5 {
		goto M
	}
q:
	a6 = m.G22
	ad = base.B2i32(e == a6)
N:
	if ad == 0 {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
	c = e
c:
	bb = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[240])))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+76))
	if ai == 0 {
		goto P
	}
	bd = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, f, ah, c)
	a = m.M
	aj = bd
Q:
	if 0 <= aj {
		goto R
	}
	s = c
	t = 34
S:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		i = t
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		i = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = t
	goto a
M:
	ac = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ac {
		ad = ac
		goto N
	}
	i = 34
	goto a
O:
	a7 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[241])))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ag == 0 {
		goto T
	}
	a9 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, af)
	a = m.M
	d = a9
U:
	if d != 0 {
		goto V
	}
	i = 34
	goto a
T:
	ba = m.Env.PyObject_GetAttr(m, g, af)
	a = m.M
	d = ba
	goto U
V:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		c = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = d
	goto c
P:
	be = m.Env.PyObject_SetAttr(m, f, ah, c)
	a = m.M
	aj = be
	goto Q
R:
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
	bf = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[242])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if an == 0 {
		goto W
	}
	bh = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	h = bh
X:
	if h != 0 {
		goto Y
	}
	i = 35
	goto a
W:
	bi = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	h = bi
	goto X
Y:
	bj = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[242])))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if ap == 0 {
		goto Z
	}
	bl = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, f, ao, h)
	a = m.M
	aq = bl
aa:
	if 0 <= aq {
		goto ab
	}
	s = h
	t = 35
	goto S
Z:
	bm = m.Env.PyObject_SetAttr(m, f, ao, h)
	a = m.M
	aq = bm
	goto aa
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		l = at
		goto o
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	l = av
	goto o
}
func Fn7623(m *base.Module, l0 int32) {
	a := m.M
	var aY, aZ, a0, a1, a2, a3, a4, b, J, K, c, L, N, d, O, P int32
	var e, Q, R, f, S, T, g, U, V, h, W, X, i, Y, Z, j int32
	var aa, ab, k, ac, ad, l, ae, af, n, ag, ah, o, ai, aj, p, ak int32
	var al, q, am, an, r, ao, ap, s, aq, ar, t, as, at, u, au, av int32
	var v, aw, ax, w, ay, az, x, aA, aB, y, aC, aD, z, aE, aF, A int32
	var aG, aH, B, aI, aJ, C, aK, aL, D, aM, aN, E, aO, aP, F, aQ int32
	var aR, G, aS, aT, H, aU, aV, I, aW, aX, a5, a6 int32
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+196))
	if aZ == 0 {
		goto a
	}
	a0 = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if a0 != 0 {
		goto a
	}
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+24))
	if a3 != a1+4079 {
		goto a
	}
	a4 = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if a4 != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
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
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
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
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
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
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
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
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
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
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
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
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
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
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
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
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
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
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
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
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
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
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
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
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		goto F
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	if aT != 0 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto G
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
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
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		goto H
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+160))
	m.T0[a6].(func(*base.Module, int32))(m, l0)
	a = m.M
I:
	return
}
func Fn7754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aV, b, L, N, B, C, O, D, P, E, aW, aX, Q, n, R int32
	var F, S, aY, T, aZ, U, G, a0, o, a1, a2, a3, p, V, W, q int32
	var X, H, I, Y, r, Z, aa, a4, ab, a5, ac, s, i, a6, c, a7 int32
	var ad, a8, J, a9, j, ae, g, ba, af, ag, ah, bb, bc, bd, t, ai int32
	var aj, u, ak, al, am, an, be, bf, bg, ao, bh, ap, bi, aq, bj, bk int32
	var ar, e, bl, as, bm, at, bn, bo, au, av, aw, bp, ax, bq, ay, br int32
	var bs, az, aA, bt, K, bu, k, aB, aC, bv, bw, bx, aD, f, by, aE int32
	var bz, aF, bA, bB, aG, aH, aI, aJ, aK, aL, v, w, aM, aN, d, aO int32
	var h, x, aP, aQ, y, aR, aS, z, aT, aU, l int32
	var bC, bD int64
	_, _, _ = a3, ba, bd
	A = 0
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == A {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 92332
	ba = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	af = g + 6388
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto z
	}
	ag = 2
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto B
	}
	ah = g + 27185
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, g+122245, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	am = m.G1
	Fn7562(m, am+87066, 1575, am+2283)
	a = m.M
	l = 0
c:
	m.G0 = b + 96
	return l
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		l = h
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		l = h
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		l = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = h
	goto c
a:
	aO = m.G1
	Fn7562(m, aO+87066, d, aO+2283)
	a = m.M
	h = 0
	goto h
p:
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		d = v
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		d = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = v
	goto a
d:
	bp = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[247])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if ay == 0 {
		goto D
	}
	br = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, s)
	a = m.M
	az = br
E:
	if 0 <= az {
		goto F
	}
	d = 1585
	goto a
k:
	bl = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[246])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if at == 0 {
		goto G
	}
	bn = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, as, e)
	a = m.M
	au = bn
H:
	if 0 <= au {
		goto I
	}
	v = 1582
	w = e
	goto p
J:
	bh = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[246])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+76))
	if aq == 0 {
		goto K
	}
	bj = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, i)
	a = m.M
	ar = bj
L:
	if 0 <= ar {
		goto d
	}
	d = 1584
	goto a
M:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto q
	}
	be = m.G13
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, an, bf)
	a = m.M
	if bg != 0 {
		goto N
	}
	d = 1582
	goto a
l:
	a6 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[245])))
	if i != a7 {
		goto J
	}
	ad = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[248])))
	J = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[251])))
	a9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a8, J, a9)
	a = m.M
	if j == 0 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		e = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
	e = j
	goto k
m:
	switch l2 + -1 {
	case 0:
		H = A
		goto r
	case 1:
		goto O
	default:
		goto w
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	E = 0
	aW = m.G1
	aX = Fn7687(m, l3, l1+l2<<2, b+64, E, b+80, l2, B, aW+92332, E)
	a = m.M
	if aX < E {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q != 0 {
		F = Q
		goto P
	}
	n = *(*int32)(unsafe.Add(a, uint32(N)+8))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	F = n
P:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		G = S
		goto R
	}
	aY = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < T {
		goto S
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = T + 1
S:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	G = U
R:
	if l2 != 0 {
		s = G
		i = F
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a0 != 0 {
		s = G
		i = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122704
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, o+122245, b+32)
	a = m.M
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	goto n
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto o
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	if H != 0 {
		aa = H
		goto W
	}
	r = *(*int32)(unsafe.Add(a, uint32(N)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	aa = r
W:
	a4 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ab {
		goto Y
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = ab + 1
Y:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	s = ac
	i = aa
	goto l
O:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	H = q
	goto r
x:
	af = g + 6849
	goto y
z:
	ag = 1
	goto A
B:
	ah = g + 122704
	goto C
q:
	ao = Fn7565(m, J)
	a = m.M
	if ao != 0 {
		e = ao
		goto k
	}
	d = 1582
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
K:
	bk = m.Env.PyObject_SetAttr(m, c, ap, i)
	a = m.M
	ar = bk
	goto L
G:
	bo = m.Env.PyObject_SetAttr(m, c, as, e)
	a = m.M
	au = bo
	goto H
I:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
D:
	bs = m.Env.PyObject_SetAttr(m, c, ax, s)
	a = m.M
	az = bs
	goto E
F:
	aA = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[248])))
	K = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[249])))
	bu = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bt, K, bu)
	a = m.M
	if k == 0 {
		goto aa
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		f = k
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB + 1
	f = k
s:
	by = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[250])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if aF == 0 {
		goto ab
	}
	bA = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, c, aE, f)
	a = m.M
	aG = bA
ac:
	if 0 <= aG {
		goto ad
	}
	v = 1586
	w = f
	goto p
aa:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto t
	}
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, aC, bw)
	a = m.M
	if bx != 0 {
		goto ae
	}
	d = 1586
	goto a
t:
	aD = Fn7565(m, K)
	a = m.M
	if aD != 0 {
		f = aD
		goto s
	}
	d = 1586
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
ab:
	bB = m.Env.PyObject_SetAttr(m, c, aE, f)
	a = m.M
	aG = bB
	goto ac
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		h = aJ
		goto h
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	h = aL
	goto h
}
func Fn7959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, N, aT, s, O, z, P, A, Q, aU, aV, B, R, C, S int32
	var t, aW, aX, aY, aZ, a0, T, D, E, U, a1, V, W, F, i, j int32
	var a2, a3, a4, a5, X, Y, G, a6, H, a7, n, Z, aa, a8, a9, ba int32
	var ab, c, ac, bb, I, bc, o, ad, ae, bd, be, bf, af, e, bg, bh int32
	var J, K, ag, ah, ai, aj, ak, p, k, al, am, L, an, ao, ap, aq int32
	var ar, d, as, at, au, av, aw, bi, bj, bk, bl, l, ax, ay, az, aA int32
	var aB, f, g, aC, aD, aE, aF, aG, aH, aI, h, u, aJ, aK, v, aL int32
	var aM, q, w, bm, bn, bo, x, aN, aO, y, aP, aQ, aR, r int32
	var bp int64
	_, _ = aY, bo
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bp = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto m
	}
	O = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 99922
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27185
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+122245, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn7809(m, aR+99716, 839, aR+1441)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 99922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, w+122245, b+32)
	a = m.M
	goto c
B:
	q = i + 2
	goto a
C:
	q = i + 3
	goto a
f:
	Y = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[254])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[255])))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a6, H, a7)
	a = m.M
	if n == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		c = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	c = n
o:
	ac = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[254])))
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[256])))
	bc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bb, I, bc)
	a = m.M
	if o == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		e = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	e = o
p:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G27
	if bg == bh {
		goto F
	}
	ak = b + 60
	p = e
	k = 0
	al = -2147483648
G:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	L = Fn7802(m, p, ak, al)
	a = m.M
	if k == am {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	ar = 0
	if L != 0 {
		goto H
	}
	f = 0
	g = ar
i:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if f == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	aI = m.G1
	Fn7809(m, aI+99716, 840, aI+1441)
	a = m.M
	h = 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		r = h
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		r = h
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = h
	goto e
s:
	T = (2 - l2) & 3
	if T == 0 {
		F = l2
		goto I
	}
	D = l2
	E = b + 72 + l2<<2
	U = T
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a1 == 0 {
		q = D
		goto a
	}
	V = D + 1
	W = U + -1
	if W != 0 {
		D = V
		E = E + 4
		U = W
		goto J
	}
	F = V
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = F
	j = b + 72 + F<<2
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a2 == 0 {
		q = i
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a3 != 0 {
		goto L
	}
	q = i + 1
	goto a
y:
	aZ = m.G1
	a0 = Fn7913(m, l3, O, b+56, b+72, l2, s, aZ+99922)
	a = m.M
	if a0 < 0 {
		goto c
	}
	goto s
m:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aU = m.G1
	aV = Fn7913(m, l3, O, b+56, b+72, l2, s, aU+99922)
	a = m.M
	if aV < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto n
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a4 == 0 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a5 == 0 {
		goto C
	}
	X = i + 4
	if X != 2 {
		i = X
		j = j + 16
		goto K
	}
	goto f
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto Q
	}
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, aa, a9)
	a = m.M
	if ba == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ab = Fn7812(m, H)
	a = m.M
	if ab == 0 {
		goto b
	}
	c = ab
	goto o
t:
	aB = 0
	f = aB
	g = aB
	goto i
E:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto R
	}
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ae, be)
	a = m.M
	if bf == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	af = Fn7812(m, I)
	a = m.M
	if af == 0 {
		goto t
	}
	e = af
	goto p
F:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
S:
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
T:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	ak = b + 56
	p = J
	k = K
	al = 1
	goto G
H:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		f = L
		g = ar
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+52))
	av = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if av == 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto v
	}
	bi = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	l = bi
w:
	if l != 0 {
		goto V
	}
	f = 0
	g = d
	goto i
v:
	if au == 0 {
		goto W
	}
	bj = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bj != 0 {
		bk = Fn7817(m, c, d)
		a = m.M
		l = bk
		goto w
	}
W:
	bl = Fn7818(m, c, d)
	a = m.M
	l = bl
	goto w
V:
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
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		h = l
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		h = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = l
	goto k
}
func Fn8269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a1, b, a2, J, K, Y, a3, a4, p, B, a5, a6, a7, C, Z int32
	var n, aa, e, D, a8, a9, ba, ab, ac, ad, bb, bc, ae, af, ag, ah int32
	var E, L, N, bd, ai, O, d, F, q, f, be, bf, aj, bg, P, ak int32
	var Q, al, am, R, S, an, ao, bh, bi, bj, ap, aq, ar, as, at, G int32
	var au, av, c, aw, ax, ay, bk, bl, az, bm, bn, bo, w, T, U, aA int32
	var aB, aC, bp, bq, x, aD, aE, aF, aG, br, bs, bt, y, aH, g, aI int32
	var bu, V, bv, W, aJ, aK, H, r, s, t, u, v, aL, aM, h, i int32
	var j, k, l, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, z, aX, o int32
	var I, aY, aZ, a0, A int32
	var bw int64
	_, _ = a7, ba
	X = 0
	a1 = m.G0
	b = a1 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	a2 = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == X {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 26120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 122704
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, D+122245, b)
	a = m.M
a:
	a0 = m.G1
	Fn8000(m, a0+26080, 1655, a0+3548)
	a = m.M
	A = 0
e:
	m.G0 = b + 64
	return A
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		A = o
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aY {
		A = o
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aZ
	if aZ != 0 {
		A = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	A = o
	goto e
c:
	aX = m.G1
	Fn8000(m, aX+26080, z, aX+3548)
	a = m.M
	o = aa
	goto b
y:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bb = m.G28
	if ad == bb {
		goto z
	}
	bc = m.G29
	if ad != bc {
		goto A
	}
z:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if ae <= 1073741823 {
		goto B
	}
	O = 0
	d = n
	F = 0
p:
	q = O
	f = 0
C:
	if F != 0 {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G28
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if be != bf {
		goto E
	}
	if aj <= q {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(bg+q<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if ak < 1073741824 {
		am = ak
		R = P
		goto q
	}
	S = P
r:
	av = q + 1
	c = S
F:
	if f == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G9
	bl = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[258])))
	if ay == bk {
		goto G
	}
	bm = m.G33
	if ay != bm {
		goto H
	}
G:
	bn = Fn8158(m, c, az)
	a = m.M
	w = bn
I:
	T = 0
	U = 1660
	if w != 0 {
		goto J
	}
	aA = 0
	r = aA
	s = c
	t = U
	u = T
	v = aA
g:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		h = r
		i = d
		j = t
		k = u
		l = v
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		h = r
		i = d
		j = t
		k = u
		l = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = r
	i = d
	j = t
	k = u
	l = v
d:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if i == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if k == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if h == 0 {
		z = j
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		z = j
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		z = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	z = j
	goto c
K:
	if p == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
l:
	aa = 0
	e = m.Env.PyList_New(m, aa)
	a = m.M
	if e != 0 {
		goto y
	}
	z = 1659
	goto c
n:
	if l2 != 1 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	n = C
	goto l
o:
	a3 = m.G1
	a4 = Fn8137(m, l3, l1+l2<<2, b+56, b+52, l2, J, a3+26120)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a4 < 0 {
		goto K
	}
	if l2 != 0 {
		n = p
		goto l
	}
	if p != 0 {
		n = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 26120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 122704
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, B+122245, b+32)
	a = m.M
	goto a
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto o
A:
	ag = 1660
	ah = 0
	E = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if E != 0 {
		goto N
	}
	L = 0
	h = L
	i = L
	j = ag
	k = ah
	l = L
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
	af = 0
	O = af
	d = n
	F = af
	goto p
N:
	N = 0
	bd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	if ai == N {
		h = N
		i = E
		j = ag
		k = ah
		l = N
		goto d
	}
	O = -1
	d = E
	F = ai
	goto p
O:
	r = g
	s = c
	t = 1659
	u = T
	v = 0
	goto g
P:
	at = 1660
	G = 0
	if f != 0 {
		r = G
		s = f
		t = at
		u = G
		v = G
		goto g
	}
	au = 0
	h = au
	i = d
	j = at
	k = au
	l = G
	goto d
f:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if f != 0 {
		goto Q
	}
	o = e
	goto b
D:
	an = m.T0[F].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if an != 0 {
		av = q
		c = an
		goto F
	}
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto f
	}
	bh = m.G18
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = Fn8024(m, ao, bi)
	a = m.M
	if bj == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
	S = R
	goto r
E:
	if aj <= q {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		S = Q
		goto r
	}
	am = al
	R = Q
	goto q
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ar <= 1073741823) {
		o = e
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		o = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = e
	goto b
H:
	bo = m.Env.PyObject_GetItem(m, c, az)
	a = m.M
	w = bo
	goto I
J:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
R:
	aC = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if x == 0 {
		r = 0
		s = c
		t = U
		u = T
		v = w
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	br = m.G5
	bs = m.G21
	bt = m.G22
	if x == br {
		goto S
	}
	y = bs
T:
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aH + 1
U:
	g = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if g != 0 {
		goto V
	}
	r = 0
	s = c
	t = U
	u = y
	v = w
	goto g
S:
	y = bt
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
W:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = c
	bu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bu <= V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V + 1
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bv+V<<2))) = g
	H = 0
m:
	if H == 0 {
		q = av
		f = c
		goto C
	}
	goto O
X:
	W = m.Env.PyList_Append(m, e, g)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		H = W
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		H = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = W
	goto m
}
func Fn8305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, K, aN, p, L, z, N, A, O, aO, aP, B, P, C, Q int32
	var q, aQ, aR, aS, aT, aU, R, D, E, S, aV, T, U, F, h, i int32
	var aW, aX, aY, aZ, V, W, a0, a1, G, a2, k, X, Y, a3, a4, a5 int32
	var Z, d, a6, aa, a7, ab, a8, a9, e, r, ac, ba, bb, H, I, ad int32
	var ae, af, ag, l, ah, j, ai, aj, bc, bd, f, ak, al, am, an, be int32
	var ao, bf, ap, bg, bh, c, s, aq, bi, ar, bj, as, bk, bl, at, bm int32
	var bn, bo, bp, au, av, t, aw, ax, ay, az, aA, aB, J, aC, g, u int32
	var aD, aE, v, aF, aG, n, w, bq, br, bs, x, aH, aI, y, aJ, aK int32
	var aL, o int32
	var bt int64
	_, _ = aS, bs
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	bt = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	L = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 63233
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+122245, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aL = m.G1
	Fn8000(m, aL+63193, 2415, aL+3548)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 63233
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, w+122245, b+32)
	a = m.M
	goto c
y:
	n = h + 2
	goto b
z:
	n = h + 3
	goto b
f:
	W = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[263])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[264])))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a1, G, a2)
	a = m.M
	if k == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		d = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
	d = k
n:
	a6 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[265])))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ab == 0 {
		goto B
	}
	a8 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	e = a8
C:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto D
	}
	if 1073741823 < r {
		goto o
	}
	ac = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = m.G27
	if ba == bb {
		goto E
	}
	l = e
	ah = b + 64 | 4
	j = 0
	ai = -2147483645
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	aj = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	f = Fn7993(m, l, ah, ai)
	a = m.M
	if j == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if f == 0 {
		goto a
	}
	be = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[268])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ap == 0 {
		goto G
	}
	bg = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	c = bg
H:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto I
	}
	if 1073741823 < s {
		goto q
	}
	aq = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	bi = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[269])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bj)+64))
	if as == 0 {
		goto J
	}
	bk = m.G1
	bl = m.Env.Py_EnterRecursiveCall(m, bk+12537)
	a = m.M
	if bl != 0 {
		goto i
	}
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if at != 0 {
		t = at
		goto r
	}
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm != 0 {
		goto i
	}
	bn = m.G1
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.Env.PyErr_SetString(m, bp, bn+50997)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto a
	}
	J = c
s:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a:
	aC = m.G1
	Fn8000(m, aC+63193, 2424, aC+3548)
	a = m.M
	g = 0
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = g
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		o = g
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = g
	goto e
t:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto K
	}
	D = l2
	E = b + 56 + l2<<2
	S = R
L:
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if aV == 0 {
		n = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto L
	}
	F = T
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = F
	i = b + 56 + F<<2
M:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if aW == 0 {
		n = h
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aX != 0 {
		goto N
	}
	n = h + 1
	goto b
v:
	aT = m.G1
	aU = Fn8137(m, l3, L, b+64, b+56, l2, p, aT+63233)
	a = m.M
	if aU < 0 {
		goto c
	}
	goto t
l:
	if l2 != 2 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aO = m.G1
	aP = Fn8137(m, l3, L, b+64, b+56, l2, p, aO+63233)
	a = m.M
	if aP < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto m
N:
	aY = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aY == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aZ == 0 {
		goto z
	}
	V = h + 4
	if V != 2 {
		h = V
		i = i + 16
		goto M
	}
	goto f
A:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto S
	}
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, Y, a4)
	a = m.M
	if a5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	Z = Fn8003(m, G)
	a = m.M
	if Z == 0 {
		goto a
	}
	d = Z
	goto n
B:
	a9 = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	e = a9
	goto C
D:
	if 1073741823 < r {
		goto a
	}
	az = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto a
	}
	J = d
	goto s
E:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
T:
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
U:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	l = H
	ah = b + 64
	j = I
	ai = 4
	goto F
G:
	bh = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	c = bh
	goto H
I:
	if 1073741823 < s {
		goto a
	}
	ay = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay == 0 {
		J = f
		goto s
	}
	goto a
r:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		g = t
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		g = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = t
	goto j
J:
	au = 0
	av = m.Env.PyObject_Call(m, c, ar, au)
	a = m.M
	if av == au {
		goto i
	}
	t = av
	goto r
}
func Fn8548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aO, b, T, p, U, B, V, C, W, D, X, aP, aQ, E, Y int32
	var F, Z, G, aa, q, aR, aS, aT, aU, aV, ab, ac, H, I, aW, J int32
	var K, i, j, aX, aY, aZ, a0, ad, d, ae, k, a1, a2, l, n, af int32
	var ag, L, N, ah, ai, r, e, f, s, c, aj, ak, al, am, O, an int32
	var P, Q, a3, a4, g, ao, a5, a6, t, ap, aq, ar, as, at, au, av int32
	var aw, ax, a7, ay, az, u, R, aA, h, v, aB, aC, aD, aE, aF, aG int32
	var o, w, a8, a9, ba, x, aH, aI, y, aJ, aK, z, aL, aM, aN, A int32
	var bb, bc int64
	_, _ = aT, ba
	S = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == S {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto n
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, q+122245, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aN = m.G1
	Fn8389(m, aN+104299, 1083, aN+1881)
	a = m.M
	A = 0
i:
	m.G0 = b + 96
	return A
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+122245, b+32)
	a = m.M
	goto b
z:
	o = j + 2
	goto a
A:
	o = j + 3
	goto a
B:
	o = l2 + I
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
C:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G27
	if a1 == a2 {
		goto D
	}
	r = b + 68
	e = 0
	f = d
	s = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = Fn8382(m, f, r, s)
	a = m.M
	if e == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if c == 0 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		P = O
		goto F
	}
	an = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	P = an
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	g = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[274])))
	if g == 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
H:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[275])))
	t = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483647), g)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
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
	if t == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av <= 1073741823 {
		goto I
	}
	h = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		A = h
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		A = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = h
	goto i
u:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		K = l2
		goto J
	}
	H = b + 80 + l2<<2
	I = 0
K:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 0 {
		goto B
	}
	J = I + 1
	if ac^J != 3 {
		H = H + 4
		I = J
		goto K
	}
	K = l2 + J
J:
	if uint32(l2) < 3 {
		goto d
	}
	i = b + 80 + K<<2
	j = K
L:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if aX == 0 {
		o = j
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aY != 0 {
		goto M
	}
	o = j + 1
	goto a
w:
	aU = m.G1
	aV = Fn8446(m, l3, U, b+64, b+80, l2, p, aU+105029)
	a = m.M
	if aV < 0 {
		goto b
	}
	goto u
n:
	if l2 != 3 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto d
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aP = m.G1
	aQ = Fn8446(m, l3, U, b+64, b+80, l2, p, aP+105029)
	a = m.M
	if aQ < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto d
	}
	goto u
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto o
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto p
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aZ == 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a0 == 0 {
		goto A
	}
	ad = j + 4
	if ad != 3 {
		i = i + 16
		j = ad
		goto L
	}
	goto d
D:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
T:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
U:
	L = 2
	N = b + 64
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		r = N
		e = n
		f = l
		s = L
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		r = N
		e = n
		f = l
		s = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = N
	e = n
	f = l
	s = L
	goto j
v:
	if 1073741823 < R {
		h = u
		goto f
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		h = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = u
	goto f
I:
	az = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	u = c
	R = az
	goto v
E:
	ay = m.G1
	Fn8389(m, ay+104299, 1087, ay+1881)
	a = m.M
	h = 0
	goto f
e:
	ax = m.G1
	Fn8389(m, ax+104299, 1088, ax+1881)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 0
	R = a7
	goto v
G:
	if 1073741823 < P {
		goto e
	}
	aw = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn8553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aO, b, T, p, U, B, V, C, W, D, X, aP, aQ, E, Y int32
	var F, Z, G, aa, q, aR, aS, aT, aU, aV, ab, ac, H, I, aW, J int32
	var K, i, j, aX, aY, aZ, a0, ad, d, ae, k, a1, a2, l, n, af int32
	var ag, L, N, ah, ai, r, e, f, s, c, aj, ak, al, am, O, an int32
	var P, Q, a3, a4, g, ao, a5, a6, t, ap, aq, ar, as, at, au, av int32
	var aw, ax, a7, ay, az, u, R, aA, h, v, aB, aC, aD, aE, aF, aG int32
	var o, w, a8, a9, ba, x, aH, aI, y, aJ, aK, z, aL, aM, aN, A int32
	var bb, bc int64
	_, _ = aT, ba
	S = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == S {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto n
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, q+122245, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aN = m.G1
	Fn8389(m, aN+104637, 1141, aN+1881)
	a = m.M
	A = 0
i:
	m.G0 = b + 96
	return A
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+122245, b+32)
	a = m.M
	goto b
z:
	o = j + 2
	goto a
A:
	o = j + 3
	goto a
B:
	o = l2 + I
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
C:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G27
	if a1 == a2 {
		goto D
	}
	r = b + 68
	e = 0
	f = d
	s = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = Fn8382(m, f, r, s)
	a = m.M
	if e == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if c == 0 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		P = O
		goto F
	}
	an = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	P = an
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	g = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[274])))
	if g == 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
H:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[275])))
	t = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483647), g)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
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
	if t == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av <= 1073741823 {
		goto I
	}
	h = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		A = h
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		A = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = h
	goto i
u:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		K = l2
		goto J
	}
	H = b + 80 + l2<<2
	I = 0
K:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 0 {
		goto B
	}
	J = I + 1
	if ac^J != 3 {
		H = H + 4
		I = J
		goto K
	}
	K = l2 + J
J:
	if uint32(l2) < 3 {
		goto d
	}
	i = b + 80 + K<<2
	j = K
L:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if aX == 0 {
		o = j
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aY != 0 {
		goto M
	}
	o = j + 1
	goto a
w:
	aU = m.G1
	aV = Fn8446(m, l3, U, b+64, b+80, l2, p, aU+105029)
	a = m.M
	if aV < 0 {
		goto b
	}
	goto u
n:
	if l2 != 3 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto d
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aP = m.G1
	aQ = Fn8446(m, l3, U, b+64, b+80, l2, p, aP+105029)
	a = m.M
	if aQ < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto d
	}
	goto u
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto o
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto p
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aZ == 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a0 == 0 {
		goto A
	}
	ad = j + 4
	if ad != 3 {
		i = i + 16
		j = ad
		goto L
	}
	goto d
D:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
T:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
U:
	L = 2
	N = b + 64
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		r = N
		e = n
		f = l
		s = L
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		r = N
		e = n
		f = l
		s = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = N
	e = n
	f = l
	s = L
	goto j
v:
	if 1073741823 < R {
		h = u
		goto f
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		h = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = u
	goto f
I:
	az = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	u = c
	R = az
	goto v
E:
	ay = m.G1
	Fn8389(m, ay+104637, 1145, ay+1881)
	a = m.M
	h = 0
	goto f
e:
	ax = m.G1
	Fn8389(m, ax+104637, 1146, ax+1881)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 0
	R = a7
	goto v
G:
	if 1073741823 < P {
		goto e
	}
	aw = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn9457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aS, b, z, k, R, A, S, B, T, C, U, D, V, E, W int32
	var aT, aU, F, X, G, Y, H, Z, I, aa, J, ab, l, aV, aW, aX int32
	var aY, aZ, ac, K, ad, L, a0, ae, af, N, d, e, a1, a2, a3, a4 int32
	var ag, ah, n, ai, a5, a6, a7, aj, a8, c, a9, ba, bb, bc, O, P int32
	var ak, al, am, an, ao, g, f, ap, aq, ar, as, at, au, av, h, o int32
	var aw, ax, p, ay, az, q, aA, aB, r, aC, aD, s, aE, aF, i, t int32
	var bd, be, bf, u, aG, aH, v, aI, aJ, w, aK, aL, x, aM, aN, y int32
	var aO, aP, aQ, j int32
	var aR, bg, bh, bi int64
	_, _, _ = aX, a7, bf
	Q = 0
	aS = m.G0
	b = aS - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	z = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	if l3 == Q {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto o
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 111362
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 27185
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, l+122245, b+16)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	aQ = m.G1
	Fn9291(m, aQ+111111, 304, aQ+1402)
	a = m.M
	j = 0
d:
	m.G0 = b + 144
	return j
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 111362
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 27185
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, t+122245, b+48)
	a = m.M
	goto b
z:
	i = e + 2
	goto a
A:
	i = e + 3
	goto a
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if n != 0 {
		goto B
	}
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 38531
	a5 = m.G11
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, ai+61685, b)
	a = m.M
C:
	av = m.G1
	Fn9291(m, av+111111, 304, av+1402)
	a = m.M
	h = 0
D:
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if p == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if q == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if r == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		j = h
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		j = h
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = h
	goto d
t:
	ac = (1 - l2) & 3
	if ac == 0 {
		N = l2
		goto E
	}
	K = b + 112 + l2<<2
	ad = ac
	L = l2
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a0 == 0 {
		i = L
		goto a
	}
	ae = L + 1
	af = ad + -1
	if af != 0 {
		K = K + 4
		ad = af
		L = ae
		goto F
	}
	N = ae
E:
	if uint32(l2+-2) < 3 {
		goto e
	}
	d = b + 112 + N<<2
	e = N
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1 == 0 {
		i = e
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a2 != 0 {
		goto H
	}
	i = e + 1
	goto a
w:
	aY = m.G1
	aZ = Fn9411(m, l3, R, b+80, b+112, l2, k, aY+111362)
	a = m.M
	if aZ < 0 {
		goto b
	}
	goto t
o:
	if l2 != 5 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	aT = m.G1
	aU = Fn9411(m, l3, R, b+80, b+112, l2, k, aT+111362)
	a = m.M
	if aU < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto t
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	goto p
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	goto q
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	goto r
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	goto s
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if a4 == 0 {
		goto A
	}
	ag = e + 4
	if ag != 5 {
		d = d + 16
		e = ag
		goto G
	}
	goto e
B:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		c = n
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c = a8
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G27
	if bb == bc {
		goto T
	}
	ao = b + 84
	g = c
	f = 0
	ap = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aq = Fn9290(m, g, ao, ap)
	a = m.M
	if f == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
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
	if aq != 0 {
		h = aq
		goto D
	}
	goto C
T:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
V:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
W:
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
	ao = b + 80
	g = O
	f = P
	ap = 3
	goto U
}
func Fn9467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aS, b, z, k, R, A, S, B, T, C, U, D, V, E, W int32
	var aT, aU, F, X, G, Y, H, Z, I, aa, J, ab, l, aV, aW, aX int32
	var aY, aZ, ac, K, ad, L, a0, ae, af, N, d, e, a1, a2, a3, a4 int32
	var ag, ah, n, ai, a5, a6, a7, aj, a8, c, a9, ba, bb, O, P, ak int32
	var al, am, an, ao, g, ap, f, aq, ar, as, at, au, av, h, o, aw int32
	var ax, p, ay, az, q, aA, aB, r, aC, aD, s, aE, aF, i, t, bc int32
	var bd, be, u, aG, aH, v, aI, aJ, w, aK, aL, x, aM, aN, y, aO int32
	var aP, aQ, j int32
	var aR, bf, bg, bh int64
	_, _, _ = aX, a7, be
	Q = 0
	aS = m.G0
	b = aS - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	z = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	if l3 == Q {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto o
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 112840
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 27185
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, l+122245, b+16)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	aQ = m.G1
	Fn9291(m, aQ+112726, 337, aQ+1402)
	a = m.M
	j = 0
d:
	m.G0 = b + 144
	return j
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 112840
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 27185
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, t+122245, b+48)
	a = m.M
	goto b
z:
	i = e + 2
	goto a
A:
	i = e + 3
	goto a
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if n != 0 {
		goto B
	}
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 38531
	a5 = m.G11
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, ai+61685, b)
	a = m.M
C:
	av = m.G1
	Fn9291(m, av+112726, 337, av+1402)
	a = m.M
	h = 0
D:
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if p == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if q == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if r == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		j = h
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		j = h
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = h
	goto d
t:
	ac = (1 - l2) & 3
	if ac == 0 {
		N = l2
		goto E
	}
	K = b + 112 + l2<<2
	ad = ac
	L = l2
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a0 == 0 {
		i = L
		goto a
	}
	ae = L + 1
	af = ad + -1
	if af != 0 {
		K = K + 4
		ad = af
		L = ae
		goto F
	}
	N = ae
E:
	if uint32(l2+-2) < 3 {
		goto e
	}
	d = b + 112 + N<<2
	e = N
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1 == 0 {
		i = e
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a2 != 0 {
		goto H
	}
	i = e + 1
	goto a
w:
	aY = m.G1
	aZ = Fn9411(m, l3, R, b+80, b+112, l2, k, aY+112840)
	a = m.M
	if aZ < 0 {
		goto b
	}
	goto t
o:
	if l2 != 5 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	aT = m.G1
	aU = Fn9411(m, l3, R, b+80, b+112, l2, k, aT+112840)
	a = m.M
	if aU < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto t
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	goto p
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	goto q
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	goto r
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	goto s
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if a4 == 0 {
		goto A
	}
	ag = e + 4
	if ag != 5 {
		d = d + 16
		e = ag
		goto G
	}
	goto e
B:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		c = n
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c = a8
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G27
	if ba == bb {
		goto T
	}
	ao = -2147483647
	g = c
	ap = b + 84
	f = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aq = Fn9290(m, g, ap, ao)
	a = m.M
	if f == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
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
	if aq != 0 {
		h = aq
		goto D
	}
	goto C
T:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
V:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
W:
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
	ao = 2
	g = O
	ap = b + 80
	f = P
	goto U
}
func Fn10576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, O, aV, D, E, P, aW, aX, Q, aY, t, R, F, aZ, u int32
	var a0, a1, a2, v, S, T, G, U, a3, w, V, H, W, o, a4, I int32
	var a5, p, X, x, a6, a7, a8, y, Y, Z, aa, ab, a9, ba, bb, ac int32
	var g, bc, ad, bd, ae, be, bf, c, af, ag, ah, ai, J, bg, bh, d int32
	var aj, ak, al, bi, K, bj, q, am, an, bk, bl, bm, ao, e, bn, bo int32
	var L, N, ap, aq, ar, as, h, f, at, au, bp, l, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, j, i, k, aJ, aK, z int32
	var A, aL, aM, n, aN, aO, aP, r, B, aQ, aR, C, aS, aT, s int32
	var bq int64
	_, _ = a2, a8
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	bq = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 46947
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 122704
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, x+122245, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	aa = m.G1
	Fn10462(m, aa+46850, 67, aa+1578)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		s = r
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		s = r
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		s = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = r
	goto d
a:
	aP = m.G1
	Fn10462(m, aP+46850, 68, aP+1578)
	a = m.M
	r = 0
	goto n
h:
	bc = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[285])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ae == 0 {
		goto A
	}
	be = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	c = be
B:
	if c != 0 {
		goto C
	}
	af = 0
	j = af
	i = g
	k = af
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if k == 0 {
		n = j
		goto i
	}
	z = j
	A = k
D:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		n = z
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		n = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	n = z
i:
	if n == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
E:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto F
	}
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ab, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	ac = Fn10465(m, I)
	a = m.M
	if ac == 0 {
		goto a
	}
	g = ac
	goto h
j:
	W = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[283])))
	I = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[284])))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a4, I, a5)
	a = m.M
	if p == 0 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		g = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
	g = p
	goto h
l:
	if l2 != 1 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	a3 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[282])))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	H = w
	goto j
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
m:
	aW = m.G1
	aX = Fn10563(m, l3, l1+l2<<2, b+64, b+56, l2, D, aW+46947)
	a = m.M
	if aX < 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q != 0 {
		F = Q
		goto I
	}
	aY = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[282])))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	F = t
I:
	if l2 != 0 {
		H = F
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aZ != 0 {
		H = F
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 46947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122704
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+122245, b+32)
	a = m.M
	goto e
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	goto m
A:
	bf = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	c = bf
	goto B
C:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ai + 1
L:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	d = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), J)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if d == 0 {
		z = J
		A = c
		goto D
	}
	al = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[283])))
	K = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[287])))
	bj = *(*int32)(unsafe.Add(a, uint32(K)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bi, K, bj)
	a = m.M
	if q == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		e = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	e = q
r:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G27
	if bn == bo {
		goto N
	}
	h = c
	f = 0
	at = b + 64 | 4
	au = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bp = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[288])))
	if l == 0 {
		goto P
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = av + 1
Q:
	aw = m.Env.PyObject_Vectorcall(m, h, at, au, l)
	a = m.M
	if f == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aw == 0 {
		goto a
	}
	r = aw
	goto n
M:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto w
	}
	bk = m.G13
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, an, bl)
	a = m.M
	if bm != 0 {
		goto R
	}
	j = 0
	i = d
	k = c
	goto b
w:
	ao = Fn10465(m, K)
	a = m.M
	if ao != 0 {
		e = ao
		goto r
	}
	j = 0
	i = d
	k = c
	goto b
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
N:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
S:
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aq + 1
T:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto x
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	h = L
	f = N
	at = b + 64
	au = 2
	goto O
P:
	if f == 0 {
		j = e
		i = d
		k = h
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		j = e
		i = d
		k = h
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		j = e
		i = d
		k = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
	i = d
	k = h
	goto b
}
func Fn11357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, f, aP, g, aQ, y, N, aR, aS, z, O, A, B, C, P int32
	var Q, D, E, R, aT, S, T, aU, aV, F, U, G, V, aW, W, aX int32
	var aY, X, aZ, Y, a0, Z, h, aa, i, ab, j, ac, a1, ad, a2, ae int32
	var k, af, a3, ag, a4, ah, l, ai, aj, H, I, a5, ak, al, J, c int32
	var d, a6, a7, a8, a9, am, n, an, ba, bb, bc, bd, be, K, bf, bg int32
	var bh, bi, bj, ao, bk, o, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, bl, aA, bm, bn, p, bo, bp, bq, e, q, br, bs, bt, r, aB int32
	var aC, s, aD, aE, t, aF, aG, u, aH, aI, v, aJ, aK, w, aL, aM int32
	var aN, x int32
	var L, bu, bv, bw int64
	_, _, _, _ = be, bi, bq, bt
	aO = m.G0
	b = aO - 160
	m.G0 = b
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	f = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	bu = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	if l3 == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto m
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 51324
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 122704
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, p+122245, b+16)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if s == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if u == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if v == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if w == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aN = m.G1
	Fn11121(m, aN+51307, 959, aN+2982)
	a = m.M
	x = 0
j:
	m.G0 = b + 160
	return x
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if r == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q + 51324
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + 122704
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, q+122245, b+64)
	a = m.M
	goto a
u:
	e = c + 2
	goto b
v:
	e = c + 3
	goto b
w:
	bj = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ao {
		goto x
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = ao + 1
x:
	o = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if o == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	bl = m.G5
	if 1073741823 < az {
		x = bl
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	bm = m.G5
	if aA != 0 {
		x = bm
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bn = m.G5
	x = bn
	goto j
l:
	if l2 != 1 {
		goto t
	}
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 51324
	bf = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, K+107563, b)
	a = m.M
	goto a
m:
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+87)))
	if aS&4 == 0 {
		goto y
	}
	z = l2 << 2
	O = l1 + z
	A = b + 96 + z
	B = 0
z:
	C = B << 2
	P = *(*int32)(unsafe.Add(a, uint32(l3+16+C)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if Q == 0 {
		goto A
	}
	D = b + 128 + z
	E = A + 4
	R = Q
B:
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	if aT == P {
		goto C
	}
	S = 4
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if T != 0 {
		D = D + S
		E = E + S
		R = T
		goto B
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aU = m.G1
	aV = Fn11254(m, P, b+96, A, b+156, aU+51324)
	a = m.M
	switch aV + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto D
	}
r:
	W = B + 1
	if W != g {
		B = W
		goto z
	}
E:
	X = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if X != 0 {
		h = X
		goto F
	}
	aZ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Y {
		goto G
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = Y + 1
G:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	h = Z
F:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aa != 0 {
		j = aa
		goto H
	}
	i = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	j = i
H:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ac != 0 {
		k = ac
		goto J
	}
	a1 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ad {
		goto K
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = ad + 1
K:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	k = ae
J:
	af = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if af != 0 {
		l = af
		goto L
	}
	a3 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ag {
		goto M
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ag + 1
M:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ah
	l = ah
L:
	if 0 < l2 {
		goto d
	}
	ai = (1 - l2) & 3
	if ai == 0 {
		J = l2
		goto N
	}
	aj = ai
	H = l2
	I = b + 128 + l2<<2
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a5 == 0 {
		e = H
		goto b
	}
	ak = H + 1
	al = aj + -1
	if al != 0 {
		aj = al
		H = ak
		I = I + 4
		goto O
	}
	J = ak
N:
	if uint32(l2+2) < 3 {
		goto d
	}
	c = J
	d = b + 128 + J<<2
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a6 == 0 {
		e = c
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a7 != 0 {
		goto Q
	}
	e = c + 1
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	goto m
y:
	aX = m.G1
	aY = Fn11256(m, l3, b+96, b+128, l2, g, aX+51324, 1)
	a = m.M
	if aY < 0 {
		goto a
	}
	goto E
D:
	G = *(*int32)(unsafe.Add(a, uint32(O+C)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
S:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+128+aW<<2))) = G
	goto r
C:
	F = *(*int32)(unsafe.Add(a, uint32(O+C)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(D))) = F
	goto r
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if n != 0 {
		goto w
	}
	an = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an + 51324
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, an+107563, b+48)
	a = m.M
	goto a
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if a8 == 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if a9 == 0 {
		goto v
	}
	am = c + 4
	if am != 1 {
		c = am
		d = d + 16
		goto P
	}
	goto d
	goto d
}
func Fn11358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, aZ, b, c, h, U, C, D, V, a0, a1, W, a2, X, a3, Y int32
	var E, Z, a4, aa, a5, ab, F, ac, i, ad, G, ae, a6, af, a7, ag int32
	var H, ah, a8, ai, a9, aj, I, ak, ba, al, bb, am, J, bc, j, bd int32
	var be, bf, k, an, ao, K, ap, bg, l, bh, aq, bi, bj, n, ar, bk int32
	var d, bl, as, bm, at, bn, e, L, N, O, P, Q, R, bo, S, o int32
	var au, av, p, aw, ax, q, ay, az, r, aA, aB, s, aC, aD, t, aE int32
	var aF, u, aG, aH, aI, aJ, v, bp, bq, br, w, aK, aL, x, aM, aN int32
	var y, aO, aP, z, aQ, aR, A, aS, aT, B, aU, aV, aW, aX, aY, f int32
	var T, bs, bt, bu, bv int64
	_, _ = bf, br
	g = 0
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == g {
		f = g
		goto a
	}
	h = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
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
	switch l2 {
	case 0:
		goto s
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 51324
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 122704
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, v+122245, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if A == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if B == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aW {
		goto t
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aY = m.G1
	Fn11121(m, aY+51307, 973, aY+2982)
	a = m.M
	f = g
a:
	m.G0 = b + 128
	return f
j:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	S = Fn11359(m, bo, N, L, O, Q, R, P, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aI {
		f = S
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		f = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = S
	goto a
r:
	if l2 != 1 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	bg = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(bg)))
	if l < 1073741824 {
		goto A
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
u:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	n = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ar + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	bk = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(bk)))
	if d < 1073741824 {
		goto C
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
v:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
w:
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	L = e
	N = e
	O = n
	P = e
	Q = e
	R = e
	goto j
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if k == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
s:
	a0 = m.G1
	a1 = Fn11252(m, l3, l1+l2<<2, b+64, c, b+96, l2, C, a0+51324, 1)
	a = m.M
	if a1 < 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W != 0 {
		E = W
		goto D
	}
	a2 = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < X {
		goto E
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = X + 1
E:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	E = Y
D:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != 0 {
		F = Z
		goto F
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto G
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
G:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	F = ab
F:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac != 0 {
		G = ac
		goto H
	}
	i = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	G = i
H:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ae != 0 {
		H = ae
		goto J
	}
	a6 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < af {
		goto K
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = af + 1
K:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	H = ag
J:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah != 0 {
		I = ah
		goto L
	}
	a8 = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ai {
		goto M
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ai + 1
M:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	I = aj
L:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ak != 0 {
		J = ak
		goto N
	}
	ba = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < al {
		goto O
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = al + 1
O:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	J = am
N:
	if l2 != 0 {
		L = F
		N = E
		O = G
		P = J
		Q = H
		R = I
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bc != 0 {
		L = F
		N = E
		O = G
		P = J
		Q = H
		R = I
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 51324
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122704
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, j+122245, b+32)
	a = m.M
	goto c
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto s
A:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	if l == 1073741823 {
		goto u
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = l + 2
	goto u
Q:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	if 1073741821 < d {
		goto w
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = d + 3
	goto w
C:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	if d != 1073741823 {
		goto Q
	}
	goto v
	goto v
}
