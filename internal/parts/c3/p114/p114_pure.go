//go:build !arm64 && !amd64

package p114

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p113"
	"unsafe"
)

func Fn390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a6, d, T, a7, G, a8, u, U, a9, V, W, ba, bb, bc, H, bd int32
	var v, I, X, be, bf, bg, J, Y, bh, bi, b, bj, K, Z, bk, bl int32
	var c, aa, bm, L, bn, w, ab, ac, bo, bp, bq, ad, i, br, ae, bs int32
	var af, bt, bu, e, ag, ah, ai, bv, bw, aj, bx, by, ak, al, am, an int32
	var ao, k, ap, bz, N, bA, x, aq, ar, bB, bC, bD, as, j, bE, at int32
	var bF, au, bG, bH, s, av, aw, bI, bJ, O, P, ax, ay, az, aA, t int32
	var y, aB, aC, aD, o, aE, aF, aG, aH, aI, aJ, aK, aL, A, aM, bK int32
	var bL, bM, B, aN, aO, Q, C, R, aP, aQ, D, aR, aS, p, E, aT int32
	var aU, aV, aW, l, n, aX, bN, S, bO, z, aY, aZ, bP, bQ, bR, a0 int32
	var f, g, h, a1, q, r, F, a2, a3, a4, a5 int32
	a6 = m.G0
	d = a6 - 48
	m.G0 = d
	T = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[0])))
	G = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[1])))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, a7, G, a8)
	a = m.M
	if u == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if U < 1073741824 {
		goto A
	}
	a9 = m.G5
	if u == a9 {
		goto b
	}
j:
	aW = 0
	l = aW
	n = aW
c:
	aX = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[0])))
	S = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[1])))
	bO = *(*int32)(unsafe.Add(a, uint32(S)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bN, S, bO)
	a = m.M
	if z == 0 {
		goto B
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		q = l
		r = n
		F = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aY + 1
	q = l
	r = n
	F = z
d:
	if q == 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	if r == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	m.G0 = d + 48
	return F
a:
	a1 = m.G1
	Fn265(m, a1+3590, h, a1+1573)
	a = m.M
	q = f
	r = g
	F = 0
	goto d
k:
	aV = 0
	f = aV
	g = aV
	h = 154
	goto a
b:
	bg = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[2])))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		b = J
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[2])))
	b = bi
C:
	bj = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[3])))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		c = K
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[3])))
	c = bl
D:
	aa = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[0])))
	L = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	bn = *(*int32)(unsafe.Add(a, uint32(L)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bm, L, bn)
	a = m.M
	if w == 0 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		i = w
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
	i = w
l:
	br = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[5])))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if af == 0 {
		goto F
	}
	bt = m.T0[af].(func(*base.Module, int32, int32) int32)(m, i, ae)
	a = m.M
	e = bt
G:
	if e == 0 {
		Q = i
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b
	ai = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bw
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = 25
	am = 31
	an = 2
	ao = 7
	k = Fn387(m, d+16, 5, bx+by<<1+8, ak<<(uint(al)%32)>>(uint(am)%32)+int32(uint32(ak)>>(uint(an)%32))&ao|(aj<<(uint(al)%32)>>(uint(am)%32)+int32(uint32(aj)>>(uint(an)%32))&ao))
	a = m.M
	if k != 0 {
		goto H
	}
	D = 0
I:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		p = D
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		p = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = D
h:
	E = 157
	if p == 0 {
		f = b
		g = c
		h = E
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		f = b
		g = c
		h = E
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		f = b
		g = c
		h = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = b
	g = c
	h = E
	goto a
n:
	if 1073741823 < I {
		goto o
	}
	X = I + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	be = m.G5
	if v != be {
		goto j
	}
	goto b
z:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto J
	}
	ba = m.G18
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, W, bb)
	a = m.M
	if bc == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	H = Fn268(m, G)
	a = m.M
	if H == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	v = H
	I = bd
	goto n
A:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	v = u
	I = V
	goto n
o:
	bf = m.G5
	if v != bf {
		goto j
	}
	goto b
E:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto p
	}
	bo = m.G18
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, ac, bp)
	a = m.M
	if bq != 0 {
		goto K
	}
	f = b
	g = c
	h = 157
	goto a
p:
	ad = Fn268(m, L)
	a = m.M
	if ad != 0 {
		i = ad
		goto l
	}
	f = b
	g = c
	h = 157
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
F:
	bu = m.Env.PyObject_GetAttr(m, i, ae)
	a = m.M
	e = bu
	goto G
q:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto r
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	if e == 0 {
		p = R
		goto h
	}
	D = R
	goto I
g:
	C = Q
	R = 0
	goto q
H:
	ap = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[0])))
	N = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4])))
	bA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bz, N, bA)
	a = m.M
	if x == 0 {
		goto L
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		j = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aq + 1
	j = x
s:
	bE = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[8])))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if au == 0 {
		goto M
	}
	bG = m.T0[au].(func(*base.Module, int32, int32) int32)(m, j, at)
	a = m.M
	s = bG
N:
	if s == 0 {
		C = k
		R = j
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = m.G23
	if bI == bJ {
		goto O
	}
	t = 0
	y = e
	aB = d + 8
	aC = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	aD = 0
	o = Fn261(m, y, aB, aC, aD)
	a = m.M
	if t == aD {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	A = 157
	if o == 0 {
		f = b
		g = c
		h = A
		goto a
	}
	aM = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[0])))
	bL = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[1])))
	bM = m.Env.PyDict_SetItem(m, bK, bL, o)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if bM < 0 {
		goto Q
	}
	if 1073741823 < B {
		l = b
		n = c
		goto c
	}
	aN = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		l = b
		n = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	l = b
	n = c
	goto c
L:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto R
	}
	bB = m.G18
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, ar, bC)
	a = m.M
	if bD == 0 {
		Q = k
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	as = Fn268(m, N)
	a = m.M
	if as == 0 {
		Q = k
		goto g
	}
	j = as
	goto s
M:
	bH = m.Env.PyObject_GetAttr(m, j, at)
	a = m.M
	s = bH
	goto N
O:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ax {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ax + 1
S:
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ay {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ay + 1
T:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	t = P
	y = O
	aB = d + 4
	aC = 3
	goto P
Q:
	if 1073741823 < B {
		f = b
		g = c
		h = A
		goto a
	}
	aO = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		f = b
		g = c
		h = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = b
	g = c
	h = A
	goto a
B:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto y
	}
	bP = m.G18
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aZ, bQ)
	a = m.M
	if bR != 0 {
		goto U
	}
	f = l
	g = n
	h = 158
	goto a
y:
	a0 = Fn268(m, S)
	a = m.M
	if a0 != 0 {
		q = l
		r = n
		F = a0
		goto d
	}
	f = l
	g = n
	h = 158
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
}
func Fn439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, c, a2, h, R, d, p, S, a3, a4, a5, T, a6, a7, U, V int32
	var W, w, X, F, a8, Y, b, x, G, i, a9, ba, Z, bb, H, aa int32
	var I, ab, ac, J, K, ad, ae, bc, bd, be, af, ag, y, ah, z, ai int32
	var aj, bf, f, ak, bg, bh, bi, al, L, bj, bk, bl, am, bm, bn, t int32
	var an, ao, ap, aq, ar, bo, q, N, bp, as, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, u, e, bC, g, at, bD, bE, bF, au, O int32
	var bG, bH, bI, av, bJ, bK, r, aw, ax, bL, A, bM, bN, bO, ay, o int32
	var az, aA, bP, bQ, aB, bR, bS, aC, aD, aE, aF, aG, s, aH, aI, aJ int32
	var aK, bT, P, bU, bV, aL, aM, aN, B, aO, C, D, E, j, k, l int32
	var n, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, Q, bW, aZ, v, a0 int32
	_, _, _ = a5, bi, bF
	a1 = m.G0
	c = a1 - 48
	m.G0 = c
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if a2 != 0 {
		a0 = 0
		goto B
	}
	if l2 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = 0
	d = m.Env.PyList_New(m, R)
	a = m.M
	if d == R {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if p != 0 {
		goto C
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 93017
	a3 = m.G39
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, S+7102, c)
	a = m.M
	B = 0
e:
	aO = 0
	C = aO
	D = B
	E = aO
f:
	j = C
	k = D
	l = E
	n = 0
b:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if k == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if j == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if n == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a:
	Q = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bW == Q {
		v = Q
		goto c
	}
	aZ = m.G1
	Fn420(m)
	a = m.M
	Fn265(m, aZ+25400, 395, aZ+1573)
	a = m.M
	v = Q
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn278(m, l0)
	a = m.M
	a0 = v
B:
	m.G0 = c + 48
	return a0
C:
	T = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a6 = m.G31
	if T == a6 {
		goto D
	}
	a7 = m.G32
	if T != a7 {
		goto E
	}
D:
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if U <= 1073741823 {
		goto F
	}
	b = p
	x = 0
	G = 0
n:
	i = G
j:
	if x != 0 {
		goto G
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = m.G31
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a9 != ba {
		goto H
	}
	if Z <= i {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bb+i<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if aa < 1073741824 {
		ac = aa
		J = H
		goto o
	}
	K = H
p:
	y = i + 1
	ah = K
I:
	z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ah
	if z == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	f = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if f != 0 {
		goto J
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak + 45245
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, ak+54049, c+16)
	a = m.M
	B = b
	goto e
E:
	W = 0
	w = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if w != 0 {
		goto K
	}
	X = 0
	C = W
	D = X
	E = X
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 1
	V = 0
	b = p
	x = V
	G = V
	goto n
K:
	F = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a8)+112))
	if Y == F {
		j = W
		k = w
		l = F
		n = F
		goto b
	}
	b = w
	x = Y
	G = -1
	goto n
q:
	j = 0
	k = b
	l = e
	n = r
	goto b
r:
	aN = 0
	j = aN
	k = b
	l = aN
	n = s
	goto b
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		v = d
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		v = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	v = d
	goto c
G:
	ad = m.T0[x].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ad != 0 {
		y = i
		ah = ad
		goto I
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto d
	}
	bc = m.G27
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = Fn289(m, ae, bd)
	a = m.M
	if be == 0 {
		B = b
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
	K = J
	goto p
H:
	if Z <= i {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+16+i<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		K = I
		goto p
	}
	ac = ab
	J = I
	goto o
J:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
L:
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+87)))
	if bk&16 == 0 {
		goto s
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if am == 0 {
		goto s
	}
	bm = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, L)
	a = m.M
	t = bm
M:
	an = 0
	if t != 0 {
		goto N
	}
	j = f
	k = b
	l = 0
	n = an
	goto b
s:
	bn = m.Env.PyObject_GetAttr(m, f, L)
	a = m.M
	t = bn
	goto M
N:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	bo = m.G5
	if t == bo {
		i = y
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	N = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bp = m.G14
	if N != bp {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		e = q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = bq
l:
	if u == 0 {
		B = b
		goto e
	}
	e = u
P:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	g = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if g != 0 {
		goto Q
	}
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = at + 45245
	bD = m.G16
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, at+54049, c+32)
	a = m.M
	C = 0
	D = b
	E = e
	goto f
O:
	br = m.G12
	if N == br {
		bs = m.G12
		bt = *(*int32)(unsafe.Add(a, uint32(bs)+44))
		bu = m.T0[bt].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		u = bu
		goto l
	}
	bv = m.G34
	if N == bv {
		bw = m.G34
		bx = *(*int32)(unsafe.Add(a, uint32(bw)+44))
		by = m.T0[bx].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		u = by
		goto l
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[9])))
	bB = m.Env.PyObject_Format(m, q, bA)
	a = m.M
	u = bB
	goto l
Q:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au + 1
R:
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+87)))
	if bH&16 == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if av == 0 {
		goto v
	}
	bJ = m.T0[av].(func(*base.Module, int32, int32) int32)(m, g, O)
	a = m.M
	r = bJ
S:
	if r == 0 {
		j = g
		k = b
		l = e
		n = an
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bL = m.G1
	A = m.Env.PyObject_Repr(m, r)
	a = m.M
	if A == 0 {
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[9])))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bO = m.G14
	if bN == bO {
		o = A
		goto T
	}
	ay = Fn440(m, A, bM)
	a = m.M
	if ay == 0 {
		goto q
	}
	o = ay
T:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aD = 25
	aE = 31
	aF = 2
	aG = 7
	s = Fn387(m, c+36, 3, bR+bS+1, aC<<(uint(aD)%32)>>(uint(aE)%32)+int32(uint32(aC)>>(uint(aF)%32))&aG|(aB<<(uint(aD)%32)>>(uint(aE)%32)+int32(uint32(aB)>>(uint(aF)%32))&aG))
	a = m.M
	if s == 0 {
		C = o
		D = b
		E = e
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bT <= P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P + 1
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bU+P<<2))) = s
	i = y
	goto j
v:
	bK = m.Env.PyObject_GetAttr(m, g, O)
	a = m.M
	r = bK
	goto S
