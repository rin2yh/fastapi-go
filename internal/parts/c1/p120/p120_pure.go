//go:build !arm64 && !amd64

package p120

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p119"
	"unsafe"
)

func Fn936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, aT, b, d, F, G, g, H, I, aU, B, C, J, K, L, aV int32
	var aW, h, N, O, P, Q, R, S, T, U, V, W, u, X, v, aX int32
	var aY, aZ, i, n, a0, a1, a2, Y, Z, aa, w, D, a3, a4, a5, ab int32
	var ac, a6, a7, j, ad, ae, r, a8, af, a9, ag, ba, bb, c, ah, ai int32
	var e, bc, aj, bd, be, ak, bf, bg, bh, bi, al, x, am, an, ao, ap int32
	var aq, ar, y, as, k, bj, at, bk, au, bl, bm, av, z, aw, ax, ay int32
	var az, aA, o, aB, aC, aD, aE, f, aF, E, aG, s, t, aH, aI, q int32
	var aJ, aK, aL, aM, aN, A, bn, bo, bp, aO, aP, aQ, aR, aS, p int32
	var bq int64
	_, _ = aZ, bp
	l = 0
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == l {
		p = l
		goto c
	}
	F = 1
	if F < l2 {
		goto w
	}
	G = F
x:
	g = m.Env.PyTuple_FromArray(m, l1+4, G+-1)
	a = m.M
	if g != 0 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		p = l
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I == 0 {
		aN = l
		goto g
	}
	p = l
c:
	m.G0 = b + 80
	return p
b:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aS = m.G1
	Fn780(m, aS+82858, 138, aS+2244)
	a = m.M
	p = l
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 106951
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, A+106331, b+32)
	a = m.M
	goto b
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = aN
	goto c
y:
	aU = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto k
	}
	if l2 == 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
z:
	K = 1
	if l2 < K {
		goto B
	}
	L = K
C:
	aV = m.G1
	aW = Fn927(m, l3, l1+l2<<2, b+64, d, b+60, L, B, aV+86808, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aW < 0 {
		goto D
	}
	if 0 < l2 {
		i = h
		goto e
	}
	N = (1 - l2) & 7
	if N == 0 {
		S = l2
		goto E
	}
	O = l2
	P = N
F:
	if h == 0 {
		goto j
	}
	Q = O + 1
	R = P + -1
	if R != 0 {
		O = Q
		P = R
		goto F
	}
	S = Q
E:
	if uint32(l2+6) < 7 {
		i = h
		goto e
	}
	T = S + -1
G:
	if h == 0 {
		goto j
	}
	U = T + 8
	if U != 0 {
		T = U
		goto G
	}
	i = h
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto H
	}
	a0 = m.G1
	a1 = m.G6
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.Env.PyErr_SetString(m, a2, a0+52997)
	a = m.M
	f = 139
a:
	aF = m.G1
	Fn780(m, aF+82858, f, aF+2244)
	a = m.M
	E = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG == E {
		q = E
		goto f
	}
	s = aG
	t = E
l:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		q = t
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		q = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	q = t
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		p = q
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		p = q
		goto c
	}
	aN = q
	goto g
w:
	G = l2
	goto x
k:
	if l2 < 1 {
		goto I
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	i = u
	goto e
B:
	L = l2
	goto C
D:
	if h == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 106951
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, v+106331, b)
	a = m.M
	goto b
H:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = b + 68
	aa = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[1])))
	D = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	if D != a3 {
		goto L
	}
	ab = 24
M:
	ac = *(*int32)(unsafe.Add(a, uint32(w+ab)))
	if ac == 0 {
		goto n
	}
	a6 = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, Z, -2147483646, 0)
	a = m.M
	j = a6
N:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	r = 139
	if j == 0 {
		f = r
		goto a
	}
	a8 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3])))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ag == 0 {
		goto O
	}
	ba = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, j, af)
	a = m.M
	c = ba
P:
	if c == 0 {
		o = j
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		goto Q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+64))
	if aj == 0 {
		goto R
	}
	bd = m.G1
	be = m.Env.Py_EnterRecursiveCall(m, bd+14034)
	a = m.M
	if be != 0 {
		o = e
		goto d
	}
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, g, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ak != 0 {
		x = ak
		goto q
	}
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf != 0 {
		o = e
		goto d
	}
	bg = m.G1
	bh = m.G24
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+53150)
	a = m.M
	o = e
d:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if c == 0 {
		f = r
		goto a
	}
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		f = r
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		f = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = r
	goto a
n:
	a7 = m.Env.PyObject_VectorcallDict(m, w, Z, int32(-2147483646), int32(0))
	a = m.M
	j = a7
	goto N
L:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if a4&8 == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ab = a5
	goto M
O:
	bb = m.Env.PyObject_GetAttr(m, j, af)
	a = m.M
	c = bb
	goto P
q:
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
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	y = 140
	as = 0
	k = m.Env.PyList_New(m, as)
	a = m.M
	if k == as {
		f = y
		goto a
	}
	bj = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if au == 0 {
		goto S
	}
	bl = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, i, at, k)
	a = m.M
	av = bl
T:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if av < 0 {
		goto U
	}
	if 1073741823 < z {
		goto v
	}
	aw = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		s = i
		t = ax
		goto l
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	s = i
	t = az
	goto l
R:
	al = m.Env.PyObject_Call(m, c, g, e)
	a = m.M
	if al == 0 {
		o = e
		goto d
	}
	x = al
	goto q
S:
	bm = m.Env.PyObject_SetAttr(m, i, at, k)
	a = m.M
	av = bm
	goto T
U:
	if 1073741823 < z {
		f = y
		goto a
	}
	aA = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		f = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = y
	goto a
}
func Fn972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, Q, aI, t, R, B, S, C, T, D, aJ, aK, E, U, F int32
	var V, u, aL, aM, aN, G, aO, aP, W, H, I, X, aQ, Y, Z, J int32
	var h, i, aR, aS, aT, aU, aa, aV, ab, c, aW, ac, aX, aY, d, K int32
	var L, aZ, p, a0, a1, N, a2, a3, a4, f, a5, a6, a7, a8, a9, O int32
	var ad, ae, af, ba, q, ag, ah, ai, bb, aj, ak, bc, al, am, P, g int32
	var an, ao, bd, be, j, ap, aq, ar, bf, bg, k, as, at, au, bh, bi int32
	var v, av, aw, l, n, o, ax, e, w, ay, az, x, aA, aB, r, y int32
	var bj, bk, bl, z, aC, aD, A, aE, aF, aG, s int32
	var bm int64
	_, _ = aN, bl
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	bm = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto o
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 62705
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29040
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, u+106331, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	aG = m.G1
	Fn780(m, aG+62647, 296, aG+2244)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto e
	}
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
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 62705
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29040
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, y+106331, b+32)
	a = m.M
	goto d
y:
	r = h + 2
	goto c
z:
	r = h + 3
	goto c
g:
	aV = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[7])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ac == 0 {
		goto A
	}
	aX = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	d = aX
B:
	K = 0
	L = 297
	if d == K {
		P = L
		goto k
	}
	aZ = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[8])))
	a0 = m.G5
	if p != a0 {
		goto C
	}
	a1 = m.G5
	if d != a1 {
		goto h
	}
	q = 1
i:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == 0 {
		goto D
	}
	bb = m.G33
	if ai != bb {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	e = c
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		s = e
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		s = e
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		s = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = e
	goto f
q:
	W = (2 - l2) & 3
	if W == 0 {
		J = l2
		goto F
	}
	H = l2
	I = b + 72 + l2<<2
	X = W
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if aQ == 0 {
		r = H
		goto c
	}
	Y = H + 1
	Z = X + -1
	if Z != 0 {
		H = Y
		I = I + 4
		X = Z
		goto G
	}
	J = Y
F:
	if uint32(l2+1) < 3 {
		goto g
	}
	h = J
	i = b + 72 + J<<2
H:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if aR == 0 {
		r = h
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aS != 0 {
		goto I
	}
	r = h + 1
	goto c
v:
	G = 0
	aO = m.G1
	aP = Fn927(m, l3, R, b+56, G, b+72, l2, t, aO+62705, G)
	a = m.M
	if aP < G {
		goto d
	}
	goto q
n:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto g
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aJ = m.G1
	aK = Fn927(m, l3, R, b+56, D, b+72, l2, t, aJ+62705, D)
	a = m.M
	if aK < D {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto o
I:
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aT == 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aU == 0 {
		goto z
	}
	aa = h + 4
	if aa != 2 {
		h = aa
		i = i + 16
		goto H
	}
	goto g
A:
	aY = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	d = aY
	goto B
b:
	Fn746(m, o)
	a = m.M
	Fn746(m, l)
	a = m.M
	ax = m.G1
	Fn780(m, ax+62647, n, ax+2244)
	a = m.M
	e = 0
	goto a
m:
	an = 299
	ao = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[9])))
	be = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[10])))
	j = m.Env.PyUnicode_Replace(m, g, bd, be, int32(-1))
	a = m.M
	if j != 0 {
		goto N
	}
	l = 0
	n = an
	o = g
	goto b
k:
	l = 0
	n = P
	o = K
	goto b
O:
	ba = m.Env.PyUnicode_Equal(m, d, p)
	a = m.M
	q = base.B2i32(ba != 0)
	goto i
h:
	f = m.Env.PyObject_RichCompare(m, d, p, int32(2))
	a = m.M
	if f != 0 {
		goto P
	}
	l = 0
	n = L
	o = d
	goto b
C:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G25
	if N == a2 {
		goto h
	}
	a3 = m.G27
	if N != a3 {
		goto Q
	}
	if d != p {
		goto h
	}
	q = 1
	goto i
Q:
	a4 = m.G33
	if N != a4 {
		goto h
	}
	if d != p {
		goto O
	}
	q = 1
	goto i
P:
	a5 = m.G26
	if f == a5 {
		goto r
	}
	a6 = m.G14
	if f == a6 {
		goto r
	}
	a7 = m.G5
	if f != a7 {
		goto R
	}
r:
	a8 = m.G26
	O = base.B2i32(f == a8)
S:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	af = 0
	if af <= O {
		q = O
		goto i
	}
	l = af
	n = L
	o = d
	goto b
R:
	a9 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	O = a9
	goto S
D:
	bc = m.G33
	if ai != bc {
		goto T
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		g = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
	g = c
	goto m
E:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak != 0 {
		e = ak
		goto a
	}
	P = 298
	goto k
T:
	am = m.Env.PyObject_Str(m, c)
	a = m.M
	if am != 0 {
		g = am
		goto m
	}
	P = 299
	goto k
N:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	ar = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[11])))
	bg = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[12])))
	k = m.Env.PyUnicode_Replace(m, j, bf, bg, int32(-1))
	a = m.M
	if k == 0 {
		l = j
		n = an
		o = K
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	au = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[13])))
	bi = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[14])))
	v = m.Env.PyUnicode_Replace(m, k, bh, bi, int32(-1))
	a = m.M
	if v == 0 {
		l = 0
		n = 300
		o = k
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		e = v
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = v
	goto a
}
func Fn1001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aI, b, aJ, C, D, R, E, aK, aL, r, v, aM, aN, aO, w int32
	var S, l, F, e, T, aP, aQ, U, x, aR, aS, aT, V, W, X, Y int32
	var y, aU, Z, G, d, z, h, f, aV, aW, aa, aX, H, ab, I, ac int32
	var J, ad, K, ae, af, aY, aZ, a0, ag, ah, ai, aj, L, A, c, ak int32
	var al, a1, am, a2, an, a3, a4, g, a5, s, a6, a7, N, a8, a9, ba int32
	var i, bb, bc, bd, be, bf, O, ao, ap, bg, t, aq, ar, bh, as, bi int32
	var at, bj, bk, n, bl, P, bm, bn, au, av, o, p, aw, ax, j, k int32
	var ay, az, aA, aB, aC, aD, aE, q, B, aF, aG, aH, u int32
	var bo int64
	_, _ = aO, aT
	Q = 0
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	aJ = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	if l3 == Q {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 20970
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 106951
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, x+106331, b)
	a = m.M
a:
	aH = m.G1
	Fn780(m, aH+20934, 473, aH+2244)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		u = q
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		u = q
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = q
	goto f
d:
	aE = m.G1
	Fn780(m, aE+20934, 475, aE+2244)
	a = m.M
	q = F
	goto c
b:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if k == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if j == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto d
k:
	h = G
	f = 0
l:
	if z != 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aV != aW {
		goto C
	}
	if aa <= h {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aX+h<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if ab < 1073741824 {
		J = H
		ad = ab
		goto r
	}
	K = H
s:
	A = h + 1
	c = K
D:
	if f == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	a1 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[7])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if an == 0 {
		goto E
	}
	a3 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	g = a3
F:
	if g != 0 {
		goto G
	}
	o = c
	p = 0
e:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		j = p
		k = d
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		j = p
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = p
	k = d
	goto b
H:
	Y = 0
	y = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if y != 0 {
		goto I
	}
	j = Y
	k = 0
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
	X = 0
	G = X
	d = l
	z = X
	goto k
K:
	if r == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
n:
	F = 0
	e = m.Env.PyList_New(m, F)
	a = m.M
	if e == F {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = m.G11
	if T == aP {
		goto L
	}
	aQ = m.G13
	if T != aQ {
		goto H
	}
L:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if U <= 1073741823 {
		goto J
	}
	G = 0
	d = l
	z = 0
	goto k
o:
	if l2 != 1 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	l = w
	goto n
p:
	E = 0
	aK = m.G1
	aL = Fn927(m, l3, l1+l2<<2, b+64, E, b+76, l2, C, aK+20970, E)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL < E {
		goto K
	}
	if l2 != 0 {
		l = r
		goto n
	}
	if r != 0 {
		l = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 20970
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 106951
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, v+106331, b+32)
	a = m.M
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto p
I:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	if Z == 0 {
		j = Y
		k = y
		goto b
	}
	G = -1
	d = y
	z = Z
	goto k
t:
	o = c
	p = n
	goto e
O:
	L = 0
	if f == L {
		j = L
		k = d
		goto b
	}
	o = f
	p = L
	goto e
g:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if f != 0 {
		goto P
	}
	q = e
	goto c
B:
	ae = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ae != 0 {
		A = h
		c = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto g
	}
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn804(m, af, aZ)
	a = m.M
	if a0 == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
	K = J
	goto s
C:
	if aa <= h {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		K = I
		goto s
	}
	J = I
	ad = ac
	goto r
P:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ai <= 1073741823) {
		q = e
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = e
	goto c
E:
	a4 = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	g = a4
	goto F
G:
	a5 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[15])))
	a6 = m.G5
	if s != a6 {
		goto Q
	}
	a7 = m.G5
	if g != a7 {
		goto h
	}
	t = 1
i:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if t == 0 {
		h = A
		f = c
		goto l
	}
	bh = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[15])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if at == 0 {
		goto R
	}
	bj = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	n = bj
S:
	if n != 0 {
		goto T
	}
	o = c
	p = 0
	goto e
U:
	bg = m.Env.PyUnicode_Equal(m, g, s)
	a = m.M
	t = base.B2i32(bg != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, g, s, int32(2))
	a = m.M
	if i == 0 {
		o = c
		p = g
		goto e
	}
	bb = m.G26
	if i == bb {
		goto w
	}
	bc = m.G14
	if i == bc {
		goto w
	}
	bd = m.G5
	if i != bd {
		goto V
	}
w:
	be = m.G26
	O = base.B2i32(i == be)
W:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if 0 <= O {
		t = O
		goto i
	}
	o = c
	p = g
	goto e
Q:
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = m.G25
	if N == a8 {
		goto h
	}
	a9 = m.G27
	if N != a9 {
		goto X
	}
	if g != s {
		goto h
	}
	t = 1
	goto i
X:
	ba = m.G33
	if N != ba {
		goto h
	}
	if g != s {
		goto U
	}
	t = 1
	goto i
V:
	bf = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	O = bf
	goto W
R:
	bk = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	n = bk
	goto S
T:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if !(bl <= P) {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = P + 1
		bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(bm+P<<2))) = n
		h = A
		f = c
		goto l
	}
	bn = m.Env.PyList_Append(m, e, n)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if bn == 0 {
		h = A
		f = c
		goto l
	}
	goto t
	goto t
}
func Fn1819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aG, b, aH, y, z, H, aI, aJ, f, t, aK, aL, aM, u, I int32
	var c, A, J, B, aN, aO, g, K, aP, aQ, l, L, N, O, P, Q int32
	var aR, C, aS, n, R, v, aT, aU, aV, S, T, U, aW, aX, aY, V int32
	var d, aZ, a0, D, E, W, X, Y, Z, o, i, aa, ab, p, ac, ad int32
	var ae, af, ag, ah, a1, ai, a2, a3, F, a4, a5, aj, a6, ak, a7, a8 int32
	var a9, ba, h, al, am, an, bb, bc, w, ao, ap, aq, ar, as, bd, be int32
	var bf, at, au, av, aw, ax, q, r, ay, j, k, az, aA, aB, aC, e int32
	var x, aD, aE, aF, s int32
	var bg int64
	_, _ = aM, aV
	G = 0
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aH = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == G {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 97142
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 106951
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+106331, b)
	a = m.M
a:
	aF = m.G1
	Fn1773(m, aF+97127, 25, aF+1457)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = e
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		s = e
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		s = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = e
	goto d
f:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if j == 0 {
		e = k
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		e = k
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		e = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = k
	goto b
c:
	ay = m.G1
	Fn1773(m, ay+97127, r, ay+1457)
	a = m.M
	j = q
	k = 0
	goto f
m:
	q = 0
	r = 31
	goto c
e:
	ax = m.G1
	Fn1773(m, ax+97127, 30, ax+1457)
	a = m.M
	e = 0
	goto b
x:
	if 1073741823 < B {
		goto e
	}
	aw = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = m.G32
	if aZ == a0 {
		goto y
	}
	o = d
	i = 0
	aa = b + 68
	ab = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	p = Fn1793(m, o, aa, ab)
	a = m.M
	if i == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	ag = 31
	if p != 0 {
		goto A
	}
	q = 0
	r = ag
	goto c
B:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto C
	}
	aW = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, U, aX)
	a = m.M
	if aY == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	V = Fn1814(m, C)
	a = m.M
	if V == 0 {
		goto m
	}
	d = V
	goto g
D:
	if f == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto E
	}
	J = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	B = J
E:
	aN = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[17])))
	if g == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
F:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[18])))
	l = m.Env.PyObject_VectorcallMethod(m, aQ, b+64, int32(-2147483647), g)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto o
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto p
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if l == 0 {
		goto e
	}
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[19])))
	C = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[20])))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aR, C, aS)
	a = m.M
	if n == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		d = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
	d = n
	goto g
j:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	c = u
	goto i
k:
	aI = m.G1
	aJ = Fn1813(m, l3, l1+l2<<2, b+64, b+60, l2, y, aI+97142)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ < 0 {
		goto D
	}
	if l2 != 0 {
		c = f
		goto i
	}
	if f != 0 {
		c = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 97142
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 106951
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, t+106331, b+32)
	a = m.M
	goto a
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto k
y:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
J:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	o = D
	i = E
	aa = b + 64
	ab = 2
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ah = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	ai = b + 68
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[22])))
	a3 = m.G33
	F = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if a2 != F {
		goto K
	}
	aj = 24
L:
	a6 = m.G33
	ak = *(*int32)(unsafe.Add(a, uint32(a6+aj)))
	if ak == 0 {
		goto r
	}
	a7 = m.G33
	a8 = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, a7, ai, -2147483646, 0)
	a = m.M
	h = a8
M:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if h != 0 {
		goto N
	}
	q = 0
	r = ag
	goto c
r:
	a9 = m.G33
	ba = m.Env.PyObject_VectorcallDict(m, a9, ai, int32(-2147483646), int32(0))
	a = m.M
	h = ba
	goto M
K:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if a4&8 == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	aj = a5
	goto L
N:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, bc, b+64, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if w == 0 {
		q = h
		r = 32
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	as = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[24])))
	be = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[25])))
	bf = m.Env.PyObject_SetItem(m, c, bd, be)
	a = m.M
	if !(0 <= bf) {
		q = h
		r = 33
		goto c
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		j = h
		k = at
		goto f
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	j = h
	k = av
	goto f
}
func Fn2235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bw, d, c, bx, by, bz, bA, bB, h, ak, bC, bD, bE, z, bF, bG int32
	var al, am, A, bH, an, B, C, V, ao, ap, bI, i, W, f, bJ, aq int32
	var bK, X, ar, Y, as, Z, at, aa, au, p, ab, av, aw, bL, bM, bN int32
	var q, ax, ay, az, aA, aB, aC, b, g, aD, aE, bO, bP, aF, aG, D int32
	var aH, bQ, aI, ac, aJ, aK, r, bR, bS, bT, bU, ad, aL, aM, bV, bW int32
	var bX, E, aN, ae, aO, aP, af, aQ, s, t, aR, aS, e, aT, aU, bY int32
	var ag, j, u, aV, bZ, b0, aW, aX, aY, aZ, a0, v, w, F, a1, a2 int32
	var G, a3, a4, ah, b1, a5, b2, a6, a7, H, a8, a9, x, y, ba, bb int32
	var bc, bd, b3, be, bf, b4, b5, b6, bg, bh, bi, bj, I, bk, J, K int32
	var L, N, O, P, Q, R, S, T, bl, bm, k, l, n, o, bn, bo int32
	var bp, bq, br, bs, bt, bu, ai, b7, bv, U, aj int32
	_, _, _, _ = bE, bU, bX, b6
	bw = m.G0
	d = bw - 64
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bx {
	case 0:
		goto E
	case 1:
		goto F
	default:
		aj = 0
	}
p:
	m.G0 = d + 64
	return aj
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2082(m, l0)
	a = m.M
	aj = U
	goto p
a:
	ai = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b7 == ai {
		U = ai
		goto c
	}
	bv = m.G1
	Fn2226(m)
	a = m.M
	Fn2071(m, bv+37055, 565, bv+2406)
	a = m.M
	U = ai
	goto c
d:
	if k == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if o == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
q:
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		k = P
		l = R
		n = S
		o = T
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		k = P
		l = R
		n = S
		o = T
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	k = P
	l = R
	n = S
	o = T
	goto d
k:
	if K == 0 {
		k = J
		l = L
		n = N
		o = O
		goto d
	}
	P = J
	Q = K
	R = L
	S = N
	T = O
	goto q
e:
	bk = 0
	J = b
	K = g
	L = bk
	N = bk
	O = I
	goto k
r:
	J = 0
	K = bg
	L = bh
	N = bi
	O = bj
	goto k
s:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	b3 = Fn2165(m)
	a = m.M
	if b3 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bb
	be = m.G1
	if j != 0 {
		goto H
	}
	bf = 29040
I:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = be + bf
	b4 = m.G34
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, be+55460, d+48)
	a = m.M
G:
	bg = g
	bh = j
	bi = 0
	bj = 0
	goto r
b:
	ba = 0
	bg = x
	bh = ba
	bi = ba
	bj = y
	goto r
u:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = m.G13
	if aE == bO {
		goto J
	}
	bP = m.G11
	if aE != bP {
		goto K
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aF != 2 {
		r = aF
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aH {
		aI = aG
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aH + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aI = bQ
L:
	ac = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aJ <= 1073741823 {
		aP = D
		af = ac
		aQ = aJ
		goto w
	}
	s = D
	t = ac
x:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		v = s
		w = t
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS == 0 {
		aY = b
		aZ = s
		a0 = t
		goto y
	}
	v = s
	w = t
f:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	if F == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if G == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	ah = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = m.Env.PyObject_Size(m, b1)
	a = m.M
	if a5 == -1 {
		x = g
		y = ah
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = m.Env.PyObject_Size(m, b2)
	a = m.M
	if a6 == -1 {
		x = g
		y = ah
		goto b
	}
	a7 = m.Env.PyLong_FromSsize_t(m, a6+a5)
	a = m.M
	if a7 == 0 {
		x = g
		y = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aj = a7
	goto p
g:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		U = az
		goto c
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	U = aB
	goto c
A:
	av = m.T0[ab].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if av != 0 {
		aC = au
		b = av
		g = p
		aD = ab
		goto u
	}
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		q = p
		goto g
	}
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = Fn2093(m, aw, bM)
	a = m.M
	if bN != 0 {
		goto M
	}
	x = p
	y = 0
	goto b
o:
	bJ = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if W != bJ {
		goto N
	}
	if aq <= i {
		q = f
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(bK+i<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if ar < 1073741824 {
		Z = X
		at = ar
		goto B
	}
	aa = X
C:
	aC = i + 1
	b = aa
	g = f
	aD = 0
	goto u
F:
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	if l2 == V {
		x = C
		y = V
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ap != 0 {
		au = ao
		p = C
		ab = ap
		goto A
	}
	bI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = ao
	W = bI
	f = C
	goto o
E:
	by = m.G5
	if l2 == by {
		goto O
	}
	if l2 == 0 {
		goto a
	}
	bz = m.G1
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+38697)
	a = m.M
	goto a
O:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 0 {
		ak = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = ak + 98141
		bC = m.G43
		bD = *(*int32)(unsafe.Add(a, uint32(bC)))
		bE = m.Env.PyErr_Format(m, bD, ak+10539, d)
		a = m.M
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bF = m.G11
	if z == bF {
		goto P
	}
	bG = m.G13
	if z != bG {
		goto Q
	}
P:
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		i = al
		W = z
		f = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = am + 1
	i = al
	W = z
	f = h
	goto o
Q:
	A = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if A == 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bH)+112))
	if an != 0 {
		au = -1
		p = A
		ab = an
		goto A
	}
	B = 0
	P = B
	Q = A
	R = B
	S = B
	T = B
	goto q
B:
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
	aa = Z
	goto C
N:
	if aq <= i {
		q = f
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f+i<<2+16)))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		aa = Y
		goto C
	}
	Z = Y
	at = as
	goto B
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	q = p
	goto g
y:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	v = aZ
	w = a0
	goto f
K:
	e = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if e != 0 {
		goto R
	}
	I = 0
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(af))) = aQ + 1
	s = aP
	t = af
	goto x
S:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
T:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= aO {
		s = E
		t = ae
		goto x
	}
	aP = E
	af = ae
	aQ = aO
	goto w
v:
	if r < 3 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	bR = m.G1
	bS = m.G34
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, bR+106415, d+16)
	a = m.M
	I = 0
	goto e
J:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK == 2 {
		goto S
	}
	r = aK
	goto v
U:
	ad = 0
	if r < ad {
		I = ad
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	aL = m.G1
	if r == 1 {
		goto V
	}
	aM = 29040
W:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aL + aM
	bV = m.G34
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, aL+55460, d+32)
	a = m.M
	I = ad
	goto e
V:
	aM = 106951
	goto W
R:
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
D:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bY)+112))
	j = m.T0[ag].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j == 0 {
		bb = 0
		goto s
	}
	u = m.T0[ag].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if u == 0 {
		bb = 1
		goto s
	}
	aV = 0
	bZ = m.T0[ag].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b0 = Fn2166(m, bZ, 2)
	a = m.M
	if b0 < aV {
		J = aV
		K = g
		L = j
		N = u
		O = e
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		v = j
		w = u
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		v = j
		w = u
		goto f
	}
	aY = e
	aZ = j
	a0 = u
	goto y
H:
	bf = 106951
	goto I
}
func Fn2400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aL, b, P, o, Q, A, R, B, S, C, T, D, aM, aN, E int32
	var U, F, V, G, W, p, aO, aP, aQ, H, aR, aS, X, Y, I, J int32
	var aT, K, L, f, g, aU, aV, aW, aX, Z, aY, h, aa, k, aZ, a0 int32
	var i, ab, ac, a1, a2, a3, ad, ae, af, a4, a5, ag, a6, a7, a8, c int32
	var ah, a9, ba, ai, aj, ak, bb, N, al, am, d, bc, bd, be, q, an int32
	var ao, ap, aq, ar, as, r, s, at, au, av, aw, e, ax, j, t, ay int32
	var az, u, aA, aB, v, aC, aD, l, w, bf, bg, bh, x, aE, aF, y int32
	var aG, aH, z, aI, aJ, aK, n int32
	var bi, bj int64
	_, _ = aQ, bh
	O = 0
	aL = m.G0
	b = aL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == O {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto k
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 64695
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29040
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+106331, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aK = m.G1
	Fn2266(m, aK+64561, 263, aK+777)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 64695
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29040
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, w+106331, b+32)
	a = m.M
	goto c
w:
	l = g + 2
	goto b
x:
	l = g + 3
	goto b
y:
	l = l2 + J
	goto b
f:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
z:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	i = m.Env.PyObject_VectorcallMethod(m, a0, b+64, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if i != 0 {
		goto A
	}
	e = 265
a:
	ax = m.G1
	Fn2266(m, ax+64561, e, ax+777)
	a = m.M
	j = 0
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		n = j
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		n = j
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		n = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = j
	goto e
p:
	X = 3
	Y = l2 & X
	if Y == X {
		L = l2
		goto B
	}
	I = b + 80 + l2<<2
	J = 0
C:
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if aT == 0 {
		goto y
	}
	K = J + 1
	if Y^K != 3 {
		I = I + 4
		J = K
		goto C
	}
	L = l2 + K
B:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + L<<2
	g = L
D:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU == 0 {
		l = g
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aV != 0 {
		goto E
	}
	l = g + 1
	goto b
t:
	H = 0
	aR = m.G1
	aS = Fn2356(m, l3, Q, b+64, H, b+80, l2, o, aR+64695, H)
	a = m.M
	if aS < H {
		goto c
	}
	goto p
k:
	if l2 != 3 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	aM = m.G1
	aN = Fn2356(m, l3, Q, b+64, D, b+80, l2, o, aM+64695, D)
	a = m.M
	if aN < D {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto p
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto l
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto m
E:
	aW = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aW == 0 {
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aX == 0 {
		goto x
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto D
	}
	goto f
A:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[29])))
	a3 = m.Env.PyObject_SetItem(m, k, a2, i)
	a = m.M
	if 0 <= a3 {
		goto L
	}
	r = i
	s = 265
M:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		e = s
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		e = s
		goto a
	}
	av = r
	aw = s
N:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	e = aw
	goto a
L:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = m.G9
	a5 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[29])))
	if af == a4 {
		goto O
	}
	a6 = m.G10
	if af != a6 {
		goto P
	}
O:
	a7 = Fn2392(m, k, ag)
	a = m.M
	c = a7
Q:
	ah = 266
	if c == 0 {
		e = ah
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G33
	if a9 != ba {
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = c
		goto S
	}
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	N = aj
	al = c
T:
	if 1073741823 < N {
		goto r
	}
	am = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	d = al
S:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[30])))
	be = m.Env.PyObject_SetItem(m, k, bd, d)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if be < 0 {
		goto U
	}
	if 1073741823 < q {
		goto s
	}
	an = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		j = ao
		goto o
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	j = aq
	goto o
P:
	a8 = m.Env.PyObject_GetItem(m, k, ag)
	a = m.M
	c = a8
	goto Q
R:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak == 0 {
		r = c
		s = 266
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	N = bb
	al = ak
	goto T
U:
	if 1073741823 < q {
		e = ah
		goto a
	}
	ar = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	as = 266
	if ar != 0 {
		e = as
		goto a
	}
	av = d
	aw = as
	goto N
}
func Fn3363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aI, b, N, n, O, x, P, y, Q, z, R, aJ, aK, A, S int32
	var B, T, C, U, o, aL, aM, aN, aO, aP, V, W, D, E, aQ, F int32
	var G, e, f, aR, aS, aT, aU, X, Y, aV, aW, H, aX, I, aY, i int32
	var Z, aa, aZ, a0, a1, ab, c, a2, a3, J, K, ac, ad, ae, af, j int32
	var g, ag, ah, d, ai, aj, ak, al, a4, am, a5, an, a6, a7, ao, p int32
	var ap, aq, ar, as, at, au, h, q, av, aw, r, ax, ay, s, az, aA int32
	var k, t, a8, a9, ba, u, aB, aC, v, aD, aE, w, aF, aG, aH, l int32
	var bb, bc int64
	_, _ = aN, ba
	L = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == L {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, o+106331, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aH = m.G1
	Fn3230(m, aH+85933, 75, aH+1058)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29040
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, t+106331, b+32)
	a = m.M
	goto c
x:
	k = f + 2
	goto b
y:
	k = f + 3
	goto b
z:
	k = l2 + E
	goto b
f:
	Y = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[33])))
	I = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34])))
	aY = *(*int32)(unsafe.Add(a, uint32(I)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aX, I, aY)
	a = m.M
	if i == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		c = i
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	c = i
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G32
	if a2 == a3 {
		goto B
	}
	j = c
	g = 0
	ag = b + 68
	ah = -2147483646
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = Fn3260(m, j, ag, ah)
	a = m.M
	if g == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if d == 0 {
		goto a
	}
	a4 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[35])))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if an == 0 {
		goto D
	}
	a6 = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, H, am, d)
	a = m.M
	ao = a6
E:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao < 0 {
		goto F
	}
	if 1073741823 < p {
		goto q
	}
	ap = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		h = aq
		goto r
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	h = as
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		l = h
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		l = h
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = h
	goto e
s:
	V = 3
	W = l2 & V
	if W == V {
		G = l2
		goto G
	}
	D = b + 80 + l2<<2
	E = 0
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aQ == 0 {
		goto z
	}
	F = E + 1
	if W^F != 3 {
		D = D + 4
		E = F
		goto H
	}
	G = l2 + F
G:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 80 + G<<2
	f = G
I:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR == 0 {
		k = f
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aS != 0 {
		goto J
	}
	k = f + 1
	goto b
u:
	aO = m.G1
	aP = Fn3343(m, l3, O, b+64, b+80, l2, n, aO+86808)
	a = m.M
	if aP < 0 {
		goto c
	}
	goto s
l:
	if l2 != 3 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aJ = m.G1
	aK = Fn3343(m, l3, O, b+64, b+80, l2, n, aJ+86808)
	a = m.M
	if aK < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
J:
	aT = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aT == 0 {
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aU == 0 {
		goto y
	}
	X = f + 4
	if X != 3 {
		e = e + 16
		f = X
		goto I
	}
	goto f
a:
	au = m.G1
	Fn3230(m, au+85933, 76, au+1058)
	a = m.M
	h = 0
	goto r
A:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto Q
	}
	aZ = m.G20
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, aa, a0)
	a = m.M
	if a1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ab = Fn3233(m, I)
	a = m.M
	if ab == 0 {
		goto a
	}
	c = ab
	goto o
B:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
S:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = J
	g = K
	ag = b + 64
	ah = 3
	goto C
D:
	a7 = m.Env.PyObject_SetAttr(m, H, am, d)
	a = m.M
	ao = a7
	goto E
F:
	if 1073741823 < p {
		goto a
	}
	at = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn3364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, z, aT, k, Q, A, R, B, S, C, T, D, U, aU, aV int32
	var E, V, F, W, G, X, H, Y, l, aW, aX, aY, aZ, a0, Z, aa int32
	var I, ab, J, a1, ac, ad, K, e, f, a2, a3, a4, a5, ae, af, ag int32
	var n, L, N, O, P, ah, a6, ai, aj, o, a7, a8, ak, al, am, an int32
	var c, ao, ap, aq, ar, a9, g, ba, bb, bc, bd, be, p, as, at, h int32
	var au, av, aw, ax, ay, az, d, q, aA, aB, r, aC, aD, s, aE, aF int32
	var t, aG, aH, i, u, bf, bg, bh, v, aI, aJ, w, aK, aL, x, aM int32
	var aN, y, aO, aP, aQ, j int32
	var aR, bi, bj int64
	_, _, _ = aY, a7, bh
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	z = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	Q = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 94439
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29040
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+106331, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	Fn3230(m, aQ+94103, 78, aQ+1058)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 94439
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+106331, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[39])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[40])))
	if ah < 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != 68 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[40]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+932404+aj<<2)+672))
	base.MemoryFill(m, o, int32(0), int32(68))
	a7 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
D:
	a9 = m.G2
	g = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	p = Fn3235(m, ba, a9+1660, bb, c, bc, bd, be)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		d = p
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = c
		az = p
		goto s
	}
	d = p
f:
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
		j = d
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		j = d
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	Z = 0
	aa = (Z - l2) & 3
	if aa == Z {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ab = aa
	J = l2
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a1 == 0 {
		i = J
		goto a
	}
	ac = J + 1
	ad = ab + -1
	if ad != 0 {
		I = I + 4
		ab = ad
		J = ac
		goto F
	}
	K = ac
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		i = f
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a3 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	aZ = m.G1
	a0 = Fn3343(m, l3, Q, b+64, b+96, l2, k, aZ+94439)
	a = m.M
	if a0 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aU = m.G1
	aV = Fn3343(m, l3, Q, b+64, b+96, l2, k, aU+94439)
	a = m.M
	if aV < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a4 == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a5 == 0 {
		goto y
	}
	ae = 4
	af = f + ae
	if af != ae {
		e = e + 16
		f = af
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	d = az
	goto f
j:
	au = m.G1
	Fn3230(m, au+94103, 78, au+1058)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		d = 0
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	ax = 0
	if aw != 0 {
		d = ax
		goto f
	}
	ay = h
	az = ax
	goto s
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ak = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto z
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto j
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
	goto j
}
func Fn4484(m *base.Module) int32 {
	a := m.M
	var Z, b, z, c, p, aa, ab, ac, ad, ae, A, f, af, ag, ah, ai int32
	var aj, ak, B, q, al, am, an, ao, ap, C, g, aq, ar, as, at, au int32
	var av, D, r, aw, ax, ay, az, aA, E, h, aB, aC, aD, aE, aF, aG int32
	var F, i, aH, aI, aJ, aK, aL, G, e, aM, aN, aO, aP, aQ, aR, aS int32
	var H, d, aT, aU, aV, I, aW, aX, aY, aZ, J, j, a0, a1, a2, a3 int32
	var a4, a5, K, k, a6, a7, a8, a9, ba, bb, L, l, bc, bd, be, bf int32
	var N, s, bg, bh, bi, bj, bk, O, n, bl, bm, bn, bo, P, t, bp int32
	var bq, br, bs, bt, Q, o, bu, bv, bw, bx, R, u, by, bz, bA, bB int32
	var bC, S, v, bD, bE, bF, bG, bH, T, U, V, x, W, y, X, Y int32
	var w int32
	var bI, bJ, bK, bL, bM, bN, bO, bP int64
	Z = m.G0
	b = Z - 112
	m.G0 = b
	z = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		w = z
		goto b
	}
	p = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	A = Fn4498(m, b+76, b+80, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	B = Fn4498(m, b+72, b+80, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))) = B
	if B == 0 {
		goto a
	}
	q = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[48])))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[60])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[61])))
	C = Fn4498(m, b+68, b+80, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[62]))) = C
	if C == 0 {
		goto a
	}
	g = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	D = Fn4498(m, b+64, b+80, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67]))) = D
	if D == 0 {
		goto a
	}
	r = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	az = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69])))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70])))
	E = Fn4498(m, b+60, b+80, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[71]))) = E
	if E == 0 {
		goto a
	}
	h = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	F = Fn4498(m, b+56, b+80, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76]))) = F
	if F == 0 {
		goto a
	}
	i = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	bI = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(bI, int64(32))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	G = Fn4498(m, b+52, b+80, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82]))) = G
	if G == 0 {
		goto a
	}
	e = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	H = Fn4498(m, b+48, b+80, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88]))) = H
	if H == 0 {
		goto a
	}
	d = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	bJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	J = Fn4498(m, b+44, b+80, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	K = Fn4498(m, b+40, b+80, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
	L = Fn4498(m, b+36, b+80, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103]))) = L
	if L == 0 {
		goto a
	}
	l = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	bc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	bL = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(bL, int64(32))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107])))
	N = Fn4498(m, b+32, b+80, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[108]))) = N
	if N == 0 {
		goto a
	}
	s = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	O = Fn4498(m, b+28, b+80, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[112]))) = O
	if O == 0 {
		goto a
	}
	n = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bl
	bN = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(bN, int64(32))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	bn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	P = Fn4498(m, b+24, b+80, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116]))) = P
	if P == 0 {
		goto a
	}
	t = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[48])))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[118])))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[119])))
	Q = Fn4498(m, b+20, b+80, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120]))) = Q
	if Q == 0 {
		goto a
	}
	o = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu
	bP = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(bP, int64(32))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	R = Fn4498(m, b+16, b+80, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124]))) = R
	if R == 0 {
		goto a
	}
	u = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[48])))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[126])))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	S = Fn4498(m, b+12, b+80, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[127]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129])))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[130])))
	T = Fn4498(m, b+8, b+80, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[131]))) = T
	if T == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		w = 0
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	x = 0
	if V == x {
		Y = x
		goto c
	}
	w = x
b:
	m.G0 = b + 112
	return w
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = Y
	goto b
a:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		w = z
		goto b
	}
	y = -1
	X = W + y
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		w = y
		goto b
	}
	Y = y
	goto c
}
func Fn5352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aJ, b, I, x, y, J, z, K, A, L, aK, aL, N, aM, O int32
	var aN, P, k, aO, B, aP, l, Q, C, D, R, n, S, aQ, T, aR int32
	var U, g, aS, V, W, aT, aU, aV, o, aW, f, h, i, d, aX, aY int32
	var aZ, X, Y, Z, p, E, a0, a1, a2, aa, ab, a3, a4, c, ac, ad int32
	var F, ae, G, a5, e, af, a6, a7, q, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, H, ar, as, at, au, j, av, aw, ax, ay, az, aA int32
	var aB, r, a8, a9, ba, s, aC, aD, t, aE, aF, u, aG, aH, aI, v int32
	var bb, bc int64
	_, _, _ = aS, aV, ba
	w = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == w {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29040
	aS = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	V = g + 7696
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto B
	}
	W = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, g+106331, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	aI = m.G1
	Fn5307(m, aI+84898, 128, aI+1509)
	a = m.M
	v = 0
g:
	m.G0 = b + 96
	return v
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29040
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, r+106331, b+32)
	a = m.M
	goto d
o:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto D
	}
	aX = m.G1
	aY = m.G6
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.Env.PyErr_SetString(m, aZ, aX+52997)
	a = m.M
a:
	au = m.G1
	Fn5307(m, au+84898, 154, au+1509)
	a = m.M
	j = 0
p:
	if f == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if i == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		v = j
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		v = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = j
	goto g
c:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = aW
	h = o
	goto o
j:
	switch l2 + -2 {
	case 0:
		C = w
		goto q
	case 1:
		goto E
	default:
		goto y
	}
k:
	aK = m.G1
	aL = Fn5347(m, l3, l1+l2<<2, b+64, b+80, l2, x, aK+86808)
	a = m.M
	if aL < 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		k = N
		goto F
	}
	aM = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < O {
		goto G
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = O + 1
G:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	k = P
F:
	if 1 < uint32(l2) {
		o = k
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aO == 0 {
		aB = l2
		goto n
	}
	B = l2 + 1
	if B == 2 {
		o = k
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+80+B<<2)))
	if aP == 0 {
		aB = B
		goto n
	}
	o = k
	goto c
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	goto k
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto l
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto m
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	if C != 0 {
		f = n
		h = C
		goto o
	}
	aQ = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < T {
		goto M
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = T + 1
M:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	o = U
	goto c
E:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	C = l
	goto q
z:
	V = g + 8377
	goto A
B:
	W = 2
	goto C
D:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = b + 68
	Z = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[134])))
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[135])))
	if E != a0 {
		goto P
	}
	aa = 24
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(p+aa)))
	if ab == 0 {
		goto r
	}
	a3 = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, Y, -2147483646, 0)
	a = m.M
	c = a3
R:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if c == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto S
	}
	ae = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	G = ae
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a5 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[136])))
	if e == 0 {
		goto T
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
U:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[137])))
	q = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483647), e)
	a = m.M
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
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if q == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		j = ao
		goto p
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	j = aq
	goto p
r:
	a4 = m.Env.PyObject_VectorcallDict(m, p, Y, int32(-2147483646), int32(0))
	a = m.M
	c = a4
	goto R
P:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if a1&8 == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aa = a2
	goto Q
T:
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		as = H
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar
V:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn6068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ar, b, as, y, z, G, at, au, i, q, av, aw, ax, r, H int32
	var h, ay, I, az, J, aA, s, aB, aC, aD, K, L, aE, g, j, aF int32
	var N, aG, O, aH, aI, c, P, Q, R, A, aJ, S, T, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, t, U, aV, u, B, V, e, aW int32
	var W, aX, X, aY, aZ, d, C, a0, Y, Z, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, v, bc, D, w, aa, f, ab, bd, be, ac, bf int32
	var bg, E, ad, ae, af, ag, ah, ai, k, l, n, aj, ak, al, am, an int32
	var o, x, ao, ap, aq, p int32
	var bh int64
	_, _ = ax, aD
	F = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	as = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	if l3 == F {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 90286
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 106951
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+106331, b)
	a = m.M
a:
	aq = m.G1
	Fn5981(m, aq+89505, 611, aq+1665)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
i:
	j = 0
	if g == j {
		k = j
		l = j
		n = j
		goto c
	}
	aF = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[140])))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if O == 0 {
		goto s
	}
	aH = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	c = aH
t:
	if c != 0 {
		goto u
	}
	P = 0
	k = g
	l = P
	n = P
c:
	Fn5952(m, k)
	a = m.M
	Fn5952(m, l)
	a = m.M
	Fn5952(m, n)
	a = m.M
	aj = m.G1
	Fn5981(m, aj+89505, 612, aj+1665)
	a = m.M
	o = j
v:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		p = o
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		p = o
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = o
	goto b
w:
	aE = m.Env.PyObject_GetAttr(m, h, I)
	a = m.M
	g = aE
	goto i
x:
	if i == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	ay = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[139])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if J == 0 {
		goto w
	}
	aA = m.T0[J].(func(*base.Module, int32, int32) int32)(m, h, I)
	a = m.M
	g = aA
	goto i
g:
	if l2 != 1 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	h = r
	goto d
h:
	at = m.G1
	au = Fn6038(m, l3, l1+l2<<2, b+64, b+60, l2, y, at+90286)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au < 0 {
		goto x
	}
	if l2 != 0 {
		h = i
		goto d
	}
	if i != 0 {
		h = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 90286
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, q+106331, b+32)
	a = m.M
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto h
A:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	o = ah
	goto v
s:
	aI = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	c = aI
	goto t
u:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G33
	if A != aJ {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S <= 1073741823 {
		goto C
	}
	e = c
e:
	aW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[142])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if X == 0 {
		goto D
	}
	aY = m.T0[X].(func(*base.Module, int32, int32) int32)(m, h, W)
	a = m.M
	d = aY
E:
	if d != 0 {
		goto F
	}
	ai = 0
G:
	k = e
	l = 0
	n = ai
	goto c
m:
	if 1073741823 < B {
		e = u
		goto e
	}
	V = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		e = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = u
	goto e
B:
	aK = m.G27
	if A != aK {
		goto H
	}
	aL = m.G27
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aN
n:
	if t != 0 {
		goto I
	}
	U = 0
	k = U
	l = c
	n = U
	goto c
C:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	u = c
	B = T
	goto m
H:
	aO = m.G25
	if A == aO {
		aP = m.G25
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
		aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aR
		goto n
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[141])))
	aU = m.Env.PyObject_Format(m, c, aT)
	a = m.M
	t = aU
	goto n
I:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	u = t
	B = aV
	goto m
D:
	aZ = m.Env.PyObject_GetAttr(m, h, W)
	a = m.M
	d = aZ
	goto E
F:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = m.G33
	if C != a0 {
		goto J
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y <= 1073741823 {
		goto K
	}
	f = d
f:
	ab = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = 2
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = 25
	af = 31
	ag = 7
	ah = Fn6061(m, b+64, bf+bg+E, ad<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(ad)>>(uint(E)%32))&ag|(ac<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(ac)>>(uint(E)%32))&ag))
	a = m.M
	if ah != 0 {
		goto A
	}
	ai = f
	goto G
o:
	if 1073741823 < D {
		f = w
		goto f
	}
	aa = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		f = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = w
	goto f
J:
	a1 = m.G27
	if C != a1 {
		goto L
	}
	a2 = m.G27
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = a4
p:
	if v != 0 {
		goto M
	}
	k = e
	l = d
	n = 0
	goto c
K:
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	D = Z
	w = d
	goto o
L:
	a5 = m.G25
	if C == a5 {
		a6 = m.G25
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
		a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		v = a8
		goto p
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[141])))
	bb = m.Env.PyObject_Format(m, d, ba)
	a = m.M
	v = bb
	goto p
M:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	D = bc
	w = v
	goto o
}
func Fn6700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aL, b, e, aM, aN, H, aO, aP, aQ, I, aR, u, aS, k, J int32
	var K, aT, aU, aV, L, f, aW, aX, v, w, N, O, P, Q, i, l int32
	var R, S, aY, aZ, a0, T, U, V, W, X, Y, t, d, Z, a1, a2 int32
	var a3, aa, a4, a5, a6, ab, a7, a8, a9, ac, ba, bb, bc, n, bd, be int32
	var bf, bg, x, o, ad, bh, y, bi, p, ae, af, bj, bk, bl, ag, ah int32
	var ai, g, bm, bn, z, A, aj, ak, al, am, an, q, j, ao, bo, bp int32
	var ap, h, aq, ar, as, at, B, bq, br, C, D, au, av, aw, ax, r int32
	var ay, E, az, bs, bt, bu, s, aA, aB, aC, aD, aE, F, aF, aG, aH int32
	var aI, bv, c, bw, aJ, bx, aK int32
	G = 0
	aL = m.G0
	b = aL - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aM {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aK = G
	}
v:
	m.G0 = b + 32
	return aK
i:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aK = bx
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto i
a:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bw == 0 {
		goto c
	}
	Fn6696(m, 0)
	a = m.M
	aJ = m.G1
	Fn6255(m, aJ+45924, c, aJ+2714)
	a = m.M
	goto c
w:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
d:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		goto c
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = aI + 1
	goto c
e:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = m.G32
	if aW == aX {
		goto x
	}
	i = 0
	l = f
	R = b | 4
	S = -2147483645
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	aY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	T = 0
	U = Fn6235(m, l, R, S, T)
	a = m.M
	if i == T {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if U != 0 {
		goto z
	}
	c = 175
	goto a
u:
	if l2 != 0 {
		goto d
	}
	c = 201
	goto a
t:
	aN = m.G5
	if l2 == aN {
		goto A
	}
	H = 174
	if l2 == 0 {
		c = H
		goto a
	}
	aO = m.G1
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+67988)
	a = m.M
	c = H
	goto a
A:
	I = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[145])))
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[146])))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aR, u, aS)
	a = m.M
	if k == 0 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		f = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	f = k
	goto e
B:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto k
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, K, aU)
	a = m.M
	if aV != 0 {
		goto C
	}
	c = 175
	goto a
