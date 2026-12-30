//go:build !arm64 && !amd64

package p115

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p114"
	"unsafe"
)

func Fn809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, a1, b, d, K, L, f, N, O, P, a2, D, E, Q, R, S int32
	var a3, a4, T, a5, U, a6, V, t, W, F, G, X, a7, Y, Z, H int32
	var n, o, a8, a9, ba, bb, aa, I, ab, bc, ac, bd, ad, p, h, be int32
	var bf, bg, u, bh, bi, bj, v, ae, af, ag, w, J, bk, bl, bm, ah int32
	var ai, bn, bo, g, aj, ak, q, bp, al, bq, am, br, bs, c, an, ao int32
	var e, bt, ap, bu, bv, aq, bw, bx, by, bz, ar, x, as, at, au, av int32
	var aw, ax, bA, ay, bB, az, bC, bD, aA, aB, aC, aD, i, aE, aF, aG int32
	var aH, j, aI, r, y, aJ, aK, z, aL, aM, aN, aO, aP, aQ, aR, s int32
	var A, bE, bF, bG, B, aS, aT, C, aU, aV, aW, aX, aY, aZ, a0, k int32
	var bH int64
	_, _ = bj, bG
	l = 0
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == l {
		k = l
		goto b
	}
	K = 1
	if K < l2 {
		goto y
	}
	L = K
z:
	f = m.Env.PyTuple_FromArray(m, l1+4, L+-1)
	a = m.M
	if f != 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		k = l
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O == 0 {
		aR = l
		goto l
	}
	k = l
b:
	m.G0 = b + 80
	return k
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a0 = m.G1
	Fn632(m, a0+75552, 426, a0+1605)
	a = m.M
	k = l
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 102944
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, A+102398, b+32)
	a = m.M
	goto h
B:
	s = n + 2
	goto d
C:
	s = n + 3
	goto d
l:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = aR
	goto b
A:
	P = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	bH = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto h
	}
	if D == 0 {
		goto o
	}
	if l2 == 0 {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
D:
	R = 1
	if l2 < R {
		goto F
	}
	S = R
G:
	a3 = m.G1
	a4 = Fn760(m, l3, l1+l2<<2, b+64, d, b+56, S, D, a3+78734, 1)
	a = m.M
	if a4 < 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T != 0 {
		t = T
		goto H
	}
	a5 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < U {
		goto I
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = U + 1
I:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	t = V
H:
	if 0 < l2 {
		p = t
		goto e
	}
	W = (1 - l2) & 3
	if W == 0 {
		H = l2
		goto J
	}
	F = l2
	G = b + 56 + l2<<2
	X = W
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a7 == 0 {
		s = F
		goto d
	}
	Y = F + 1
	Z = X + -1
	if Z != 0 {
		F = Y
		G = G + 4
		X = Z
		goto K
	}
	H = Y
J:
	if uint32(l2+2) < 3 {
		p = t
		goto e
	}
	n = H
	o = b + 56 + H<<2
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a8 == 0 {
		s = n
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if a9 != 0 {
		goto M
	}
	s = n + 1
	goto d
y:
	L = l2
	goto z
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		k = r
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		k = r
		goto b
	}
	aR = r
	goto l
a:
	aI = m.G1
	Fn632(m, aI+75552, j, aI+1605)
	a = m.M
	r = 0
	goto i
N:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	af = b + 68
	ag = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	J = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	if J != bk {
		goto P
	}
	ah = 24
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(w+ah)))
	if ai == 0 {
		goto q
	}
	bn = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, af, -2147483646, 0)
	a = m.M
	g = bn
R:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	q = 427
	if g == 0 {
		j = q
		goto a
	}
	bp = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[4])))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if am == 0 {
		goto S
	}
	br = m.T0[am].(func(*base.Module, int32, int32) int32)(m, g, al)
	a = m.M
	c = br
T:
	if c == 0 {
		i = g
		goto f
	}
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
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		goto U
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bt)+64))
	if ap == 0 {
		goto V
	}
	bu = m.G1
	bv = m.Env.Py_EnterRecursiveCall(m, bu+10679)
	a = m.M
	if bv != 0 {
		i = e
		goto f
	}
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aq != 0 {
		x = aq
		goto t
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw != 0 {
		i = e
		goto f
	}
	bx = m.G1
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+42561)
	a = m.M
	i = e
f:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if c == 0 {
		j = q
		goto a
	}
U:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		j = q
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		j = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = q
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 102944
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+102398, b)
	a = m.M
	goto c
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto N
	}
	be = m.G1
	bf = m.G6
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+42410)
	a = m.M
	j = 427
	goto a
o:
	if l2 < 1 {
		goto W
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto Y
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
Y:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	p = ad
	goto e
F:
	S = l2
	goto G
M:
	ba = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ba == 0 {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bb == 0 {
		goto C
	}
	aa = n + 4
	if aa != 1 {
		n = aa
		o = o + 16
		goto L
	}
	p = t
	goto e
q:
	bo = m.Env.PyObject_VectorcallDict(m, w, af, int32(-2147483646), int32(0))
	a = m.M
	g = bo
	goto R
P:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bl&8 == 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ah = bm
	goto Q
S:
	bs = m.Env.PyObject_GetAttr(m, g, al)
	a = m.M
	c = bs
	goto T
t:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	bA = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[5])))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if az == 0 {
		goto Z
	}
	bC = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, v, ay, p)
	a = m.M
	aA = bC
aa:
	if 0 <= aA {
		goto ab
	}
	j = 428
	goto a
V:
	ar = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if ar == 0 {
		i = e
		goto f
	}
	x = ar
	goto t
Z:
	bD = m.Env.PyObject_SetAttr(m, v, ay, p)
	a = m.M
	aA = bD
	goto aa
ab:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		r = aB
		goto i
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	r = aD
	goto i
}
func Fn1627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, O, aX, u, P, C, Q, D, R, aY, aZ, E, S, F, T int32
	var v, a0, a1, a2, a3, a4, U, G, H, V, a5, W, X, I, i, j int32
	var a6, a7, a8, a9, Y, Z, ba, k, bb, J, bc, q, aa, ab, bd, be int32
	var bf, ac, c, bg, ad, bh, ae, bi, bj, d, af, bk, ag, bl, ah, bm int32
	var bn, f, bo, bp, K, L, ai, aj, ak, al, l, e, am, an, bq, N int32
	var br, bs, g, ao, w, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, n, r, o, aG, aH, aI, aJ, aK, aL, h int32
	var aM, p, x, aN, aO, y, aP, aQ, s, z, bt, bu, bv, A, aR, aS int32
	var B, aT, aU, aV, t int32
	var bw int64
	_, _ = a2, bv
	aW = m.G0
	b = aW - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bw = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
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
	P = l1 + l2<<2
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21592
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, v+102398, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aV = m.G1
	Fn1309(m, aV+93573, 887, aV+1774)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21592
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+102398, b+32)
	a = m.M
	goto c
C:
	s = i + 2
	goto b
D:
	s = i + 3
	goto b
f:
	Z = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[8])))
	J = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9])))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bb, J, bc)
	a = m.M
	if q == 0 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		c = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
	c = q
n:
	bg = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[10])))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ae == 0 {
		goto F
	}
	bi = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, k, ad)
	a = m.M
	d = bi
G:
	af = 0
	if d != 0 {
		goto H
	}
	n = 894
	r = c
	o = af
o:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if d == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if o == 0 {
		h = n
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		h = n
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = n
a:
	aM = m.G1
	Fn1309(m, aM+93573, h, aM+1774)
	a = m.M
	p = 0
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = p
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		t = p
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		t = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = p
	goto e
r:
	U = (2 - l2) & 3
	if U == 0 {
		I = l2
		goto I
	}
	G = l2
	H = b + 56 + l2<<2
	V = U
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a5 == 0 {
		s = G
		goto b
	}
	W = G + 1
	X = V + -1
	if X != 0 {
		G = W
		H = H + 4
		V = X
		goto J
	}
	I = W
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = I
	j = b + 56 + I<<2
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6 == 0 {
		s = i
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a7 != 0 {
		goto L
	}
	s = i + 1
	goto b
z:
	a3 = m.G1
	a4 = Fn1520(m, l3, P, b+64, b+56, l2, u, a3+94235)
	a = m.M
	if a4 < 0 {
		goto c
	}
	goto r
l:
	if l2 != 2 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aY = m.G1
	aZ = Fn1520(m, l3, P, b+64, b+56, l2, u, aY+94235)
	a = m.M
	if aZ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a8 == 0 {
		goto C
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a9 == 0 {
		goto D
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto K
	}
	goto f
E:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto s
	}
	bd = m.G17
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ab, be)
	a = m.M
	if bf != 0 {
		goto Q
	}
	h = 889
	goto a
s:
	ac = Fn1312(m, J)
	a = m.M
	if ac != 0 {
		c = ac
		goto n
	}
	h = 889
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
F:
	bj = m.Env.PyObject_GetAttr(m, k, ad)
	a = m.M
	d = bj
	goto G
H:
	bk = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[11])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ah == 0 {
		goto R
	}
	bm = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, k, ag)
	a = m.M
	f = bm
S:
	if f != 0 {
		goto T
	}
	n = 895
	r = c
	o = af
	goto o
R:
	bn = m.Env.PyObject_GetAttr(m, k, ag)
	a = m.M
	f = bn
	goto S
T:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G28
	if bo == bp {
		goto U
	}
	l = c
	e = 0
	am = b + 64 | 4
	an = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bq = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	N = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	g = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[14])))
	if g == 0 {
		goto W
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
X:
	w = m.Env.PyObject_Vectorcall(m, l, am, an, g)
	a = m.M
	if e == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if w != 0 {
		goto Y
	}
	h = 889
	goto a
U:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto x
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	l = K
	e = L
	am = b + 64
	an = 2
	goto V
W:
	if e == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	n = 889
	r = l
	o = f
	goto o
Y:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		p = aB
		goto q
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	p = aD
	goto q
}
func Fn1637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, O, aX, u, P, C, Q, D, R, aY, aZ, E, S, F, T int32
	var v, a0, a1, a2, a3, a4, U, G, H, V, a5, W, X, I, i, j int32
	var a6, a7, a8, a9, Y, Z, ba, k, bb, J, bc, q, aa, ab, bd, be int32
	var bf, ac, c, bg, ad, bh, ae, bi, bj, d, af, bk, ag, bl, ah, bm int32
	var bn, f, bo, bp, K, L, ai, aj, ak, al, l, e, am, an, bq, N int32
	var br, bs, g, ao, w, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, n, r, o, aG, aH, aI, aJ, aK, aL, h int32
	var aM, p, x, aN, aO, y, aP, aQ, s, z, bt, bu, bv, A, aR, aS int32
	var B, aT, aU, aV, t int32
	var bw int64
	_, _ = a2, bv
	aW = m.G0
	b = aW - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bw = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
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
	P = l1 + l2<<2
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21592
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, v+102398, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aV = m.G1
	Fn1309(m, aV+93472, 931, aV+1774)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21592
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+102398, b+32)
	a = m.M
	goto c
C:
	s = i + 2
	goto b
D:
	s = i + 3
	goto b
f:
	Z = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[8])))
	J = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9])))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bb, J, bc)
	a = m.M
	if q == 0 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		c = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
	c = q
n:
	bg = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[10])))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ae == 0 {
		goto F
	}
	bi = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, k, ad)
	a = m.M
	d = bi
G:
	af = 0
	if d != 0 {
		goto H
	}
	n = 938
	r = c
	o = af
o:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if d == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if o == 0 {
		h = n
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		h = n
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = n
a:
	aM = m.G1
	Fn1309(m, aM+93472, h, aM+1774)
	a = m.M
	p = 0
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = p
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		t = p
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		t = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = p
	goto e
r:
	U = (2 - l2) & 3
	if U == 0 {
		I = l2
		goto I
	}
	G = l2
	H = b + 56 + l2<<2
	V = U
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a5 == 0 {
		s = G
		goto b
	}
	W = G + 1
	X = V + -1
	if X != 0 {
		G = W
		H = H + 4
		V = X
		goto J
	}
	I = W
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = I
	j = b + 56 + I<<2
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6 == 0 {
		s = i
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a7 != 0 {
		goto L
	}
	s = i + 1
	goto b
z:
	a3 = m.G1
	a4 = Fn1520(m, l3, P, b+64, b+56, l2, u, a3+94235)
	a = m.M
	if a4 < 0 {
		goto c
	}
	goto r
l:
	if l2 != 2 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aY = m.G1
	aZ = Fn1520(m, l3, P, b+64, b+56, l2, u, aY+94235)
	a = m.M
	if aZ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a8 == 0 {
		goto C
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a9 == 0 {
		goto D
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto K
	}
	goto f
E:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto s
	}
	bd = m.G17
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ab, be)
	a = m.M
	if bf != 0 {
		goto Q
	}
	h = 933
	goto a
s:
	ac = Fn1312(m, J)
	a = m.M
	if ac != 0 {
		c = ac
		goto n
	}
	h = 933
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
F:
	bj = m.Env.PyObject_GetAttr(m, k, ad)
	a = m.M
	d = bj
	goto G
H:
	bk = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[11])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ah == 0 {
		goto R
	}
	bm = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, k, ag)
	a = m.M
	f = bm
S:
	if f != 0 {
		goto T
	}
	n = 939
	r = c
	o = af
	goto o
R:
	bn = m.Env.PyObject_GetAttr(m, k, ag)
	a = m.M
	f = bn
	goto S
T:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G28
	if bo == bp {
		goto U
	}
	l = c
	e = 0
	am = b + 64 | 4
	an = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bq = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	N = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	g = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[14])))
	if g == 0 {
		goto W
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
X:
	w = m.Env.PyObject_Vectorcall(m, l, am, an, g)
	a = m.M
	if e == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if w != 0 {
		goto Y
	}
	h = 933
	goto a
U:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto x
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	l = K
	e = L
	am = b + 64
	an = 2
	goto V
W:
	if e == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	n = 933
	r = l
	o = f
	goto o
Y:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		p = aB
		goto q
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	p = aD
	goto q
}
func Fn1813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aY, b, S, s, T, D, U, E, V, F, W, aZ, a0, G, X int32
	var H, Y, I, Z, t, a1, a2, a3, a4, a5, aa, ab, J, K, a6, L int32
	var N, k, l, a7, a8, a9, ba, ac, ad, bb, bc, bd, be, O, bf, o int32
	var ae, af, bg, bh, bi, ag, e, bj, ah, bk, ai, bl, bm, c, aj, ak int32
	var al, f, bn, bo, P, Q, am, an, ao, ap, g, d, aq, ar, as, bp int32
	var h, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, i, n, aF int32
	var aG, aH, u, v, aI, aJ, j, aK, p, w, aL, aM, x, aN, aO, y int32
	var aP, aQ, q, z, bq, br, bs, A, aR, aS, B, aT, aU, C, aV, aW int32
	var aX, r int32
	var bt, bu int64
	_, _ = a3, bs
	R = 0
	aY = m.G0
	b = aY - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	S = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	if l3 == R {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto m
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 46711
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21592
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+102398, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	aX = m.G1
	Fn1708(m, aX+46692, 81, aX+2326)
	a = m.M
	r = 0
e:
	m.G0 = b + 112
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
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
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 46711
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21592
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, z+102398, b+32)
	a = m.M
	goto c
B:
	q = l + 2
	goto b
C:
	q = l + 3
	goto b
D:
	q = l2 + K
	goto b
f:
	ad = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+64))
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[17])))
	O = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[18])))
	bf = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, be, O, bf)
	a = m.M
	if o == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		e = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae + 1
	e = o
p:
	bj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[19])))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ai == 0 {
		goto F
	}
	bl = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, e, ah)
	a = m.M
	c = bl
G:
	if c != 0 {
		goto H
	}
	i = e
	n = 0
g:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aH = 84
	if n == 0 {
		j = aH
		goto a
	}
	u = aH
	v = n
I:
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		j = u
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		j = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = u
a:
	aK = m.G1
	Fn1708(m, aK+46692, j, aK+2326)
	a = m.M
	p = 0
J:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		r = p
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		r = p
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
r:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		N = l2
		goto K
	}
	J = b + 64 + l2<<2
	K = 0
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a6 == 0 {
		goto D
	}
	L = K + 1
	if ab^L != 3 {
		J = J + 4
		K = L
		goto L
	}
	N = l2 + L
K:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 64 + N<<2
	l = N
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a7 == 0 {
		q = l
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a8 != 0 {
		goto N
	}
	q = l + 1
	goto b
y:
	a4 = m.G1
	a5 = Fn1806(m, l3, T, b+80, b+64, l2, s, a4+46711)
	a = m.M
	if a5 < 0 {
		goto c
	}
	goto r
m:
	if l2 != 3 {
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	goto f
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	aZ = m.G1
	a0 = Fn1806(m, l3, T, b+80, b+64, l2, s, aZ+46711)
	a = m.M
	if a0 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto r
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	goto n
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto o
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a9 == 0 {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ba == 0 {
		goto C
	}
	ac = l + 4
	if ac != 3 {
		k = k + 16
		l = ac
		goto M
	}
	goto f
E:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto s
	}
	bg = m.G17
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, af, bh)
	a = m.M
	if bi != 0 {
		goto U
	}
	j = 84
	goto a
s:
	ag = Fn1720(m, O)
	a = m.M
	if ag != 0 {
		e = ag
		goto p
	}
	j = 84
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
F:
	bm = m.Env.PyObject_GetAttr(m, e, ah)
	a = m.M
	c = bm
	goto G
H:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	al = 0
	f = m.Env.PySet_New(m, al)
	a = m.M
	if f == 0 {
		u = 89
		v = c
		goto I
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G28
	if bn == bo {
		goto V
	}
	g = c
	d = al
	aq = b + 80 | 4
	ar = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	as = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp
	h = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[21])))
	if h == 0 {
		goto X
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = at + 1
Y:
	au = m.Env.PyObject_Vectorcall(m, g, aq, ar, h)
	a = m.M
	if d == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if au != 0 {
		p = au
		goto J
	}
	j = 84
	goto a
V:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
Z:
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	g = P
	d = Q
	aq = b + 80
	ar = 2
	goto W
X:
	if d == 0 {
		i = f
		n = g
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		i = f
		n = g
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		i = f
		n = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = f
	n = g
	goto g
}
func Fn2105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, T, aR, t, U, E, V, F, W, G, aS, aT, H, X, I int32
	var Y, u, aU, aV, aW, J, aX, aY, Z, K, L, aa, aZ, ab, ac, N int32
	var k, l, a0, a1, a2, a3, ad, f, n, c, o, a4, O, h, a5, ae int32
	var P, af, Q, ag, a6, v, i, j, a7, ah, a8, ai, a9, ba, d, bb int32
	var bc, bd, aj, be, bf, p, ak, al, am, w, an, ao, ap, aq, ar, as int32
	var bg, bh, bi, at, e, au, R, bj, bk, q, av, aw, ax, x, ay, az int32
	var bl, bm, bn, bo, bp, bq, S, aA, aB, y, z, aC, aD, A, aE, aF int32
	var aG, g, aH, aI, aJ, aK, r, B, br, bs, bt, C, aL, aM, D, aN int32
	var aO, aP, s int32
	var bu int64
	_, _ = aW, bt
	aQ = m.G0
	b = aQ - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	bu = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto n
	}
	U = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 89537
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21592
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+102398, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	aP = m.G1
	Fn1902(m, aP+89181, 433, aP+1577)
	a = m.M
	s = 0