U:
	bV = m.Env.PyList_Append(m, d, s)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	if bV == 0 {
		i = y
		goto j
	}
	goto r
	goto r
}
func Fn450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, a6, b, w, a7, H, k, a8, T, I, U, J, V, a9, o, e int32
	var f, l, ba, bb, h, W, bc, bd, be, x, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, bf, y, n, i, bg, ak, bh, bi, bj int32
	var bk, bl, K, al, L, am, bm, an, N, ao, bn, bo, O, ap, d, aq int32
	var P, bp, bq, br, bs, r, ar, as, at, s, au, g, av, bt, aw, ax int32
	var ay, Q, az, t, aA, R, aB, u, v, aC, aD, aE, aF, z, aG, aH int32
	var aI, aJ, aK, aL, p, A, B, bu, bv, C, aM, aN, aO, aP, D, aQ int32
	var aR, c, j, aS, E, aT, aU, aV, aW, aX, aY, F, aZ, a0, a1, a2 int32
	var G, a3, a4, a5, S int32
	_ = bv
	q = 0
	a6 = m.G0
	b = a6 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	H = a7
A:
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	if k == 0 {
		goto B
	}
	a8 = m.G5
	if k != a8 {
		goto C
	}
B:
	T = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if T != 0 {
		H = T
		goto A
	}
	I = 0
	o = I
	e = I
	f = I
D:
	l = 0
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[11])))
	h = Fn250(m, bb, l, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == l {
		goto b
	}
	W = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[0])))
	bd = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[11])))
	be = m.Env.PyDict_SetItem(m, bc, bd, h)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if be < 0 {
		goto E
	}
	if 1073741823 < x {
		goto u
	}
	X = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if e == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if o == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	if f == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		S = ae
		goto v
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	S = ag
v:
	m.G0 = b + 32
	return S
C:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
F:
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
G:
	a9 = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	o = k
	e = J
	f = a9
	goto D
b:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(w)+88))
	bf = m.G3
	y = 578
	if aj == ai {
		c = l
		j = y
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	i = *(*int32)(unsafe.Add(a, uint32(bf)))
	if n == i {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bg)+84))
	if ak&67108864 == 0 {
		goto H
	}
	bh = Fn451(m, n, i)
	a = m.M
	O = bh
w:
	if O == 0 {
		c = l
		j = y
		goto a
	}
g:
	ap = m.G1
	Fn265(m, ap+27398, 578, ap+1573)
	a = m.M
	Fn421(m, w, b+28, b+20, b+16)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
I:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	br = m.G3
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	r = Fn261(m, bs, b+4, -2147483647, P)
	a = m.M
	if r == P {
		goto h
	}
	ar = 0
	Fn300(m, r, ar, ar, d)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(s)+92))
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if g == av {
		goto J
	}
	bt = m.G5
	if g != bt {
		goto K
	}
J:
	aw = 0
	if g == aw {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aB = 0
	u = aB
	v = aB
	aC = aw
L:
	Fn421(m, s, b+24, b+12, b+8)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aF = *(*int32)(unsafe.Add(a, uint32(s)+92))
	z = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aC
	if z == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if v == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B == 0 {
		goto y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if bu == p {
		goto y
	}
	bv = m.Env.PyException_SetTraceback(m, B, p)
	a = m.M
y:
	C = *(*int32)(unsafe.Add(a, uint32(s)+88))
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = B
	if C == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if A == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	D = 580
	if p == 0 {
		c = d
		j = D
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		c = d
		j = D
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		c = d
		j = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = d
	j = D
a:
	aS = *(*int32)(unsafe.Add(a, uint32(w)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = o
	if E == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if e == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G == 0 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	a5 = m.G1
	Fn265(m, a5+27398, j, a5+1573)
	a = m.M
	S = 0
	goto v
E:
	if 1073741823 < x {
		goto b
	}
	ah = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
H:
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+84))
	if -1 < bj {
		goto c
	}
	if -1 < ak {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if bk&1073741824 == 0 {
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if bl&64 == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if K == 0 {
		goto M
	}
	al = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if al < 1 {
		c = l
		j = y
		goto a
	}
	L = K + 16
	am = al
N:
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if bm == i {
		goto g
	}
	an = am + -1
	if an == 0 {
		c = l
		j = y
		goto a
	}
	L = L + 4
	am = an
	goto N
c:
	bo = m.Env.PyErr_GivenExceptionMatches(m, n, i)
	a = m.M
	O = bo
	goto w
M:
	N = n
O:
	if N == 0 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(N)+128))
	if ao != i {
		N = ao
		goto O
	}
	goto g
P:
	bn = m.G21
	O = base.B2i32(i == bn)
	goto w
K:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = az + 1
Q:
	t = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if t != 0 {
		goto R
	}
	R = 0
z:
	u = R
	v = Q
	aC = g
	goto L
R:
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		R = t
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
	R = t
	goto z
}
func Fn2573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, z, aP, A, B, L, C, N, D, aQ, aR, O, aS, P, aT int32
	var Q, j, R, aU, S, aV, T, k, aW, E, aX, F, U, G, V, aY int32
	var l, aZ, W, a0, H, n, a1, a2, a3, o, p, X, a4, a5, a6, I int32
	var a7, g, Y, Z, a8, a9, ba, aa, d, bb, bc, J, K, ab, ac, ad int32
	var ae, e, c, af, ag, ah, bd, f, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, h, q, av, aw, r, ax, ay, s, az, aA, t int32
	var aB, aC, aD, u, be, bf, bg, v, aE, aF, w, aG, aH, x, aI, aJ int32
	var y, aK, aL, aM, i int32
	var aN, bh, bi int64
	_, _ = a3, bg
	aO = m.G0
	b = aO - 112
	m.G0 = b
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	z = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	if l3 == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 63304
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, n+99579, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aM = m.G1
	Fn2362(m, aM+63278, 4050, aM+2486)
	a = m.M
	i = 0
c:
	m.G0 = b + 112
	return i
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 63304
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+99579, b+32)
	a = m.M
	goto e
d:
	X = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[16])))
	I = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[17])))
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, a6, I, a7)
	a = m.M
	if g == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		d = g
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
	d = g
r:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = m.G23
	if bb == bc {
		goto z
	}
	e = d
	c = 0
	af = b + 80 | 4
	ag = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	ah = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[19])))
	if f == 0 {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
C:
	aj = m.Env.PyObject_Vectorcall(m, e, af, ag, f)
	a = m.M
	if c == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if aj == 0 {
		goto a
	}
	h = aj
D:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		i = h
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		i = h
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = h
	goto c
n:
	if l2 != 2 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	aY = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(aY)))
	if l < 1073741824 {
		goto G
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
u:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	o = H
	p = H
	goto d
o:
	D = 0
	aQ = m.G1
	aR = Fn2467(m, l3, l1+l2<<2, b+80, D, b+64, l2, A, aQ+63304, D)
	a = m.M
	if aR < D {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 0 {
		j = O
		goto H
	}
	aS = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < P {
		goto I
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = P + 1
I:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	j = Q
H:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		k = R
		goto J
	}
	aU = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < S {
		goto K
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = S + 1
K:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	k = T
J:
	if 1 < uint32(l2) {
		o = j
		p = k
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aW == 0 {
		aD = l2
		goto q
	}
	E = l2 + 1
	if E == 2 {
		o = j
		p = k
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b+64+E<<2)))
	if aX == 0 {
		aD = E
		goto q
	}
	o = j
	p = k
	goto d
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	goto o
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto p
G:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	if l == 1073741823 {
		goto u
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = l + 2
	goto u
a:
	au = m.G1
	Fn2362(m, au+63278, 4073, au+2486)
	a = m.M
	h = 0
	goto D
y:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto N
	}
	a8 = m.G18
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, Z, a9)
	a = m.M
	if ba == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aa = Fn2378(m, I)
	a = m.M
	if aa == 0 {
		goto a
	}
	d = aa
	goto r
z:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
P:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto v
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	e = J
	c = K
	af = b + 80
	ag = 1
	goto A
B:
	if c == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn3048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aD, b, J, p, K, w, L, x, N, y, O, aE, aF, z, P int32
	var A, Q, B, R, q, aG, aH, aI, aJ, aK, S, T, C, D, aL, E int32
	var F, e, f, aM, aN, aO, aP, U, aQ, i, j, g, aR, c, aS, V int32
	var aT, aU, aV, aW, aX, aY, W, X, aZ, a0, a1, Y, Z, G, a2, a3 int32
	var k, a4, l, aa, ab, a5, a6, r, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, a7, a8, a9, ba, bb, al, am, an, ao, ap, H, h, aq, ar, d int32
	var as, at, au, av, n, s, bc, bd, be, t, aw, ax, u, ay, az, v int32
	var aA, aB, aC, o int32
	var bf, bg int64
	_, _, _, _, _ = aI, aV, a1, bb, be
	I = 0
	aD = m.G0
	b = aD - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	J = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	if l3 == I {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto m
	}
	K = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 66186
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 20997
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, q+99579, b+48)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aC = m.G1
	Fn2794(m, aC+66139, 1893, aC+779)
	a = m.M
	o = 0
d:
	m.G0 = b + 144
	return o
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s + 66186
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s + 20997
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, s+99579, b+80)
	a = m.M
	goto b
z:
	n = f + 2
	goto a
A:
	n = f + 3
	goto a
B:
	n = l2 + D
	goto a
e:
	aQ = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[22])))
	if aS == 0 {
		goto p
	}
	if c != 0 {
		goto C
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 57365
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, V+54049, b+32)
	a = m.M
D:
	ao = 1895
E:
	ap = m.G1
	Fn2794(m, ap+66139, ao, ap+779)
	a = m.M
	H = 0
	if g == H {
		d = H
		goto i
	}
	h = H
j:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		d = h
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		d = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = h
i:
	if j == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if i == 0 {
		o = d
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		o = d
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		o = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = d
	goto d
q:
	S = 3
	T = l2 & S
	if T == S {
		F = l2
		goto F
	}
	C = b + 128 + l2<<2
	D = 0
G:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if aL == 0 {
		goto B
	}
	E = D + 1
	if T^E != 3 {
		C = C + 4
		D = E
		goto G
	}
	F = l2 + E
F:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 128 + F<<2
	f = F
H:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if aM == 0 {
		n = f
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aN != 0 {
		goto I
	}
	n = f + 1
	goto a
w:
	aJ = m.G1
	aK = Fn2901(m, l3, K, b+112, b+128, l2, p, aJ+66186)
	a = m.M
	if aK < 0 {
		goto b
	}
	goto q
m:
	if l2 != 3 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	goto e
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	aE = m.G1
	aF = Fn2901(m, l3, K, b+112, b+128, l2, p, aE+66186)
	a = m.M
	if aF < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	goto n
x:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	goto o
I:
	aO = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aO == 0 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aP == 0 {
		goto A
	}
	U = f + 4
	if U != 3 {
		e = e + 16
		f = U
		goto H
	}
	goto e
p:
	if c != 0 {
		goto P
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 57365
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, X+54049, b)
	a = m.M
	ao = 1896
	goto E
C:
	aW = m.G5
	if c != aW {
		goto p
	}
	aX = m.G37
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	W = 0
	Fn2831(m, aY, W, W)
	a = m.M
	goto D
P:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	if G == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if a2 == 0 {
		goto r
	}
	a3 = m.G5
	k = m.Env.PySlice_New(m, j, i, a3)
	a = m.M
	if k == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, g, k)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	r = m.Env.PyObject_VectorcallMethod(m, a6, b+112, int32(-2147483646), int32(0))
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
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto u
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if r == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto v
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		h = ai
		goto j
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	h = ak
	goto j
f:
	an = m.G1
	Fn2794(m, an+66139, 1896, an+779)
	a = m.M
	h = 0
	goto j
l:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = m.G1
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, a8+58385, b+16)
	a = m.M
	goto l
}
func Fn3510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, q, I, J, K, L, r, s, N, e, j, t, k, u, v int32
	var w, x, f, y, l, n, o, O, P, p, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, c, al, am, g, G, i int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G34
	if d != H {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G34
	if q != I {
		goto g
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_le(an, ao) == 0 {
		goto h
	}
	return 1
c:
	return base.B2i32(i < 1)
d:
	if g != 0 {
		goto i
	}
	return 1
j:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto d
a:
	return c
h:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if b != 0 {
		goto k
	}
	return -1
f:
	L = m.G12
	if d != L {
		goto l
	}
	r = 1
	if l0 == l1 {
		c = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G12
	if s != N {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto n
	}
	f = int32(uint32(e) >> 3)
o:
	if f == 0 {
		c = r
		goto a
	}
	if f == 1 {
		goto j
	}
	y = f<<2 + 8
	l = l0 + y
	n = l1 + y
	o = f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	p = O - P
	if uint32(o) < 2 {
		g = p
		goto d
	}
	z = -4
	if p == 0 {
		l = l + z
		n = n + z
		o = o + -1
		goto p
	}
	g = p
	goto d
g:
	J = m.G12
	if q != J {
		goto b
	}
	K = Fn3472(m, l0, l1)
	a = m.M
	return K
l:
	S = m.G14
	if d != S {
		goto q
	}
	if l0 != l1 {
		goto r
	}
	return 1
m:
	Q = m.G34
	if s != Q {
		goto b
	}
	R = Fn3491(m, l0, l1)
	a = m.M
	return R
n:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto c
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto c
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto c
	}
	f = w
	goto o
q:
	W = m.G13
	if d != W {
		goto s
	}
	if l0 != l1 {
		goto t
	}
	return 1
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G14
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto u
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
u:
	return base.B2i32(B < 1)
s:
	ab = m.G36
	if d != ab {
		goto b
	}
	if l0 != l1 {
		goto v
	}
	return 1
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G13
	if C == X {
		Y = Fn3511(m, l0, l1)
		a = m.M
		return Y
	}
	Z = m.G36
	if C != Z {
		goto b
	}
	aa = Fn3512(m, l0, l1)
	a = m.M
	return aa
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G36
	if D == ac {
		ad = Fn3513(m, l0, l1)
		a = m.M
		return ad
	}
	ae = m.G13
	if D != ae {
		goto b
	}
	af = Fn3514(m, l0, l1)
	a = m.M
	return af
k:
	ag = m.G9
	if b == ag {
		goto e
	}
	ah = m.G10
	if b == ah {
		goto e
	}
	ai = m.G5
	if b != ai {
		goto w
	}
e:
	aj = m.G9
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	if e&2 != 0 {
		goto y
	}
	G = g
z:
	i = G
	goto c
y:
	G = 0 - g
	goto z
}
func Fn3525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aI, b, N, r, O, A, P, B, Q, C, R, aJ, S, aK, D int32
	var T, E, U, F, V, s, aL, aM, aN, aO, W, aP, X, Y, G, H int32
	var aQ, I, J, j, k, aR, aS, aT, aU, Z, n, c, aa, o, ab, aV int32
	var aW, d, ac, ad, aX, aY, aZ, a0, ae, af, ag, ah, ai, a1, a2, f int32
	var aj, ak, l, al, g, t, am, u, v, an, a3, K, ao, a4, a5, ap int32
	var aq, ar, h, as, e, at, au, i, av, aw, ax, ay, az, aA, p, w int32
	var a6, a7, a8, x, aB, aC, y, aD, aE, z, aF, aG, aH, q int32
	var a9, ba int64
	_, _ = aN, a8
	L = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	if l3 == L {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 49068
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 20997
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+99579, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aH = m.G1
	Fn3334(m, aH+49054, 736, aH+2103)
	a = m.M
	q = 0
f:
	m.G0 = b + 96
	return q
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 49068
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 20997
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, w+99579, b+32)
	a = m.M
	goto d
y:
	p = k + 2
	goto b
z:
	p = k + 3
	goto b
A:
	p = l2 + H
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	ab = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aW, b+64, int32(-2147483645), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if d == 0 {
		goto C
	}
	aX = m.G9
	if d == aX {
		goto p
	}
	aY = m.G10
	if d == aY {
		goto p
	}
	aZ = m.G5
	if d != aZ {
		goto D
	}
p:
	a0 = m.G9
	ag = base.B2i32(d == a0)
E:
	if ag == 0 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	ai = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483645), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	l = 765
	if f == 0 {
		h = l
		goto a
	}
	al = 0
	g = Fn3431(m, d, f, al)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == al {
		goto H
	}
	if 1073741823 < t {
		goto r
	}
	am = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	u = m.Env.PyNumber_TrueDivide(m, d, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == 0 {
		goto I
	}
	if 1073741823 < v {
		e = u
		goto c
	}
	an = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		e = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = u
c:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		i = e
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		i = e
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = e
j:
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
	if n == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if o == 0 {
		q = i
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		q = i
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		q = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = i
	goto f
t:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto J
	}
	G = b + 80 + l2<<2
	H = 0
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if aQ == 0 {
		goto A
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto K
	}
	J = l2 + I
J:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + J<<2
	k = J
L:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if aR == 0 {
		p = k
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aS != 0 {
		goto M
	}
	p = k + 1
	goto b
v:
	aO = m.G1
	W = 0
	aP = Fn3419(m, l3, O, b+64, b+80, l2, r, aO+49068, W)
	a = m.M
	if aP < W {
		goto d
	}
	goto t
l:
	if l2 != 3 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto g
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aJ = m.G1
	S = 0
	aK = Fn3419(m, l3, O, b+64, b+80, l2, r, aJ+49068, S)
	a = m.M
	if aK < S {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto t
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto m
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto n
M:
	aT = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aT == 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aU == 0 {
		goto z
	}
	Z = k + 4
	if Z != 3 {
		j = j + 16
		k = Z
		goto L
	}
	goto g
a:
	as = m.G1
	Fn3334(m, as+49054, h, as+2103)
	a = m.M
	e = 0
	goto c
C:
	af = m.G1
	Fn3334(m, af+49054, 763, af+2103)
	a = m.M
	i = 0
	goto j
D:
	ae = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ae {
		ag = ae
		goto E
	}
	h = 764
	goto a
u:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	h = l
	goto a
I:
	if 1073741823 < v {
		h = l
		goto a
	}
	aq = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		h = l
		goto a
	}
	ar = g
	goto u
H:
	if 1073741823 < t {
		h = l
		goto a
	}
	ap = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap == 0 {
		ar = f
		goto u
	}
	h = l
	goto a
F:
	a3 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[28])))
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ao {
		e = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[28])))
	e = a5
	goto c
}
func Fn3534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aP, b, aQ, q, K, y, L, aR, N, aS, aT, O, aU, aV, r int32
	var aW, aX, aY, z, P, aZ, Q, a0, R, a1, A, a2, i, S, s, a3 int32
	var a4, a5, T, a6, a7, a8, U, e, a9, ba, B, C, V, W, X, Y int32
	var Z, h, j, aa, bb, bc, k, ab, ac, ad, ae, bd, be, af, c, ag int32
	var bf, ah, bg, ai, aj, bh, bi, bj, ak, D, al, am, an, ao, bk, bl int32
	var bm, bn, bo, ap, E, bp, bq, aq, ar, as, br, l, bs, t, F, at int32
	var d, au, bt, G, bu, n, av, aw, bv, bw, bx, ax, f, ay, u, az int32
	var aA, aB, aC, H, v, aD, aE, o, aF, aG, aH, aI, g, w, aJ, aK int32
	var x, aL, aM, aN, p int32
	var by, bz, bA, aO, I int64
	_, _ = aY, a5
	J = 0
	aP = m.G0
	b = aP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aQ = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	if l3 == J {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto m
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 39876
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 100125
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, s+99579, b)
	a = m.M
b:
	aN = m.G1
	Fn3334(m, aN+39844, 906, aN+2103)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		p = g
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		p = g
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		p = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = g
	goto c
a:
	aI = m.G1
	Fn3334(m, aI+39844, 908, aI+2103)
	a = m.M
	g = 0
	goto d
o:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto a
g:
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto a
	}
	aH = o
	goto o
p:
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if H == 0 {
		goto a
	}
	o = H
	goto g
e:
	au = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[30])))
	G = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[33])))
	bu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bt, G, bu)
	a = m.M
	if n == 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		f = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = av + 1
	f = n
r:
	ay = 0
	u = Fn3460(m, d, f, ay)
	a = m.M
	if u == ay {
		H = d
		v = f
		goto p
	}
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
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		g = u
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		g = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = u
	goto d
t:
	if 1073741823 < F {
		d = t
		goto e
	}
	at = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		d = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = t
	goto e
f:
	if l != 0 {
		goto C
	}
	H = 0
	v = c
	goto p
D:
	br = m.Env.PyLong_FromLong(m, int32(uint32(E)>>3))
	a = m.M
	l = br
	goto f
h:
	bq = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < aq {
		goto a
	}
	ar = m.G12
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto a
	}
	aH = ar
	goto o
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ba = m.G23
	if a9 == ba {
		goto E
	}
	Z = b + 60
	h = 0
	j = e
	aa = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	k = Fn3320(m, j, Z, aa)
	a = m.M
	if h == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto u
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if k == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[34])))
	af = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	c = m.Env.PyObject_VectorcallMethod(m, be, b+56, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		goto v
	}
	bf = m.G12
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ah
	if ah != 0 {
		goto v
	}
	bg = m.G12
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
v:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto w
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if c == 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = m.G12
	bj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[35])))
	if bh != bi {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D&1 == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al <= 1073741823 {
		goto H
	}
	d = c
	goto e
I:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto J
	}
	a6 = m.G18
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, T, a7)
	a = m.M
	if a8 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	U = Fn3337(m, A)
	a = m.M
	if U == 0 {
		goto h
	}
	e = U
	goto i
l:
	aZ = m.G12
	Q = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Q {
		goto K
	}
	a0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a0))) = Q + 1
K:
	R = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[30])))
	A = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[31])))
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a1, A, a2)
	a = m.M
	if i == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		e = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	e = i
	goto i
m:
	if l2 != 1 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto l
y:
	aT = m.G1
	O = 0
	aU = Fn3419(m, l3, K, b+56, b+52, l2, q, aT+39876, O)
	a = m.M
	if aU < O {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aV != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 39876
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 100125
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+99579, b+32)
	a = m.M
	goto b
z:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	aR = m.G1
	N = 0
	aS = Fn3419(m, l3, K, b+56, b+52, l2, q, aR+39876, N)
	a = m.M
	if N <= aS {
		goto l
	}
	goto n
E:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
N:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
O:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto x
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	Z = b + 56
	h = C
	j = B
	aa = 2
	goto F
k:
	bp = m.Env.PyNumber_Rshift(m, c, ak)
	a = m.M
	l = bp
	goto f
G:
	an = D & 2
	ao = int32(uint32(D) >> 3)
	if ao == 1 {
		goto P
	}
	if ao != 2 {
		goto Q
	}
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aO = bz<<30 | bA
	if an != 0 {
		goto R
	}
	I = aO
S:
	if I < 0 {
		goto k
	}
	bk = m.Env.PyLong_FromLongLong(m, int64(uint64(I)>>3))
	a = m.M
	l = bk
	goto f
H:
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	t = c
	F = am
	goto t
P:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an != 0 {
		goto T
	}
	E = ap
U:
	if 0 <= E {
		goto D
	}
	goto k
Q:
	bl = m.G12
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+48))
	bo = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	l = bo
	goto f
R:
	I = 0 - aO
	goto S
T:
	E = 0 - ap
	goto U
C:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	t = l
	F = bs
	goto t
B:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto V
	}
	bv = m.G18
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, aw, bw)
	a = m.M
	if bx == 0 {
		o = d
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ax = Fn3337(m, G)
	a = m.M
	if ax == 0 {
		o = d
		goto g
	}
	f = ax
	goto r
}
func Fn3996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, L, aO, q, N, A, O, B, P, aP, aQ, C, Q, D, R int32
	var r, aR, aS, aT, aU, aV, S, E, F, T, aW, U, V, G, i, j int32
	var aX, aY, aZ, a0, W, a1, X, Y, d, a2, Z, a3, a4, g, aa, a5 int32
	var a6, ab, s, ac, H, e, a7, a8, I, a9, ba, bb, k, t, ad, bc int32
	var bd, u, ae, af, ag, ah, be, ai, bf, aj, bg, bh, c, ak, al, bi int32
	var bj, v, am, J, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var f, az, aA, aB, aC, aD, K, l, n, aE, aF, h, w, aG, aH, o int32
	var x, bk, bl, bm, y, aI, aJ, z, aK, aL, aM, p int32
	var bn int64
	_, _ = aT, bm
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bn = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	if l3 == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 39441
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 20997
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, r+99579, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aM = m.G1
	Fn3911(m, aM+39429, 70, aM+720)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 39441
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 20997
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, x+99579, b+32)
	a = m.M
	goto c
w:
	o = i + 2
	goto b
x:
	o = i + 3
	goto b
f:
	a1 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[38])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if Z == 0 {
		goto y
	}
	a3 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	g = a3
z:
	aa = 72
	if g == 0 {
		f = aa
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[39])))
	ab = Fn3997(m, g, a6)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab < 0 {
		goto A
	}
	if 1073741823 < s {
		goto n
	}
	ac = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if ab == 0 {
		goto h
	}
	H = 73
	e = m.Env.PyObject_Repr(m, Y)
	a = m.M
	if e == 0 {
		f = H
		goto a
	}
	a7 = m.G5
	a8 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[40])))
	if e == a7 {
		goto B
	}
	a9 = m.G5
	if I != a9 {
		goto C
	}
B:
	ba = m.Env.PyNumber_Add(m, I, e)
	a = m.M
	k = ba
D:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto E
	}
	if 1073741823 < t {
		goto o
	}
	ad = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	u = Fn3903(m, bd, b+60, -2147483647)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if u == 0 {
		f = H
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	be = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[42])))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if aj == 0 {
		goto F
	}
	bg = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	c = bg
G:
	ak = 74
	if c == 0 {
		f = ak
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bj, b+56, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto i
	}
	J = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		ao = J
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto i
	}
	ao = an
I:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if v == 0 {
		f = ak
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		l = d
		n = as
		goto j
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	l = d
	n = au
j:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		h = n
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		h = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		p = h
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		p = h
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		p = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = h
	goto e
r:
	S = (2 - l2) & 3
	if S == 0 {
		G = l2
		goto J
	}
	E = l2
	F = b + 72 + l2<<2
	T = S
K:
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if aW == 0 {
		o = E
		goto b
	}
	U = E + 1
	V = T + -1
	if V != 0 {
		E = U
		F = F + 4
		T = V
		goto K
	}
	G = U
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = G
	j = b + 72 + G<<2
L:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if aX == 0 {
		o = i
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aY != 0 {
		goto M
	}
	o = i + 1
	goto b
t:
	aU = m.G1
	aV = Fn3990(m, l3, N, b+56, b+72, l2, q, aU+39441)
	a = m.M
	if aV < 0 {
		goto c
	}
	goto r
l:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aP = m.G1
	aQ = Fn3990(m, l3, N, b+56, b+72, l2, q, aP+39441)
	a = m.M
	if aQ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto m
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aZ == 0 {
		goto w
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a0 == 0 {
		goto x
	}
	W = i + 4
	if W != 2 {
		i = W
		j = j + 16
		goto L
	}
	goto f
y:
	a4 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	g = a4
	goto z
s:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3911(m, aC+39429, aA, aC+720)
	a = m.M
	K = 0
	if aD == K {
		h = K
		goto k
	}
	l = aD
	n = K
	goto j
a:
	az = m.G1
	Fn3911(m, az+39429, f, az+720)
	a = m.M
	l = d
	n = 0
	goto j
E:
	if 1073741823 < t {
		f = H
		goto a
	}
	ax = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	ay = 73
	if ax == 0 {
		aA = ay
		aB = e
		goto s
	}
	f = ay
	goto a
A:
	if 1073741823 < s {
		f = aa
		goto a
	}
	av = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	aw = 72
	if av != 0 {
		f = aw
		goto a
	}
	aA = aw
	aB = g
	goto s
C:
	bb = m.Env.PyUnicode_Concat(m, I, e)
	a = m.M
	k = bb
	goto D
F:
	bh = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	c = bh
	goto G
}
func Fn4581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, i, aU, D, E, X, F, Y, G, Z, H, aa, I, ab, J int32
	var ac, aV, aW, ad, aX, j, ae, e, af, aY, ag, aZ, ah, f, a0, K int32
	var a1, L, a2, N, a3, O, k, ai, aj, l, ak, P, Q, R, al, S int32
	var am, T, an, U, ao, a4, n, ap, V, a5, aq, a6, ar, g, a7, as int32
	var at, a8, a9, ba, c, d, bb, bc, bd, be, o, p, au, av, q, aw int32
	var ax, r, ay, az, s, aA, aB, t, aC, aD, u, aE, aF, v, w, bf int32
	var bg, bh, x, aG, aH, y, aI, aJ, z, aK, aL, A, aM, aN, B, aO int32
	var aP, C, aQ, aR, aS, h int32
	var W, bi, bj, bk int64
	_, _, _ = a7, ba, bh
	aT = m.G0
	b = aT - 128
	m.G0 = b
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	i = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	bi = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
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
		goto u
	case 5:
		goto v
	case 6:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 554
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 20997
	a7 = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto A
	}
	as = g + 4790
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 4 {
		goto C
	}
	at = 6
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, g+99579, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	aS = m.G1
	Fn4474(m, aS+540, 352, aS+858)
	a = m.M
	h = 0
c:
	m.G0 = b + 128
	return h
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 554
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 20997
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, w+99579, b+32)
	a = m.M
	goto e
a:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	o = Fn4582(m, bb, bc, bd, be, d, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if u == 0 {
		h = o
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		h = o
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		h = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = o
	goto c
p:
	O = 0
	switch l2 + -4 {
	case 0:
		P = O
		Q = O
		goto w
	case 1:
		aj = O
		goto x
	case 2:
		goto E
	default:
		goto z
	}
q:
	aV = m.G1
	aW = Fn4553(m, l3, l1+l2<<2, b+64, b+96, l2, D, aV+554)
	a = m.M
	if aW < 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ad != 0 {
		e = ad
		goto F
	}
	aX = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[48])))
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	e = j
F:
	af = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if af != 0 {
		f = af
		goto H
	}
	aY = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ag {
		goto I
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ag + 1
I:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	f = ah
H:
	if 3 < uint32(l2) {
		c = f
		d = e
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a0 != 0 {
		goto J
	}
	v = l2
	goto d
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	goto q
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto r
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto s
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto t
v:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	goto u
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto v
J:
	K = l2 + 1
	if K == 4 {
		c = f
		d = e
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if a1 == 0 {
		v = K
		goto d
	}
	L = l2 + 2
	if L == 4 {
		c = f
		d = e
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if a2 == 0 {
		v = L
		goto d
	}
	N = l2 + 3
	if N == 4 {
		c = f
		d = e
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if a3 == 0 {
		v = N
		goto d
	}
	c = f
	d = e
	goto a
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if Q != 0 {
		V = Q
		goto U
	}
	a4 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[48])))
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	V = n
U:
	if P != 0 {
		c = P
		d = V
		goto a
	}
	a5 = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < aq {
		goto W
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = aq + 1
W:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	c = ar
	d = V
	goto a
x:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	P = aj
	Q = l
	goto w
E:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	aj = k
	goto x
A:
	as = g + 5543
	goto B
C:
	at = 4
	goto D
}
func Fn4836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, ab, a3, t, ac, L, ad, N, ae, a4, a5, O, af, P, ag int32
	var u, a6, a7, a8, a9, ba, ah, Q, R, ai, bb, aj, ak, S, i, j int32
	var bc, bd, be, bf, al, bg, am, p, bh, T, bi, an, bj, bk, d, v int32
	var U, ao, bl, bm, ap, aq, ar, w, as, bn, at, bo, V, x, y, z int32
	var au, A, c, q, f, g, bp, bq, av, br, W, aw, X, ax, Y, ay int32
	var Z, az, aA, bs, bt, bu, aB, aC, aD, aE, aF, e, aG, aH, aI, aa int32
	var aJ, aK, aL, aM, aN, bv, bw, bx, by, B, aO, aP, k, l, n, o int32
	var aQ, C, D, E, F, aR, aS, h, G, aT, aU, H, aV, aW, r, I int32
	var bz, bA, bB, J, aX, aY, K, aZ, a0, a1, s int32
	var bC int64
	_, _ = a8, bB
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	bC = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto m
	}
	ac = l1 + l2<<2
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 31357
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 20997
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+99579, b)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	a1 = m.G1
	Fn4730(m, a1+31328, 16, a1+1802)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 31357
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 20997
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, I+99579, b+32)
	a = m.M
	goto c
A:
	r = i + 2
	goto a
B:
	r = i + 3
	goto a
f:
	bg = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[51])))
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	T = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(T)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if an == 0 {
		goto C
	}
	bj = m.T0[an].(func(*base.Module, int32, int32) int32)(m, T, am)
	a = m.M
	d = bj
D:
	v = 17
	if d != 0 {
		goto E
	}
	U = 0
	k = U
	l = U
	n = U
	o = v
b:
	Fn4717(m, n)
	a = m.M
	Fn4717(m, l)
	a = m.M
	aQ = m.G1
	Fn4730(m, aQ+31328, o, aQ+1802)
	a = m.M
	C = k
	D = 0
o:
	if C == 0 {
		h = D
		goto i
	}
	E = C
	F = D
F:
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aR {
		h = F
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aS
	if aS != 0 {
		h = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	h = F
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		s = h
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aV {
		s = h
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aW
	if aW != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	s = h
	goto e
p:
	ah = (2 - l2) & 3
	if ah == 0 {
		S = l2
		goto G
	}
	Q = l2
	R = b + 72 + l2<<2
	ai = ah
H:
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	if bb == 0 {
		r = Q
		goto a
	}
	aj = Q + 1
	ak = ai + -1
	if ak != 0 {
		Q = aj
		R = R + 4
		ai = ak
		goto H
	}
	S = aj
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = S
	j = b + 72 + S<<2
I:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if bc == 0 {
		r = i
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bd != 0 {
		goto J
	}
	r = i + 1
	goto a
x:
	a9 = m.G1
	ba = Fn4837(m, l3, ac, b+56, b+72, l2, t, a9+31357)
	a = m.M
	if ba < 0 {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto f
n:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	a4 = m.G1
	a5 = Fn4837(m, l3, ac, b+56, b+72, l2, t, a4+31357)
	a = m.M
	if a5 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
y:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto n
J:
	be = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if be == 0 {
		goto A
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bf == 0 {
		goto B
	}
	al = i + 4
	if al != 2 {
		i = al
		j = j + 16
		goto I
	}
	goto f
C:
	bk = m.Env.PyObject_GetAttr(m, T, am)
	a = m.M
	d = bk
	goto D
E:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G31
	if ao == bl {
		goto O
	}
	bm = m.G32
	if ao != bm {
		goto P
	}
O:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap <= 1073741823 {
		goto Q
	}
	A = 0
	c = d
	q = 0
k:
	f = 0
	g = A
R:
	if q != 0 {
		goto S
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G31
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp != bq {
		goto T
	}
	if av <= g {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(br+g<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if aw < 1073741824 {
		Y = W
		ay = aw
		goto q
	}
	Z = W
r:
	e = Z
	aG = g + 1
U:
	if f == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aa = 0
	aJ = m.Env.PySequence_Contains(m, p, e)
	a = m.M
	if aa <= aJ {
		goto V
	}
	k = e
	l = c
	n = aa
	o = 18
	goto b
s:
	if 1073741823 < V {
		A = x
		c = y
		q = z
		goto k
	}
	au = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		A = x
		c = y
		q = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = x
	c = y
	q = z
	goto k
P:
	w = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if w != 0 {
		goto W
	}
	as = 0
	k = as
	l = as
	n = d
	o = v
	goto b
Q:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	ar = 0
	V = aq
	x = ar
	y = d
	z = ar
	goto s
W:
	bn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bn)+112))
	if at == 0 {
		k = 0
		l = w
		n = d
		o = v
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	V = bo
	x = -1
	y = w
	z = at
	goto s
X:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	aM = *(*int32)(unsafe.Add(a, uint32(aK)+56))
	if aM == 0 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if aN == 0 {
		goto t
	}
	bv = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, p, e)
	a = m.M
	B = bv
u:
	if B != 0 {
		goto Y
	}
	k = e
	l = c
	n = aa
	o = 19
	goto b
g:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		C = f
		D = aD
		goto o
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	C = f
	D = aF
	goto o
S:
	az = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if az != 0 {
		e = az
		aG = g
		goto U
	}
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto g
	}
	bs = m.G27
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = Fn4766(m, aA, bt)
	a = m.M
	if bu != 0 {
		goto Z
	}
	k = f
	l = c
	n = 0
	o = v
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
	Z = Y
	goto r
T:
	if av <= g {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+16+g<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		Z = X
		goto r
	}
	Y = X
	ay = ax
	goto q
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
V:
	if aJ != 1 {
		f = e
		g = aG
		goto R
	}
	goto X
t:
	if aL == 0 {
		goto aa
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if bw != 0 {
		bx = Fn4734(m, p, e)
		a = m.M
		B = bx
		goto u
	}
aa:
	by = Fn4735(m, p, e)
	a = m.M
	B = by
	goto u
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	E = e
	F = B
	goto F
}
func Fn5638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aR, b, T, r, U, E, V, F, W, G, X, H, aS, aT, I int32
	var Y, J, Z, K, aa, s, aU, aV, aW, L, aX, aY, ab, ac, N, O int32
	var aZ, P, Q, h, i, a0, a1, a2, a3, ad, a4, ae, t, u, e, a5 int32
	var af, a6, a7, c, v, R, d, ag, ah, a8, a9, ai, w, aj, ba, bb int32
	var bc, bd, ak, x, al, am, an, ao, ap, aq, be, ar, bf, as, bg, bh int32
	var f, at, au, bi, av, aw, ax, ay, az, aA, aB, j, k, l, aC, aD int32
	var n, o, aE, aF, g, y, aG, aH, z, aI, aJ, p, A, bj, bk, bl int32
	var B, aK, aL, C, aM, aN, D, aO, aP, aQ, q int32
	var bm, bn int64
	_, _ = aW, bl
	S = 0
	aR = m.G0
	b = aR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	if l3 == S {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto l
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 62175
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 20997
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, s+99579, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	aQ = m.G1
	Fn5423(m, aQ+62093, 387, aQ+1681)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 62175
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 20997
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, A+99579, b+32)
	a = m.M
	goto b
y:
	p = i + 2
	goto a
z:
	p = i + 3
	goto a
A:
	p = l2 + O
	goto a
e:
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[54])))
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if af == 0 {
		goto B
	}
	a6 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	c = a6
C:
	v = 388
	R = 0
	if c == R {
		aA = v
		goto o
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto D
	}
	j = 0
	k = c
	l = v
f:
	Fn5398(m, k)
	a = m.M
	Fn5398(m, j)
	a = m.M
	aC = m.G1
	Fn5423(m, aC+62093, l, aC+1681)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aD == 0 {
		g = R
		goto j
	}
	n = aD
	o = R
p:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		g = o
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		g = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = o
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		q = g
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		q = g
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		q = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = g
	goto d
q:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		Q = l2
		goto E
	}
	N = b + 80 + l2<<2
	O = 0
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if aZ == 0 {
		goto A
	}
	P = O + 1
	if ac^P != 3 {
		N = N + 4
		O = P
		goto F
	}
	Q = l2 + P
E:
	if uint32(l2) < 3 {
		goto e
	}
	h = b + 80 + Q<<2
	i = Q
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a0 == 0 {
		p = i
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a1 != 0 {
		goto H
	}
	p = i + 1
	goto a
v:
	L = 0
	aX = m.G1
	aY = Fn5541(m, l3, U, b+64, L, b+80, l2, r, aX+62175, L)
	a = m.M
	if aY < L {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto e
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = 0
	aS = m.G1
	aT = Fn5541(m, l3, U, b+64, H, b+80, l2, r, aS+62175, H)
	a = m.M
	if aT < H {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto m
w:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto n
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a2 == 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a3 == 0 {
		goto z
	}
	ad = i + 4
	if ad != 3 {
		h = h + 16
		i = ad
		goto G
	}
	goto e
B:
	a7 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	c = a7
	goto C
o:
	aB = 0
	j = aB
	k = aB
	l = aA
	goto f
D:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G31
	if a8 != a9 {
		goto Q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai <= w {
		goto r
	}
	if w <= ai>>1 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w + 1
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ba+w<<2))) = d
g:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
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
	be = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[55])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if as == 0 {
		goto S
	}
	bg = m.T0[as].(func(*base.Module, int32, int32) int32)(m, e, ar)
	a = m.M
	f = bg
T:
	at = 389
	if f == 0 {
		aA = at
		goto o
	}
	au = 0
	bi = m.Env.PyObject_SetItem(m, f, u, t)
	a = m.M
	if bi < au {
		j = f
		k = au
		l = at
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		n = e
		o = ax
		goto p
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	n = e
	o = az
	goto p
Q:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ak = 0
	x = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483646), ak)
	a = m.M
	if x == ak {
		j = d
		k = c
		l = v
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
r:
	bb = m.Env.PyList_Append(m, c, d)
	a = m.M
	if bb < 0 {
		j = d
		k = c
		l = v
		goto f
	}
	goto g
S:
	bh = m.Env.PyObject_GetAttr(m, e, ar)
	a = m.M
	f = bh
	goto T
}
func Fn6148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, f, g, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, e, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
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
	R = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+99579, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn6036(m, aR+89419, 37, aR+816)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+99579, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[60])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[61])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 28 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[61]))) = ak
	e = *(*int32)(unsafe.Add(a, uint32(aj+888628+ak<<2)+664))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	a8 = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	p = Fn6150(m, bb, ba+3260, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + K<<2
	g = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn6142(m, l3, R, b+64, b+96, l2, l, a0+89794)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn6142(m, l3, R, b+64, b+96, l2, l, aV+89794)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn6036(m, av+89419, 37, av+816)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn6303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, A, aU, n, R, B, S, C, T, D, U, E, V, aV, aW int32
	var F, W, G, X, H, Y, I, Z, o, aX, aY, aZ, a0, a1, aa, ab int32
	var J, ac, K, a2, ad, ae, L, f, g, a3, a4, a5, a6, af, ag, ah int32
	var p, N, O, P, Q, ai, a7, aj, ak, d, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, q, at, au, i int32
	var av, aw, ax, ay, az, aA, e, r, aB, aC, s, aD, aE, t, aF, aG int32
	var u, aH, aI, j, v, bg, bh, bi, w, aJ, aK, x, aL, aM, y, aN int32
	var aO, z, aP, aQ, aR, k int32
	var aS, bj, bk, l int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	A = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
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
	R = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, o+99579, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aR = m.G1
	Fn6196(m, aR+89725, 77, aR+1207)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 20997
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+99579, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[70])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[71])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a7 != 40 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[71]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+889492+ak<<2)+836))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	a8 = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	q = Fn6305(m, bb, ba+3350, bc, c, bd, be, bf)
	a = m.M
	if q == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		e = q
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = q
		goto s
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		k = e
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		k = e
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = e
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		L = l2
		goto E
	}
	J = b + 96 + l2<<2
	ac = ab
	K = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2 == 0 {
		j = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		J = J + 4
		ac = ae
		K = ad
		goto F
	}
	L = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + L<<2
	g = L
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn6296(m, l3, R, b+64, b+96, l2, n, a0+89794)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	aV = m.G1
	aW = Fn6296(m, l3, R, b+64, b+96, l2, n, aV+89794)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	e = aA
	goto f