k:
	L = Fn6258(m, u)
	a = m.M
	if L != 0 {
		f = L
		goto e
	}
	c = 175
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
x:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
D:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
E:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	i = w
	l = v
	R = b
	S = 4
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U
	t = 177
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		c = t
		goto a
	}
	Z = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[147])))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[148])))
	a3 = m.Env.PyDict_SetItem(m, d, a1, a2)
	a = m.M
	if a3 < 0 {
		goto b
	}
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[149])))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[150])))
	a6 = m.Env.PyDict_SetItem(m, d, a4, a5)
	a = m.M
	if a6 < 0 {
		goto b
	}
	ab = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[151])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[152])))
	a9 = m.Env.PyDict_SetItem(m, d, a7, a8)
	a = m.M
	if a9 < 0 {
		goto b
	}
	ac = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[153])))
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[154])))
	bc = m.Env.PyDict_SetItem(m, d, ba, bb)
	a = m.M
	if bc < 0 {
		goto b
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	x = Fn6233(m, n+816136, 8, bd, e, be, bf, bg)
	a = m.M
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	ad = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[145])))
	y = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[158])))
	bi = *(*int32)(unsafe.Add(a, uint32(y)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bh, y, bi)
	a = m.M
	if p == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		g = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	g = p
m:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bn = m.G32
	if bm == bn {
		goto G
	}
	an = b + 4
	q = g
	j = 0
	ao = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	ap = 0
	h = Fn6235(m, q, an, ao, ap)
	a = m.M
	if j == ap {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	B = 201
	if h == 0 {
		c = B
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = m.G32
	if bq == br {
		goto I
	}
	r = h
	ay = b | 4
	E = 0
	az = -2147483645
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	s = Fn6235(m, r, ay, az, 0)
	a = m.M
	Fn6160(m, E)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if s == 0 {
		c = B
		goto a
	}
	aC = Fn6701(m, l0, s, b+28)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if aC == 1 {
		goto w
	}
	if aC != 0 {
		c = B
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		c = t
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = t
	goto a
F:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto q
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, af, bk)
	a = m.M
	if bl != 0 {
		goto K
	}
	c = 201
	goto a
q:
	ag = Fn6258(m, y)
	a = m.M
	if ag != 0 {
		g = ag
		goto m
	}
	c = 201
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
G:
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aj {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aj + 1
L:
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	an = b
	q = z
	j = A
	ao = 3
	goto H
I:
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
N:
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
O:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	r = C
	ay = b
	E = D
	az = 4
	goto J
}
func Fn6710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aK, b, e, aL, aM, H, aN, aO, aP, I, aQ, u, aR, l, J int32
	var K, aS, aT, aU, L, g, aV, aW, v, w, N, O, P, Q, h, f int32
	var R, S, aX, aY, aZ, a0, k, T, U, V, W, X, Y, Z, aa, s int32
	var d, ab, a1, a2, a3, ac, a4, a5, a6, ad, a7, a8, a9, ae, ba, bb int32
	var bc, n, bd, be, bf, bg, x, o, t, bh, bi, i, bj, bk, y, z int32
	var af, ag, ah, ai, aj, p, A, ak, bl, bm, j, al, am, bn, bo, B int32
	var C, an, ao, ap, aq, q, D, ar, as, bp, bq, br, r, at, au, av int32
	var aw, ax, E, ay, az, aA, aB, bs, aC, aD, aE, aF, F, aG, aH, c int32
	var bt, aI, bu, aJ int32
	G = 0
	aK = m.G0
	b = aK - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto s
	case 1:
		goto t
	default:
		aJ = G
	}
u:
	m.G0 = b + 32
	return aJ
i:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aJ = bu
	goto u
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto i
a:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt == 0 {
		goto c
	}
	Fn6696(m, 0)
	a = m.M
	aI = m.G1
	Fn6255(m, aI+45924, c, aI+2714)
	a = m.M
	goto c
v:
	if f == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	F = 217
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		c = F
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		c = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = F
	goto a
b:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		c = s
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = s
	goto a
w:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
d:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		goto c
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = aB + 1
	goto c
f:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = m.G32
	if aV == aW {
		goto x
	}
	h = g
	f = 0
	R = b | 4
	S = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	a0 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[160])))
	if k == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
z:
	U = m.Env.PyObject_Vectorcall(m, h, R, S, k)
	a = m.M
	if f == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if U != 0 {
		goto A
	}
	c = 217
	goto a
t:
	if l2 != 0 {
		goto d
	}
	c = 227
	goto a
s:
	aM = m.G5
	if l2 == aM {
		goto B
	}
	H = 216
	if l2 == 0 {
		c = H
		goto a
	}
	aN = m.G1
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+67988)
	a = m.M
	c = H
	goto a
B:
	I = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[145])))
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[159])))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, u, aR)
	a = m.M
	if l == 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		g = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	g = l
	goto f
C:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto l
	}
	aS = m.G20
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, K, aT)
	a = m.M
	if aU != 0 {
		goto D
	}
	c = 217
	goto a
l:
	L = Fn6258(m, u)
	a = m.M
	if L != 0 {
		g = L
		goto f
	}
	c = 217
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
x:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
E:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
F:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	h = v
	f = w
	R = b
	S = 2
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = U
	s = 219
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		c = s
		goto a
	}
	ab = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[147])))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[148])))
	a3 = m.Env.PyDict_SetItem(m, d, a1, a2)
	a = m.M
	if a3 < 0 {
		goto b
	}
	ac = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[149])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[150])))
	a6 = m.Env.PyDict_SetItem(m, d, a4, a5)
	a = m.M
	if a6 < 0 {
		goto b
	}
	ad = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[151])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[152])))
	a9 = m.Env.PyDict_SetItem(m, d, a7, a8)
	a = m.M
	if a9 < 0 {
		goto b
	}
	ae = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[153])))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[154])))
	bc = m.Env.PyDict_SetItem(m, d, ba, bb)
	a = m.M
	if bc < 0 {
		goto b
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[162])))
	x = Fn6233(m, n+816168, 8, bd, e, be, bf, bg)
	a = m.M
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	t = 227
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[158])))
	i = Fn6228(m, bi)
	a = m.M
	if i == 0 {
		c = t
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = m.G32
	if bj == bk {
		goto G
	}
	aj = b + 4
	p = i
	A = 0
	ak = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	j = Fn6235(m, p, aj, ak, 0)
	a = m.M
	Fn6160(m, A)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if j == 0 {
		c = t
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bo = m.G32
	if bn == bo {
		goto I
	}
	q = j
	D = 0
	ar = b | 4
	as = -2147483645
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	bp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	r = Fn6235(m, q, ar, as, 0)
	a = m.M
	Fn6160(m, D)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		c = t
		goto a
	}
	av = Fn6701(m, l0, r, b+28)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if av == 1 {
		goto w
	}
	if av != 0 {
		c = t
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
G:
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
K:
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
L:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aj = b
	p = y
	A = z
	ak = 3
	goto H
I:
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = an + 1
M:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ao + 1
N:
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
	q = B
	D = C
	ar = b
	as = 4
	goto J
}
func Fn6783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aT, b, R, E, F, S, G, T, H, U, I, aU, aV, V, aW int32
	var W, aX, X, J, Y, aY, Z, aZ, aa, K, a0, t, a1, a2, a3, u int32
	var ab, ac, v, ad, ae, w, af, L, N, O, ag, a4, ah, a5, ai, P int32
	var a6, aj, a7, ak, h, i, al, x, Q, am, a8, an, ao, j, a9, k int32
	var ba, ap, aq, ar, bb, bc, bd, y, as, at, z, au, av, aw, be, ax int32
	var ay, az, aA, aB, c, aC, aD, aE, A, d, aF, bf, bg, bh, aG, bi int32
	var bj, bk, o, bl, bm, bn, bo, e, p, q, aH, aI, l, n, aJ, g int32
	var f, aK, aL, B, aM, aN, C, aO, aP, D, aQ, aR, r int32
	var bp, bq, aS int64
	_, _, _, _ = a3, a9, ba, bd
	s = 0
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == s {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto f
	}
	if E == 0 {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 45354
	ba = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	ap = k + 7696
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	if l2 < 1 {
		goto z
	}
	aq = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	if l2 < 1 {
		goto B
	}
	ar = k + 29040
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, k+106331, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aw = m.G1
	Fn6255(m, aw+45338, 853, aw+2714)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
b:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		r = f
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		r = f
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		r = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = f
	goto d
a:
	aJ = m.G1
	Fn6255(m, aJ+45338, l, aJ+2714)
	a = m.M
	g = n
	f = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aC {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aE + 1
F:
	A = 858
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		l = A
		n = c
		goto a
	}
	aF = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[167])))
	bg = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[159])))
	bh = m.Env.PyDict_SetItem(m, d, bf, bg)
	a = m.M
	if bh < 0 {
		goto k
	}
	aG = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[153])))
	bj = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[154])))
	bk = m.Env.PyDict_SetItem(m, d, bi, bj)
	a = m.M
	if bk < 0 {
		goto k
	}
	o = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[168])))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	e = Fn6233(m, o+816720, 8, bl, c, bm, bn, bo)
	a = m.M
	if e == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	if p == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= q {
		g = c
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		g = c
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		g = c
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = c
	f = e
	goto b
s:
	be = *(*int32)(unsafe.Add(a, uint32(x)+152))
	ax = m.T0[be].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if ax != 0 {
		c = ax
		goto r
	}
	ay = 853
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		l = ay
		n = az
		goto a
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	l = ay
	n = aB
	goto a
e:
	al = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[165])))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[166])))
	if am < 1 {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if a8 != 20 {
		goto s
	}
	an = m.G1
	ao = am + -1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[166]))) = ao
	j = *(*int32)(unsafe.Add(a, uint32(an+958820+ao<<2)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(j))) = aS
	a9 = m.Env.PyObject_Init(m, j, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	c = j
	goto r
m:
	switch l2 + -1 {
	case 0:
		L = 0
		N = s
		goto t
	case 1:
		ae = s
		goto u
	case 2:
		goto G
	default:
		goto w
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
n:
	I = 0
	aU = m.G1
	aV = Fn6687(m, l3, l1+l2<<2, b+64, I, b+80, l2, E, aU+45354, I)
	a = m.M
	if aV < I {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if V != 0 {
		J = V
		goto H
	}
	aW = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < W {
		goto I
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = W + 1
I:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	J = X
H:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y != 0 {
		K = Y
		goto J
	}
	aY = m.G14
	Z = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Z {
		goto K
	}
	aZ = m.G14
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Z + 1
K:
	aa = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	K = aa
J:
	if l2 != 0 {
		h = J
		i = K
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a0 != 0 {
		h = J
		i = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 45354
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 106951
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+106331, b+32)
	a = m.M
	goto f
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	goto n
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto o
v:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto p
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	if L != 0 {
		P = L
		goto P
	}
	a4 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ah {
		goto Q
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = ah + 1
Q:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	P = ai
P:
	if N != 0 {
		h = P
		i = N
		goto e
	}
	a6 = m.G14
	aj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < aj {
		goto R
	}
	a7 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a7))) = aj + 1
R:
	ak = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	h = P
	i = ak
	goto e
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	L = w
	N = ae
	goto t
G:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	ae = v
	goto u
x:
	ap = k + 8377
	goto y
z:
	aq = 1
	goto A
B:
	ar = k + 106951
	goto C
k:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		l = A
		n = c
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		l = A
		n = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = A
	n = c
	goto a
}
func Fn6860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[173])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70925
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, n+106331, b)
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
	Fn6255(m, aT+70747, 2091, aT+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 70925
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+106331, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[174])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[175])))
	if ak < 1 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a9 != 24 {
		goto r
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[175]))) = am
	g = *(*int32)(unsafe.Add(a, uint32(al+958820+am<<2)+uint32(_consts[176])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	p = Fn6695(m, bd, bc+3529, be, c, bf, bg, bh)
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
	a3 = Fn6687(m, l3, T, b+64, J, b+96, l2, l, a2+70925, J)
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
	aY = Fn6687(m, l3, T, b+64, E, b+96, l2, l, aX+70925, E)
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
	Fn6255(m, ax+70747, 2091, ax+2714)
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
func Fn6902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, B, aL, l, Q, C, R, D, S, E, T, F, aM, aN, G int32
	var aO, aP, aQ, aR, n, aS, aT, aU, H, aV, aW, U, V, I, J, aX int32
	var K, L, f, g, aY, aZ, a0, a1, W, o, X, a2, a3, a4, a5, a6 int32
	var Y, p, N, O, P, Z, a7, aa, ab, e, a8, a9, ac, ad, ae, af int32
	var c, ag, ah, ai, aj, ba, h, bb, bc, bd, be, bf, q, ak, al, i int32
	var am, an, ao, ap, aq, ar, d, r, as, at, s, au, av, t, aw, ax int32
	var u, ay, az, j, v, bg, bh, bi, w, aA, aB, x, aC, aD, y, aE int32
	var aF, z, aG, aH, aI, k int32
	var aJ, bj, bk, A int64
	_, _, _, _, _ = aR, aU, a6, a8, bi
	aK = m.G0
	b = aK - 144
	m.G0 = b
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	B = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	bj = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 65330
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 29040
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, n+106331, b+16)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if x == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if z == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aI = m.G1
	Fn6255(m, aI+65293, 2381, aI+2714)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v + 65330
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v + 29040
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+106331, b+64)
	a = m.M
	goto a
w:
	j = g + 2
	goto b
x:
	j = g + 3
	goto b
y:
	j = l2 + J
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if o != 0 {
		goto z
	}
	X = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X + 65330
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, X+96443, b+48)
	a = m.M
	goto a
q:
	U = 3
	V = l2 & U
	if V == U {
		L = l2
		goto A
	}
	I = b + 128 + l2<<2
	J = 0
B:
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if aX == 0 {
		goto y
	}
	K = J + 1
	if V^K != 3 {
		I = I + 4
		J = K
		goto B
	}
	L = l2 + K
A:
	if uint32(l2) < 3 {
		goto i
	}
	f = b + 128 + L<<2
	g = L
C:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY == 0 {
		j = g
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aZ != 0 {
		goto D
	}
	j = g + 1
	goto b
t:
	H = 0
	aV = m.G1
	aW = Fn6687(m, l3, Q, b+96, H, b+128, l2, l, aV+65330, H)
	a = m.M
	if aW < H {
		goto a
	}
	goto q
n:
	if l2 != 3 {
		goto v
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 65330
	aO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, G+96443, b)
	a = m.M
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	F = 0
	aM = m.G1
	aN = Fn6687(m, l3, Q, b+96, F, b+128, l2, l, aM+65330, F)
	a = m.M
	if aN < F {
		goto a
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto q
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	goto o
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = C
	goto p
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a0 == 0 {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a1 == 0 {
		goto x
	}
	W = g + 4
	if W != 3 {
		f = f + 16
		g = W
		goto C
	}
	goto i
z:
	Y = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[185])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	P = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[186])))
	if Z < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a7 != 32 {
		goto r
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[186]))) = ab
	e = *(*int32)(unsafe.Add(a, uint32(aa+958820+ab<<2)+uint32(_consts[187])))
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	a8 = m.Env.PyObject_Init(m, e, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aj + 1
L:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	q = Fn6695(m, bb, ba+3540, bc, c, bd, be, bf)
	a = m.M
	if q == 0 {
		i = c
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		d = q
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al == 0 {
		aq = c
		ar = q
		goto s
	}
	d = q
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if r == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if s == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t == 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto m
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if u == 0 {
		k = d
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		k = d
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = d
	goto d
s:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	d = ar
	goto e
j:
	am = m.G1
	Fn6255(m, am+65293, 2381, am+2714)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		d = 0
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	ap = 0
	if ao != 0 {
		d = ap
		goto e
	}
	aq = i
	ar = ap
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ac = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto H
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto j
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto j
}
func Fn6925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, z, aV, k, S, A, T, B, U, C, V, D, W, E, aW int32
	var aX, F, X, G, Y, H, Z, I, aa, l, aY, aZ, a0, J, a1, a2 int32
	var ab, ac, K, ad, L, a3, ae, af, N, e, f, a4, a5, a6, a7, ag int32
	var ah, ai, n, O, P, Q, R, aj, a8, ak, al, o, a9, ba, am, an int32
	var ao, ap, c, aq, ar, as, at, bb, g, bc, bd, be, bf, bg, p, au int32
	var av, h, aw, ax, ay, az, aA, aB, d, q, aC, aD, r, aE, aF, s int32
	var aG, aH, t, aI, aJ, i, u, bh, bi, bj, v, aK, aL, w, aM, aN int32
	var x, aO, aP, y, aQ, aR, aS, j int32
	var aT, bk, bl int64
	_, _, _ = a0, a9, bj
	aU = m.G0
	b = aU - 112
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	z = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	S = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70925
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29040
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, l+106331, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aS = m.G1
	Fn6255(m, aS+70819, 2547, aS+2714)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 70925
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+106331, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ai = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[191])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[192])))
	if aj < 1 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a8 != 96 {
		goto r
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[192]))) = al
	o = *(*int32)(unsafe.Add(a, uint32(ak+958820+al<<2)+uint32(_consts[193])))
	base.MemoryFill(m, o, int32(0), int32(96))
	a9 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = as + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = O
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
D:
	bb = m.G2
	g = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	p = Fn6695(m, bc, bb+3543, bd, c, be, bf, bg)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = p
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av == 0 {
		aA = c
		aB = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		j = d
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		j = d
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	ab = 0
	ac = (ab - l2) & 3
	if ac == ab {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ad = ac
	L = l2
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a3 == 0 {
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
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4 == 0 {
		i = f
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a5 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	J = 0
	a1 = m.G1
	a2 = Fn6687(m, l3, S, b+64, J, b+96, l2, k, a1+70925, J)
	a = m.M
	if a2 < J {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aW = m.G1
	aX = Fn6687(m, l3, S, b+64, E, b+96, l2, k, aW+70925, E)
	a = m.M
	if aX < E {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a6 == 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a7 == 0 {
		goto y
	}
	ag = 4
	ah = f + ag
	if ah != ag {
		e = e + 16
		f = ah
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	d = aB
	goto f
j:
	aw = m.G1
	Fn6255(m, aw+70819, 2547, aw+2714)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		d = 0
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	az = 0
	if ay != 0 {
		d = az
		goto f
	}
	aA = h
	aB = az
	goto s
r:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+152))
	am = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if am != 0 {
		c = am
		goto z
	}
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		h = an
		goto j
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	h = ap
	goto j
}
func Fn6941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, z, aV, k, S, A, T, B, U, C, V, D, W, E, aW int32
	var aX, F, X, G, Y, H, Z, I, aa, l, aY, aZ, a0, J, a1, a2 int32
	var ab, ac, K, ad, L, a3, ae, af, N, e, f, a4, a5, a6, a7, ag int32
	var ah, ai, n, O, P, Q, R, aj, a8, ak, al, o, a9, ba, am, an int32
	var ao, ap, c, aq, ar, as, at, bb, g, bc, bd, be, bf, bg, p, au int32
	var av, h, aw, ax, ay, az, aA, aB, d, q, aC, aD, r, aE, aF, s int32
	var aG, aH, t, aI, aJ, i, u, bh, bi, bj, v, aK, aL, w, aM, aN int32
	var x, aO, aP, y, aQ, aR, aS, j int32
	var aT, bk, bl int64
	_, _, _ = a0, a9, bj
	aU = m.G0
	b = aU - 112
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	z = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	S = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 45924
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29040
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, l+106331, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aS = m.G1
	Fn6255(m, aS+45662, 3178, aS+2714)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 45924
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+106331, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ai = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[196])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[197])))
	if aj < 1 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a8 != 112 {
		goto r
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[197]))) = al
	o = *(*int32)(unsafe.Add(a, uint32(ak+958820+al<<2)+uint32(_consts[198])))
	base.MemoryFill(m, o, int32(0), int32(112))
	a9 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = R
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = P
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = as + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = O
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
D:
	bb = m.G2
	g = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	p = Fn6695(m, bc, bb+3547, bd, c, be, bf, bg)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = p
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av == 0 {
		aA = c
		aB = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		j = d
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		j = d
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	ab = 0
	ac = (ab - l2) & 3
	if ac == ab {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ad = ac
	L = l2
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a3 == 0 {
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
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4 == 0 {
		i = f
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a5 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	J = 0
	a1 = m.G1
	a2 = Fn6687(m, l3, S, b+64, J, b+96, l2, k, a1+45924, J)
	a = m.M
	if a2 < J {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aW = m.G1
	aX = Fn6687(m, l3, S, b+64, E, b+96, l2, k, aW+45924, E)
	a = m.M
	if aX < E {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a6 == 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a7 == 0 {
		goto y
	}
	ag = 4
	ah = f + ag
	if ah != ag {
		e = e + 16
		f = ah
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	d = aB
	goto f
j:
	aw = m.G1
	Fn6255(m, aw+45662, 3178, aw+2714)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		d = 0
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	az = 0
	if ay != 0 {
		d = az
		goto f
	}
	aA = h
	aB = az
	goto s
r:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+152))
	am = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if am != 0 {
		c = am
		goto z
	}
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		h = an
		goto j
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	h = ap
	goto j
}
func Fn8118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, a6, b, U, V, h, a7, F, G, W, X, Y, a8, a9, e, Z int32
	var aa, ab, ac, ad, ae, af, ag, v, ah, f, i, ai, w, ba, bb, bc int32
	var aj, ak, al, d, am, an, ao, ap, bd, be, aq, ar, as, x, bf, at int32
	var H, c, y, j, k, bg, bh, au, bi, I, av, J, aw, ax, K, L int32
	var ay, az, bj, bk, bl, aA, aB, aC, aD, g, aE, aF, aG, bm, N, bn int32
	var s, aH, aI, bo, bp, bq, aJ, l, aK, aL, aM, aN, aO, aP, O, z int32
	var P, Q, aQ, aR, n, o, p, aS, aT, A, B, R, S, T, aU, q int32
	var t, r, aV, aW, aX, aY, C, aZ, a0, a1, a2, D, br, bs, bt, a3 int32
	var a4, a5, u int32
	var bu int64
	_, _ = bc, bt
	E = 0
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	U = 1
	if U < l2 {
		goto A
	}
	V = U
B:
	h = m.Env.PyTuple_FromArray(m, l1+4, V+-1)
	a = m.M
	if h == 0 {
		u = E
		goto b
	}
	a7 = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto k
	}
	if l2 == 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
C:
	X = 1
	if l2 < X {
		goto E
	}
	Y = X
F:
	a8 = m.G1
	a9 = Fn8089(m, l3, l1+l2<<2, b+64, b+76, Y, F, a8+11087)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a9 < 0 {
		goto G
	}
	if 0 < l2 {
		f = e
		goto d
	}
	Z = (1 - l2) & 7
	if Z == 0 {
		ae = l2
		goto H
	}
	aa = l2
	ab = Z
I:
	if e == 0 {
		goto l
	}
	ac = aa + 1
	ad = ab + -1
	if ad != 0 {
		aa = ac
		ab = ad
		goto I
	}
	ae = ac
H:
	if uint32(l2+6) < 7 {
		f = e
		goto d
	}
	af = ae + -1
J:
	if e == 0 {
		goto l
	}
	ag = af + 8
	if ag != 0 {
		af = ag
		goto J
	}
	f = e
d:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i != 0 {
		goto K
	}
	ai = 0
	R = 132
	S = ai
	T = ai
m:
	aU = m.G1
	Fn8042(m, aU+11073, R, aU+1882)
	a = m.M
	q = S
	t = 0
	r = T
n:
	if r == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	if q == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		u = t
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		u = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	u = t
b:
	m.G0 = b + 80
	return u
A:
	V = l2
	goto B
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	a5 = m.G1
	Fn8042(m, a5+11073, 121, a5+1882)
	a = m.M
	u = E
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 11087
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 106951
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+106331, b+32)
	a = m.M
	goto a
K:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
L:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f
	d = m.Env.PyNumber_Add(m, i, h)
	a = m.M
	if d != 0 {
		goto M
	}
	am = 0
	O = 132
	z = i
	P = am
	Q = am
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if P == 0 {
		A = O
		B = Q
		goto h
	}
	n = O
	o = P
	p = Q
i:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		A = n
		B = p
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		A = n
		B = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	A = n
	B = p
h:
	R = A
	S = B
	T = d
	goto m
G:
	if e == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 11087
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 106951
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, w+106331, b)
	a = m.M
	goto a
k:
	if l2 < 1 {
		goto O
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	f = v
	goto d
E:
	Y = l2
	goto F
M:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G11
	if ap == bd {
		goto Q
	}
	be = m.G13
	if ap != be {
		goto R
	}
Q:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		H = aq
		c = d
		y = aq
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
	as = 0
	H = as
	c = d
	y = as
r:
	j = H
	k = 0
S:
	if y != 0 {
		goto T
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = m.G11
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bg != bh {
		goto U
	}
	if au <= j {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(bi+j<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	if av < 1073741824 {
		ax = av
		K = I
		goto s
	}
	L = I
t:
	aD = j + 1
	g = L
V:
	if k == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aG = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[203])))
	N = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[204])))
	bn = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bm, N, bn)
	a = m.M
	if s == 0 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		l = s
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aH + 1
	l = s
u:
	aK = m.Env.PyObject_IsInstance(m, g, l)
	a = m.M
	if aK != -1 {
		goto X
	}
	O = 134
	z = l
	P = c
	Q = g
	goto N
R:
	x = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if x == 0 {
		R = 133
		S = 0
		T = d
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bf)+112))
	if at != 0 {
		H = -1
		c = x
		y = at
		goto r
	}
	n = 133
	o = x
	p = 0
	goto i
v:
	n = 134
	o = c
	p = g
	goto i
w:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aN + 1
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	q = g
	t = g
	r = d
	goto n
c:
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
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
Z:
	q = k
	t = f
	r = d
	goto n
T:
	ay = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ay != 0 {
		aD = j
		g = ay
		goto V
	}
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto c
	}
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = Fn8105(m, az, bk)
	a = m.M
	if bl != 0 {
		goto aa
	}
	n = 133
	o = c
	p = k
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(K))) = ax + 1
	L = K
	goto t
U:
	if au <= j {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aw {
		L = J
		goto t
	}
	ax = aw
	K = J
	goto s
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
W:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ab
	}
	bo = m.G20
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aI, bp)
	a = m.M
	if bq == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aJ = Fn8044(m, N)
	a = m.M
	if aJ == 0 {
		goto v
	}
	l = aJ
	goto u
X:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if aK != 0 {
		j = aD
		k = g
		goto S
	}
	goto w
	goto w
}
func Fn8359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, z, aT, k, Q, A, R, B, S, C, T, D, U, aU, aV int32
	var E, V, F, W, G, X, H, Y, l, aW, aX, aY, aZ, a0, Z, aa int32
	var I, ab, J, a1, ac, ad, K, e, f, a2, a3, a4, a5, ae, af, ag int32
	var n, L, N, O, P, ah, a6, ai, aj, o, a7, a8, ak, al, am, an int32
	var c, ao, ap, aq, ar, a9, g, ba, bb, bc, bd, be, p, as, at, h int32
	var au, av, aw, ax, ay, az, d, q, aA, aB, r, aC, aD, s, aE, aF int32
	var t, aG, aH, i, u, bf, bg, bh, v, aI, aJ, w, aK, aL, x, aM int32
	var aN, y, aO, aP, aQ, j int32
	var aR, bi, bj int64
	_, _, _ = aY, a7, bh
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	z = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	Q = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70925
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29040
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+106331, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	Fn8159(m, aQ+70717, 140, aQ+1010)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 70925
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+106331, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[208])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[209])))
	if ah < 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != 72 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[209]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+977172+aj<<2)+2120))
	base.MemoryFill(m, o, int32(0), int32(72))
	a7 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
D:
	a9 = m.G2
	g = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
	p = Fn8348(m, ba, a9+4666, bb, c, bc, bd, be)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		d = p
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = c
		az = p
		goto s
	}
	d = p
f:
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
		j = d
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		j = d
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	Z = 0
	aa = (Z - l2) & 3
	if aa == Z {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ab = aa
	J = l2
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a1 == 0 {
		i = J
		goto a
	}
	ac = J + 1
	ad = ab + -1
	if ad != 0 {
		I = I + 4
		ab = ad
		J = ac
		goto F
	}
	K = ac
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		i = f
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a3 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	aZ = m.G1
	a0 = Fn8325(m, l3, Q, b+64, b+96, l2, k, aZ+70925)
	a = m.M
	if a0 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aU = m.G1
	aV = Fn8325(m, l3, Q, b+64, b+96, l2, k, aU+70925)
	a = m.M
	if aV < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a4 == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a5 == 0 {
		goto y
	}
	ae = 4
	af = f + ae
	if af != ae {
		e = e + 16
		f = af
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	d = az
	goto f
j:
	au = m.G1
	Fn8159(m, au+70717, 140, au+1010)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		d = 0
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	ax = 0
	if aw != 0 {
		d = ax
		goto f
	}
	ay = h
	az = ax
	goto s
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ak = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto z
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto j
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
	goto j
}
func Fn9154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, e, C, O, a2, a3, a4, P, Q, q, R, a5, S, T, U, a6 int32
	var V, W, G, a7, a8, X, Y, H, a9, ba, d, I, bb, bc, b, Z int32
	var bd, aa, be, ab, bf, bg, c, J, v, ac, ad, ae, bh, K, bi, w int32
	var af, ag, bj, bk, bl, ah, u, bm, bn, L, ai, aj, ak, al, am, an int32
	var ao, r, ap, bo, bp, bq, s, aq, br, bs, D, ar, as, at, au, av int32
	var aw, ax, ay, i, j, bt, az, bu, bv, bw, E, k, N, bx, aA, by int32
	var bz, aB, bA, bB, bC, bD, aC, aD, aE, aF, aG, aH, l, n, o, p int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, f, g, h, x, y, z int32
	var aS, A, F, B, aT, aU, aV, aW, aX, aY, aZ, a0, t int32
	_ = bw
	a1 = m.G0
	e = a1 - 32
	m.G0 = e
	if l2 == 0 {
		goto l
	}
	C = 0
	O = m.Env.PyDict_Size(m, l2)
	a = m.M
	if O < C {
		t = C
		goto b
	}
	if O == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+87)))
	if a3&4 != 0 {
		goto y
	}
	a4 = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if a4 == 0 {
		t = C
		goto b
	}
y:
	P = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if P == 0 {
		t = C
		goto b
	}
	q = P
z:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + 1
A:
	a5 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	T = 0
	U = 1185
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[215])))
	V = m.Env.PyDict_Contains(m, q, a6)
	a = m.M
	if T <= V {
		goto B
	}
	W = 0
	x = W
	y = U
	z = W
d:
	aS = m.G1
	Fn8845(m, aS+41474, y, aS+1770)
	a = m.M
	A = x
	F = T
	B = z
C:
	if A == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	if B == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		t = F
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		t = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	t = F
b:
	m.G0 = e + 32
	return t
l:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q != 0 {
		q = Q
		goto z
	}
	t = 0
	goto b
B:
	if V == 1 {
		goto D
	}
	G = 0
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[225])))
	X = m.Env.PyDict_Contains(m, q, a8)
	a = m.M
	if X < G {
		x = G
		y = U
		z = G
		goto d
	}
	Y = 0
	if X != 1 {
		i = Y
		j = Y
		goto e
	}
D:
	H = 0
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[216])))
	d = Fn8827(m, ba, H, H)
	a = m.M
	if d != 0 {
		goto E
	}
	x = H
	y = 1186
	z = 0
	goto d
a:
	x = h
	y = g
	z = f
	goto d
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		f = i
		g = E
		h = j
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		f = i
		g = E
		h = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = i
	g = E
	h = j
	goto a
i:
	A = j
	F = aD
	B = i
	goto C
c:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	if o == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if l == 0 {
		f = b
		g = n
		h = d
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		f = b
		g = n
		h = d
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		f = b
		g = n
		h = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = b
	g = n
	h = d
	goto a
o:
	l = aG
	n = aH
	o = 0
	p = ao
	goto c
F:
	aG = r
	aH = 1188
	goto o
e:
	bt = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if bt != 0 {
		goto G
	}
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 73424
	bu = m.G17
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, az+67398, e)
	a = m.M
	f = i
	g = 1195
	h = j
	goto a
E:
	I = 0
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[217])))
	b = Fn8827(m, bc, I, I)
	a = m.M
	if b == 0 {
		x = d
		y = 1187
		z = I
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
H:
	bd = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[218])))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ab == 0 {
		goto I
	}
	bf = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	c = bf
J:
	J = 0
	v = 1194
	if c != 0 {
		goto K
	}
	ac = 0
	l = ac
	n = v
	o = J
	p = ac
	goto c
I:
	bg = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	c = bg
	goto J
K:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
L:
	ae = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[219])))
	K = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[220])))
	bi = *(*int32)(unsafe.Add(a, uint32(K)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bh, K, bi)
	a = m.M
	if w == 0 {
		goto M
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		u = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
	u = w
p:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	L = m.Env.PyObject_VectorcallMethod(m, bn, e+16, int32(-2147483646), int32(0))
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
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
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
	ao = 0
	if L != 0 {
		goto N
	}
	aG = 0
	aH = v
	goto o
M:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto t
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ag, bk)
	a = m.M
	if bl != 0 {
		goto O
	}
	l = c
	n = v
	o = J
	p = c
	goto c
t:
	ah = Fn8843(m, K)
	a = m.M
	if ah != 0 {
		u = ah
		goto p
	}
	l = c
	n = v
	o = J
	p = c
	goto c
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
N:
	r = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if r == 0 {
		l = 0
		n = v
		o = L
		p = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	ap = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	bp = m.G49
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bq
	s = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[223])))
	if s == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
P:
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[224])))
	D = m.Env.PyObject_VectorcallMethod(m, bs, e+16, int32(-2147483645), s)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if D == 0 {
		f = b
		g = 1188
		h = d
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		i = b
		j = d
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ay
	if ay != 0 {
		i = b
		j = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	i = b
	j = d
	goto e
G:
	E = 1195
	k = m.Env.PyDict_Copy(m, q)
	a = m.M
	if k == 0 {
		f = i
		g = E
		h = j
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+64))
	if aA == 0 {
		goto Q
	}
	by = m.G1
	bz = m.Env.Py_EnterRecursiveCall(m, by+14034)
	a = m.M
	if bz != 0 {
		goto f
	}
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, N, l1, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aB != 0 {
		aD = aB
		goto x
	}
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA != 0 {
		goto f
	}
	bB = m.G1
	bC = m.G24
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.Env.PyErr_SetString(m, bD, bB+53150)
	a = m.M
	goto f
x:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto i
Q:
	aC = m.Env.PyObject_Call(m, N, l1, k)
	a = m.M
	if aC == 0 {
		goto f
	}
	aD = aC
	goto x
}
func Fn9378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aK, b, aL, A, B, J, aM, aN, h, u, aO, aP, aQ, v, K int32
	var n, aR, aS, aT, L, aU, C, aV, o, N, w, aW, aX, aY, O, P int32
	var Q, aZ, a0, a1, R, a2, D, a3, p, S, T, a4, a5, a6, U, d int32
	var a7, V, a8, W, a9, ba, f, x, X, bb, bc, E, F, Y, Z, aa int32
	var ab, q, ac, j, ad, ae, af, ag, ah, ai, aj, ak, al, e, bd, am int32
	var be, an, bf, bg, g, y, ao, bh, bi, G, H, ap, aq, ar, as, r int32
	var at, k, au, av, aw, ax, ay, az, s, bj, bk, bl, l, aA, aB, aC int32
	var aD, aE, aF, aG, c, aH, i, z, aI, aJ, t int32
	var bm int64
	_, _ = aQ, aY
	I = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aL = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == I {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 79378
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 106951
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, w+106331, b)
	a = m.M