d:
	m.G0 = b + 128
	return s
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 89537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21592
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+102398, b+32)
	a = m.M
	goto b
y:
	r = k + 2
	goto a
z:
	r = k + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+92))
	O = a4
A:
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	if h == 0 {
		goto B
	}
	a5 = m.G5
	if h != a5 {
		goto C
	}
B:
	ae = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ae != 0 {
		O = ae
		goto A
	}
	P = 0
	v = P
	i = P
	j = P
D:
	a7 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[24])))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ai == 0 {
		goto E
	}
	a9 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, ah)
	a = m.M
	d = a9
F:
	if d == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if bc&16 == 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aj == 0 {
		goto q
	}
	be = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	p = be
G:
	if p == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(o)+92))
	w = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = v
	if w == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	if i == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if j == 0 {
		g = p
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		g = p
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		g = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
f:
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if f == 0 {
		s = g
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		s = g
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		s = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = g
	goto d
t:
	Z = (2 - l2) & 3
	if Z == 0 {
		N = l2
		goto H
	}
	K = l2
	L = b + 80 + l2<<2
	aa = Z
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if aZ == 0 {
		r = K
		goto a
	}
	ab = K + 1
	ac = aa + -1
	if ac != 0 {
		K = ab
		L = L + 4
		aa = ac
		goto I
	}
	N = ab
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = N
	l = b + 80 + N<<2
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a0 == 0 {
		r = k
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a1 != 0 {
		goto K
	}
	r = k + 1
	goto a
v:
	J = 0
	aX = m.G1
	aY = Fn2040(m, l3, U, b+64, J, b+80, l2, t, aX+89537, J)
	a = m.M
	if aY < J {
		goto b
	}
	goto t
n:
	if l2 != 2 {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto e
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	G = 0
	aS = m.G1
	aT = Fn2040(m, l3, U, b+64, G, b+80, l2, t, aS+89537, G)
	a = m.M
	if aT < G {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
w:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto o
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a2 == 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a3 == 0 {
		goto z
	}
	ad = k + 4
	if ad != 2 {
		k = ad
		l = l + 16
		goto J
	}
	goto e
C:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
P:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
Q:
	a6 = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	v = h
	i = Q
	j = a6
	goto D
E:
	ba = m.Env.PyObject_GetAttr(m, n, ah)
	a = m.M
	d = ba
	goto F
p:
	Fn1872(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bg = m.G4
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = Fn2042(m, o, bh)
	a = m.M
	if bi != 0 {
		goto R
	}
	Fn2046(m, o, i, v, j)
	a = m.M
	y = 435
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if A == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	aG = m.G1
	Fn1902(m, aG+89181, y, aG+1577)
	a = m.M
	g = 0
	goto f
q:
	bf = m.Env.PyObject_GetAttr(m, d, f)
	a = m.M
	p = bf
	goto G
R:
	at = m.G1
	Fn1902(m, at+89181, 435, at+1577)
	a = m.M
	Fn2043(m, o, b+120, b+124, b+116)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	bj = m.G31
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	q = Fn1895(m, bk, b+68, -2147483647, R)
	a = m.M
	if q == R {
		goto m
	}
	av = 0
	Fn1938(m, q, av, av, e)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto m
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn2045(m, x, b+100, b+96, b+92)
	a = m.M
	Fn2043(m, x, b+112, b+108, b+104)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2046(m, x, bl, bm, bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1928(m, x, bo, bp, bq)
	a = m.M
	Fn2046(m, o, i, v, j)
	a = m.M
	S = 437
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		y = S
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		y = S
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	y = S
	goto j
}
func Fn2152(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = c + 881056
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = c + 880840
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = c + 880628
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G18
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+66012, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[32]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G18
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+66012, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn2359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, br, b, bs, R, S, ao, bt, bu, n, C, bv, bw, bx, D, ap int32
	var d, aq, by, bz, ar, E, bA, bB, bC, as, at, t, bD, T, o, bE int32
	var au, U, av, V, aw, bF, W, h, i, X, bG, Y, ax, F, ay, az int32
	var aA, aB, aC, aD, Z, aE, bH, c, bI, p, bJ, f, bK, bL, bM, u int32
	var aa, ab, aF, aG, ac, ad, aH, ae, bN, af, aI, bO, aJ, ag, aK, ah int32
	var ai, aL, aM, aj, aN, bP, e, G, bQ, bR, aO, H, bS, ak, bT, v int32
	var aP, aQ, bU, bV, bW, aR, j, bX, aS, bY, aT, bZ, b0, k, w, aU int32
	var aV, b1, b2, x, y, aW, aX, al, am, aY, aZ, l, I, q, J, a0 int32
	var z, a1, a2, a3, a4, A, a5, a6, a7, g, r, a8, K, a9, ba, bb int32
	var bc, bd, be, L, bf, bg, N, bh, bi, O, bj, bk, bl, bm, bn, b3 int32
	var s, P, Q, bo, bp, bq, B int32
	var b4 int64
	_, _ = bx, bC
	an = 0
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	bs = m.G1
	b4 = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	if l3 == an {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 27332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 102944
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, E+102398, b)
	a = m.M
b:
	bq = m.G1
	Fn2173(m, bq+27309, 252, bq+1168)
	a = m.M
	B = 0
d:
	m.G0 = b + 80
	return B
v:
	bo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bo {
		B = Q
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bp
	if bp != 0 {
		B = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = Q
	goto d
D:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(t)+92))
	T = bD
E:
	o = *(*int32)(unsafe.Add(a, uint32(T)))
	if o == 0 {
		goto F
	}
	bE = m.G5
	if o != bE {
		goto G
	}
F:
	au = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if au != 0 {
		T = au
		goto E
	}
	U = 0
	W = U
	h = U
	i = U
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	bG = m.G9
	Y = Fn2169(m, bG, b+60, -2147483647)
	a = m.M
	if Y == X {
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)+92))
	F = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = W
	if F == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	if h == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if i == 0 {
		s = d
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		s = d
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		s = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = d
e:
	if s == 0 {
		B = Y
		goto d
	}
	P = s
	Q = Y
	goto v
J:
	if n == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+87)))
	if bz&32 == aq {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
K:
	P = d
	Q = d
	goto v
t:
	if l2 != 1 {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ap + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	d = D
	goto i
u:
	bt = m.G1
	bu = Fn2300(m, l3, l1+l2<<2, b+56, b+52, l2, R, bt+27332)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bu < 0 {
		goto J
	}
	if l2 != 0 {
		d = n
		goto i
	}
	if n != 0 {
		d = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 27332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 102944
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, C+102398, b+32)
	a = m.M
	goto b
B:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	goto u
G:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
N:
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
O:
	bF = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	W = o
	h = V
	i = bF
	goto H
I:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	aE = *(*int32)(unsafe.Add(a, uint32(t)+88))
	if aE == Z {
		c = X
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	c = bH
P:
	bI = m.G15
	p = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = m.G35
	if c == p {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if c == f {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+84))
	if -1 < bL {
		goto w
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bM&64 == 0 {
		goto w
	}
	if p == 0 {
		goto Q
	}
	u = 1
	if c == p {
		e = u
		goto a
	}
	if c == f {
		e = u
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aa != 0 {
		goto R
	}
	ab = c
S:
	if ab == 0 {
		goto T
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ab)+128))
	if aF != p {
		ab = aF
		goto S
	}
	e = u
a:
	G = e
j:
	aO = G
U:
	if aO != 0 {
		goto f
	}
	g = 0
	r = 257
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	K = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = W
	if K == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	if h == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	if g == 0 {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bn = m.G1
	Fn2173(m, bn+27309, r, bn+1168)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s = b3
	goto e
f:
	H = m.G1
	Fn2173(m, H+27309, 257, H+1168)
	a = m.M
	Fn2310(m, t, b+76, b+72, b+68)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[37])))
	ak = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[38])))
	bT = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bS, ak, bT)
	a = m.M
	if v == 0 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		j = v
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aP + 1
	j = v
x:
	bX = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[39])))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aT == 0 {
		goto W
	}
	bZ = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, j, aS)
	a = m.M
	k = bZ
X:
	w = 259
	if k == 0 {
		g = j
		r = w
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b2 = m.G28
	if b1 == b2 {
		goto Y
	}
	l = 0
	I = b + 60
	q = k
	J = -2147483648
r:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	z = Fn2169(m, q, I, J)
	a = m.M
	if l == a0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	A = 0
	if z == A {
		g = A
		r = w
		goto c
	}
	a5 = 0
	Fn2210(m, z, a5, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		g = A
		r = w
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		g = A
		r = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	g = A
	r = w
	goto c
w:
	bQ = m.Env.PyErr_GivenExceptionMatches(m, c, p)
	a = m.M
	if bQ != 0 {
		goto f
	}
	bR = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	aO = bR
	goto U
Q:
	aJ = 1
	if c == f {
		e = aJ
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ag == 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if 1 <= aK {
		goto aa
	}
	G = 0
	goto j
T:
	bN = m.G20
	if p == bN {
		e = u
		goto a
	}
	af = c
ab:
	if af == 0 {
		goto ac
	}
	aI = *(*int32)(unsafe.Add(a, uint32(af)+128))
	if aI != f {
		af = aI
		goto ab
	}
	e = u
	goto a
R:
	aG = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if !(1 <= aG) {
		G = 0
		goto j
	}
	ac = aa + 16
	ad = aG + -1
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = base.B2i32(aH == p) | base.B2i32(aH == f)
	if ae != 0 {
		e = ae
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto ad
	}
	e = ae
	goto a
ac:
	bO = m.G20
	G = base.B2i32(f == bO)
	goto j
Z:
	aj = c
ae:
	if aj == 0 {
		goto af
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aj)+128))
	if aN != f {
		aj = aN
		goto ae
	}
	e = aJ
	goto a
aa:
	ah = ag + 16
	ai = aK + -1
ag:
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	aM = base.B2i32(aL == f)
	if aL == f {
		e = aM
		goto a
	}
	if ai != 0 {
		ah = ah + 4
		ai = ai + -1
		goto ag
	}
	e = aM
	goto a
af:
	bP = m.G20
	e = base.B2i32(f == bP)
	goto a
A:
	g = 0
	r = 259
	goto c
V:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto ah
	}
	bU = m.G17
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aQ, bV)
	a = m.M
	if bW == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aR = Fn2176(m, ak)
	a = m.M
	if aR == 0 {
		goto A
	}
	j = aR
	goto x
W:
	b0 = m.Env.PyObject_GetAttr(m, j, aS)
	a = m.M
	k = b0
	goto X
Y:
	x = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aW + 1
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aX + 1
aj:
	al = 1
	am = b + 56
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		l = y
		I = am
		q = x
		J = al
		goto r
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		l = y
		I = am
		q = x
		J = al
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = y
	I = am
	q = x
	J = al
	goto r
}
func Fn2380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, a9, b, ba, N, O, ab, bb, bc, l, C, bd, be, bf, D, ac int32
	var P, ad, E, ae, bg, af, ag, u, bh, F, bi, bj, bk, ah, ai, bl int32
	var aj, ak, al, am, an, ao, c, ap, bm, Q, bn, v, aq, ar, bo, bp int32
	var bq, as, j, br, bs, R, S, at, au, av, aw, r, w, ax, ay, az int32
	var aA, aB, aC, aD, G, s, aE, bt, bu, aF, aG, aH, H, bv, aI, d int32
	var T, I, n, h, bw, bx, aJ, by, U, aK, V, aL, W, aM, X, aN int32
	var aO, bz, bA, bB, aP, aQ, aR, aS, e, aT, Y, aU, bC, bD, bE, Z int32
	var aV, bF, bG, bH, x, bI, bJ, bK, bL, i, y, z, aW, A, aX, aY int32
	var bM, J, K, o, p, t, aZ, a0, a1, a2, f, g, a3, k, q, a4 int32
	var a5, L, a6, a7, B int32
	var bN, a8 int64
	_, _, _ = bf, bh, bk
	aa = 0
	a9 = m.G0
	b = a9 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ba = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	if l3 == aa {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto b
	}
	if N == 0 {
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
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 28406
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 102944
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, F+102398, b)
	a = m.M
b:
	ao = m.G1
	Fn2173(m, ao+28383, 481, ao+1168)
	a = m.M
	B = 0
d:
	m.G0 = b + 64
	return B
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L == 0 {
		B = k
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a6 {
		B = k
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	if a7 != 0 {
		B = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = k
	goto d
a:
	a3 = m.G1
	Fn2173(m, a3+28383, f, a3+1168)
	a = m.M
	k = 0
	q = g
	goto c
p:
	ap = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[37])))
	Q = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[41])))
	bn = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bm, Q, bn)
	a = m.M
	if v == 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		j = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aq + 1
	j = v
q:
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = m.G28
	if br == bs {
		goto D
	}
	r = 0
	w = j
	ax = b + 60
	ay = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	az = Fn2169(m, w, ax, ay)
	a = m.M
	if r == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if az != 0 {
		goto F
	}
	f = 482
	g = c
	goto a
s:
	bl = *(*int32)(unsafe.Add(a, uint32(E)+152))
	aj = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, E, 0)
	a = m.M
	if aj != 0 {
		c = aj
		goto p
	}
	ak = 481
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		f = ak
		g = al
		goto a
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	f = ak
	g = an
	goto a
G:
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
g:
	ad = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[42])))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[43])))
	if ae < 1 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bg != 16 {
		goto s
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[43]))) = ag
	u = *(*int32)(unsafe.Add(a, uint32(af+879140+ag<<2)+2200))
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(u))) = a8
	bh = m.Env.PyObject_Init(m, u, E)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	c = u
	goto p
m:
	if l2 != 1 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	P = D
	goto g
n:
	bb = m.G1
	bc = Fn2300(m, l3, l1+l2<<2, b+56, b+52, l2, N, bb+28406)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bc < 0 {
		goto G
	}
	if l2 != 0 {
		P = l
		goto g
	}
	if l != 0 {
		P = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 28406
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 102944
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, C+102398, b+32)
	a = m.M
	goto b
A:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	goto n
C:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto t
	}
	bo = m.G17
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, ar, bp)
	a = m.M
	if bq != 0 {
		goto J
	}
	f = 482
	g = c
	goto a
t:
	as = Fn2176(m, Q)
	a = m.M
	if as != 0 {
		j = as
		goto q
	}
	f = 482
	g = c
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
D:
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
K:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
L:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	r = S
	w = R
	ax = b + 56
	ay = 2
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		f = 487
		g = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bt = m.G12
	if aE == bt {
		goto M
	}
	bu = m.G29
	if aE != bu {
		goto N
	}
M:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if aF <= 1073741823 {
		goto O
	}
	d = s
	T = 0
	I = 0
v:
	n = T
	h = 0
P:
	if I != 0 {
		goto Q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bw != bx {
		goto R
	}
	if aJ <= n {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(by+n<<2)))
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if aK < 1073741824 {
		W = U
		aM = aK
		goto w
	}
	X = U
x:
	aW = n + 1
	A = X
S:
	if h == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	bM = m.Env.PyDict_SetItem(m, G, A, A)
	a = m.M
	if bM == 0 {
		n = aW
		h = A
		goto P
	}
	J = d
	K = A
i:
	Fn2149(m, K)
	a = m.M
	o = J
	p = 487
	t = G
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if o == 0 {
		f = p
		g = c
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		f = p
		g = c
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		f = p
		g = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = p
	g = c
	goto a
N:
	aH = 0
	H = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if H != 0 {
		goto T
	}
	J = 0
	K = aH
	goto i
O:
	*(*int32)(unsafe.Add(a, uint32(s))) = aF + 1
	aG = 0
	d = s
	T = aG
	I = aG
	goto v
T:
	bv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bv)+112))
	if aI == 0 {
		J = H
		K = aH
		goto i
	}
	d = H
	T = -1
	I = aI
	goto v
e:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if h == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto U
	}
	f = 489
	g = c
	goto a
Q:
	aN = m.T0[I].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aN != 0 {
		aW = n
		A = aN
		goto S
	}
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto e
	}
	bz = m.G30
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = Fn2199(m, aO, bA)
	a = m.M
	if bB == 0 {
		J = d
		K = h
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(W))) = aM + 1
	X = W
	goto x