j:
	av = m.G1
	Fn6196(m, av+89725, 77, av+1207)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		e = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		e = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn6317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, A, aU, l, R, B, S, C, T, D, U, E, V, aV, aW int32
	var F, W, G, X, H, Y, I, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var J, ac, K, a2, ad, ae, L, f, g, a3, a4, a5, a6, af, ag, ah int32
	var o, N, O, P, Q, ai, a7, aj, ak, e, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, z int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	A = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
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
	R = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 62088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+99579, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn6196(m, aR+62047, 151, aR+1207)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 62088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+99579, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[80])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[81])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 32 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[81]))) = ak
	e = *(*int32)(unsafe.Add(a, uint32(aj+889492+ak<<2)+908))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	a8 = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	p = Fn6305(m, bb, ba+3352, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		L = l2
		goto E
	}
	J = b + 96 + l2<<2
	ac = ab
	K = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2 == 0 {
		j = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		J = J + 4
		ac = ae
		K = ad
		goto F
	}
	L = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + L<<2
	g = L
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn6296(m, l3, R, b+64, b+96, l2, l, a0+62088)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	aV = m.G1
	aW = Fn6296(m, l3, R, b+64, b+96, l2, l, aV+62088)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn6196(m, av+62047, 151, av+1207)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn6606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, f, g, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, e, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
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
	R = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+99579, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn6495(m, aR+89664, 47, aR+1380)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+99579, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[88])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[89])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 28 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[89]))) = ak
	e = *(*int32)(unsafe.Add(a, uint32(aj+891588+ak<<2)+564))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	a8 = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	p = Fn6608(m, bb, ba+3524, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + K<<2
	g = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn6596(m, l3, R, b+64, b+96, l2, l, a0+89794)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn6596(m, l3, R, b+64, b+96, l2, l, aV+89794)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn6495(m, av+89664, 47, av+1380)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn6786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, A, aU, l, R, B, S, C, T, D, U, E, V, aV, aW int32
	var F, W, G, X, H, Y, I, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var J, ac, K, a2, ad, ae, L, f, g, a3, a4, a5, a6, af, ag, ah int32
	var o, N, O, P, Q, ai, a7, aj, ak, e, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, z int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	A = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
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
	R = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+99579, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn6649(m, aR+89614, 61, aR+1841)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+99579, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[98])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[99])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 32 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[99]))) = ak
	e = *(*int32)(unsafe.Add(a, uint32(aj+892308+ak<<2)+1036))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	a8 = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	p = Fn6788(m, bb, ba+3617, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		L = l2
		goto E
	}
	J = b + 96 + l2<<2
	ac = ab
	K = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2 == 0 {
		j = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		J = J + 4
		ac = ae
		K = ad
		goto F
	}
	L = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + L<<2
	g = L
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn6781(m, l3, R, b+64, b+96, l2, l, a0+89794)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	aV = m.G1
	aW = Fn6781(m, l3, R, b+64, b+96, l2, l, aV+89794)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn6649(m, av+89614, 61, av+1841)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn7658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, A, aU, l, R, B, S, C, T, D, U, E, V, aV, aW int32
	var F, W, G, X, H, Y, I, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var J, ac, K, a2, ad, ae, L, f, g, a3, a4, a5, a6, af, ag, ah int32
	var o, N, O, P, Q, ai, a7, aj, ak, e, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, z int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	A = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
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
	R = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 56523
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+99579, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn7374(m, aR+56490, 458, aR+1651)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 56523
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+99579, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[108])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[109])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 32 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[109]))) = ak
	e = *(*int32)(unsafe.Add(a, uint32(aj+897476+ak<<2)+2656))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	a8 = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	p = Fn7611(m, bb, ba+4072, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		L = l2
		goto E
	}
	J = b + 96 + l2<<2
	ac = ab
	K = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2 == 0 {
		j = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		J = J + 4
		ac = ae
		K = ad
		goto F
	}
	L = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + L<<2
	g = L
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn7584(m, l3, R, b+64, b+96, l2, l, a0+56523)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	aV = m.G1
	aW = Fn7584(m, l3, R, b+64, b+96, l2, l, aV+56523)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn7374(m, av+56490, 458, av+1651)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn7983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, z, aW, l, T, A, U, B, V, C, W, D, X, E, aX int32
	var aY, F, Y, G, Z, H, aa, I, ab, n, aZ, a0, a1, J, a2, a3 int32
	var ac, ad, K, ae, L, a4, af, ag, N, e, f, a5, a6, a7, a8, ah int32
	var ai, aj, o, O, P, Q, R, ak, a9, al, am, g, ba, bb, an, ao int32
	var ap, aq, c, ar, as, at, au, bc, h, bd, be, bf, bg, bh, p, av int32
	var aw, i, ax, ay, az, aA, aB, aC, d, q, aD, aE, r, aF, aG, s int32
	var aH, aI, t, aJ, aK, j, u, bi, bj, bk, v, aL, aM, w, aN, aO int32
	var x, aP, aQ, y, aR, aS, aT, k int32
	var aU, bl, bm, S int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57928
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+99579, b)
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
	Fn7746(m, aT+57869, 197, aT+2212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 57928
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+99579, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	aj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[118])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[119])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[119]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+901156+am<<2)+2684))
	S = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(g))) = S
	ba = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	p = Fn7953(m, bd, bc+4294, be, c, bf, bg, bh)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		d = p
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		aB = c
		aC = p
		goto s
	}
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
	ac = 0
	ad = (ac - l2) & 3
	if ad == ac {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ae = ad
	L = l2
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == 0 {
		j = L
		goto a
	}
	af = L + 1
	ag = ae + -1
	if ag != 0 {
		K = K + 4
		ae = ag
		L = af
		goto F
	}
	N = af
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 == 0 {
		j = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a6 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	J = 0
	a2 = m.G1
	a3 = Fn7943(m, l3, T, b+64, J, b+96, l2, l, a2+57928, J)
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
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aX = m.G1
	aY = Fn7943(m, l3, T, b+64, E, b+96, l2, l, aX+57928, E)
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
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a7 == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a8 == 0 {
		goto y
	}
	ah = 4
	ai = f + ah
	if ai != ah {
		e = e + 16
		f = ai
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aC
	goto f
j:
	ax = m.G1
	Fn7746(m, ax+57869, 197, ax+2212)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		d = 0
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = 0
	if az != 0 {
		d = aA
		goto f
	}
	aB = i
	aC = aA
	goto s
r:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+152))
	an = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if an != 0 {
		c = an
		goto z
	}
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		i = ao
		goto j
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	i = aq
	goto j
}
func Fn7985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, A, aW, n, T, B, U, C, V, D, W, E, X, F, aX int32
	var aY, G, Y, H, Z, I, aa, J, ab, o, aZ, a0, a1, K, a2, a3 int32
	var ac, ad, L, ae, N, a4, af, ag, O, f, g, a5, a6, a7, a8, ah int32
	var ai, aj, p, P, Q, R, S, ak, a9, al, am, d, ba, bb, an, ao int32
	var ap, aq, c, ar, as, at, au, bc, h, bd, be, bf, bg, bh, q, av int32
	var aw, i, ax, ay, az, aA, aB, aC, e, r, aD, aE, s, aF, aG, t int32
	var aH, aI, u, aJ, aK, j, v, bi, bj, bk, w, aL, aM, x, aN, aO int32
	var y, aP, aQ, z, aR, aS, aT, k int32
	var aU, bl, bm, l int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	A = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[117])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, o+99579, b)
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
	Fn7746(m, aT+89104, 200, aT+2212)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 20997
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, v+99579, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	aj = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[125])))
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[126])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a9 != 40 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[126]))) = am
	d = *(*int32)(unsafe.Add(a, uint32(al+901156+am<<2)+2720))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	ba = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	q = Fn7953(m, bd, bc+4295, be, c, bf, bg, bh)
	a = m.M
	if q == 0 {
		i = c
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		e = q
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		aB = c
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
		k = e
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		k = e
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = e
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
		j = N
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
	K = 0
	a2 = m.G1
	a3 = Fn7943(m, l3, T, b+64, K, b+96, l2, n, a2+89794, K)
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
	aY = Fn7943(m, l3, T, b+64, F, b+96, l2, n, aX+89794, F)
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
	Fn7746(m, ax+89104, 200, ax+2212)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		e = 0
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = 0
	if az != 0 {
		e = aA
		goto f
	}
	aB = i
	aC = aA
	goto s
r:
	bb = *(*int32)(unsafe.Add(a, uint32(p)+152))
	an = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if an != 0 {
		c = an
		goto z
	}
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		i = ao
		goto j
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	i = aq
	goto j
}
func Fn8003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, A, aW, l, T, B, U, C, V, D, W, E, X, F, aX int32
	var aY, G, Y, H, Z, I, aa, J, ab, n, aZ, a0, a1, K, a2, a3 int32
	var ac, ad, L, ae, N, a4, af, ag, O, f, g, a5, a6, a7, a8, ah int32
	var ai, aj, o, P, Q, R, S, ak, a9, al, am, e, ba, bb, an, ao int32
	var ap, aq, c, ar, as, at, au, bc, h, bd, be, bf, bg, bh, p, av int32
	var aw, i, ax, ay, az, aA, aB, aC, d, q, aD, aE, r, aF, aG, s int32
	var aH, aI, t, aJ, aK, j, u, bi, bj, bk, v, aL, aM, w, aN, aO int32
	var x, aP, aQ, y, aR, aS, aT, k int32
	var aU, bl, bm, z int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	A = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[117])))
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57928
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+99579, b)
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
	Fn7746(m, aT+57904, 294, aT+2212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 57928
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+99579, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	aj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[130])))
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[131])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 32 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[131]))) = am
	e = *(*int32)(unsafe.Add(a, uint32(al+901156+am<<2)+2756))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	ba = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	p = Fn7953(m, bd, bc+4296, be, c, bf, bg, bh)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		d = p
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		aB = c
		aC = p
		goto s
	}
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
		j = N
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
	K = 0
	a2 = m.G1
	a3 = Fn7943(m, l3, T, b+64, K, b+96, l2, l, a2+57928, K)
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
	aY = Fn7943(m, l3, T, b+64, F, b+96, l2, l, aX+57928, F)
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
	d = aC
	goto f