b:
	al = m.G1
	Fn9189(m, al+79373, 245, al+3054)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		t = i
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		t = i
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		t = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = i
	goto c
a:
	aH = m.G1
	Fn9189(m, aH+79373, c, aH+3054)
	a = m.M
	i = 0
	goto d
k:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	c = aF
	goto a
x:
	if y <= 1073741823 {
		goto y
	}
	c = 247
	goto a
l:
	bj = m.G5
	bk = m.G26
	bl = m.G14
	if s == bj {
		goto z
	}
	l = bk
A:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aA + 1
B:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		i = l
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		i = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = l
	goto d
e:
	bd = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[229])))
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if an == 0 {
		goto C
	}
	bf = m.T0[an].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	g = bf
D:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto x
	}
	if 1073741823 < y {
		goto m
	}
	ao = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G32
	if bh == bi {
		goto E
	}
	r = g
	at = b + 60
	k = 0
	au = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	av = Fn9182(m, r, at, au)
	a = m.M
	if k == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if av != 0 {
		s = av
		goto l
	}
	c = 247
	goto a
G:
	a2 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[228])))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, L, D, a3)
	a = m.M
	if p == 0 {
		goto H
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		d = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = S + 1
	d = p
o:
	a7 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[229])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if W == 0 {
		goto I
	}
	a9 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	f = a9
J:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto K
	}
	if 1073741823 < x {
		goto p
	}
	X = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = m.G32
	if bb == bc {
		goto L
	}
	q = f
	ac = b + 60
	j = 0
	ad = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	ae = Fn9182(m, q, ac, ad)
	a = m.M
	if j == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if ae != 0 {
		s = ae
		goto l
	}
	c = 249
	goto a
N:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto r
	}
	aZ = m.G20
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, Q, a0)
	a = m.M
	if a1 != 0 {
		goto O
	}
	c = 247
	goto a
P:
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
h:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+87)))
	aT = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[227])))
	if aS&8 == 0 {
		goto G
	}
	aU = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[230])))
	aV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, L, C, aV)
	a = m.M
	if o == 0 {
		goto N
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		e = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
	e = o
	goto e
i:
	if l2 != 1 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	n = v
	goto h
j:
	aM = m.G1
	aN = Fn9340(m, l3, l1+l2<<2, b+56, b+52, l2, A, aM+79378)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < 0 {
		goto P
	}
	if l2 != 0 {
		n = h
		goto h
	}
	if h != 0 {
		n = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 79378
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 106951
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+106331, b+32)
	a = m.M
	goto b
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < J {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = J + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
r:
	R = Fn9196(m, C)
	a = m.M
	if R != 0 {
		e = R
		goto e
	}
	c = 247
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
H:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto s
	}
	a4 = m.G20
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, T, a5)
	a = m.M
	if a6 != 0 {
		goto S
	}
	c = 249
	goto a
s:
	U = Fn9196(m, D)
	a = m.M
	if U != 0 {
		d = U
		goto o
	}
	c = 249
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
I:
	ba = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	f = ba
	goto J
K:
	if x <= 1073741823 {
		goto T
	}
	c = 249
	goto a
L:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
U:
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
V:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	q = E
	ac = b + 56
	j = F
	ad = 2
	goto M
T:
	aj = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	ak = 249
	if aj == 0 {
		aF = ak
		aG = d
		goto k
	}
	c = ak
	goto a
C:
	bg = m.Env.PyObject_GetAttr(m, e, am)
	a = m.M
	g = bg
	goto D
E:
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
W:
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aq + 1
X:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	r = G
	at = b + 56
	k = H
	au = 2
	goto F
z:
	l = bl
	goto A
y:
	aD = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	aE = 247
	if aD != 0 {
		c = aE
		goto a
	}
	aF = aE
	aG = e
	goto k
}
func Fn9607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, L, aK, q, N, A, O, B, P, aL, aM, C, Q, D, R int32
	var r, aN, aO, aP, aQ, aR, S, E, F, T, aS, U, V, G, f, g int32
	var aT, aU, aV, aW, W, j, d, aX, aY, X, s, Y, aZ, a0, a1, a2 int32
	var t, Z, aa, ab, a3, H, a4, k, ac, ad, a5, a6, a7, ae, c, af int32
	var l, a8, a9, I, J, ag, ah, ai, aj, n, h, ak, al, ba, bb, u int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, K, ax, ay, e, az int32
	var i, v, aA, aB, w, aC, aD, o, x, bc, bd, be, y, aE, aF, z int32
	var aG, aH, aI, p int32
	var bf int64
	_, _ = aP, be
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	L = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bf = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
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
	N = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 56976
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29040
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+106331, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aI = m.G1
	Fn9529(m, aI+56970, 133, aI+2456)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 56976
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29040
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, x+106331, b+32)
	a = m.M
	goto c
z:
	o = f + 2
	goto b
A:
	o = f + 3
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = m.G11
	if aX != aY {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X <= s {
		goto m
	}
	if s <= X>>1 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ+s<<2))) = j
g:
	ab = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[233])))
	H = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[234])))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a3, H, a4)
	a = m.M
	if k == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		c = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	c = k
n:
	af = m.Env.PyObject_Size(m, d)
	a = m.M
	if af == -1 {
		goto o
	}
	l = m.Env.PyLong_FromSsize_t(m, af+-1)
	a = m.M
	if l == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G32
	if a8 == a9 {
		goto E
	}
	n = c
	h = 0
	ak = b + 64 | 4
	al = -2147483645
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	u = Fn9528(m, n, ak, al)
	a = m.M
	if h == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if u != 0 {
		goto G
	}
	e = 136
a:
	az = m.G1
	Fn9529(m, az+56970, e, az+2456)
	a = m.M
	i = 0
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = i
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		p = i
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = i
	goto e
s:
	S = (2 - l2) & 3
	if S == 0 {
		G = l2
		goto H
	}
	E = l2
	F = b + 56 + l2<<2
	T = S
I:
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if aS == 0 {
		o = E
		goto b
	}
	U = E + 1
	V = T + -1
	if V != 0 {
		E = U
		F = F + 4
		T = V
		goto I
	}
	G = U
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = G
	g = b + 56 + G<<2
J:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		o = f
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aU != 0 {
		goto K
	}
	o = f + 1
	goto b
w:
	aQ = m.G1
	aR = Fn9608(m, l3, N, b+64, b+56, l2, q, aQ+56976)
	a = m.M
	if aR < 0 {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aL = m.G1
	aM = Fn9608(m, l3, N, b+64, b+56, l2, q, aL+56976)
	a = m.M
	if aM < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto l
K:
	aV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV == 0 {
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aW == 0 {
		goto A
	}
	W = f + 4
	if W != 2 {
		f = W
		g = g + 16
		goto J
	}
	goto f
B:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483646), int32(0))
	a = m.M
	if t != 0 {
		goto P
	}
	e = 135
	goto a
m:
	a0 = m.Env.PyList_Append(m, d, j)
	a = m.M
	if 0 <= a0 {
		goto g
	}
	e = 135
	goto a
P:
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto g
D:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto t
	}
	a5 = m.G20
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ad, a6)
	a = m.M
	if a7 != 0 {
		goto Q
	}
	e = 136
	goto a
t:
	ae = Fn9538(m, H)
	a = m.M
	if ae != 0 {
		c = ae
		goto n
	}
	e = 136
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
o:
	K = 136
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		e = K
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		e = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = K
	goto a
E:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
R:
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
S:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	n = I
	h = J
	ak = b + 64
	al = 4
	goto F
G:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		i = au
		goto r
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	i = aw
	goto r
}
func Fn9638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, L, aK, q, N, A, O, B, P, aL, aM, C, Q, D, R int32
	var r, aN, aO, aP, aQ, aR, S, E, F, T, aS, U, V, G, f, g int32
	var aT, aU, aV, aW, W, j, d, aX, aY, X, s, Y, aZ, a0, a1, a2 int32
	var t, Z, aa, ab, a3, H, a4, k, ac, ad, a5, a6, a7, ae, c, af int32
	var l, a8, a9, I, J, ag, ah, ai, aj, n, h, ak, al, ba, bb, u int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, K, ax, ay, e, az int32
	var i, v, aA, aB, w, aC, aD, o, x, bc, bd, be, y, aE, aF, z int32
	var aG, aH, aI, p int32
	var bf int64
	_, _ = aP, be
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	L = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bf = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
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
	N = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 5283
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29040
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+106331, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aI = m.G1
	Fn9529(m, aI+5277, 199, aI+2456)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 5283
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29040
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, x+106331, b+32)
	a = m.M
	goto c
z:
	o = f + 2
	goto b
A:
	o = f + 3
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = m.G11
	if aX != aY {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X <= s {
		goto m
	}
	if s <= X>>1 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ+s<<2))) = j
g:
	ab = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[233])))
	H = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[237])))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a3, H, a4)
	a = m.M
	if k == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		c = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	c = k
n:
	af = m.Env.PyObject_Size(m, d)
	a = m.M
	if af == -1 {
		goto o
	}
	l = m.Env.PyLong_FromSsize_t(m, af+-1)
	a = m.M
	if l == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G32
	if a8 == a9 {
		goto E
	}
	n = c
	h = 0
	ak = b + 64 | 4
	al = -2147483645
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	u = Fn9528(m, n, ak, al)
	a = m.M
	if h == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if u != 0 {
		goto G
	}
	e = 202
a:
	az = m.G1
	Fn9529(m, az+5277, e, az+2456)
	a = m.M
	i = 0
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = i
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		p = i
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = i
	goto e
s:
	S = (2 - l2) & 3
	if S == 0 {
		G = l2
		goto H
	}
	E = l2
	F = b + 56 + l2<<2
	T = S
I:
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if aS == 0 {
		o = E
		goto b
	}
	U = E + 1
	V = T + -1
	if V != 0 {
		E = U
		F = F + 4
		T = V
		goto I
	}
	G = U
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = G
	g = b + 56 + G<<2
J:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		o = f
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aU != 0 {
		goto K
	}
	o = f + 1
	goto b
w:
	aQ = m.G1
	aR = Fn9608(m, l3, N, b+64, b+56, l2, q, aQ+5283)
	a = m.M
	if aR < 0 {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aL = m.G1
	aM = Fn9608(m, l3, N, b+64, b+56, l2, q, aL+5283)
	a = m.M
	if aM < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto l
K:
	aV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV == 0 {
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aW == 0 {
		goto A
	}
	W = f + 4
	if W != 2 {
		f = W
		g = g + 16
		goto J
	}
	goto f
B:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483646), int32(0))
	a = m.M
	if t != 0 {
		goto P
	}
	e = 201
	goto a
m:
	a0 = m.Env.PyList_Append(m, d, j)
	a = m.M
	if 0 <= a0 {
		goto g
	}
	e = 201
	goto a
P:
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto g
D:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto t
	}
	a5 = m.G20
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ad, a6)
	a = m.M
	if a7 != 0 {
		goto Q
	}
	e = 202
	goto a
t:
	ae = Fn9538(m, H)
	a = m.M
	if ae != 0 {
		c = ae
		goto n
	}
	e = 202
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
o:
	K = 202
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		e = K
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		e = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = K
	goto a
E:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
R:
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
S:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	n = I
	h = J
	ak = b + 64
	al = 4
	goto F
G:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		i = au
		goto r
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	i = aw
	goto r
}
func Fn10431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, aT, b, R, E, F, S, G, T, H, U, aU, aV, V, aW, W int32
	var aX, X, I, Y, aY, p, Z, J, aZ, q, a0, a1, a2, r, aa, ab int32
	var s, ac, ad, t, ae, K, L, N, af, a3, ag, a4, ah, O, a5, u int32
	var ai, v, w, a6, P, k, x, a7, a8, a9, Q, aj, f, ba, ak, al int32
	var am, bb, bc, bd, y, an, ao, z, ap, aq, ar, c, be, as, bf, at int32
	var bg, bh, e, au, av, g, aw, ax, bi, A, bj, bk, bl, ay, d, az int32
	var aA, bm, bn, aB, bo, bp, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var h, i, j, aM, l, B, aN, aO, C, aP, aQ, D, aR, aS, n int32
	var bq, br int64
	_, _, _ = a2, ba, bd
	o = 0
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == o {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 7485
	ba = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	ak = f + 7696
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 1 {
		goto A
	}
	al = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	if l2 < 1 {
		goto C
	}
	am = f + 29040
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, f+106331, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	ar = m.G1
	Fn10294(m, ar+7434, 386, ar+2132)
	a = m.M
	n = 0
c:
	m.G0 = b + 96
	return n
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		n = l
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		n = l
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = l
	goto c
a:
	Fn10268(m, j)
	a = m.M
	Fn10268(m, h)
	a = m.M
	Fn10268(m, i)
	a = m.M
	aM = m.G1
	Fn10294(m, aM+7434, 387, aM+2132)
	a = m.M
	l = k
	goto n
o:
	be = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[242])))
	bf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if at == 0 {
		goto E
	}
	bg = m.T0[at].(func(*base.Module, int32, int32) int32)(m, P, as)
	a = m.M
	e = bg
F:
	if e != 0 {
		goto G
	}
	au = 0
	h = au
	i = au
	j = c
	goto a
d:
	a6 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	k = 0
	x = m.Env.PyObject_Str(m, w)
	a = m.M
	if x == k {
		h = k
		i = k
		j = k
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[241])))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a9 = m.G33
	if a8 == a9 {
		c = x
		goto o
	}
	Q = 0
	aj = Fn10404(m, x, a7)
	a = m.M
	if aj != 0 {
		c = aj
		goto o
	}
	h = Q
	i = Q
	j = Q
	goto a
j:
	switch l2 + -1 {
	case 0:
		K = 0
		L = o
		goto p
	case 1:
		ad = o
		goto q
	case 2:
		goto H
	default:
		goto x
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto b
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
k:
	aU = m.G1
	aV = Fn10386(m, l3, l1+l2<<2, b+64, b+80, l2, E, aU+7485)
	a = m.M
	if aV < 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if V != 0 {
		I = V
		goto I
	}
	aW = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < W {
		goto J
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = W + 1
J:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	I = X
I:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y != 0 {
		J = Y
		goto K
	}
	aY = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[240])))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	J = p
K:
	if l2 != 0 {
		v = I
		w = J
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aZ != 0 {
		v = I
		w = J
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 7485
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+106331, b+32)
	a = m.M
	goto e
l:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	goto k
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto l
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto m
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	if K != 0 {
		O = K
		goto Q
	}
	a3 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ag {
		goto R
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ag + 1
R:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	O = ah
Q:
	if L != 0 {
		v = O
		w = L
		goto d
	}
	a5 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[240])))
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	v = O
	w = u
	goto d
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	K = t
	L = ad
	goto p
H:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	ad = s
	goto q
y:
	ak = f + 8377
	goto z
A:
	al = 1
	goto B
C:
	am = f + 106951
	goto D
E:
	bh = m.Env.PyObject_GetAttr(m, P, as)
	a = m.M
	e = bh
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	g = Fn10286(m, e, b+68, -2147483647)
	a = m.M
	if g == 0 {
		h = e
		i = av
		j = c
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bi = m.G1
	A = m.Env.PyObject_Str(m, g)
	a = m.M
	if A == 0 {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[241])))
	bk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bl = m.G33
	if bk == bl {
		d = A
		goto V
	}
	ay = Fn10404(m, A, bj)
	a = m.M
	if ay == 0 {
		goto s
	}
	d = ay
V:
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
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = 25
	aE = 31
	aF = 2
	aG = 7
	aH = Fn10405(m, b+64, 3, bo+bp+1, aC<<(uint(aD)%32)>>(uint(aE)%32)+int32(uint32(aC)>>(uint(aF)%32))&aG|(aB<<(uint(aD)%32)>>(uint(aE)%32)+int32(uint32(aB)>>(uint(aF)%32))&aG))
	a = m.M
	if aH != 0 {
		goto W
	}
	h = d
	i = 0
	j = c
	goto a
s:
	h = 0
	i = g
	j = c
	goto a
W:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	l = aH
	goto n
}
func Fn10965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, aS, b, d, aT, F, G, K, aU, aV, g, v, aW, aX, aY, w int32
	var L, l, N, x, O, aZ, P, Q, n, a0, y, a1, a2, a3, R, S int32
	var a4, T, U, V, W, X, Y, Z, aa, e, ab, ac, a5, H, a6, o int32
	var ad, ae, a7, a8, a9, af, c, ag, z, ah, ba, ai, aj, h, bb, bc int32
	var ak, al, am, an, f, ao, ap, bd, p, be, bf, bg, bh, bi, q, aq int32
	var ar, bj, bk, r, A, as, at, au, av, aw, I, J, ax, ay, az, aA int32
	var i, s, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, j, k, aL, B int32
	var C, aM, aN, D, aO, aP, aQ, aR, t int32
	var bl, E int64
	_, _, _, _ = aY, a0, a3, bb
	u = 0
	aS = m.G0
	b = aS - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == u {
		t = u
		goto c
	}
	aT = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 13904
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 106951
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, y+106331, b)
	a = m.M
a:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aa = m.G1
	Fn10725(m, aa+13836, 340, aa+3421)
	a = m.M
	t = u
c:
	m.G0 = b + 64
	return t
k:
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		t = C
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		t = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = C
	goto c
b:
	aL = m.G1
	Fn10725(m, aL+13836, j, aL+3421)
	a = m.M
	B = k
	C = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
y:
	ac = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[247])))
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[248])))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a5, H, a6)
	a = m.M
	if o == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		c = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	c = o
n:
	ag = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[249])))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[250])))
	if ah < 1 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if ba != 32 {
		goto o
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[250]))) = aj
	h = *(*int32)(unsafe.Add(a, uint32(ai+1016148+aj<<2)+3580))
	E = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(h))) = E
	bb = m.Env.PyObject_Init(m, h, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	f = h
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
B:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + 1
C:
	bd = m.G2
	p = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[251])))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[252])))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[253])))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[254])))
	bi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[255])))
	q = Fn10925(m, be, bd+6083, bf, f, bg, bh, bi)
	a = m.M
	if q == 0 {
		r = f
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G32
	if bj == bk {
		goto D
	}
	i = 0
	s = c
	aB = b + 60
	aC = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aD = 0
	aE = Fn10717(m, s, aB, aC, aD)
	a = m.M
	if i == aD {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto q
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if aE != 0 {
		B = e
		C = aE
		goto k
	}
s:
	j = 345
	k = e
	goto b
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+152))
	T = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if T != 0 {
		e = T
		goto m
	}
	U = 340
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		j = U
		k = V
		goto b
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	j = U
	k = X
	goto b
F:
	if g == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	N = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[245])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[246])))
	if O < 1 {
		goto t
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aZ != 12 {
		goto t
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[246]))) = Q
	n = *(*int32)(unsafe.Add(a, uint32(P+1016148+Q<<2)+3544))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	a0 = m.Env.PyObject_Init(m, n, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	e = n
	goto m
h:
	if l2 != 1 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	l = w
	goto g
i:
	aU = m.G1
	aV = Fn10914(m, l3, l1+l2<<2, b+56, d, b+52, l2, F, aU+13904, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aV < 0 {
		goto F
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 13904
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 106951
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+106331, b+32)
	a = m.M
	goto a
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto i
z:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto I
	}
	a7 = m.G20
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ae, a8)
	a = m.M
	if a9 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	af = Fn10732(m, H)
	a = m.M
	if af == 0 {
		goto s
	}
	c = af
	goto n
D:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ax {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ax + 1
J:
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
K:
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
	i = J
	s = I
	aB = b + 56
	aC = 2
	goto E
e:
	A = 345
	as = m.G1
	Fn10725(m, as+33918, A, as+3421)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		j = A
		k = e
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		j = A
		k = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = A
	k = e
	goto b
o:
	bc = *(*int32)(unsafe.Add(a, uint32(z)+152))
	ak = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if ak != 0 {
		f = ak
		goto A
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		r = al
		goto e
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	r = an
	goto e
}
func Fn10991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ax, b, ay, z, A, G, B, az, aA, i, q, aB, aC, aD, r int32
	var H, c, I, J, aE, aF, d, K, L, s, aG, aH, aI, N, O, aJ int32
	var aK, aL, aM, P, Q, R, j, S, T, U, aN, aO, e, V, W, aP int32
	var aQ, aR, aS, X, Y, Z, k, aa, ab, ac, aT, aU, g, ad, ae, l int32
	var t, f, u, aV, aW, n, af, ag, aX, aY, ah, ai, aj, ak, al, am int32
	var an, C, o, v, ao, ap, aq, D, w, x, ar, as, at, E, au, h int32
	var y, av, aw, p int32
	var aZ int64
	_, _ = aD, aI
	F = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	ay = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == F {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 80321
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 106951
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, s+106331, b)
	a = m.M
b:
	at = m.G1
	Fn10725(m, at+80237, 521, at+3421)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		p = h
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		p = h
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		p = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = h
	goto d
e:
	au = m.G1
	Fn10725(m, au+80237, E, au+3421)
	a = m.M
	h = 0
	goto c
z:
	aJ = m.G26
	if d == aJ {
		goto k
	}
	aK = m.G14
	if d == aK {
		goto k
	}
	aL = m.G5
	if d != aL {
		goto A
	}
k:
	aM = m.G26
	R = base.B2i32(d == aM)
B:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if R != 0 {
		goto C
	}
	if 1073741823 < j {
		goto l
	}
	S = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
D:
	U = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aO, b+56, int32(-2147483646), int32(0))
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if e != 0 {
		goto E
	}
	E = 537
	goto e
F:
	if i == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
G:
	J = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), int32(0))
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d != 0 {
		goto z
	}
	E = 536
	goto e
i:
	if l2 != 1 {
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto f
j:
	B = 0
	az = m.G1
	aA = Fn10914(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, az+80321, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aA < B {
		goto F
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 80321
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+106331, b+32)
	a = m.M
	goto b
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < G {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = G + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto j
o:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		h = w
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		h = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = w
	goto c
g:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	aq = m.G1
	Fn10725(m, aq+80237, C, aq+3421)
	a = m.M
	D = 0
	if v == D {
		h = D
		goto c
	}
	w = D
	x = v
	goto o
A:
	P = 0
	Q = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if P <= Q {
		R = Q
		goto B
	}
	C = 536
	o = d
	v = P
	goto g
a:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	if u == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 2
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aW, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if n != 0 {
		goto J
	}
	C = 543
	o = c
	v = f
	goto g
h:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = t
	goto a
E:
	aP = m.G26
	if e == aP {
		goto s
	}
	aQ = m.G14
	if e == aQ {
		goto s
	}
	aR = m.G5
	if e != aR {
		goto K
	}
s:
	aS = m.G26
	Z = base.B2i32(e == aS)
L:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z != 0 {
		goto M
	}
	if 1073741823 < k {
		goto t
	}
	aa = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
N:
	ac = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto u
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if g != 0 {
		goto O
	}
	E = 541
	goto e
C:
	if 1073741823 < j {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	if j == 1073741823 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == 0 {
		t = d
		goto h
	}
	f = d
	goto a
K:
	X = 0
	Y = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if X <= Y {
		Z = Y
		goto L
	}
	C = 537
	o = e
	v = X
	goto g
O:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
	if l == 1073741823 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if l != 0 {
		f = g
		goto a
	}
	t = g
	goto h
M:
	if 1073741823 < k {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	if k == 1073741823 {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k == 0 {
		t = e
		goto h
	}
	f = e
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, aY, b+56, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if ah != 0 {
		an = ah
		goto P
	}
	am = m.G1
	Fn10725(m, am+80237, 543, am+3421)
	a = m.M
	an = 0
P:
	w = an
	x = f
	goto o
}
func Fn11231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, K, aJ, o, L, x, N, y, O, aK, aL, z, P, A, Q int32
	var p, aM, aN, aO, aP, aQ, R, B, C, S, aR, T, U, D, g, h int32
	var aS, aT, aU, aV, V, f, aW, aX, aY, W, X, aZ, Y, Z, q, E int32
	var a0, a1, a2, aa, ab, a3, a4, c, ac, ad, a5, ae, a6, af, a7, a8 int32
	var d, r, ag, a9, ba, bb, F, ah, ai, G, aj, e, H, ak, bc, bd int32
	var I, J, al, am, an, ao, j, ap, aq, i, ar, as, at, au, av, aw int32
	var ax, ay, k, s, az, aA, t, aB, aC, l, u, be, bf, bg, v, aD int32
	var aE, w, aF, aG, aH, n int32
	var bh int64
	_, _ = aO, bg
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bh = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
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
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 95006
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29040
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+106331, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aH = m.G1
	Fn11185(m, aH+94910, 21, aH+1572)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 95006
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+106331, b+32)
	a = m.M
	goto c
v:
	l = g + 2
	goto b
w:
	l = g + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto x
	}
	aW = m.G1
	aX = m.G6
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+52997)
	a = m.M
a:
	ay = m.G1
	Fn11185(m, ay+94910, 22, ay+1572)
	a = m.M
	k = 0
y:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		n = k
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		n = k
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = k
	goto e
l:
	R = (2 - l2) & 3
	if R == 0 {
		D = l2
		goto z
	}
	B = l2
	C = b + 56 + l2<<2
	S = R
A:
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if aR == 0 {
		l = B
		goto b
	}
	T = B + 1
	U = S + -1
	if U != 0 {
		B = T
		C = C + 4
		S = U
		goto A
	}
	D = T
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = D
	h = b + 56 + D<<2
B:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS == 0 {
		l = g
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aT != 0 {
		goto C
	}
	l = g + 1
	goto b
s:
	aP = m.G1
	aQ = Fn11232(m, l3, L, b+64, b+56, l2, o, aP+95006)
	a = m.M
	if aQ < 0 {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aK = m.G1
	aL = Fn11232(m, l3, L, b+64, b+56, l2, o, aK+95006)
	a = m.M
	if aL < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto k
C:
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aU == 0 {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aV == 0 {
		goto w
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto B
	}
	goto f
x:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = b + 68
	Z = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[264])))
	E = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[265])))
	if E != a0 {
		goto I
	}
	aa = 24
J:
	ab = *(*int32)(unsafe.Add(a, uint32(q+aa)))
	if ab == 0 {
		goto m
	}
	a3 = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, Y, -2147483646, 0)
	a = m.M
	c = a3
K:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if c == 0 {
		goto a
	}
	a5 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[266])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if af == 0 {
		goto L
	}
	a7 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	d = a7
M:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto N
	}
	if 1073741823 < r {
		goto o
	}
	ag = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[267])))
	bb = m.Env.PyObject_GetOptionalAttr(m, W, ba, b+64)
	a = m.M
	if bb != 0 {
		goto O
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		ai = F
		goto P
	}
	ah = F + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	ai = ah
P:
	e = d
	H = ai
Q:
	if 1073741823 < H {
		goto p
	}
	ak = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = m.G32
	if bc == bd {
		goto R
	}
	j = e
	ap = -2147483647
	aq = b + 68
	i = 0
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ar = Fn11188(m, j, aq, ap)
	a = m.M
	if i == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if ar == 0 {
		goto a
	}
	k = ar
	goto y
m:
	a4 = m.Env.PyObject_VectorcallDict(m, q, Y, int32(-2147483646), int32(0))
	a = m.M
	c = a4
	goto K
I:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if a1&8 == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aa = a2
	goto J
L:
	a8 = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	d = a8
	goto M
T:
	if 1073741823 < G {
		goto a
	}
	ax = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
N:
	if 1073741823 < r {
		goto a
	}
	aw = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
O:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto T
	}
	e = aj
	H = G
	goto Q
R:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
U:
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = am + 1
V:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	j = I
	ap = 2
	aq = b + 64
	i = J
	goto S
}
func Fn11725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, E, aE, o, F, u, G, v, H, aF, aG, w, I, x, J int32
	var p, aH, aI, aJ, aK, aL, K, y, z, L, aM, N, O, A, g, h int32
	var aN, aO, aP, aQ, P, e, i, f, aR, aS, aT, Q, R, S, q, B int32
	var aU, aV, aW, T, U, aX, aY, d, V, W, X, Y, aZ, a0, c, Z int32
	var C, aa, ab, ac, ad, ae, af, a1, a2, j, ag, ah, a3, a4, ai, aj int32
	var ak, al, am, an, ao, ap, D, aq, ar, as, at, k, au, av, aw, ax int32
	var l, r, a5, a6, a7, s, ay, az, t, aA, aB, aC, n int32
	var a8 int64
	_, _ = aJ, a7
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	a8 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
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
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 88323
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29040
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+106331, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aC = m.G1
	Fn11660(m, aC+88198, 82, aC+934)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 88323
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29040
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, r+106331, b+32)
	a = m.M
	goto c
v:
	l = g + 2
	goto b
w:
	l = g + 3
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto x
	}
	aR = m.G1
	aS = m.G6
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.Env.PyErr_SetString(m, aT, aR+52997)
	a = m.M
a:
	at = m.G1
	Fn11660(m, at+88198, 83, at+934)
	a = m.M
	k = 0
y:
	if i == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if e == 0 {
		n = k
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		n = k
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = k
	goto e
l:
	K = (2 - l2) & 3
	if K == 0 {
		A = l2
		goto z
	}
	y = l2
	z = b + 56 + l2<<2
	L = K
A:
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if aM == 0 {
		l = y
		goto b
	}
	N = y + 1
	O = L + -1
	if O != 0 {
		y = N
		z = z + 4
		L = O
		goto A
	}
	A = N
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = A
	h = b + 56 + A<<2
B:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if aN == 0 {
		l = g
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aO != 0 {
		goto C
	}
	l = g + 1
	goto b
s:
	aK = m.G1
	aL = Fn11700(m, l3, F, b+64, b+56, l2, o, aK+88323)
	a = m.M
	if aL < 0 {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	aF = m.G1
	aG = Fn11700(m, l3, F, b+64, b+56, l2, o, aF+88323)
	a = m.M
	if aG < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto k
C:
	aP = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aP == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aQ == 0 {
		goto w
	}
	P = g + 4
	if P != 2 {
		g = P
		h = h + 16
		goto B
	}
	goto f
x:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	R = b + 68
	S = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[270])))
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[271])))
	if B != aU {
		goto I
	}
	T = 24
J:
	U = *(*int32)(unsafe.Add(a, uint32(q+T)))
	if U == 0 {
		goto m
	}
	aX = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, R, -2147483646, 0)
	a = m.M
	d = aX
K:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if d == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
L:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, a0, b+64, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto i
	}
	C = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		ab = C
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa
M:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if c == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
N:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
O:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	j = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483647), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if j == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ai = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if ai == 0 {
		goto a
	}
	k = ai
	goto y
m:
	aY = m.Env.PyObject_VectorcallDict(m, q, R, int32(-2147483646), int32(0))
	a = m.M
	d = aY
	goto K
I:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if aV&8 == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)+28))
	T = aW
	goto J
P:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto a
	}
	D = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		ar = D
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq
Q:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn11979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aJ, b, aK, C, D, Q, aL, aM, i, q, aN, aO, aP, r, R int32
	var c, S, o, aQ, E, j, aR, T, F, s, aS, aT, aU, U, V, W int32
	var G, X, aV, H, d, e, Y, Z, aW, aX, k, aa, ab, aY, ac, t int32
	var ad, ae, af, ag, ah, ai, aj, ak, aZ, al, a0, u, v, l, f, a1 int32
	var am, a2, a3, a4, a5, a6, I, a7, an, J, ao, a8, ap, K, aq, a9 int32
	var ba, L, N, bb, w, bc, bd, p, O, be, ar, as, bf, bg, g, h int32
	var at, x, au, av, aw, ax, ay, az, y, aA, aB, z, aC, aD, A, aE int32
	var aF, bh, n, aG, aH, aI, B int32
	var bi int64
	_, _ = aP, aU
	P = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aK = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	if l3 == P {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 77906
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 106951
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+106331, b)
	a = m.M
b:
	aI = m.G1
	Fn11782(m, aI+77896, 117, aI+1278)
	a = m.M
	B = 0
g:
	m.G0 = b + 80
	return B
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
w:
	Z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aY = m.G1
	if k == 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = H
	if t == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		n = k
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		n = k
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = k
c:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		B = n
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		B = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = n
	goto g
y:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
A:
	aV = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	H = j
	d = G
	e = aV
	goto r
B:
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
d:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+92))
	E = aQ
C:
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	if j == 0 {
		goto D
	}
	aR = m.G5
	if j != aR {
		goto y
	}
D:
	T = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if T != 0 {
		E = T
		goto C
	}
	F = 0
	H = F
	d = F
	e = F
	goto r
p:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		c = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	c = r
	goto d
q:
	aL = m.G1
	aM = Fn11968(m, l3, l1+l2<<2, b+56, b+52, l2, C, aL+77906)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM < 0 {
		goto B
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 77906
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+106331, b+32)
	a = m.M
	goto b
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto q
x:
	aj = 132
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	aZ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a0 = m.G40
	if al != 0 {
		goto F
	}
	g = aj
	h = aZ + 1278
a:
	at = *(*int32)(unsafe.Add(a, uint32(o)+92))
	x = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	if x == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if d == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if e == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	bh = m.G1
	Fn11782(m, bh+77896, g, h)
	a = m.M
	n = 0
	goto c
F:
	if k != 0 {
		goto G
	}
	u = 132
H:
	if k != 0 {
		goto I
	}
	v = aY + 1278