R:
	if aJ <= n {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+16+n<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aL {
		X = V
		goto x
	}
	W = V
	aM = aL
	goto w
U:
	aT = 0
	Y = 489
	aU = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[44])))
	bD = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[45])))
	bE = m.Env.PyDict_SetItem(m, e, bC, bD)
	a = m.M
	if bE < aT {
		o = aT
		p = Y
		t = e
		goto j
	}
	Z = 0
	aV = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[46])))
	bG = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[45])))
	bH = m.Env.PyDict_SetItem(m, e, bF, bG)
	a = m.M
	if bH < Z {
		o = Z
		p = Y
		t = e
		goto j
	}
	x = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[48])))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[37])))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	i = Fn2168(m, x+707848, bI, c, bJ, bK, bL)
	a = m.M
	if i == 0 {
		o = Z
		p = Y
		t = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = e
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	if y == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= z {
		k = i
		q = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
	if z == 1073741823 {
		k = i
		q = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		k = i
		q = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = i
	q = c
	goto c
}
func Fn2869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a1, b, E, F, G, R, H, S, I, a2, a3, T, a4, U, a5 int32
	var V, k, W, a6, X, a7, Y, l, Z, a8, aa, a9, ab, n, ba, J int32
	var bb, K, ac, L, ad, bc, g, bd, ae, be, af, bf, o, p, bg, bh int32
	var bi, q, r, s, ag, bj, bk, bl, N, bm, h, ah, ai, bn, bo, bp int32
	var aj, d, bq, br, O, P, ak, al, am, an, e, c, ao, ap, aq, bs int32
	var f, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, i, t int32
	var aE, aF, u, aG, aH, v, aI, aJ, w, aK, aL, x, aM, aN, aO, y int32
	var bt, bu, bv, z, aP, aQ, A, aR, aS, B, aT, aU, C, aV, aW, D int32
	var aX, aY, aZ, j int32
	var a0, bw, bx, by int64
	_, _ = bi, bv
	Q = 0
	a1 = m.G0
	b = a1 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	E = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	if l3 == Q {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto e
	}
	if F == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 65042
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21592
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, p+102398, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	aZ = m.G1
	Fn2729(m, aZ+65016, 524, aZ+2572)
	a = m.M
	j = 0
c:
	m.G0 = b + 128
	return j
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 65042
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21592
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+102398, b+32)
	a = m.M
	goto e
d:
	ag = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[53])))
	N = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[54])))
	bm = *(*int32)(unsafe.Add(a, uint32(N)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bl, N, bm)
	a = m.M
	if h == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		d = h
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
	d = h
t:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G28
	if bq == br {
		goto B
	}
	e = d
	c = 0
	ao = b + 96 | 4
	ap = -2147483648
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	aq = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	f = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[56])))
	if f == 0 {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
E:
	as = m.Env.PyObject_Vectorcall(m, e, ao, ap, f)
	a = m.M
	if c == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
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
	if as == 0 {
		goto a
	}
	i = as
F:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		j = i
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		j = i
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = i
	goto c
p:
	if l2 != 2 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	bc = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bc)))
	if g < 1073741824 {
		goto I
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
J:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
w:
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	q = o
	r = o
	s = o
	goto d
q:
	I = 0
	a2 = m.G1
	a3 = Fn2834(m, l3, l1+l2<<2, b+96, I, b+64, l2, F, a2+65042, I)
	a = m.M
	if a3 < I {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T != 0 {
		k = T
		goto K
	}
	a4 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < U {
		goto L
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = U + 1
L:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	k = V
K:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W != 0 {
		l = W
		goto M
	}
	a6 = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < X {
		goto N
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = X + 1
N:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	l = Y
M:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z != 0 {
		n = Z
		goto O
	}
	a8 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aa {
		goto P
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = aa + 1
P:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	n = ab
O:
	if 1 < uint32(l2) {
		q = k
		r = n
		s = l
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if ba == 0 {
		aO = l2
		goto s
	}
	J = l2 + 1
	if J == 2 {
		q = k
		r = n
		s = l
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+64+J<<2)))
	if bb == 0 {
		aO = J
		goto s
	}
	q = k
	r = n
	s = l
	goto d
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	goto q
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	goto r
S:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	if 1073741821 < g {
		goto w
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = g + 3
	goto w
I:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if g != 1073741823 {
		goto S
	}
	goto J
a:
	aD = m.G1
	Fn2729(m, aD+65016, 541, aD+2572)
	a = m.M
	i = 0
	goto F
A:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto T
	}
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ai, bo)
	a = m.M
	if bp == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	aj = Fn2745(m, N)
	a = m.M
	if aj == 0 {
		goto a
	}
	d = aj
	goto t
B:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
U:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	e = O
	c = P
	ao = b + 96
	ap = 1
	goto C
D:
	if c == 0 {
		goto o
	}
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
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a3, b, y, z, A, R, B, a4, a5, S, a6, T, a7, U, C int32
	var V, a8, W, a9, X, D, Y, ba, Z, bb, aa, E, ab, bc, ac, bd int32
	var ad, F, be, l, bf, bg, bh, n, ae, af, G, ag, bi, g, bj, ah int32
	var ai, bk, aj, bl, bm, ak, H, bn, bo, h, I, J, K, L, al, bp int32
	var bq, N, br, i, am, o, bs, bt, bu, p, an, ao, q, ap, aq, r int32
	var ar, as, s, at, au, av, aw, bv, bw, bx, ax, d, by, bz, O, P int32
	var ay, az, aA, aB, c, e, aC, aD, aE, bA, f, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, j, t, aS, aT, u, aU, aV, v int32
	var aW, aX, w, aY, aZ, x, a0, a1, k int32
	var a2, bB, bC, bD int64
	_, _ = bh, bu
	Q = 0
	a3 = m.G0
	b = a3 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	y = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	if l3 == Q {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 71317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, o+102398, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	av = m.G1
	Fn2729(m, av+71291, 1562, av+2572)
	a = m.M
	k = 0
c:
	m.G0 = b + 128
	return k
s:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto i
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto k
	}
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		k = j
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		k = j
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = j
	goto c
a:
	aR = m.G1
	Fn2729(m, aR+71291, 1591, aR+2572)
	a = m.M
	j = 0
	goto s
m:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = m.G28
	if by == bz {
		goto z
	}
	c = 0
	e = d
	aC = b + 96 | 4
	aD = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	aE = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	f = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[61])))
	if f == 0 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aF + 1
C:
	aG = m.Env.PyObject_Vectorcall(m, e, aC, aD, f)
	a = m.M
	if c == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aG == 0 {
		goto a
	}
	j = aG
	goto s
D:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto E
	}
	bv = m.G17
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, aw, bw)
	a = m.M
	if bx == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	ax = Fn2745(m, N)
	a = m.M
	if ax == 0 {
		goto a
	}
	d = ax
	goto m
o:
	al = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[53])))
	N = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[54])))
	br = *(*int32)(unsafe.Add(a, uint32(N)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bq, N, br)
	a = m.M
	if i == 0 {
		goto D
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
	d = i
	goto m
q:
	if l2 != 1 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bi = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	if g < 1073741824 {
		goto G
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
H:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	bk = *(*int32)(unsafe.Add(a, uint32(ai)))
	H = bk
I:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	if 1073741823 < H {
		goto v
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = H + 1
v:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	I = h
	J = h
	K = h
	L = h
	goto o
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
r:
	B = 0
	a4 = m.G1
	a5 = Fn2834(m, l3, l1+l2<<2, b+96, B, b+64, l2, z, a4+71317, B)
	a = m.M
	if a5 < B {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S != 0 {
		C = S
		goto J
	}
	a6 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < T {
		goto K
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	C = U
J:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		D = V
		goto L
	}
	a8 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < W {
		goto M
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = W + 1
M:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	D = X
L:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y != 0 {
		E = Y
		goto N
	}
	ba = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Z {
		goto O
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = Z + 1
O:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	E = aa
N:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab != 0 {
		F = ab
		goto P
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto Q
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
Q:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	F = ad
P:
	if l2 != 0 {
		I = C
		J = F
		K = D
		L = E
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if be != 0 {
		I = C
		J = F
		K = D
		L = E
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 71317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, l+102398, b+32)
	a = m.M
	goto d
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	goto r
S:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	if g < 1073741822 {
		goto T
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	goto v
G:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	if g != 1073741823 {
		goto S
	}
	goto H
T:
	bm = m.G5
	ak = g + 3
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	H = ak
	goto I
z:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ay + 1
U:
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
V:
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
	c = P
	e = O
	aC = b + 96
	aD = 1
	goto A
B:
	if c == 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a3, b, y, z, A, R, B, a4, a5, S, a6, T, a7, U, C int32
	var V, a8, W, a9, X, D, Y, ba, Z, bb, aa, E, ab, bc, ac, bd int32
	var ad, F, be, l, bf, bg, bh, n, ae, af, G, ag, bi, g, bj, ah int32
	var ai, bk, aj, bl, bm, ak, H, bn, bo, h, I, J, K, L, al, bp int32
	var bq, N, br, i, am, o, bs, bt, bu, p, an, ao, q, ap, aq, r int32
	var ar, as, s, at, au, av, aw, bv, bw, bx, ax, d, by, bz, O, P int32
	var ay, az, aA, aB, c, e, aC, aD, aE, bA, f, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, j, t, aS, aT, u, aU, aV, v int32
	var aW, aX, w, aY, aZ, x, a0, a1, k int32
	var a2, bB, bC, bD int64
	_, _ = bh, bu
	Q = 0
	a3 = m.G0
	b = a3 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	y = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	if l3 == Q {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 68986
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, o+102398, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	av = m.G1
	Fn2729(m, av+68960, 1605, av+2572)
	a = m.M
	k = 0
c:
	m.G0 = b + 128
	return k
s:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto i
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto k
	}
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		k = j
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		k = j
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = j
	goto c
a:
	aR = m.G1
	Fn2729(m, aR+68960, 1637, aR+2572)
	a = m.M
	j = 0
	goto s
m:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = m.G28
	if by == bz {
		goto z
	}
	c = 0
	e = d
	aC = b + 96 | 4
	aD = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	aE = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	f = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[61])))
	if f == 0 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aF + 1
C:
	aG = m.Env.PyObject_Vectorcall(m, e, aC, aD, f)
	a = m.M
	if c == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aG == 0 {
		goto a
	}
	j = aG
	goto s
D:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto E
	}
	bv = m.G17
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, aw, bw)
	a = m.M
	if bx == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	ax = Fn2745(m, N)
	a = m.M
	if ax == 0 {
		goto a
	}
	d = ax
	goto m
o:
	al = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[53])))
	N = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[54])))
	br = *(*int32)(unsafe.Add(a, uint32(N)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bq, N, br)
	a = m.M
	if i == 0 {
		goto D
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
	d = i
	goto m
q:
	if l2 != 1 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bi = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	if g < 1073741824 {
		goto G
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
H:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	bk = *(*int32)(unsafe.Add(a, uint32(ai)))
	H = bk
I:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	if 1073741823 < H {
		goto v
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = H + 1
v:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	I = h
	J = h
	K = h
	L = h
	goto o
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
r:
	B = 0
	a4 = m.G1
	a5 = Fn2834(m, l3, l1+l2<<2, b+96, B, b+64, l2, z, a4+68986, B)
	a = m.M
	if a5 < B {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S != 0 {
		C = S
		goto J
	}
	a6 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < T {
		goto K
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	C = U
J:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		D = V
		goto L
	}
	a8 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < W {
		goto M
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = W + 1
M:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	D = X
L:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y != 0 {
		E = Y
		goto N
	}
	ba = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Z {
		goto O
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = Z + 1
O:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	E = aa
N:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab != 0 {
		F = ab
		goto P
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto Q
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
Q:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	F = ad
P:
	if l2 != 0 {
		I = C
		J = F
		K = D
		L = E
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if be != 0 {
		I = C
		J = F
		K = D
		L = E
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, l+102398, b+32)
	a = m.M
	goto d
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	goto r
S:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	if g < 1073741822 {
		goto T
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	goto v
G:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	if g != 1073741823 {
		goto S
	}
	goto H
T:
	bm = m.G5
	ak = g + 3
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	H = ak
	goto I
z:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ay + 1
U:
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
V:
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
	c = P
	e = O
	aC = b + 96
	aD = 1
	goto A
B:
	if c == 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a3, b, y, z, A, R, B, a4, a5, S, a6, T, a7, U, C int32
	var V, a8, W, a9, X, D, Y, ba, Z, bb, aa, E, ab, bc, ac, bd int32
	var ad, F, be, l, bf, bg, bh, n, ae, af, G, ag, bi, g, bj, ah int32
	var ai, bk, aj, bl, bm, ak, H, bn, bo, h, I, J, K, L, al, bp int32
	var bq, N, br, i, am, o, bs, bt, bu, p, an, ao, q, ap, aq, r int32
	var ar, as, s, at, au, av, aw, bv, bw, bx, ax, d, by, bz, O, P int32
	var ay, az, aA, aB, c, e, aC, aD, aE, bA, f, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, j, t, aS, aT, u, aU, aV, v int32
	var aW, aX, w, aY, aZ, x, a0, a1, k int32
	var a2, bB, bC, bD int64
	_, _ = bh, bu
	Q = 0
	a3 = m.G0
	b = a3 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	y = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	if l3 == Q {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 71131
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, o+102398, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	av = m.G1
	Fn2729(m, av+71105, 3115, av+2572)
	a = m.M
	k = 0
c:
	m.G0 = b + 128
	return k
s:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto i
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto k
	}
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		k = j
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		k = j
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = j
	goto c
a:
	aR = m.G1
	Fn2729(m, aR+71105, 3141, aR+2572)
	a = m.M
	j = 0
	goto s
m:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = m.G28
	if by == bz {
		goto z
	}
	c = 0
	e = d
	aC = b + 96 | 4
	aD = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	aE = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	f = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[67])))
	if f == 0 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aF + 1
C:
	aG = m.Env.PyObject_Vectorcall(m, e, aC, aD, f)
	a = m.M
	if c == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aG == 0 {
		goto a
	}
	j = aG
	goto s
D:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto E
	}
	bv = m.G17
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, aw, bw)
	a = m.M
	if bx == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	ax = Fn2745(m, N)
	a = m.M
	if ax == 0 {
		goto a
	}
	d = ax
	goto m
o:
	al = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[53])))
	N = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[54])))
	br = *(*int32)(unsafe.Add(a, uint32(N)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bq, N, br)
	a = m.M
	if i == 0 {
		goto D
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
	d = i
	goto m
q:
	if l2 != 1 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bi = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	if g < 1073741824 {
		goto G
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
H:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	bk = *(*int32)(unsafe.Add(a, uint32(ai)))
	H = bk
I:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	if 1073741823 < H {
		goto v
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = H + 1
v:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	I = h
	J = h
	K = h
	L = h
	goto o
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
r:
	B = 0
	a4 = m.G1
	a5 = Fn2834(m, l3, l1+l2<<2, b+96, B, b+64, l2, z, a4+71131, B)
	a = m.M
	if a5 < B {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S != 0 {
		C = S
		goto J
	}
	a6 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < T {
		goto K
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	C = U
J:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		D = V
		goto L
	}
	a8 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < W {
		goto M
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = W + 1
M:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	D = X
L:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y != 0 {
		E = Y
		goto N
	}
	ba = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Z {
		goto O
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = Z + 1
O:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	E = aa
N:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab != 0 {
		F = ab
		goto P
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto Q
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
Q:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	F = ad
P:
	if l2 != 0 {
		I = C
		J = F
		K = D
		L = E
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if be != 0 {
		I = C
		J = F
		K = D
		L = E
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 71131
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, l+102398, b+32)
	a = m.M
	goto d
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	goto r
S:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	if g < 1073741822 {
		goto T
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	goto v
G:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	if g != 1073741823 {
		goto S
	}
	goto H
T:
	bm = m.G5
	ak = g + 3
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	H = ak
	goto I
z:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ay + 1
U:
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
V:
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
	c = P
	e = O
	aC = b + 96
	aD = 1
	goto A
B:
	if c == 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a1, b, E, F, G, R, H, S, I, a2, a3, T, a4, U, a5 int32
	var V, k, W, a6, X, a7, Y, l, Z, a8, aa, a9, ab, n, ba, J int32
	var bb, K, ac, L, ad, bc, g, bd, ae, be, af, bf, o, p, bg, bh int32
	var bi, q, r, s, ag, bj, bk, bl, N, bm, h, ah, ai, bn, bo, bp int32
	var aj, d, bq, br, O, P, ak, al, am, an, e, c, ao, ap, aq, bs int32
	var f, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, i, t int32
	var aE, aF, u, aG, aH, v, aI, aJ, w, aK, aL, x, aM, aN, aO, y int32
	var bt, bu, bv, z, aP, aQ, A, aR, aS, B, aT, aU, C, aV, aW, D int32
	var aX, aY, aZ, j int32
	var a0, bw, bx, by int64
	_, _ = bi, bv
	Q = 0
	a1 = m.G0
	b = a1 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	E = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	if l3 == Q {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto e
	}
	if F == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 70208
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21592
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, p+102398, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	aZ = m.G1
	Fn2729(m, aZ+70182, 3424, aZ+2572)
	a = m.M
	j = 0
c:
	m.G0 = b + 128
	return j
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 70208
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21592
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+102398, b+32)
	a = m.M
	goto e
d:
	ag = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[53])))
	N = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[54])))
	bm = *(*int32)(unsafe.Add(a, uint32(N)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bl, N, bm)
	a = m.M
	if h == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		d = h
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
	d = h
t:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G28
	if bq == br {
		goto B
	}
	e = d
	c = 0
	ao = b + 96 | 4
	ap = -2147483648
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	aq = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	f = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[72])))
	if f == 0 {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
E:
	as = m.Env.PyObject_Vectorcall(m, e, ao, ap, f)
	a = m.M
	if c == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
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
	if as == 0 {
		goto a
	}
	i = as
F:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		j = i
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		j = i
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = i
	goto c
p:
	if l2 != 2 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	bc = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bc)))
	if g < 1073741824 {
		goto I
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
J:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
w:
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	q = o
	r = o
	s = o
	goto d
q:
	I = 0
	a2 = m.G1
	a3 = Fn2834(m, l3, l1+l2<<2, b+96, I, b+64, l2, F, a2+70208, I)
	a = m.M
	if a3 < I {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T != 0 {
		k = T
		goto K
	}
	a4 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < U {
		goto L
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = U + 1
L:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	k = V
K:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W != 0 {
		l = W
		goto M
	}
	a6 = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < X {
		goto N
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = X + 1
N:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	l = Y
M:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z != 0 {
		n = Z
		goto O
	}
	a8 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aa {
		goto P
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = aa + 1
P:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	n = ab
O:
	if 1 < uint32(l2) {
		q = k
		r = n
		s = l
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if ba == 0 {
		aO = l2
		goto s
	}
	J = l2 + 1
	if J == 2 {
		q = k
		r = n
		s = l
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+64+J<<2)))
	if bb == 0 {
		aO = J
		goto s
	}
	q = k
	r = n
	s = l
	goto d
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	goto q
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	goto r
S:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	if 1073741821 < g {
		goto w
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = g + 3
	goto w
I:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if g != 1073741823 {
		goto S
	}
	goto J
a:
	aD = m.G1
	Fn2729(m, aD+70182, 3462, aD+2572)
	a = m.M
	i = 0
	goto F
A:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto T
	}
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ai, bo)
	a = m.M
	if bp == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	aj = Fn2745(m, N)
	a = m.M
	if aj == 0 {
		goto a
	}
	d = aj
	goto t
B:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
U:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	e = O
	c = P
	ao = b + 96
	ap = 1
	goto C
D:
	if c == 0 {
		goto o
	}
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
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn3301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, aa, a4, D, ab, N, ac, O, ad, a5, a6, P, ae, Q, af int32
	var E, a7, a8, a9, ba, bb, ag, R, S, ah, bc, ai, aj, T, q, r int32
	var bd, be, bf, bg, ak, al, j, d, bh, U, bi, u, am, an, bj, bk int32
	var bl, ao, k, ap, aq, ar, bm, as, bn, at, bo, bp, g, s, t, bq int32
	var au, br, av, bs, bt, l, c, aw, ax, ay, az, bu, bv, bw, bx, aA int32
	var aB, by, F, aC, aD, n, aE, bz, aF, bA, aG, bB, bC, h, bD, aH int32
	var bE, aI, bF, bG, o, aJ, i, aK, aL, aM, aN, v, V, W, X, Y int32
	var aO, Z, aP, aQ, aR, aS, w, x, y, z, A, aT, bH, G, H, e int32
	var f, aU, aV, p, I, aW, aX, B, J, bI, bJ, bK, K, aY, aZ, L int32
	var a0, a1, a2, C int32
	var bL int64
	_, _ = a9, bK
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	bL = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	if l3 == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto j
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto k
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 88411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 21592
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, E+102398, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	a2 = m.G1
	Fn3161(m, a2+88325, 378, a2+811)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 88411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 21592
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, J+102398, b+32)
	a = m.M
	goto c
E:
	B = q + 2
	goto b
F:
	B = q + 3
	goto b
f:
	al = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[75])))
	U = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[76])))
	bi = *(*int32)(unsafe.Add(a, uint32(U)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bh, U, bi)
	a = m.M
	if u == 0 {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		k = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
	k = u
l:
	ap = m.Env.PyObject_IsInstance(m, j, k)
	a = m.M
	if ap != -1 {
		goto H
	}
	W = k
	X = 0
	Y = 379
m:
	aO = 0
	w = W
	x = aO
	y = X
	z = aO
	A = Y
g:
	Fn3129(m, w)
	a = m.M
	Fn3129(m, y)
	a = m.M
	Fn3129(m, x)
	a = m.M
	Fn3129(m, z)
	a = m.M
	aT = m.G1
	Fn3161(m, aT+88325, A, aT+811)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = 0
	H = bH
n:
	if H == 0 {
		p = G
		goto i
	}
	e = G
	f = H
a:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		p = e
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		p = e
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = e
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		C = p
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		C = p
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		C = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	C = p
	goto e
o:
	ag = (2 - l2) & 3
	if ag == 0 {
		T = l2
		goto I
	}
	R = l2
	S = b + 72 + l2<<2
	ah = ag
J:
	bc = *(*int32)(unsafe.Add(a, uint32(S)))
	if bc == 0 {
		B = R
		goto b
	}
	ai = R + 1
	aj = ah + -1
	if aj != 0 {
		R = ai
		S = S + 4
		ah = aj
		goto J
	}
	T = ai
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = T
	r = b + 72 + T<<2
K:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if bd == 0 {
		B = q
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if be != 0 {
		goto L
	}
	B = q + 1
	goto b
B:
	ba = m.G1
	bb = Fn3268(m, l3, ab, b+56, b+72, l2, D, ba+88411)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto f
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	a5 = m.G1
	a6 = Fn3268(m, l3, ab, b+56, b+72, l2, D, a5+88411)
	a = m.M
	if a6 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
C:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto k
L:
	bf = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bf == 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bg == 0 {
		goto F
	}
	ak = q + 4
	if ak != 2 {
		q = ak
		r = r + 16
		goto K
	}
	goto f
p:
	w = 0
	x = aP
	y = aQ
	z = aR
	A = aS
	goto g
q:
	Z = 0
	aP = Z
	aQ = Z
	aR = Z
	aS = 379
	goto p
G:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto Q
	}
	bj = m.G17
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, an, bk)
	a = m.M
	if bl == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ao = Fn3164(m, U)
	a = m.M
	if ao == 0 {
		goto q
	}
	k = ao
	goto l
H:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if ap == 0 {
		goto R
	}
	bm = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[77])))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if at == 0 {
		goto S
	}
	bo = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	g = bo
