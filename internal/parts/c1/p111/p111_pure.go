//go:build !arm64 && !amd64

package p111

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p110"
	"unsafe"
)

func Fn428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a3, c, a4, F, G, U, H, a5, a6, k, x, a7, a8, a9, y int32
	var V, h, W, ba, bb, bc, z, bd, be, bf, X, Y, bg, Z, bh, aa int32
	var bi, bj, I, ab, ac, b, bk, bl, bm, bn, ad, bo, ae, bp, bq, p int32
	var af, ag, br, bs, bt, bu, ah, bv, ai, bw, bx, q, aj, ak, by, bz int32
	var bA, bB, al, bC, am, bD, bE, r, an, ao, bF, bG, bH, bI, ap, bJ int32
	var aq, bK, bL, s, ar, as, A, g, bM, bN, at, bO, J, bP, t, au int32
	var av, bQ, bR, bS, aw, j, bT, bU, K, L, ax, ay, az, aA, u, aB int32
	var n, aC, bV, bW, aD, B, aE, aF, aG, aH, aI, aJ, f, bX, bY, bZ int32
	var aK, aL, b0, aM, N, b1, aN, b2, b3, i, b4, O, b5, aO, b6, b7 int32
	var b8, b9, o, C, aP, aQ, ca, cb, v, aR, aS, P, Q, aT, aU, aV int32
	var aW, aX, e, d, aY, cc, R, D, S, aZ, l, E, a0, a1, a2, w int32
	var cd int64
	_, _ = a9, bf
	T = 0
	a3 = m.G0
	c = a3 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = T
	a4 = m.G1
	cd = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cd
	if l3 == T {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 13928
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z + 106951
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, z+106331, c)
	a = m.M
c:
	a2 = m.G1
	Fn277(m, a2+13924, 192, a2+2009)
	a = m.M
	w = 0
d:
	m.G0 = c + 80
	return w
e:
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if E == 0 {
		w = l
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		w = l
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		w = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	w = l
	goto d
m:
	if 1073741823 < R {
		l = D
		goto e
	}
	aZ = R + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ
	if aZ != 0 {
		l = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	l = D
	goto e
a:
	aY = m.G1
	Fn277(m, aY+13924, e, aY+2009)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	R = cc
	D = 0
	S = d
	goto m
n:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[2])))
	bm = m.Env.PyObject_HasAttrWithError(m, b, bl)
	a = m.M
	switch bm + 1 {
	case 0:
		e = 198
		d = b
		goto a
	case 1:
		goto y
	default:
	}
	bn = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[2])))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ae == 0 {
		goto z
	}
	bp = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, b, ad)
	a = m.M
	p = bp
A:
	if p != 0 {
		goto B
	}
	e = 199
	d = b
	goto a
C:
	bg = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if aa == 0 {
		goto D
	}
	bi = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, h, Z)
	a = m.M
	I = bi
E:
	if I != 0 {
		goto F
	}
	e = 196
	d = h
	goto a
G:
	if k == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
g:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
H:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[1])))
	bc = m.Env.PyObject_HasAttrWithError(m, h, bb)
	a = m.M
	switch bc + 1 {
	case 0:
		e = 195
		d = h
		goto a
	case 1:
		b = h
		goto n
	default:
		goto C
	}
k:
	if l2 != 1 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = y
	h = y
	goto g
l:
	H = 0
	a5 = m.G1
	a6 = Fn411(m, l3, l1+l2<<2, c+64, H, c+60, l2, F, a5+13928, H)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if a6 < H {
		goto G
	}
	if l2 != 0 {
		h = k
		goto g
	}
	if k != 0 {
		h = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x + 13928
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x + 106951
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, x+106331, c+32)
	a = m.M
	goto c
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	goto l
D:
	bj = m.Env.PyObject_GetAttr(m, h, Z)
	a = m.M
	I = bj
	goto E
F:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b = I
	goto n
b:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+87)))
	if bN&16 != 0 {
		goto K
	}
	f = g
h:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[3])))
	bZ = m.Env.PyObject_HasAttrWithError(m, f, bY)
	a = m.M
	switch bZ + 1 {
	case 0:
		e = 210
		d = f
		goto a
	case 1:
		goto L
	default:
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if aK <= 1073741823 {
		goto M
	}
	l = f
	goto e
f:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = A
	goto b
y:
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[4])))
	bt = m.Env.PyObject_HasAttrWithError(m, b, bs)
	a = m.M
	switch bt + 1 {
	case 0:
		e = 200
		d = b
		goto a
	case 1:
		goto N
	default:
	}
	bu = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[4])))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ai == 0 {
		goto O
	}
	bw = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, b, ah)
	a = m.M
	q = bw
P:
	if q != 0 {
		goto Q
	}
	e = 201
	d = b
	goto a
z:
	bq = m.Env.PyObject_GetAttr(m, b, ad)
	a = m.M
	p = bq
	goto A
B:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		g = p
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag == 0 {
		A = p
		goto f
	}
	g = p
	goto b
N:
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[5])))
	bA = m.Env.PyObject_HasAttrWithError(m, b, bz)
	a = m.M
	switch bA + 1 {
	case 0:
		e = 202
		d = b
		goto a
	case 1:
		goto R
	default:
	}
	bB = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[5])))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if am == 0 {
		goto S
	}
	bD = m.T0[am].(func(*base.Module, int32, int32) int32)(m, b, al)
	a = m.M
	r = bD
T:
	if r != 0 {
		goto U
	}
	e = 203
	d = b
	goto a
O:
	bx = m.Env.PyObject_GetAttr(m, b, ah)
	a = m.M
	q = bx
	goto P
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		g = q
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak == 0 {
		A = q
		goto f
	}
	g = q
	goto b
R:
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[6])))
	bH = m.Env.PyObject_HasAttrWithError(m, b, bG)
	a = m.M
	switch bH + 1 {
	case 0:
		e = 204
		d = b
		goto a
	case 1:
		g = b
		goto b
	default:
	}
	bI = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[6])))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aq == 0 {
		goto V
	}
	bK = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, b, ap)
	a = m.M
	s = bK
W:
	if s != 0 {
		goto X
	}
	e = 205
	d = b
	goto a
S:
	bE = m.Env.PyObject_GetAttr(m, b, al)
	a = m.M
	r = bE
	goto T
U:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		g = r
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao == 0 {
		A = r
		goto f
	}
	g = r
	goto b
V:
	bL = m.Env.PyObject_GetAttr(m, b, ap)
	a = m.M
	s = bL
	goto W
X:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		g = s
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		g = s
		goto b
	}
	A = s
	goto f
i:
	e = 208
	d = g
	goto a
K:
	at = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[7])))
	J = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[8])))
	bP = *(*int32)(unsafe.Add(a, uint32(J)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bO, J, bP)
	a = m.M
	if t == 0 {
		goto Y
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		j = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au + 1
	j = t
p:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = m.G32
	if bT == bU {
		goto Z
	}
	u = j
	aB = c + 68
	n = 0
	aC = -2147483646
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = n
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bW
	aD = 0
	B = Fn261(m, u, aB, aC, aD)
	a = m.M
	if n == aD {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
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
	if B == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		f = B
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		f = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = B
	goto h
Y:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ab
	}
	bQ = m.G20
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, av, bR)
	a = m.M
	if bS == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aw = Fn278(m, J)
	a = m.M
	if aw == 0 {
		goto i
	}
	j = aw
	goto p
Z:
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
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
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	u = K
	aB = c + 64
	n = L
	aC = 3
	goto aa
L:
	b0 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[10])))
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aN == 0 {
		goto ae
	}
	b2 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, N, aM)
	a = m.M
	i = b2
af:
	if i != 0 {
		goto ag
	}
	e = 213
	d = f
	goto a
M:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	R = aL
	D = f
	S = f
	goto m
ae:
	b3 = m.Env.PyObject_GetAttr(m, N, aM)
	a = m.M
	i = b3
	goto af
ag:
	b4 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[11])))
	b5 = m.G5
	if O == b5 {
		goto ah
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	b7 = m.G33
	if aO == b7 {
		goto s
	}
	if b6&268435456 == 0 {
		goto s
	}
ah:
	b8 = m.Env.PyNumber_Remainder(m, O, i)
	a = m.M
	o = b8
ai:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if o == 0 {
		goto aj
	}
	if 1073741823 < C {
		goto t
	}
	aP = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	v = Fn261(m, cb, c+68, -2147483647, aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	P = 212
	if v == 0 {
		e = P
		d = f
		goto a
	}
	Q = 0
	Fn265(m, v, Q, Q, Q)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		e = P
		d = f
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU == 0 {
		aX = v
		goto v
	}
	e = P
	d = f
	goto a
s:
	b9 = m.Env.PyUnicode_Format(m, O, i)
	a = m.M
	o = b9
	goto ai
v:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	e = 212
	d = f
	goto a
aj:
	aV = 212
	if 1073741823 < C {
		e = aV
		d = f
		goto a
	}
	aW = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		e = aV
		d = f
		goto a
	}
	aX = i
	goto v
}
func Fn1423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a8, b, T, n, U, A, V, B, W, C, X, D, a9, ba, E int32
	var Y, F, Z, G, aa, o, bb, bc, bd, H, be, bf, ab, ac, I, J int32
	var bg, K, L, h, i, bh, bi, bj, bk, ad, p, j, bl, ae, af, N int32
	var ag, ah, O, ai, aj, ak, al, bm, e, bn, am, bo, an, bp, bq, f int32
	var br, ao, bs, ap, bt, bu, c, aq, ar, bv, P, bw, as, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, at, g, au, av, aw, ax, bG, bH, bI, q int32
	var ay, az, aA, aB, r, Q, bJ, bK, bL, aC, aD, bM, bN, d, aE, aF int32
	var aG, bO, aH, bP, bQ, bR, bS, s, aI, aJ, aK, bT, bU, k, aL, aM int32
	var aN, aO, aP, aQ, aR, R, aS, aT, aU, t, aV, aW, u, aX, aY, v int32
	var aZ, a0, l, w, bV, bW, bX, x, a1, a2, y, a3, a4, z, a5, a6 int32
	var a7 int32
	var bY, bZ int64
	_, _, _ = bd, bS, bX
	S = 0
	a8 = m.G0
	b = a8 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	if l3 == S {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto p
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 88545
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 29040
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, o+106331, b+16)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	a7 = m.G1
	Fn1332(m, a7+88515, 87, a7+2799)
	a = m.M
f:
	m.G0 = b + 112
	return 0
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 88545
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 29040
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, w+106331, b+48)
	a = m.M
	goto d
B:
	l = i + 2
	goto c
C:
	l = i + 3
	goto c
D:
	l = l2 + J
	goto c
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bl = m.Env.PyObject_HasAttrWithError(m, p, j)
	a = m.M
	switch bl + 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	af = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[14])))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741824 <= ag {
		e = N
		goto s
	}
	aj = N
	ak = ag
	al = af + 916784
G:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak + 1
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	e = bm
s:
	bn = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[15])))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if an == 0 {
		goto H
	}
	bp = m.T0[an].(func(*base.Module, int32, int32) int32)(m, p, am)
	a = m.M
	f = bp
I:
	if f == 0 {
		goto a
	}
	br = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[16])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ap == 0 {
		goto J
	}
	bt = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	c = bt
K:
	if c != 0 {
		goto L
	}
	s = f
M:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ == 0 {
		R = s
		goto k
	}
a:
	aS = m.G1
	Fn1332(m, aS+88515, 92, aS+2799)
	a = m.M
	if e == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto f
t:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		L = l2
		goto N
	}
	I = b + 80 + l2<<2
	J = 0
O:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if bg == 0 {
		goto D
	}
	K = J + 1
	if ac^K != 3 {
		I = I + 4
		J = K
		goto O
	}
	L = l2 + K
N:
	if uint32(l2) < 3 {
		goto g
	}
	h = b + 80 + L<<2
	i = L
P:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if bh == 0 {
		l = i
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bi != 0 {
		goto Q
	}
	l = i + 1
	goto c
y:
	H = 0
	be = m.G1
	bf = Fn1408(m, l3, U, b+96, H, b+80, l2, n, be+88545, H)
	a = m.M
	if bf < H {
		goto d
	}
	goto t
p:
	if l2 != 3 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto g
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	a9 = m.G1
	ba = Fn1408(m, l3, U, b+96, D, b+80, l2, n, a9+88545, D)
	a = m.M
	if ba < D {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto t
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto q
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto r
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bj == 0 {
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bk == 0 {
		goto C
	}
	ad = i + 4
	if ad != 3 {
		h = h + 16
		i = ad
		goto P
	}
	goto g
F:
	ah = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[17])))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		e = O
		goto s
	}
	aj = O
	ak = ai
	al = ah + 916788
	goto G
E:
	ae = m.G1
	Fn1332(m, ae+88515, 88, ae+2799)
	a = m.M
	goto h
H:
	bq = m.Env.PyObject_GetAttr(m, p, am)
	a = m.M
	f = bq
	goto I
J:
	bu = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	c = bu
	goto K
k:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto a
	}
	R = c
	goto k
X:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	bT = m.G4
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	k = Fn1326(m, bU, b+100, -2147483647, aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if k == 0 {
		goto a
	}
	aN = 0
	Fn1364(m, k, aN, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP == 0 {
		R = k
		goto k
	}
	goto a
L:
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
	bv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[18])))
	if P == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bw = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[19])))
	switch as + -128 {
	case 0:
		goto Z
	default:
		at = as
	case 2:
		goto aa
	}
ab:
	if at&1 == 0 {
		goto o
	}
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[18])))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[19]))))
	if bG&2 == 0 {
		goto ae
	}
	bH = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, e, g, 0)
	a = m.M
	q = bH
af:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		d = q
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		d = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = q
b:
	if d == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = m.G33
	if aG == bO {
		goto X
	}
	aH = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, aH+28805, b)
	a = m.M
	s = d
	goto M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aA = b + 96 | 4
	aB = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[20])))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[21])))
	if Q != bJ {
		goto ag
	}
	aC = 24
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(r+aC)))
	if aD == 0 {
		goto x
	}
	bM = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, aA, -2147483645, 0)
	a = m.M
	d = bM
	goto b
Y:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[20])))
	if bA != 0 {
		goto o
	}
	bB = Fn1424(m)
	a = m.M
	if bB < 0 {
		goto n
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[18])))
	if bD == 0 {
		goto o
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[19])))
	at = bF
	goto ab
aa:
	by = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, b+96, 2, 0)
	a = m.M
	d = by
	goto b
Z:
	bx = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, e, b+96, 2)
	a = m.M
	d = bx
	goto b
ae:
	bI = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	q = bI
	goto af
x:
	bN = m.Env.PyObject_VectorcallDict(m, r, aA, int32(-2147483645), int32(0))
	a = m.M
	d = bN
	goto b
ag:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+85)))
	if bK&8 == 0 {
		goto x
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	aC = bL
	goto ah
}
func Fn1898(m *base.Module) int32 {
	a := m.M
	var af, b, C, c, d, ag, ah, ai, aj, ak, al, am, an, D, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, E, s, aC, aD int32
	var aE, aF, aG, F, t, aH, aI, aJ, aK, aL, G, j, aM, aN, aO, aP int32
	var aQ, aR, H, u, aS, aT, aU, aV, aW, I, v, aX, aY, aZ, a0, a1 int32
	var J, g, a2, a3, a4, a5, a6, a7, a8, K, k, a9, ba, bb, bc, bd int32
	var be, L, h, bf, bg, bh, bi, bj, bk, bl, N, l, bm, bn, bo, bp int32
	var bq, br, O, w, bs, bt, bu, bv, bw, P, n, bx, by, bz, bA, bB int32
	var bC, Q, f, bD, bE, bF, bG, bH, bI, bJ, bK, R, x, bL, bM, bN int32
	var bO, bP, S, o, bQ, bR, bS, bT, bU, bV, T, y, bW, bX, bY, bZ int32
	var b0, U, i, b1, b2, b3, b4, b5, b6, b7, V, p, b8, b9, ca, cb int32
	var cc, cd, W, q, ce, cf, cg, ch, ci, cj, X, e, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, Y, r, cx, cy, cz, cA, cB int32
	var cC, Z, aa, ab, A, ac, B, ad, ae, z int32
	var cD int64
	af = m.G0
	b = af - 192
	m.G0 = b
	C = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		z = C
		goto b
	}
	d = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = at
	cD = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cD
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	E = Fn1915(m, b+92, b+96, aA, az, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))) = E
	if E == 0 {
		goto a
	}
	s = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30])))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
	F = Fn1915(m, b+88, b+96, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[49]))) = F
	if F == 0 {
		goto a
	}
	t = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[51])))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[52])))
	G = Fn1915(m, b+84, b+96, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[53]))) = G
	if G == 0 {
		goto a
	}
	j = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	H = Fn1915(m, b+80, b+96, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58]))) = H
	if H == 0 {
		goto a
	}
	u = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60])))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[61])))
	I = Fn1915(m, b+76, b+96, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62]))) = I
	if I == 0 {
		goto a
	}
	v = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[64])))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[65])))
	J = Fn1915(m, b+72, b+96, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[66]))) = J
	if J == 0 {
		goto a
	}
	g = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	K = Fn1915(m, b+68, b+96, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	L = Fn1915(m, b+64, b+96, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75]))) = L
	if L == 0 {
		goto a
	}
	h = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	N = Fn1915(m, b+60, b+96, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))) = N
	if N == 0 {
		goto a
	}
	l = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	br = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84])))
	O = Fn1915(m, b+56, b+96, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85]))) = O
	if O == 0 {
		goto a
	}
	w = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	bv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[87])))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[88])))
	P = Fn1915(m, b+52, b+96, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[89]))) = P
	if P == 0 {
		goto a
	}
	n = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	Q = Fn1915(m, b+48, b+96, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93]))) = Q
	if Q == 0 {
		goto a
	}
	f = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	R = Fn1915(m, b+44, b+96, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99]))) = R
	if R == 0 {
		goto a
	}
	x = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[102])))
	S = Fn1915(m, b+40, b+96, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[103]))) = S
	if S == 0 {
		goto a
	}
	o = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	bU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
	T = Fn1915(m, b+36, b+96, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[107]))) = T
	if T == 0 {
		goto a
	}
	y = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[110])))
	U = Fn1915(m, b+32, b+96, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111]))) = U
	if U == 0 {
		goto a
	}
	i = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	V = Fn1915(m, b+28, b+96, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115]))) = V
	if V == 0 {
		goto a
	}
	p = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[118])))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[119])))
	W = Fn1915(m, b+24, b+96, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120]))) = W
	if W == 0 {
		goto a
	}
	q = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122])))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123])))
	X = Fn1915(m, b+20, b+96, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[124]))) = X
	if X == 0 {
		goto a
	}
	e = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	Y = Fn1915(m, b+16, b+96, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132]))) = Y
	if Y == 0 {
		goto a
	}
	r = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[134])))
	Z = Fn1915(m, b+12, b+96, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[135]))) = Z
	if Z == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		z = 0
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	A = 0
	if ab == A {
		ae = A
		goto c
	}
	z = A
b:
	m.G0 = b + 192
	return z
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = ae
	goto b
a:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		z = C
		goto b
	}
	B = -1
	ad = ac + B
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		z = B
		goto b
	}
	ae = B
	goto c
}
func Fn2375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, b, al, bt, G, am, U, an, V, ao, W, bu, bv, X, ap, Y int32
	var aq, H, bw, bx, by, Z, bz, bA, ar, aa, ab, as, bB, at, au, ac int32
	var v, w, bC, bD, bE, bF, av, aw, h, c, bG, ad, bH, x, ax, ay int32
	var bI, bJ, bK, az, p, aA, aB, aC, bL, I, aD, bM, aE, bN, aF, bO int32
	var bP, i, J, j, bQ, aG, bR, aH, bS, bT, q, d, aI, aJ, aK, aL int32
	var bU, bV, bW, bX, aM, aN, aO, aP, r, aQ, bY, aR, bZ, aS, b0, b1 int32
	var k, K, b2, aT, b3, aU, b4, b5, s, aV, e, aW, aX, aY, aZ, b6 int32
	var b7, b8, b9, a0, a1, a2, t, a3, ca, a4, cb, a5, cc, cd, l, ae int32
	var ce, a6, cf, a7, cg, ch, u, n, a8, a9, ba, bb, y, L, af, N int32
	var O, P, ag, ah, ai, aj, bc, bd, be, bf, bg, z, A, B, C, D int32
	var bh, ak, bi, f, g, bj, bk, o, Q, bl, bm, E, R, ci, cj, ck int32
	var S, bn, bo, T, bp, bq, br, F int32
	var cl int64
	_, _ = by, ck
	bs = m.G0
	b = bs - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	al = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	cl = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	if l3 == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto m
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto n
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 91595
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29040
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, H+106331, b)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	br = m.G1
	Fn2266(m, br+91238, 94, br+777)
	a = m.M
	F = 0