j:
	ax = m.G1
	Fn7746(m, ax+57904, 294, ax+2212)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		d = 0
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = 0
	if az != 0 {
		d = aA
		goto f
	}
	aB = i
	aC = aA
	goto s
r:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+152))
	an = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if an != 0 {
		c = an
		goto z
	}
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		i = ao
		goto j
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	i = aq
	goto j
}
func Fn8016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, z, aW, l, T, A, U, B, V, C, W, D, X, E, aX int32
	var aY, F, Y, G, Z, H, aa, I, ab, n, aZ, a0, a1, J, a2, a3 int32
	var ac, ad, K, ae, L, a4, af, ag, N, e, f, a5, a6, a7, a8, ah int32
	var ai, aj, o, O, P, Q, R, ak, a9, al, am, g, ba, bb, an, ao int32
	var ap, aq, c, ar, as, at, au, bc, h, bd, be, bf, bg, bh, p, av int32
	var aw, i, ax, ay, az, aA, aB, aC, d, q, aD, aE, r, aF, aG, s int32
	var aH, aI, t, aJ, aK, j, u, bi, bj, bk, v, aL, aM, w, aN, aO int32
	var x, aP, aQ, y, aR, aS, aT, k int32
	var aU, bl, bm, S int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57928
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+99579, b)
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
	Fn7746(m, aT+57829, 376, aT+2212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 57928
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+99579, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	aj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[134])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[135])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[135]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+901156+am<<2)+2792))
	S = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(g))) = S
	ba = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	p = Fn7953(m, bd, bc+4297, be, c, bf, bg, bh)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		d = p
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		aB = c
		aC = p
		goto s
	}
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
	ac = 0
	ad = (ac - l2) & 3
	if ad == ac {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ae = ad
	L = l2
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == 0 {
		j = L
		goto a
	}
	af = L + 1
	ag = ae + -1
	if ag != 0 {
		K = K + 4
		ae = ag
		L = af
		goto F
	}
	N = af
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 == 0 {
		j = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a6 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	J = 0
	a2 = m.G1
	a3 = Fn7943(m, l3, T, b+64, J, b+96, l2, l, a2+57928, J)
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
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aX = m.G1
	aY = Fn7943(m, l3, T, b+64, E, b+96, l2, l, aX+57928, E)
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
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a7 == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a8 == 0 {
		goto y
	}
	ah = 4
	ai = f + ah
	if ai != ah {
		e = e + 16
		f = ai
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aC
	goto f
j:
	ax = m.G1
	Fn7746(m, ax+57829, 376, ax+2212)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		d = 0
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = 0
	if az != 0 {
		d = aA
		goto f
	}
	aB = i
	aC = aA
	goto s
r:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+152))
	an = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if an != 0 {
		c = an
		goto z
	}
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		i = ao
		goto j
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	i = aq
	goto j
}
func Fn8029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, z, aW, l, T, A, U, B, V, C, W, D, X, E, aX int32
	var aY, F, Y, G, Z, H, aa, I, ab, n, aZ, a0, a1, J, a2, a3 int32
	var ac, ad, K, ae, L, a4, af, ag, N, e, f, a5, a6, a7, a8, ah int32
	var ai, aj, o, O, P, Q, R, ak, a9, al, am, g, ba, bb, an, ao int32
	var ap, aq, c, ar, as, at, au, bc, h, bd, be, bf, bg, bh, p, av int32
	var aw, i, ax, ay, az, aA, aB, aC, d, q, aD, aE, r, aF, aG, s int32
	var aH, aI, t, aJ, aK, j, u, bi, bj, bk, v, aL, aM, w, aN, aO int32
	var x, aP, aQ, y, aR, aS, aT, k int32
	var aU, bl, bm, S int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57928
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+99579, b)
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
	Fn7746(m, aT+57798, 477, aT+2212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 57928
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+99579, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	aj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[138])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[139])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[139]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+901156+am<<2)+2828))
	S = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(g))) = S
	ba = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	p = Fn7953(m, bd, bc+4298, be, c, bf, bg, bh)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		d = p
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		aB = c
		aC = p
		goto s
	}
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
	ac = 0
	ad = (ac - l2) & 3
	if ad == ac {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ae = ad
	L = l2
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == 0 {
		j = L
		goto a
	}
	af = L + 1
	ag = ae + -1
	if ag != 0 {
		K = K + 4
		ae = ag
		L = af
		goto F
	}
	N = af
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 == 0 {
		j = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a6 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	J = 0
	a2 = m.G1
	a3 = Fn7943(m, l3, T, b+64, J, b+96, l2, l, a2+57928, J)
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
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aX = m.G1
	aY = Fn7943(m, l3, T, b+64, E, b+96, l2, l, aX+57928, E)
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
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a7 == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a8 == 0 {
		goto y
	}
	ah = 4
	ai = f + ah
	if ai != ah {
		e = e + 16
		f = ai
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aC
	goto f
j:
	ax = m.G1
	Fn7746(m, ax+57798, 477, ax+2212)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		d = 0
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = 0
	if az != 0 {
		d = aA
		goto f
	}
	aB = i
	aC = aA
	goto s
r:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+152))
	an = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if an != 0 {
		c = an
		goto z
	}
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		i = ao
		goto j
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	i = aq
	goto j
}
func Fn8038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, z, aW, l, T, A, U, B, V, C, W, D, X, E, aX int32
	var aY, F, Y, G, Z, H, aa, I, ab, n, aZ, a0, a1, J, a2, a3 int32
	var ac, ad, K, ae, L, a4, af, ag, N, e, f, a5, a6, a7, a8, ah int32
	var ai, aj, o, O, P, Q, R, ak, a9, al, am, g, ba, bb, an, ao int32
	var ap, aq, c, ar, as, at, au, bc, h, bd, be, bf, bg, bh, p, av int32
	var aw, i, ax, ay, az, aA, aB, aC, d, q, aD, aE, r, aF, aG, s int32
	var aH, aI, t, aJ, aK, j, u, bi, bj, bk, v, aL, aM, w, aN, aO int32
	var x, aP, aQ, y, aR, aS, aT, k int32
	var aU, bl, bm, S int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57928
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+99579, b)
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
	Fn7746(m, aT+57768, 543, aT+2212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 57928
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+99579, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	aj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[142])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[143])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[143]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+901156+am<<2)+2864))
	S = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(g))) = S
	ba = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	p = Fn7953(m, bd, bc+4299, be, c, bf, bg, bh)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		d = p
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		aB = c
		aC = p
		goto s
	}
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
	ac = 0
	ad = (ac - l2) & 3
	if ad == ac {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ae = ad
	L = l2
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == 0 {
		j = L
		goto a
	}
	af = L + 1
	ag = ae + -1
	if ag != 0 {
		K = K + 4
		ae = ag
		L = af
		goto F
	}
	N = af
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 == 0 {
		j = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a6 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	J = 0
	a2 = m.G1
	a3 = Fn7943(m, l3, T, b+64, J, b+96, l2, l, a2+57928, J)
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
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aX = m.G1
	aY = Fn7943(m, l3, T, b+64, E, b+96, l2, l, aX+57928, E)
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
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a7 == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a8 == 0 {
		goto y
	}
	ah = 4
	ai = f + ah
	if ai != ah {
		e = e + 16
		f = ai
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aC
	goto f
j:
	ax = m.G1
	Fn7746(m, ax+57768, 543, ax+2212)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		d = 0
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = 0
	if az != 0 {
		d = aA
		goto f
	}
	aB = i
	aC = aA
	goto s
r:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+152))
	an = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if an != 0 {
		c = an
		goto z
	}
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		i = ao
		goto j
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	i = aq
	goto j
}
func Fn8046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, z, aW, l, T, A, U, B, V, C, W, D, X, E, aX int32
	var aY, F, Y, G, Z, H, aa, I, ab, n, aZ, a0, a1, J, a2, a3 int32
	var ac, ad, K, ae, L, a4, af, ag, N, e, f, a5, a6, a7, a8, ah int32
	var ai, aj, o, O, P, Q, R, ak, a9, al, am, g, ba, bb, an, ao int32
	var ap, aq, c, ar, as, at, au, bc, h, bd, be, bf, bg, bh, p, av int32
	var aw, i, ax, ay, az, aA, aB, aC, d, q, aD, aE, r, aF, aG, s int32
	var aH, aI, t, aJ, aK, j, u, bi, bj, bk, v, aL, aM, w, aN, aO int32
	var x, aP, aQ, y, aR, aS, aT, k int32
	var aU, bl, bm, S int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70985
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+99579, b)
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
	Fn7746(m, aT+70897, 565, aT+2212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 70985
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+99579, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	aj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[149])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[150])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[150]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+901156+am<<2)+2936))
	S = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(g))) = S
	ba = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	p = Fn7953(m, bd, bc+4301, be, c, bf, bg, bh)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		d = p
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		aB = c
		aC = p
		goto s
	}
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
	ac = 0
	ad = (ac - l2) & 3
	if ad == ac {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ae = ad
	L = l2
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == 0 {
		j = L
		goto a
	}
	af = L + 1
	ag = ae + -1
	if ag != 0 {
		K = K + 4
		ae = ag
		L = af
		goto F
	}
	N = af
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 == 0 {
		j = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a6 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	J = 0
	a2 = m.G1
	a3 = Fn7943(m, l3, T, b+64, J, b+96, l2, l, a2+70985, J)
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
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aX = m.G1
	aY = Fn7943(m, l3, T, b+64, E, b+96, l2, l, aX+70985, E)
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
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a7 == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a8 == 0 {
		goto y
	}
	ah = 4
	ai = f + ah
	if ai != ah {
		e = e + 16
		f = ai
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aC
	goto f
j:
	ax = m.G1
	Fn7746(m, ax+70897, 565, ax+2212)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		d = 0
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = 0
	if az != 0 {
		d = aA
		goto f
	}
	aB = i
	aC = aA
	goto s
r:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+152))
	an = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if an != 0 {
		c = an
		goto z
	}
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		i = ao
		goto j
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	i = aq
	goto j
}
func Fn8057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, A, aW, l, T, B, U, C, V, D, W, E, X, F, aX int32
	var aY, G, Y, H, Z, I, aa, J, ab, n, aZ, a0, a1, K, a2, a3 int32
	var ac, ad, L, ae, N, a4, af, ag, O, f, g, a5, a6, a7, a8, ah int32
	var ai, aj, o, P, Q, R, S, ak, a9, al, am, e, ba, bb, an, ao int32
	var ap, aq, c, ar, as, at, au, bc, h, bd, be, bf, bg, bh, p, av int32
	var aw, i, ax, ay, az, aA, aB, aC, d, q, aD, aE, r, aF, aG, s int32
	var aH, aI, t, aJ, aK, j, u, bi, bj, bk, v, aL, aM, w, aN, aO int32
	var x, aP, aQ, y, aR, aS, aT, k int32
	var aU, bl, bm, z int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	A = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[117])))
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 61157
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+99579, b)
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
	Fn7746(m, aT+61132, 643, aT+2212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 61157
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+99579, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	aj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[154])))
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[155])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 32 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[155]))) = am
	e = *(*int32)(unsafe.Add(a, uint32(al+901156+am<<2)+3080))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	ba = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	p = Fn7953(m, bd, bc+4304, be, c, bf, bg, bh)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		d = p
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		aB = c
		aC = p
		goto s
	}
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
		j = N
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
	K = 0
	a2 = m.G1
	a3 = Fn7943(m, l3, T, b+64, K, b+96, l2, l, a2+61157, K)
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
	aY = Fn7943(m, l3, T, b+64, F, b+96, l2, l, aX+61157, F)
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
	d = aC
	goto f
j:
	ax = m.G1
	Fn7746(m, ax+61132, 643, ax+2212)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		d = 0
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = 0
	if az != 0 {
		d = aA
		goto f
	}
	aB = i
	aC = aA
	goto s
r:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+152))
	an = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if an != 0 {
		c = an
		goto z
	}
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		i = ao
		goto j
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	i = aq
	goto j
}
func Fn8063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, z, aW, l, T, A, U, B, V, C, W, D, X, E, aX int32
	var aY, F, Y, G, Z, H, aa, I, ab, n, aZ, a0, a1, J, a2, a3 int32
	var ac, ad, K, ae, L, a4, af, ag, N, e, f, a5, a6, a7, a8, ah int32
	var ai, aj, o, O, P, Q, R, ak, a9, al, am, g, ba, bb, an, ao int32
	var ap, aq, c, ar, as, at, au, bc, h, bd, be, bf, bg, bh, p, av int32
	var aw, i, ax, ay, az, aA, aB, aC, d, q, aD, aE, r, aF, aG, s int32
	var aH, aI, t, aJ, aK, j, u, bi, bj, bk, v, aL, aM, w, aN, aO int32
	var x, aP, aQ, y, aR, aS, aT, k int32
	var aU, bl, bm, S int64
	_, _, _ = a1, ba, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+99579, b)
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
	Fn7746(m, aT+88706, 693, aT+2212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+99579, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	aj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[159])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[160])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[160]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+901156+am<<2)+3152))
	S = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(g))) = S
	ba = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