T:
	s = 380
	t = 0
	if g == t {
		goto s
	}
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[77])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if av == 0 {
		goto U
	}
	bs = m.T0[av].(func(*base.Module, int32, int32) int32)(m, j, au)
	a = m.M
	l = bs
V:
	if l == 0 {
		W = t
		X = g
		Y = s
		goto m
	}
	c = Fn3302(m, g, l)
	a = m.M
	if c != 0 {
		goto W
	}
	w = t
	x = l
	y = g
	z = 0
	A = s
	goto g
s:
	W = t
	X = 0
	Y = s
	goto m
t:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD == 0 {
		goto X
	}
	if 1073741823 < n {
		goto u
	}
	aE = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bz = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[78])))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aG == 0 {
		goto Y
	}
	bB = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	h = bB
Z:
	if h == 0 {
		goto s
	}
	bD = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[78])))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aI == 0 {
		goto aa
	}
	bF = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, j, aH)
	a = m.M
	o = bF
ab:
	if o != 0 {
		goto ac
	}
	aJ = 0
	w = t
	x = aJ
	y = aJ
	z = h
	A = s
	goto g
R:
	by = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[79])))
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		G = F
		H = d
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aC + 1
	G = F
	H = d
	goto n
S:
	bp = m.Env.PyObject_GetAttr(m, d, as)
	a = m.M
	g = bp
	goto T
U:
	bt = m.Env.PyObject_GetAttr(m, j, au)
	a = m.M
	l = bt
	goto V
W:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	bu = m.G23
	if c == bu {
		goto x
	}
	bv = m.G24
	if c == bv {
		goto x
	}
	bw = m.G5
	if c != bw {
		goto ad
	}
x:
	bx = m.G23
	aD = base.B2i32(c == bx)
	goto t
ad:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aA <= aB {
		aD = aB
		goto t
	}
	aP = 0
	aQ = aA
	aR = c
	aS = s
	goto p
y:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	e = V
	f = d
	goto a
aa:
	bG = m.Env.PyObject_GetAttr(m, j, aH)
	a = m.M
	o = bG
	goto ab
X:
	if 1073741823 < n {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n == 0 {
		V = c
		goto y
	}
	e = c
	f = d
	goto a
Y:
	bC = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	h = bC
	goto Z
ac:
	i = Fn3302(m, h, o)
	a = m.M
	if i == 0 {
		w = t
		x = o
		y = 0
		z = h
		A = s
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
	if v == 1073741823 {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		e = i
		f = d
		goto a
	}
	V = i
	goto y
}
func Fn4409(m *base.Module) int32 {
	a := m.M
	var aI, b, t, aJ, u, i, aK, v, w, aL, x, y, aM, z, A, aN int32
	var B, j, aO, aP, C, D, aQ, E, F, aR, G, H, I, J, aS, K int32
	var c, aT, aU, aV, aW, aX, aY, aZ, a0, L, e, a1, a2, a3, N, O int32
	var a4, P, Q, R, k, a5, a6, S, T, a7, U, V, a8, W, l, a9 int32
	var ba, X, Y, Z, bb, aa, bc, ab, ac, ad, ae, bd, af, f, be, bf int32
	var bg, ag, ah, bh, ai, bi, bj, aj, ak, al, g, n, bk, am, an, h int32
	var ao, ap, aq, bl, ar, bm, as, o, bn, bo, at, p, bp, bq, au, q int32
	var br, bs, av, r, bt, bu, aw, bv, ax, bw, ay, d, az, aA, aB, aC int32
	var aD, s, bx, by, aE, aF, bz, aG, aH int32
	var bA, bB, bC, bD, bE, bF, bG int64
	aI = m.G0
	b = aI - 32
	m.G0 = b
	t = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[81]))) = u
	if u == 0 {
		goto a
	}
	i = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	bA = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	v = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[86]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[88]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[90]))) = B
	if B == 0 {
		goto a
	}
	j = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[94]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[96]))) = G
	if G == 0 {
		goto a
	}
	H = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(bB, int64(32))
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[100]))) = K
	if K == 0 {
		goto a
	}
	c = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	L = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))) = L
	if L == 0 {
		goto a
	}
	e = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	N = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[115]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(bC, int64(32))
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[116]))) = R
	if R == 0 {
		goto a
	}
	k = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	S = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[119]))) = U
	if U == 0 {
		goto a
	}
	V = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	W = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[121]))) = W
	if W == 0 {
		goto a
	}
	l = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	X = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(bD, int64(32))
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[124]))) = Z
	if Z == 0 {
		goto a
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	aa = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[126]))) = ab
	if ab == 0 {
		goto a
	}
	ac = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	ad = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[128]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	af = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[130]))) = af
	if af == 0 {
		goto a
	}
	f = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	ag = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	ai = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[136]))) = ai
	if ai == 0 {
		goto a
	}
	bi = m.G24
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = m.G1
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[137]))) = aj
	if aj == 0 {
		goto a
	}
	ak = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	al = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[139]))) = al
	if al == 0 {
		goto a
	}
	g = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	n = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	an = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141]))) = an
	if an == 0 {
		goto a
	}
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[142]))) = aq
	if aq == 0 {
		goto a
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	ar = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	as = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[144]))) = as
	if as == 0 {
		goto a
	}
	o = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	at = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145]))) = at
	if at == 0 {
		goto a
	}
	p = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	au = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147]))) = au
	if au == 0 {
		goto a
	}
	q = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[149]))) = av
	if av == 0 {
		goto a
	}
	r = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	aw = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[151]))) = aw
	if aw == 0 {
		goto a
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	ax = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	ay = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[153]))) = ay
	if ay == 0 {
		goto a
	}
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[154]))) = aB
	if aB == 0 {
		goto a
	}
	aC = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bG
	aD = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[156]))) = aD
	if aD == 0 {
		goto a
	}
	s = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	aE = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[159]))) = aE
	if aE == 0 {
		goto a
	}
	aF = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	aG = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[160]))) = aG
	if aG != 0 {
		aH = 0
		goto b
	}
a:
	aH = -1
b:
	m.G0 = b + 32
	return aH
}
func Fn4660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bh, b, bi, N, O, Y, bj, Z, bk, l, y, bl, bm, bn, z int32
	var aa, P, ab, bo, Q, bp, s, ac, A, bq, br, bs, ad, ae, af, bt int32
	var bu, bv, ag, d, bw, bx, R, S, ah, ai, aj, ak, o, t, al, am int32
	var an, g, ao, ap, aq, ar, as, by, T, bz, u, at, au, bA, bB, bC int32
	var av, e, bD, aw, bE, ax, bF, bG, h, ay, az, aA, bH, U, bI, v int32
	var aB, aC, bJ, bK, bL, aD, f, bM, aE, bN, aF, bO, bP, B, C, aG int32
	var aH, aI, c, aJ, aK, bQ, bR, bS, aL, aM, aN, bT, aO, bU, aP, bV int32
	var bW, n, aQ, aR, aS, aT, bX, bY, w, aU, aV, aW, aX, aY, D, E int32
	var F, aZ, a0, a1, a2, a3, a4, p, q, r, G, H, I, a5, a6, J int32
	var K, a7, V, W, a8, a9, i, j, ba, bb, bc, bd, k, L, be, bf int32
	var bg, x int32
	var bZ int64
	_, _ = bn, bs
	X = 0
	bh = m.G0
	b = bh - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	bi = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	if l3 == X {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto a
	}
	if N == 0 {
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 59575
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 102944
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, A+102398, b)
	a = m.M
a:
	bg = m.G1
	Fn4423(m, bg+59568, 962, bg+2220)
	a = m.M
	x = 0
e:
	m.G0 = b + 64
	return x
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L == 0 {
		x = k
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		x = k
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if bf != 0 {
		x = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	x = k
	goto e
c:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if i == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
o:
	i = a9
	j = 0
	goto c
g:
	a8 = m.G1
	Fn4423(m, a8+59568, W, a8+2220)
	a = m.M
	a9 = V
	goto o
p:
	V = 0
	W = 964
	goto g
f:
	a7 = m.G1
	Fn4423(m, a7+59568, K, a7+2220)
	a = m.M
	a9 = J
	goto o
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		J = G
		K = I
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		J = G
		K = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	J = G
	K = I
	goto f
r:
	G = 0
	H = h
	I = 964
	goto q
d:
	if q == 0 {
		J = p
		K = r
		goto f
	}
	G = p
	H = q
	I = r
	goto q
s:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	p = a1
	q = a3
	r = a4
	goto d
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		p = c
		q = E
		r = F
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		p = c
		q = E
		r = F
		goto d
	}
	a1 = c
	a2 = D
	a3 = E
	a4 = F
	goto s
h:
	aY = m.G1
	Fn4423(m, aY+59568, 963, aY+2220)
	a = m.M
	k = 0
	goto b
i:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = m.G28
	if bw == bx {
		goto D
	}
	o = 0
	t = d
	al = b + 60
	am = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	an = 0
	g = Fn4448(m, t, al, am, an)
	a = m.M
	if o == an {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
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
	if g == 0 {
		goto h
	}
	as = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[162])))
	T = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[87])))
	bz = *(*int32)(unsafe.Add(a, uint32(T)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, by, T, bz)
	a = m.M
	if u == 0 {
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		e = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	e = u
v:
	bD = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[164])))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ax == 0 {
		goto G
	}
	bF = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, e, aw)
	a = m.M
	h = bF
H:
	if h == 0 {
		C = e
		goto I
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aA = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[162])))
	U = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[87])))
	bI = *(*int32)(unsafe.Add(a, uint32(U)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bH, U, bI)
	a = m.M
	if v == 0 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		f = v
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
	f = v
x:
	bM = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[165])))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aF == 0 {
		goto K
	}
	bO = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, f, aE)
	a = m.M
	B = bO
L:
	if B != 0 {
		goto M
	}
	C = f
I:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if aG <= 1073741823 {
		goto N
	}
	p = 0
	q = h
	r = 964
	goto d
O:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto P
	}
	bt = m.G17
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, af, bu)
	a = m.M
	if bv == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ag = Fn4447(m, Q)
	a = m.M
	if ag == 0 {
		goto h
	}
	d = ag
	goto i
Q:
	if l == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
k:
	ab = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[162])))
	Q = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[163])))
	bp = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bo, Q, bp)
	a = m.M
	if s == 0 {
		goto O
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		d = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
	d = s
	goto i
l:
	if l2 != 1 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	P = z
	goto k
m:
	bj = m.G1
	Z = 0
	bk = Fn4566(m, l3, l1+l2<<2, b+56, b+52, l2, N, bj+59575, Z)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bk < Z {
		goto Q
	}
	if l2 != 0 {
		P = l
		goto k
	}
	if l != 0 {
		P = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 59575
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 102944
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, y+102398, b+32)
	a = m.M
	goto a
B:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	goto m
D:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
T:
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto y
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	o = S
	t = R
	al = b + 56
	am = 2
	goto E
F:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto V
	}
	bA = m.G17
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, au, bB)
	a = m.M
	if bC == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	av = Fn4447(m, T)
	a = m.M
	if av == 0 {
		goto p
	}
	e = av
	goto v
G:
	bG = m.Env.PyObject_GetAttr(m, e, aw)
	a = m.M
	h = bG
	goto H
N:
	aV = aG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	aW = 0
	aX = 964
	if aV != 0 {
		p = aW
		q = h
		r = aX
		goto d
	}
	a1 = aW
	a2 = C
	a3 = h
	a4 = aX
	goto s
M:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	c = m.Env.PyList_New(m, int32(2))
	a = m.M
	if c != 0 {
		goto W
	}
	D = B
	E = h
	F = 964
	goto t
J:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto X
	}
	bJ = m.G17
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aC, bK)
	a = m.M
	if bL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aD = Fn4447(m, U)
	a = m.M
	if aD == 0 {
		goto r
	}
	f = aD
	goto x
K:
	bP = m.Env.PyObject_GetAttr(m, f, aE)
	a = m.M
	B = bP
	goto L
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h
	aK = 965
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[166])))
	bS = m.Env.PyObject_HasAttrWithError(m, g, bR)
	a = m.M
	switch bS + 1 {
	case 0:
		V = c
		W = aK
		goto g
	case 1:
		goto Y
	default:
	}
	bT = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[166])))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aP == 0 {
		goto Z
	}
	bV = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	n = bV
aa:
	if n == 0 {
		V = c
		W = aK
		goto g
	}
	aQ = 0
	aR = m.Env.PySequence_Contains(m, c, n)
	a = m.M
	if aQ <= aR {
		goto ab
	}
	D = n
	E = aQ
	F = 965
	goto t
Y:
	aL = m.G24
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		i = c
		j = aL
		goto c
	}
	aN = m.G24
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	i = c
	j = aN
	goto c