e:
	m.G0 = b + 80
	return F
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 91595
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 29040
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, R+106331, b+32)
	a = m.M
	goto c
H:
	E = v + 2
	goto b
I:
	E = v + 3
	goto b
f:
	aw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[138])))
	ad = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[139])))
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bG, ad, bH)
	a = m.M
	if x == 0 {
		goto J
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		p = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
	p = x
o:
	aA = m.Env.PyObject_IsInstance(m, h, p)
	a = m.M
	if aA != -1 {
		goto K
	}
	N = p
	O = 0
	P = 95
j:
	ag = 0
	ah = N
	ai = O
	aj = P
p:
	z = ag
	A = ah
	B = ai
	C = 0
	D = aj
g:
	Fn2243(m, A)
	a = m.M
	Fn2243(m, B)
	a = m.M
	Fn2243(m, z)
	a = m.M
	Fn2243(m, C)
	a = m.M
	bh = m.G1
	Fn2266(m, bh+91238, D, bh+777)
	a = m.M
	ak = 0
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bi == ak {
		o = ak
		goto h
	}
	f = bi
	g = ak
a:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		o = g
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		o = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		F = o
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		F = o
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		F = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	F = o
	goto e
q:
	ar = (2 - l2) & 3
	if ar == 0 {
		ac = l2
		goto L
	}
	aa = l2
	ab = b + 72 + l2<<2
	as = ar
M:
	bB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bB == 0 {
		E = aa
		goto b
	}
	at = aa + 1
	au = as + -1
	if au != 0 {
		aa = at
		ab = ab + 4
		as = au
		goto M
	}
	ac = at
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	v = ac
	w = b + 72 + ac<<2
N:
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if bC == 0 {
		E = v
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bD != 0 {
		goto O
	}
	E = v + 1
	goto b
E:
	Z = 0
	bz = m.G1
	bA = Fn2356(m, l3, am, b+56, Z, b+72, l2, G, bz+91595, Z)
	a = m.M
	if bA < Z {
		goto c
	}
	goto q
m:
	if l2 != 2 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto f
n:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = 0
	bu = m.G1
	bv = Fn2356(m, l3, am, b+56, W, b+72, l2, G, bu+91595, W)
	a = m.M
	if bv < W {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
F:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto n
O:
	bE = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if bE == 0 {
		goto H
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if bF == 0 {
		goto I
	}
	av = v + 4
	if av != 2 {
		v = av
		w = w + 16
		goto N
	}
	goto f
r:
	bg = 0
	z = bd
	A = bg
	B = be
	C = bg
	D = bf
	goto g
s:
	bc = 0
	bd = bc
	be = bc
	bf = 95
	goto r
J:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto T
	}
	bI = m.G20
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ay, bJ)
	a = m.M
	if bK == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	az = Fn2273(m, ad)
	a = m.M
	if az == 0 {
		goto s
	}
	p = az
	goto o
K:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if aA != 0 {
		goto U
	}
	bL = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[140])))
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aD + 1
V:
	if c != 0 {
		f = c
		g = I
		goto a
	}
	o = I
	goto h
U:
	bM = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[141])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aF == 0 {
		goto W
	}
	bO = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	i = bO
X:
	J = 97
	j = 0
	if i == j {
		af = J
		goto k
	}
	bQ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[141])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aH == 0 {
		goto Y
	}
	bS = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, h, aG)
	a = m.M
	q = bS
Z:
	if q == 0 {
		N = j
		O = i
		P = J
		goto j
	}
	d = Fn2376(m, i, q)
	a = m.M
	if d == 0 {
		ag = q
		ah = j
		ai = i
		aj = J
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	bU = m.G26
	if d == bU {
		goto w
	}
	bV = m.G14
	if d == bV {
		goto w
	}
	bW = m.G5
	if d != bW {
		goto aa
	}
w:
	bX = m.G26
	aP = base.B2i32(d == bX)
ab:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP == 0 {
		goto ac
	}
	if 1073741823 < r {
		goto x
	}
	aQ = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	bY = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[142])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aS == 0 {
		goto ad
	}
	b0 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	k = b0
ae:
	K = 98
	if k == 0 {
		af = K
		goto k
	}
	b2 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[142])))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aU == 0 {
		goto af
	}
	b4 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, h, aT)
	a = m.M
	s = b4
ag:
	if s != 0 {
		goto ah
	}
	aV = 0
	z = aV
	A = j
	B = aV
	C = k
	D = K
	goto g
W:
	bP = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	i = bP
	goto X
k:
	N = j
	O = 0
	P = af
	goto j
Y:
	bT = m.Env.PyObject_GetAttr(m, h, aG)
	a = m.M
	q = bT
	goto Z
aa:
	aM = 0
	aN = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aM <= aN {
		aP = aN
		goto ab
	}
	aO = 0
	z = aO
	A = aO
	B = aM
	C = d
	D = J
	goto g
l:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	f = c
	g = L
	goto a
af:
	b5 = m.Env.PyObject_GetAttr(m, h, aT)
	a = m.M
	s = b5
	goto ag
ac:
	if 1073741823 < r {
		f = c
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	if r == 1073741823 {
		f = c
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r == 0 {
		L = d
		goto l
	}
	f = c
	g = d
	goto a
ad:
	b1 = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	k = b1
	goto ae
ah:
	e = Fn2376(m, k, s)
	a = m.M
	if e == 0 {
		z = s
		A = j
		B = 0
		C = k
		D = K
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	b6 = m.G26
	if e == b6 {
		goto A
	}
	b7 = m.G14
	if e == b7 {
		goto A
	}
	b8 = m.G5
	if e != b8 {
		goto ai
	}
A:
	b9 = m.G26
	a2 = base.B2i32(e == b9)
aj:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		goto ak
	}
	if 1073741823 < t {
		goto B
	}
	a3 = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	ca = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[143])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if a5 == 0 {
		goto al
	}
	cc = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	l = cc
am:
	ae = 99
	if l == 0 {
		af = ae
		goto k
	}
	ce = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[143])))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if a7 == 0 {
		goto an
	}
	cg = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, h, a6)
	a = m.M
	u = cg
ao:
	if u == 0 {
		N = j
		O = l
		P = ae
		goto j
	}
	n = Fn2376(m, l, u)
	a = m.M
	if n == 0 {
		ag = u
		ah = j
		ai = l
		aj = ae
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		f = c
		g = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	if y == 1073741823 {
		f = c
		g = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	if y != 0 {
		f = c
		g = n
		goto a
	}
	L = n
	goto l
ai:
	a0 = 0
	a1 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a0 <= a1 {
		a2 = a1
		goto aj
	}
	bd = a0
	be = e
	bf = K
	goto r
an:
	ch = m.Env.PyObject_GetAttr(m, h, a6)
	a = m.M
	u = ch
	goto ao
ak:
	if 1073741823 < t {
		f = c
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	if t == 1073741823 {
		f = c
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t == 0 {
		L = e
		goto l
	}
	f = c
	g = e
	goto a
al:
	cd = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	l = cd
	goto am
}
func Fn2433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, b, ad, bn, y, ae, P, af, Q, ag, R, bo, bp, S, ah, T int32
	var ai, z, bq, br, bs, U, bt, bu, aj, V, W, ak, bv, al, am, X int32
	var j, k, bw, bx, by, bz, an, bA, ao, l, e, bB, ap, bC, bD, c int32
	var aq, ar, A, bE, bF, n, as, at, au, bG, av, bH, aw, bI, bJ, o int32
	var bK, bL, d, ax, ay, az, aA, aB, aC, aD, aE, bM, aF, bN, aG, bO int32
	var bP, i, bQ, bR, f, aH, aI, bS, aJ, bT, aK, bU, bV, B, aL, g int32
	var aM, r, C, p, s, D, E, aN, aO, aP, aQ, aR, aS, aT, F, Y int32
	var Z, aa, aU, aV, G, H, I, aW, aX, q, t, aY, aZ, a0, bW, bX int32
	var bY, ab, bZ, b0, a1, b1, a2, b2, b3, b4, b5, ac, a3, a4, a5, a6 int32
	var a7, a8, a9, u, v, ba, bb, bc, h, J, bd, be, K, bf, bg, w int32
	var L, b6, b7, b8, N, bh, bi, O, bj, bk, bl, x int32
	var b9 int64
	_, _ = bs, b8
	bm = m.G0
	b = bm - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	b9 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto l
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto m
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 92214
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 29040
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, z+106331, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	bl = m.G1
	Fn2266(m, bl+91874, 602, bl+777)
	a = m.M
	x = 0
d:
	m.G0 = b + 80
	return x
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 92214
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 29040
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, L+106331, b+32)
	a = m.M
	goto b
G:
	w = j + 2
	goto a
H:
	w = j + 3
	goto a
e:
	bA = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[146])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ap == 0 {
		goto I
	}
	bC = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	c = bC
J:
	if c == 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
K:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ar + 1
L:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	n = m.Env.PyObject_VectorcallMethod(m, bF, b+64, int32(-2147483647), A)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	au = 603
	if n != 0 {
		goto M
	}
	C = 0
	p = c
	s = c
	D = A
	E = au
p:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	if p == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if C == 0 {
		q = D
		t = E
		goto f
	}
	aR = C
	aS = D
	aT = E
N:
	F = aR
	Y = 0
	Z = aS
	aa = aT
O:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto r
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if Y == 0 {
		q = Z
		t = aa
		goto f
	}
	G = Y
	H = Z
	I = aa
P:
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		q = H
		t = I
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aX
	if aX != 0 {
		q = H
		t = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = H
	t = I
f:
	aY = m.G1
	Fn2266(m, aY+91874, t, aY+777)
	a = m.M
	aZ = 0
	if q != 0 {
		u = aZ
		v = q
		goto j
	}
	h = aZ
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		x = h
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		x = h
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		x = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = h
	goto d
s:
	aj = (2 - l2) & 3
	if aj == 0 {
		X = l2
		goto Q
	}
	V = l2
	W = b + 56 + l2<<2
	ak = aj
R:
	bv = *(*int32)(unsafe.Add(a, uint32(W)))
	if bv == 0 {
		w = V
		goto a
	}
	al = V + 1
	am = ak + -1
	if am != 0 {
		V = al
		W = W + 4
		ak = am
		goto R
	}
	X = al
Q:
	if uint32(l2+1) < 3 {
		goto e
	}
	j = X
	k = b + 56 + X<<2
S:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if bw == 0 {
		w = j
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bx != 0 {
		goto T
	}
	w = j + 1
	goto a
D:
	U = 0
	bt = m.G1
	bu = Fn2356(m, l3, ae, b+64, U, b+56, l2, y, bt+92214, U)
	a = m.M
	if bu < U {
		goto b
	}
	goto s
l:
	if l2 != 2 {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto e
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = 0
	bo = m.G1
	bp = Fn2356(m, l3, ae, b+64, R, b+56, l2, y, bo+92214, R)
	a = m.M
	if bp < R {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
E:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto m
T:
	by = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if by == 0 {
		goto G
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bz == 0 {
		goto H
	}
	an = j + 4
	if an != 2 {
		j = an
		k = k + 16
		goto S
	}
	goto e
I:
	bD = m.Env.PyObject_GetAttr(m, e, ao)
	a = m.M
	c = bD
	goto J
n:
	bc = m.G1
	Fn2266(m, bc+91874, 603, bc+777)
	a = m.M
	h = 0
	goto g
j:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		h = u
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		h = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = u
	goto g
t:
	a9 = m.G1
	Fn2266(m, a9+91874, 604, a9+777)
	a = m.M
	u = 0
	v = d
	goto j
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a0 = b + 64 | 4
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[148])))
	bY = m.G8
	ab = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if bX != ab {
		goto Z
	}
	a1 = 24
aa:
	b1 = m.G8
	a2 = *(*int32)(unsafe.Add(a, uint32(b1+a1)))
	if a2 == 0 {
		goto u
	}
	b2 = m.G8
	b3 = m.T0[a2].(func(*base.Module, int32, int32, int32, int32) int32)(m, b2, a0, -2147483645, 0)
	a = m.M
	ac = b3
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto w
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if ac != 0 {
		u = ac
		v = d
		goto j
	}
	goto t
M:
	bG = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[149])))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aw == 0 {
		goto ac
	}
	bI = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, av)
	a = m.M
	o = bI
ad:
	if o != 0 {
		goto ae
	}
	C = n
	p = c
	s = c
	D = A
	E = au
	goto p
ac:
	bJ = m.Env.PyObject_GetAttr(m, e, av)
	a = m.M
	o = bJ
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bL, b+64, int32(-2147483645), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if d == 0 {
		goto n
	}
	bM = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[151])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aG == 0 {
		goto af
	}
	bO = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	i = bO
ag:
	if i == 0 {
		goto t
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[152])))
	f = m.Env.PyNumber_Add(m, bR, i)
	a = m.M
	if f != 0 {
		goto ah
	}
	G = i
	H = d
	I = 604
	goto P
af:
	bP = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	i = bP
	goto ag
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	bS = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[153])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aK == 0 {
		goto ai
	}
	bU = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, e, aJ)
	a = m.M
	B = bU
aj:
	aL = 604
	if B == 0 {
		aR = f
		aS = d
		aT = aL
		goto N
	}
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		F = f
		Y = B
		Z = d
		aa = aL
		goto O
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aM + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	r = m.Env.PyDict_New(m)
	a = m.M
	if r != 0 {
		goto Y
	}
	C = f
	p = 0
	s = g
	D = d
	E = 604
	goto p
ai:
	bV = m.Env.PyObject_GetAttr(m, e, aJ)
	a = m.M
	B = bV
	goto aj
u:
	b4 = m.G8
	b5 = m.Env.PyObject_VectorcallDict(m, b4, a0, int32(-2147483645), int32(0))
	a = m.M
	ac = b5
	goto ab
Z:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+85)))
	if bZ&8 == 0 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	a1 = b0
	goto aa
}
func Fn2762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, bW, b, bX, af, ag, az, ah, bY, bZ, s, H, b0, b1, b2, I int32
	var aA, z, aB, j, J, b3, b4, b5, aC, aD, b6, aE, b7, aF, b8, b9 int32
	var e, aG, aH, ca, cb, aI, aJ, aK, K, cc, aL, ai, aj, aM, cd, L int32
	var ak, N, O, aN, P, d, A, aO, k, f, g, ce, cf, aP, cg, al int32
	var aQ, am, aR, aS, an, ao, aT, aU, ch, ci, cj, aV, aW, aX, aY, aZ int32
	var a0, a1, ap, c, a2, ck, cl, a3, a4, Q, a5, cm, a6, aq, a7, a8 int32
	var B, cn, co, cp, cq, ar, a9, ba, cr, cs, ct, R, bb, as, bc, bd int32
	var be, at, C, D, bf, bg, h, bh, bi, cu, au, l, E, bj, cv, cw int32
	var bk, bl, bm, bn, bo, i, t, bp, bq, br, bs, cx, av, bt, cy, cz int32
	var S, bu, bv, bw, bx, cA, by, bz, cB, cC, cD, aw, ax, bA, T, bB int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, bC, bD, u, v, w, x int32
	var y, bE, bF, n, o, p, q, r, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, F, ae, bU, bV, G int32
	var cE int64
	_, _, _, _, _ = b2, b5, cq, ct, cD
	ay = 0
	bW = m.G0
	b = bW - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	bX = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(bX)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cE
	if l3 == ay {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto a
	}
	if af == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 14684
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 106951
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, J+106331, b+48)
	a = m.M
a:
	bS = m.G1
	Fn2591(m, bS+14662, 474, bS+2886)
	a = m.M
	G = 0
c:
	m.G0 = b + 128
	return G
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ae == 0 {
		G = F
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bU {
		G = F
		goto c
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bV
	if bV != 0 {
		G = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	G = F
	goto c
b:
	bT = m.G1
	Fn2591(m, bT+14662, 482, bT+2886)
	a = m.M
	F = aB
	goto w
O:
	b6 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[155])))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aF == 0 {
		goto P
	}
	b8 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, z, aE)
	a = m.M
	e = b8
Q:
	if e != 0 {
		goto R
	}
	aG = 0
	ai = aG
	aj = aG
x:
	aM = 0
	n = aM
	o = ai
	p = aj
	q = 0
	r = aM
d:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto y
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if o == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if q == 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bQ {
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	if bR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
S:
	if s == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
n:
	aB = 0
	j = m.Env.PyList_New(m, aB)
	a = m.M
	if j != 0 {
		goto O
	}
	goto b
u:
	if l2 != 1 {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aA + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	z = I
	goto n
v:
	ah = 0
	bY = m.G1
	bZ = Fn2694(m, l3, l1+l2<<2, b+112, ah, b+124, l2, af, bY+14684, ah)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bZ < ah {
		goto S
	}
	if l2 != 0 {
		z = s
		goto n
	}
	if s != 0 {
		z = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 14684
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 106951
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+106331, b+80)
	a = m.M
	goto a
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < az {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = az + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	goto v
P:
	b9 = m.Env.PyObject_GetAttr(m, z, aE)
	a = m.M
	e = b9
	goto Q
e:
	aO = 0
	k = P
	f = aO
	g = aO
z:
	if A != 0 {
		goto V
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = m.G11
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ce != cf {
		goto W
	}
	if aP <= k {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cg+k<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if aQ < 1073741824 {
		aS = aQ
		an = al
		goto A
	}
	ao = al
B:
	ap = k + 1
	c = ao
X:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G13
	if a2 == ck {
		goto Y
	}
	cl = m.G11
	if a2 != cl {
		goto Z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a3 != 2 {
		B = a3
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a5 {
		a6 = a4
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a5 + 1
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = cm
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if a7 <= 1073741823 {
		bd = Q
		be = a7
		at = aq
		goto D
	}
	C = Q
	D = aq
E:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		i = C
		t = D
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg == 0 {
		bm = C
		bn = c
		bo = D
		goto F
	}
	i = C
	t = D
g:
	if f == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	cx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cx <= av {
		goto ab
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bt + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = av + 1
	cy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cy+av<<2))) = i
	k = ap
	f = i
	g = t
	goto z
G:
	if 1073741823 < ak {
		P = L
		d = N
		A = O
		goto e
	}
	aN = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		P = L
		d = N
		A = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	P = L
	d = N
	A = O
	goto e
ad:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	L = -1
	ak = cd
	N = K
	O = aL
	goto G
R:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G11
	if aH == ca {
		goto ae
	}
	cb = m.G13
	if aH != cb {
		goto af
	}
ae:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI <= 1073741823 {
		goto ag
	}
	P = 0
	d = e
	A = 0
	goto e
af:
	K = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if K != 0 {
		goto ah
	}
	ai = e
	aj = 0
	goto x
ag:
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	aK = 0
	L = aK
	ak = aJ
	N = e
	O = aK
	goto G
ah:
	cc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cc)+112))
	if aL != 0 {
		goto ad
	}
	ai = e
	aj = K
	goto x
h:
	if y == 0 {
		n = u
		o = v
		p = d
		q = w
		r = x
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bE {
		n = u
		o = v
		p = d
		q = w
		r = x
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bF
	if bF != 0 {
		n = u
		o = v
		p = d
		q = w
		r = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = u
	o = v
	p = d
	q = w
	r = x
	goto d
H:
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		u = Y
		v = Z
		w = ab
		x = ac
		y = ad
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	if bD != 0 {
		u = Y
		v = Z
		w = ab
		x = ac
		y = ad
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	u = Y
	v = Z
	w = ab
	x = ac
	y = ad
	goto h
q:
	if f == 0 {
		u = U
		v = V
		w = W
		x = X
		y = g
		goto h
	}
	Y = U
	Z = V
	aa = f
	ab = W
	ac = X
	ad = g
	goto H
i:
	bB = 0
	U = T
	V = c
	W = bB
	X = bB
	goto q
r:
	bA = 0
	U = aw
	V = bA
	W = bA
	X = ax
	goto q
I:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bx = 0
	cA = Fn2729(m)
	a = m.M
	if cA != 0 {
		aw = l
		ax = bx
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu
	by = m.G1
	if l != 0 {
		goto ai
	}
	bz = 29040
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + bz
	cB = m.G34
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, by+55460, b+32)
	a = m.M
	aw = l
	ax = bx
	goto r
ak:
	S = 0
	Y = S
	Z = S
	aa = i
	ab = S
	ac = S
	ad = t
	goto H
f:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto K
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if f == 0 {
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto s
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto t
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	F = j
	goto w
V:
	aT = m.T0[A].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aT != 0 {
		ap = k
		c = aT
		goto X
	}
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto f
	}
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = Fn2615(m, aU, ci)
	a = m.M
	if cj != 0 {
		goto al
	}
	aV = 0
	aw = aV
	ax = aV
	goto r
A:
	*(*int32)(unsafe.Add(a, uint32(an))) = aS + 1
	ao = an
	goto B
W:
	if aP <= k {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16+k<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		ao = am
		goto B
	}
	aS = aR
	an = am
	goto A
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
F:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	i = bm
	t = bo
	goto g
Z:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h != 0 {
		goto am
	}
	T = 0
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(at))) = be + 1
	C = bd
	D = at
	goto E
an:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bb + 1
ao:
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741824 <= bc {
		C = R
		D = as
		goto E
	}
	bd = R
	be = bc
	at = as
	goto D
C:
	if B < 3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cn = m.G1
	co = m.G34
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, cn+106415, b)
	a = m.M
	T = 0
	goto i
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 == 2 {
		goto an
	}
	B = a8
	goto C
ap:
	ar = 0
	if B < ar {
		T = ar
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	a9 = m.G1
	if B == 1 {
		goto aq
	}
	ba = 29040
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9 + ba
	cr = m.G34
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, a9+55460, b+16)
	a = m.M
	T = ar
	goto i
aq:
	ba = 106951
	goto ar
am:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cu)+112))
	l = m.T0[au].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if l == 0 {
		bu = 0
		goto I
	}
	E = m.T0[au].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if E == 0 {
		bu = 1
		goto I
	}
	bj = 0
	cv = m.T0[au].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cw = Fn2728(m, cv, 2)
	a = m.M
	if cw < bj {
		U = l
		V = bj
		W = h
		X = E
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		i = l
		t = E
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		i = l
		t = E
		goto g
	}
	bm = l
	bn = h
	bo = E
	goto F
ab:
	cz = m.Env.PyList_Append(m, j, i)
	a = m.M
	if cz == 0 {
		k = ap
		f = i
		g = t
		goto z
	}
	goto ak
ai:
	bz = 106951
	goto aj
}
func Fn3660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, bC, b, bD, aa, ab, an, bE, bF, t, L, bG, bH, bI, N, ao int32
	var q, z, ap, O, bJ, bK, bL, aq, ar, as, bM, ac, bN, A, at, au int32
	var bO, bP, bQ, av, f, aw, bR, bS, ax, ay, az, aA, aB, P, aC, bT int32
	var aD, bU, ad, Q, R, S, aE, T, e, B, aF, k, d, c, bV, bW int32
	var aG, bX, ae, aH, af, aI, ag, aJ, ah, aK, aL, bY, bZ, b0, aM, aN int32
	var l, b1, aO, b2, aP, b3, b4, u, U, b5, b6, b7, aQ, aR, b8, aS int32
	var b9, aT, ca, cb, v, cc, cd, ce, aU, aV, aW, cf, cg, ch, n, C int32
	var aX, aY, aZ, ci, ai, cj, D, a0, a1, ck, cl, cm, a2, r, cn, a3 int32
	var a4, o, a5, a6, a7, a8, a9, co, aj, cp, E, ba, bb, bc, cq, cr int32
	var cs, ak, ct, F, al, bd, be, cu, bf, bg, V, G, W, X, Y, bh int32
	var bi, bj, bk, bl, bm, g, h, i, j, p, bn, bo, bp, bq, br, w int32
	var x, y, bs, H, I, J, bt, bu, bv, bw, bx, by, s, Z, bz, bA int32
	var bB, K int32
	var cv int64
	_, _ = bI, bL
	am = 0
	bC = m.G0
	b = bC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	bD = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	if l3 == am {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 13462
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 106951
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, O+106331, b)
	a = m.M
b:
	bB = m.G1
	Fn3552(m, bB+13443, 100, bB+3459)
	a = m.M
	K = 0
e:
	m.G0 = b + 80
	return K
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		K = s
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bz {
		K = s
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA
	if bA != 0 {
		K = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	K = s
	goto e
K:
	as = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[157])))
	ac = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[158])))
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bM, ac, bN)
	a = m.M
	if A == 0 {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		f = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = at + 1
	f = A
q:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G11
	if aw == bR {
		goto M
	}
	bS = m.G13
	if aw != bS {
		goto N
	}
M:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if ax <= 1073741823 {
		goto O
	}
	T = 0
	e = f
	B = 0
h:
	aF = 0
	k = T
	d = aF
	c = aF
f:
	if B != 0 {
		goto P
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bW = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bV != bW {
		goto Q
	}
	if aG <= k {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bX+k<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aH < 1073741824 {
		ag = ae
		aJ = aH
		goto r
	}
	ah = ae
s:
	n = ah
	C = k + 1
R:
	if d == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aZ = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[157])))
	ai = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[159])))
	cj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, ci, ai, cj)
	a = m.M
	if D == 0 {
		goto S
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		r = D
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a0 + 1
	r = D
t:
	cn = m.Env.PyObject_GetOptionalAttr(m, q, n, b+64)
	a = m.M
	if cn != 0 {
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a3 + 1
U:
	o = r
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto u
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if c == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	a9 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[157])))
	aj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[159])))
	cp = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, co, aj, cp)
	a = m.M
	if E == 0 {
		goto W
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if ba < 1073741824 {
		goto X
	}
	if o == E {
		k = C
		d = n
		c = o
		goto f
	}
k:
	be = 0
	cu = m.Env.PyDict_SetItem(m, z, n, o)
	a = m.M
	if be <= cu {
		k = C
		d = n
		c = o
		goto f
	}
	bf = be
	bg = 105
Y:
	g = bf
	h = bg
	i = n
	j = o
	p = e
a:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto v
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if g == 0 {
		w = h
		x = i
		y = j
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		w = h
		x = i
		y = j
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		w = h
		x = i
		y = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	w = h
	x = i
	y = j
c:
	bs = m.G1
	Fn3552(m, bs+13443, w, bs+3459)
	a = m.M
	H = x
	I = y
	J = 0
Z:
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if H == 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		goto l
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if I == 0 {
		s = J
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		s = J
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	if by != 0 {
		s = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	s = J
	goto d
aa:
	if t == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
m:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto K
	}
	ap = m.G1
	Fn3552(m, ap+13443, 101, ap+3459)
	a = m.M
	s = 0
	goto d
o:
	if l2 != 1 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	q = N
	goto m
p:
	bE = m.G1
	bF = Fn3650(m, l3, l1+l2<<2, b+64, b+76, l2, aa, bE+13462)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bF < 0 {
		goto aa
	}
	if l2 != 0 {
		q = t
		goto m
	}
	if t != 0 {
		q = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 13462
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 106951
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, L+106331, b+32)
	a = m.M
	goto b
I:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	goto p
x:
	br = 0
	w = 102
	x = br
	y = br
	goto c
L:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto ad
	}
	bO = m.G20
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, au, bP)
	a = m.M
	if bQ == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	av = Fn3555(m, ac)
	a = m.M
	if av == 0 {
		goto x
	}
	f = av
	goto q
y:
	g = 0
	h = bk
	i = bj
	j = bl
	p = bm
	goto a
z:
	bj = n
	bk = 103
	bl = c
	bm = e
	goto y
n:
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto A
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if Y != 0 {
		bj = V
		bk = W
		bl = X
		bm = Y
		goto y
	}
	w = W
	x = V
	y = X
	goto c
B:
	if 1073741823 < ad {
		T = Q
		e = R
		B = S
		goto h
	}
	aE = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		T = Q
		e = R
		B = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	T = Q
	e = R
	B = S
	goto h
N:
	aA = 0
	aB = 102
	P = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if P != 0 {
		goto ae
	}
	aC = 0
	V = aC
	G = f
	W = aB
	X = aA
	Y = aC
	goto n
O:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	az = 0
	ad = ay
	Q = az
	R = f
	S = az
	goto B
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if aD == 0 {
		V = 0
		G = f
		W = aB
		X = aA
		Y = P
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = bU
	Q = -1
	R = P
	S = aD
	goto B
C:
	bf = 0
	bg = 104
	goto Y
g:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto D
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto af
	}
	w = 107
	x = d
	y = c
	goto c
P:
	aK = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aK != 0 {
		n = aK
		C = k
		goto R
	}
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto g
	}
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = Fn3576(m, aL, bZ)
	a = m.M
	if b0 != 0 {
		goto ag
	}
	g = 0
	h = 102
	i = d
	j = c
	p = e
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
	ah = ag
	goto s
Q:
	if aG <= k {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+16+k<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		ah = af
		goto s
	}
	ag = af
	aJ = aI
	goto r
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
af:
	b1 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[160])))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aP == 0 {
		goto ah
	}
	b3 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, q, aO)
	a = m.M
	u = b3
ai:
	U = 107
	if u != 0 {
		goto aj
	}
	g = 0
	h = U
	i = d
	j = c
	p = l
	goto a
ah:
	b4 = m.Env.PyObject_GetAttr(m, q, aO)
	a = m.M
	u = b4
	goto ai
aj:
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[160])))
	b7 = m.Env.PyDict_SetItem(m, l, b6, u)
	a = m.M
	if b7 < 0 {
		g = u
		h = U
		i = d
		j = c
		p = l
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	b8 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[161])))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aT == 0 {
		goto ak
	}
	ca = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, q, aS)
	a = m.M
	v = ca
al:
	if v != 0 {
		goto am
	}
	g = 0
	h = 108
	i = d
	j = c
	p = l
	goto a
ak:
	cb = m.Env.PyObject_GetAttr(m, q, aS)
	a = m.M
	v = cb
	goto al
am:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[161])))
	ce = m.Env.PyDict_SetItem(m, l, cd, v)
	a = m.M
	if ce < 0 {
		g = v
		h = U
		i = d
		j = c
		p = l
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	aW = 0
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[162])))
	ch = m.Env.PyDict_SetItem(m, l, cg, z)
	a = m.M
	if aW <= ch {
		H = d
		I = c
		J = l
		goto Z
	}
	g = aW
	h = U
	i = d
	j = c
	p = l
	goto a
S:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto an
	}
	ck = m.G20
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, a1, cl)
	a = m.M
	if cm == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	a2 = Fn3555(m, ai)
	a = m.M
	if a2 == 0 {
		goto z
	}
	r = a2
	goto t
T:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a4 != 0 {
		o = a4
		goto V
	}
	V = n
	G = r
	W = 103
	X = c
	Y = e
	goto n
G:
	if 1073741823 < al {
		goto H
	}
	bd = al + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	if o == F {
		k = C
		d = n
		c = o
		goto f
	}
	goto k
W:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto ao
	}
	cq = m.G20
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, bc, cr)
	a = m.M
	if cs == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	ak = Fn3555(m, aj)
	a = m.M
	if ak == 0 {
		goto C
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ak)))
	F = ak
	al = ct
	goto G
X:
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	F = E
	al = bb
	goto G
H:
	if o == F {
		k = C
		d = n
		c = o
		goto f
	}
	goto k
	goto k
}
func Fn3702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, S, bj, D, E, T, F, U, bk, bl, V, bm, W, bn, X int32
	var G, bo, u, bp, bq, br, v, Y, Z, w, aa, H, I, ab, bs, ac int32
	var bt, ad, c, bu, ae, bv, bw, bx, by, j, bz, af, ag, ah, bA, bB int32
	var bC, x, ai, aj, ak, al, am, an, ao, ap, k, n, bD, J, y, aq int32
	var d, ar, bE, K, bF, o, as, at, bG, bH, bI, au, f, bJ, bK, L int32
	var N, av, aw, ax, ay, l, p, az, aA, aB, q, aC, aD, aE, aF, aG int32
	var bL, O, bM, r, aH, aI, bN, bO, bP, aJ, g, bQ, bR, P, Q, aK int32
	var aL, aM, aN, h, e, aO, aP, bS, i, aQ, z, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, R, a7, a8, a9, ba int32
	var bb, s, A, bc, bd, B, be, bf, C, bg, bh, t int32
	var bT int64
	_, _, _ = br, bz, bC
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bT = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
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
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 53629
	bz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	af = j + 7696
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto O
	}
	ag = 2
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto Q
	}
	ah = j + 29040
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, j+106331, b)
	a = m.M
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	ak = m.G1
	Fn3552(m, ak+53610, 500, ak+3459)
	a = m.M
	t = 0
b:
	m.G0 = b + 80
	return t
p:
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		t = s
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		t = s
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		t = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = s
	goto b
r:
	bb = m.G1
	Fn3552(m, bb+53610, a9, bb+3459)
	a = m.M
	s = 0
	A = ba
	goto p
s:
	a9 = 503
	ba = c
	goto r
t:
	if am == 0 {
		goto S
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an <= 1073741823 {
		goto T
	}
	d = c
g:
	ar = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[157])))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[165])))
	bF = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bE, K, bF)
	a = m.M
	if o == 0 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		f = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
	f = o
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bK = m.G32
	if bJ == bK {
		goto V
	}
	l = 0
	p = f
	az = b + 68
	aA = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aB = 0
	q = Fn3548(m, p, az, aA, aB)
	a = m.M
	if l == aB {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if q == 0 {
		goto i
	}
	aG = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[157])))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[166])))
	bM = *(*int32)(unsafe.Add(a, uint32(O)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bL, O, bM)
	a = m.M
	if r == 0 {
		goto X
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		g = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
	g = r
w:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bR = m.G32
	if bQ == bR {
		goto Y
	}
	h = g
	e = 0
	aO = b + 68
	aP = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bS = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[167])))
	if i == 0 {
		goto aa
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ + 1
ab:
	z = m.Env.PyObject_Vectorcall(m, h, aO, aP, i)
	a = m.M
	if e == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if z != 0 {
		goto ac
	}
	aX = m.G1
	Fn3552(m, aX+53610, 505, aX+3459)
	a = m.M
z:
	R = 0
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	s = R
	A = d
	goto p
ad:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto s
	}
	am = al
	goto t
c:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
ae:
	bv = m.G26
	if c == bv {
		goto C
	}
	bw = m.G14
	if c == bw {
		goto C
	}
	bx = m.G5
	if c != bx {
		goto ad
	}
C:
	by = m.G26
	am = base.B2i32(c == by)
	goto t
m:
	switch l2 + -1 {
	case 0:
		H = 0
		goto D
	case 1:
		goto af
	default:
		goto L
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
n:
	bk = m.G1
	bl = Fn3650(m, l3, l1+l2<<2, b+64, b+56, l2, D, bk+53629)
	a = m.M
	if bl < 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		G = V
		goto ag
	}
	bm = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < W {
		goto ah
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = W + 1
ah:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	G = X
ag:
	if l2 != 0 {
		c = G
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bo != 0 {
		c = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 53629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 106951
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, u+106331, b+32)
	a = m.M
	goto d
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	goto n
K:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto o
D:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	if H != 0 {
		c = H
		goto c
	}
	bs = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ac {
		goto al
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ac + 1
al:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	c = ad
	goto c
af:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	H = w
	goto D
M:
	af = j + 8377
	goto N
O:
	ag = 1
	goto P
Q:
	ah = j + 106951
	goto R
E:
	if 1073741823 < J {
		d = y
		goto g
	}
	aq = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		d = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = y
	goto g
S:
	ap = 0
	k = m.Env.PySet_New(m, ap)
	a = m.M
	if k == ap {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
	if n == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	if n != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	J = bD
	y = k
	goto E
T:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	J = ao
	y = c
	goto E
i:
	a9 = 504
	ba = d
	goto r
U:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto an
	}
	bG = m.G20
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, at, bH)
	a = m.M
	if bI == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	au = Fn3555(m, K)
	a = m.M
	if au == 0 {
		goto i
	}
	f = au
	goto u
V:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
ao:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
ap:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto F
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	l = N
	p = L
	az = b + 64
	aA = 2
	goto W
G:
	a6 = m.G1
	Fn3552(m, a6+53610, 505, a6+3459)
	a = m.M
	goto z
X:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto aq
	}
	bN = m.G20
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, aI, bO)
	a = m.M
	if bP == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aJ = Fn3555(m, O)
	a = m.M
	if aJ == 0 {
		goto G
	}
	g = aJ
	goto w
Y:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
ar:
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aL + 1
as:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto H
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	h = P
	e = Q
	aO = b + 64
	aP = 2
	goto Z
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto I
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if e == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	a5 = m.G1
	Fn3552(m, a5+53610, 505, a5+3459)
	a = m.M
	goto z
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto J
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		R = d
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 + 1
	R = d
	goto A
}
func Fn3773(m *base.Module) int32 {
	a := m.M
	var ac, b, n, ad, ae, v, f, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, w, o, av, aw, x, p, ax, ay, y int32
	var z, az, A, q, aA, aB, B, g, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, C, r, aQ, aR, D, i, aS, aT, aU, aV int32
	var aW, E, s, aX, aY, F, G, aZ, H, j, a0, a1, a2, a3, a4, I int32
	var k, a5, a6, a7, a8, a9, J, c, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, K int32
	var t, bx, by, L, l, bz, bA, bB, N, d, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var O, u, bY, bZ, P, h, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, Q, e, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, R, S, cx, T, U, cy, V int32
	var W, cz, X, Y, cA, Z, cB, cC, aa, ab int32
	var cD, cE, cF int64
	ac = m.G0
	b = ac - 112
	m.G0 = b
	n = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170]))) = v
	if v == 0 {
		goto a
	}
	f = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	w = m.Env.PyTuple_FromArray(m, b, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187]))) = w
	if w == 0 {
		goto a
	}
	o = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[190]))) = x
	if x == 0 {
		goto a
	}
	p = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[193]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[194]))) = A
	if A == 0 {
		goto a
	}
	q = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[196]))) = B
	if B == 0 {
		goto a
	}
	g = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	C = m.Env.PyTuple_FromArray(m, b, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210]))) = C
	if C == 0 {
		goto a
	}
	r = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[212]))) = D
	if D == 0 {
		goto a
	}
	i = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	E = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217]))) = E
	if E == 0 {
		goto a
	}
	s = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[218]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[219]))) = H
	if H == 0 {
		goto a
	}
	j = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	I = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225]))) = I
	if I == 0 {
		goto a
	}
	k = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	J = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[227]))) = J
	if J == 0 {
		goto a
	}
	c = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	cD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	K = m.Env.PyTuple_FromArray(m, b, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242]))) = K
	if K == 0 {
		goto a
	}
	t = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[245]))) = L
	if L == 0 {
		goto a
	}
	l = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	N = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[247]))) = N
	if N == 0 {
		goto a
	}
	d = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ
	cE = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cE
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bX
	O = m.Env.PyTuple_FromArray(m, b, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248]))) = O
	if O == 0 {
		goto a
	}
	u = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[249]))) = P
	if P == 0 {
		goto a
	}
	h = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
	Q = m.Env.PyTuple_FromArray(m, b, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[251]))) = Q
	if Q == 0 {
		goto a
	}
	e = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co
	cF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cw
	R = m.Env.PyTuple_FromArray(m, b, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252]))) = R
	if R == 0 {
		goto a
	}
	S = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	T = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[253]))) = T
	if T == 0 {
		goto a
	}
	U = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cy
	V = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[255]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cz
	X = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[257]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cA
	Z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[259]))) = Z
	if Z == 0 {
		goto a
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = cB
	cC = m.G1
	aa = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[260]))) = aa
	if aa != 0 {
		ab = 0
		goto b
	}