J:
	l = *(*int32)(unsafe.Add(a, uint32(al)+4))
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	if l == f {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if am&67108864 == 0 {
		goto K
	}
	a2 = Fn11980(m, l, f)
	a = m.M
	L = a2
t:
	if L != 0 {
		goto e
	}
	g = u
	h = v
	goto a
G:
	u = 0
	goto H
I:
	v = 0
	goto J
e:
	N = m.G1
	Fn11782(m, N+77896, u, v)
	a = m.M
	Fn11981(m, o, b+76, b+72, b+68)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	w = 134
	bc = m.G34
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	p = Fn11775(m, bd, b+60, -2147483647)
	a = m.M
	if p != 0 {
		goto L
	}
	g = w
	h = N + 1278
	goto a
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < a4 {
		goto f
	}
	if -1 < am {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if a5&1073741824 == 0 {
		goto f
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a6&64 == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if I == 0 {
		goto M
	}
	a7 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 1 <= an {
		goto N
	}
	g = aj
	h = a7 + 1278
	goto a
f:
	ba = m.Env.PyErr_GivenExceptionMatches(m, l, f)
	a = m.M
	L = ba
	goto t
M:
	K = l
O:
	if K == 0 {
		goto P
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)+128))
	if aq == f {
		goto e
	}
	K = aq
	goto O
N:
	J = I + 16
	ao = an
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a8 == f {
		goto e
	}
	ap = ao + -1
	if ap != 0 {
		J = J + 4
		ao = ap
		goto Q
	}
	g = u
	h = v
	goto a
P:
	a9 = m.G23
	L = base.B2i32(f == a9)
	goto t
L:
	O = 0
	Fn11816(m, p, O, O, O)
	a = m.M
	be = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(ar <= 1073741823) {
		g = w
		h = be + 1278
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	bf = m.G1
	if as != 0 {
		g = w
		h = bf + 1278
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bg = m.G1
	g = w
	h = bg + 1278
	goto a
}
func Fn11983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aJ, b, aK, C, D, Q, aL, aM, i, q, aN, aO, aP, r, R int32
	var c, S, o, aQ, E, j, aR, T, F, s, aS, aT, aU, U, V, W int32
	var G, X, aV, H, d, e, Y, Z, aW, aX, k, aa, ab, aY, ac, t int32
	var ad, ae, af, ag, ah, ai, aj, ak, aZ, al, a0, u, v, l, f, a1 int32
	var am, a2, a3, a4, a5, a6, I, a7, an, J, ao, a8, ap, K, aq, a9 int32
	var ba, L, N, bb, w, bc, bd, p, O, be, ar, as, bf, bg, g, h int32
	var at, x, au, av, aw, ax, ay, az, y, aA, aB, z, aC, aD, A, aE int32
	var aF, bh, n, aG, aH, aI, B int32
	var bi int64
	_, _ = aP, aU
	P = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aK = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	if l3 == P {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 77879
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 106951
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+106331, b)
	a = m.M
b:
	aI = m.G1
	Fn11782(m, aI+77869, 137, aI+1278)
	a = m.M
	B = 0
g:
	m.G0 = b + 80
	return B
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
w:
	Z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aY = m.G1
	if k == 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = H
	if t == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		n = k
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		n = k
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = k
c:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		B = n
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		B = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = n
	goto g
y:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
A:
	aV = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	H = j
	d = G
	e = aV
	goto r
B:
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
d:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+92))
	E = aQ
C:
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	if j == 0 {
		goto D
	}
	aR = m.G5
	if j != aR {
		goto y
	}
D:
	T = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if T != 0 {
		E = T
		goto C
	}
	F = 0
	H = F
	d = F
	e = F
	goto r
p:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		c = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	c = r
	goto d
q:
	aL = m.G1
	aM = Fn11968(m, l3, l1+l2<<2, b+56, b+52, l2, C, aL+77879)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM < 0 {
		goto B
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 77879
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+106331, b+32)
	a = m.M
	goto b
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto q
x:
	aj = 148
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	aZ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a0 = m.G40
	if al != 0 {
		goto F
	}
	g = aj
	h = aZ + 1278
a:
	at = *(*int32)(unsafe.Add(a, uint32(o)+92))
	x = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	if x == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if d == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if e == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	bh = m.G1
	Fn11782(m, bh+77869, g, h)
	a = m.M
	n = 0
	goto c
F:
	if k != 0 {
		goto G
	}
	u = 148
H:
	if k != 0 {
		goto I
	}
	v = aY + 1278
J:
	l = *(*int32)(unsafe.Add(a, uint32(al)+4))
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	if l == f {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if am&67108864 == 0 {
		goto K
	}
	a2 = Fn11980(m, l, f)
	a = m.M
	L = a2
t:
	if L != 0 {
		goto e
	}
	g = u
	h = v
	goto a
G:
	u = 0
	goto H
I:
	v = 0
	goto J
e:
	N = m.G1
	Fn11782(m, N+77869, u, v)
	a = m.M
	Fn11981(m, o, b+76, b+72, b+68)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	w = 150
	bc = m.G34
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	p = Fn11775(m, bd, b+60, -2147483647)
	a = m.M
	if p != 0 {
		goto L
	}
	g = w
	h = N + 1278
	goto a
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < a4 {
		goto f
	}
	if -1 < am {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if a5&1073741824 == 0 {
		goto f
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a6&64 == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if I == 0 {
		goto M
	}
	a7 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 1 <= an {
		goto N
	}
	g = aj
	h = a7 + 1278
	goto a
f:
	ba = m.Env.PyErr_GivenExceptionMatches(m, l, f)
	a = m.M
	L = ba
	goto t
M:
	K = l
O:
	if K == 0 {
		goto P
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)+128))
	if aq == f {
		goto e
	}
	K = aq
	goto O
N:
	J = I + 16
	ao = an
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a8 == f {
		goto e
	}
	ap = ao + -1
	if ap != 0 {
		J = J + 4
		ao = ap
		goto Q
	}
	g = u
	h = v
	goto a
P:
	a9 = m.G23
	L = base.B2i32(f == a9)
	goto t
L:
	O = 0
	Fn11816(m, p, O, O, O)
	a = m.M
	be = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(ar <= 1073741823) {
		g = w
		h = be + 1278
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	bf = m.G1
	if as != 0 {
		g = w
		h = bf + 1278
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bg = m.G1
	g = w
	h = bg + 1278
	goto a
}
func Fn12097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, aR, b, c, aS, aT, S, B, aU, aV, aW, aX, T, C, aY, U int32
	var aZ, a0, g, a1, a2, V, W, X, a3, t, D, Y, u, Z, a4, aa int32
	var E, a5, ab, a6, a7, f, a8, a9, F, ac, ad, G, H, v, ae, i int32
	var af, ba, bb, l, I, ag, ah, ai, bc, bd, be, bf, bg, bh, bi, bj int32
	var aj, ak, bk, J, al, am, an, bl, n, o, bm, ao, bn, bo, bp, K int32
	var bq, br, ap, bs, aq, bt, bu, bv, bw, k, ar, as, L, p, bx, w int32
	var at, au, h, r, s, av, by, bz, bA, aw, bB, bC, bD, bE, N, x int32
	var ax, ay, q, az, bF, bG, bH, O, aA, aB, y, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, d, e, z, aK, aL, aM, aN, j, P, bI, aO, A, Q int32
	var bJ, bK, aP, aQ int64
	var bL float64
	R = 0
	aR = m.G0
	b = aR - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aS {
	case 0:
		goto v
	case 1:
		goto w
	default:
		Q = R
	}
l:
	m.G0 = b + 16
	return Q
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11793(m, l0)
	a = m.M
	Q = A
	goto l
b:
	P = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bI == P {
		A = P
		goto d
	}
	aO = m.G1
	Fn11990(m)
	a = m.M
	Fn11782(m, aO+15395, j, aO+1278)
	a = m.M
	A = P
	goto d
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	if e == 0 {
		j = d
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		j = d
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		j = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = d
	goto b
m:
	d = 687
	e = aJ
	goto a
e:
	s = m.T0[r].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if s != 0 {
		goto x
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto n
	}
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn11805(m, av, bz)
	a = m.M
	if bA != 0 {
		goto y
	}
	d = 686
	e = h
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	ao = b + 4
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[283])))
	bp = m.G41
	K = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if bo != K {
		goto z
	}
	ap = 24
A:
	bs = m.G41
	aq = *(*int32)(unsafe.Add(a, uint32(bs+ap)))
	if aq == 0 {
		goto o
	}
	bt = m.G41
	bu = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, bt, ao, -2147483646, 0)
	a = m.M
	k = bu
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	L = 686
	if k != 0 {
		goto C
	}
	d = L
	e = 0
	goto a
c:
	if n != 0 {
		o = n
		goto g
	}
	d = 686
	e = 0
	goto a
D:
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ah != 0 {
		goto E
	}
	an = am
F:
	bl = m.Env.PyLong_FromLong(m, an+1)
	a = m.M
	n = bl
	goto c
G:
	J = 685
	if 1073741823 < G {
		j = J
		goto b
	}
	al = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		j = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = J
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak
	if l2 == ak {
		aJ = aj
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = aj
	r = bk
	goto e
v:
	aT = m.G5
	if l2 == aT {
		goto H
	}
	S = 677
	B = 0
	if l2 == B {
		d = S
		e = B
		goto a
	}
	aU = m.G1
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+38697)
	a = m.M
	d = S
	e = B
	goto a
H:
	aX = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[280])))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if U == 0 {
		goto I
	}
	aZ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, C, T)
	a = m.M
	g = aZ
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g != 0 {
		goto K
	}
	j = 684
	goto b
I:
	a0 = m.Env.PyObject_GetAttr(m, C, T)
	a = m.M
	g = a0
	goto J
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = m.G27
	if a1 != a2 {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V <= 1073741823 {
		goto M
	}
	u = g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	a4 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[281])))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ab == Z {
		goto N
	}
	a6 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, E, aa)
	a = m.M
	f = a6
O:
	if f != 0 {
		goto P
	}
	d = 685
	e = 0
	goto a
q:
	if 1073741823 < D {
		u = t
		goto h
	}
	Y = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		u = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = t
	goto h
L:
	X = m.Env.PyNumber_Long(m, g)
	a = m.M
	if X != 0 {
		goto Q
	}
	d = 684
	e = 0
	goto a
M:
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	t = g
	D = W
	goto q
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	t = X
	D = a3
	goto q
N:
	a7 = m.Env.PyObject_GetAttr(m, E, aa)
	a = m.M
	f = a7
	goto O
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = m.G27
	if a8 != a9 {
		goto R
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F <= 1073741823 {
		goto S
	}
	H = f
	v = F
r:
	if 1073741823 < v {
		goto s
	}
	ae = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ba = m.G27
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[282])))
	if af != ba {
		goto T
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if I&1 == 0 {
		goto U
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		o = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	o = l
	goto g
R:
	ad = m.Env.PyNumber_Long(m, f)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if ad == 0 {
		goto G
	}
	H = ad
	v = G
	goto r
S:
	ac = F + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	H = f
	v = ac
	goto r
T:
	bh = m.G25
	if af != bh {
		goto V
	}
	bL = *(*float64)(unsafe.Add(a, uint32(i)+8))
	bi = m.Env.PyFloat_FromDouble(m, base.F64_add(bL, float64(1)))
	a = m.M
	n = bi
	goto c
U:
	ah = I & 2
	ai = int32(uint32(I) >> 3)
	if ai == 1 {
		goto D
	}
	if ai != 2 {
		goto W
	}
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	aP = bJ<<30 | bK
	if ah != 0 {
		goto X
	}
	aQ = aP
Y:
	bc = m.Env.PyLong_FromLongLong(m, aQ+1)
	a = m.M
	n = bc
	goto c
W:
	bd = m.G27
	be = *(*int32)(unsafe.Add(a, uint32(bd)+48))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, i, l)
	a = m.M
	n = bg
	goto c
X:
	aQ = 0 - aP
	goto Y
V:
	bj = m.Env.PyNumber_Add(m, i, l)
	a = m.M
	n = bj
	goto c
E:
	an = 0 - am
	goto F
o:
	bv = m.G41
	bw = m.Env.PyObject_VectorcallDict(m, bv, ao, int32(-2147483646), int32(0))
	a = m.M
	k = bw
	goto B
z:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bq&8 == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ap = br
	goto A
C:
	p = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if p == 0 {
		d = L
		e = 0
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	w = *(*int32)(unsafe.Add(a, uint32(bx)+112))
	if w == 0 {
		d = L
		e = p
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		h = p
		r = w
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		h = p
		r = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = p
	r = w
	goto e
n:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		A = aG
		goto d
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	A = aI
	goto d
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
x:
	aw = m.G5
	if s == aw {
		N = aw
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bC = m.G27
	if bB == bC {
		N = s
		goto i
	}
	bD = Fn12098(m, b+12)
	a = m.M
	if 0 <= bD {
		goto Z
	}
	d = 686
	e = h
	goto a
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	if x == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	O = m.Env.PyObject_VectorcallMethod(m, bH, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if O == 0 {
		aJ = h
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Q = O
	goto l
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = bE
	goto i
}
func Fn12217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aN, b, aO, z, A, I, aP, aQ, h, u, aR, aS, aT, v, J int32
	var f, aU, K, aV, L, aW, w, aX, aY, aZ, N, O, a0, g, B, a1 int32
	var a2, c, x, P, a3, Q, R, a4, a5, a6, a7, a8, S, p, T, U int32
	var V, W, X, Y, a9, C, ba, q, Z, aa, bb, bc, bd, ab, ac, ad int32
	var ae, af, ag, d, be, ah, bf, ai, bg, bh, i, aj, bi, bj, k, ak int32
	var al, bk, bl, r, am, an, bm, bn, D, E, ao, ap, aq, ar, l, as int32
	var s, at, au, av, aw, ax, ay, az, aA, n, o, aB, aC, aD, aE, aF int32
	var aG, aH, aI, F, G, e, aJ, j, y, aK, aL, aM, t int32
	var bo int64
	var bp float64
	_, _ = aT, aZ
	H = 0
	aN = m.G0
	b = aN - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aO = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	if l3 == H {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 29064
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 106951
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, w+106331, b)
	a = m.M
b:
	aM = m.G1
	Fn11782(m, aM+29042, 2193, aM+1278)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
m:
	B = 2202
	if g == 0 {
		e = B
		goto a
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[287])))
	c = m.Env.PyNumber_Rshift(m, g, a2)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto z
	}
	if 1073741823 < x {
		goto n
	}
	P = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	a3 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[288])))
	if c != Q {
		goto A
	}
	p = 0
d:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if p == 0 {
		goto B
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		j = V
		goto e
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	j = X
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		t = j
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		t = j
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		t = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = j
	goto c
C:
	a0 = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	g = a0
	goto m
D:
	if h == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	aU = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[286])))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if L == 0 {
		goto C
	}
	aW = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	g = aW
	goto m
k:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	f = v
	goto f
l:
	aP = m.G1
	aQ = Fn11968(m, l3, l1+l2<<2, b+56, b+52, l2, z, aP+29064)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aQ < 0 {
		goto D
	}
	if l2 != 0 {
		f = h
		goto f
	}
	if h != 0 {
		f = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 29064
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 106951
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+106331, b+32)
	a = m.M
	goto b
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto l
a:
	aJ = m.G1
	Fn11782(m, aJ+29042, e, aJ+1278)
	a = m.M
	j = 0
	goto e
g:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = G
	goto a
h:
	be = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[286])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ai == 0 {
		goto G
	}
	bg = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	i = bg
H:
	aj = 0
	if i != 0 {
		goto I
	}
	n = aj
	o = 0
p:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if o == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aF = 2204
	if n == 0 {
		e = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		e = aF
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	aI = 2204
	if aH != 0 {
		e = aI
		goto a
	}
	F = n
	G = aI
	goto g
J:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		e = B
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	ag = 2202
	if af != 0 {
		e = ag
		goto a
	}
	F = c
	G = ag
	goto g
z:
	if 1073741823 < x {
		e = B
		goto a
	}
	ac = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	ad = 2202
	if ac == 0 {
		F = g
		G = ad
		goto g
	}
	e = ad
	goto a
A:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G27
	if R != a4 {
		goto K
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5&-6 == 8 {
		goto L
	}
	p = 1
	goto d
K:
	a7 = m.G25
	if R != a7 {
		goto M
	}
	bp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	p = base.F64_ne(bp, float64(8194))
	goto d
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = base.B2i32(a6 != 8194)
	goto d
M:
	a8 = m.Env.PyObject_RichCompare(m, c, Q, int32(3))
	a = m.M
	S = Fn11997(m, a8)
	a = m.M
	if S < 0 {
		goto J
	}
	p = S
	goto d
B:
	Y = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[289])))
	C = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[290])))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a9, C, ba)
	a = m.M
	if q == 0 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		d = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Z + 1
	d = q
	goto h
N:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto r
	}
	bb = m.G20
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, aa, bc)
	a = m.M
	if bd != 0 {
		goto O
	}
	e = 2204
	goto a
r:
	ab = Fn11789(m, C)
	a = m.M
	if ab != 0 {
		d = ab
		goto h
	}
	e = 2204
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
G:
	bh = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	i = bh
	goto H
I:
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[291])))
	k = m.Env.PyNumber_Rshift(m, i, bj)
	a = m.M
	if k == 0 {
		n = aj
		o = i
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[292])))
	r = Fn12215(m, k, bl)
	a = m.M
	if r == 0 {
		n = k
		o = 0
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G32
	if bm == bn {
		goto P
	}
	l = 0
	as = b + 60
	s = d
	at = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	au = Fn11775(m, s, as, at)
	a = m.M
	if l == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if au != 0 {
		j = au
		goto e
	}
	e = 2204
	goto a
P:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ao + 1
R:
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ap + 1
S:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	l = E
	as = b + 56
	s = D
	at = 2
	goto Q
}