Z:
	bW = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	n = bW
	goto aa
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bX = m.G24
	bY = m.G23
	if aR == 1 {
		goto ac
	}
	w = bX
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		i = c
		j = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aU + 1
	i = c
	j = w
	goto c
ac:
	w = bY
	goto ad
}
func Fn5656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, a2, b, c, N, O, e, P, Q, R, a3, A, B, S, C, T int32
	var U, V, a4, a5, W, D, E, X, a6, Y, Z, F, k, l, a7, a8 int32
	var a9, ba, aa, G, ab, H, ac, s, bb, bc, bd, be, ad, I, d, bf int32
	var ae, bg, bh, af, ag, bi, ah, bj, ai, bk, bl, aj, bm, ak, bn, al int32
	var bo, bp, am, an, bq, J, br, o, ao, ap, bs, bt, bu, aq, f, bv int32
	var bw, K, L, ar, as, at, au, p, n, av, aw, h, ax, ay, az, aA int32
	var t, bx, aB, by, aC, bz, bA, aD, u, aE, aF, aG, aH, aI, g, aJ int32
	var q, v, aK, aL, w, aM, aN, aO, aP, aQ, aR, aS, r, x, bB, bC int32
	var bD, y, aT, aU, z, aV, aW, aX, aY, aZ, a0, a1, i int32
	var bE int64
	_, _ = bd, bD
	j = 0
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == j {
		i = j
		goto b
	}
	N = 2
	if N < l2 {
		goto v
	}
	O = N
w:
	e = m.Env.PyTuple_FromArray(m, l1+8, O+-2)
	a = m.M
	if e != 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		i = j
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q == 0 {
		aS = j
		goto k
	}
	i = j
b:
	m.G0 = b + 80
	return i
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	a1 = m.G1
	Fn5563(m, a1+76070, 13, a1+2479)
	a = m.M
	i = j
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21592
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+102398, b+32)
	a = m.M
	goto g
y:
	r = l + 2
	goto d
z:
	r = l + 3
	goto d
k:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = aS
	goto b
x:
	R = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	bE = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	if l3 == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto g
	}
	if A == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
A:
	U = 2
	if l2 < U {
		goto E
	}
	V = U
F:
	a4 = m.G1
	a5 = Fn5657(m, l3, l1+l2<<2, b+56, c, b+72, V, A, a4+78734, 1)
	a = m.M
	if a5 < 0 {
		goto g
	}
	if 1 < l2 {
		goto e
	}
	W = (2 - l2) & 3
	if W == 0 {
		F = l2
		goto G
	}
	D = b + 72 + l2<<2
	E = l2
	X = W
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a6 == 0 {
		r = E
		goto d
	}
	Y = E + 1
	Z = X + -1
	if Z != 0 {
		D = D + 4
		E = Y
		X = Z
		goto H
	}
	F = Y
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = b + 72 + F<<2
	l = F
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a7 == 0 {
		r = l
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a8 != 0 {
		goto J
	}
	r = l + 1
	goto d
v:
	O = l2
	goto w
e:
	be = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[169])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if ae == 0 {
		goto K
	}
	bg = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, d, ad, I)
	a = m.M
	af = bg
L:
	ag = 0
	if ag <= af {
		goto M
	}
	g = 14
a:
	aJ = m.G1
	Fn5563(m, aJ+76070, g, aJ+2479)
	a = m.M
	q = ag
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aO {
		goto p
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		i = q
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		i = q
		goto b
	}
	aS = q
	goto k
n:
	if l2 < 2 {
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto e
E:
	V = l2
	goto F
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a9 == 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ba == 0 {
		goto z
	}
	aa = l + 4
	if aa != 2 {
		k = k + 16
		l = aa
		goto I
	}
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21592
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, s+102398, b)
	a = m.M
	goto c
K:
	bh = m.Env.PyObject_SetAttr(m, d, ad, I)
	a = m.M
	af = bh
	goto L
M:
	bi = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[170])))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+76))
	if ai == 0 {
		goto Q
	}
	bk = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, d, ah, e)
	a = m.M
	aj = bk
R:
	if 0 <= aj {
		goto S
	}
	g = 15
	goto a
Q:
	bl = m.Env.PyObject_SetAttr(m, d, ah, e)
	a = m.M
	aj = bl
	goto R
S:
	bm = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[171])))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if al == 0 {
		goto T
	}
	bo = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, d, ak, c)
	a = m.M
	am = bo
U:
	if 0 <= am {
		goto V
	}
	g = 16
	goto a
T:
	bp = m.Env.PyObject_SetAttr(m, d, ak, c)
	a = m.M
	am = bp
	goto U
V:
	an = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[172])))
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[173])))
	br = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bq, J, br)
	a = m.M
	if o == 0 {
		goto W
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		f = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ao + 1
	f = o
q:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bw = m.G28
	if bv == bw {
		goto X
	}
	p = f
	n = 0
	av = b + 60
	aw = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	h = Fn5557(m, p, av, aw)
	a = m.M
	if n == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	t = 17
	if h == 0 {
		g = t
		goto a
	}
	bx = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[174])))
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if aC == 0 {
		goto Z
	}
	bz = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, d, aB, h)
	a = m.M
	aD = bz
aa:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if aD < 0 {
		goto ab
	}
	if 1073741823 < u {
		goto s
	}
	aE = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		q = aF
		goto o
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	q = aH
	goto o
W:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto t
	}
	bs = m.G17
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ap, bt)
	a = m.M
	if bu != 0 {
		goto ac
	}
	g = 17
	goto a
t:
	aq = Fn5566(m, J)
	a = m.M
	if aq != 0 {
		f = aq
		goto q
	}
	g = 17
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
X:
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
ad:
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = as + 1
ae:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	p = K
	n = L
	av = b + 56
	aw = 2
	goto Y
Z:
	bA = m.Env.PyObject_SetAttr(m, d, aB, h)
	a = m.M
	aD = bA
	goto aa
ab:
	if 1073741823 < u {
		g = t
		goto a
	}
	aI = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		g = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = t
	goto a
}
func Fn6682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a4, b, B, l, X, C, Y, D, Z, E, aa, F, ab, G, ac int32
	var a5, a6, H, ad, I, ae, J, af, K, ag, L, ah, n, a7, a8, a9 int32
	var ba, bb, ai, N, aj, O, bc, ak, al, P, f, g, bd, be, bf, bg int32
	var am, an, o, Q, R, S, T, U, ao, bh, ap, aq, e, bi, bj, ar int32
	var as, at, au, c, av, aw, ax, ay, az, bk, h, bl, bm, bn, bo, bp int32
	var p, aA, aB, i, aC, aD, aE, aF, aG, aH, d, q, aI, aJ, r, aK int32
	var aL, s, aM, aN, t, aO, aP, u, aQ, aR, j, v, bq, br, bs, w int32
	var aS, aT, x, aU, aV, y, aW, aX, z, aY, aZ, A, a0, a1, a2, k int32
	var a3, bt, bu, bv, V int64
	_, _, _ = a9, bi, bs
	W = 0
	a4 = m.G0
	b = a4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	B = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == W {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto p
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 53886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, n+102398, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a2 = m.G1
	Fn6563(m, a2+53845, 147, a2+1239)
	a = m.M
	k = 0
d:
	m.G0 = b + 128
	return k
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 53886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21592
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, v+102398, b+32)
	a = m.M
	goto b
A:
	j = g + 2
	goto a
B:
	j = g + 3
	goto a
e:
	an = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[178])))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[179])))
	if ao < 1 {
		goto u
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bh != 28 {
		goto u
	}
	ap = m.G1
	aq = ao + -1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[179]))) = aq
	e = *(*int32)(unsafe.Add(a, uint32(ap+919108+aq<<2)+872))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	bi = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ay {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ay + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < az {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = az + 1
H:
	bk = m.G2
	h = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	p = Fn6672(m, bl, bk+3546, bm, c, bn, bo, bp)
	a = m.M
	if p == 0 {
		i = c
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		d = p
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB == 0 {
		aG = c
		aH = p
		goto v
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		k = d
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		k = d
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = d
	goto d
w:
	ai = (1 - l2) & 3
	if ai == 0 {
		P = l2
		goto I
	}
	N = b + 96 + l2<<2
	aj = ai
	O = l2
J:
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if bc == 0 {
		j = O
		goto a
	}
	ak = O + 1
	al = aj + -1
	if al != 0 {
		N = N + 4
		aj = al
		O = ak
		goto J
	}
	P = ak
I:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 96 + P<<2
	g = P
K:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if bd == 0 {
		j = g
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if be != 0 {
		goto L
	}
	j = g + 1
	goto a
x:
	ba = m.G1
	bb = Fn6663(m, l3, X, b+64, b+96, l2, l, ba+53886)
	a = m.M
	if bb < 0 {
		goto b
	}
	goto w
p:
	if l2 != 5 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	a5 = m.G1
	a6 = Fn6663(m, l3, X, b+64, b+96, l2, l, a5+53886)
	a = m.M
	if a6 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto w
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto q
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto t
L:
	bf = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bf == 0 {
		goto A
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bg == 0 {
		goto B
	}
	am = g + 4
	if am != 5 {
		f = f + 16
		g = am
		goto K
	}
	goto e
v:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	d = aH
	goto f
k:
	aC = m.G1
	Fn6563(m, aC+53845, 147, aC+1239)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		d = 0
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	aF = 0
	if aE != 0 {
		d = aF
		goto f
	}
	aG = i
	aH = aF
	goto v
u:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ar = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ar != 0 {
		c = ar
		goto C
	}
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		i = as
		goto k
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	i = au
	goto k
}
func Fn8042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, a3, b, B, k, W, C, X, D, Y, E, Z, F, aa, G, ab int32
	var a4, a5, H, ac, I, ad, J, ae, K, af, L, ag, l, a6, a7, a8 int32
	var a9, ba, ah, N, ai, O, bb, aj, ak, P, e, f, bc, bd, be, bf int32
	var al, am, n, Q, R, S, T, U, an, bg, ao, ap, o, bh, bi, aq int32
	var ar, as, at, c, au, av, aw, ax, ay, bj, g, bk, bl, bm, bn, bo int32
	var p, az, aA, h, aB, aC, aD, aE, aF, aG, d, q, aH, aI, r, aJ int32
	var aK, s, aL, aM, t, aN, aO, u, aP, aQ, i, v, bp, bq, br, w int32
	var aR, aS, x, aT, aU, y, aV, aW, z, aX, aY, A, aZ, a0, a1, j int32
	var a2, bs, bt, bu int64
	_, _, _ = a8, bh, br
	V = 0
	a3 = m.G0
	b = a3 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	B = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == V {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto p
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 20434
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, l+102398, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a1 = m.G1
	Fn7741(m, a1+20401, 499, a1+1683)
	a = m.M
	j = 0
d:
	m.G0 = b + 128
	return j
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 20434
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21592
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, v+102398, b+32)
	a = m.M
	goto b
A:
	i = f + 2
	goto a
B:
	i = f + 3
	goto a
e:
	am = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[188])))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[189])))
	if an < 1 {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bg != 68 {
		goto u
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[189]))) = ap
	o = *(*int32)(unsafe.Add(a, uint32(ao+927092+ap<<2)+2728))
	base.MemoryFill(m, o, int32(0), int32(68))
	bh = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
C:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = U
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = T
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = S
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aw {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aw + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ax {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ax + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay + 1
H:
	bj = m.G2
	g = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193])))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	p = Fn7978(m, bk, bj+4269, bl, c, bm, bn, bo)
	a = m.M
	if p == 0 {
		h = c
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		d = p
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA == 0 {
		aF = c
		aG = p
		goto v
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto o
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		j = d
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		j = d
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto d
w:
	ah = (1 - l2) & 3
	if ah == 0 {
		P = l2
		goto I
	}
	N = b + 96 + l2<<2
	ai = ah
	O = l2
J:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if bb == 0 {
		i = O
		goto a
	}
	aj = O + 1
	ak = ai + -1
	if ak != 0 {
		N = N + 4
		ai = ak
		O = aj
		goto J
	}
	P = aj
I:
	if uint32(l2+-2) < 3 {
		goto e
	}
	e = b + 96 + P<<2
	f = P
K:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if bc == 0 {
		i = f
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bd != 0 {
		goto L
	}
	i = f + 1
	goto a
x:
	a9 = m.G1
	ba = Fn7951(m, l3, W, b+64, b+96, l2, k, a9+20434)
	a = m.M
	if ba < 0 {
		goto b
	}
	goto w
p:
	if l2 != 5 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	a4 = m.G1
	a5 = Fn7951(m, l3, W, b+64, b+96, l2, k, a4+20434)
	a = m.M
	if a5 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto w
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto q
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto t
L:
	be = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if be == 0 {
		goto A
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bf == 0 {
		goto B
	}
	al = f + 4
	if al != 5 {
		e = e + 16
		f = al
		goto K
	}
	goto e
v:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	d = aG
	goto f
k:
	aB = m.G1
	Fn7741(m, aB+20401, 499, aB+1683)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		d = 0
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	aE = 0
	if aD != 0 {
		d = aE
		goto f
	}
	aF = h
	aG = aE
	goto v
u:
	bi = *(*int32)(unsafe.Add(a, uint32(n)+152))
	aq = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if aq != 0 {
		c = aq
		goto C
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		h = ar
		goto k
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	h = at
	goto k
}
func Fn8691(m *base.Module) int32 {
	a := m.M
	var aa, b, A, c, l, ab, ac, ad, ae, af, B, n, ag, ah, ai, aj int32
	var ak, C, h, al, am, an, ao, ap, aq, ar, D, o, as, at, au, av int32
	var aw, ax, E, p, ay, az, aA, aB, aC, aD, F, d, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, G, u, aM, aN, aO, aP, aQ, H, v, aR, aS, aT int32
	var aU, aV, I, w, aW, aX, aY, aZ, a0, J, q, a1, a2, a3, a4, a5 int32
	var a6, K, r, a7, a8, a9, ba, bb, bc, L, e, bd, be, bf, bg, bh int32
	var bi, bj, bk, N, i, bl, bm, bn, bo, bp, bq, br, O, s, bs, bt int32
	var bu, bv, bw, bx, P, f, by, bz, bA, bB, bC, bD, bE, bF, Q, j int32
	var bG, bH, bI, bJ, bK, bL, bM, R, g, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, S, t, bV, bW, bX, bY, bZ, b0, T, k, b1, b2, b3, b4, b5 int32
	var b6, b7, U, V, W, y, X, z, Y, Z, x int32
	var b8, b9 int64
	aa = m.G0
	b = aa - 96
	m.G0 = b
	A = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		x = A
		goto b
	}
	l = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	b8 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = b8
	ac = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[198])))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199])))
	af = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[200])))
	B = Fn8719(m, b+76, b+80, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201]))) = B
	if B == 0 {
		goto a
	}
	n = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	b9 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = b9
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[198])))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[203])))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[204])))
	C = Fn8719(m, b+72, b+80, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[205]))) = C
	if C == 0 {
		goto a
	}
	h = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	D = Fn8719(m, b+68, b+80, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211]))) = D
	if D == 0 {
		goto a
	}
	o = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[198])))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[214])))
	E = Fn8719(m, b+64, b+80, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215]))) = E
	if E == 0 {
		goto a
	}
	p = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[198])))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[217])))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[218])))
	F = Fn8719(m, b+60, b+80, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[219]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	G = Fn8719(m, b+56, b+80, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225]))) = G
	if G == 0 {
		goto a
	}
	u = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[198])))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[227])))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[228])))
	H = Fn8719(m, b+52, b+80, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[229]))) = H
	if H == 0 {
		goto a
	}
	v = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[198])))
	aU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[231])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[232])))
	I = Fn8719(m, b+48, b+80, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[233]))) = I
	if I == 0 {
		goto a
	}
	w = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[198])))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[235])))
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[228])))
	J = Fn8719(m, b+44, b+80, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[236]))) = J
	if J == 0 {
		goto a
	}
	q = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[198])))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[239])))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[240])))
	K = Fn8719(m, b+40, b+80, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[241]))) = K
	if K == 0 {
		goto a
	}
	r = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[198])))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[243])))
	bc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[244])))
	L = Fn8719(m, b+36, b+80, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[245]))) = L
	if L == 0 {
		goto a
	}
	e = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	N = Fn8719(m, b+32, b+80, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[198])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[253])))
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[254])))
	O = Fn8719(m, b+28, b+80, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[255]))) = O
	if O == 0 {
		goto a
	}
	s = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[198])))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[258])))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[259])))
	P = Fn8719(m, b+24, b+80, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[260]))) = P
	if P == 0 {
		goto a
	}
	f = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[263])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
	Q = Fn8719(m, b+20, b+80, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[265]))) = Q
	if Q == 0 {
		goto a
	}
	j = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198])))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[267])))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[268])))
	R = Fn8719(m, b+16, b+80, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[269]))) = R
	if R == 0 {
		goto a
	}
	g = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[267])))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[271])))
	S = Fn8719(m, b+12, b+80, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[272]))) = S
	if S == 0 {
		goto a
	}
	t = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[198])))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[274])))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[275])))
	T = Fn8719(m, b+8, b+80, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[276]))) = T
	if T == 0 {
		goto a
	}
	k = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[198])))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[267])))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[268])))
	U = Fn8719(m, b+4, b+80, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[278]))) = U
	if U == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		x = 0
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	y = 0
	if W == y {
		Z = y
		goto c
	}
	x = y
b:
	m.G0 = b + 96
	return x
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = Z
	goto b
a:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		x = A
		goto b
	}
	z = -1
	Y = X + z
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		x = z
		goto b
	}
	Z = z
	goto c
}
func Fn8953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, bG, g, c, bH, bI, al, bJ, bK, bL, bM, P, j, bN, am, Q int32
	var an, R, ao, bO, S, T, U, ap, aq, ar, as, at, au, k, l, n int32
	var o, av, aw, bP, bQ, u, ax, ay, az, aA, aB, bR, F, aC, aD, p int32
	var V, W, X, G, aE, aF, bS, aG, aH, aI, aJ, bT, bU, aK, aL, aM int32
	var v, e, f, i, aN, w, aO, x, aP, h, b, aQ, bV, Y, bW, y int32
	var aR, aS, bX, bY, bZ, aT, d, b0, b1, b2, b3, aU, b4, aV, Z, aW int32
	var aa, ab, aX, aY, ac, aZ, b5, z, a0, ad, ae, a1, b6, a2, af, q int32
	var b7, b8, b9, H, ag, a3, ah, a4, ca, a5, ai, a6, cb, a7, A, aj int32
	var cc, I, a8, a9, cd, ce, J, ba, bb, bc, bd, be, bf, ak, K, bg int32
	var bh, bi, bj, L, bk, bl, bm, bn, bo, bp, bq, br, cf, B, C, D int32
	var E, bs, N, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, O int32
	var r, cg, bF, ch, s int32
	_ = ce
	t = 0
	bG = m.G0
	g = bG - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bH {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
		s = t
	}
b:
	m.G0 = g + 16
	return s
A:
	ch = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = ch
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8732(m, l0)
	a = m.M
	goto A
a:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg == 0 {
		goto f
	}
	Fn8926(m, 1)
	a = m.M
	bF = m.G1
	Fn8718(m, bF+4415, r, bF+1043)
	a = m.M
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = p
	m.Env.PyObject_GC_Track(m, O)
	a = m.M
	s = O
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	if i != 0 {
		goto M
	}
	aN = 0
	h = aN
	b = aN
h:
	aQ = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[279])))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[280])))
	bW = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bV, Y, bW)
	a = m.M
	if y == 0 {
		goto N
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		d = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aR + 1
	d = y
C:
	if b == d {
		I = 1
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if -1 < b1 {
		goto j
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if b2&64 == 0 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b3)+84))
	if -1 < aU {
		goto D
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if b4&64 == 0 {
		goto D
	}
	aV = 1
	if b == d {
		z = aV
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if Z == 0 {
		goto O
	}
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if 1 <= aW {
		goto P
	}
	a0 = 0
Q:
	I = a0
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if i == 0 {
		goto F
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cd == h {
		goto F
	}
	ce = m.Env.PyException_SetTraceback(m, i, h)
	a = m.M
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = i
	if J == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if b == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if I != 0 {
		goto R
	}
	ak = 0
	B = ak
	C = ak
	D = ak
	E = 153
S:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = v
	if N == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if D == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	if B == 0 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if C == 0 {
		r = E
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		r = E
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		r = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = E
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bS = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[281])))
	if aG == 0 {
		goto T
	}
	aH = m.G1
	aI = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[281]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(aH+936436+aI<<2+1620)))
	m.Env.X_Py_NewReference(m, aJ)
	a = m.M
	O = aJ
	goto B
u:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
U:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	u = m.Env.PyObject_VectorcallMethod(m, bQ, g+4, int32(-2147483647), aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto G
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if u == 0 {
		v = k
		e = l
		f = n
		goto g
	}
	az = Fn8924(m, l0, u, g+12)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto H
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if az == 1 {
		goto V
	}
	if az != 0 {
		v = k
		e = l
		f = n
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = bR
	V = k
	W = l
	X = n
	goto s
L:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	if l2 == au {
		v = ar
		e = as
		f = at
		goto g
	}
	k = ar
	l = as
	n = at
	goto u
K:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	if l2 == ap {
		v = S
		e = T
		f = U
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aq {
		p = l2
		V = S
		W = T
		X = U
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq + 1
	p = l2
	V = S
	W = T
	X = U
	goto s
J:
	bI = m.G5
	if l2 == bI {
		goto W
	}
	al = 150
	if l2 == 0 {
		r = al
		goto a
	}
	bJ = m.G1
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+26777)
	a = m.M
	r = al
	goto a
W:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	P = bM
X:
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	if j == 0 {
		goto Y
	}
	bN = m.G5
	if j != bN {
		goto Z
	}
Y:
	am = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if am != 0 {
		P = am
		goto X
	}
	Q = 0
	k = Q
	l = Q
	n = Q
	goto u
Z:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = an + 1
aa:
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
ab:
	bO = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	k = j
	l = R
	n = bO
	goto u
V:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto A
T:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[282])))
	aK = m.Env.X_PyObject_GC_New(m, bU)
	a = m.M
	if aK != 0 {
		O = aK
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		s = t
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		s = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	s = t
	goto b
M:
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
ac:
	x = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if x == 0 {
		h = 0
		b = w
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		h = x
		b = w
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aP + 1
	h = x
	b = w
	goto h
N:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ad
	}
	bX = m.G17
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aS, bY)
	a = m.M
	if bZ == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aT = Fn8721(m, Y)
	a = m.M
	if aT != 0 {
		d = aT
		goto C
	}
ae:
	B = i
	C = h
	D = b
	E = 154
	goto S
j:
	cc = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	I = cc
	goto i
D:
	if aU&67108864 == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= ad {
		goto af
	}
	aj = 0
I:
	I = aj
	goto i
c:
	a0 = z
	goto Q
O:
	ac = b
ag:
	if ac == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if aZ != d {
		ac = aZ
		goto ag
	}
	z = aV
	goto c
P:
	aa = Z + 16
	ab = aW + -1
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	aY = base.B2i32(aX == d)
	if aX == d {
		z = aY
		goto c
	}
	if ab != 0 {
		aa = aa + 4
		ab = ab + -1
		goto ai
	}
	z = aY
	goto c
ah:
	b5 = m.G20
	z = base.B2i32(d == b5)
	goto c
af:
	ae = d + 16
	a1 = ad
aj:
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b == b6 {
		goto ak
	}
	a2 = a1 + -1
	if a2 != 0 {
		ae = ae + 4
		a1 = a2
		goto aj
	}
	af = 0
al:
	q = *(*int32)(unsafe.Add(a, uint32(d+16+af<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+84))
	if -1 < b8 {
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if b9&64 == 0 {
		goto d
	}
	H = 1
	if b == q {
		A = H
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ag == 0 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if a3 < 1 {
		goto d
	}
	ah = ag + 16
	a4 = a3
an:
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ca == q {
		A = H
		goto e
	}
	a5 = a4 + -1
	if a5 == 0 {
		goto d
	}
	ah = ah + 4
	a4 = a5
	goto an
ak:
	aj = 1
	goto I
e:
	aj = A
	goto I
ao:
	A = 0
	goto e
d:
	a7 = af + 1
	if a7 != ad {
		af = a7
		goto al
	}
	goto ao
am:
	ai = b
ap:
	if ai == 0 {
		goto aq
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+128))
	if a6 != q {
		ai = a6
		goto ap
	}
	A = H
	goto e
aq:
	cb = m.G20
	if q == cb {
		A = H
		goto e
	}
	goto d
R:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bg
	if K == bg {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = v
	if L == 0 {
		goto x
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		goto f
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = br + 1
	goto f
}
func Fn8956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, bG, g, c, bH, bI, al, bJ, bK, bL, bM, P, j, bN, am, Q int32
	var an, R, ao, bO, S, T, U, ap, aq, ar, as, at, au, k, l, n int32
	var o, av, aw, bP, bQ, u, ax, ay, az, aA, aB, bR, F, aC, aD, p int32
	var V, W, X, G, aE, aF, bS, aG, aH, aI, aJ, bT, bU, aK, aL, aM int32
	var v, e, f, i, aN, w, aO, x, aP, h, b, aQ, bV, Y, bW, y int32
	var aR, aS, bX, bY, bZ, aT, d, b0, b1, b2, b3, aU, b4, aV, Z, aW int32
	var aa, ab, aX, aY, ac, aZ, b5, z, a0, ad, ae, a1, b6, a2, af, q int32
	var b7, b8, b9, H, ag, a3, ah, a4, ca, a5, ai, a6, cb, a7, A, aj int32
	var cc, I, a8, a9, cd, ce, J, ba, bb, bc, bd, be, bf, ak, K, bg int32
	var bh, bi, bj, L, bk, bl, bm, bn, bo, bp, bq, br, cf, B, C, D int32
	var E, bs, N, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, O int32
	var r, cg, bF, ch, s int32
	_ = ce
	t = 0
	bG = m.G0
	g = bG - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bH {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
		s = t
	}
b:
	m.G0 = g + 16
	return s
A:
	ch = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = ch
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8732(m, l0)
	a = m.M
	goto A
a:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg == 0 {
		goto f
	}
	Fn8926(m, 1)
	a = m.M
	bF = m.G1
	Fn8718(m, bF+18779, r, bF+1043)
	a = m.M
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = p
	m.Env.PyObject_GC_Track(m, O)
	a = m.M
	s = O
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	if i != 0 {
		goto M
	}
	aN = 0
	h = aN
	b = aN
h:
	aQ = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[279])))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[280])))
	bW = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bV, Y, bW)
	a = m.M
	if y == 0 {
		goto N
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		d = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aR + 1
	d = y
C:
	if b == d {
		I = 1
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if -1 < b1 {
		goto j
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if b2&64 == 0 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b3)+84))
	if -1 < aU {
		goto D
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if b4&64 == 0 {
		goto D
	}
	aV = 1
	if b == d {
		z = aV
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if Z == 0 {
		goto O
	}
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if 1 <= aW {
		goto P
	}
	a0 = 0
Q:
	I = a0
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if i == 0 {
		goto F
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cd == h {
		goto F
	}
	ce = m.Env.PyException_SetTraceback(m, i, h)
	a = m.M
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = i
	if J == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if b == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if I != 0 {
		goto R
	}
	ak = 0
	B = ak
	C = ak
	D = ak
	E = 160
S:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = v
	if N == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if D == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	if B == 0 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if C == 0 {
		r = E
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		r = E
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		r = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = E
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bS = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[281])))
	if aG == 0 {
		goto T
	}
	aH = m.G1
	aI = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[281]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(aH+936436+aI<<2+1620)))
	m.Env.X_Py_NewReference(m, aJ)
	a = m.M
	O = aJ
	goto B
u:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
U:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	u = m.Env.PyObject_VectorcallMethod(m, bQ, g+4, int32(-2147483647), aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto G
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if u == 0 {
		v = k
		e = l
		f = n
		goto g
	}
	az = Fn8924(m, l0, u, g+12)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto H
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if az == 1 {
		goto V
	}
	if az != 0 {
		v = k
		e = l
		f = n
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = bR
	V = k
	W = l
	X = n
	goto s
L:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	if l2 == au {
		v = ar
		e = as
		f = at
		goto g
	}
	k = ar
	l = as
	n = at
	goto u
K:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	if l2 == ap {
		v = S
		e = T
		f = U
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aq {
		p = l2
		V = S
		W = T
		X = U
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq + 1
	p = l2
	V = S
	W = T
	X = U
	goto s
J:
	bI = m.G5
	if l2 == bI {
		goto W
	}
	al = 157
	if l2 == 0 {
		r = al
		goto a
	}
	bJ = m.G1
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+26777)
	a = m.M
	r = al
	goto a
W:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	P = bM
X:
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	if j == 0 {
		goto Y
	}
	bN = m.G5
	if j != bN {
		goto Z
	}
Y:
	am = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if am != 0 {
		P = am
		goto X
	}
	Q = 0
	k = Q
	l = Q
	n = Q
	goto u
Z:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = an + 1
aa:
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
ab:
	bO = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	k = j
	l = R
	n = bO
	goto u
V:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto A
T:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[282])))
	aK = m.Env.X_PyObject_GC_New(m, bU)
	a = m.M
	if aK != 0 {
		O = aK
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		s = t
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		s = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	s = t
	goto b
M:
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
ac:
	x = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if x == 0 {
		h = 0
		b = w
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		h = x
		b = w
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aP + 1
	h = x
	b = w
	goto h
N:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ad
	}
	bX = m.G17
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aS, bY)
	a = m.M
	if bZ == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aT = Fn8721(m, Y)
	a = m.M
	if aT != 0 {
		d = aT
		goto C
	}
ae:
	B = i
	C = h
	D = b
	E = 161
	goto S
j:
	cc = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	I = cc
	goto i
D:
	if aU&67108864 == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= ad {
		goto af
	}
	aj = 0
I:
	I = aj
	goto i
c:
	a0 = z
	goto Q
O:
	ac = b
ag:
	if ac == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if aZ != d {
		ac = aZ
		goto ag
	}
	z = aV
	goto c
P:
	aa = Z + 16
	ab = aW + -1
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	aY = base.B2i32(aX == d)
	if aX == d {
		z = aY
		goto c
	}
	if ab != 0 {
		aa = aa + 4
		ab = ab + -1
		goto ai
	}
	z = aY
	goto c
ah:
	b5 = m.G20
	z = base.B2i32(d == b5)
	goto c
af:
	ae = d + 16
	a1 = ad
aj:
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b == b6 {
		goto ak
	}
	a2 = a1 + -1
	if a2 != 0 {
		ae = ae + 4
		a1 = a2
		goto aj
	}
	af = 0
al:
	q = *(*int32)(unsafe.Add(a, uint32(d+16+af<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+84))
	if -1 < b8 {
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if b9&64 == 0 {
		goto d
	}
	H = 1
	if b == q {
		A = H
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ag == 0 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if a3 < 1 {
		goto d
	}
	ah = ag + 16
	a4 = a3
an:
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ca == q {
		A = H
		goto e
	}
	a5 = a4 + -1
	if a5 == 0 {
		goto d
	}
	ah = ah + 4
	a4 = a5
	goto an
ak:
	aj = 1
	goto I
e:
	aj = A
	goto I
ao:
	A = 0
	goto e
d:
	a7 = af + 1
	if a7 != ad {
		af = a7
		goto al
	}
	goto ao
am:
	ai = b
ap:
	if ai == 0 {
		goto aq
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+128))
	if a6 != q {
		ai = a6
		goto ap
	}
	A = H
	goto e
aq:
	cb = m.G20
	if q == cb {
		A = H
		goto e
	}
	goto d
R:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bg
	if K == bg {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = v
	if L == 0 {
		goto x
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		goto f
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = br + 1
	goto f
}
func Fn8958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, bG, g, c, bH, bI, al, bJ, bK, bL, bM, P, j, bN, am, Q int32
	var an, R, ao, bO, S, T, U, ap, aq, ar, as, at, au, k, l, n int32
	var o, av, aw, bP, bQ, u, ax, ay, az, aA, aB, bR, F, aC, aD, p int32
	var V, W, X, G, aE, aF, bS, aG, aH, aI, aJ, bT, bU, aK, aL, aM int32
	var v, e, f, i, aN, w, aO, x, aP, h, b, aQ, bV, Y, bW, y int32
	var aR, aS, bX, bY, bZ, aT, d, b0, b1, b2, b3, aU, b4, aV, Z, aW int32
	var aa, ab, aX, aY, ac, aZ, b5, z, a0, ad, ae, a1, b6, a2, af, q int32
	var b7, b8, b9, H, ag, a3, ah, a4, ca, a5, ai, a6, cb, a7, A, aj int32
	var cc, I, a8, a9, cd, ce, J, ba, bb, bc, bd, be, bf, ak, K, bg int32
	var bh, bi, bj, L, bk, bl, bm, bn, bo, bp, bq, br, cf, B, C, D int32
	var E, bs, N, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, O int32
	var r, cg, bF, ch, s int32
	_ = ce
	t = 0
	bG = m.G0
	g = bG - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bH {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
		s = t
	}
b:
	m.G0 = g + 16
	return s
A:
	ch = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = ch
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8732(m, l0)
	a = m.M
	goto A
a:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg == 0 {
		goto f
	}
	Fn8926(m, 1)
	a = m.M
	bF = m.G1
	Fn8718(m, bF+36414, r, bF+1043)
	a = m.M
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = p
	m.Env.PyObject_GC_Track(m, O)
	a = m.M
	s = O
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	if i != 0 {
		goto M
	}
	aN = 0
	h = aN
	b = aN
h:
	aQ = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[279])))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[280])))
	bW = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bV, Y, bW)
	a = m.M
	if y == 0 {
		goto N
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		d = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aR + 1
	d = y
C:
	if b == d {
		I = 1
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if -1 < b1 {
		goto j
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if b2&64 == 0 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b3)+84))
	if -1 < aU {
		goto D
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if b4&64 == 0 {
		goto D
	}
	aV = 1
	if b == d {
		z = aV
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if Z == 0 {
		goto O
	}
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if 1 <= aW {
		goto P
	}
	a0 = 0
Q:
	I = a0
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if i == 0 {
		goto F
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cd == h {
		goto F
	}
	ce = m.Env.PyException_SetTraceback(m, i, h)
	a = m.M
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = i
	if J == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if b == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if I != 0 {
		goto R
	}
	ak = 0
	B = ak
	C = ak
	D = ak
	E = 167
S:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = v
	if N == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if D == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	if B == 0 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if C == 0 {
		r = E
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		r = E
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		r = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = E
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bS = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[281])))
	if aG == 0 {
		goto T
	}
	aH = m.G1
	aI = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[281]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(aH+936436+aI<<2+1620)))
	m.Env.X_Py_NewReference(m, aJ)
	a = m.M
	O = aJ
	goto B
u:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
U:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	u = m.Env.PyObject_VectorcallMethod(m, bQ, g+4, int32(-2147483647), aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto G
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if u == 0 {
		v = k
		e = l
		f = n
		goto g
	}
	az = Fn8924(m, l0, u, g+12)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto H
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if az == 1 {
		goto V
	}
	if az != 0 {
		v = k
		e = l
		f = n
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = bR
	V = k
	W = l
	X = n
	goto s
L:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	if l2 == au {
		v = ar
		e = as
		f = at
		goto g
	}
	k = ar
	l = as
	n = at
	goto u
K:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	if l2 == ap {
		v = S
		e = T
		f = U
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aq {
		p = l2
		V = S
		W = T
		X = U
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq + 1
	p = l2
	V = S
	W = T
	X = U
	goto s
J:
	bI = m.G5
	if l2 == bI {
		goto W
	}
	al = 164
	if l2 == 0 {
		r = al
		goto a
	}
	bJ = m.G1
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+26777)
	a = m.M
	r = al
	goto a
W:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	P = bM
X:
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	if j == 0 {
		goto Y
	}
	bN = m.G5
	if j != bN {
		goto Z
	}
Y:
	am = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if am != 0 {
		P = am
		goto X
	}
	Q = 0
	k = Q
	l = Q
	n = Q
	goto u
Z:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = an + 1
aa:
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
ab:
	bO = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	k = j
	l = R
	n = bO
	goto u
V:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto A
T:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[282])))
	aK = m.Env.X_PyObject_GC_New(m, bU)
	a = m.M
	if aK != 0 {
		O = aK
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		s = t
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		s = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	s = t
	goto b
M:
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
ac:
	x = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if x == 0 {
		h = 0
		b = w
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		h = x
		b = w
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aP + 1
	h = x
	b = w
	goto h
N:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ad
	}
	bX = m.G17
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aS, bY)
	a = m.M
	if bZ == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aT = Fn8721(m, Y)
	a = m.M
	if aT != 0 {
		d = aT
		goto C
	}