a:
	ab = -1
b:
	m.G0 = b + 112
	return ab
}
func Fn3913(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, C, D, bt, E, F, c, G, H, bu, I, J, d, K, L, bv int32
	var N, O, e, P, Q, bw, R, S, f, T, U, bx, V, W, g, X int32
	var Y, by, Z, aa, h, ab, ac, bz, ad, ae, i, af, ag, bA, ah, ai int32
	var j, aj, ak, bB, al, am, k, an, ao, bC, ap, aq, l, ar, as, bD int32
	var at, au, n, av, aw, bE, ax, ay, o, az, aA, bF, aB, aC, p, aD int32
	var aE, bG, aF, aG, q, aH, aI, bH, aJ, aK, r, aL, aM, bI, aN, aO int32
	var s, aP, aQ, bJ, aR, aS, t, aT, aU, bK, aV, aW, u, aX, aY, bL int32
	var aZ, a0, v, a1, a2, bM, a3, a4, w, a5, a6, bN, a7, a8, x, a9 int32
	var ba, bO, bb, bc, y, bd, be, bP, bf, bg, z, bh, bi, bQ, bj, bk int32
	var A, bl, bm, bR, bn, bo, B, bp, bq, bS, br, bs int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
	} else {
		bt = m.G5
		*(*int32)(unsafe.Add(a, uint32(bt))) = D + 1
	}
	if b == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
	} else {
		bu = m.G5
		*(*int32)(unsafe.Add(a, uint32(bu))) = H + 1
	}
	if c == 0 {
	} else {
		I = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
	} else {
		bv = m.G5
		*(*int32)(unsafe.Add(a, uint32(bv))) = L + 1
	}
	if d == 0 {
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < N {
		} else {
			O = N + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = O
			if O != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
	} else {
		bw = m.G5
		*(*int32)(unsafe.Add(a, uint32(bw))) = Q + 1
	}
	if e == 0 {
	} else {
		R = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = S
			if S != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
	} else {
		bx = m.G5
		*(*int32)(unsafe.Add(a, uint32(bx))) = U + 1
	}
	if f == 0 {
	} else {
		V = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < V {
		} else {
			W = V + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = W
			if W != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
	} else {
		by = m.G5
		*(*int32)(unsafe.Add(a, uint32(by))) = Y + 1
	}
	if g == 0 {
	} else {
		Z = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < Z {
		} else {
			aa = Z + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = aa
			if aa != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
	} else {
		bz = m.G5
		*(*int32)(unsafe.Add(a, uint32(bz))) = ac + 1
	}
	if h == 0 {
	} else {
		ad = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < ad {
		} else {
			ae = ad + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = ae
			if ae != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
	} else {
		bA = m.G5
		*(*int32)(unsafe.Add(a, uint32(bA))) = ag + 1
	}
	if i == 0 {
	} else {
		ah = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ah {
		} else {
			ai = ah + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = ai
			if ai != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
	} else {
		bB = m.G5
		*(*int32)(unsafe.Add(a, uint32(bB))) = ak + 1
	}
	if j == 0 {
	} else {
		al = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < al {
		} else {
			am = al + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = am
			if am != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
	} else {
		bC = m.G5
		*(*int32)(unsafe.Add(a, uint32(bC))) = ao + 1
	}
	if k == 0 {
	} else {
		ap = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < ap {
		} else {
			aq = ap + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = aq
			if aq != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
	} else {
		bD = m.G5
		*(*int32)(unsafe.Add(a, uint32(bD))) = as + 1
	}
	if l == 0 {
	} else {
		at = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < at {
		} else {
			au = at + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = au
			if au != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
	} else {
		bE = m.G5
		*(*int32)(unsafe.Add(a, uint32(bE))) = aw + 1
	}
	if n == 0 {
	} else {
		ax = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ax {
		} else {
			ay = ax + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = ay
			if ay != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
	} else {
		bF = m.G5
		*(*int32)(unsafe.Add(a, uint32(bF))) = aA + 1
	}
	if o == 0 {
	} else {
		aB = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aB {
		} else {
			aC = aB + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aC
			if aC != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
	} else {
		bG = m.G5
		*(*int32)(unsafe.Add(a, uint32(bG))) = aE + 1
	}
	if p == 0 {
	} else {
		aF = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aF {
		} else {
			aG = aF + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aG
			if aG != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
	} else {
		bH = m.G5
		*(*int32)(unsafe.Add(a, uint32(bH))) = aI + 1
	}
	if q == 0 {
	} else {
		aJ = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aJ {
		} else {
			aK = aJ + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aK
			if aK != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
	} else {
		bI = m.G5
		*(*int32)(unsafe.Add(a, uint32(bI))) = aM + 1
	}
	if r == 0 {
	} else {
		aN = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aN {
		} else {
			aO = aN + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aO
			if aO != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
	} else {
		bJ = m.G5
		*(*int32)(unsafe.Add(a, uint32(bJ))) = aQ + 1
	}
	if s == 0 {
	} else {
		aR = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < aR {
		} else {
			aS = aR + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = aS
			if aS != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
	} else {
		bK = m.G5
		*(*int32)(unsafe.Add(a, uint32(bK))) = aU + 1
	}
	if t == 0 {
	} else {
		aV = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < aV {
		} else {
			aW = aV + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = aW
			if aW != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
	} else {
		bL = m.G5
		*(*int32)(unsafe.Add(a, uint32(bL))) = aY + 1
	}
	if u == 0 {
	} else {
		aZ = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < aZ {
		} else {
			a0 = aZ + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = a0
			if a0 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
	} else {
		bM = m.G5
		*(*int32)(unsafe.Add(a, uint32(bM))) = a2 + 1
	}
	if v == 0 {
	} else {
		a3 = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < a3 {
		} else {
			a4 = a3 + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = a4
			if a4 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
	} else {
		bN = m.G5
		*(*int32)(unsafe.Add(a, uint32(bN))) = a6 + 1
	}
	if w == 0 {
	} else {
		a7 = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < a7 {
		} else {
			a8 = a7 + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = a8
			if a8 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, w)
				a = m.M
			}
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
	} else {
		bO = m.G5
		*(*int32)(unsafe.Add(a, uint32(bO))) = ba + 1
	}
	if x == 0 {
	} else {
		bb = *(*int32)(unsafe.Add(a, uint32(x)))
		if 1073741823 < bb {
		} else {
			bc = bb + -1
			*(*int32)(unsafe.Add(a, uint32(x))) = bc
			if bc != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, x)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
	} else {
		bP = m.G5
		*(*int32)(unsafe.Add(a, uint32(bP))) = be + 1
	}
	if y == 0 {
	} else {
		bf = *(*int32)(unsafe.Add(a, uint32(y)))
		if 1073741823 < bf {
		} else {
			bg = bf + -1
			*(*int32)(unsafe.Add(a, uint32(y))) = bg
			if bg != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, y)
				a = m.M
			}
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bi {
	} else {
		bQ = m.G5
		*(*int32)(unsafe.Add(a, uint32(bQ))) = bi + 1
	}
	if z == 0 {
	} else {
		bj = *(*int32)(unsafe.Add(a, uint32(z)))
		if 1073741823 < bj {
		} else {
			bk = bj + -1
			*(*int32)(unsafe.Add(a, uint32(z))) = bk
			if bk != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, z)
				a = m.M
			}
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
	} else {
		bR = m.G5
		*(*int32)(unsafe.Add(a, uint32(bR))) = bm + 1
	}
	if A == 0 {
	} else {
		bn = *(*int32)(unsafe.Add(a, uint32(A)))
		if 1073741823 < bn {
		} else {
			bo = bn + -1
			*(*int32)(unsafe.Add(a, uint32(A))) = bo
			if bo != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, A)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
	} else {
		bS = m.G5
		*(*int32)(unsafe.Add(a, uint32(bS))) = bq + 1
	}
	if B == 0 {
	} else {
		br = *(*int32)(unsafe.Add(a, uint32(B)))
		if 1073741823 < br {
		} else {
			bs = br + -1
			*(*int32)(unsafe.Add(a, uint32(B))) = bs
			if bs != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, B)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, W, a1, t, X, E, Y, F, Z, a2, a3, G, aa, H, ab int32
	var u, a4, a5, a6, a7, a8, ac, I, J, ad, a9, ae, af, K, h, i int32
	var ba, bb, bc, bd, ag, ah, v, L, be, N, bf, k, ai, aj, bg, bh int32
	var bi, ak, g, al, am, an, ao, ap, aq, bj, ar, bk, as, bl, bm, d int32
	var at, bn, au, bo, av, bp, bq, c, l, br, aw, bs, bt, bu, O, bv int32
	var bw, ax, bx, by, ay, bz, w, P, az, aA, aB, aC, n, bA, aD, Q int32
	var R, S, bB, bC, T, aE, bD, U, bE, bF, aF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, aG, bO, bP, aH, bQ, bR, bS, bT, bU, bV, aI, bW, bX int32
	var bY, bZ, b0, b1, aJ, V, b2, b3, j, aK, e, aL, aM, aN, aO, o int32
	var aP, x, y, aQ, f, z, aR, aS, A, aT, aU, p, B, b4, b5, b6 int32
	var C, aV, aW, D, aX, aY, aZ, q int32
	var b7 int64
	var b8, b9, r, s float64
	_, _ = a6, b6
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	W = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	b7 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	if l3 == 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto f
	}
	if t == 0 {
		goto p
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 91595
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29040
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, u+106331, b)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	aZ = m.G1
	Fn4343(m, aZ+91274, 172, aZ+2051)
	a = m.M
	q = 0
h:
	m.G0 = b + 80
	return q
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 91595
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29040
	b4 = m.G16
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, B+106331, b+32)
	a = m.M
	goto f
B:
	p = h + 2
	goto e
C:
	p = h + 3
	goto e
i:
	ah = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	be = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[263])))
	N = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[264])))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, be, N, bf)
	a = m.M
	if k == 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		g = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
	g = k
r:
	al = m.Env.PyObject_IsInstance(m, v, g)
	a = m.M
	if al == -1 {
		aP = g
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if al != 0 {
		goto E
	}
	ao = m.G14
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		f = ao
		goto d
	}
	aq = m.G14
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	f = aq
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		q = f
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		q = f
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		q = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = f
	goto h
u:
	ac = (2 - l2) & 3
	if ac == 0 {
		K = l2
		goto F
	}
	I = l2
	J = b + 72 + l2<<2
	ad = ac
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a9 == 0 {
		p = I
		goto e
	}
	ae = I + 1
	af = ad + -1
	if af != 0 {
		I = ae
		J = J + 4
		ad = af
		goto G
	}
	K = ae
F:
	if uint32(l2+1) < 3 {
		goto i
	}
	h = K
	i = b + 72 + K<<2
H:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if ba == 0 {
		p = h
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bb != 0 {
		goto I
	}
	p = h + 1
	goto e
y:
	a7 = m.G1
	a8 = Fn4449(m, l3, X, b+56, b+72, l2, t, a7+91595)
	a = m.M
	if a8 < 0 {
		goto f
	}
	goto u
p:
	if l2 != 2 {
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto i
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a2 = m.G1
	a3 = Fn4449(m, l3, X, b+56, b+72, l2, t, a2+91595)
	a = m.M
	if a3 < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto u
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto q
I:
	bc = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bc == 0 {
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bd == 0 {
		goto C
	}
	ag = h + 4
	if ag != 2 {
		h = ag
		i = i + 16
		goto H
	}
	goto i
j:
	Fn4322(m, x)
	a = m.M
	Fn4322(m, y)
	a = m.M
	aQ = m.G1
	Fn4343(m, aQ+91274, 173, aQ+2051)
	a = m.M
	f = 0
	goto d
s:
	x = aP
	y = 0
	goto j
v:
	aP = 0
	goto s
D:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto N
	}
	bg = m.G20
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, aj, bh)
	a = m.M
	if bi == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ak = Fn4346(m, N)
	a = m.M
	if ak == 0 {
		goto v
	}
	g = ak
	goto r
E:
	bj = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[265])))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if as == 0 {
		goto O
	}
	bl = m.T0[as].(func(*base.Module, int32, int32) int32)(m, v, ar)
	a = m.M
	d = bl
P:
	at = 0
	if d != 0 {
		goto Q
	}
	x = 0
	y = at
	goto j
O:
	bm = m.Env.PyObject_GetAttr(m, v, ar)
	a = m.M
	d = bm
	goto P
Q:
	bn = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[265])))
	bo = *(*int32)(unsafe.Add(a, uint32(L)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if av == 0 {
		goto R
	}
	bp = m.T0[av].(func(*base.Module, int32, int32) int32)(m, L, au)
	a = m.M
	c = bp
S:
	if c == 0 {
		x = d
		y = at
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G25
	if l != br {
		goto T
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = m.G25
	if aw != bs {
		goto U
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b9 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bt = m.G26
	if base.F64_ne(b9, b8) != 0 {
		goto b
	}
	e = bt
a:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	if o == 1073741823 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		f = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	goto d
R:
	bq = m.Env.PyObject_GetAttr(m, L, au)
	a = m.M
	c = bq
	goto S
m:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aK + 1
	e = j
	goto a
n:
	b3 = m.G14
	j = b3
	goto m
o:
	b2 = m.G26
	if V == 0 {
		j = b2
		goto m
	}
	goto n
c:
	aJ = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aJ != 0 {
		e = aJ
		goto a
	}
	x = d
	y = c
	goto j
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = b0 - b1
	goto o
W:
	bH = m.G33
	if l != bH {
		goto X
	}
	bI = m.G26
	if d == c {
		e = bI
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G33
	if bJ != bK {
		goto c
	}
	bL = m.G14
	bM = m.G26
	bN = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bN != 0 {
		goto Y
	}
	aG = bL
Z:
	e = aG
	goto a
b:
	bG = m.G14
	e = bG
	goto a
T:
	bx = m.G27
	if l != bx {
		goto W
	}
	by = m.G26
	if d == c {
		e = by
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = m.G27
	if ay != bz {
		goto aa
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != P {
		goto ab
	}
	n = int32(uint32(w) >> 3)
ac:
	bA = m.G26
	if n == 0 {
		j = bA
		goto m
	}
	if n == 1 {
		goto V
	}
	aD = n<<2 + 8
	Q = d + aD
	R = n
	S = c + aD
ad:
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	bC = *(*int32)(unsafe.Add(a, uint32(S)))
	T = bB - bC
	if uint32(R) < 2 {
		V = T
		goto o
	}
	aE = -4
	if T == 0 {
		Q = Q + aE
		R = R + -1
		S = S + aE
		goto ad
	}
	V = T
	goto o
U:
	bu = m.G27
	if aw != bu {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(O) {
		goto ae
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = m.G26
	if base.F64_ne(r, base.F64_convert_i32_s(bv*(1-O&3))) != 0 {
		goto b
	}
	e = bw
	goto a
ae:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(r)<<1) {
		goto b
	}
	ax = O & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto af
	}
	if 1 < uint32(ax) {
		goto b
	}
	if base.F64_lt(r, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
af:
	if ax == 0 {
		goto b
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aa:
	bD = m.G25
	if ay != bD {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(U) {
		goto ag
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = m.G26
	if base.F64_ne(s, base.F64_convert_i32_s(bE*(1-U&3))) != 0 {
		goto b
	}
	e = bF
	goto a
ab:
	az = 3
	aA = w & az
	if aA != P&az {
		goto n
	}
	aB = 3
	aC = int32(uint32(w) >> (uint(aB) % 32))
	if base.B2i32(aC-int32(uint32(P)>>(uint(aB)%32)) != 0)&base.B2i32(aA != 1) != 0 {
		goto n
	}
	n = aC
	goto ac
ag:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(s)<<1) {
		goto b
	}
	aF = U & 3
	if base.F64_ge(s, float64(0)) == 0 {
		goto ah
	}
	if 1 < uint32(aF) {
		goto b
	}
	if base.F64_lt(s, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ah:
	if aF == 0 {
		goto b
	}
	if base.F64_gt(s, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
X:
	bO = m.G42
	if l != bO {
		goto ai
	}
	bP = m.G26
	if d == c {
		e = bP
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G42
	if aH != bQ {
		goto aj
	}
	bR = Fn4472(m, d, c)
	a = m.M
	e = bR
	goto a
Y:
	aG = bM
	goto Z
ai:
	bU = m.G38
	if l != bU {
		goto c
	}
	bV = m.G26
	if d == c {
		e = bV
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G38
	if aI != bW {
		goto ak
	}
	bX = Fn4474(m, d, c)
	a = m.M
	e = bX
	goto a
aj:
	bS = m.G38
	if aH != bS {
		goto c
	}
	bT = Fn4473(m, d, c)
	a = m.M
	e = bT
	goto a
ak:
	bY = m.G42
	if aI != bY {
		goto c
	}
	bZ = Fn4475(m, d, c)
	a = m.M
	e = bZ
	goto a
}
func Fn5031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, be, b, c, bf, bg, bh, W, bi, X, I, bj, Y, bk, bl, d int32
	var bm, Z, aa, ab, bn, bo, ac, ad, J, ae, af, ag, bp, i, ah, ai int32
	var bq, br, o, aj, ak, al, am, an, bs, z, ao, ap, aq, A, j, ar int32
	var bt, bu, bv, p, as, at, bw, au, q, av, e, K, bx, aw, ax, L int32
	var ay, r, az, N, by, bz, aA, bA, aB, aC, bB, bC, aD, aE, aF, bD int32
	var B, aG, aH, bE, bF, O, aI, aJ, aK, aL, bG, bH, aM, s, t, u int32
	var k, aN, bI, bJ, bK, v, aO, aP, aQ, aR, aS, P, aT, aU, bL, bM int32
	var bN, bO, bP, C, aV, aW, w, x, aX, aY, y, aZ, a0, D, a1, a2 int32
	var a3, a4, a5, a6, l, E, F, bQ, bR, G, a7, a8, a9, ba, bb, bc int32
	var Q, H, R, S, T, bS, U, bT, bU, bV, f, g, h, bW, bX, bY int32
	var bd int32
	var V int64
	_ = bR
	n = 0
	be = m.G0
	b = be - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bf {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
		bd = n
	}
I:
	m.G0 = b + 32
	return bd
b:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bd = bY
	goto I
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	goto b
a:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if bW == 0 {
		goto d
	}
	Fn4949(m, 0)
	a = m.M
	bX = m.G1
	Fn4659(m, bX+24289, g, h)
	a = m.M
	goto d
e:
	Fn4924(m, H, S, T, R)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4616(m, bS)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	bT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn4616(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4616(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	bV = m.G1
	f = H
	g = 1240
	h = bV + 1823
	goto a
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	D = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ
	if D == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	if y == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	if x == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F == 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if bQ == l {
		goto s
	}
	bR = m.Env.PyException_SetTraceback(m, F, l)
	a = m.M
s:
	G = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = F
	if G == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	if E == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	f = w
	g = aX
	h = aY
	goto a
t:
	Fn4920(m, q, b+24, b+20, b+16)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aN + 1
J:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	v = m.Env.PyObject_VectorcallMethod(m, bK, b+8, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if v == 0 {
		H = q
		R = s
		S = t
		T = u
		goto e
	}
	aQ = Fn4994(m, l0, v, b+28)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	if aQ == 1 {
		goto K
	}
	if aQ != 0 {
		H = q
		R = s
		S = t
		T = u
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bL = m.G1
	w = q
	x = s
	aX = 1238
	aY = bL + 1823
	y = t
	aZ = u
	goto r
c:
	aM = 0
	s = aM
	t = aM
	u = K
	goto t
L:
	aL = m.G1
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, aL+67988)
	a = m.M
	f = l1
	g = W
	h = aL + 1823
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	goto d
M:
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	aK = A
	goto x
H:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	bF = m.G1
	if l2 != 0 {
		aK = bE
		goto x
	}
	f = l1
	g = 1240
	h = bF + 1823
	goto a
N:
	aD = Fn4994(m, l0, p, b+28)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	bD = m.G1
	if aD == 1 {
		goto O
	}
	if aD == 0 {
		goto M
	}
	f = l1
	g = au
	h = bD + 1823
	goto a
G:
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = V
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = V
	aB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bA
	if l2 == 0 {
		H = l1
		R = aB
		S = aA
		T = aC
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = l1
	x = aB
	aX = bC
	aY = bB
	y = aA
	aZ = aC
	goto r
l:
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(q)+92))
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = K
	if e == K {
		goto P
	}
	bx = m.G5
	if e != bx {
		goto Q
	}
P:
	if e == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ar + 1
R:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	p = m.Env.PyObject_VectorcallMethod(m, bv, b+8, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto A
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bw = m.G1
	au = 1240
	if p != 0 {
		goto N
	}
	f = l1
	g = au
	h = bw + 1823
	goto a
F:
	if l2 == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aq {
		A = l2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq + 1
	A = l2
	goto m
E:
	bg = m.G5
	if l2 == bg {
		goto S
	}
	bh = m.G1
	W = 1234
	if l2 != 0 {
		goto L
	}
	f = l1
	g = W
	h = bh + 1823
	goto a
S:
	bi = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[266])))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if Y == 0 {
		goto T
	}
	bk = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, I, X)
	a = m.M
	d = bk
U:
	bm = m.G1
	Z = 1236
	if d != 0 {
		goto V
	}
	f = l1
	g = Z
	h = bm + 1823
	goto a
T:
	bl = m.Env.PyObject_GetAttr(m, I, X)
	a = m.M
	d = bl
	goto U
V:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
W:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	ac = m.Env.PyObject_VectorcallMethod(m, bo, b+8, int32(-2147483647), ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto n
	}
	J = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		af = J
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto n
	}
	af = ae
X:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bp = m.G1
	if ac == 0 {
		f = l1
		g = Z
		h = bp + 1823
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
Y:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	o = m.Env.PyObject_VectorcallMethod(m, br, b+8, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto B
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if o == 0 {
		goto l
	}
	al = Fn4994(m, l0, o, b+28)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto C
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if al == 1 {
		goto Z
	}
	if al != 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = bs
	goto m
Z:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto b
Q:
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
aa:
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r != 0 {
		goto ab
	}
	N = 0
D:
	s = N
	t = L
	u = e
	goto t
ab:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		N = r
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = az + 1
	N = r
	goto D
O:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bM
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1238
	bN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bO
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bP + 1823
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto b
}
func Fn6920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bm, b, G, H, I, U, J, V, K, bn, bo, W, bp, r, X int32
	var Y, bq, L, br, N, bs, bt, bu, bv, s, bw, bx, by, Z, t, bz int32
	var bA, bB, aa, ab, bC, ac, bD, O, bE, ad, bF, bG, c, ae, bH, P int32
	var bI, j, af, ag, bJ, bK, bL, ah, e, bM, bN, Q, R, ai, aj, ak int32
	var al, h, f, am, an, bO, g, ao, d, ap, aq, ar, as, at, au, av int32
	var aw, ax, bP, bQ, ay, u, az, bR, aA, bS, bT, bU, S, v, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, k, l, n, o int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, p, aX, i, w, aY, aZ, x, a0 int32
	var a1, y, a2, a3, z, a4, a5, A, a6, a7, a8, a9, bV, bW, bX, bY int32
	var bZ, B, ba, bb, C, bc, bd, D, be, bf, E, bg, bh, F, bi, bj int32
	var bk, q int32
	var bl, b0, b1, b2 int64
	_, _, _, _ = bv, by, bB, bZ
	T = 0
	bm = m.G0
	b = bm - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bl
	G = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	if l3 == T {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s + 62197
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s + 29040
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, s+106331, b+16)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if C == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if D == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if E == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if F == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bk = m.G1
	Fn6255(m, bk+62161, 2499, bk+2714)
	a = m.M
	q = 0
c:
	m.G0 = b + 160
	return q
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aa != 0 {
		goto I
	}
	a8 = b + 96 | 8
J:
	a9 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(a8)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9 + 62197
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, a9+96443, b+48)
	a = m.M
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t + 62197
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t + 29040
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, t+106331, b+64)
	a = m.M
	goto a
r:
	if l2 != 2 {
		goto H
	}
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 62197
	bs = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, N+96443, b)
	a = m.M
	goto a
s:
	K = 0
	bn = m.G1
	bo = Fn6687(m, l3, l1+l2<<2, b+96, K, b+128, l2, H, bn+62197, K)
	a = m.M
	if bo < K {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if W != 0 {
		Y = W
		goto K
	}
	bp = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[274])))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	Y = r
K:
	if 2 <= uint32(l2) {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if bq == 0 {
		Z = l2
		goto u
	}
	L = l2 + 1
	if L == 2 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+128+L<<2)))
	if br != 0 {
		goto j
	}
	Z = L
	goto u
t:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	goto s
G:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	goto t
I:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ab == 0 {
		a8 = b + 96 | 12
		goto J
	}
	bC = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[275])))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ad == 0 {
		goto O
	}
	bF = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, O, ac)
	a = m.M
	c = bF
P:
	if c != 0 {
		goto Q
	}
	p = 2507
d:
	aX = m.G1
	Fn6255(m, aX+62161, p, aX+2714)
	a = m.M
	i = 0
v:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if x == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if z == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if A == 0 {
		q = i
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		q = i
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		q = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = i
	goto c
O:
	bG = m.Env.PyObject_GetAttr(m, O, ac)
	a = m.M
	c = bG
	goto P
Q:
	ae = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[276])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[277])))
	bI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bH, P, bI)
	a = m.M
	if j == 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		e = j
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = af + 1
	e = j
w:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bN = m.G32
	if bM == bN {
		goto S
	}
	h = e
	f = 0
	am = b + 96 | 4
	an = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	bO = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[278])))
	if g == 0 {
		aw = h
		ax = f
		goto U
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
V:
	d = m.Env.PyObject_Vectorcall(m, h, am, an, g)
	a = m.M
	if f == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto x
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto y
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if d != 0 {
		goto W
	}
	av = 0
	aw = av
	ax = av
U:
	aM = 2508
	aN = aw
	aO = ax
X:
	k = aM
	l = aN
	n = 0
	o = aO
Y:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if n == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if o == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if l == 0 {
		p = k
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		p = k
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		p = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = k
	goto d
A:
	aL = 0
	aM = 2508
	aN = aL
	aO = aL
	goto X
R:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto Z
	}
	bJ = m.G20
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, ag, bK)
	a = m.M
	if bL == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ah = Fn6258(m, P)
	a = m.M
	if ah == 0 {
		goto A
	}
	e = ah
	goto w
S:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto B
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	h = Q
	f = R
	am = b + 96
	an = 2
	goto T
W:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G11
	if bP != bQ {
		goto ac
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay <= u {
		goto C
	}
	if u <= ay>>1 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 1
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bR+u<<2))) = d
e:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto D
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto E
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		i = aH
		goto v
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	i = aJ
	goto v
F:
	k = 2507
	l = 0
	n = d
	o = aK
	goto Y
ac:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	S = 0
	v = m.Env.PyObject_VectorcallMethod(m, bU, b+96, int32(-2147483646), S)
	a = m.M
	if v == S {
		aK = S
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
C:
	aA = 0
	bS = m.Env.PyList_Append(m, c, d)
	a = m.M
	if aA <= bS {
		goto e
	}
	aK = aA
	goto F
}
func Fn6955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, bv, b, O, P, Q, ai, R, aj, S, ak, T, al, U, am, V int32
	var bw, bx, an, by, ao, bz, ap, u, aq, bA, ar, bB, as, v, at, bC int32
	var au, bD, av, w, bE, W, bF, X, x, aw, ax, y, ay, az, aA, z int32
	var aB, Y, Z, aa, ab, aC, ac, aD, bG, aE, bH, aF, ad, bI, aG, bJ int32
	var aH, ae, bK, aI, bL, aJ, p, bM, aK, aL, bN, bO, bP, g, h, i int32
	var aM, A, af, ag, aN, bQ, aO, aP, j, bR, bS, aQ, aR, aS, aT, aU int32
	var c, aV, aW, aX, aY, aZ, B, d, a0, bT, bU, bV, a1, bW, bX, bY int32
	var q, a2, bZ, b0, b1, b2, e, r, s, a3, a4, l, n, a5, k, f int32
	var a6, a7, C, a8, a9, D, ba, bb, E, bc, bd, F, be, bf, G, bg int32
	var bh, bi, H, b3, b4, b5, I, bj, bk, J, bl, bm, K, bn, bo, L int32
	var bp, bq, N, br, bs, bt, t int32
	var bu, b6, b7, b8, ah int64
	_, _, _, _ = bM, bP, bR, b5
	o = 0
	bv = m.G0
	b = bv - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	O = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	if l3 == o {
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
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 62448
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29040
	bM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto E
	}
	aK = p + 7696
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	if l2 < 2 {
		goto G
	}
	aL = 5
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, p+106331, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if J == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if N == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	bt = m.G1
	Fn6255(m, bt+62337, 3382, bt+2714)
	a = m.M
	t = 0
d:
	m.G0 = b + 128
	return t
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 62448
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 29040
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, H+106331, b+32)
	a = m.M
	goto f
b:
	aM = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[283])))
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[284])))
	if aN < 1 {
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bQ != 28 {
		goto x
	}
	aO = m.G1
	aP = aN + -1
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[284]))) = aP
	j = *(*int32)(unsafe.Add(a, uint32(aO+958820+aP<<2)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(j))) = ah
	bR = m.Env.PyObject_Init(m, j, A)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	c = j
I:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	aV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aV {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aV + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	aW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aW {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aW + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aX + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aY + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ + 1
N:
	B = 3389
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		l = c
		n = B
		goto a
	}
	a0 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[285])))
	bU = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[286])))
	bV = m.Env.PyDict_SetItem(m, d, bT, bU)
	a = m.M
	if bV < 0 {
		goto k
	}
	a1 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[288])))
	bX = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[286])))
	bY = m.Env.PyDict_SetItem(m, d, bW, bX)
	a = m.M
	if bY < 0 {
		goto k
	}
	q = m.G1
	a2 = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[289])))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[290])))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[276])))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[291])))
	e = Fn6233(m, q+817960, a2, bZ, c, b0, b1, b2)
	a = m.M
	if e == a2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	if r == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= s {
		k = c
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
	if s == 1073741823 {
		k = c
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		k = c
		f = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = c
	f = e
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		t = f
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bg {
		t = f
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bh
	if bh != 0 {
		t = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = f
	goto d
q:
	X = 0
	switch l2 + -2 {
	case 0:
		Y = X
		Z = o
		aa = X
		goto z
	case 1:
		az = o
		aA = X
		goto A
	case 2:
		ax = o
		goto B
	case 3:
		goto O
	default:
		goto D
	}
r:
	V = 0
	bw = m.G1
	bx = Fn6687(m, l3, l1+l2<<2, b+64, V, b+96, l2, P, bw+62448, V)
	a = m.M
	if bx < V {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an != 0 {
		u = an
		goto P
	}
	by = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ao {
		goto Q
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ao + 1
Q:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	u = ap
P:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq != 0 {
		v = aq
		goto R
	}
	bA = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ar {
		goto S
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ar + 1
S:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	v = as
R:
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at != 0 {
		w = at
		goto T
	}
	bC = m.G26
	au = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < au {
		goto U
	}
	bD = m.G26
	*(*int32)(unsafe.Add(a, uint32(bD))) = au + 1
U:
	av = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	w = av
T:
	if 1 < uint32(l2) {
		g = v
		h = w
		i = u
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bE == 0 {
		bi = l2
		goto w
	}
	W = l2 + 1
	if W == 2 {
		g = v
		h = w
		i = u
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+96+W<<2)))
	if bF == 0 {
		bi = W
		goto w
	}
	g = v
	h = w
	i = u
	goto b
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	goto r
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	goto s
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto u
C:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	goto v
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	if aa != 0 {
		ad = aa
		goto ac
	}
	bG = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aE {
		goto ad
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aE + 1
ad:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	ad = aF
ac:
	if Y != 0 {
		ae = Y
		goto ae
	}
	bI = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aG {
		goto af
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aG + 1
af:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	ae = aH
ae:
	if Z != 0 {
		g = ae
		h = Z
		i = ad
		goto b
	}
	bK = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aI {
		goto ag
	}
	bL = m.G26
	*(*int32)(unsafe.Add(a, uint32(bL))) = aI + 1
ag:
	aJ = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	g = ae
	h = aJ
	i = ad
	goto b
A:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aB + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	Y = aA
	Z = az
	aa = z
	goto z
B:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	az = ax
	aA = y
	goto A
O:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	ax = x
	goto B
E:
	aK = p + 8377
	goto F
G:
	aL = 2
	goto H
a:
	a5 = m.G1
	Fn6255(m, a5+62337, n, a5+2714)
	a = m.M
	k = l
	f = 0
	goto e
x:
	bS = *(*int32)(unsafe.Add(a, uint32(A)+152))
	aQ = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	if aQ != 0 {
		c = aQ
		goto I
	}
	aR = 3382
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		l = aS
		n = aR
		goto a
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	l = aU
	n = aR
	goto a
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		l = c
		n = B
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		l = c
		n = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = c
	n = B
	goto a
}
func Fn7116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bd, b, D, E, F, N, be, bf, O, bg, P, bh, Q, R, S int32
	var bi, T, bj, U, V, W, bk, X, bl, Y, Z, bm, aa, ab, bn, bo int32
	var bp, bq, br, G, bs, bt, bu, bv, q, bw, bx, by, r, bz, bA, bB int32
	var s, ac, ad, t, ae, af, u, ag, ah, v, ai, aj, w, ak, al, am int32
	var e, bC, bD, bE, H, an, ao, ap, x, I, bF, bG, bH, aq, ar, bI int32
	var bJ, c, as, at, au, av, aw, bK, J, bL, o, ax, ay, bM, bN, bO int32
	var az, d, bP, aA, bQ, aB, bR, bS, f, aC, aD, bT, g, aE, bU, bV int32
	var y, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, i int32
	var j, k, aT, K, aU, aV, aW, aX, aY, aZ, a0, h, a1, bW, l, n int32
	var a2, a3, z, a4, a5, A, a6, a7, B, a8, a9, C, ba, bb, p int32
	var bc, bX, bY, bZ int64
	_, _, _, _ = br, bv, by, bB
	L = 0
	bd = m.G0
	b = bd - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	D = m.G1
	bX = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	if l3 == L {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 106951
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, q+106331, b+16)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	am = m.G1
	Fn7008(m, am+82593, 87, am+808)
	a = m.M
	p = 0
d:
	m.G0 = b + 160
	return p
E:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto F
	}
	bC = m.G1
	bD = m.G6
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+52997)
	a = m.M
	h = 134
a:
	a1 = m.G1
	Fn7008(m, a1+82593, h, a1+808)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	l = 0
	n = bW
q:
	if n == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		p = l
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		p = l
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		p = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = l
	goto d
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 106951
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, r+106331, b+48)
	a = m.M
	goto b
o:
	if l2 != 1 {
		goto D
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 86808
	bs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, G+96443, b)
	a = m.M
	goto b
p:
	be = m.G1
	bf = Fn7109(m, l3, l1+l2<<2, b+128, b+96, l2, E, be+86808)
	a = m.M
	if bf < 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		R = O
		goto H
	}
	bg = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < P {
		goto I
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = P + 1
I:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = Q
H:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S != 0 {
		V = S
		goto J
	}
	bi = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < T {
		goto K
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	V = U
J:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W != 0 {
		Z = W
		goto L
	}
	bk = m.G26
	X = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < X {
		goto M
	}
	bl = m.G26
	*(*int32)(unsafe.Add(a, uint32(bl))) = X + 1
M:
	Y = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = Y
L:
	if l2 != 0 {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bm == 0 {
		goto G
	}
N:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa != 0 {
		goto E
	}
	ab = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, ab+96443, b+80)
	a = m.M
	goto b
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto p
F:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ao = b + 132
	ap = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[296])))
	I = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[297])))
	if I != bF {
		goto Q
	}
	aq = 24
R:
	ar = *(*int32)(unsafe.Add(a, uint32(x+aq)))
	if ar == 0 {
		goto r
	}
	bI = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, ao, -2147483646, 0)
	a = m.M
	c = bI
S:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	au = 134
	if c == 0 {
		h = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
T:
	aw = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[298])))
	J = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[299])))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bK, J, bL)
	a = m.M
	if o == 0 {
		goto U
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		d = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ax + 1
	d = o
t:
	bP = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[300])))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aB == 0 {
		goto V
	}
	bR = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	f = bR
W:
	if f != 0 {
		goto X
	}
	i = 135
	j = 0
	k = d
u:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto m
	}
	K = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		aV = K
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU
Y:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if k == 0 {
		h = i
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		h = i
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		h = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = i
	goto a
r:
	bJ = m.Env.PyObject_VectorcallDict(m, x, ao, int32(-2147483646), int32(0))
	a = m.M
	c = bJ
	goto S
Q:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if bG&8 == 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)+28))
	aq = bH
	goto R
v:
	aS = 0
	i = 135
	j = aS
	k = aS
	goto u
U:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto Z
	}
	bM = m.G20
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, ay, bN)
	a = m.M
	if bO == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	az = Fn7011(m, J)
	a = m.M
	if az == 0 {
		goto v
	}
	d = az
	goto t
V:
	bS = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	f = bS
	goto W
X:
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
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	bT = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[301])))
	if g == 0 {
		goto aa
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aE + 1
ab:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[302])))
	y = m.Env.PyObject_VectorcallMethod(m, bV, b+128, int32(-2147483647), g)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if y == 0 {
		h = au
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		l = aP
		n = H
		goto q
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	l = aR
	n = H
	goto q
aa:
	i = 134
	j = f
	k = 0
	goto u
}
func Fn7122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bd, b, D, E, F, N, be, bf, O, bg, P, bh, Q, R, S int32
	var bi, T, bj, U, V, W, bk, X, bl, Y, Z, bm, aa, ab, bn, bo int32
	var bp, bq, br, G, bs, bt, bu, bv, q, bw, bx, by, r, bz, bA, bB int32
	var s, ac, ad, t, ae, af, u, ag, ah, v, ai, aj, w, ak, al, am int32
	var e, bC, bD, bE, H, an, ao, ap, x, I, bF, bG, bH, aq, ar, bI int32
	var bJ, c, as, at, au, av, aw, bK, J, bL, o, ax, ay, bM, bN, bO int32
	var az, d, bP, aA, bQ, aB, bR, bS, f, aC, aD, bT, g, aE, bU, bV int32
	var y, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, i int32
	var j, k, aT, K, aU, aV, aW, aX, aY, aZ, a0, h, a1, bW, l, n int32
	var a2, a3, z, a4, a5, A, a6, a7, B, a8, a9, C, ba, bb, p int32
	var bc, bX, bY, bZ int64
	_, _, _, _ = br, bv, by, bB
	L = 0
	bd = m.G0
	b = bd - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	D = m.G1
	bX = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	if l3 == L {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 106951
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, q+106331, b+16)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	am = m.G1
	Fn7008(m, am+84545, 179, am+808)
	a = m.M
	p = 0
d:
	m.G0 = b + 160
	return p
E:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto F
	}
	bC = m.G1
	bD = m.G6
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+52997)
	a = m.M
	h = 222
a:
	a1 = m.G1
	Fn7008(m, a1+84545, h, a1+808)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	l = 0
	n = bW
q:
	if n == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		p = l
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		p = l
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		p = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = l
	goto d
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 106951
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, r+106331, b+48)
	a = m.M
	goto b