D:
	bc = m.G2
	h = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	p = Fn7953(m, bd, bc+4306, be, c, bf, bg, bh)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		d = p
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		aB = c
		aC = p
		goto s
	}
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
	ac = 0
	ad = (ac - l2) & 3
	if ad == ac {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ae = ad
	L = l2
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == 0 {
		j = L
		goto a
	}
	af = L + 1
	ag = ae + -1
	if ag != 0 {
		K = K + 4
		ae = ag
		L = af
		goto F
	}
	N = af
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 == 0 {
		j = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a6 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	J = 0
	a2 = m.G1
	a3 = Fn7943(m, l3, T, b+64, J, b+96, l2, l, a2+89794, J)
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
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aX = m.G1
	aY = Fn7943(m, l3, T, b+64, E, b+96, l2, l, aX+89794, E)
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
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a7 == 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a8 == 0 {
		goto y
	}
	ah = 4
	ai = f + ah
	if ai != ah {
		e = e + 16
		f = ai
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aC
	goto f
j:
	ax = m.G1
	Fn7746(m, ax+88706, 693, ax+2212)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		d = 0
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = 0
	if az != 0 {
		d = aA
		goto f
	}
	aB = i
	aC = aA
	goto s
r:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+152))
	an = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if an != 0 {
		c = an
		goto z
	}
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		i = ao
		goto j
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	i = aq
	goto j
}
func Fn8214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, A, aU, l, R, B, S, C, T, D, U, E, V, aV, aW int32
	var F, W, G, X, H, Y, I, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var J, ac, K, a2, ad, ae, L, f, g, a3, a4, a5, a6, af, ag, ah int32
	var o, N, O, P, Q, ai, a7, aj, ak, d, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, e, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, z int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	A = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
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
	R = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+99579, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn8095(m, aR+88663, 88, aR+1770)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 89794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+99579, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[166])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[167])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 36 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[167]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+904436+ak<<2)+1036))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(d))) = z
	a8 = m.Env.PyObject_Init(m, d, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	p = Fn8216(m, bb, ba+4498, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		e = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	e = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = e
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = e
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		L = l2
		goto E
	}
	J = b + 96 + l2<<2
	ac = ab
	K = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2 == 0 {
		j = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		J = J + 4
		ac = ae
		K = ad
		goto F
	}
	L = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + L<<2
	g = L
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn8202(m, l3, R, b+64, b+96, l2, l, a0+89794)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	aV = m.G1
	aW = Fn8202(m, l3, R, b+64, b+96, l2, l, aV+89794)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	e = aA
	goto f
j:
	av = m.G1
	Fn8095(m, av+88663, 88, av+1770)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		e = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		e = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn8572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, aU, b, e, aV, aW, J, aX, aY, aZ, r, a0, a1, a2, a3, K int32
	var L, z, N, a4, g, s, p, A, O, P, a5, Q, B, a6, R, a7 int32
	var a8, h, S, a9, C, ba, t, T, U, bb, bc, bd, V, i, be, W int32
	var bf, X, bg, bh, n, Y, Z, aa, ab, ac, ad, ae, af, ag, q, ah int32
	var ai, bi, bj, u, aj, ak, al, am, an, ao, D, ap, aq, f, ar, w int32
	var d, x, as, at, au, av, bk, bl, bm, aw, bn, bo, bp, bq, ax, br int32
	var bs, bt, bu, bv, bw, v, ay, az, aA, aB, aC, aD, aE, aF, E, aG int32
	var aH, aI, aJ, bx, y, aK, aL, F, G, H, j, k, l, o, aM, aN int32
	var aO, aP, aQ, aR, c, by, aS, bz, aT int32
	I = 0
	aU = m.G0
	b = aU - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aV {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		aT = I
	}
D:
	m.G0 = b + 16
	return aT
f:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = bz
	goto D
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8365(m, l0)
	a = m.M
	goto f
a:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if by == 0 {
		goto d
	}
	Fn8559(m, 0)
	a = m.M
	aS = m.G1
	Fn8351(m, aS+6655, c, aS+1011)
	a = m.M
	goto d
b:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if k == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if j == 0 {
		c = l
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		c = l
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = l
	goto a
h:
	j = 0
	k = F
	l = G
	o = H
	goto b
m:
	F = 0
	G = 113
	H = h
	goto h
E:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto f
e:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		goto d
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = aJ + 1
	goto d
F:
	au = 0
	av = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[177])))
	bl = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[178])))
	bm = m.Env.PyDict_SetItem(m, d, bk, bl)
	a = m.M
	if bm < au {
		j = au
		k = d
		l = w
		o = f
		goto b
	}
	aw = 0
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[179])))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bq = m.Env.PyDict_SetItem(m, d, bo, bp)
	a = m.M
	if bq < aw {
		j = aw
		k = d
		l = w
		o = f
		goto b
	}
	ax = 0
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[180])))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = m.Env.PyDict_SetItem(m, d, bs, bt)
	a = m.M
	if bu < ax {
		j = ax
		k = d
		l = w
		o = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	v = m.Env.PyObject_VectorcallMethod(m, bw, b+4, int32(-2147483646), int32(0))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aC = 116
	if v == 0 {
		c = aC
		goto a
	}
	aD = Fn8557(m, l0, v, b+12)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	if aD == 1 {
		goto E
	}
	if aD != 0 {
		c = aC
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
G:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
k:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
H:
	w = 116
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto F
	}
	F = 0
	G = w
	H = f
	goto h
q:
	if L == 0 {
		goto I
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		p = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = a4
c:
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto r
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = P
	if P != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	a5 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[173])))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	R = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if R == 0 {
		goto J
	}
	a7 = m.T0[R].(func(*base.Module, int32, int32) int32)(m, B, Q)
	a = m.M
	h = a7
K:
	if h != 0 {
		goto L
	}
	c = 113
	goto a
C:
	if l2 != 0 {
		goto e
	}
	c = 116
	goto a
B:
	if l2 != 0 {
		goto k
	}
	c = 115
	goto a
A:
	aW = m.G5
	if l2 == aW {
		goto M
	}
	J = 106
	if l2 == 0 {
		c = J
		goto a
	}
	aX = m.G1
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.Env.PyErr_SetString(m, aZ, aX+54604)
	a = m.M
	c = J
	goto a
M:
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a0 = m.G9
	if r == a0 {
		goto s
	}
	a1 = m.G10
	if r == a1 {
		goto s
	}
	a2 = m.G5
	if r != a2 {
		goto N
	}
s:
	a3 = m.G9
	L = base.B2i32(r == a3)
	goto q
N:
	K = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= K {
		L = K
		goto q
	}
	c = 111
	goto a
I:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g == 0 {
		c = 111
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		p = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	if s == 1073741823 {
		p = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		p = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = g
	goto c
J:
	a8 = m.Env.PyObject_GetAttr(m, B, Q)
	a = m.M
	h = a8
	goto K
L:
	S = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[174])))
	C = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[175])))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, a9, C, ba)
	a = m.M
	if t == 0 {
		goto O
	}
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		i = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
	i = t
t:
	be = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[176])))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if X == 0 {
		goto P
	}
	bg = m.T0[X].(func(*base.Module, int32, int32) int32)(m, i, W)
	a = m.M
	n = bg
Q:
	Y = 113
	if n == 0 {
		F = i
		G = Y
		H = h
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto u
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	ab = 0
	ac = Fn8556(m, h, n)
	a = m.M
	if ac < ab {
		j = n
		k = ab
		l = Y
		o = h
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto v
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto w
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if ac == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ah + 1
R:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	u = m.Env.PyObject_VectorcallMethod(m, bj, b+4, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto x
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	al = 115
	if u == 0 {
		c = al
		goto a
	}
	am = Fn8557(m, l0, u, b+12)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if am == 1 {
		goto G
	}
	if am != 0 {
		c = al
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		goto z
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aq
	if aq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto k
O:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto S
	}
	bb = m.G18
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, U, bc)
	a = m.M
	if bd == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	V = Fn8354(m, C)
	a = m.M
	if V == 0 {
		goto m
	}
	i = V
	goto t
P:
	bh = m.Env.PyObject_GetAttr(m, i, W)
	a = m.M
	n = bh
	goto Q
}
func Fn8690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, K, aP, y, z, L, A, N, B, aQ, aR, O, aS, P, aT int32
	var Q, C, aU, p, aV, aW, aX, q, R, S, r, T, D, E, U, aY int32
	var V, aZ, W, a0, h, a1, X, Y, Z, a2, a3, a4, s, aa, ab, ac int32
	var d, ad, t, F, a5, a6, ae, j, e, f, af, ag, a7, G, ah, a8 int32
	var ai, a9, H, u, c, ba, aj, bb, bc, ak, bd, be, bf, bg, g, al int32
	var bh, bi, k, am, an, ao, ap, v, I, bj, bk, bl, aq, ar, bm, bn int32
	var i, as, at, au, av, bo, bp, aw, ax, ay, az, aA, aB, aC, l, aD int32
	var J, aE, aF, aG, aH, aI, aJ, n, w, aK, aL, x, aM, aN, o int32
	var bq int64
	_, _, _ = aX, a1, a4
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	bq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 20067
	a1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto A
	}
	X = h + 4790
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	if l2 < 1 {
		goto C
	}
	Y = 2
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	if l2 < 1 {
		goto E
	}
	Z = h + 20997
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, h+99579, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ac = m.G1
	Fn8629(m, ac+20060, 37, ac+2648)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		o = n
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		o = n
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = n
	goto d
a:
	aJ = m.G1
	Fn8629(m, aJ+20060, 48, aJ+2648)
	a = m.M
	n = 0
	goto n
b:
	if j == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		c = f
		goto h
	}
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	H = ag
	u = f
H:
	if 1073741823 < H {
		c = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
	c = u
h:
	ba = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[186])))
	bb = m.G14
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ak == 0 {
		goto I
	}
	bd = m.G14
	be = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, bd, aj)
	a = m.M
	g = be
J:
	if g == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	k = m.Env.PyObject_VectorcallMethod(m, bi, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	if k == 0 {
		l = g
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ao = b + 68
	ap = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[188])))
	I = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[189])))
	if I != bj {
		goto L
	}
	aq = 24
M:
	ar = *(*int32)(unsafe.Add(a, uint32(v+aq)))
	if ar == 0 {
		goto r
	}
	bm = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, ao, -2147483646, 0)
	a = m.M
	i = bm
N:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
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
	if i == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483646), int32(0))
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
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if aw != 0 {
		n = aw
		goto n
	}
	goto a
i:
	ad = m.G9
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	F = base.B2i32(d == ad)
	if d == ad {
		j = F
		e = t
		f = d
		goto b
	}
	a5 = m.G10
	if d == a5 {
		j = F
		e = t
		f = d
		goto b
	}
	a6 = m.G5
	if d == a6 {
		j = F
		e = t
		f = d
		goto b
	}
	ae = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ae < 0 {
		goto a
	}
	j = ae
	e = t
	f = d
	goto b
k:
	switch l2 + -1 {
	case 0:
		D = 0
		goto x
	case 1:
		goto O
	default:
		goto z
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
l:
	B = 0
	aQ = m.G1
	aR = Fn8691(m, l3, l1+l2<<2, b+64, B, b+56, l2, y, aQ+20067, B)
	a = m.M
	if aR < B {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O != 0 {
		C = O
		goto P
	}
	aS = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < P {
		goto Q
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = P + 1
Q:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	C = Q
P:
	if l2 != 0 {
		d = C
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU != 0 {
		d = C
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 20067
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 100125
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, p+99579, b+32)
	a = m.M
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	goto l
y:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto m
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	if D != 0 {
		d = D
		goto i
	}
	aY = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < V {
		goto U
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = V + 1
U:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = 0
	e = a0
	f = W
	goto b
O:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = T + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	D = r
	goto x
A:
	X = h + 5543
	goto B
C:
	Y = 1
	goto D
E:
	Z = h + 100125
	goto F
G:
	a7 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[185])))
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ah {
		c = G
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ah + 1
	a8 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[185])))
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	H = a9
	u = ai
	goto H
I:
	bf = m.G14
	bg = m.Env.PyObject_GetAttr(m, bf, aj)
	a = m.M
	g = bg
	goto J
q:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto j
	}
	J = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		aF = J
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE
W:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
o:
	l = 0
	goto q
r:
	bn = m.Env.PyObject_VectorcallDict(m, v, ao, int32(-2147483646), int32(0))
	a = m.M
	i = bn
	goto N
L:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if bk&8 == 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)+28))
	aq = bl
	goto M
}
func Fn9104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aT, b, z, H, aU, I, J, g, aV, A, aW, o, K, L, aX, aY int32
	var aZ, N, d, a0, O, a1, a2, a3, a4, P, a5, a6, a7, a8, Q, a9 int32
	var ba, bb, bc, R, bd, be, bf, bg, S, bh, bi, bj, bk, bl, B, C int32
	var T, U, V, W, X, p, n, Y, bm, bn, bo, c, Z, aa, ab, ac int32
	var ad, bp, bq, ae, af, w, ag, br, ah, D, ai, aj, q, bs, bt, bu int32
	var bv, ak, al, bw, bx, by, x, am, E, an, ao, F, ap, r, s, aq int32
	var ar, e, as, at, bz, G, j, k, bA, bB, au, av, aw, ax, ay, f int32
	var t, y, az, aA, u, aB, aC, aD, aE, aF, bC, aG, aH, bD, bE, bF int32
	var aI, h, i, aJ, aK, aL, aM, aN, aO, aP, aQ, l, aR, aS, v int32
	var bG int64
	_, _, _, _, _, _, _, _ = a3, a7, bb, bf, bj, bv, by, bF
	aT = m.G0
	b = aT - 160
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	z = 0
	H = m.Env.PyDict_Size(m, l2)
	a = m.M
	if H < z {
		v = z
		goto c
	}
	if H == 0 {
		goto i
	}
	aU = m.G1
	Fn9048(m, aU+31321, l2)
	a = m.M
	v = z