ae:
	B = i
	C = h
	D = b
	E = 168
	goto S
j:
	cc = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	I = cc
	goto i
D:
	if aU&67108864 == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= ad {
		goto af
	}
	aj = 0
I:
	I = aj
	goto i
c:
	a0 = z
	goto Q
O:
	ac = b
ag:
	if ac == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if aZ != d {
		ac = aZ
		goto ag
	}
	z = aV
	goto c
P:
	aa = Z + 16
	ab = aW + -1
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	aY = base.B2i32(aX == d)
	if aX == d {
		z = aY
		goto c
	}
	if ab != 0 {
		aa = aa + 4
		ab = ab + -1
		goto ai
	}
	z = aY
	goto c
ah:
	b5 = m.G20
	z = base.B2i32(d == b5)
	goto c
af:
	ae = d + 16
	a1 = ad
aj:
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b == b6 {
		goto ak
	}
	a2 = a1 + -1
	if a2 != 0 {
		ae = ae + 4
		a1 = a2
		goto aj
	}
	af = 0
al:
	q = *(*int32)(unsafe.Add(a, uint32(d+16+af<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+84))
	if -1 < b8 {
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if b9&64 == 0 {
		goto d
	}
	H = 1
	if b == q {
		A = H
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ag == 0 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if a3 < 1 {
		goto d
	}
	ah = ag + 16
	a4 = a3
an:
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ca == q {
		A = H
		goto e
	}
	a5 = a4 + -1
	if a5 == 0 {
		goto d
	}
	ah = ah + 4
	a4 = a5
	goto an
ak:
	aj = 1
	goto I
e:
	aj = A
	goto I
ao:
	A = 0
	goto e
d:
	a7 = af + 1
	if a7 != ad {
		af = a7
		goto al
	}
	goto ao
am:
	ai = b
ap:
	if ai == 0 {
		goto aq
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+128))
	if a6 != q {
		ai = a6
		goto ap
	}
	A = H
	goto e
aq:
	cb = m.G20
	if q == cb {
		A = H
		goto e
	}
	goto d
R:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bg
	if K == bg {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = v
	if L == 0 {
		goto x
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		goto f
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = br + 1
	goto f
}
func Fn10477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, bf, b, ad, u, O, P, ae, Q, af, R, ag, S, bg, bh, ah int32
	var v, ai, T, aj, w, ak, U, bi, x, bj, bk, bl, y, al, am, z int32
	var an, ao, A, ap, V, W, X, aq, B, ar, Y, C, as, i, j, at int32
	var D, Z, au, bm, av, aw, p, bn, k, bo, ax, ay, az, bp, bq, br int32
	var E, aA, aB, F, aC, aD, aE, aa, bs, aF, aG, aH, aI, aJ, c, aK int32
	var aL, aM, G, aN, bt, aO, aP, g, bu, bv, aQ, aR, aS, aT, e, aU int32
	var aV, bw, q, bx, by, bz, bA, bB, d, aW, aX, bC, bD, aY, r, H int32
	var aZ, ab, a0, a1, a2, a3, bE, I, ac, a4, l, n, o, a5, h, f int32
	var a6, a7, J, a8, a9, K, ba, bb, L, bc, bd, s int32
	var bF, bG, be, N int64
	_, _, _, _, _ = bl, bn, bo, br, bu
	t = 0
	bf = m.G0
	b = bf - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ad = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == t {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 17224
	bo = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	ax = k + 4913
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	if l2 < 1 {
		goto B
	}
	ay = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	if l2 < 1 {
		goto D
	}
	az = k + 21592
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, k+102398, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	aE = m.G1
	Fn10340(m, aE+17211, 113, aE+2409)
	a = m.M
	s = 0
d:
	m.G0 = b + 96
	return s
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		s = f
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		s = f
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	if bd != 0 {
		s = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	s = f
	goto d
a:
	Fn10302(m, l)
	a = m.M
	a5 = m.G1
	Fn10340(m, a5+17211, o, a5+2409)
	a = m.M
	h = n
	f = 0
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aK + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
G:
	aM = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[287])))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[288])))
	if aN < 1 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bt != 32 {
		goto r
	}
	aO = m.G1
	aP = aN + -1
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[288]))) = aP
	g = *(*int32)(unsafe.Add(a, uint32(aO+952324+aP<<2)+2940))
	N = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(g))) = N
	bu = m.Env.PyObject_Init(m, g, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Z
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aV {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV + 1
J:
	bw = m.G2
	q = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[289])))
	by = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[290])))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[291])))
	bA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[292])))
	bB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[293])))
	d = Fn10479(m, bx, bw+5749, by, e, bz, bA, bB)
	a = m.M
	if d == 0 {
		r = e
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = m.G29
	if bC != bD {
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if aY <= 1073741823 {
		goto L
	}
	h = c
	f = d
	goto b
t:
	aa = 0
	bs = *(*int32)(unsafe.Add(a, uint32(D)+152))
	aF = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, D, aa)
	a = m.M
	if aF != 0 {
		c = aF
		goto q
	}
	aG = 113
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		l = aa
		n = aH
		o = aG
		goto a
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	l = aa
	n = aJ
	o = aG
	goto a
e:
	at = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[285])))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[286])))
	if au < 1 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bm != 16 {
		goto t
	}
	av = m.G1
	aw = au + -1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[286]))) = aw
	p = *(*int32)(unsafe.Add(a, uint32(av+952324+aw<<2)+2904))
	be = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(p))) = be
	bn = m.Env.PyObject_Init(m, p, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
	goto q
l:
	switch l2 + -1 {
	case 0:
		V = 0
		W = t
		goto u
	case 1:
		ao = t
		goto v
	case 2:
		goto M
	default:
		goto y
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
m:
	S = 0
	bg = m.G1
	bh = Fn10470(m, l3, l1+l2<<2, b+64, S, b+80, l2, O, bg+17224, S)
	a = m.M
	if bh < S {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah != 0 {
		T = ah
		goto N
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ai + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	T = v
N:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj != 0 {
		U = aj
		goto P
	}
	w = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	U = w
P:
	if l2 != 0 {
		i = T
		j = U
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bi != 0 {
		i = T
		j = U
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 17224
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 102944
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, x+102398, b+32)
	a = m.M
	goto f
n:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	goto m
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	goto n
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto o
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	if V != 0 {
		Y = V
		goto V
	}
	B = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ar + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	Y = B
V:
	if W != 0 {
		i = Y
		j = W
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)+12))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = as + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	i = Y
	j = C
	goto e
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	V = A
	W = ao
	goto u
M:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	ao = z
	goto v
z:
	ax = k + 5666
	goto A
B:
	ay = 1
	goto C
D:
	az = k + 102944
	goto E
w:
	if 1073741823 < ac {
		h = c
		f = I
		goto b
	}
	a4 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		h = c
		f = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = c
	f = I
	goto b
K:
	a3 = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if a3 == 0 {
		l = d
		n = c
		o = 115
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	I = a3
	ac = bE
	goto w
L:
	a2 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	I = d
	ac = a2
	goto w
k:
	H = 115
	aZ = m.G1
	Fn10340(m, aZ+24412, H, aZ+2409)
	a = m.M
	ab = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		l = ab
		n = c
		o = H
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		l = ab
		n = c
		o = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = ab
	n = c
	o = H
	goto a
r:
	bv = *(*int32)(unsafe.Add(a, uint32(G)+152))
	aQ = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if aQ != 0 {
		e = aQ
		goto H
	}
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		r = aR
		goto k
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	r = aT
	goto k
}
func Fn10582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, a5, b, T, E, F, U, G, V, H, W, I, a6, a7, X, a8 int32
	var n, Y, J, Z, a9, o, aa, K, ba, p, bb, bc, bd, q, ab, ac int32
	var r, ad, ae, s, af, L, N, O, ag, be, t, ah, P, bf, u, ai int32
	var v, w, d, aj, bg, ak, bh, al, bi, f, bj, am, an, ao, bk, bl int32
	var bm, x, ap, aq, y, ar, as, at, bn, c, bo, au, bp, av, bq, br int32
	var aw, bs, bt, bu, bv, ax, ay, z, az, aA, aB, aC, aD, bw, Q, bx int32
	var h, aE, aF, by, bz, bA, aG, e, bB, bC, R, S, aH, aI, aJ, aK int32
	var i, aL, g, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, A, j int32
	var aX, aY, B, aZ, a0, C, a1, a2, D, a3, a4, k int32
	var bD, bE int64
	_, _, _ = bd, bj, bm
	l = 0
	a5 = m.G0
	b = a5 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	T = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	if l3 == l {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 11793
	bj = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	am = f + 4913
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 1 {
		goto E
	}
	an = 3
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if l2 < 1 {
		goto G
	}
	ao = f + 21592
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, f+102398, b)
	a = m.M
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	at = m.G1
	Fn10340(m, at+11780, 983, at+2409)
	a = m.M
	k = 0
b:
	m.G0 = b + 96
	return k
p:
	if c == 0 {
		goto g
	}
	bo = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[298])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bp)+64))
	if av == 0 {
		goto I
	}
	bq = m.G1
	br = m.Env.Py_EnterRecursiveCall(m, bq+10679)
	a = m.M
	if br != 0 {
		goto h
	}
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aw != 0 {
		z = aw
		goto q
	}
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs != 0 {
		goto h
	}
	bt = m.G1
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+42561)
	a = m.M
h:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	aU = d
	aV = 989
J:
	aW = m.G1
	Fn10340(m, aW+11780, aV, aW+2409)
	a = m.M
	A = aU
	j = 0
K:
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		k = j
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		k = j
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = j
	goto b
L:
	bn = m.Env.PyObject_GetAttr(m, d, ak)
	a = m.M
	c = bn
	goto p
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
M:
	bg = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[297])))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if al == 0 {
		goto L
	}
	bi = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, ak)
	a = m.M
	c = bi
	goto p
l:
	switch l2 + -1 {
	case 0:
		L = l
		N = 0
		goto s
	case 1:
		ae = l
		goto t
	case 2:
		goto N
	default:
		goto B
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
m:
	I = 0
	a6 = m.G1
	a7 = Fn10470(m, l3, l1+l2<<2, b+80, I, b+64, l2, E, a6+11793, I)
	a = m.M
	if a7 < I {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X != 0 {
		J = X
		goto O
	}
	a8 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[296])))
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	J = n
O:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		K = Z
		goto Q
	}
	a9 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[297])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	K = o
Q:
	if l2 != 0 {
		v = K
		w = J
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ba != 0 {
		v = K
		w = J
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 11793
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 102944
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, p+102398, b+32)
	a = m.M
	goto d
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	goto m
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	goto n
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	goto o
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	if N != 0 {
		P = N
		goto W
	}
	be = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[296])))
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	P = t
W:
	if L != 0 {
		v = L
		w = P
		goto c
	}
	bf = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[297])))
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = u
	w = P
	goto c
t:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	L = ae
	N = s
	goto s
N:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ae = r
	goto t
C:
	am = f + 5666
	goto D
E:
	an = 1
	goto F
G:
	ao = f + 102944
	goto H
q:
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
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aD = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[299])))
	Q = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[300])))
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bw, Q, bx)
	a = m.M
	if h == 0 {
		goto ab
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		e = h
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aE + 1
	e = h
w:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = m.G28
	if bB == bC {
		goto ac
	}
	i = e
	aL = b + 80 | 4
	g = 0
	aM = -2147483645
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	aN = Fn10330(m, i, aL, aM)
	a = m.M
	if g == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if aN != 0 {
		A = z
		j = aN
		goto K
	}
y:
	aU = z
	aV = 990
	goto J
I:
	ax = 0
	ay = m.Env.PyObject_Call(m, c, au, ax)
	a = m.M
	if ay == ax {
		goto h
	}
	z = ay
	goto q
ab:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ae
	}
	by = m.G17
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, aF, bz)
	a = m.M
	if bA == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aG = Fn10347(m, Q)
	a = m.M
	if aG == 0 {
		goto y
	}
	e = aG
	goto w
ac:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
af:
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aI + 1
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	i = R
	aL = b + 80
	g = S
	aM = 4
	goto ad
}
func Fn11182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, Q, aW, q, R, E, S, F, T, G, aX, aY, H, U, I int32
	var V, r, aZ, a0, a1, J, a2, a3, W, K, L, X, a4, Y, Z, N int32
	var j, k, a5, a6, a7, a8, aa, ab, ac, d, a9, O, ba, l, ad, ae int32
	var bb, bc, bd, af, e, be, ag, bf, ah, bg, bh, f, s, ai, aj, t int32
	var ak, al, am, bi, bj, c, an, ao, ap, bk, bl, u, aq, ar, as, at int32
	var au, bm, bn, v, av, aw, ax, ay, az, aA, bo, w, aB, aC, aD, aE int32
	var bp, n, aF, aG, aH, bq, P, x, aI, aJ, aK, aL, y, z, g, h int32
	var aM, aN, i, A, aO, aP, o, B, br, bs, bt, C, aQ, aR, D, aS int32
	var aT, aU, p int32
	var bu int64
	_, _ = a1, bt
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bu = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto j
	}
	R = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 86270
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21592
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+102398, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aU = m.G1
	Fn10991(m, aU+86242, 268, aU+2375)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 86270
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21592
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+102398, b+32)
	a = m.M
	goto c
C:
	o = j + 2
	goto a
D:
	o = j + 3
	goto a
f:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[303])))
	O = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[304])))
	ba = *(*int32)(unsafe.Add(a, uint32(O)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a9, O, ba)
	a = m.M
	if l == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		e = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	e = l
l:
	be = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[305])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ah == 0 {
		goto F
	}
	bg = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, e, ag)
	a = m.M
	f = bg
G:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto H
	}
	if 1073741823 < s {
		goto m
	}
	ai = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aj = m.Env.PyObject_IsInstance(m, ac, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj == -1 {
		goto I
	}
	if 1073741823 < t {
		goto n
	}
	ak = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if aj == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
K:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, bj, b+56, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c != 0 {
		goto L
	}
	aJ = 270
M:
	aK = m.G1
	Fn10991(m, aK+86242, aJ, aK+2375)
	a = m.M
	aL = d
N:
	y = aL
	z = 0
p:
	if y == 0 {
		i = z
		goto i
	}
	g = y
	h = z
g:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		i = h
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		i = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = h
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		p = i
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		p = i
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = i
	goto e
q:
	W = (2 - l2) & 3
	if W == 0 {
		N = l2
		goto O
	}
	K = l2
	L = b + 72 + l2<<2
	X = W
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a4 == 0 {
		o = K
		goto a
	}
	Y = K + 1
	Z = X + -1
	if Z != 0 {
		K = Y
		L = L + 4
		X = Z
		goto P
	}
	N = Y
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = N
	k = b + 72 + N<<2
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a5 == 0 {
		o = j
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a6 != 0 {
		goto R
	}
	o = j + 1
	goto a
z:
	J = 0
	a2 = m.G1
	a3 = Fn11118(m, l3, R, b+56, J, b+72, l2, q, a2+86270, J)
	a = m.M
	if a3 < J {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto f
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = 0
	aX = m.G1
	aY = Fn11118(m, l3, R, b+56, G, b+72, l2, q, aX+86270, G)
	a = m.M
	if aY < G {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto k
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a7 == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a8 == 0 {
		goto D
	}
	aa = j + 4
	if aa != 2 {
		j = aa
		k = k + 16
		goto Q
	}
	goto f
r:
	aJ = 269
	goto M
E:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto W
	}
	bb = m.G17
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, ae, bc)
	a = m.M
	if bd == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	af = Fn10994(m, O)
	a = m.M
	if af == 0 {
		goto r
	}
	e = af
	goto l
F:
	bh = m.Env.PyObject_GetAttr(m, e, ag)
	a = m.M
	f = bh
	goto G
s:
	if 1073741823 < P {
		g = d
		h = x
		goto g
	}
	aI = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		g = d
		h = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = d
	h = x
	goto g
t:
	aH = m.G1
	Fn10991(m, aH+86242, aG, aH+2375)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	P = bq
	x = 0
	goto s
b:
	aF = m.G1
	Fn10991(m, aF+86242, 269, aF+2375)
	a = m.M
	aL = n
	goto N
u:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = bp
	goto b
I:
	if 1073741823 < t {
		n = d
		goto b
	}
	aD = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		n = d
		goto b
	}
	aE = f
	goto u
H:
	if 1073741823 < s {
		n = d
		goto b
	}
	aC = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC == 0 {
		aE = e
		goto u
	}
	n = d
	goto b
J:
	bo = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[307])))
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		y = d
		z = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aB + 1
	y = d
	z = w
	goto p
L:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bl, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if u == 0 {
		aG = 271
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if v == 0 {
		aG = 272
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(az <= 1073741823) {
		g = d
		h = c
		goto g
	}
	aA = az + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	P = aA
	x = c
	goto s
}
func Fn11192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a1, b, S, s, T, B, U, C, V, D, W, E, a2, a3, F int32
	var X, G, Y, H, Z, t, a4, a5, a6, I, a7, a8, aa, ab, J, K int32
	var a9, L, N, e, f, ba, bb, bc, bd, ac, be, ad, bf, bg, g, bh int32
	var ae, bi, bj, d, af, bk, O, bl, o, ag, ah, bm, bn, bo, ai, c int32
	var bp, aj, bq, ak, br, bs, h, bt, bu, P, Q, al, am, an, ao, p int32
	var ap, i, aq, ar, j, as, at, au, av, aw, ax, ay, bv, az, aA, aB int32
	var aC, aD, aE, aF, aG, k, l, aH, aI, aJ, aK, aL, aM, aN, n, u int32
	var aO, aP, v, aQ, aR, w, aS, aT, q, x, bw, bx, by, y, aU, aV int32
	var z, aW, aX, A, aY, aZ, a0, r int32
	var bz, bA int64
	_, _ = a6, by
	R = 0
	a1 = m.G0
	b = a1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	bz = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 89091
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21592
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+102398, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a0 = m.G1
	Fn10991(m, a0+88883, 334, a0+2375)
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
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 89091
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21592
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, x+102398, b+32)
	a = m.M
	goto b
D:
	q = f + 2
	goto a
E:
	q = f + 3
	goto a
F:
	q = l2 + K
	goto a
e:
	be = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[311])))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ae == 0 {
		goto G
	}
	bi = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	d = bi
H:
	if d == 0 {
		goto f
	}
	af = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[303])))
	O = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[312])))
	bl = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bk, O, bl)
	a = m.M
	if o == 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		c = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
	c = o
q:
	bp = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[313])))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ak == 0 {
		goto J
	}
	br = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	h = br
K:
	if h != 0 {
		goto L
	}
	k = c
	l = 0
r:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if l == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if k == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aN = m.G1
	Fn10991(m, aN+88883, 335, aN+2375)
	a = m.M
	n = 0
t:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		r = n
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		r = n
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		r = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = n
	goto d
u:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		N = l2
		goto M
	}
	J = b + 80 + l2<<2
	K = 0
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a9 == 0 {
		goto F
	}
	L = K + 1
	if ab^L != 3 {
		J = J + 4
		K = L
		goto N
	}
	N = l2 + L
M:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + N<<2
	f = N
O:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if ba == 0 {
		q = f
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bb != 0 {
		goto P
	}
	q = f + 1
	goto a
A:
	I = 0
	a7 = m.G1
	a8 = Fn11118(m, l3, T, b+64, I, b+80, l2, s, a7+89091, I)
	a = m.M
	if a8 < I {
		goto b
	}
	goto u
n:
	if l2 != 3 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = 0
	a2 = m.G1
	a3 = Fn11118(m, l3, T, b+64, E, b+80, l2, s, a2+89091, E)
	a = m.M
	if a3 < E {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto u
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto o
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto p
P:
	bc = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bc == 0 {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bd == 0 {
		goto E
	}
	ac = f + 4
	if ac != 3 {
		e = e + 16
		f = ac
		goto O
	}
	goto e
G:
	bj = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	d = bj
	goto H
l:
	aG = 0
	k = aG
	l = aG
	goto r
I:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto W
	}
	bm = m.G17
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ah, bn)
	a = m.M
	if bo == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ai = Fn10994(m, O)
	a = m.M
	if ai == 0 {
		goto l
	}
	c = ai
	goto q
J:
	bs = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	h = bs
	goto K
L:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G28
	if bt == bu {
		goto X
	}
	p = c
	ap = b + 68
	i = 0
	aq = -2147483646
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ar = 0
	j = Fn10989(m, p, ap, aq, ar)
	a = m.M
	if i == ar {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if j == 0 {
		goto l
	}
	ay = 0
	bv = m.Env.PyObject_SetItem(m, d, j, bf)
	a = m.M
	if bv < ay {
		k = ay
		l = j
		goto r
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
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		n = aD
		goto t
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	n = aF
	goto t
X:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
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
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	p = P
	ap = b + 64
	i = Q
	aq = 3
	goto Y
}
func Fn11205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a3, b, P, Q, g, R, a4, A, B, S, C, T, U, V, a5 int32
	var W, a6, X, D, E, Y, a7, Z, aa, F, j, k, a8, a9, ba, bb int32
	var ab, G, ac, H, ad, t, bc, bd, be, bf, ae, bg, I, bh, af, bi int32
	var bj, e, bk, ag, bl, ah, bm, bn, c, ai, aj, ak, bo, J, bp, o int32
	var al, am, bq, br, bs, an, f, bt, bu, K, L, ao, ap, aq, ar, as int32
	var p, l, at, au, N, av, aw, ax, ay, i, d, az, aA, bv, aB, bw int32
	var bx, aC, by, bz, bA, bB, aD, aE, u, aF, aG, aH, aI, h, aJ, aK int32
	var q, aL, aM, aN, aO, aP, n, v, aQ, aR, w, aS, aT, aU, aV, r int32
	var x, bC, bD, bE, y, aW, aX, z, aY, aZ, a0, a1, a2, s int32
	var bF int64
	_, _ = be, bE
	O = 0
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = 2
	if P < l2 {
		goto y
	}
	Q = P
z:
	g = m.Env.PyTuple_FromArray(m, l1+8, Q+-2)
	a = m.M
	if g == 0 {
		s = O
		goto c
	}
	R = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	bF = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	if l3 == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto n
	}
	if A == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
A:
	U = 2
	if l2 < U {
		goto E
	}
	V = U
F:
	a5 = m.G1
	W = 0
	a6 = Fn11118(m, l3, l1+l2<<2, b+56, 0, b+72, V, A, a5+34639, W)
	a = m.M
	if a6 < W {
		goto n
	}
	if 1 < l2 {
		goto d
	}
	X = (2 - l2) & 3
	if X == 0 {
		F = l2
		goto G
	}
	D = b + 72 + l2<<2
	E = l2
	Y = X
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a7 == 0 {
		r = E
		goto e
	}
	Z = E + 1
	aa = Y + -1
	if aa != 0 {
		D = D + 4
		E = Z
		Y = aa
		goto H
	}
	F = Z
G:
	if uint32(l2+1) < 3 {
		goto d
	}
	j = b + 72 + F<<2
	k = F
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a8 == 0 {
		r = k
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a9 != 0 {
		goto J
	}
	r = k + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 34639
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21592
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, x+102398, b+32)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	a2 = m.G1
	Fn10991(m, a2+34542, 404, a2+2375)
	a = m.M
	s = O
c:
	m.G0 = b + 80
	return s
y:
	Q = l2
	goto z
K:
	r = k + 2
	goto e
L:
	r = k + 3
	goto e
d:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[311])))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(I)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if af == 0 {
		goto M
	}
	bi = m.T0[af].(func(*base.Module, int32, int32) int32)(m, I, ae)
	a = m.M
	e = bi
N:
	if e == 0 {
		goto a
	}
	bk = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[316])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ah == 0 {
		goto O
	}
	bm = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, e, ag)
	a = m.M
	c = bm
P:
	if c == 0 {
		h = e
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ak = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[303])))
	J = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[312])))
	bp = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bo, J, bp)
	a = m.M
	if o == 0 {
		goto Q
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		f = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = al + 1
	f = o
q:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bu = m.G28
	if bt == bu {
		goto R
	}
	as = b + 60
	p = f
	l = 0
	at = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	au = 0
	N = Fn10989(m, p, as, at, au)
	a = m.M
	if l == au {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if N == 0 {
		goto i
	}
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		h = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N
	d = m.Env.PyNumber_Add(m, i, g)
	a = m.M
	if d == 0 {
		q = i
		goto T
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bv)+64))
	if aB == 0 {
		goto U
	}
	bw = m.G1
	bx = m.Env.Py_EnterRecursiveCall(m, bw+10679)
	a = m.M
	if bx != 0 {
		h = d
		goto b
	}
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, d, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aC != 0 {
		u = aC
		goto t
	}
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by != 0 {
		h = d
		goto b
	}
	bz = m.G1
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+42561)
	a = m.M
	h = d
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if c == 0 {
		goto a
	}
i:
	q = 0
T:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if q == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a:
	aP = m.G1
	Fn10991(m, aP+34542, 405, aP+2375)
	a = m.M
	n = 0
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= aU {
		s = n
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		s = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = n
	goto c
m:
	if l2 < 2 {
		goto V
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto d
E:
	V = l2
	goto F
J:
	ba = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if ba == 0 {
		goto K
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bb == 0 {
		goto L
	}
	ab = k + 4
	if ab != 2 {
		j = j + 16
		k = ab
		goto I
	}
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 34639
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21592
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, t+102398, b)
	a = m.M
	goto f
M:
	bj = m.Env.PyObject_GetAttr(m, I, ae)
	a = m.M
	e = bj
	goto N
O:
	bn = m.Env.PyObject_GetAttr(m, e, ag)
	a = m.M
	c = bn
	goto P
Q:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto Y
	}
	bq = m.G17
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, am, br)
	a = m.M
	if bs == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	an = Fn10994(m, J)
	a = m.M
	if an == 0 {
		goto i
	}
	f = an
	goto q
R:
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	as = b + 56
	p = K
	l = L
	at = 2
	goto S
t:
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
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		n = u
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		n = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = u
	goto j
U:
	aD = 0
	aE = m.Env.PyObject_Call(m, c, d, aD)
	a = m.M
	if aE == aD {
		h = d
		goto b
	}
	u = aE
	goto t
}
func Fn11206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, a0, b, O, A, B, P, C, Q, D, R, E, a1, a2, S, a3 int32
	var T, a4, U, q, a5, F, a6, r, V, G, H, W, I, X, a7, Y int32
	var a8, Z, h, a9, aa, ab, ba, bb, bc, i, bd, ac, be, e, bf, ad int32
	var bg, bh, c, ae, af, bi, J, bj, j, ag, ah, bk, bl, bm, ai, d int32
	var bn, aj, bo, ak, bp, bq, f, br, bs, K, L, al, am, an, ao, k int32
	var g, ap, aq, ar, l, as, at, au, av, aw, ax, bt, bu, ay, az, aA int32
	var aB, aC, aD, aE, n, aF, N, aG, aH, aI, aJ, aK, aL, o, s, aM int32
	var aN, t, aO, aP, u, aQ, aR, aS, v, bv, bw, bx, w, aT, aU, x int32
	var aV, aW, y, aX, aY, aZ, p int32
	var by, bz int64
	_, _, _ = a9, bc, bx
	z = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	if l3 == z {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 7899
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21592
	a9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	aa = h + 4913
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	if l2 < 2 {
		goto E
	}
	ab = 3
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, h+102398, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aZ = m.G1
	Fn10991(m, aZ+7737, 407, aZ+2375)
	a = m.M
	p = 0
d:
	m.G0 = b + 96
	return p
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 7899
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21592
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, v+102398, b+32)
	a = m.M
	goto e
a:
	bd = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[311])))
	be = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ad == 0 {
		goto G
	}
	bg = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, ac)
	a = m.M
	c = bg
H:
	if c == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
I:
	af = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[303])))
	J = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[312])))
	bj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bi, J, bj)
	a = m.M
	if j == 0 {
		goto J
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		d = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
	d = j
r:
	bn = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[313])))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ak == 0 {
		goto K
	}
	bp = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	f = bp
L:
	if f == 0 {
		n = d
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = m.G28
	if br == bs {
		goto M
	}
	k = d
	g = 0
	ap = b + 68
	aq = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ar = 0
	l = Fn10989(m, k, ap, aq, ar)
	a = m.M
	if g == ar {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if l == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ay = m.Env.PyObject_VectorcallMethod(m, bu, b+64, int32(-2147483645), int32(0))
	a = m.M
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
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if ay != 0 {
		o = ay
		goto O
	}
b:
	aL = m.G1
	Fn10991(m, aL+7737, 408, aL+2375)
	a = m.M
	o = 0
O:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		p = o
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		p = o
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = o
	goto d
m:
	switch l2 + -2 {
	case 0:
		G = z
		goto y
	case 1:
		goto P
	default:
		goto B
	}
n:
	E = 0
	a1 = m.G1
	a2 = Fn11118(m, l3, l1+l2<<2, b+64, E, b+80, l2, A, a1+7899, E)
	a = m.M
	if a2 < E {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		q = S
		goto Q
	}
	a3 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < T {
		goto R
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = T + 1
R:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	q = U
Q:
	if 1 < uint32(l2) {
		i = q
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if a5 == 0 {
		aS = l2
		goto q
	}
	F = l2 + 1
	if F == 2 {
		i = q
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+80+F<<2)))
	if a6 == 0 {
		aS = F
		goto q
	}
	i = q
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto o
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto p
y:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	if G != 0 {
		i = G
		goto a
	}
	a7 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Y {
		goto X
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = Y + 1
X:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	i = Z
	goto a
P:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	G = r
	goto y
C:
	aa = h + 5666
	goto D
E:
	ab = 2
	goto F
G:
	bh = m.Env.PyObject_GetAttr(m, e, ac)
	a = m.M
	c = bh
	goto H
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto l
	}
	N = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		aH = N
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG
Z:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if n == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	n = 0
	goto s
J:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto aa
	}
	bk = m.G17
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ah, bl)
	a = m.M
	if bm == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ai = Fn10994(m, J)
	a = m.M
	if ai == 0 {
		goto i
	}
	d = ai
	goto r
K:
	bq = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	f = bq
	goto L
M:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
ab:
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
ac:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	k = K
	g = L
	ap = b + 64
	aq = 3
	goto N
}
func Fn11210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, Q, aW, q, R, E, S, F, T, G, aX, aY, H, U, I int32
	var V, r, aZ, a0, a1, J, a2, a3, W, K, L, X, a4, Y, Z, N int32
	var j, k, a5, a6, a7, a8, aa, ab, ac, d, a9, O, ba, l, ad, ae int32
	var bb, bc, bd, af, e, be, ag, bf, ah, bg, bh, f, s, ai, aj, t int32
	var ak, al, am, bi, bj, c, an, ao, ap, bk, bl, u, aq, ar, as, at int32
	var au, bm, bn, v, av, aw, ax, ay, az, aA, bo, w, aB, aC, aD, aE int32
	var bp, n, aF, aG, aH, bq, P, x, aI, aJ, aK, aL, y, z, g, h int32
	var aM, aN, i, A, aO, aP, o, B, br, bs, bt, C, aQ, aR, D, aS int32
	var aT, aU, p int32
	var bu int64
	_, _ = a1, bt
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bu = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto j
	}
	R = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 86270
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21592
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+102398, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aU = m.G1
	Fn10991(m, aU+86208, 433, aU+2375)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 86270
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21592
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+102398, b+32)
	a = m.M
	goto c
C:
	o = j + 2
	goto a
D:
	o = j + 3
	goto a
f:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[303])))
	O = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[304])))
	ba = *(*int32)(unsafe.Add(a, uint32(O)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a9, O, ba)
	a = m.M
	if l == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		e = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	e = l
l:
	be = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[305])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ah == 0 {
		goto F
	}
	bg = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, e, ag)
	a = m.M
	f = bg
G:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto H
	}
	if 1073741823 < s {
		goto m
	}
	ai = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aj = m.Env.PyObject_IsInstance(m, ac, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj == -1 {
		goto I
	}
	if 1073741823 < t {
		goto n
	}
	ak = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if aj == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
K:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, bj, b+56, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c != 0 {
		goto L
	}
	aJ = 435
M:
	aK = m.G1
	Fn10991(m, aK+86208, aJ, aK+2375)
	a = m.M
	aL = d
N:
	y = aL
	z = 0
p:
	if y == 0 {
		i = z
		goto i
	}
	g = y
	h = z
g:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		i = h
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		i = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = h
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		p = i
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		p = i
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = i
	goto e
q:
	W = (2 - l2) & 3
	if W == 0 {
		N = l2
		goto O
	}
	K = l2
	L = b + 72 + l2<<2
	X = W
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a4 == 0 {
		o = K
		goto a
	}
	Y = K + 1
	Z = X + -1
	if Z != 0 {
		K = Y
		L = L + 4
		X = Z
		goto P
	}
	N = Y
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = N
	k = b + 72 + N<<2
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a5 == 0 {
		o = j
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a6 != 0 {
		goto R
	}
	o = j + 1
	goto a
z:
	J = 0
	a2 = m.G1
	a3 = Fn11118(m, l3, R, b+56, J, b+72, l2, q, a2+86270, J)
	a = m.M
	if a3 < J {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto f
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = 0
	aX = m.G1
	aY = Fn11118(m, l3, R, b+56, G, b+72, l2, q, aX+86270, G)
	a = m.M
	if aY < G {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto k
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a7 == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a8 == 0 {
		goto D
	}
	aa = j + 4
	if aa != 2 {
		j = aa
		k = k + 16
		goto Q
	}
	goto f
r:
	aJ = 434
	goto M
E:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto W
	}
	bb = m.G17
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, ae, bc)
	a = m.M
	if bd == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	af = Fn10994(m, O)
	a = m.M
	if af == 0 {
		goto r
	}
	e = af
	goto l
F:
	bh = m.Env.PyObject_GetAttr(m, e, ag)
	a = m.M
	f = bh
	goto G
s:
	if 1073741823 < P {
		g = d
		h = x
		goto g
	}
	aI = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		g = d
		h = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = d
	h = x
	goto g
t:
	aH = m.G1
	Fn10991(m, aH+86208, aG, aH+2375)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	P = bq
	x = 0
	goto s
b:
	aF = m.G1
	Fn10991(m, aF+86208, 434, aF+2375)
	a = m.M
	aL = n
	goto N
u:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = bp
	goto b
I:
	if 1073741823 < t {
		n = d
		goto b
	}
	aD = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		n = d
		goto b
	}
	aE = f
	goto u
H:
	if 1073741823 < s {
		n = d
		goto b
	}
	aC = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC == 0 {
		aE = e
		goto u
	}
	n = d
	goto b
J:
	bo = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[307])))
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		y = d
		z = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aB + 1
	y = d
	z = w
	goto p
L:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bl, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if u == 0 {
		aG = 436
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if v == 0 {
		aG = 437
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(az <= 1073741823) {
		g = d
		h = c
		goto g
	}
	aA = az + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	P = aA
	x = c
	goto s
}