o:
	if l2 != 1 {
		goto D
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 86808
	bs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, G+96443, b)
	a = m.M
	goto b
p:
	be = m.G1
	bf = Fn7109(m, l3, l1+l2<<2, b+128, b+96, l2, E, be+86808)
	a = m.M
	if bf < 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		R = O
		goto H
	}
	bg = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < P {
		goto I
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = P + 1
I:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = Q
H:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S != 0 {
		V = S
		goto J
	}
	bi = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < T {
		goto K
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	V = U
J:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W != 0 {
		Z = W
		goto L
	}
	bk = m.G26
	X = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < X {
		goto M
	}
	bl = m.G26
	*(*int32)(unsafe.Add(a, uint32(bl))) = X + 1
M:
	Y = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = Y
L:
	if l2 != 0 {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bm == 0 {
		goto G
	}
N:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa != 0 {
		goto E
	}
	ab = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, ab+96443, b+80)
	a = m.M
	goto b
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto p
F:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ao = b + 132
	ap = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[296])))
	I = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[297])))
	if I != bF {
		goto Q
	}
	aq = 24
R:
	ar = *(*int32)(unsafe.Add(a, uint32(x+aq)))
	if ar == 0 {
		goto r
	}
	bI = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, ao, -2147483646, 0)
	a = m.M
	c = bI
S:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	au = 222
	if c == 0 {
		h = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
T:
	aw = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[298])))
	J = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[299])))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bK, J, bL)
	a = m.M
	if o == 0 {
		goto U
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		d = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ax + 1
	d = o
t:
	bP = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[303])))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aB == 0 {
		goto V
	}
	bR = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	f = bR
W:
	if f != 0 {
		goto X
	}
	i = 223
	j = 0
	k = d
u:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto m
	}
	K = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		aV = K
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU
Y:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if k == 0 {
		h = i
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		h = i
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		h = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = i
	goto a
r:
	bJ = m.Env.PyObject_VectorcallDict(m, x, ao, int32(-2147483646), int32(0))
	a = m.M
	c = bJ
	goto S
Q:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if bG&8 == 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)+28))
	aq = bH
	goto R
v:
	aS = 0
	i = 223
	j = aS
	k = aS
	goto u
U:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto Z
	}
	bM = m.G20
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, ay, bN)
	a = m.M
	if bO == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	az = Fn7011(m, J)
	a = m.M
	if az == 0 {
		goto v
	}
	d = az
	goto t
V:
	bS = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	f = bS
	goto W
X:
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
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	bT = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[301])))
	if g == 0 {
		goto aa
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aE + 1
ab:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[302])))
	y = m.Env.PyObject_VectorcallMethod(m, bV, b+128, int32(-2147483647), g)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if y == 0 {
		h = au
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		l = aP
		n = H
		goto q
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	l = aR
	n = H
	goto q
aa:
	i = 222
	j = f
	k = 0
	goto u
}
func Fn7125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bd, b, D, E, F, N, be, bf, O, bg, P, bh, Q, R, S int32
	var bi, T, bj, U, V, W, bk, X, bl, Y, Z, bm, aa, ab, bn, bo int32
	var bp, bq, br, G, bs, bt, bu, bv, q, bw, bx, by, r, bz, bA, bB int32
	var s, ac, ad, t, ae, af, u, ag, ah, v, ai, aj, w, ak, al, am int32
	var e, bC, bD, bE, H, an, ao, ap, x, I, bF, bG, bH, aq, ar, bI int32
	var bJ, c, as, at, au, av, aw, bK, J, bL, o, ax, ay, bM, bN, bO int32
	var az, d, bP, aA, bQ, aB, bR, bS, f, aC, aD, bT, g, aE, bU, bV int32
	var y, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, i int32
	var j, k, aT, K, aU, aV, aW, aX, aY, aZ, a0, h, a1, bW, l, n int32
	var a2, a3, z, a4, a5, A, a6, a7, B, a8, a9, C, ba, bb, p int32
	var bc, bX, bY, bZ int64
	_, _, _, _ = br, bv, by, bB
	L = 0
	bd = m.G0
	b = bd - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	D = m.G1
	bX = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	if l3 == L {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 106951
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, q+106331, b+16)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	am = m.G1
	Fn7008(m, am+86218, 267, am+808)
	a = m.M
	p = 0
d:
	m.G0 = b + 160
	return p
E:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto F
	}
	bC = m.G1
	bD = m.G6
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+52997)
	a = m.M
	h = 310
a:
	a1 = m.G1
	Fn7008(m, a1+86218, h, a1+808)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	l = 0
	n = bW
q:
	if n == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		p = l
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		p = l
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		p = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = l
	goto d
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 106951
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, r+106331, b+48)
	a = m.M
	goto b
o:
	if l2 != 1 {
		goto D
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 86808
	bs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, G+96443, b)
	a = m.M
	goto b
p:
	be = m.G1
	bf = Fn7109(m, l3, l1+l2<<2, b+128, b+96, l2, E, be+86808)
	a = m.M
	if bf < 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		R = O
		goto H
	}
	bg = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < P {
		goto I
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = P + 1
I:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = Q
H:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S != 0 {
		V = S
		goto J
	}
	bi = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < T {
		goto K
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	V = U
J:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W != 0 {
		Z = W
		goto L
	}
	bk = m.G26
	X = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < X {
		goto M
	}
	bl = m.G26
	*(*int32)(unsafe.Add(a, uint32(bl))) = X + 1
M:
	Y = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = Y
L:
	if l2 != 0 {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bm == 0 {
		goto G
	}
N:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa != 0 {
		goto E
	}
	ab = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, ab+96443, b+80)
	a = m.M
	goto b
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto p
F:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ao = b + 132
	ap = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[296])))
	I = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[297])))
	if I != bF {
		goto Q
	}
	aq = 24
R:
	ar = *(*int32)(unsafe.Add(a, uint32(x+aq)))
	if ar == 0 {
		goto r
	}
	bI = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, ao, -2147483646, 0)
	a = m.M
	c = bI
S:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	au = 310
	if c == 0 {
		h = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
T:
	aw = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[298])))
	J = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[299])))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bK, J, bL)
	a = m.M
	if o == 0 {
		goto U
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		d = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ax + 1
	d = o
t:
	bP = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[304])))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aB == 0 {
		goto V
	}
	bR = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	f = bR
W:
	if f != 0 {
		goto X
	}
	i = 311
	j = 0
	k = d
u:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto m
	}
	K = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		aV = K
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU
Y:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if k == 0 {
		h = i
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		h = i
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		h = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = i
	goto a
r:
	bJ = m.Env.PyObject_VectorcallDict(m, x, ao, int32(-2147483646), int32(0))
	a = m.M
	c = bJ
	goto S
Q:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if bG&8 == 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)+28))
	aq = bH
	goto R
v:
	aS = 0
	i = 311
	j = aS
	k = aS
	goto u
U:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto Z
	}
	bM = m.G20
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, ay, bN)
	a = m.M
	if bO == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	az = Fn7011(m, J)
	a = m.M
	if az == 0 {
		goto v
	}
	d = az
	goto t
V:
	bS = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	f = bS
	goto W
X:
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
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	bT = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[301])))
	if g == 0 {
		goto aa
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aE + 1
ab:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[302])))
	y = m.Env.PyObject_VectorcallMethod(m, bV, b+128, int32(-2147483647), g)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if y == 0 {
		h = au
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		l = aP
		n = H
		goto q
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	l = aR
	n = H
	goto q
aa:
	i = 310
	j = f
	k = 0
	goto u
}
func Fn8515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bn, b, bo, F, G, U, bp, bq, j, y, br, bs, bt, z, V int32
	var H, W, bu, I, bv, q, X, A, bw, bx, by, Y, Z, aa, bz, bA int32
	var bB, ab, e, bC, bD, J, K, ac, ad, ae, af, o, r, ag, ah, ai int32
	var bE, bF, c, aj, ak, al, am, an, bG, bH, ao, ap, B, aq, bI, ar int32
	var L, as, at, s, bJ, bK, bL, bM, au, av, bN, bO, bP, C, aw, N int32
	var ax, ay, az, O, t, u, aA, aB, d, aC, aD, bQ, P, f, k, bR int32
	var bS, aE, aF, aG, aH, aI, h, i, aJ, bT, Q, bU, v, aK, aL, bV int32
	var bW, bX, aM, g, bY, bZ, R, S, aN, aO, aP, aQ, aR, w, p, aS int32
	var aT, aU, aV, aW, aX, aY, D, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, b0, a9, ba, b1, b2, b3, bb, l, bc, bd, be, bf, bg, bh, bi int32
	var bj, n, E, bk, bl, bm, x int32
	var b4 int64
	_, _, _, _, _ = bt, by, bM, bP, b3
	T = 0
	bn = m.G0
	b = bn - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	bo = m.G1
	b4 = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b4
	if l3 == T {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 63287
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 106951
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, A+106331, b+48)
	a = m.M
a:
	bm = m.G1
	Fn8430(m, bm+63264, 95, bm+2696)
	a = m.M
	x = 0
b:
	m.G0 = b + 128
	return x
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		x = n
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		x = n
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		x = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	x = n
	goto b
d:
	n = 0
	goto c
e:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	bj = m.G1
	Fn8430(m, bj+63264, 101, bj+2696)
	a = m.M
	goto d
f:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if l == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	bg = m.G1
	Fn8430(m, bg+63264, 101, bg+2696)
	a = m.M
	goto d
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto s
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	b0 = Fn8517(m)
	a = m.M
	if b0 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	a9 = m.G1
	if f != 0 {
		goto I
	}
	ba = 29040
J:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + ba
	b1 = m.G34
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, a9+55460, b+32)
	a = m.M
H:
	if f != 0 {
		l = 0
		goto f
	}
	bb = m.G1
	Fn8430(m, bb+63264, 101, bb+2696)
	a = m.M
	goto d
i:
	a5 = m.G1
	Fn8430(m, a5+63264, 101, a5+2696)
	a = m.M
	goto d
j:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = m.G32
	if bC == bD {
		goto K
	}
	o = 0
	r = e
	ag = b + 112 | 4
	ah = -2147483645
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	ai = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bF
	c = Fn8429(m, r, ag, ah)
	a = m.M
	if o == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if c == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = m.G13
	if an == bG {
		goto M
	}
	bH = m.G11
	if an != bH {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao != 2 {
		s = ao
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aq {
		ar = ap
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aq + 1
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = bI
O:
	L = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if as <= 1073741823 {
		ay = B
		az = as
		O = L
		goto v
	}
	t = B
	u = L
w:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		h = t
		i = u
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB == 0 {
		aG = c
		aH = t
		aI = u
		goto x
	}
	h = t
	i = u
g:
	aJ = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[306])))
	Q = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[310])))
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bT, Q, bU)
	a = m.M
	if v == 0 {
		goto P
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		g = v
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	g = v
y:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = m.G32
	if bY == bZ {
		goto Q
	}
	aR = b + 116
	w = g
	p = 0
	aS = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	aT = Fn8429(m, w, aR, aS)
	a = m.M
	if p == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if aT != 0 {
		D = aT
		goto S
	}
A:
	aY = m.G1
	Fn8430(m, aY+63264, 102, aY+2696)
	a = m.M
	D = 0
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		n = D
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		n = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = D
	goto c
T:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto U
	}
	bz = m.G20
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aa, bA)
	a = m.M
	if bB == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ab = Fn8436(m, I)
	a = m.M
	if ab == 0 {
		goto i
	}
	e = ab
	goto j
V:
	if j == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
m:
	W = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[306])))
	I = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[307])))
	bv = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bu, I, bv)
	a = m.M
	if q == 0 {
		goto T
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		e = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
	e = q
	goto j
n:
	if l2 != 1 {
		goto G
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	H = z
	goto m
o:
	bp = m.G1
	bq = Fn8506(m, l3, l1+l2<<2, b+112, b+108, l2, F, bp+63287)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bq < 0 {
		goto V
	}
	if l2 != 0 {
		H = j
		goto m
	}
	if j != 0 {
		H = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y + 63287
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y + 106951
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+106331, b+80)
	a = m.M
	goto a
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto o
K:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto C
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	o = K
	r = J
	ag = b + 112
	ah = 4
	goto L
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		l = d
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		l = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = d
	goto f
x:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	h = aH
	i = aI
	goto g
N:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto D
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(bQ)+112))
	f = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if f != 0 {
		goto ab
	}
	a6 = 0
	goto r
v:
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
	t = ay
	u = O
	goto w
ac:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
ad:
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741824 <= ax {
		t = C
		u = N
		goto w
	}
	ay = C
	az = ax
	O = N
	goto v
u:
	if s < 3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bJ = m.G1
	bK = m.G34
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, bJ+106415, b)
	a = m.M
	goto e
M:
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at == 2 {
		goto ac
	}
	s = at
	goto u
ae:
	if s < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	au = m.G1
	if s != 0 {
		goto af
	}
	av = 29040
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au + av
	bN = m.G34
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, au+55460, b+16)
	a = m.M
	goto e
af:
	av = 106951
	goto ag
ab:
	k = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if k == 0 {
		a6 = 1
		goto r
	}
	bR = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bS = Fn8516(m, bR)
	a = m.M
	if bS < 0 {
		goto aa
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		h = f
		i = k
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		h = f
		i = k
		goto g
	}
	aG = d
	aH = f
	aI = k
	goto x
P:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ah
	}
	bV = m.G20
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aL, bW)
	a = m.M
	if bX == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aM = Fn8436(m, Q)
	a = m.M
	if aM == 0 {
		goto A
	}
	g = aM
	goto y
Q:
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aN + 1
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aO + 1
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	aR = b + 112
	w = R
	p = S
	aS = 3
	goto R
I:
	ba = 106951
	goto J
}
func Fn9091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bo, b, bp, S, T, ai, U, bq, br, h, D, bs, bt, bu, E int32
	var aj, n, ak, bv, V, bw, al, am, W, bx, f, X, F, Y, an, ao int32
	var ap, aq, c, p, G, q, Z, r, by, bz, bA, bB, ar, bC, bD, as int32
	var g, at, bE, H, bF, s, au, av, bG, bH, bI, bJ, bK, bL, aw, i int32
	var ax, ay, az, aA, aB, bM, aC, bN, aD, bO, aE, bP, bQ, bR, bS, bT int32
	var t, aF, aG, aH, bU, u, aI, aJ, aa, ab, d, aK, bV, I, bW, v int32
	var aL, aM, bX, bY, bZ, b0, b1, b2, aN, aO, b3, b4, b5, b6, b7, j int32
	var aP, aQ, aR, b8, ac, b9, ca, cb, aS, cc, cd, w, aT, aU, aV, ce int32
	var ad, cf, x, aW, aX, cg, ch, ci, aY, e, cj, ck, ae, af, aZ, a0 int32
	var a1, a2, o, y, a3, a4, z, a5, a6, a7, a8, a9, ba, cl, ag, J int32
	var bb, A, K, L, N, bc, bd, k, l, be, O, B, P, bf, bg, bh int32
	var bi, Q, bj, bk, bl, bm, R, cm, cn, co, bn, C int32
	var cp int64
	_, _, _, _, _, _ = bu, bL, bT, b2, b7, co
	ah = 0
	bo = m.G0
	b = bo - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	bp = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	if l3 == ah {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto a
	}
	if S == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 74500
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 106951
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, R+106331, b+32)
	a = m.M
a:
	bn = m.G1
	Fn8845(m, bn+74490, 505, bn+1770)
	a = m.M
	C = 0
d:
	m.G0 = b + 96
	return C
H:
	if h == 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
I:
	bv = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < V {
		am = V
		goto J
	}
	bw = m.G5
	al = V + 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = al
	am = al
J:
	W = m.G5
	if n == W {
		ag = am
		J = W
		bb = W
		goto m
	}
	bx = m.G5
	X = n
	Y = bx
	f = X
	F = Y
K:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
L:
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ap
	if ap != 0 {
		goto n
	}
	aq = 0
M:
	p = f
	q = F
	r = aq
	c = p
	G = q
	Z = r
o:
	switch Z {
	case 0:
		goto N
	default:
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[312])))
	bA = m.Env.PyObject_GetOptionalAttr(m, c, bz, b+88)
	a = m.M
	if bA != 0 {
		goto O
	}
	bB = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ar {
		goto P
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ar + 1
P:
	bD = m.G5
	g = bD
Q:
	at = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[313])))
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[314])))
	bF = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bE, H, bF)
	a = m.M
	if s == 0 {
		goto R
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		i = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	i = s
p:
	ax = m.Env.PyObject_IsInstance(m, g, i)
	a = m.M
	if ax == -1 {
		t = i
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if ax == 0 {
		goto S
	}
	bM = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[312])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aD == 0 {
		goto T
	}
	bO = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	u = bO
U:
	if u != 0 {
		goto V
	}
	k = c
	l = 510
b:
	be = m.G1
	Fn8845(m, be+74490, l, be+1770)
	a = m.M
	O = k
	B = 0
	P = f
W:
	bf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		C = B
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bj {
		C = B
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bk
	if bk != 0 {
		C = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	C = B
	goto d
k:
	if l2 != 1 {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	n = E
	goto f
l:
	U = 0
	bq = m.G1
	br = Fn9006(m, l3, l1+l2<<2, b+88, U, b+84, l2, S, bq+74500, U)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if br < U {
		goto H
	}
	if l2 != 0 {
		n = h
		goto f
	}
	if h != 0 {
		n = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D + 74500
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D + 106951
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, D+106331, b+64)
	a = m.M
	goto a
F:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto l
u:
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		k = K
		l = N
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	if bd != 0 {
		k = K
		l = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	k = K
	l = N
	goto b
c:
	k = d
	l = A
	goto b
g:
	A = 513
	goto c
m:
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
Z:
	O = J
	B = J
	P = bb
	goto W
n:
	aq = 1
	goto M
aa:
	p = u
	q = c
	r = 0
	c = p
	G = q
	Z = r
	goto o
S:
	d = c
h:
	aK = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[313])))
	I = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[314])))
	bW = *(*int32)(unsafe.Add(a, uint32(I)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bV, I, bW)
	a = m.M
	if v == 0 {
		goto ab
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		j = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
	j = v
v:
	aP = m.Env.PyObject_IsInstance(m, d, j)
	a = m.M
	if aP != -1 {
		goto ac
	}
	K = d
	L = j
	N = 511
	goto u
i:
	p = aa
	q = ab
	r = 1
	c = p
	G = q
	Z = r
	goto o
N:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aa = c
	ab = G
	goto i
T:
	bU = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	u = bU
	goto U
e:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aH = 509
	if t == 0 {
		k = c
		l = aH
		goto b
	}
	K = c
	L = t
	N = aH
	goto u
ad:
	aE = 0
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP != 0 {
		t = aE
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	bQ = m.G1
	bR = m.G17
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, bQ+77365, b)
	a = m.M
	t = aE
	goto e
R:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto x
	}
	bG = m.G20
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, av, bH)
	a = m.M
	if bI != 0 {
		goto ae
	}
	t = 0
	goto e
af:
	k = c
	l = 509
	goto b
O:
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as == 0 {
		goto af
	}
	g = as
	goto Q
x:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[315])))
	bL = m.Env.PyObject_GetOptionalAttr(m, bK, H, b+88)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == 0 {
		goto ad
	}
	i = aw
	goto p
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
V:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		aa = u
		ab = c
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ == 0 {
		goto aa
	}
	aa = u
	ab = c
	goto i
ag:
	aV = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[313])))
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[316])))
	cf = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ce, ad, cf)
	a = m.M
	if x == 0 {
		goto ah
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		e = x
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aW + 1
	e = x
y:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = m.G32
	if cj == ck {
		goto ai
	}
	o = 0
	y = e
	a3 = -2147483647
	a4 = b + 92
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	z = Fn8833(m, y, a4, a3)
	a = m.M
	if o == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if z == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if z != f {
		X = z
		Y = f
		f = X
		F = Y
		goto K
	}
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	ag = cl
	J = z
	bb = f
	goto m
ab:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto B
	}
	bX = m.G20
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aM, bY)
	a = m.M
	if bZ != 0 {
		goto ak
	}
	A = 511
	goto c
B:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[315])))
	b2 = m.Env.PyObject_GetOptionalAttr(m, b1, I, b+88)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aN != 0 {
		j = aN
		goto v
	}
	aO = 511
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 != 0 {
		A = aO
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	b4 = m.G1
	b5 = m.G17
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, b4+77365, b+16)
	a = m.M
	A = aO
	goto c
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if aP == 0 {
		goto ag
	}
	b8 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[317])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+87)))
	if ca&16 == 0 {
		goto D
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aS == 0 {
		goto D
	}
	cc = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	w = cc
al:
	if w != 0 {
		goto am
	}
	A = 512
	goto c
D:
	cd = m.Env.PyObject_GetAttr(m, d, ac)
	a = m.M
	w = cd
	goto al
am:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		d = w
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		d = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	d = w
	goto h
ah:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto an
	}
	cg = m.G20
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aX, ch)
	a = m.M
	if ci == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aY = Fn8843(m, ad)
	a = m.M
	if aY == 0 {
		goto g
	}
	e = aY
	goto y
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aZ + 1
ao:
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0 + 1
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	o = af
	y = ae
	a3 = 2
	a4 = b + 88
	goto aj
}
func Fn9373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, z, aT, A, B, Q, C, R, D, S, E, T, aU, aV, U int32
	var aW, V, aX, W, h, aY, F, aZ, G, a0, l, X, H, I, Y, J int32
	var Z, K, aa, a1, ab, a2, ac, i, a3, ad, ae, a4, a5, a6, e, af int32
	var n, L, N, O, ag, a7, ah, ai, c, a8, a9, aj, ak, al, am, d int32
	var an, ao, ap, aq, ba, o, bb, bc, ar, bd, p, as, at, j, au, av int32
	var aw, ax, ay, az, f, q, aA, aB, r, aC, aD, s, aE, aF, t, aG int32
	var aH, P, u, be, bf, bg, v, aI, aJ, w, aK, aL, x, aM, aN, y int32
	var aO, aP, aQ, k int32
	var aR, bh, bi, g int64
	_, _, _, _ = a3, a6, a8, bg
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	z = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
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
		goto q
	case 3:
		goto r
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 39928
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 29040
	a3 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	ad = i + 7696
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 3 {
		goto z
	}
	ae = 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, i+106331, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aQ = m.G1
	Fn9189(m, aQ+39923, 203, aQ+3054)
	a = m.M
	k = 0
c:
	m.G0 = b + 112
	return k
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 39928
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+106331, b+32)
	a = m.M
	goto e
a:
	af = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[321])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[322])))
	if ag < 1 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a7 != 64 {
		goto s
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[322]))) = ai
	c = *(*int32)(unsafe.Add(a, uint32(ah+985844+ai<<2)+1664))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	a8 = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
D:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
F:
	ba = m.G2
	o = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[323])))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[324])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[325])))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[326])))
	p = Fn9352(m, bb, ba+5264, bc, d, ar, ar, bd)
	a = m.M
	if p == 0 {
		j = d
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		f = p
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at == 0 {
		ay = d
		az = p
		goto t
	}
	f = p
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = f
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		k = f
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = f
	goto c
n:
	switch l2 + -3 {
	case 0:
		H = 0
		goto u
	case 1:
		goto G
	default:
		goto w
	}
o:
	aU = m.G1
	aV = Fn9340(m, l3, l1+l2<<2, b+64, b+96, l2, A, aU+39928)
	a = m.M
	if aV < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		h = U
		goto H
	}
	aW = m.G14
	V = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < V {
		goto I
	}
	aX = m.G14
	*(*int32)(unsafe.Add(a, uint32(aX))) = V + 1
I:
	W = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	h = W
H:
	if 2 < uint32(l2) {
		e = h
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aY != 0 {
		goto J
	}
	P = l2
	goto i
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto o
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto p
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto q
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto r
J:
	F = l2 + 1
	if F == 3 {
		e = h
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if aZ == 0 {
		P = F
		goto i
	}
	G = l2 + 2
	if G == 3 {
		e = h
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+96+G<<2)))
	if a0 == 0 {
		P = G
		goto i
	}
	e = h
	goto a
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		e = H
		goto a
	}
	a1 = m.G14
	ab = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ab {
		goto R
	}
	a2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a2))) = ab + 1
R:
	ac = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	e = ac
	goto a
G:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	H = l
	goto u
x:
	ad = i + 8377
	goto y
z:
	ae = 3
	goto A
t:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	f = az
	goto d
j:
	au = m.G1
	Fn9189(m, au+39923, 203, au+3054)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		f = 0
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	ax = 0
	if aw != 0 {
		f = ax
		goto d
	}
	ay = j
	az = ax
	goto t
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	aj = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if aj != 0 {
		d = aj
		goto B
	}
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		j = ak
		goto j
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	j = am
	goto j
}
func Fn11005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bv, b, bw, T, U, ac, V, bx, by, l, B, bz, bA, bB, C int32
	var ad, q, ae, D, af, bC, ag, ah, u, bD, E, bE, bF, bG, ai, aj int32
	var W, bH, ak, al, am, an, ao, ap, d, aq, F, ar, r, as, bI, bJ int32
	var v, c, at, au, j, av, bK, bL, bM, bN, aw, bO, bP, ax, ay, az int32
	var aA, bQ, bR, bS, bT, aB, aC, X, aD, aE, aF, w, bU, bV, bW, bX int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, bY, bZ, i, aP, aQ, aR, G int32
	var aS, b0, aT, aU, n, b1, b2, aV, aW, aX, aY, k, aZ, a0, b3, x int32
	var b4, b5, b6, b7, b8, y, a1, a2, a3, a4, a5, a6, Y, b9, a7, ca int32
	var z, a8, a9, ba, bb, bc, bd, cb, s, be, bf, bg, H, Z, cc, cd int32
	var ce, bh, bi, cf, cg, aa, bj, bk, e, f, g, h, bl, I, J, K int32
	var L, N, O, P, Q, bm, bn, o, t, p, bo, bp, bq, br, R, bs int32
	var bt, A int32
	var ch, bu, S int64
	_, _, _, _ = bB, bD, bG, b1
	ab = 0
	bv = m.G0
	b = bv - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bw = m.G1
	ch = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	if l3 == ab {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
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
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 77550
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 106951
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, E+106331, b)
	a = m.M
b:
	ap = m.G1
	Fn10725(m, ap+77518, 633, ap+3421)
	a = m.M
	A = 0
c:
	m.G0 = b + 80
	return A
d:
	if p == 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		A = o
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bs {
		A = o
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bt
	if bt != 0 {
		A = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	A = o
	goto c
l:
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bm {
		o = N
		t = P
		p = Q
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if bn != 0 {
		o = N
		t = P
		p = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	o = N
	t = P
	p = Q
	goto d
f:
	if J == 0 {
		o = I
		t = K
		p = L
		goto d
	}
	N = I
	O = J
	P = K
	Q = L
	goto l
a:
	bl = m.G1
	Fn10725(m, bl+77518, h, bl+3421)
	a = m.M
	I = 0
	J = e
	K = f
	L = g
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		r = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq + 1
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		r = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ar + 1
	r = F
n:
	as = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	v = 0
	c = m.Env.PyObject_VectorcallMethod(m, bJ, b+64, int32(-2147483646), v)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if c != 0 {
		goto D
	}
	e = 0
	f = d
	g = v
	h = 644
	goto a
p:
	W = 0
	bH = *(*int32)(unsafe.Add(a, uint32(D)+152))
	ak = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, D, W)
	a = m.M
	if ak != 0 {
		d = ak
		goto m
	}
	al = 633
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an <= 1073741823 {
		goto E
	}
	e = 0
	f = am
	g = W
	h = al
	goto a
F:
	if l == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
g:
	ae = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[328])))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[329])))
	if af < 1 {
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bC != 16 {
		goto p
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[329]))) = ah
	u = *(*int32)(unsafe.Add(a, uint32(ag+1016148+ah<<2)+3868))
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(u))) = bu
	bD = m.Env.PyObject_Init(m, u, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	d = u
	goto m
i:
	if l2 != 1 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ad {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ad + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	q = C
	goto g
j:
	V = 0
	bx = m.G1
	by = Fn10914(m, l3, l1+l2<<2, b+64, V, b+60, l2, T, bx+77550, V)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if by < V {
		goto F
	}
	if l2 != 0 {
		q = l
		goto g
	}
	if l != 0 {
		q = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 77550
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 106951
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, B+106331, b+32)
	a = m.M
	goto b
B:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ac + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto j
E:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	e = 0
	f = ao
	g = W
	h = al
	goto a
D:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
I:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[332])))
	bM = m.Env.PyObject_GetOptionalAttr(m, j, bL, b+64)
	a = m.M
	if bM != 0 {
		goto J
	}
	bN = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aw {
		goto K
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aw + 1
K:
	bP = m.G5
	ay = bP
L:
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
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
	bQ = m.G26
	if c == bQ {
		goto r
	}
	bR = m.G14
	if c == bR {
		goto r
	}
	bS = m.G5
	if c != bS {
		goto M
	}
r:
	bT = m.G26
	aF = base.B2i32(c == bT)
N:
	if aF == 0 {
		goto O
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bU = m.G26
	if w == bU {
		goto s
	}
	bV = m.G14
	if w == bV {
		goto s
	}
	bW = m.G5
	if w != bW {
		goto P
	}
s:
	bX = m.G26
	aI = base.B2i32(w == bX)
Q:
	if aI != 0 {
		goto R
	}
O:
	aJ = 0
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		I = aK
		J = c
		K = d
		L = aJ
		goto f
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	I = aM
	J = c
	K = d
	L = aJ
	goto f
S:
	X = 648
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		e = c
		f = d
		g = v
		h = X
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		e = c
		f = d
		g = v
		h = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = c
	f = d
	g = v
	h = X
	goto a
J:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ax == 0 {
		goto S
	}
	ay = ax
	goto L
M:
	aB = 0
	aC = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aB <= aC {
		aF = aC
		goto N
	}
	e = c
	f = d
	g = aB
	h = 649
	goto a
R:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
T:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if i != 0 {
		goto U
	}
	e = c
	f = d
	g = 0
	h = 657
	goto a
P:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if aG <= aH {
		aI = aH
		goto Q
	}
	e = c
	f = d
	g = aG
	h = 649
	goto a
U:
	aR = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[334])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[335])))
	if aS < 1 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if b0 != 32 {
		goto u
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[335]))) = aU
	n = *(*int32)(unsafe.Add(a, uint32(aT+1016148+aU<<2)+3904))
	S = 0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(n))) = S
	b1 = m.Env.PyObject_Init(m, n, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	k = n
V:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
W:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a0 + 1
X:
	b3 = m.G2
	x = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[336])))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[337])))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[338])))
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[339])))
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[340])))
	y = Fn10925(m, b4, b3+6088, b5, k, b6, b7, b8)
	a = m.M
	if y == 0 {
		z = k
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto v
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[341])))
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[342])))
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if a7 == 0 {
		goto Y
	}
	ca = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, Y, a6)
	a = m.M
	s = ca
Z:
	be = 659
	if s == 0 {
		e = c
		f = d
		g = y
		h = be
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bf = b + 68
	bg = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[343])))
	Z = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[344])))
	if Z != cc {
		goto aa
	}
	bh = 24
ab:
	bi = *(*int32)(unsafe.Add(a, uint32(H+bh)))
	if bi == 0 {
		goto x
	}
	cf = m.T0[bi].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, bf, -2147483646, 0)
	a = m.M
	aa = cf
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if aa != 0 {
		N = aa
		O = c
		P = d
		Q = y
		goto l
	}
	e = c
	f = d
	g = y
	h = be
	goto a
Y:
	cb = m.Env.PyObject_GetAttr(m, Y, a6)
	a = m.M
	s = cb
	goto Z
h:
	a8 = 656
	a9 = m.G1
	Fn10725(m, a9+36545, a8, a9+3421)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	e = c
	f = d
	g = 0
	h = a8
	goto a
u:
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+152))
	aV = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if aV != 0 {
		k = aV
		goto V
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		z = aW
		goto h
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	z = aY
	goto h
x:
	cg = m.Env.PyObject_VectorcallDict(m, H, bf, int32(-2147483646), int32(0))
	a = m.M
	aa = cg
	goto ac
aa:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+85)))
	if cd&8 == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	bh = ce
	goto ab
}
func Fn11409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, Z, bk, J, K, aa, L, ab, N, bl, bm, ac, bn, ad, bo int32
	var ae, O, bp, z, bq, br, bs, A, af, ag, B, ah, P, Q, ai, bt int32
	var aj, bu, ak, j, al, C, R, am, bv, an, ao, s, bw, o, bx, ap int32
	var aq, ar, by, bz, bA, D, as, at, au, bB, av, aw, ax, ay, az, c int32
	var aA, aB, bC, p, bD, bE, bF, bG, aC, aD, S, aE, bH, aF, bI, T int32
	var bJ, t, aG, aH, bK, bL, bM, aI, e, bN, aJ, bO, aK, bP, bQ, f int32
	var E, aL, bR, bS, U, V, aM, aN, aO, aP, u, aQ, q, aR, aS, g int32
	var aT, aU, aV, aW, v, r, W, aX, aY, w, bT, bU, bV, bW, d, X int32
	var x, bX, bY, bZ, b0, h, b1, aZ, b2, a0, b3, b4, a1, F, a2, a3 int32
	var a4, a5, a6, b5, a7, a8, G, Y, a9, k, l, ba, bb, i, n, bc int32
	var bd, H, be, bf, I, bg, bh, y int32
	var b6, bi int64
	_, _, _, _ = bs, bw, bx, bA
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Z = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	b6 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	if l3 == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto h
	}
	if J == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 71839
	bx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto F
	}
	ap = o + 7696
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	if l2 < 1 {
		goto H
	}
	aq = 2
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	if l2 < 1 {
		goto J
	}
	ar = o + 29040
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, o+106331, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	au = m.G1
	Fn11349(m, au+71809, 8, au+1730)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
b:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		y = i
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		y = i
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		y = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	y = i
	goto e
p:
	i = 0
	n = bb
	goto b
a:
	ba = m.G1
	Fn11349(m, ba+71809, k, ba+1730)
	a = m.M
	bb = l
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aA {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aA + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		p = j
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aB + 1
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = bC
M:
	bD = m.G26
	if p == bD {
		goto r
	}
	bE = m.G14
	if p == bE {
		goto r
	}
	bF = m.G5
	if p != bF {
		goto N
	}
r:
	bG = m.G26
	aD = base.B2i32(p == bG)
O:
	if aD == 0 {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		r = S
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = bH
c:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	w = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[352])))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[353])))
	bV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[349])))
	bW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[354])))
	d = Fn11346(m, w+888312, bT, c, bU, bV, bW)
	a = m.M
	if d != 0 {
		goto Q
	}
	k = 77
	l = c
	goto a
t:
	bB = *(*int32)(unsafe.Add(a, uint32(C)+152))
	av = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if av != 0 {
		c = av
		goto q
	}
	aw = 8
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		k = aw
		l = ax
		goto a
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	k = aw
	l = az
	goto a
f:
	al = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[347])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[348])))
	if am < 1 {
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bv != 16 {
		goto t
	}
	an = m.G1
	ao = am + -1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[348]))) = ao
	s = *(*int32)(unsafe.Add(a, uint32(an+1022084+ao<<2)+444))
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(s))) = bi
	bw = m.Env.PyObject_Init(m, s, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	c = s
	goto q
l:
	switch l2 + -1 {
	case 0:
		P = 0
		goto u
	case 1:
		goto R
	default:
		goto E
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
m:
	N = 0
	bl = m.G1
	bm = Fn11410(m, l3, l1+l2<<2, b+56, N, b+72, l2, J, bl+71839, N)
	a = m.M
	if bm < N {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac != 0 {
		O = ac
		goto S
	}
	bn = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ad {
		goto T
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ad + 1
T:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	O = ae
S:
	if l2 != 0 {
		j = O
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bp != 0 {
		j = O
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 71839
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 106951
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, z+106331, b+32)
	a = m.M
	goto h
n:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	goto m
D:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto n
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	if P != 0 {
		j = P
		goto f
	}
	bt = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aj {
		goto X
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = aj + 1
X:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	j = ak
	goto f
R:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	P = B
	goto u
F:
	ap = o + 8377
	goto G
H:
	aq = 1
	goto I
J:
	ar = o + 106951
	goto K
N:
	aC = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= aC {
		aD = aC
		goto O
	}
	k = 75
	l = c
	goto a
v:
	if 1073741823 < Y {
		i = G
		n = c
		goto b
	}
	a9 = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		i = G
		n = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = G
	n = c
	goto b
Z:
	if 1073741823 < E {
		goto w
	}
	a7 = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	a8 = m.G1
	Fn11349(m, a8+71809, 75, a8+1730)
	a = m.M
	bb = c
	goto p
P:
	aF = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[349])))
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[350])))
	bJ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bI, T, bJ)
	a = m.M
	if t == 0 {
		goto aa
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		e = t
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aG + 1
	e = t
x:
	bN = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[351])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aK == 0 {
		goto ab
	}
	bP = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, e, aJ)
	a = m.M
	f = bP
ac:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto Z
	}
	if 1073741823 < E {
		goto y
	}
	aL = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bS = m.G32
	if bR == bS {
		goto ad
	}
	u = f
	aQ = b + 60
	q = 0
	aR = -2147483648
ae:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	g = Fn11348(m, u, aQ, aR)
	a = m.M
	if q == aS {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if g != 0 {
		goto af
	}
	k = 75
	l = c
	goto a
aa:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto A
	}
	bK = m.G20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, aH, bL)
	a = m.M
	if bM != 0 {
		goto ag
	}
	k = 75
	l = c
	goto a
A:
	aI = Fn11356(m, T)
	a = m.M
	if aI != 0 {
		e = aI
		goto x
	}
	k = 75
	l = c
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ab:
	bQ = m.Env.PyObject_GetAttr(m, e, aJ)
	a = m.M
	f = bQ
	goto ac
ad:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM + 1
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aN + 1
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto B
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	u = U
	aQ = b + 56
	q = V
	aR = 1
	goto ae
af:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		r = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	if v == 1073741823 {
		r = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		r = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = g
	goto c
Q:
	X = 0
	x = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[355])))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[353])))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[349])))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[356])))
	h = Fn11346(m, x+888328, bX, X, bY, bZ, b0)
	a = m.M
	if h == X {
		goto g
	}
	b1 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[357])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if a0 == 0 {
		goto aj
	}
	b3 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, d, aZ, h)
	a = m.M
	a1 = b3
ak:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if a1 < 0 {
		goto al
	}
	if 1073741823 < F {
		goto C
	}
	a2 = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3 <= 1073741823 {
		goto am
	}
	i = d
	n = c
	goto b
g:
	a6 = m.G1
	Fn11349(m, a6+71809, 85, a6+1730)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	G = X
	Y = b5
	goto v
aj:
	b4 = m.Env.PyObject_SetAttr(m, d, aZ, h)
	a = m.M
	a1 = b4
	goto ak
al:
	if 1073741823 < F {
		goto g
	}
	a5 = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto g
am:
	a4 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	G = d
	Y = a4
	goto v
}
func Fn12167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, z, ai, O, aj, P, ak, bn, bo, Q, al, R, am int32
	var A, bp, bq, br, bs, bt, an, S, T, ao, bu, ap, aq, U, p, q int32
	var bv, bw, bx, by, ar, as, B, C, bz, V, bA, u, at, au, bB, bC int32
	var bD, av, d, bE, aw, bF, ax, bG, bH, e, D, ay, bI, bJ, W, X int32
	var az, aA, aB, aC, v, aD, r, aE, c, aF, aG, aH, aI, bK, bL, bM int32
	var bN, bO, bP, aJ, Y, Z, aK, aL, aM, aN, h, bQ, aa, i, bR, aO int32
	var ab, aP, ac, aQ, bS, E, j, k, bT, aR, bU, aS, bV, bW, l, ad int32
	var bX, aT, bY, aU, bZ, b0, n, w, ae, b1, b2, b3, F, aV, aW, aX int32
	var b4, aY, b5, b6, aZ, a0, a1, a2, a3, G, a4, a5, a6, a7, a8, a9 int32
	var s, t, ba, o, f, b7, af, H, ag, bb, g, I, bc, bd, J, be int32
	var bf, x, K, b8, b9, ca, L, bg, bh, N, bi, bj, bk, y int32
	var cb int64
	_, _ = br, ca
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	cb = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto p
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto q
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 91595
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29040
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, A+106331, b)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	bk = m.G1
	Fn11782(m, bk+91541, 1431, bk+1278)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 91595
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 29040
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, K+106331, b+32)
	a = m.M
	goto d