c:
	m.G0 = b + 160
	return v
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
v:
	J = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[191])))
	A = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[192])))
	aW = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aV, A, aW)
	a = m.M
	if o == 0 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		d = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
	d = o
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a0 != 0 {
		goto x
	}
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 29673
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, O+54049, b)
	a = m.M
	h = 0
	i = d
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if h == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto a
	}
	aP = h
y:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a:
	aQ = m.G1
	Fn8917(m, aQ+31263, 654, aQ+2374)
	a = m.M
	l = 0
d:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aR {
		v = l
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aS
	if aS != 0 {
		v = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	v = l
	goto c
w:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto z
	}
	aX = m.G18
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, L, aY)
	a = m.M
	if aZ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	N = Fn8930(m, A)
	a = m.M
	if N == 0 {
		goto a
	}
	d = N
	goto j
e:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto a
	}
	aP = c
	goto y
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if a4 == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 3482
		a5 = m.G16
		a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
		a7 = m.Env.PyErr_Format(m, a6, P+54049, b+16)
		a = m.M
		h = 0
		i = d
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if a8 == 0 {
		Q = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 3459
		a9 = m.G16
		ba = *(*int32)(unsafe.Add(a, uint32(a9)))
		bb = m.Env.PyErr_Format(m, ba, Q+54049, b+32)
		a = m.M
		h = 0
		i = d
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bc == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 17124
		bd = m.G16
		be = *(*int32)(unsafe.Add(a, uint32(bd)))
		bf = m.Env.PyErr_Format(m, be, R+54049, b+48)
		a = m.M
		h = 0
		i = d
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bg == 0 {
		S = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 53272
		bh = m.G16
		bi = *(*int32)(unsafe.Add(a, uint32(bh)))
		bj = m.Env.PyErr_Format(m, bi, S+54049, b+64)
		a = m.M
		h = 0
		i = d
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G23
	if bk == bl {
		goto A
	}
	X = b + 128 | 4
	p = d
	n = 0
	Y = -2147483643
B:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bn
	c = Fn8911(m, p, X, Y)
	a = m.M
	if n == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if c == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G32
	if ad == bp {
		goto C
	}
	bq = m.G31
	if ad != bq {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ae != 2 {
		q = ae
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ag {
		ah = af
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ag + 1
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = br
E:
	D = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if ai <= 1073741823 {
		ao = w
		F = D
		ap = ai
		goto n
	}
	r = w
	s = D
o:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		f = r
		t = s
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar == 0 {
		aw = c
		ax = r
		ay = s
		goto p
	}
	f = r
	t = s
f:
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	if y == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= u {
		l = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
	if u == 1073741823 {
		l = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = f
	goto d
A:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
F:
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
G:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto q
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	X = b + 128
	p = B
	n = C
	Y = 6
	goto B
r:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bC = Fn9084(m)
	a = m.M
	if bC != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	aG = m.G1
	if j != 0 {
		goto I
	}
	aH = 20997
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG + aH
	bD = m.G26
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, aG+42843, b+112)
	a = m.M
H:
	aI = 0
	if j == aI {
		goto a
	}
	h = aI
	i = j
	goto b
K:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	h = e
	i = j
	goto b
p:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	f = ax
	t = ay
	goto f
D:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(bz)+112))
	j = m.T0[G].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto L
	}
	aD = 0
	goto r
n:
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + 1
	r = ao
	s = F
	goto o
M:
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = am + 1
N:
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741824 <= an {
		r = x
		s = E
		goto o
	}
	ao = x
	F = E
	ap = an
	goto n
m:
	if q < 3 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	bs = m.G1
	bt = m.G26
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, bs+99663, b+80)
	a = m.M
	goto e
C:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 2 {
		goto M
	}
	q = aj
	goto m
O:
	if q < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	ak = m.G1
	if q == 1 {
		goto P
	}
	al = 20997
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak + al
	bw = m.G26
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, ak+42843, b+96)
	a = m.M
	goto e
P:
	al = 100125
	goto Q
L:
	k = m.T0[G].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if k == 0 {
		aD = 1
		goto r
	}
	bA = m.T0[G].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bB = Fn9083(m, bA, 2)
	a = m.M
	if bB < 0 {
		goto K
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		f = j
		t = k
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		f = j
		t = k
		goto f
	}
	aw = e
	ax = j
	ay = k
	goto p
I:
	aH = 100125
	goto J
}
func Fn9479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aG, b, aH, z, A, E, B, aI, aJ, i, r, aK, aL, aM, s int32
	var F, c, aN, G, aO, H, aP, t, aQ, aR, aS, I, J, aT, d, aU int32
	var K, L, aV, aW, aX, aY, N, u, O, P, Q, aZ, a0, v, a1, a2 int32
	var k, R, S, a3, T, a4, U, a5, a6, g, V, W, X, a7, Y, a8 int32
	var a9, Z, aa, ba, ab, bb, ac, bc, bd, f, be, ad, bf, ae, bg, bh int32
	var bi, bj, af, bk, ag, bl, ah, bm, bn, e, ai, aj, ak, bo, bp, w int32
	var al, C, am, an, ao, ap, aq, x, ar, as, at, au, av, aw, l, n int32
	var ax, o, p, ay, az, aA, aB, j, aC, h, y, aD, aE, aF, q int32
	var bq int64
	var br float64
	_, _ = aM, aS
	D = 0
	aG = m.G0
	b = aG - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	aH = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	if l3 == D {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 46708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 100125
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+99579, b)
	a = m.M
a:
	aF = m.G1
	Fn9343(m, aF+46691, 249, aF+2269)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
k:
	if d != 0 {
		goto t
	}
	j = 250
b:
	aC = m.G1
	Fn9343(m, aC+46691, j, aC+2269)
	a = m.M
u:
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		q = h
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		q = h
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		q = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = h
	goto d
v:
	aT = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = aT
	goto k
w:
	if i == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
f:
	aN = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[194])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if H == 0 {
		goto v
	}
	aP = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = aP
	goto k
i:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto f
j:
	B = 0
	aI = m.G1
	aJ = Fn9435(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, aI+46708, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aJ < B {
		goto w
	}
	if l2 != 0 {
		c = i
		goto f
	}
	if i != 0 {
		c = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 46708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 100125
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+99579, b+32)
	a = m.M
	goto a
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto j
t:
	aU = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[195])))
	if d != K {
		goto z
	}
	u = 1
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if u == 0 {
		goto A
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	v = 251
	a1 = m.G6
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	k = Fn9355(m, a2, b+60, -2147483647)
	a = m.M
	if k == Q {
		j = v
		goto b
	}
	Fn9469(m, k, 0)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		j = v
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	j = v
	goto b
m:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if o == 0 {
		h = p
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		h = p
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		h = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = p
	goto e
c:
	ax = m.G1
	Fn9343(m, ax+46691, n, ax+2269)
	a = m.M
	o = l
	p = aa
	goto m
o:
	l = 0
	n = aw
	goto c
B:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	av = m.G1
	Fn9343(m, av+46691, 250, av+2269)
	a = m.M
	goto u
z:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G12
	if L == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
		u = aW & 1
		goto g
	}
	aX = m.G34
	if L == aX {
		br = *(*float64)(unsafe.Add(a, uint32(d)+8))
		u = base.F64_eq(br, float64(0))
		goto g
	}
	aY = m.Env.PyObject_RichCompare(m, d, K, int32(2))
	a = m.M
	N = Fn9466(m, aY)
	a = m.M
	if N < 0 {
		goto B
	}
	u = N
	goto g
A:
	a3 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[194])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if U == 0 {
		goto C
	}
	a5 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	g = a5
D:
	if g != 0 {
		goto E
	}
	j = 252
	goto b
C:
	a6 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	g = a6
	goto D
E:
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[195])))
	X = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[194])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if Y == 0 {
		goto F
	}
	a8 = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, W)
	a = m.M
	Z = a8
G:
	aa = 0
	if aa <= Z {
		goto H
	}
	aw = 253
	goto o
F:
	a9 = m.Env.PyObject_SetAttr(m, c, X, W)
	a = m.M
	Z = a9
	goto G
H:
	ba = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[196])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ac == 0 {
		goto I
	}
	bc = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	f = bc
J:
	if f != 0 {
		goto K
	}
	aw = 254
	goto o
I:
	bd = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	f = bd
	goto J
K:
	be = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[196])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if ae == 0 {
		goto L
	}
	bg = m.G5
	bh = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, bg)
	a = m.M
	af = bh
M:
	if 0 <= af {
		goto N
	}
	l = f
	n = 255
	goto c
L:
	bi = m.G5
	bj = m.Env.PyObject_SetAttr(m, c, ad, bi)
	a = m.M
	af = bj
	goto M
N:
	bk = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[197])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ah == 0 {
		goto O
	}
	bm = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	e = bm
P:
	ai = 256
	if e == 0 {
		l = f
		n = ai
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
Q:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	w = m.Env.PyObject_VectorcallMethod(m, bp, b+56, int32(-2147483647), ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto h
	}
	C = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		an = C
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto h
	}
	an = am
R:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if w == 0 {
		l = f
		n = ai
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if x != 0 {
		goto S
	}
	l = f
	n = 257
	goto c
O:
	bn = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	e = bn
	goto P
S:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
T:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = g
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = f
	o = f
	p = x
	goto m
}
func Fn11430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, L, aN, p, N, x, O, y, P, z, aO, aP, A, Q, B int32
	var R, q, aQ, aR, aS, C, aT, aU, S, D, E, T, aV, U, V, F int32
	var f, g, aW, aX, aY, aZ, W, X, a0, G, a1, H, a2, j, Y, Z int32
	var a3, a4, a5, aa, d, a6, ab, a7, ac, a8, a9, c, r, ad, ba, ae int32
	var bb, af, bc, bd, h, be, bf, I, J, ag, ah, ai, aj, k, i, ak int32
	var al, e, am, an, ao, ap, aq, ar, as, bg, bh, at, au, K, av, aw int32
	var ax, ay, az, aA, aB, aC, l, s, aD, aE, t, aF, aG, n, u, bi int32
	var bj, bk, v, aH, aI, w, aJ, aK, aL, o int32
	var bl int64
	_, _ = aS, bk
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	bl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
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
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 43854
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 20997
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+99579, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aL = m.G1
	Fn11290(m, aL+43820, 410, aL+2615)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 43854
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+99579, b+32)
	a = m.M
	goto c
w:
	n = f + 2
	goto b
x:
	n = f + 3
	goto b
f:
	X = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[202])))
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[203])))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a1, H, a2)
	a = m.M
	if j == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		d = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
	d = j
m:
	a6 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[204])))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ac == 0 {
		goto z
	}
	a8 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	c = a8
A:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto B
	}
	if 1073741823 < r {
		goto n
	}
	ad = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ba = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[205])))
	bb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if af == 0 {
		goto C
	}
	bc = m.T0[af].(func(*base.Module, int32, int32) int32)(m, G, ae)
	a = m.M
	h = bc
D:
	if h == 0 {
		goto E
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G23
	if be == bf {
		goto F
	}
	k = c
	i = 0
	ak = b + 60
	al = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	e = Fn11284(m, k, ak, al)
	a = m.M
	if i == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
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
	if e == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = as + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	at = m.Env.PyObject_VectorcallMethod(m, bh, b+56, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto i
	}
	K = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		aw = K
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto i
	}
	aw = av
I:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if at == 0 {
		goto a
	}
	l = at
J:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = l
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		o = l
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = l
	goto e
q:
	S = (2 - l2) & 3
	if S == 0 {
		F = l2
		goto K
	}
	D = l2
	E = b + 72 + l2<<2
	T = S
L:
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if aV == 0 {
		n = D
		goto b
	}
	U = D + 1
	V = T + -1
	if V != 0 {
		D = U
		E = E + 4
		T = V
		goto L
	}
	F = U
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = F
	g = b + 72 + F<<2
M:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if aW == 0 {
		n = f
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aX != 0 {
		goto N
	}
	n = f + 1
	goto b
t:
	C = 0
	aT = m.G1
	aU = Fn11373(m, l3, N, b+56, C, b+72, l2, p, aT+43854, C)
	a = m.M
	if aU < C {
		goto c
	}
	goto q
k:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aO = m.G1
	aP = Fn11373(m, l3, N, b+56, z, b+72, l2, p, aO+43854, z)
	a = m.M
	if aP < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto l
N:
	aY = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aY == 0 {
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aZ == 0 {
		goto x
	}
	W = f + 4
	if W != 2 {
		f = W
		g = g + 16
		goto M
	}
	goto f
a:
	aC = m.G1
	Fn11290(m, aC+43820, 411, aC+2615)
	a = m.M
	l = 0
	goto J
y:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto S
	}
	a3 = m.G18
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, Z, a4)
	a = m.M
	if a5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	aa = Fn11297(m, H)
	a = m.M
	if aa == 0 {
		goto a
	}
	d = aa
	goto m
z:
	a9 = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	c = a9
	goto A
r:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto a
E:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto a
	}
	aB = c
	goto r
B:
	if 1073741823 < r {
		goto a
	}
	ay = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay == 0 {
		aB = d
		goto r
	}
	goto a
C:
	bd = m.Env.PyObject_GetAttr(m, G, ae)
	a = m.M
	h = bd
	goto D
F:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
T:
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
U:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	k = I
	i = J
	ak = b + 56
	al = 2
	goto G
}