E:
	x = p + 2
	goto c
F:
	x = p + 3
	goto c
g:
	as = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[360])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[361])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if u == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		d = u
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	d = u
r:
	bE = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[362])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ax == 0 {
		goto H
	}
	bG = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	e = bG
I:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto J
	}
	if 1073741823 < D {
		goto s
	}
	ay = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = m.G32
	if bI == bJ {
		goto K
	}
	v = e
	aD = -2147483646
	r = 0
	aE = b + 68
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	c = Fn11775(m, v, aE, aD)
	a = m.M
	if r == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if c == 0 {
		goto k
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[363])))
	if c == bL {
		goto M
	}
	bM = m.G26
	if c == bM {
		goto u
	}
	bN = m.G14
	if c == bN {
		goto u
	}
	bO = m.G5
	if c != bO {
		goto N
	}
u:
	bP = m.G26
	aL = base.B2i32(c == bP)
O:
	if aL != 0 {
		goto P
	}
M:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto Q
	}
	g = c
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		y = g
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		y = g
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		y = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = g
	goto f
v:
	an = (2 - l2) & 3
	if an == 0 {
		U = l2
		goto R
	}
	S = l2
	T = b + 56 + l2<<2
	ao = an
S:
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if bu == 0 {
		x = S
		goto c
	}
	ap = S + 1
	aq = ao + -1
	if aq != 0 {
		S = ap
		T = T + 4
		ao = aq
		goto S
	}
	U = ap
R:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = U
	q = b + 56 + U<<2
T:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if bv == 0 {
		x = p
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bw != 0 {
		goto U
	}
	x = p + 1
	goto c
B:
	bs = m.G1
	bt = Fn11968(m, l3, ai, b+64, b+56, l2, z, bs+91595)
	a = m.M
	if bt < 0 {
		goto d
	}
	goto v
p:
	if l2 != 2 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto g
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	bn = m.G1
	bo = Fn11968(m, l3, ai, b+64, b+56, l2, z, bn+91595)
	a = m.M
	if bo < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
C:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto q
U:
	bx = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if by == 0 {
		goto F
	}
	ar = p + 4
	if ar != 2 {
		p = ar
		q = q + 16
		goto T
	}
	goto g
w:
	if 1073741823 < af {
		g = H
		goto h
	}
	bb = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bb
	if bb != 0 {
		g = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	g = H
	goto h
a:
	if f == 0 {
		g = o
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	af = b7
	H = o
	ag = f
	goto w
b:
	ba = m.G1
	Fn11782(m, ba+91541, s, ba+1278)
	a = m.M
	o = 0
	f = t
	goto a
k:
	s = 1432
	t = 0
	goto b
G:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Z
	}
	bB = m.G20
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, au, bC)
	a = m.M
	if bD == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	av = Fn11789(m, V)
	a = m.M
	if av == 0 {
		goto k
	}
	d = av
	goto r
H:
	bH = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	e = bH
	goto I
P:
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+92))
	aa = bQ
aa:
	i = *(*int32)(unsafe.Add(a, uint32(aa)))
	if i == 0 {
		goto ab
	}
	bR = m.G5
	if i != bR {
		goto ac
	}
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aO != 0 {
		aa = aO
		goto aa
	}
	ab = 0
	E = ab
	j = ab
	k = ab
ad:
	bT = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[364])))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aS == 0 {
		goto ae
	}
	bV = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, C, aR)
	a = m.M
	l = bV
af:
	ad = 0
	if l == ad {
		ae = ad
		goto x
	}
	bX = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[364])))
	bY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aU == 0 {
		goto ag
	}
	bZ = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, B, aT)
	a = m.M
	n = bZ
ah:
	if n == 0 {
		ae = ad
		goto x
	}
	w = Fn12070(m, l, n)
	a = m.M
	if w != 0 {
		goto ai
	}
	ae = n
x:
	Fn11741(m, l)
	a = m.M
	Fn11741(m, ae)
	a = m.M
	b1 = m.G4
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = Fn11982(m, h, b2)
	a = m.M
	if b3 == 0 {
		goto aj
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aV
	if F == aV {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	b4 = m.G14
	aY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aY {
		goto ak
	}
	b5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b5))) = aY + 1
ak:
	Fn11976(m, h, j, E, k)
	a = m.M
	b6 = m.G14
	o = b6
	f = c
	goto a
J:
	Y = 1432
	Z = 0
	if 1073741823 < D {
		s = Y
		t = Z
		goto b
	}
	aK = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		s = Y
		t = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = Y
	t = Z
	goto b
K:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
al:
	aA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aA {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aA + 1
am:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	v = W
	aD = 3
	r = X
	aE = b + 64
	goto L
N:
	aJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aJ {
		aL = aJ
		goto O
	}
	s = 1433
	t = c
	goto b
Q:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	af = aN
	H = c
	ag = c
	goto w
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
an:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
ao:
	bS = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	E = i
	j = ac
	k = bS
	goto ad
ae:
	bW = m.Env.PyObject_GetAttr(m, C, aR)
	a = m.M
	l = bW
	goto af
aj:
	Fn11976(m, h, j, E, k)
	a = m.M
	s = 1436
	t = c
	goto b
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	G = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = E
	if G == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if k == 0 {
		o = w
		f = c
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		o = w
		f = c
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		o = w
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = w
	f = c
	goto a
ag:
	b0 = m.Env.PyObject_GetAttr(m, B, aT)
	a = m.M
	n = b0
	goto ah
}
func Fn12194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a8, b, a9, H, I, X, ba, bb, o, w, bc, bd, be, x, Y int32
	var p, Z, bf, aa, bg, ab, bh, y, bi, bj, bk, ac, ad, bl, j, J int32
	var bm, f, bn, bo, bp, ae, af, ag, z, K, bq, br, bs, ah, ai, bt int32
	var bu, i, aj, ak, al, am, an, bv, bw, ao, ap, L, aq, ar, as, N int32
	var bx, by, bz, at, au, av, A, O, bA, bB, bC, aw, ax, bD, bE, g int32
	var ay, az, aA, aB, bF, bG, d, aC, P, aD, aE, aF, aG, aH, aI, Q int32
	var bH, k, t, aJ, u, aK, aL, bI, h, aM, aN, R, bJ, S, aO, aP int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, B, bV, T, aQ, bW int32
	var C, bX, bY, bZ, aR, s, D, U, aS, aT, aU, aV, E, aW, aX, b0 int32
	var b1, b2, b3, b4, e, c, F, aY, aZ, a0, V, l, n, a1, a2, q int32
	var r, a3, a4, G, a5, a6, a7, v int32
	var b5 int64
	_, _, _ = be, bk, b4
	W = 0
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	a9 = m.G1
	b5 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	if l3 == W {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 58312
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 106951
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, y+106331, b+16)
	a = m.M
b:
	a7 = m.G1
	Fn11782(m, a7+58196, 1961, a7+1278)
	a = m.M
	v = 0
d:
	m.G0 = b + 96
	return v
m:
	J = 0
	if j != 0 {
		goto A
	}
	e = 1962
	c = J
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	if aZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
e:
	a0 = m.G1
	Fn11782(m, a0+58196, e, a0+1278)
	a = m.M
	V = 0
	if j == V {
		q = V
		r = c
		goto f
	}
	l = V
	n = c
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		q = l
		r = n
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		q = l
		r = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = l
	r = n
f:
	if r == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		v = q
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		v = q
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		v = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	v = q
	goto d
B:
	bl = m.Env.PyObject_GetAttr(m, p, aa)
	a = m.M
	j = bl
	goto m
C:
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
h:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	bf = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[366])))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ab == Z {
		goto B
	}
	bh = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, p, aa)
	a = m.M
	j = bh
	goto m
k:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Y + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	p = x
	goto h
l:
	ba = m.G1
	bb = Fn11968(m, l3, l1+l2<<2, b+80, b+76, l2, H, ba+58312)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bb < 0 {
		goto C
	}
	if l2 != 0 {
		p = o
		goto h
	}
	if o != 0 {
		p = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 58312
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 106951
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+106331, b+48)
	a = m.M
	goto b
y:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto l
A:
	bm = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != bm {
		goto F
	}
	if f != 0 {
		goto G
	}
	bn = m.G1
	bo = m.G6
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.Env.PyErr_SetString(m, bp, bn+52997)
	a = m.M
	e = 1964
	c = J
	goto a
F:
	if f != 0 {
		goto H
	}
	bx = m.G1
	by = m.G6
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+52997)
	a = m.M
	e = 1966
	c = J
	goto a
G:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	af = b + 84
	ag = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[367])))
	K = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[368])))
	if K != bq {
		goto J
	}
	ah = 24
K:
	ai = *(*int32)(unsafe.Add(a, uint32(z+ah)))
	if ai == 0 {
		goto n
	}
	bt = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, af, -2147483646, 0)
	a = m.M
	i = bt
L:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	al = 1964
	if i != 0 {
		goto M
	}
	e = al
	c = 0
	goto a
n:
	bu = m.Env.PyObject_VectorcallDict(m, z, af, int32(-2147483646), int32(0))
	a = m.M
	i = bu
	goto L
J:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if br&8 == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ah = bs
	goto K
M:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
N:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	ao = m.Env.PyObject_VectorcallMethod(m, bw, b+80, int32(-2147483647), an)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if ap < 1073741824 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
i:
	N = 0
	if ao == N {
		e = al
		c = N
		goto a
	}
	l = ao
	n = N
	goto c
O:
	L = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ar = L
Q:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto i
P:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if 1073741823 < aq {
		goto i
	}
	ar = aq
	goto Q
H:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	au = b + 84
	av = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[367])))
	O = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[368])))
	if O != bA {
		goto S
	}
	aw = 24
T:
	ax = *(*int32)(unsafe.Add(a, uint32(A+aw)))
	if ax == 0 {
		goto p
	}
	bD = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, au, -2147483646, 0)
	a = m.M
	g = bD
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g != 0 {
		goto V
	}
	e = 1966
	c = 0
	goto a
p:
	bE = m.Env.PyObject_VectorcallDict(m, A, au, int32(-2147483646), int32(0))
	a = m.M
	g = bE
	goto U
S:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+85)))
	if bB&8 == 0 {
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)+28))
	aw = bC
	goto T
V:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aA + 1
W:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	d = m.Env.PyObject_VectorcallMethod(m, bG, b+80, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto j
	}
	P = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		aE = P
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD
X:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if d == 0 {
		aG = m.G1
		Fn11782(m, aG+58196, 1966, aG+1278)
		a = m.M
		aH = 0
		l = aH
		n = aH
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aI)+56))
	if Q == 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if bH == 0 {
		goto r
	}
	k = 1967
	t = m.Env.PyLong_FromSsize_t(m, int32(30))
	a = m.M
	if t == 0 {
		e = k
		c = d
		goto a
	}
	aJ = m.G5
	u = m.Env.PySlice_New(m, aJ, t, aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if u == 0 {
		e = k
		c = d
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	h = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, d, u)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if h == 0 {
		e = k
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bJ = m.G33
	if R != bJ {
		goto Y
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		aP = S
		goto Z
	}
	aO = S + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	aP = aO
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	T = aP
aa:
	if 1073741823 < T {
		goto u
	}
	aQ = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bW = m.G1
	C = m.Env.PyObject_Str(m, j)
	a = m.M
	if C == 0 {
		e = k
		c = d
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[370])))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bZ = m.G33
	if bY == bZ {
		s = C
		goto ab
	}
	aR = Fn11969(m, C, bX)
	a = m.M
	if aR == 0 {
		e = k
		c = d
		goto a
	}
	s = aR
ab:
	D = Fn11970(m, b+92, s)
	a = m.M
	if D == 0 {
		E = s
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		l = D
		n = d
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		l = D
		n = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = D
	n = d
	goto c
r:
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	b1 = m.G1
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, b1+71358, b)
	a = m.M
	e = 1967
	c = d
	goto a
v:
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		e = k
		c = d
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		e = k
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	e = k
	c = d
	goto a
Y:
	bK = m.G27
	if R != bK {
		goto ac
	}
	bL = m.G27
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+44))
	bN = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	B = bN
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	if B == 0 {
		E = h
		goto v
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	T = bV
	goto aa
ac:
	bO = m.G25
	if R == bO {
		bP = m.G25
		bQ = *(*int32)(unsafe.Add(a, uint32(bP)+44))
		bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		B = bR
		goto x
	}
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[370])))
	bU = m.Env.PyObject_Format(m, h, bT)
	a = m.M
	B = bU
	goto x
}
func Fn12221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, z, ai, O, aj, P, ak, bn, bo, Q, al, R, am int32
	var A, bp, bq, br, bs, bt, an, S, T, ao, bu, ap, aq, U, p, q int32
	var bv, bw, bx, by, ar, as, B, C, bz, V, bA, u, at, au, bB, bC int32
	var bD, av, d, bE, aw, bF, ax, bG, bH, e, D, ay, bI, bJ, W, X int32
	var az, aA, aB, aC, v, aD, r, aE, c, aF, aG, aH, aI, bK, bL, bM int32
	var bN, bO, bP, aJ, Y, Z, aK, aL, aM, aN, h, bQ, aa, i, bR, aO int32
	var ab, aP, ac, aQ, bS, E, j, k, bT, aR, bU, aS, bV, bW, l, ad int32
	var bX, aT, bY, aU, bZ, b0, n, w, ae, b1, b2, b3, F, aV, aW, aX int32
	var b4, aY, b5, b6, aZ, a0, a1, a2, a3, G, a4, a5, a6, a7, a8, a9 int32
	var s, t, ba, o, f, b7, af, H, ag, bb, g, I, bc, bd, J, be int32
	var bf, x, K, b8, b9, ca, L, bg, bh, N, bi, bj, bk, y int32
	var cb int64
	_, _ = br, ca
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	cb = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto p
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto q
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 91595
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29040
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, A+106331, b)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	bk = m.G1
	Fn11782(m, bk+91510, 2225, bk+1278)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 91595
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 29040
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, K+106331, b+32)
	a = m.M
	goto d
E:
	x = p + 2
	goto c
F:
	x = p + 3
	goto c
g:
	as = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[360])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[371])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if u == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		d = u
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	d = u
r:
	bE = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[362])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ax == 0 {
		goto H
	}
	bG = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	e = bG
I:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto J
	}
	if 1073741823 < D {
		goto s
	}
	ay = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = m.G32
	if bI == bJ {
		goto K
	}
	v = e
	aD = -2147483646
	r = 0
	aE = b + 68
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	c = Fn11775(m, v, aE, aD)
	a = m.M
	if r == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if c == 0 {
		goto k
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[363])))
	if c == bL {
		goto M
	}
	bM = m.G26
	if c == bM {
		goto u
	}
	bN = m.G14
	if c == bN {
		goto u
	}
	bO = m.G5
	if c != bO {
		goto N
	}
u:
	bP = m.G26
	aL = base.B2i32(c == bP)
O:
	if aL != 0 {
		goto P
	}
M:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto Q
	}
	g = c
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		y = g
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		y = g
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		y = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = g
	goto f
v:
	an = (2 - l2) & 3
	if an == 0 {
		U = l2
		goto R
	}
	S = l2
	T = b + 56 + l2<<2
	ao = an
S:
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if bu == 0 {
		x = S
		goto c
	}
	ap = S + 1
	aq = ao + -1
	if aq != 0 {
		S = ap
		T = T + 4
		ao = aq
		goto S
	}
	U = ap
R:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = U
	q = b + 56 + U<<2
T:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if bv == 0 {
		x = p
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bw != 0 {
		goto U
	}
	x = p + 1
	goto c
B:
	bs = m.G1
	bt = Fn11968(m, l3, ai, b+64, b+56, l2, z, bs+91595)
	a = m.M
	if bt < 0 {
		goto d
	}
	goto v
p:
	if l2 != 2 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto g
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	bn = m.G1
	bo = Fn11968(m, l3, ai, b+64, b+56, l2, z, bn+91595)
	a = m.M
	if bo < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
C:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto q
U:
	bx = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if by == 0 {
		goto F
	}
	ar = p + 4
	if ar != 2 {
		p = ar
		q = q + 16
		goto T
	}
	goto g
w:
	if 1073741823 < af {
		g = H
		goto h
	}
	bb = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bb
	if bb != 0 {
		g = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	g = H
	goto h
a:
	if f == 0 {
		g = o
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	af = b7
	H = o
	ag = f
	goto w
b:
	ba = m.G1
	Fn11782(m, ba+91510, s, ba+1278)
	a = m.M
	o = 0
	f = t
	goto a
k:
	s = 2226
	t = 0
	goto b
G:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Z
	}
	bB = m.G20
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, au, bC)
	a = m.M
	if bD == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	av = Fn11789(m, V)
	a = m.M
	if av == 0 {
		goto k
	}
	d = av
	goto r
H:
	bH = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	e = bH
	goto I
P:
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+92))
	aa = bQ
aa:
	i = *(*int32)(unsafe.Add(a, uint32(aa)))
	if i == 0 {
		goto ab
	}
	bR = m.G5
	if i != bR {
		goto ac
	}
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aO != 0 {
		aa = aO
		goto aa
	}
	ab = 0
	E = ab
	j = ab
	k = ab
ad:
	bT = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[364])))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aS == 0 {
		goto ae
	}
	bV = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, C, aR)
	a = m.M
	l = bV
af:
	ad = 0
	if l == ad {
		ae = ad
		goto x
	}
	bX = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[364])))
	bY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aU == 0 {
		goto ag
	}
	bZ = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, B, aT)
	a = m.M
	n = bZ
ah:
	if n == 0 {
		ae = ad
		goto x
	}
	w = Fn12070(m, l, n)
	a = m.M
	if w != 0 {
		goto ai
	}
	ae = n
x:
	Fn11741(m, l)
	a = m.M
	Fn11741(m, ae)
	a = m.M
	b1 = m.G4
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = Fn11982(m, h, b2)
	a = m.M
	if b3 == 0 {
		goto aj
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aV
	if F == aV {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	b4 = m.G14
	aY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aY {
		goto ak
	}
	b5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b5))) = aY + 1
ak:
	Fn11976(m, h, j, E, k)
	a = m.M
	b6 = m.G14
	o = b6
	f = c
	goto a
J:
	Y = 2226
	Z = 0
	if 1073741823 < D {
		s = Y
		t = Z
		goto b
	}
	aK = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		s = Y
		t = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = Y
	t = Z
	goto b
K:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
al:
	aA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aA {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aA + 1
am:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	v = W
	aD = 3
	r = X
	aE = b + 64
	goto L
N:
	aJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aJ {
		aL = aJ
		goto O
	}
	s = 2227
	t = c
	goto b
Q:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	af = aN
	H = c
	ag = c
	goto w
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
an:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
ao:
	bS = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	E = i
	j = ac
	k = bS
	goto ad
ae:
	bW = m.Env.PyObject_GetAttr(m, C, aR)
	a = m.M
	l = bW
	goto af
aj:
	Fn11976(m, h, j, E, k)
	a = m.M
	s = 2230
	t = c
	goto b
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	G = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = E
	if G == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if k == 0 {
		o = w
		f = c
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		o = w
		f = c
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		o = w
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = w
	f = c
	goto a
ag:
	b0 = m.Env.PyObject_GetAttr(m, B, aT)
	a = m.M
	n = b0
	goto ah
}
