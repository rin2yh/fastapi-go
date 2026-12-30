//go:build !arm64 && !amd64

package p123

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p122"
	"unsafe"
)

func Fn322(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+11 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+872340+c<<2+2808))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aE, b, d, G, aF, n, H, y, I, z, J, aG, aH, A, K int32
	var B, L, o, aI, aJ, aK, aL, aM, N, C, D, O, aN, P, Q, E int32
	var g, h, aO, aP, aQ, aR, R, aS, j, p, S, aT, aU, aV, T, aW int32
	var U, aX, aY, c, F, f, aZ, V, a0, W, a1, a2, X, a3, a4, a5 int32
	var a6, Y, q, Z, aa, ab, ac, ad, e, a7, a8, ae, af, ag, a9, ah int32
	var ba, ai, aj, i, bb, ak, bc, al, bd, am, an, ao, ap, aq, r, s int32
	var ar, as, t, at, au, av, aw, k, u, be, bf, bg, v, ax, ay, w int32
	var az, aA, aB, aC, aD, l int32
	var bh int64
	_, _ = aK, bg
	x = 0
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == x {
		l = x
		goto c
	}
	G = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	bh = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	if l3 == 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto m
	}
	H = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 73820
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+104287, b)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aD = m.G1
	Fn543(m, aD+73628, 183, aD+1637)
	a = m.M
	l = x
c:
	m.G0 = b + 80
	return l
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 73820
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	be = m.G12
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+104287, b+32)
	a = m.M
	goto d
z:
	k = g + 2
	goto a
A:
	k = g + 3
	goto a
f:
	aS = m.G27
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < S {
		goto B
	}
	aT = m.G27
	*(*int32)(unsafe.Add(a, uint32(aT))) = S + 1
B:
	aU = m.G5
	if j != aU {
		goto C
	}
	aV = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3])))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if U == 0 {
		goto D
	}
	aX = m.T0[U].(func(*base.Module, int32, int32) int32)(m, p, T)
	a = m.M
	c = aX
E:
	F = 0
	if c == F {
		i = F
		goto p
	}
	f = m.Env.PyDict_Copy(m, d)
	a = m.M
	if f == 0 {
		i = F
		goto p
	}
	aZ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[4])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a0)+64))
	if W == 0 {
		goto F
	}
	a1 = m.G1
	a2 = m.Env.Py_EnterRecursiveCall(m, a1+11065)
	a = m.M
	if a2 != 0 {
		goto i
	}
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if X != 0 {
		q = X
		goto q
	}
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 != 0 {
		goto i
	}
	a4 = m.G1
	a5 = m.G19
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetString(m, a6, a4+43629)
	a = m.M
i:
	i = f
p:
	bb = m.G27
	ak = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ak {
		goto r
	}
	bc = m.G27
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = al
	if al != 0 {
		goto r
	}
	bd = m.G27
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
r:
	if c == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if i == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aq = m.G1
	Fn543(m, aq+73628, 185, aq+1637)
	a = m.M
	r = 0
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= av {
		l = r
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		l = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = r
	goto c
s:
	N = (2 - l2) & 3
	if N == 0 {
		E = l2
		goto H
	}
	C = l2
	D = b + 56 + l2<<2
	O = N
I:
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if aN == 0 {
		k = C
		goto a
	}
	P = C + 1
	Q = O + -1
	if Q != 0 {
		C = P
		D = D + 4
		O = Q
		goto I
	}
	E = P
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 56 + E<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO == 0 {
		k = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 0 {
		goto K
	}
	k = g + 1
	goto a
w:
	aL = m.G1
	aM = Fn672(m, l3, H, b+64, d, b+56, l2, n, aL+73820, 1)
	a = m.M
	if aM < 0 {
		goto d
	}
	goto s
m:
	if l2 != 2 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aG = m.G1
	aH = Fn672(m, l3, H, b+64, d, b+56, l2, n, aG+73820, 1)
	a = m.M
	if aH < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto n
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aQ == 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aR == 0 {
		goto A
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto J
	}
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[5])))
	ae = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	af = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ag {
		goto t
	}
	a9 = m.G27
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ah
	if ah != 0 {
		goto t
	}
	ba = m.G27
	m.Env.X_Py_Dealloc(m, ba)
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
	if af != 0 {
		r = af
		goto G
	}
	goto g
C:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
	e = j
	goto b
D:
	aY = m.Env.PyObject_GetAttr(m, p, T)
	a = m.M
	c = aY
	goto E
q:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto v
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		e = q
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		e = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = q
	goto b
F:
	Y = m.Env.PyObject_Call(m, c, V, f)
	a = m.M
	if Y == 0 {
		goto i
	}
	q = Y
	goto q
}
func Fn723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aF, b, I, w, x, J, y, K, z, L, A, aG, aH, N, aI int32
	var O, aJ, P, i, aK, B, aL, j, Q, C, D, R, k, S, aM, T int32
	var aN, U, g, aO, V, W, aP, aQ, aR, l, aS, f, n, h, d, aT int32
	var aU, aV, X, Y, Z, o, E, aW, aX, aY, aa, ab, aZ, a0, c, ac int32
	var ad, F, ae, G, a1, a2, e, af, a3, a4, ag, ah, ai, aj, ak, al int32
	var am, H, an, ao, ap, aq, p, ar, as, at, au, av, aw, ax, q, a5 int32
	var a6, a7, r, ay, az, s, aA, aB, t, aC, aD, aE, u int32
	var a8, a9 int64
	_, _, _ = aO, aR, a7
	v = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == v {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 12600
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21920
	aO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto x
	}
	V = g + 5130
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto z
	}
	W = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, g+104287, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	aE = m.G1
	Fn543(m, aE+12523, 434, aE+1637)
	a = m.M
	u = 0
g:
	m.G0 = b + 96
	return u
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 12600
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21920
	a5 = m.G12
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, q+104287, b+32)
	a = m.M
	goto d
o:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto B
	}
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+43478)
	a = m.M
a:
	aq = m.G1
	Fn543(m, aq+12523, 436, aq+1637)
	a = m.M
	p = 0
C:
	if f == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if h == 0 {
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
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		u = p
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		u = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = p
	goto g
c:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = aS
	n = l
	goto o
j:
	switch l2 + -2 {
	case 0:
		C = v
		goto p
	case 1:
		goto D
	default:
		goto w
	}
k:
	A = 0
	aG = m.G1
	aH = Fn672(m, l3, l1+l2<<2, b+64, A, b+80, l2, w, aG+12600, A)
	a = m.M
	if aH < A {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		i = N
		goto E
	}
	aI = m.G9
	O = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < O {
		goto F
	}
	aJ = m.G9
	*(*int32)(unsafe.Add(a, uint32(aJ))) = O + 1
F:
	P = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	i = P
E:
	if 1 < uint32(l2) {
		l = i
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aK == 0 {
		ax = l2
		goto n
	}
	B = l2 + 1
	if B == 2 {
		l = i
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+80+B<<2)))
	if aL == 0 {
		ax = B
		goto n
	}
	l = i
	goto c
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto k
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto l
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto m
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	if C != 0 {
		f = k
		n = C
		goto o
	}
	aM = m.G9
	T = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < T {
		goto L
	}
	aN = m.G9
	*(*int32)(unsafe.Add(a, uint32(aN))) = T + 1
L:
	U = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	l = U
	goto c
D:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	C = j
	goto p
x:
	V = g + 5883
	goto y
z:
	W = 2
	goto A
B:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = b + 68
	Z = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[8])))
	E = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9])))
	if E != aW {
		goto O
	}
	aa = 24
P:
	ab = *(*int32)(unsafe.Add(a, uint32(o+aa)))
	if ab == 0 {
		goto q
	}
	aZ = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, Y, -2147483646, 0)
	a = m.M
	c = aZ
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if c == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto R
	}
	ae = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	G = ae
R:
	a1 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a2 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[10])))
	if e == 0 {
		goto S
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
T:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[11])))
	ag = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), e)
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
	if ag == 0 {
		goto a
	}
	p = ag
	goto C
q:
	a0 = m.Env.PyObject_VectorcallDict(m, o, Y, int32(-2147483646), int32(0))
	a = m.M
	c = a0
	goto Q
O:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if aX&8 == 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aa = aY
	goto P
S:
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ao = H
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto a
	}
	ao = an
U:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, a3, b, a4, L, N, ab, a5, a6, i, B, a7, a8, a9, C, ac int32
	var j, ad, D, ae, E, ba, bb, bc, af, ag, ah, bd, be, ai, aj, F int32
	var bf, ak, al, am, d, O, e, f, c, bg, bh, an, bi, P, ao, Q int32
	var ap, R, aq, S, ar, as, bj, bk, bl, at, au, av, aw, n, G, ax int32
	var ay, az, bm, T, bn, v, aA, aB, bo, bp, bq, aC, g, br, bs, U int32
	var V, aD, aE, aF, aG, aH, w, o, aI, p, aJ, aK, aL, aM, aN, H int32
	var aO, aP, aQ, aR, W, X, q, r, s, x, t, aS, aT, aU, aV, y int32
	var u, z, aW, bt, Y, I, Z, J, aX, k, l, aY, aZ, h, K, a0 int32
	var a1, a2, A int32
	var bu int64
	_, _ = a9, bc
	aa = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	a4 = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == aa {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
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
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 17154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 104833
	ba = m.G12
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, E+104287, b)
	a = m.M
a:
	a2 = m.G1
	Fn868(m, a2+17135, 416, a2+2649)
	a = m.M
	A = 0
c:
	m.G0 = b + 64
	return A
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		A = h
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		A = h
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a1
	if a1 != 0 {
		A = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	A = h
	goto c
z:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bd = m.G32
	if ah == bd {
		goto A
	}
	be = m.G31
	if ah != be {
		goto B
	}
A:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		aj = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
	aj = 0
C:
	am = 0
	d = j
	O = aj
D:
	e = 0
	f = am
	c = D
f:
	if O != 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = m.G32
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg != bh {
		goto F
	}
	if an <= f {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(bi+f<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if ao < 1073741824 {
		R = P
		aq = ao
		goto m
	}
	S = P
n:
	n = S
	G = f + 1
G:
	if e == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	az = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[13])))
	T = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[14])))
	bn = *(*int32)(unsafe.Add(a, uint32(T)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bm, T, bn)
	a = m.M
	if v == 0 {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		g = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aA + 1
	g = v
o:
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = m.G21
	if br == bs {
		goto I
	}
	aH = -2147483647
	w = g
	o = 0
	aI = b + 60
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	p = Fn878(m, w, aI, aH)
	a = m.M
	if o == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	aN = 424
	if p != 0 {
		goto K
	}
	W = 0
	X = aN
q:
	q = W
	r = n
	s = c
	x = d
	t = X
r:
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	if q == 0 {
		y = r
		u = s
		z = t
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		y = r
		u = s
		z = t
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		y = r
		u = s
		z = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	y = r
	u = s
	z = t
e:
	aW = m.G1
	Fn868(m, aW+17135, z, aW+2649)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = bt
	I = y
	Z = u
	J = 0
L:
	if 1073741823 < Y {
		k = I
		l = J
		goto i
	}
	aX = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX
	if aX != 0 {
		k = I
		l = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	k = I
	l = J
i:
	if k == 0 {
		h = l
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		h = l
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		h = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = l
	goto b
M:
	if i == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	ad = 0
	D = m.Env.PySet_New(m, ad)
	a = m.M
	if D != 0 {
		goto z
	}
	ae = m.G1
	Fn868(m, ae+17135, 422, ae+2649)
	a = m.M
	h = ad
	goto b
k:
	if l2 != 1 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	j = C
	goto j
l:
	a5 = m.G1
	a6 = Fn1009(m, l3, l1+l2<<2, b+56, b+52, l2, L, a5+17154)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < 0 {
		goto M
	}
	if l2 != 0 {
		j = i
		goto j
	}
	if i != 0 {
		j = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 17154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 104833
	a7 = m.G12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, B+104287, b+32)
	a = m.M
	goto a
x:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto l
B:
	F = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if F == 0 {
		y = 0
		u = D
		z = 423
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+112))
	if ak != 0 {
		am = -1
		d = F
		O = ak
		goto D
	}
	al = 0
	q = al
	r = al
	s = D
	x = F
	t = 423
	goto r
P:
	W = 0
	X = 424
	goto q
d:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		k = e
		l = c
		goto i
	}
	aw = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	Y = aw
	I = e
	Z = c
	J = c
	goto L
E:
	ar = m.T0[O].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ar != 0 {
		n = ar
		G = f
		goto G
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto d
	}
	bj = m.G23
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = Fn893(m, as, bk)
	a = m.M
	if bl != 0 {
		goto Q
	}
	q = 0
	r = e
	s = c
	x = d
	t = 423
	goto r
m:
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
	S = R
	goto n
F:
	if an <= f {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+16+f<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		S = Q
		goto n
	}
	R = Q
	aq = ap
	goto m
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
u:
	goto P
H:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto R
	}
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aB, bp)
	a = m.M
	if bq == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	aC = Fn871(m, T)
	a = m.M
	if aC == 0 {
		goto u
	}
	g = aC
	goto o
I:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aD + 1
S:
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aE + 1
T:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aH = 2
	w = U
	o = V
	aI = b + 56
	goto J
K:
	H = Fn1031(m, c, p)
	a = m.M
	if H == 0 {
		W = p
		X = aN
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		e = n
		f = G
		c = H
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		e = n
		f = G
		c = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = n
	f = G
	c = H
	goto f
}
func Fn1469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, aQ, aR, R, w, aS, aT, aU, aV, S, x, aW, T, aX, aY, d int32
	var e, f, aZ, a0, a1, a2, U, y, V, a3, z, a4, g, W, X, a5 int32
	var a6, a7, Y, A, Z, a8, B, a9, h, aa, ab, ba, bb, bc, ac, C int32
	var ad, bd, D, be, i, ae, af, bf, bg, bh, ag, E, ah, bi, F, bj int32
	var j, ai, aj, bk, bl, bm, ak, al, bn, am, G, bo, an, bp, bq, H int32
	var l, ao, ap, aq, ar, as, I, n, at, au, J, o, av, aw, K, p int32
	var ax, ay, L, q, az, aA, aB, aC, aD, br, aE, bs, N, bt, r, aF int32
	var aG, bu, bv, bw, aH, bx, O, by, s, aI, aJ, bz, bA, bB, aK, P int32
	var aL, k, t, aM, aN, b, c, u, bC, aO, v, aP int32
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aQ {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	default:
		aP = 0
	}
B:
	return aP
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1241(m, l0)
	a = m.M
	aP = v
	goto B
a:
	u = 0
	Fn1174(m, u)
	a = m.M
	Fn1174(m, c)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bC == u {
		v = u
		goto b
	}
	aO = m.G1
	Fn1446(m)
	a = m.M
	Fn1222(m, aO+84134, b, aO+1806)
	a = m.M
	v = u
	goto b
n:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	br = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[16])))
	if aB == 0 {
		goto C
	}
	bs = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[18])))
	bt = *(*int32)(unsafe.Add(a, uint32(N)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aE, N, bt)
	a = m.M
	if r == 0 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= aF {
		k = r
		goto c
	}
	P = r
	aL = aF
E:
	*(*int32)(unsafe.Add(a, uint32(P))) = aL + 1
	k = P
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return k
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return L
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	return K
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	return J
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	return I
A:
	if l2 != 0 {
		goto F
	}
	b = 431
	c = 0
	goto a
z:
	al = 0
	if l2 != 0 {
		goto G
	}
	b = 430
	c = al
	goto a
y:
	E = 0
	if l2 != 0 {
		goto H
	}
	b = 429
	c = E
	goto a
x:
	C = 0
	if l2 != 0 {
		goto I
	}
	b = 428
	c = C
	goto a
w:
	A = 0
	if l2 != 0 {
		goto J
	}
	b = 427
	c = A
	goto a
v:
	y = 0
	if l2 != 0 {
		goto K
	}
	b = 426
	c = y
	goto a
u:
	aR = m.G5
	if l2 == aR {
		goto L
	}
	R = 424
	w = 0
	if l2 == w {
		b = R
		c = w
		goto a
	}
	aS = m.G1
	aT = m.G12
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.Env.PyErr_SetString(m, aU, aS+27013)
	a = m.M
	b = R
	c = w
	goto a
L:
	aV = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[15])))
	x = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if T == 0 {
		goto M
	}
	aX = m.T0[T].(func(*base.Module, int32, int32) int32)(m, x, S)
	a = m.M
	d = aX
N:
	e = 426
	f = 0
	if d == f {
		b = e
		c = f
		goto a
	}
	aZ = m.G9
	if d == aZ {
		goto p
	}
	a0 = m.G10
	if d == a0 {
		goto p
	}
	a1 = m.G5
	if d != a1 {
		goto O
	}
p:
	a2 = m.G9
	aB = base.B2i32(d == a2)
	goto n
M:
	aY = m.Env.PyObject_GetAttr(m, x, S)
	a = m.M
	d = aY
	goto N
O:
	U = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= U {
		aB = U
		goto n
	}
	b = e
	c = d
	goto a
K:
	V = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[16])))
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[19])))
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, a3, z, a4)
	a = m.M
	if g == 0 {
		goto P
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		L = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	L = g
	goto e
P:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto q
	}
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, X, a6)
	a = m.M
	if a7 != 0 {
		goto Q
	}
	b = 427
	c = y
	goto a
q:
	Y = Fn1225(m, z)
	a = m.M
	if Y != 0 {
		L = Y
		goto e
	}
	b = 427
	c = y
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
J:
	Z = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[16])))
	B = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[20])))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, a8, B, a9)
	a = m.M
	if h == 0 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		K = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
	K = h
	goto g
R:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto r
	}
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, ab, bb)
	a = m.M
	if bc != 0 {
		goto S
	}
	b = 428
	c = A
	goto a
r:
	ac = Fn1225(m, B)
	a = m.M
	if ac != 0 {
		K = ac
		goto g
	}
	b = 428
	c = A
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
I:
	ad = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[16])))
	D = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[21])))
	be = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bd, D, be)
	a = m.M
	if i == 0 {
		goto T
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		J = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	J = i
	goto i
T:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto s
	}
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, af, bg)
	a = m.M
	if bh != 0 {
		goto U
	}
	b = 429
	c = C
	goto a
s:
	ag = Fn1225(m, D)
	a = m.M
	if ag != 0 {
		J = ag
		goto i
	}
	b = 429
	c = C
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
H:
	ah = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[16])))
	F = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[22])))
	bj = *(*int32)(unsafe.Add(a, uint32(F)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bi, F, bj)
	a = m.M
	if j == 0 {
		goto V
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		I = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
	I = j
	goto k
V:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto t
	}
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, aj, bl)
	a = m.M
	if bm != 0 {
		goto W
	}
	b = 430
	c = E
	goto a
t:
	ak = Fn1225(m, F)
	a = m.M
	if ak != 0 {
		I = ak
		goto k
	}
	b = 430
	c = E
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
G:
	bn = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[23])))
	G = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(G)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if an == 0 {
		goto X
	}
	bp = m.T0[an].(func(*base.Module, int32, int32) int32)(m, G, am)
	a = m.M
	H = bp
Y:
	if H != 0 {
		goto Z
	}
	b = 431
	c = al
	goto a
X:
	bq = m.Env.PyObject_GetAttr(m, G, am)
	a = m.M
	H = bq
	goto Y
Z:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	return H
F:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		v = aq
		goto b
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	v = as
	goto b
C:
	bx = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[17])))
	by = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aE, O, by)
	a = m.M
	if s == 0 {
		goto aa
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if aI < 1073741824 {
		P = s
		aL = aI
		goto E
	}
	k = s
	goto c
D:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto ab
	}
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, aG, bv)
	a = m.M
	if bw == 0 {
		b = e
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aH = Fn1225(m, N)
	a = m.M
	if aH == 0 {
		b = e
		c = f
		goto a
	}
	k = aH
	goto c
aa:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto ac
	}
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aJ, bA)
	a = m.M
	if bB == 0 {
		b = e
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aK = Fn1225(m, O)
	a = m.M
	if aK == 0 {
		b = e
		c = f
		goto a
	}
	k = aK
	goto c
}
func Fn1772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, ay, b, az, E, F, N, aA, aB, j, x, aC, aD, aE, y, O int32
	var k, aF, P, Q, R, z, aG, aH, aI, S, T, aJ, U, aK, V, aL int32
	var aM, g, t, W, aN, G, aO, u, X, Y, aP, aQ, aR, Z, h, aS int32
	var aa, aT, ab, aU, aV, l, ac, ad, c, ae, af, ag, ah, aW, aX, aY int32
	var aZ, ai, aj, ak, n, al, a0, a1, a2, a3, am, a4, a5, an, H, a6 int32
	var A, B, a7, ao, a8, I, a9, f, o, J, ba, bb, bc, bd, be, bf int32
	var bg, bh, ap, s, C, K, aq, i, e, ar, as, v, at, p, q, r int32
	var au, d, D, av, aw, ax, w int32
	var bi int64
	_, _ = aE, aI
	L = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	az = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == L {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 33749
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 104833
	aG = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, z+104287, b)
	a = m.M
b:
	ax = m.G1
	Fn1622(m, ax+33730, 504, ax+2331)
	a = m.M
	w = 0
e:
	m.G0 = b + 80
	return w
a:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		w = d
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < av {
		w = d
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aw
	if aw != 0 {
		w = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = d
	goto e
t:
	aJ = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[25])))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if V == 0 {
		goto u
	}
	aL = m.T0[V].(func(*base.Module, int32, int32) int32)(m, k, U)
	a = m.M
	g = aL
v:
	t = 0
	if g == t {
		p = t
		q = t
		r = t
		goto c
	}
	W = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[26])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[27])))
	aO = *(*int32)(unsafe.Add(a, uint32(G)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, aN, G, aO)
	a = m.M
	if u == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		h = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 1
	h = u
j:
	aS = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[25])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if ab == 0 {
		goto x
	}
	aU = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, h, aa)
	a = m.M
	l = aU
y:
	if l != 0 {
		goto z
	}
	p = 0
	q = h
	r = g
c:
	Fn1608(m, r)
	a = m.M
	Fn1608(m, q)
	a = m.M
	Fn1608(m, p)
	a = m.M
	au = m.G1
	Fn1622(m, au+33730, 508, au+2331)
	a = m.M
	d = t
	goto a
A:
	if j == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	aF = m.G5
	if k != aF {
		goto t
	}
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		d = P
		goto a
	}
	R = m.G10
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	d = R
	goto a
h:
	if l2 != 1 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	k = y
	goto f
i:
	aA = m.G1
	aB = Fn1721(m, l3, l1+l2<<2, b+64, b+76, l2, E, aA+33749)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB < 0 {
		goto A
	}
	if l2 != 0 {
		k = j
		goto f
	}
	if j != 0 {
		k = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 33749
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 104833
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, x+104287, b+32)
	a = m.M
	goto b
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto i
u:
	aM = m.Env.PyObject_GetAttr(m, k, U)
	a = m.M
	g = aM
	goto v
k:
	at = 0
	p = at
	q = at
	r = g
	goto c
w:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto D
	}
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, Y, aQ)
	a = m.M
	if aR == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	Z = Fn1634(m, G)
	a = m.M
	if Z == 0 {
		goto k
	}
	h = Z
	goto j
x:
	aV = m.Env.PyObject_GetAttr(m, h, aa)
	a = m.M
	l = aV
	goto y
z:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	c = Fn1773(m, g, l)
	a = m.M
	if c == 0 {
		p = l
		q = 0
		r = g
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	aW = m.G9
	if c == aW {
		goto o
	}
	aX = m.G10
	if c == aX {
		goto o
	}
	aY = m.G5
	if c != aY {
		goto E
	}
o:
	aZ = m.G9
	ak = base.B2i32(c == aZ)
F:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		goto G
	}
	if 1073741823 < n {
		goto p
	}
	al = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[28])))
	a2 = m.Env.PyObject_GetOptionalAttr(m, k, a1, b+64)
	a = m.M
	if a2 != 0 {
		goto H
	}
	a3 = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < am {
		goto I
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = am + 1
I:
	a5 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[27])))
	H = m.G5
	a6 = m.G9
	if an == H {
		i = H
		e = a6
		goto d
	}
	f = H
	o = an
J:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ba = m.G29
	if J != ba {
		goto K
	}
	s = f
	C = o
g:
	K = 0
	aq = m.Env.PyObject_RichCompare(m, s, C, int32(2))
	a = m.M
	if aq == K {
		p = K
		q = s
		r = K
		goto c
	}
	i = s
	e = aq
d:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v <= 1073741823 {
		goto L
	}
	d = e
	goto a
E:
	ai = 0
	aj = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ai <= aj {
		ak = aj
		goto F
	}
	p = 0
	q = c
	r = ai
	goto c
H:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == A {
		p = A
		q = A
		r = A
		goto c
	}
	a7 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[27])))
	a8 = m.G5
	if ao != a8 {
		f = B
		o = ao
		goto J
	}
	I = m.G5
	a9 = m.G9
	if B == I {
		i = I
		e = a9
		goto d
	}
	s = B
	C = I
	goto g
G:
	if !(n <= 1073741823) {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		d = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
	goto a
K:
	bb = m.G28
	if J != bb {
		goto M
	}
	bc = m.G9
	if f != o {
		s = f
		C = o
		goto g
	}
	i = f
	e = bc
	goto d
M:
	bd = m.G27
	if J != bd {
		s = f
		C = o
		goto g
	}
	be = m.G9
	if f == o {
		i = f
		e = be
		goto d
	}
	bf = m.G10
	bg = m.G9
	bh = m.Env.PyUnicode_Equal(m, f, o)
	a = m.M
	if bh != 0 {
		goto N
	}
	ap = bf
O:
	i = f
	e = ap
	goto d
N:
	ap = bg
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	if v == 1073741823 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = e
	goto a
}
func Fn2003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aF, b, aG, y, z, G, A, aH, aI, h, s, aJ, aK, aL, t int32
	var H, c, I, u, aM, aN, aO, J, K, L, aP, B, aQ, n, N, O int32
	var aR, aS, aT, P, Q, R, aU, aV, S, T, U, e, aW, aX, C, D int32
	var V, W, X, Y, k, o, Z, aa, ab, i, ac, ad, ae, af, v, d int32
	var ag, ah, aY, aZ, f, ai, E, aj, ak, al, am, an, ao, a0, a1, a2 int32
	var a3, a4, a5, a6, l, w, ap, aq, ar, as, p, at, au, q, av, aw int32
	var ax, ay, az, j, aA, aB, g, x, aC, aD, aE, r int32
	var a7 int64
	_, _, _ = aL, aO, a4
	F = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	aG = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	if l3 == F {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 43832
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 104833
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, u+104287, b+16)
	a = m.M
a:
	aE = m.G1
	Fn1817(m, aE+43814, 318, aE+1609)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		r = g
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		r = g
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = g
	goto e
c:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		g = j
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		g = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = j
	goto b
l:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if q == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	az = m.G1
	Fn1817(m, az+43814, 321, az+1609)
	a = m.M
	j = 0
	goto c
n:
	q = 0
	goto l
o:
	au = m.G1
	Fn1817(m, au+43814, 321, au+1609)
	a = m.M
	j = v
	goto c
d:
	at = m.G1
	Fn1817(m, at+43814, p, at+1609)
	a = m.M
	g = 0
	goto b
x:
	if I < 1 {
		goto y
	}
	L = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[31])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[32])))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aP, B, aQ)
	a = m.M
	if n == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		e = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
	e = n
p:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = m.G21
	if aW == aX {
		goto A
	}
	k = 0
	o = e
	Z = b + 76
	aa = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	ab = 0
	i = Fn1810(m, o, Z, aa, ab)
	a = m.M
	if k == ab {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if i != 0 {
		goto C
	}
	p = 320
	goto d
D:
	if h == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	I = m.Env.PyObject_Size(m, c)
	a = m.M
	if I != -1 {
		goto x
	}
	p = 319
	goto d
j:
	if l2 != 1 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	c = t
	goto h
k:
	A = 0
	aH = m.G1
	aI = Fn1956(m, l3, l1+l2<<2, b+72, A, b+68, l2, y, aH+43832, A)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aI < A {
		goto D
	}
	if l2 != 0 {
		c = h
		goto h
	}
	if h != 0 {
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 43832
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 104833
	aJ = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, s+104287, b+48)
	a = m.M
	goto a
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	goto k
y:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
G:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	S = m.Env.PyObject_VectorcallMethod(m, aV, b+72, int32(-2147483647), R)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto r
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if S != 0 {
		g = S
		goto b
	}
	p = 322
	goto d
z:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto s
	}
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, O, aS)
	a = m.M
	if aT != 0 {
		goto H
	}
	p = 320
	goto d
s:
	P = Fn1820(m, B)
	a = m.M
	if P != 0 {
		e = P
		goto p
	}
	p = 320
	goto d
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
A:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
J:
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
	k = D
	o = C
	Z = b + 72
	aa = 2
	goto B
C:
	v = 0
	d = Fn1951(m, i, v, v)
	a = m.M
	if d == v {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag + 1
K:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	f = m.Env.PyObject_VectorcallMethod(m, aZ, b+72, int32(-2147483647), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto i
	}
	E = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		ak = E
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj
L:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if f == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+56))
	if an == 0 {
		goto M
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao != 0 {
		goto N
	}
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = m.G1
	a2 = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, a1+61493, b)
	a = m.M
	goto n
N:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[33])))
	l = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, i, a6)
	a = m.M
	if l == 0 {
		goto n
	}
	w = Fn2004(m, f, l)
	a = m.M
	if w == 0 {
		q = l
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		j = w
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		j = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	j = w
	goto c
}
func Fn2223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aD, b, aE, x, y, I, aF, aG, j, p, aH, aI, aJ, q, J int32
	var c, z, aK, K, r, aL, aM, aN, L, N, aO, aP, aQ, aR, O, aS int32
	var aT, P, Q, aU, aV, R, S, T, U, aW, A, aX, k, V, W, aY int32
	var aZ, a0, X, f, Y, a1, a2, a3, a4, a5, a6, Z, aa, s, a7, a8 int32
	var g, a9, ab, ba, ac, bb, ad, ae, bc, bd, af, ag, be, h, t, ah int32
	var bf, bg, B, C, ai, aj, ak, al, l, am, D, an, n, ao, ap, aq int32
	var ar, as, at, au, av, i, E, u, v, aw, ax, ay, F, G, d, az int32
	var e, w, aA, aB, aC, o int32
	var bh int64
	_, _ = aJ, aN
	H = 0
	aD = m.G0
	b = aD - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aE = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == H {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 28300
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104833
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+104287, b)
	a = m.M
c:
	aC = m.G1
	Fn2089(m, aC+28277, 81, aC+1200)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		o = e
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		o = e
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		o = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = e
	goto d
u:
	aO = m.G36
	if z == aO {
		goto v
	}
	aP = m.G36
	aQ = m.Env.PyType_IsSubtype(m, z, aP)
	a = m.M
	if aQ == 0 {
		goto w
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aR = m.G35
	O = Fn2085(m, aR, b+60, -2147483647)
	a = m.M
	if O != 0 {
		e = O
		goto b
	}
	d = 85
a:
	az = m.G1
	Fn2089(m, az+28277, d, az+1200)
	a = m.M
	e = 0
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
	e = c
	goto b
y:
	if j == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if aK&8 == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K <= 1073741823 {
		goto x
	}
	e = c
	goto b
j:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto f
k:
	aF = m.G1
	aG = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, x, aF+28300)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aG < 0 {
		goto y
	}
	if l2 != 0 {
		c = j
		goto f
	}
	if j != 0 {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 28300
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104833
	aH = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+104287, b+32)
	a = m.M
	goto c
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto k
w:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+87)))
	if aT&16 == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
C:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	R = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483647), Q)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if R != 0 {
		e = R
		goto b
	}
	d = 87
	goto a
B:
	U = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[35])))
	A = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[36])))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aW, A, aX)
	a = m.M
	if k == 0 {
		goto D
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		f = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	f = k
m:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = m.G29
	if Y == a1 {
		goto g
	}
	a2 = m.G29
	a3 = m.Env.PyType_IsSubtype(m, Y, a2)
	a = m.M
	if a3 != 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+87)))
	if a5&1 != 0 {
		goto g
	}
	a6 = m.Env.PyObject_IsInstance(m, c, f)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if a6 != 0 {
		goto e
	}
	s = 91
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[38])))
	g = Fn2082(m, a8)
	a = m.M
	if g == 0 {
		d = s
		goto a
	}
	a9 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[39])))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ac == 0 {
		goto E
	}
	bb = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, g, ab)
	a = m.M
	h = bb
F:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto G
	}
	if 1073741823 < t {
		goto o
	}
	ah = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = m.G21
	if bf == bg {
		goto H
	}
	l = h
	am = b + 60
	D = 0
	an = -2147483648
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	n = Fn2085(m, l, am, an)
	a = m.M
	Fn2065(m, D)
	a = m.M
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
	if n == 0 {
		d = s
		goto a
	}
	aq = 0
	Fn2126(m, n, aq, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		d = s
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	at = 91
	if as == 0 {
		F = at
		G = n
		goto h
	}
	d = at
	goto a
D:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto q
	}
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, W, aZ)
	a = m.M
	if a0 != 0 {
		goto J
	}
	d = 88
	goto a
q:
	X = Fn2092(m, A)
	a = m.M
	if X != 0 {
		f = X
		goto m
	}
	d = 88
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
h:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	d = F
	goto a
i:
	E = 0
	u = m.Env.PyUnicode_AsEncodedString(m, i, E, E)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == E {
		goto K
	}
	if 1073741823 < v {
		e = u
		goto b
	}
	aw = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		e = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = u
	goto b
E:
	be = m.Env.PyObject_GetAttr(m, g, ab)
	a = m.M
	h = be
	goto F
e:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G27
	if bc != bd {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		i = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
	i = c
	goto i
g:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto e
L:
	ag = m.Env.PyObject_Str(m, c)
	a = m.M
	if ag != 0 {
		i = ag
		goto i
	}
	d = 89
	goto a
G:
	if 1073741823 < t {
		d = s
		goto a
	}
	au = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	av = 91
	if au != 0 {
		d = av
		goto a
	}
	F = av
	G = g
	goto h
H:
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ai + 1
M:
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aj {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aj + 1
N:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	l = B
	am = b + 56
	D = C
	an = 1
	goto I
K:
	if !(v <= 1073741823) {
		d = 89
		goto a
	}
	ax = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 89
	if ax != 0 {
		d = ay
		goto a
	}
	F = ay
	G = i
	goto h
}
func Fn2535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aM, b, aN, l, u, K, aO, aP, v, L, w, x, y, z, N int32
	var A, O, B, aQ, P, Q, R, C, S, D, T, U, aR, i, V, W int32
	var X, Y, Z, aa, ab, ac, n, ad, c, ae, af, aS, aT, h, ag, ah int32
	var ai, e, o, aj, ak, al, aU, aV, j, am, E, an, ao, ap, aW, aq int32
	var ar, p, F, aX, q, aY, aZ, a0, a1, a2, as, at, a3, a4, d, au int32
	var av, a5, a6, aw, ax, ay, G, r, H, az, aA, aB, aC, aD, aE, aF int32
	var I, f, g, aG, aH, s, a7, a8, a9, aI, ba, bb, bc, t, aJ, aK int32
	var aL, k int32
	var bd int64
	_, _, _ = a0, a9, bc
	J = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	aN = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	if l3 == J {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 40302
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104833
	aY = m.G12
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, q+104287, b)
	a = m.M
d:
	aL = m.G1
	Fn2442(m, aL+40285, 101, aL+2094)
	a = m.M
	k = 0
e:
	m.G0 = b + 96
	return k
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI + 40302
	ba = m.G12
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, aI+104789, b+64)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 40302
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 104833
	a7 = m.G12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, s+104287, b+32)
	a = m.M
	goto c
b:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		k = g
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		k = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = g
	goto e
k:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn2442(m, aE+40285, 113, aE+2094)
	a = m.M
	I = 0
	if aF == I {
		k = I
		goto e
	}
	f = aF
	g = I
	goto b
a:
	aC = m.G1
	Fn2442(m, aC+40285, 113, aC+2094)
	a = m.M
	f = c
	g = 0
	goto b
v:
	if 1073741823 < o {
		goto a
	}
	aB = o + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB == 0 {
		aD = h
		goto k
	}
	goto a
l:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if d == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G31
	if a5 != a6 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw <= 1073741823 {
		goto x
	}
	f = c
	g = d
	goto b
n:
	a4 = m.Env.PyObject_VectorcallDict(m, p, aq, int32(-2147483646), int32(0))
	a = m.M
	d = a4
	goto l
o:
	at = *(*int32)(unsafe.Add(a, uint32(p+as)))
	if at == 0 {
		goto n
	}
	a3 = m.T0[at].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, aq, -2147483646, 0)
	a = m.M
	d = a3
	goto l
y:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if a1&8 == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	as = a2
	goto o
z:
	if R != -1 {
		goto u
	}
	goto c
f:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
A:
	af = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	h = m.Env.PyObject_VectorcallMethod(m, aT, b+80, int32(-2147483646), int32(0))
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
	if h == 0 {
		goto a
	}
	ai = 0
	e = Fn2521(m, h, ai)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == ai {
		goto v
	}
	if 1073741823 < o {
		goto q
	}
	aj = o + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
B:
	al = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	j = m.Env.PyObject_VectorcallMethod(m, aV, b+80, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto g
	}
	E = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		ao = E
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto g
	}
	ao = an
C:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	aW = m.G28
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aq = b + 84
	ar = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[45])))
	F = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[46])))
	if F != aX {
		goto y
	}
	as = 24
	goto o
h:
	if l2 != 1 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ad + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	c = n
	goto f
i:
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+87)))
	if aP&4 == 0 {
		goto E
	}
	v = l2 << 2
	L = l1 + v
	w = b + 80 + v
	x = 0
F:
	y = x << 2
	z = *(*int32)(unsafe.Add(a, uint32(l3+16+y)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N == 0 {
		goto G
	}
	A = w + 4
	O = N
	B = b + 72 + v
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if aQ == z {
		goto I
	}
	P = 4
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if Q != 0 {
		A = A + P
		O = Q
		B = B + P
		goto H
	}
G:
	R = Fn2536(m, z, b+80, w, b+76)
	a = m.M
	if R != 1 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(L+y)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
K:
	U = x + 1
	if U != l {
		x = U
		goto F
	}
L:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if 0 < l2 {
		c = i
		goto f
	}
	V = (1 - l2) & 7
	if V == 0 {
		aa = l2
		goto M
	}
	W = l2
	X = V
N:
	if i == 0 {
		goto j
	}
	Y = W + 1
	Z = X + -1
	if Z != 0 {
		W = Y
		X = Z
		goto N
	}
	aa = Y
M:
	if uint32(l2+6) < 7 {
		c = i
		goto f
	}
	ab = aa + -1
O:
	if i == 0 {
		goto j
	}
	ac = ab + 8
	if ac != 0 {
		ab = ac
		goto O
	}
	c = i
	goto f
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto i
E:
	aR = Fn2537(m, l3, b+80, b+72, l2, l)
	a = m.M
	if aR < 0 {
		goto c
	}
	goto L
I:
	D = *(*int32)(unsafe.Add(a, uint32(L+y)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(B))) = D
	goto K
R:
	if 1073741823 < G {
		goto a
	}
	aA = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto a
	}
	aD = d
	goto k
r:
	if 1073741823 < H {
		f = c
		g = r
		goto b
	}
	az = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		f = c
		g = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = c
	g = r
	goto b
w:
	ay = m.Env.PySequence_Tuple(m, d)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay == 0 {
		goto R
	}
	r = ay
	H = G
	goto r
x:
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	r = d
	H = ax
	goto r
}
func Fn2805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, c, aH, y, z, E, A, F, B, aI, aJ, G, aK, H, aL int32
	var I, d, J, aM, K, aN, L, e, N, aO, O, aP, P, f, Q, aQ int32
	var R, aR, S, g, T, aS, U, aT, V, h, aU, C, aV, D, aW, aX int32
	var aY, aZ, i, a0, a1, a2, W, j, a3, a4, a5, k, X, a6, a7, a8 int32
	var a9, ba, l, Y, Z, n, aa, ab, o, ac, ad, p, ae, af, q, ag int32
	var ah, r, ai, aj, s, ak, al, t, am, an, ao, bb, ap, bc, u, aq int32
	var ar, v, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, bd int32
	var aF, be, bf, w int32
	var x, bg, bh, bi, bj int64
	_, _, _, _ = aZ, a2, a5, ba
	aG = m.G0
	b = aG - 176
	m.G0 = b
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	c = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	bg = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	if l3 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i + 71778
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i + 21920
	a0 = m.G12
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, i+104287, b+16)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if n == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if o == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if p == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if q == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if r == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if s == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if t == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	ao = m.G1
	Fn2648(m, ao+71752, 1403, ao+2613)
	a = m.M
	w = 0
j:
	m.G0 = b + 176
	return w
y:
	bb = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ap {
		goto z
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ap + 1
z:
	u = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if u == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if v == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	bd = m.G5
	if 1073741823 < aE {
		w = bd
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	be = m.G5
	if aF != 0 {
		w = be
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bf = m.G5
	w = bf
	goto j
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+144))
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
m:
	k = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if k != 0 {
		goto y
	}
	X = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X + 71778
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	a8 = m.G12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, X+96090, b+48)
	a = m.M
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j + 71778
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j + 21920
	a3 = m.G12
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, j+104287, b+64)
	a = m.M
	goto a
n:
	if l2 != 2 {
		goto x
	}
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 71778
	aW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, D+96090, b)
	a = m.M
	goto a
o:
	B = 0
	aI = m.G1
	aJ = Fn2754(m, l3, l1+l2<<2, b+96, B, b+144, l2, y, aI+71778, B)
	a = m.M
	if aJ < B {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if G != 0 {
		d = G
		goto A
	}
	aK = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < H {
		goto B
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	d = I
A:
	J = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if J != 0 {
		e = J
		goto C
	}
	aM = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < K {
		goto D
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = K + 1
D:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = L
	e = L
C:
	N = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if N != 0 {
		f = N
		goto E
	}
	aO = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < O {
		goto F
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = O + 1
F:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = P
	f = P
E:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if Q != 0 {
		g = Q
		goto G
	}
	aQ = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < R {
		goto H
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = R + 1
H:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = S
	g = S
G:
	T = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if T != 0 {
		h = T
		goto I
	}
	aS = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < U {
		goto J
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = U + 1
J:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	h = V
I:
	if 2 <= uint32(l2) {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if aU == 0 {
		W = l2
		goto v
	}
	C = l2 + 1
	if C == 2 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+144+C<<2)))
	if aV != 0 {
		goto m
	}
	W = C
	goto v
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < F {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = F + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = A
	goto o
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < E {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = E + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = z
	goto p
}
func Fn3346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aA, b, I, p, J, w, K, x, L, y, N, aB, aC, z, O int32
	var A, P, B, Q, q, aD, aE, aF, aG, aH, R, S, C, D, aI, E int32
	var F, e, f, aJ, aK, aL, aM, T, i, j, g, U, V, W, aN, aO int32
	var aP, aQ, X, aR, aS, aT, Y, Z, aa, G, aU, aV, k, aW, c, ab int32
	var ac, l, ad, r, ae, aX, aY, af, ag, ah, ai, aj, ak, al, aZ, a0 int32
	var a1, a2, a3, am, h, an, ao, d, ap, aq, ar, as, n, s, a4, a5 int32
	var a6, t, at, au, u, av, aw, v, ax, ay, az, o int32
	var a7, a8 int64
	_, _, _, _, _ = aF, aP, aT, a3, a6
	H = 0
	aA = m.G0
	b = aA - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	I = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	if l3 == H {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	J = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 66305
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 21920
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+104287, b+48)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	az = m.G1
	Fn3081(m, az+66258, 2022, az+843)
	a = m.M
	o = 0
e:
	m.G0 = b + 144
	return o
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s + 66305
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s + 21920
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, s+104287, b+80)
	a = m.M
	goto c
x:
	n = f + 2
	goto b
y:
	n = f + 3
	goto b
z:
	n = l2 + D
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	V = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if V != 0 {
		goto A
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 58533
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, W+57119, b)
	a = m.M
B:
	Y = m.G1
	Fn3081(m, Y+66258, 2023, Y+843)
	a = m.M
	Z = 0
	if g != 0 {
		h = Z
		goto g
	}
	d = Z
j:
	if j == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if i == 0 {
		o = d
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		o = d
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		o = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = d
	goto e
o:
	R = 3
	S = l2 & R
	if S == R {
		F = l2
		goto C
	}
	C = b + 128 + l2<<2
	D = 0
D:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if aI == 0 {
		goto z
	}
	E = D + 1
	if S^E != 3 {
		C = C + 4
		D = E
		goto D
	}
	F = l2 + E
C:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 128 + F<<2
	f = F
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ == 0 {
		n = f
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aK != 0 {
		goto F
	}
	n = f + 1
	goto b
u:
	aG = m.G1
	aH = Fn3189(m, l3, J, b+112, b+128, l2, p, aG+66305)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto o
l:
	if l2 != 3 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	goto f
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	aB = m.G1
	aC = Fn3189(m, l3, J, b+112, b+128, l2, p, aB+66305)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	goto m
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	goto n
F:
	aL = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aL == 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aM == 0 {
		goto y
	}
	T = f + 4
	if T != 3 {
		e = e + 16
		f = T
		goto E
	}
	goto f
g:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		d = h
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		d = h
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = h
	goto j
M:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	if G == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aU == 0 {
		goto p
	}
	aV = m.G5
	k = m.Env.PySlice_New(m, j, i, aV)
	a = m.M
	if k == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, g, k)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(U)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ad <= r {
		goto r
	}
	if r <= ad>>1 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(aX+r<<2))) = c
s:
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
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		h = ah
		goto g
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	h = aj
	goto g
A:
	aQ = m.G5
	if V != aQ {
		goto M
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 65311
	aR = m.G4
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, X+104538, b+16)
	a = m.M
	goto B
a:
	am = m.G1
	Fn3081(m, am+66258, 2023, am+843)
	a = m.M
	h = 0
	goto g
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = m.G1
	a1 = m.G12
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, a0+61493, b+32)
	a = m.M
	goto a
O:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
r:
	aY = m.Env.PyList_Append(m, l, c)
	a = m.M
	if aY == -1 {
		goto O
	}
	goto s
	goto s
}
func Fn3347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aA, b, I, p, J, w, K, x, L, y, N, aB, aC, z, O int32
	var A, P, B, Q, q, aD, aE, aF, aG, aH, R, S, C, D, aI, E int32
	var F, e, f, aJ, aK, aL, aM, T, i, j, g, U, V, W, aN, aO int32
	var aP, aQ, X, aR, aS, aT, Y, Z, aa, G, aU, aV, k, aW, c, ab int32
	var ac, l, ad, r, ae, aX, aY, af, ag, ah, ai, aj, ak, al, aZ, a0 int32
	var a1, a2, a3, am, h, an, ao, d, ap, aq, ar, as, n, s, a4, a5 int32
	var a6, t, at, au, u, av, aw, v, ax, ay, az, o int32
	var a7, a8 int64
	_, _, _, _, _ = aF, aP, aT, a3, a6
	H = 0
	aA = m.G0
	b = aA - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	I = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	if l3 == H {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	J = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 49928
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 21920
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+104287, b+48)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	az = m.G1
	Fn3081(m, az+49881, 2025, az+843)
	a = m.M
	o = 0
e:
	m.G0 = b + 144
	return o
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s + 49928
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s + 21920
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, s+104287, b+80)
	a = m.M
	goto c
x:
	n = f + 2
	goto b
y:
	n = f + 3
	goto b
z:
	n = l2 + D
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	if V != 0 {
		goto A
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 49931
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, W+57119, b)
	a = m.M
B:
	Y = m.G1
	Fn3081(m, Y+49881, 2026, Y+843)
	a = m.M
	Z = 0
	if g != 0 {
		h = Z
		goto g
	}
	d = Z
j:
	if j == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if i == 0 {
		o = d
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		o = d
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		o = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = d
	goto e
o:
	R = 3
	S = l2 & R
	if S == R {
		F = l2
		goto C
	}
	C = b + 128 + l2<<2
	D = 0
D:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if aI == 0 {
		goto z
	}
	E = D + 1
	if S^E != 3 {
		C = C + 4
		D = E
		goto D
	}
	F = l2 + E
C:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 128 + F<<2
	f = F
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ == 0 {
		n = f
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aK != 0 {
		goto F
	}
	n = f + 1
	goto b
u:
	aG = m.G1
	aH = Fn3189(m, l3, J, b+112, b+128, l2, p, aG+49928)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto o
l:
	if l2 != 3 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	goto f
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	aB = m.G1
	aC = Fn3189(m, l3, J, b+112, b+128, l2, p, aB+49928)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	goto m
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	goto n
F:
	aL = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aL == 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aM == 0 {
		goto y
	}
	T = f + 4
	if T != 3 {
		e = e + 16
		f = T
		goto E
	}
	goto f
g:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		d = h
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		d = h
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = h
	goto j
M:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	if G == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aU == 0 {
		goto p
	}
	aV = m.G5
	k = m.Env.PySlice_New(m, j, i, aV)
	a = m.M
	if k == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, g, k)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(U)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ad <= r {
		goto r
	}
	if r <= ad>>1 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(aX+r<<2))) = c
s:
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
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		h = ah
		goto g
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	h = aj
	goto g
A:
	aQ = m.G5
	if V != aQ {
		goto M
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 65311
	aR = m.G4
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, X+104538, b+16)
	a = m.M
	goto B
a:
	am = m.G1
	Fn3081(m, am+49881, 2026, am+843)
	a = m.M
	h = 0
	goto g
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = m.G1
	a1 = m.G12
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, a0+61493, b+32)
	a = m.M
	goto a
O:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
r:
	aY = m.Env.PyList_Append(m, l, c)
	a = m.M
	if aY == -1 {
		goto O
	}
	goto s
	goto s
}
func Fn4184(m *base.Module) int32 {
	a := m.M
	var V, b, x, c, p, W, X, Y, Z, aa, y, d, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, z, q, am, an, ao, ap, aq, A, j int32
	var ar, as, at, au, av, aw, B, k, ax, ay, az, aA, aB, C, r, aC int32
	var aD, aE, aF, aG, D, e, aH, aI, aJ, aK, aL, aM, aN, aO, E, f int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, F, h, aY, aZ, a0, a1, a2 int32
	var a3, a4, G, i, a5, a6, a7, a8, a9, ba, bb, H, s, bc, bd, be int32
	var bf, bg, I, l, bh, bi, bj, bk, bl, bm, J, g, bn, bo, bp, bq int32
	var br, bs, bt, bu, K, n, bv, L, bw, bx, by, bz, N, t, bA, bB int32
	var bC, bD, O, o, bE, bF, bG, bH, bI, bJ, P, Q, R, v, S, w int32
	var T, U, u int32
	var bK, bL, bM int64
	V = m.G0
	b = V - 96
	m.G0 = b
	x = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		u = x
		goto b
	}
	p = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	y = Fn4204(m, b+60, b+64, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[60]))) = y
	if y == 0 {
		goto a
	}
	d = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	z = Fn4204(m, b+56, b+64, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = z
	if z == 0 {
		goto a
	}
	q = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73])))
	A = Fn4204(m, b+52, b+64, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[74]))) = A
	if A == 0 {
		goto a
	}
	j = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	B = Fn4204(m, b+48, b+64, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79]))) = B
	if B == 0 {
		goto a
	}
	k = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	bK = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = base.I64_rotl(bK, int64(32))
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	C = Fn4204(m, b+44, b+64, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84]))) = C
	if C == 0 {
		goto a
	}
	r = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87])))
	D = Fn4204(m, b+40, b+64, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[88]))) = D
	if D == 0 {
		goto a
	}
	e = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	bL = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	E = Fn4204(m, b+36, b+64, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94]))) = E
	if E == 0 {
		goto a
	}
	f = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	F = Fn4204(m, b+32, b+64, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	G = Fn4204(m, b+28, b+64, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	H = Fn4204(m, b+24, b+64, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112]))) = H
	if H == 0 {
		goto a
	}
	s = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[114])))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	I = Fn4204(m, b+20, b+64, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116]))) = I
	if I == 0 {
		goto a
	}
	l = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[119])))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	J = Fn4204(m, b+16, b+64, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121]))) = J
	if J == 0 {
		goto a
	}
	g = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	K = Fn4204(m, b+12, b+64, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128]))) = K
	if K == 0 {
		goto a
	}
	n = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	L = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57])))
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	N = Fn4204(m, b+8, b+64, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133]))) = N
	if N == 0 {
		goto a
	}
	t = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	bA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[57])))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135])))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136])))
	O = Fn4204(m, b+4, b+64, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137]))) = O
	if O == 0 {
		goto a
	}
	o = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141])))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	P = Fn4204(m, b, b+64, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143]))) = P
	if P == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		u = 0
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	v = 0
	if R == v {
		U = v
		goto c
	}
	u = v
b:
	m.G0 = b + 96
	return u
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = U
	goto b
a:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		u = x
		goto b
	}
	w = -1
	T = S + w
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		u = w
		goto b
	}
	U = w
	goto c
}
func Fn4628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bg, b, bh, q, i, U, bi, bj, bk, V, bl, bm, W, X, w, bn int32
	var Y, c, C, Z, h, bo, bp, aa, bq, D, ab, E, ac, F, ad, G int32
	var ae, af, br, bs, bt, ag, ah, ai, aj, ak, al, am, x, an, ao, bu int32
	var g, ap, bv, bw, bx, aq, j, ar, as, by, bz, r, at, au, bA, bB int32
	var f, av, aw, ax, ay, bC, bD, bE, bF, az, aA, aB, aC, aD, bG, aE int32
	var bH, aF, bI, aG, bJ, bK, y, aH, k, l, s, aI, aJ, aK, aL, aM int32
	var aN, bL, aO, aP, bM, d, bN, e, bO, bP, bQ, bR, aQ, bS, aR, H int32
	var aS, I, J, aT, aU, K, aV, bT, t, aW, L, N, aX, bU, aY, O int32
	var n, bV, bW, bX, z, P, aZ, Q, a0, bY, a1, R, a2, bZ, a3, u int32
	var S, b0, T, A, a4, a5, B, a6, a7, a8, b1, b2, o, v, a9, ba int32
	var b3, b4, bb, bc, bd, be, p, bf int32
	_, _ = bk, bx
	bg = m.G0
	b = bg - 64
	m.G0 = b
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bh != 0 {
		bf = 0
		goto B
	}
	if l2 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if i != 0 {
		goto C
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U + 97487
	bi = m.G38
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, U+7505, b+16)
	a = m.M
a:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bL == 0 {
		goto D
	}
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	if aP != 0 {
		goto E
	}
	d = 0
F:
	bN = m.G23
	e = *(*int32)(unsafe.Add(a, uint32(bN)))
	if d == e {
		goto G
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+84))
	if -1 < bP {
		goto h
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if bQ&64 == 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bR)+84))
	if -1 < aQ {
		goto n
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if bS&64 == 0 {
		goto n
	}
	aR = 1
	if d == e {
		t = aR
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if H == 0 {
		goto H
	}
	aS = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if 1 <= aS {
		goto I
	}
	aW = 0
J:
	T = aW
o:
	if T == 0 {
		goto b
	}
G:
	Fn4347(m, aO, b+48, b+60, b+56)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a8 + 39615
	b1 = m.G6
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	o = m.Env.PyObject_CallFunction(m, b2, a8+21920, b)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o != 0 {
		goto K
	}
	if v == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	if ba == 0 {
		bd = v
		goto p
	}
b:
	be = m.G1
	Fn4346(m, be+26603, 1635, be+2225)
	a = m.M
D:
	p = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4379(m, l0)
	a = m.M
	bf = p
B:
	m.G0 = b + 64
	return bf
C:
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bl = m.G32
	if V == bl {
		goto L
	}
	bm = m.G31
	if V != bm {
		goto M
	}
L:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		X = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	X = 0
N:
	c = i
	C = X
	Z = 0
O:
	h = Z
P:
	if C != 0 {
		goto Q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G32
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bo != bp {
		goto R
	}
	if aa <= h {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(bq+h<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if ab < 1073741824 {
		F = D
		ad = ab
		goto q
	}
	G = D
r:
	al = G
	am = h + 1
S:
	x = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = al
	if x == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	bu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	g = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if g != 0 {
		goto T
	}
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 65934
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, ap+57119, b+32)
	a = m.M
	y = c
l:
	aH = 0
	k = aH
	l = aH
	s = y
s:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if l == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
M:
	w = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if w == 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bn)+112))
	if Y == 0 {
		y = w
		goto l
	}
	c = w
	C = Y
	Z = -1
	goto O
U:
	bG = m.G9
	aE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aE {
		goto V
	}
	bH = m.G9
	*(*int32)(unsafe.Add(a, uint32(bH))) = aE + 1
V:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = m.G9
	if 1073741823 < aF {
		p = bI
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	bJ = m.G9
	if aG != 0 {
		p = bJ
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bK = m.G9
	p = bK
	goto d
g:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		p = ai
		goto d
	}
	ak = m.G10
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	p = ak
	goto d
Q:
	ae = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		al = ae
		am = h
		goto S
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto g
	}
	br = m.G23
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = Fn4390(m, af, bs)
	a = m.M
	if bt == 0 {
		y = c
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
	G = F
	goto r
R:
	if aa <= h {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16+h<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		G = E
		goto r
	}
	F = E
	ad = ac
	goto q
T:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
W:
	j = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ar + 1
X:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	r = m.Env.PyObject_VectorcallMethod(m, bz, b+48, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if r == 0 {
		k = g
		l = 0
		s = c
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	f = m.Env.PyObject_VectorcallMethod(m, bB, b+48, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if f == 0 {
		y = c
		goto l
	}
	bC = m.G9
	if f == bC {
		goto y
	}
	bD = m.G10
	if f == bD {
		goto y
	}
	bE = m.G5
	if f != bE {
		goto Y
	}
y:
	bF = m.G9
	aB = base.B2i32(f == bF)
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if aB == 0 {
		h = am
		goto P
	}
	goto U
Y:
	az = 0
	aA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aA < az {
		k = az
		l = f
		s = c
		goto s
	}
	aB = aA
	goto Z
E:
	bM = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	d = bM
	goto F
h:
	b0 = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	T = b0
	goto o
n:
	if aQ&67108864 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= L {
		goto aa
	}
	S = 0
A:
	T = S
	goto o
c:
	aW = t
	goto J
H:
	K = d
ab:
	if K == 0 {
		goto ac
	}
	aV = *(*int32)(unsafe.Add(a, uint32(K)+128))
	if aV != e {
		K = aV
		goto ab
	}
	t = aR
	goto c
I:
	I = H + 16
	J = aS + -1
ad:
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	aU = base.B2i32(aT == e)
	if aT == e {
		t = aU
		goto c
	}
	if J != 0 {
		I = I + 4
		J = J + -1
		goto ad
	}
	t = aU
	goto c
ac:
	bT = m.G18
	t = base.B2i32(e == bT)
	goto c
aa:
	N = e + 16
	aX = L
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if d == bU {
		goto af
	}
	aY = aX + -1
	if aY != 0 {
		N = N + 4
		aX = aY
		goto ae
	}
	O = 0
ag:
	n = *(*int32)(unsafe.Add(a, uint32(e+16+O<<2)))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto e
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if bX&64 == 0 {
		goto e
	}
	z = 1
	if d == n {
		u = z
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if P == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aZ < 1 {
		goto e
	}
	Q = P + 16
	a0 = aZ
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bY == n {
		u = z
		goto f
	}
	a1 = a0 + -1
	if a1 == 0 {
		goto e
	}
	Q = Q + 4
	a0 = a1
	goto ai
af:
	S = 1
	goto A
f:
	S = u
	goto A
aj:
	u = 0
	goto f
e:
	a3 = O + 1
	if a3 != L {
		O = a3
		goto ag
	}
	goto aj
ah:
	R = d
ak:
	if R == 0 {
		goto al
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+128))
	if a2 != n {
		R = a2
		goto ak
	}
	u = z
	goto f
al:
	bZ = m.G18
	if n == bZ {
		u = z
		goto f
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto b
K:
	m.Env.PyException_SetCause(m, o, v)
	a = m.M
	b3 = m.G6
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	m.Env.PyErr_SetObject(m, b4, o)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto b
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto b
	}
	bd = o
	goto p
}
func Fn6239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, aK, b, aL, G, H, V, aM, aN, j, w, aO, aP, aQ, x, W int32
	var e, aR, X, aS, Y, aT, y, aU, aV, aW, Z, aa, aX, g, ab, ac int32
	var t, aY, ad, aZ, ae, a0, a1, c, z, af, ag, I, a2, ah, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, A, J, d, be, ai, bf, aj int32
	var bg, bh, k, u, bi, B, bj, bk, bl, ak, f, al, am, bm, an, bn int32
	var ao, bo, bp, h, ap, bq, C, br, bs, bt, aq, i, ar, as, K, bu int32
	var bv, bw, at, bx, by, bz, L, N, O, P, au, av, aw, ax, ay, az int32
	var aA, aB, aC, Q, R, S, T, aD, o, l, p, q, r, s, aE, D int32
	var E, aF, aG, n, F, aH, aI, aJ, v int32
	var bA int64
	_, _ = aQ, aW
	U = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aL = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == U {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 104833
	aU = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, y+104287, b)
	a = m.M
a:
	aJ = m.G1
	Fn6191(m, aJ+87090, 18, aJ+1413)
	a = m.M
	v = 0
c:
	m.G0 = b + 96
	return v
h:
	ab = 19
	ac = 0
	if g != 0 {
		goto v
	}
	t = 0
	o = t
	l = t
	p = t
	q = t
	r = t
	s = ab
b:
	Fn6178(m, p)
	a = m.M
	Fn6178(m, r)
	a = m.M
	Fn6178(m, q)
	a = m.M
	Fn6178(m, o)
	a = m.M
	aE = m.G1
	Fn6191(m, aE+87090, s, aE+1413)
	a = m.M
	if l == 0 {
		n = ac
		goto d
	}
	D = l
	E = ac
w:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		n = E
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aG
	if aG != 0 {
		n = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = E
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		v = n
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		v = n
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aI
	if aI != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = n
	goto c
x:
	aX = m.Env.PyObject_GetAttr(m, e, X)
	a = m.M
	g = aX
	goto h
y:
	if j == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	aR = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[147])))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if Y == 0 {
		goto x
	}
	aT = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, X)
	a = m.M
	g = aT
	goto h
f:
	if l2 != 1 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	e = x
	goto e
g:
	aM = m.G1
	aN = Fn6231(m, l3, l1+l2<<2, b+64, b+60, l2, G, aM+87816)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN < 0 {
		goto y
	}
	if l2 != 0 {
		e = j
		goto e
	}
	if j != 0 {
		e = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 104833
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+104287, b+32)
	a = m.M
	goto a
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto g
v:
	aY = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[148])))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if ae == 0 {
		goto B
	}
	a0 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	c = a0
C:
	if c != 0 {
		goto D
	}
	z = 0
	o = z
	l = z
	p = g
	q = z
	r = z
	s = ab
	goto b
B:
	a1 = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	c = a1
	goto C
D:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = m.G27
	if I != a2 {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		d = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
	d = c
j:
	be = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[150])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if aj == 0 {
		goto F
	}
	bg = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	k = bg
G:
	u = 20
	if k != 0 {
		goto H
	}
	ap = 0
I:
	Q = 0
	R = ap
	S = d
	T = u
k:
	o = Q
	l = c
	p = 0
	q = R
	r = S
	s = T
	goto b
l:
	aD = 0
	o = aD
	l = c
	p = k
	q = aD
	r = d
	s = u
	goto b
E:
	a3 = m.G28
	if I != a3 {
		goto J
	}
	a4 = m.G28
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+44))
	a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = a6
m:
	if A != 0 {
		d = A
		goto j
	}
	J = 0
	Q = J
	R = J
	S = J
	T = 20
	goto k
J:
	a7 = m.G29
	if I == a7 {
		a8 = m.G29
		a9 = *(*int32)(unsafe.Add(a, uint32(a8)+44))
		ba = m.T0[a9].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		A = ba
		goto m
	}
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[149])))
	bd = m.Env.PyObject_Format(m, c, bc)
	a = m.M
	A = bd
	goto m
F:
	bh = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	k = bh
	goto G
K:
	bq = m.G1
	C = m.Env.PyObject_Repr(m, h)
	a = m.M
	if C != 0 {
		goto L
	}
	o = 0
	l = c
	p = h
	q = f
	r = d
	s = u
	goto b
H:
	bi = m.G1
	B = m.Env.PyObject_Repr(m, k)
	a = m.M
	if B == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[149])))
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bl = m.G27
	if bk == bl {
		f = B
		goto M
	}
	ak = Fn6240(m, B, bj)
	a = m.M
	if ak == 0 {
		goto l
	}
	f = ak
M:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bm = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[151])))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ao == 0 {
		goto N
	}
	bo = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	h = bo
O:
	if h != 0 {
		goto K
	}
	ap = f
	goto I
N:
	bp = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	h = bp
	goto O
L:
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[149])))
	bs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bt = m.G27
	if bs == bt {
		i = C
		goto o
	}
	aq = Fn6240(m, C, br)
	a = m.M
	if aq != 0 {
		i = aq
		goto o
	}
	o = 0
	l = c
	p = h
	q = f
	r = d
	s = u
	goto b
o:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	K = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = 25
	N = 31
	O = 2
	P = 7
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aw = Fn6238(m, b+64, 6, bx+by+bz+23, at<<(uint(L)%32)>>(uint(N)%32)+int32(uint32(at)>>(uint(O)%32))&P|(au<<(uint(L)%32)>>(uint(N)%32)+int32(uint32(au)>>(uint(O)%32))&P)|(av<<(uint(L)%32)>>(uint(N)%32)+int32(uint32(av)>>(uint(O)%32))&P))
	a = m.M
	if aw == 0 {
		Q = i
		R = f
		S = d
		T = u
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	D = c
	E = aw
	goto w
}
func Fn6243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, aK, b, aL, G, H, V, aM, aN, j, w, aO, aP, aQ, x, W int32
	var e, aR, X, aS, Y, aT, y, aU, aV, aW, Z, aa, aX, g, ab, ac int32
	var t, aY, ad, aZ, ae, a0, a1, c, z, af, ag, I, a2, ah, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, A, J, d, be, ai, bf, aj int32
	var bg, bh, k, u, bi, B, bj, bk, bl, ak, f, al, am, bm, an, bn int32
	var ao, bo, bp, h, ap, bq, C, br, bs, bt, aq, i, ar, as, K, bu int32
	var bv, bw, at, bx, by, bz, L, N, O, P, au, av, aw, ax, ay, az int32
	var aA, aB, aC, Q, R, S, T, aD, o, l, p, q, r, s, aE, D int32
	var E, aF, aG, n, F, aH, aI, aJ, v int32
	var bA int64
	_, _ = aQ, aW
	U = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aL = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == U {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 104833
	aU = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, y+104287, b)
	a = m.M
a:
	aJ = m.G1
	Fn6191(m, aJ+87041, 31, aJ+1413)
	a = m.M
	v = 0
c:
	m.G0 = b + 96
	return v
h:
	ab = 32
	ac = 0
	if g != 0 {
		goto v
	}
	t = 0
	o = t
	l = t
	p = t
	q = t
	r = t
	s = ab
b:
	Fn6178(m, p)
	a = m.M
	Fn6178(m, r)
	a = m.M
	Fn6178(m, q)
	a = m.M
	Fn6178(m, o)
	a = m.M
	aE = m.G1
	Fn6191(m, aE+87041, s, aE+1413)
	a = m.M
	if l == 0 {
		n = ac
		goto d
	}
	D = l
	E = ac
w:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		n = E
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aG
	if aG != 0 {
		n = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = E
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		v = n
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		v = n
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aI
	if aI != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = n
	goto c
x:
	aX = m.Env.PyObject_GetAttr(m, e, X)
	a = m.M
	g = aX
	goto h
y:
	if j == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	aR = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[147])))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if Y == 0 {
		goto x
	}
	aT = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, X)
	a = m.M
	g = aT
	goto h
f:
	if l2 != 1 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	e = x
	goto e
g:
	aM = m.G1
	aN = Fn6231(m, l3, l1+l2<<2, b+64, b+60, l2, G, aM+87816)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN < 0 {
		goto y
	}
	if l2 != 0 {
		e = j
		goto e
	}
	if j != 0 {
		e = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 104833
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+104287, b+32)
	a = m.M
	goto a
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto g
v:
	aY = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[148])))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if ae == 0 {
		goto B
	}
	a0 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	c = a0
C:
	if c != 0 {
		goto D
	}
	z = 0
	o = z
	l = z
	p = g
	q = z
	r = z
	s = ab
	goto b
B:
	a1 = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	c = a1
	goto C
D:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = m.G27
	if I != a2 {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		d = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
	d = c
j:
	be = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[155])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if aj == 0 {
		goto F
	}
	bg = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	k = bg
G:
	u = 33
	if k != 0 {
		goto H
	}
	ap = 0
I:
	Q = 0
	R = ap
	S = d
	T = u
k:
	o = Q
	l = c
	p = 0
	q = R
	r = S
	s = T
	goto b
l:
	aD = 0
	o = aD
	l = c
	p = k
	q = aD
	r = d
	s = u
	goto b
E:
	a3 = m.G28
	if I != a3 {
		goto J
	}
	a4 = m.G28
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+44))
	a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = a6
m:
	if A != 0 {
		d = A
		goto j
	}
	J = 0
	Q = J
	R = J
	S = J
	T = 33
	goto k
J:
	a7 = m.G29
	if I == a7 {
		a8 = m.G29
		a9 = *(*int32)(unsafe.Add(a, uint32(a8)+44))
		ba = m.T0[a9].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		A = ba
		goto m
	}
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[149])))
	bd = m.Env.PyObject_Format(m, c, bc)
	a = m.M
	A = bd
	goto m
F:
	bh = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	k = bh
	goto G
K:
	bq = m.G1
	C = m.Env.PyObject_Repr(m, h)
	a = m.M
	if C != 0 {
		goto L
	}
	o = 0
	l = c
	p = h
	q = f
	r = d
	s = u
	goto b
H:
	bi = m.G1
	B = m.Env.PyObject_Repr(m, k)
	a = m.M
	if B == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[149])))
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bl = m.G27
	if bk == bl {
		f = B
		goto M
	}
	ak = Fn6240(m, B, bj)
	a = m.M
	if ak == 0 {
		goto l
	}
	f = ak
M:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bm = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[156])))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ao == 0 {
		goto N
	}
	bo = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	h = bo
O:
	if h != 0 {
		goto K
	}
	ap = f
	goto I
N:
	bp = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	h = bp
	goto O
L:
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[149])))
	bs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bt = m.G27
	if bs == bt {
		i = C
		goto o
	}
	aq = Fn6240(m, C, br)
	a = m.M
	if aq != 0 {
		i = aq
		goto o
	}
	o = 0
	l = c
	p = h
	q = f
	r = d
	s = u
	goto b
o:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	K = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = 25
	N = 31
	O = 2
	P = 7
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aw = Fn6238(m, b+64, 6, bx+by+bz+16, at<<(uint(L)%32)>>(uint(N)%32)+int32(uint32(at)>>(uint(O)%32))&P|(au<<(uint(L)%32)>>(uint(N)%32)+int32(uint32(au)>>(uint(O)%32))&P)|(av<<(uint(L)%32)>>(uint(N)%32)+int32(uint32(av)>>(uint(O)%32))&P))
	a = m.M
	if aw == 0 {
		Q = i
		R = f
		S = d
		T = u
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	D = c
	E = aw
	goto w
}
func Fn6497(m *base.Module) int32 {
	a := m.M
	var U, b, u, c, h, V, W, X, Y, Z, aa, ab, ac, v, d, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, w, am, an, ao, ap, aq, ar, as int32
	var at, x, e, au, y, z, A, av, aw, B, ax, ay, az, aA, aB, C int32
	var j, aC, D, aD, aE, aF, aG, aH, E, n, aI, aJ, aK, aL, aM, aN int32
	var F, p, aO, aP, aQ, aR, aS, G, q, aT, aU, aV, aW, aX, H, o int32
	var aY, aZ, a0, a1, a2, a3, I, k, a4, a5, a6, a7, a8, a9, ba, J int32
	var f, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, K, i, bl, bm, bn int32
	var bo, bp, bq, br, bs, L, l, bt, bu, bv, bw, bx, by, bz, N, g int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, O, P, Q, s, R, t int32
	var S, T, r int32
	U = m.G0
	b = U - 128
	m.G0 = b
	u = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		r = u
		goto b
	}
	h = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	v = Fn6523(m, b+60, b+64, aa, ab, ac, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167]))) = v
	if v == 0 {
		goto a
	}
	d = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	x = Fn6523(m, b+56, b+64, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183]))) = x
	if x == 0 {
		goto a
	}
	e = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	C = Fn6523(m, b+52, b+64, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192]))) = C
	if C == 0 {
		goto a
	}
	j = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	D = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195])))
	E = Fn6523(m, b+48, b+64, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[196]))) = E
	if E == 0 {
		goto a
	}
	n = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[164])))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[193])))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
	F = Fn6523(m, b+44, b+64, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[201]))) = F
	if F == 0 {
		goto a
	}
	p = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[164])))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[203])))
	G = Fn6523(m, b+40, b+64, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204]))) = G
	if G == 0 {
		goto a
	}
	q = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[164])))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[186])))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[207])))
	H = Fn6523(m, b+36, b+64, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[208]))) = H
	if H == 0 {
		goto a
	}
	o = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[164])))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[189])))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	I = Fn6523(m, b+32, b+64, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[212]))) = I
	if I == 0 {
		goto a
	}
	k = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[214])))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[215])))
	J = Fn6523(m, b+28, b+64, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[216]))) = J
	if J == 0 {
		goto a
	}
	f = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	K = Fn6523(m, b+24, b+64, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219]))) = K
	if K == 0 {
		goto a
	}
	i = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222])))
	L = Fn6523(m, b+20, b+64, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[223]))) = L
	if L == 0 {
		goto a
	}
	l = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[221])))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[226])))
	N = Fn6523(m, b+16, b+64, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[227]))) = N
	if N == 0 {
		goto a
	}
	g = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[233])))
	O = Fn6523(m, b+12, b+64, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234]))) = O
	if O == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		r = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	s = 0
	if Q == s {
		T = s
		goto c
	}
	r = s
b:
	m.G0 = b + 128
	return r
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = T
	goto b
a:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		r = u
		goto b
	}
	t = -1
	S = R + t
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		r = t
		goto b
	}
	T = t
	goto c
}
func Fn6613(m *base.Module, l0 int32) {
	a := m.M
	var aP, aQ, aR, aS, aT, aU, aV, b, G, H, c, I, J, d, K, L int32
	var e, N, O, f, P, Q, g, R, S, h, T, U, i, V, W, j int32
	var X, Y, k, Z, aa, l, ab, ac, n, ad, ae, o, af, ag, p, ah int32
	var ai, q, aj, ak, r, al, am, s, an, ao, t, ap, aq, u, ar, as int32
	var v, at, au, w, av, aw, x, ax, ay, y, az, aA, z, aB, aC, A int32
	var aD, aE, B, aF, aG, C, aH, aI, D, aJ, aK, E, aL, aM, aW, aN int32
	var F, aX, aO, aY int32
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+196))
	if aQ == 0 {
		goto a
	}
	aR = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aR != 0 {
		goto a
	}
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	if aU != aS+3537 {
		goto a
	}
	aV = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aV != 0 {
		goto E
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto z
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto C
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	if aK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aL {
		goto D
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aM
	if aM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	aW = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[235])))
	if 7 < F {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if aX != 128 {
		goto F
	}
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[235]))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(aO+931060+F<<2+1028))) = l0
	return
E:
	return
F:
	aY = *(*int32)(unsafe.Add(a, uint32(aN)+160))
	m.T0[aY].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto E
}
func Fn7173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, w, aP, x, y, K, z, L, A, N, B, O, aQ, aR, P int32
	var aS, Q, aT, R, i, S, aU, T, aV, U, j, aW, C, aX, D, k int32
	var V, W, l, X, E, F, G, Y, H, Z, aY, aa, aZ, ab, I, a0 int32
	var ac, a1, ad, g, a2, ae, af, a3, a4, a5, d, e, a6, ag, ah, c int32
	var a7, ai, a8, a9, aj, ak, ba, al, bb, am, bc, bd, an, be, ao, bf int32
	var ap, bg, bh, aq, ar, as, at, J, au, f, n, av, aw, o, ax, ay int32
	var p, az, aA, q, aB, aC, aD, r, bi, bj, bk, s, aE, aF, t, aG int32
	var aH, u, aI, aJ, v, aK, aL, aM, h int32
	var aN, bl, bm int64
	_, _, _ = a2, a5, bk
	aO = m.G0
	b = aO - 112
	m.G0 = b
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	w = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	bl = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21920
	a2 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	ae = g + 5130
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 2 {
		goto y
	}
	af = 4
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	a3 = m.G12
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, g+104287, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aM = m.G1
	Fn7064(m, aM+78848, 139, aM+1233)
	a = m.M
	h = 0
c:
	m.G0 = b + 112
	return h
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21920
	bi = m.G12
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, r+104287, b+32)
	a = m.M
	goto d
a:
	a6 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[239])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if ai == 0 {
		goto A
	}
	a8 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, ah)
	a = m.M
	aj = a8
B:
	ak = 0
	if ak <= aj {
		goto C
	}
	J = 145
q:
	au = m.G1
	Fn7064(m, au+78848, J, au+1233)
	a = m.M
	f = ak
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		h = f
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		h = f
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = f
	goto c
k:
	D = 0
	switch l2 + -2 {
	case 0:
		E = D
		F = D
		goto s
	case 1:
		W = D
		goto t
	case 2:
		goto D
	default:
		goto v
	}
l:
	aQ = m.G1
	aR = Fn7174(m, l3, l1+l2<<2, b+64, b+96, l2, x, aQ+80351)
	a = m.M
	if aR < 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P != 0 {
		i = P
		goto E
	}
	aS = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Q {
		goto F
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q + 1
F:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	i = R
E:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S != 0 {
		j = S
		goto G
	}
	aU = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < T {
		goto H
	}
	aV = m.G10
	*(*int32)(unsafe.Add(a, uint32(aV))) = T + 1
H:
	U = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	j = U
G:
	if 1 < uint32(l2) {
		d = j
		e = i
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aW == 0 {
		aD = l2
		goto p
	}
	C = l2 + 1
	if C == 2 {
		d = j
		e = i
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aX == 0 {
		aD = C
		goto p
	}
	d = j
	e = i
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto n
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto o
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if F != 0 {
		I = F
		goto O
	}
	aY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aa {
		goto P
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aa + 1
P:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	I = ab
O:
	if E != 0 {
		d = E
		e = I
		goto a
	}
	a0 = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ac {
		goto Q
	}
	a1 = m.G10
	*(*int32)(unsafe.Add(a, uint32(a1))) = ac + 1
Q:
	ad = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	d = ad
	e = I
	goto a
t:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	E = W
	F = l
	goto s
D:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	W = k
	goto t
w:
	ae = g + 5883
	goto x
y:
	af = 2
	goto z
A:
	a9 = m.Env.PyObject_SetAttr(m, c, ag, ah)
	a = m.M
	aj = a9
	goto B
C:
	ba = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[240])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if am == 0 {
		goto T
	}
	bc = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, e)
	a = m.M
	an = bc
U:
	if 0 <= an {
		goto V
	}
	J = 146
	goto q
T:
	bd = m.Env.PyObject_SetAttr(m, c, al, e)
	a = m.M
	an = bd
	goto U
V:
	be = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[241])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if ap == 0 {
		goto W
	}
	bg = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, d)
	a = m.M
	aq = bg
X:
	if 0 <= aq {
		goto Y
	}
	J = 147
	goto q
W:
	bh = m.Env.PyObject_SetAttr(m, c, ao, d)
	a = m.M
	aq = bh
	goto X
Y:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		f = ar
		goto r
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	f = at
	goto r
}
func Fn7204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aH, b, L, n, N, w, O, x, P, y, Q, aI, aJ, z, R int32
	var A, S, B, T, o, aK, aL, aM, aN, aO, U, V, C, D, aP, E int32
	var F, g, h, aQ, aR, aS, aT, W, X, aU, G, aV, i, Y, Z, aW int32
	var aX, aY, aa, d, aZ, a0, H, I, ab, ac, ad, ae, e, c, af, ag int32
	var J, a1, a2, f, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, j, p, au, av, q, aw, ax, r, ay, az, k, s, a3, a4, a5 int32
	var t, aA, aB, u, aC, aD, v, aE, aF, aG, l int32
	var a6, a7 int64
	_, _ = aM, a5
	K = 0
	aH = m.G0
	b = aH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	if l3 == K {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto m
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 54919
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	aK = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, o+104287, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aG = m.G1
	Fn7064(m, aG+54869, 258, aG+1233)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 54919
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	a3 = m.G12
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, s+104287, b+32)
	a = m.M
	goto c
x:
	k = h + 2
	goto b
y:
	k = h + 3
	goto b
z:
	k = l2 + D
	goto b
f:
	X = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[244])))
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[245])))
	aV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aU, G, aV)
	a = m.M
	if i == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = i
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	d = i
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = m.G21
	if aZ == a0 {
		goto B
	}
	e = d
	c = 0
	af = b + 68
	ag = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	J = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	f = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[248])))
	if f == 0 {
		goto D
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
E:
	ai = m.Env.PyObject_Vectorcall(m, e, af, ag, f)
	a = m.M
	if c == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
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
	if ai == 0 {
		goto a
	}
	j = ai
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		l = j
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		l = j
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = j
	goto e
s:
	U = 3
	V = l2 & U
	if V == U {
		F = l2
		goto G
	}
	C = b + 80 + l2<<2
	D = 0
H:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP == 0 {
		goto z
	}
	E = D + 1
	if V^E != 3 {
		C = C + 4
		D = E
		goto H
	}
	F = l2 + E
G:
	if uint32(l2) < 3 {
		goto f
	}
	g = b + 80 + F<<2
	h = F
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aQ == 0 {
		k = h
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aR != 0 {
		goto J
	}
	k = h + 1
	goto b
u:
	aN = m.G1
	aO = Fn7174(m, l3, N, b+64, b+80, l2, n, aN+54919)
	a = m.M
	if aO < 0 {
		goto c
	}
	goto s
m:
	if l2 != 3 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto f
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	aI = m.G1
	aJ = Fn7174(m, l3, N, b+64, b+80, l2, n, aI+54919)
	a = m.M
	if aJ < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto n
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto o
J:
	aS = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aS == 0 {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aT == 0 {
		goto y
	}
	W = h + 4
	if W != 3 {
		g = g + 16
		h = W
		goto I
	}
	goto f
a:
	at = m.G1
	Fn7064(m, at+54869, 259, at+1233)
	a = m.M
	j = 0
	goto F
A:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto Q
	}
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, Z, aX)
	a = m.M
	if aY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	aa = Fn7108(m, G)
	a = m.M
	if aa == 0 {
		goto a
	}
	d = aa
	goto p
B:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
R:
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
S:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto t
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	e = H
	c = I
	af = b + 64
	ag = 2
	goto C
D:
	if c == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn8071(m *base.Module) int32 {
	a := m.M
	var as, b, y, at, z, A, au, B, i, av, aw, C, D, ax, E, c int32
	var ay, az, aA, aB, aC, aD, aE, aF, F, j, aG, aH, G, d, aI, aJ int32
	var aK, aL, H, e, aM, aN, aO, aP, I, J, aQ, K, k, aR, aS, L int32
	var l, aT, aU, N, n, aV, O, o, aW, aX, P, Q, aY, R, S, aZ int32
	var T, p, a0, a1, U, V, a2, W, X, a3, Y, q, a4, a5, Z, aa int32
	var a6, ab, ac, r, a7, a8, ad, g, ae, a9, af, ba, bb, ag, s, t int32
	var h, bc, bd, be, ah, u, bf, v, bg, bh, ai, w, aj, bi, ak, al int32
	var am, bj, an, ao, bk, ap, f, x, bl, bm, aq, ar int32
	var bn int64
	as = m.G0
	b = as - 48
	m.G0 = b
	y = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[250]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[252]))) = B
	if B == 0 {
		goto a
	}
	i = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[255]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[257]))) = E
	if E == 0 {
		goto a
	}
	c = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF
	F = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266]))) = F
	if F == 0 {
		goto a
	}
	j = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[269]))) = G
	if G == 0 {
		goto a
	}
	d = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	H = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274]))) = H
	if H == 0 {
		goto a
	}
	e = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	I = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[279]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[281]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[284]))) = L
	if L == 0 {
		goto a
	}
	l = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[287]))) = N
	if N == 0 {
		goto a
	}
	n = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	bn = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	O = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[290]))) = O
	if O == 0 {
		goto a
	}
	o = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[293]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[295]))) = R
	if R == 0 {
		goto a
	}
	S = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	T = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[296]))) = T
	if T == 0 {
		goto a
	}
	p = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[297]))) = U
	if U == 0 {
		goto a
	}
	V = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	W = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[299]))) = W
	if W == 0 {
		goto a
	}
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	Y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[301]))) = Y
	if Y == 0 {
		goto a
	}
	q = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[304]))) = Z
	if Z == 0 {
		goto a
	}
	aa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[303])))
	ab = m.G5
	ac = m.Env.PySlice_New(m, a6, ab, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[305]))) = ac
	if ac == 0 {
		goto a
	}
	r = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	ad = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[307]))) = ad
	if ad == 0 {
		goto a
	}
	g = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	ae = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	af = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[309]))) = af
	if af == 0 {
		goto a
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = m.G1
	ag = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[310]))) = ag
	if ag == 0 {
		goto a
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	t = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	h = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be
	ah = m.Env.PyTuple_FromArray(m, b, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[314]))) = ah
	if ah == 0 {
		goto a
	}
	u = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	v = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	ai = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[315]))) = ai
	if ai == 0 {
		goto a
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	aj = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	ak = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[316]))) = ak
	if ak == 0 {
		goto a
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	am = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	an = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[318]))) = an
	if an == 0 {
		goto a
	}
	ao = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	ap = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[320]))) = ap
	if ap == 0 {
		goto a
	}
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	x = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	aq = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[322]))) = aq
	if aq != 0 {
		ar = 0
		goto b
	}
a:
	ar = -1
b:
	m.G0 = b + 48
	return ar
}
func Fn8685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8491(m, l0)
	a = m.M
	goto i
a:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bw == 0 {
		goto c
	}
	aJ = m.G1
	Fn8688(m)
	a = m.M
	Fn8478(m, aJ+34857, c, aJ+2303)
	a = m.M
	goto c
w:
	Fn8501(m, l0+16)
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
	aX = m.G21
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
	U = Fn8476(m, l, R, S, T)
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
	c = 59
	goto a
u:
	if l2 != 0 {
		goto d
	}
	c = 65
	goto a
t:
	aN = m.G5
	if l2 == aN {
		goto A
	}
	H = 58
	if l2 == 0 {
		c = H
		goto a
	}
	aO = m.G1
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+57674)
	a = m.M
	c = H
	goto a
A:
	I = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[323])))
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[324])))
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
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, K, aU)
	a = m.M
	if aV != 0 {
		goto C
	}
	c = 59
	goto a
k:
	L = Fn8485(m, u)
	a = m.M
	if L != 0 {
		f = L
		goto e
	}
	c = 59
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
	t = 61
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		c = t
		goto a
	}
	Z = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[325])))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[326])))
	a3 = m.Env.PyDict_SetItem(m, d, a1, a2)
	a = m.M
	if a3 < 0 {
		goto b
	}
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[327])))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[328])))
	a6 = m.Env.PyDict_SetItem(m, d, a4, a5)
	a = m.M
	if a6 < 0 {
		goto b
	}
	ab = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[329])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[330])))
	a9 = m.Env.PyDict_SetItem(m, d, a7, a8)
	a = m.M
	if a9 < 0 {
		goto b
	}
	ac = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[331])))
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[332])))
	bc = m.Env.PyDict_SetItem(m, d, ba, bb)
	a = m.M
	if bc < 0 {
		goto b
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[333])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[334])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[323])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[335])))
	x = Fn8472(m, n+813536, 8, bd, e, be, bf, bg)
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
	bh = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[323])))
	y = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[336])))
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
	bn = m.G21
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
	h = Fn8476(m, q, an, ao, ap)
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
	B = 65
	if h == 0 {
		c = B
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = m.G21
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
	s = Fn8476(m, r, ay, az, 0)
	a = m.M
	Fn8439(m, E)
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
	aC = Fn8687(m, l0, s, b+28)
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
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, af, bk)
	a = m.M
	if bl != 0 {
		goto K
	}
	c = 65
	goto a
q:
	ag = Fn8485(m, y)
	a = m.M
	if ag != 0 {
		g = ag
		goto m
	}
	c = 65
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
func Fn9826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aF, b, aG, x, y, D, aH, aI, g, q, aJ, aK, aL, r, E int32
	var c, aM, F, aN, G, aO, s, aP, aQ, aR, H, I, aS, e, J, K int32
	var aT, aU, t, L, N, O, P, aV, aW, aX, aY, Q, R, S, T, aZ int32
	var z, a0, l, U, V, a1, a2, a3, W, f, a4, X, a5, Y, a6, a7 int32
	var d, u, Z, a8, aa, a9, ab, ba, bb, j, bc, bd, A, B, ac, ad int32
	var ae, af, k, n, ag, ah, be, bf, v, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, h, az, o, aA, aB, i int32
	var w, aC, aD, aE, p int32
	var bg int64
	_, _ = aL, aR
	C = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	aG = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == C {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 94104
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104833
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+104287, b)
	a = m.M
a:
	aE = m.G1
	Fn9652(m, aE+93970, 534, aE+2501)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
k:
	if e == 0 {
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
z:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483647), K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if t != 0 {
		goto A
	}
	h = 536
b:
	az = m.G1
	Fn9652(m, az+93970, h, az+2501)
	a = m.M
	o = 0
m:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		i = o
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		i = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = o
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = i
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		p = i
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		p = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = i
	goto c
B:
	aS = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	e = aS
	goto k
C:
	if g == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	aM = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[338])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if G == 0 {
		goto B
	}
	aO = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	e = aO
	goto k
i:
	if l2 != 1 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	c = r
	goto f
j:
	aH = m.G1
	aI = Fn9778(m, l3, l1+l2<<2, b+64, b+60, l2, x, aH+94104)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI < 0 {
		goto C
	}
	if l2 != 0 {
		c = g
		goto f
	}
	if g != 0 {
		c = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 94104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104833
	aJ = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+104287, b+32)
	a = m.M
	goto a
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto j
n:
	if S != 0 {
		goto g
	}
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[340])))
	z = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[341])))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, z, a0)
	a = m.M
	if l == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		f = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
	f = l
o:
	a4 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[342])))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Y == 0 {
		goto G
	}
	a6 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	d = a6
H:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto I
	}
	if 1073741823 < u {
		goto p
	}
	Z = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	a8 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[343])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ab == 0 {
		goto J
	}
	ba = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	j = ba
K:
	if j == 0 {
		goto L
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G21
	if bc == bd {
		goto M
	}
	k = 0
	n = d
	ag = b + 68
	ah = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	be = m.G79
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	v = Fn9646(m, n, ag, ah)
	a = m.M
	if k == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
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
	if v == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		o = aq
		goto m
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	o = as
	goto m
y:
	R = m.G1
	Fn9652(m, R+93970, 535, R+2501)
	a = m.M
	i = 0
	goto e
A:
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		goto s
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = P
	if P != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	aV = m.G9
	if e == aV {
		goto t
	}
	aW = m.G10
	if e == aW {
		goto t
	}
	aX = m.G5
	if e != aX {
		goto O
	}
t:
	aY = m.G9
	S = base.B2i32(e == aY)
	goto n
O:
	Q = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= Q {
		S = Q
		goto n
	}
	h = 537
	goto b
d:
	h = 538
	goto b
u:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto d
L:
	av = 538
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		h = av
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		h = av
		goto b
	}
	ay = d
	goto u
I:
	at = 538
	if 1073741823 < u {
		h = at
		goto b
	}
	au = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au == 0 {
		ay = f
		goto u
	}
	h = at
	goto b
F:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto P
	}
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, V, a2)
	a = m.M
	if a3 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn9665(m, z)
	a = m.M
	if W == 0 {
		goto d
	}
	f = W
	goto o
G:
	a7 = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	d = a7
	goto H
J:
	bb = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	j = bb
	goto K
M:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
R:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	k = B
	n = A
	ag = b + 64
	ah = 3
	goto N
}
func Fn9829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aP, b, aQ, F, G, Q, aR, aS, o, w, aT, aU, aV, x, R int32
	var p, aW, S, aX, T, aY, y, aZ, a0, a1, U, V, a2, k, W, H int32
	var X, a3, a4, Y, a5, a6, a7, e, Z, aa, ab, a8, ac, I, a9, ad int32
	var ba, bb, d, n, ae, J, bc, af, ag, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, z, bo, K, A, ah, c, bp, B, bq, br, bs, ai int32
	var f, C, bt, bu, bv, aj, bw, bx, ak, al, am, an, ao, ap, aq, ar int32
	var L, by, l, D, as, at, bz, au, av, aw, q, N, r, s, O, ax int32
	var bA, ay, az, aA, bB, aB, aC, aD, aE, aF, aG, bC, bD, bE, aH, aI int32
	var g, h, i, j, aJ, t, u, aK, aL, E, aM, aN, aO, v int32
	var bF int64
	_, _ = aV, a1
	P = 0
	aP = m.G0
	b = aP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aQ = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	if l3 == P {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 104833
	aZ = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+104287, b)
	a = m.M
b:
	aO = m.G1
	Fn9652(m, aO+86789, 560, aO+2501)
	a = m.M
	v = 0
c:
	m.G0 = b + 96
	return v
j:
	W = 561
	if k != 0 {
		goto u
	}
	H = 0
	g = H
	h = W
	i = H
	j = H
a:
	Fn9627(m, g)
	a = m.M
	Fn9627(m, i)
	a = m.M
	aJ = m.G1
	Fn9652(m, aJ+86789, h, aJ+2501)
	a = m.M
	t = 0
	u = j
v:
	if u == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		v = t
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aM {
		v = t
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aN
	if aN != 0 {
		v = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = t
	goto c
w:
	a2 = m.Env.PyObject_GetAttr(m, p, S)
	a = m.M
	k = a2
	goto j
x:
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
e:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[344])))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto w
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, p, S)
	a = m.M
	k = aY
	goto j
h:
	if l2 != 1 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	p = x
	goto e
i:
	aR = m.G1
	aS = Fn9778(m, l3, l1+l2<<2, b+64, b+60, l2, F, aR+87816)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS < 0 {
		goto x
	}
	if l2 != 0 {
		p = o
		goto e
	}
	if o != 0 {
		p = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 104833
	aT = m.G12
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+104287, b+32)
	a = m.M
	goto b
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto i
u:
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = m.G11
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[345])))
	if X == a3 {
		goto A
	}
	a5 = m.G33
	if X != a5 {
		goto B
	}
A:
	a6 = Fn9830(m, k, Y)
	a = m.M
	e = a6
C:
	if e != 0 {
		goto D
	}
	Z = 0
	g = k
	h = W
	i = Z
	j = Z
	goto a
B:
	a7 = m.Env.PyObject_GetItem(m, k, Y)
	a = m.M
	e = a7
	goto C
D:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	a8 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[346])))
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ad == 0 {
		goto E
	}
	ba = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, I, ac)
	a = m.M
	d = ba
F:
	n = 562
	if d != 0 {
		goto G
	}
	ae = 0
	g = ae
	h = n
	i = ae
	j = e
	goto a
E:
	bb = m.Env.PyObject_GetAttr(m, I, ac)
	a = m.M
	d = bb
	goto F
G:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = m.G27
	if J != bc {
		goto H
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af <= 1073741823 {
		goto I
	}
	c = d
f:
	bp = m.G1
	B = m.Env.PyObject_Repr(m, e)
	a = m.M
	if B != 0 {
		goto J
	}
	g = c
	h = n
	i = 0
	j = e
	goto a
l:
	if 1073741823 < K {
		c = A
		goto f
	}
	ah = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		c = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = A
	goto f
H:
	bd = m.G28
	if J != bd {
		goto K
	}
	be = m.G28
	bf = *(*int32)(unsafe.Add(a, uint32(be)+44))
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = bg
m:
	if z != 0 {
		goto L
	}
	g = 0
	h = n
	i = d
	j = e
	goto a
I:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	K = ag
	A = d
	goto l
K:
	bh = m.G29
	if J == bh {
		bi = m.G29
		bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
		bk = m.T0[bj].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		z = bk
		goto m
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[347])))
	bn = m.Env.PyObject_Format(m, d, bm)
	a = m.M
	z = bn
	goto m
L:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	K = bo
	A = z
	goto l
J:
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[347])))
	br = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bs = m.G27
	if br == bs {
		f = B
		goto n
	}
	ai = Fn9828(m, B, bq)
	a = m.M
	if ai != 0 {
		f = ai
		goto n
	}
	g = c
	h = n
	i = 0
	j = e
	goto a
n:
	C = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = bw + bx + 8
	al = 25
	am = 31
	an = 2
	ao = 7
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = aj<<(uint(al)%32)>>(uint(am)%32) + int32(uint32(aj)>>(uint(an)%32))&ao | (ap<<(uint(al)%32)>>(uint(am)%32) + int32(uint32(ap)>>(uint(an)%32))&ao)
	ar = 4
	if aq < ar {
		goto M
	}
	L = ar
N:
	by = *(*int32)(unsafe.Add(a, uint32(C+522160+L<<2)))
	l = m.Env.PyUnicode_New(m, ak, by)
	a = m.M
	if l == 0 {
		g = c
		h = n
		i = f
		j = e
		goto a
	}
	D = L >> 1
	as = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if as&32 == 0 {
		goto O
	}
	if as&64 != 0 {
		goto P
	}
	at = 28
Q:
	au = l + at
R:
	av = int32(base.Ui32(int32(2147483647)) >> (uint(D) % 32))
	if av < ak {
		goto o
	}
	aw = 0
	q = aw
	N = aw
S:
	r = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s == 0 {
		aB = q
		goto T
	}
	if av-s < q {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if O&32 == 0 {
		goto U
	}
	if O&64 != 0 {
		goto V
	}
	ax = 28
W:
	ay = r + ax
X:
	if int32(uint32(O)>>2)&7 != int32(1)<<(uint(D)%32) {
		goto Y
	}
	az = s << (uint(D) % 32)
	if az == 0 {
		goto g
	}
	base.MemoryCopy(m, int32(int64(au)+int64(q<<(uint(D)%32))), ay, az)
g:
	aB = s + q
T:
	aC = N + 4
	if aC != 20 {
		q = aB
		N = aC
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	t = l
	u = e
	goto v
M:
	L = aq
	goto N
O:
	bz = *(*int32)(unsafe.Add(a, uint32(l)+28))
	au = bz
	goto R
P:
	at = 20
	goto Q
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		g = c
		h = n
		i = f
		j = e
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		g = c
		h = n
		i = f
		j = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = c
	h = n
	i = f
	j = e
	goto a
o:
	bC = m.G1
	bD = m.G30
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+47128)
	a = m.M
	goto r
U:
	bA = *(*int32)(unsafe.Add(a, uint32(r)+28))
	ay = bA
	goto X
V:
	ax = 20
	goto W
Y:
	aA = 0
	bB = m.Env.PyUnicode_CopyCharacters(m, l, q, r, aA, s)
	a = m.M
	if bB < aA {
		goto r
	}
	goto g
	goto g
}
func Fn9877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, F, aM, w, x, G, y, H, aN, aO, I, aP, J, aQ, K int32
	var z, aR, l, aS, aT, aU, n, L, N, o, O, A, B, P, aV, Q int32
	var aW, aX, aY, R, C, aZ, S, h, a0, T, U, V, a1, a2, a3, p int32
	var W, X, Y, j, a4, c, a5, q, a6, Z, aa, ab, ac, a7, a8, ad int32
	var a9, ba, g, r, ae, s, af, ag, ah, bb, bc, t, ai, aj, ak, al int32
	var bd, am, be, an, bf, bg, d, ao, ap, bh, bi, aq, ar, D, as, at int32
	var au, av, aw, ax, bj, e, ay, az, aA, bk, bl, aB, aC, E, aD, aE int32
	var aF, f, aG, i, u, aH, aI, v, aJ, aK, k int32
	var bm int64
	_, _, _ = aU, a0, a3
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	bm = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 53048
	a0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	T = h + 5130
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto y
	}
	U = 2
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto A
	}
	V = h + 21920
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	a1 = m.G12
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, h+104287, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	Y = m.G1
	Fn9652(m, Y+53018, 908, Y+2501)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		k = i
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		k = i
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		k = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = i
	goto c
a:
	aG = m.G1
	Fn9652(m, aG+53018, f, aG+2501)
	a = m.M
	i = 0
	goto g
o:
	ay = 910
	if e == 0 {
		f = ay
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
C:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	aB = m.Env.PyObject_VectorcallMethod(m, bl, b+56, int32(-2147483647), aA)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto i
	}
	E = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		aE = E
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD
D:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if aB != 0 {
		i = aB
		goto g
	}
	f = ay
	goto a
p:
	bj = m.Env.PyObject_GetAttr(m, aw, ax)
	a = m.M
	e = bj
	goto o
E:
	a8 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[353])))
	if q == 0 {
		goto F
	}
	a9 = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	g = a9
G:
	r = 912
	if g == 0 {
		f = r
		goto a
	}
	ae = Fn9847(m, j, g)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if ae < 0 {
		goto H
	}
	if 1073741823 < s {
		goto q
	}
	af = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if ae == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
I:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	t = m.Env.PyObject_VectorcallMethod(m, bc, b+56, int32(-2147483647), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if t != 0 {
		goto J
	}
	f = 913
	goto a
s:
	a7 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, ab, ac)
	a = m.M
	e = a7
	goto o
j:
	a4 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if j != a4 {
		goto E
	}
	a6 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[356])))
	if q == 0 {
		aw = c
		ax = Z
		goto p
	}
	aa = q
	ab = c
	ac = Z
	goto s
l:
	switch l2 + -1 {
	case 0:
		A = 0
		goto t
	case 1:
		goto K
	default:
		goto v
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
m:
	aN = m.G1
	aO = Fn9778(m, l3, l1+l2<<2, b+56, b+72, l2, w, aN+53048)
	a = m.M
	if aO < 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I != 0 {
		z = I
		goto L
	}
	aP = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < J {
		goto M
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = J + 1
M:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	z = K
L:
	if l2 != 0 {
		j = z
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aR != 0 {
		j = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 53048
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	aS = m.G12
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, l+104287, b+32)
	a = m.M
	goto e
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto m
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto n
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if A != 0 {
		j = A
		goto j
	}
	aV = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < Q {
		goto Q
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = Q + 1
Q:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	aY = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[356])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if S != 0 {
		aa = S
		ab = C
		ac = R
		goto s
	}
	aw = C
	ax = R
	goto p
K:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	A = o
	goto t
w:
	T = h + 5883
	goto x
y:
	U = 1
	goto z
A:
	V = h + 104833
	goto B
F:
	ba = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	g = ba
	goto G
H:
	if 1073741823 < s {
		f = r
		goto a
	}
	av = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		f = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = r
	goto a
d:
	bd = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[356])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if an == 0 {
		goto S
	}
	bf = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	d = bf
T:
	ao = 914
	if d == 0 {
		f = ao
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aq = m.Env.PyObject_VectorcallMethod(m, bi, b+56, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto k
	}
	D = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		at = D
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto k
	}
	at = as
V:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if aq == 0 {
		f = ao
		goto a
	}
	i = aq
	goto g
J:
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
S:
	bg = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	d = bg
	goto T
}
func Fn9899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, x, aL, k, J, y, K, z, L, A, N, B, O, aM, aN int32
	var C, P, D, Q, E, R, F, S, l, aO, aP, aQ, aR, aS, T, U int32
	var G, V, H, aT, W, X, I, e, f, aU, aV, aW, aX, Y, Z, aY int32
	var aa, d, aZ, ab, a0, a1, c, n, a2, a3, a4, a5, ac, ad, ae, af int32
	var ag, ah, a6, a7, o, ai, aj, ak, al, am, an, ao, ap, aq, h, ar int32
	var g, as, at, p, au, av, q, aw, ax, r, ay, az, i, s, a8, a9 int32
	var ba, t, aA, aB, u, aC, aD, v, aE, aF, w, aG, aH, aI, j int32
	var aJ, bb, bc int64
	_, _ = aQ, ba
	aK = m.G0
	b = aK - 112
	m.G0 = b
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	x = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	bb = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto m
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 74606
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, l+104287, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	aI = m.G1
	Fn9652(m, aI+74311, 1049, aI+2501)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 74606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	a8 = m.G12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+104287, b+32)
	a = m.M
	goto b
z:
	i = f + 2
	goto a
A:
	i = f + 3
	goto a
e:
	aY = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[360])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if ab == 0 {
		goto B
	}
	a0 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	c = a0
C:
	n = 1050
	if c == 0 {
		h = n
		goto f
	}
	a2 = m.G9
	if c == a2 {
		goto q
	}
	a3 = m.G10
	if c == a3 {
		goto q
	}
	a4 = m.G5
	if c != a4 {
		goto D
	}
q:
	a5 = m.G9
	ad = base.B2i32(c == a5)
E:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if ad == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag + 1
F:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	o = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483647), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if o != 0 {
		goto G
	}
	h = 1051
f:
	ar = m.G1
	Fn9652(m, ar+74311, h, ar+2501)
	a = m.M
	g = 0
t:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		j = g
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		j = g
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = g
	goto d
v:
	T = 0
	U = (T - l2) & 3
	if U == T {
		I = l2
		goto H
	}
	G = b + 96 + l2<<2
	V = U
	H = l2
I:
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if aT == 0 {
		i = H
		goto a
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		G = G + 4
		V = X
		H = W
		goto I
	}
	I = W
H:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + I<<2
	f = I
J:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if aU == 0 {
		i = f
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aV != 0 {
		goto K
	}
	i = f + 1
	goto a
w:
	aR = m.G1
	aS = Fn9778(m, l3, J, b+64, b+96, l2, k, aR+74606)
	a = m.M
	if aS < 0 {
		goto b
	}
	goto v
m:
	if l2 != 4 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto e
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	aM = m.G1
	aN = Fn9778(m, l3, J, b+64, b+96, l2, k, aM+74606)
	a = m.M
	if aN < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto v
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto n
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto o
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto p
K:
	aW = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aW == 0 {
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aX == 0 {
		goto A
	}
	Y = 4
	Z = f + Y
	if Z != Y {
		e = e + 16
		f = Z
		goto J
	}
	goto e
B:
	a1 = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	c = a1
	goto C
T:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		h = n
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		h = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = n
	goto f
D:
	ac = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ac < 0 {
		goto T
	}
	ad = ac
	goto E
g:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		g = am
		goto t
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	g = ao
	goto t
G:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto g
}
func Fn10258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aN, b, aO, B, C, N, D, aP, aQ, h, u, aR, aS, aT, v int32
	var O, e, P, aU, E, aV, n, Q, w, aW, aX, aY, R, S, T, aZ int32
	var a0, a1, U, c, V, a2, F, a3, o, W, X, a4, a5, a6, Y, d int32
	var a7, a8, G, H, Z, aa, ab, ac, k, p, ad, ae, af, q, ag, ah int32
	var ai, aj, a9, ba, r, s, ak, al, I, J, am, an, i, f, x, y int32
	var g, ao, ap, aq, ar, as, at, K, bb, au, bc, av, bd, be, aw, z int32
	var ax, bf, ay, bg, az, bh, bi, bj, bk, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, j, aJ, l, A, aK, aL, aM, t int32
	var bl int64
	_, _ = aT, aY
	L = 0
	aN = m.G0
	b = aN - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	aO = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == L {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 104833
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, w+104287, b)
	a = m.M
b:
	aM = m.G1
	Fn10080(m, aM+74953, 597, aM+2360)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == 0 {
		t = l
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		t = l
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		t = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = l
	goto c
a:
	aJ = m.G1
	Fn10080(m, aJ+74953, j, aJ+2360)
	a = m.M
	l = 0
	goto d
e:
	j = 598
	goto a
f:
	V = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[362])))
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[364])))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a2, F, a3)
	a = m.M
	if o == 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		d = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
	d = o
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G21
	if a7 == a8 {
		goto x
	}
	k = 0
	p = d
	ad = b + 60
	ae = -2147483648
y:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	q = Fn10092(m, p, ad, ae)
	a = m.M
	if k == af {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if q == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G21
	if a9 == ba {
		goto z
	}
	i = c
	f = 0
	x = b + 60
	y = -2147483647
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	g = Fn10092(m, i, x, y)
	a = m.M
	if f == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	K = 598
	if g == 0 {
		j = K
		goto a
	}
	bb = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[365])))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bc)+76))
	if av == 0 {
		goto A
	}
	bd = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, e, au, g)
	a = m.M
	aw = bd
B:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw < 0 {
		goto C
	}
	if 1073741823 < z {
		goto r
	}
	ax = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	bf = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[366])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bg)+76))
	if az == 0 {
		goto D
	}
	bh = m.G10
	bi = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, e, ay, bh)
	a = m.M
	aA = bi
E:
	if 0 <= aA {
		goto F
	}
	j = 599
	goto a
G:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto H
	}
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, T, a0)
	a = m.M
	if a1 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	U = Fn10099(m, E)
	a = m.M
	if U == 0 {
		goto e
	}
	c = U
	goto f
I:
	if h == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
k:
	P = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[362])))
	E = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[363])))
	aV = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aU, E, aV)
	a = m.M
	if n == 0 {
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		c = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
	c = n
	goto f
l:
	if l2 != 1 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	e = v
	goto k
m:
	D = 0
	aP = m.G1
	aQ = Fn10172(m, l3, l1+l2<<2, b+56, D, b+52, l2, B, aP+80351, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aQ < D {
		goto I
	}
	if l2 != 0 {
		e = h
		goto k
	}
	if h != 0 {
		e = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 104833
	aR = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+104287, b+32)
	a = m.M
	goto b
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto m
s:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto e
h:
	aF = 598
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		j = aF
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		j = aF
		goto a
	}
	aI = c
	goto s
w:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto L
	}
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, X, a5)
	a = m.M
	if a6 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	Y = Fn10099(m, F)
	a = m.M
	if Y == 0 {
		goto h
	}
	d = Y
	goto n
x:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
N:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto t
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	k = H
	p = G
	ad = b + 56
	ae = 1
	goto y
z:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
O:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
P:
	I = 2
	J = b + 56
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		i = r
		f = s
		x = J
		y = I
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		i = r
		f = s
		x = J
		y = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = r
	f = s
	x = J
	y = I
	goto i
A:
	be = m.Env.PyObject_SetAttr(m, e, au, g)
	a = m.M
	aw = be
	goto B
C:
	if 1073741823 < z {
		j = K
		goto a
	}
	aE = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE == 0 {
		aI = g
		goto s
	}
	j = K
	goto a
D:
	bj = m.G10
	bk = m.Env.PyObject_SetAttr(m, e, ay, bj)
	a = m.M
	aA = bk
	goto E
F:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		l = aB
		goto d
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	l = aD
	goto d
}
func Fn10280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, L, aM, q, N, z, O, A, P, B, aN, aO, C, Q, D int32
	var R, r, aP, aQ, aR, E, aS, aT, S, F, G, T, aU, U, V, H int32
	var g, h, aV, aW, aX, aY, W, i, aZ, d, a0, X, a1, Y, a2, a3 int32
	var Z, aa, ab, ac, a4, I, a5, l, ad, ae, a6, a7, a8, af, c, a9 int32
	var ba, J, K, ag, ah, ai, aj, n, j, ak, al, am, e, an, ao, ap int32
	var aq, bb, ar, bc, as, bd, be, at, au, av, aw, ax, ay, s, t, az int32
	var aA, f, aB, k, u, aC, aD, v, aE, aF, o, w, bf, bg, bh, x int32
	var aG, aH, y, aI, aJ, aK, p int32
	var bi int64
	_, _ = aR, bh
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	bi = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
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
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21920
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+104287, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aK = m.G1
	Fn10080(m, aK+75697, 868, aK+2360)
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
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21920
	bf = m.G12
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, w+104287, b+32)
	a = m.M
	goto c
w:
	o = g + 2
	goto b
x:
	o = g + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = m.Env.PyObject_GetIter(m, aZ)
	a = m.M
	if d != 0 {
		goto y
	}
	f = 869
a:
	aB = m.G1
	Fn10080(m, aB+75697, f, aB+2360)
	a = m.M
	k = 0
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = k
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		p = k
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		p = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = k
	goto e
m:
	S = (2 - l2) & 3
	if S == 0 {
		H = l2
		goto z
	}
	F = l2
	G = b + 72 + l2<<2
	T = S
A:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if aU == 0 {
		o = F
		goto b
	}
	U = F + 1
	V = T + -1
	if V != 0 {
		F = U
		G = G + 4
		T = V
		goto A
	}
	H = U
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = H
	h = b + 72 + H<<2
B:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if aV == 0 {
		o = g
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aW != 0 {
		goto C
	}
	o = g + 1
	goto b
t:
	E = 0
	aS = m.G1
	aT = Fn10172(m, l3, N, b+56, E, b+72, l2, q, aS+80351, E)
	a = m.M
	if aT < E {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aN = m.G1
	aO = Fn10172(m, l3, N, b+56, B, b+72, l2, q, aN+80351, B)
	a = m.M
	if aO < B {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto k
C:
	aX = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aX == 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aY == 0 {
		goto x
	}
	W = g + 4
	if W != 2 {
		g = W
		h = h + 16
		goto B
	}
	goto f
y:
	a0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[369])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	if Y == 0 {
		goto H
	}
	a2 = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, i, X, d)
	a = m.M
	Z = a2
I:
	if 0 <= Z {
		goto J
	}
	s = 869
	t = d
K:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		f = s
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		f = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = s
	goto a
H:
	a3 = m.Env.PyObject_SetAttr(m, i, X, d)
	a = m.M
	Z = a3
	goto I
J:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ac = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[362])))
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[364])))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a4, I, a5)
	a = m.M
	if l == 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		c = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	c = l
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G21
	if a9 == ba {
		goto M
	}
	n = c
	j = 0
	ak = b + 60
	al = -2147483648
N:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	e = Fn10092(m, n, ak, al)
	a = m.M
	if j == am {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if e != 0 {
		goto O
	}
	f = 870
	goto a
L:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto q
	}
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ae, a7)
	a = m.M
	if a8 != 0 {
		goto P
	}
	f = 870
	goto a
q:
	af = Fn10099(m, I)
	a = m.M
	if af != 0 {
		c = af
		goto o
	}
	f = 870
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
M:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
R:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	n = J
	j = K
	ak = b + 56
	al = 1
	goto N
O:
	bb = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[370])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bc)+76))
	if as == 0 {
		goto S
	}
	bd = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, i, ar, e)
	a = m.M
	at = bd
T:
	if 0 <= at {
		goto U
	}
	s = 870
	t = e
	goto K
S:
	be = m.Env.PyObject_SetAttr(m, i, ar, e)
	a = m.M
	at = be
	goto T
U:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		k = aw
		goto l
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	k = ay
	goto l
}
func Fn10955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, K, aI, o, L, x, N, y, O, z, aJ, aK, A, P, B int32
	var Q, p, aL, aM, aN, C, aO, aP, R, D, E, S, aQ, T, U, F int32
	var f, g, aR, aS, aT, aU, V, W, aV, G, aW, H, aX, j, X, Y int32
	var aY, aZ, a0, Z, c, a1, aa, a2, ab, a3, a4, d, q, ac, a5, a6 int32
	var I, J, ad, ae, af, ag, k, ah, h, ai, e, aj, ak, al, am, a7 int32
	var an, a8, ao, a9, ba, ap, r, aq, ar, as, at, au, av, aw, ax, i int32
	var s, ay, az, t, aA, aB, l, u, bb, bc, bd, v, aC, aD, w, aE int32
	var aF, aG, n int32
	var be int64
	_, _ = aN, bd
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	be = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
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
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21920
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+104287, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aG = m.G1
	Fn10711(m, aG+75922, 1007, aG+2414)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bb = m.G12
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, u+104287, b+32)
	a = m.M
	goto c
w:
	l = f + 2
	goto b
x:
	l = f + 3
	goto b
f:
	W = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[373])))
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[374])))
	aX = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aW, H, aX)
	a = m.M
	if j == 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		c = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	c = j
l:
	a1 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[375])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ab == 0 {
		goto z
	}
	a3 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	d = a3
A:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto B
	}
	if 1073741823 < q {
		goto m
	}
	ac = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G21
	if a5 == a6 {
		goto C
	}
	k = d
	ah = b + 60
	h = 0
	ai = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = Fn10701(m, k, ah, ai)
	a = m.M
	if h == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if e == 0 {
		goto a
	}
	a7 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[376])))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if ao == 0 {
		goto E
	}
	a9 = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, G, an, e)
	a = m.M
	ap = a9
F:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap < 0 {
		goto G
	}
	if 1073741823 < r {
		goto o
	}
	aq = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		i = ar
		goto p
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	i = at
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		n = i
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		n = i
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		n = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = i
	goto e
q:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 72 + l2<<2
	S = R
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if aQ == 0 {
		l = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto I
	}
	F = T
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = F
	g = b + 72 + F<<2
J:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if aR == 0 {
		l = f
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aS != 0 {
		goto K
	}
	l = f + 1
	goto b
t:
	C = 0
	aO = m.G1
	aP = Fn10842(m, l3, L, b+56, C, b+72, l2, o, aO+80351, C)
	a = m.M
	if aP < C {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aJ = m.G1
	aK = Fn10842(m, l3, L, b+56, z, b+72, l2, o, aJ+80351, z)
	a = m.M
	if aK < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
K:
	aT = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aT == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aU == 0 {
		goto x
	}
	V = f + 4
	if V != 2 {
		f = V
		g = g + 16
		goto J
	}
	goto f
a:
	ax = m.G1
	Fn10711(m, ax+75922, 1009, ax+2414)
	a = m.M
	i = 0
	goto p
y:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto P
	}
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, Y, aZ)
	a = m.M
	if a0 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Z = Fn10718(m, H)
	a = m.M
	if Z == 0 {
		goto a
	}
	c = Z
	goto l
z:
	a4 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	d = a4
	goto A
r:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto a
B:
	if 1073741823 < q {
		goto a
	}
	av = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto a
	}
	aw = c
	goto r
C:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
R:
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
	k = I
	ah = b + 56
	h = J
	ai = 2
	goto D
E:
	ba = m.Env.PyObject_SetAttr(m, G, an, e)
	a = m.M
	ap = ba
	goto F
G:
	if 1073741823 < r {
		goto a
	}
	au = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		aw = e
		goto r
	}
	goto a
	goto a
}
func Fn10988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aN, b, aO, B, C, O, D, aP, aQ, i, t, aR, aS, aT, u int32
	var P, E, Q, aU, F, aV, l, R, v, aW, aX, aY, S, T, U, aZ int32
	var a0, a1, V, d, a2, W, a3, X, a4, a5, f, w, Y, a6, a7, n int32
	var o, Z, aa, G, H, ab, ac, c, e, x, y, a8, a9, I, ba, bb int32
	var j, ad, z, ae, af, ag, ah, ai, aj, ak, al, am, bc, J, bd, p int32
	var an, ao, be, bf, bg, ap, aq, ar, as, at, au, av, aw, ax, g, bh int32
	var bi, K, L, ay, az, aA, aB, aC, k, q, aD, aE, aF, aG, aH, aI int32
	var h, aJ, r, A, aK, aL, aM, s int32
	var bj int64
	_, _ = aT, aY
	N = 0
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aO = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == N {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 49553
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104833
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+104287, b)
	a = m.M
b:
	aM = m.G1
	Fn10711(m, aM+49540, 1397, aM+2414)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = r
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		s = r
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
a:
	aJ = m.G1
	Fn10711(m, aJ+49540, h, aJ+2414)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G21
	if bh == bi {
		goto y
	}
	aC = b + 68
	k = 0
	q = g
	aD = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aE = Fn10701(m, q, aC, aD)
	a = m.M
	if k == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if aE != 0 {
		r = aE
		goto n
	}
	h = 1401
	goto a
d:
	h = 1398
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[379])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if X == 0 {
		goto A
	}
	a4 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	f = a4
B:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto C
	}
	if 1073741823 < w {
		goto p
	}
	Y = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G21
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G42
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[382])))
	if j == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
F:
	z = m.Env.PyObject_Vectorcall(m, e, x, y, j)
	a = m.M
	if c == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if z == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	am = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[373])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[383])))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, J, bd)
	a = m.M
	if p == 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		g = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	g = p
	goto e
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto I
	}
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn10718(m, F)
	a = m.M
	if V == 0 {
		goto d
	}
	d = V
	goto g
J:
	if i == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
j:
	Q = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[373])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[378])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, F, aV)
	a = m.M
	if l == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		d = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	d = l
	goto g
l:
	if l2 != 1 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	E = u
	goto j
m:
	D = 0
	aP = m.G1
	aQ = Fn10842(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+49553, D)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ < D {
		goto J
	}
	if l2 != 0 {
		E = i
		goto j
	}
	if i != 0 {
		E = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 49553
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104833
	aR = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+104287, b+32)
	a = m.M
	goto b
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
A:
	a5 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	f = a5
	goto B
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
C:
	av = 1398
	if 1073741823 < w {
		h = av
		goto a
	}
	aw = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		h = av
		goto a
	}
	ax = d
	goto t
D:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
N:
	G = 3
	H = b + 64
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = o
	e = n
	x = H
	y = G
	goto h
E:
	if c == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	as = 1398
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		h = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		ax = e
		goto t
	}
	h = as
	goto a
G:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1401
	goto a
u:
	ap = Fn10718(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1401
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
y:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
P:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aC = b + 64
	k = L
	q = K
	aD = 2
	goto z
}
func Fn11517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, R, aS, r, S, A, T, B, U, C, aT, aU, D, V, E int32
	var W, s, aV, aW, aX, F, aY, aZ, X, G, H, Y, a0, Z, aa, I int32
	var h, i, a1, a2, a3, a4, ab, a5, ac, t, J, a6, ad, a7, a8, c int32
	var K, ae, af, ag, ah, a9, ba, bb, bc, d, u, ai, bd, be, L, N int32
	var aj, ak, al, am, j, an, n, ao, O, e, ap, aq, ar, as, bf, P int32
	var bg, bh, o, at, bi, Q, au, bj, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, f, g, aF, k, l, aG, aH, v, aI, aJ, w, aK, aL, p int32
	var x, bk, bl, bm, y, aM, aN, z, aO, aP, aQ, q int32
	var bn int64
	_, _ = aX, bm
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	R = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	bn = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 91154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21920
	aV = m.G12
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+104287, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aQ = m.G1
	Fn11364(m, aQ+90758, 115, aQ+2380)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 91154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21920
	bk = m.G12
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, x+104287, b+32)
	a = m.M
	goto c
x:
	p = h + 2
	goto b
y:
	p = h + 3
	goto b
f:
	a5 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[386])))
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ad == 0 {
		goto z
	}
	a7 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, J, ac)
	a = m.M
	c = a7
A:
	K = 116
	if c != 0 {
		goto B
	}
	f = 0
	g = K
a:
	aF = m.G1
	Fn11364(m, aF+90758, g, aF+2380)
	a = m.M
	k = 0
	l = f
m:
	if l == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = k
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		q = k
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		q = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = k
	goto e
n:
	X = (2 - l2) & 3
	if X == 0 {
		I = l2
		goto C
	}
	G = l2
	H = b + 72 + l2<<2
	Y = X
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a0 == 0 {
		p = G
		goto b
	}
	Z = G + 1
	aa = Y + -1
	if aa != 0 {
		G = Z
		H = H + 4
		Y = aa
		goto D
	}
	I = Z
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = I
	i = b + 72 + I<<2
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a1 == 0 {
		p = h
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a2 != 0 {
		goto F
	}
	p = h + 1
	goto b
u:
	F = 0
	aY = m.G1
	aZ = Fn11492(m, l3, S, b+56, F, b+72, l2, r, aY+91154, F)
	a = m.M
	if aZ < F {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = 0
	aT = m.G1
	aU = Fn11492(m, l3, S, b+56, C, b+72, l2, r, aT+91154, C)
	a = m.M
	if aU < C {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto l
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a3 == 0 {
		goto x
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a4 == 0 {
		goto y
	}
	ab = h + 4
	if ab != 2 {
		h = ab
		i = i + 16
		goto E
	}
	goto f
z:
	a8 = m.Env.PyObject_GetAttr(m, J, ac)
	a = m.M
	c = a8
	goto A
B:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	if ag == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah == 0 {
		goto o
	}
	a9 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	d = a9
p:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto K
	}
	if 1073741823 < u {
		goto q
	}
	ai = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = m.G21
	if bd == be {
		goto L
	}
	j = 0
	an = b + 60
	n = d
	ao = -2147483648
M:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	e = Fn11362(m, n, an, ao, O)
	a = m.M
	if j == O {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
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
	if e != 0 {
		goto N
	}
	f = 0
	g = K
	goto a
o:
	if af == 0 {
		goto O
	}
	ba = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if ba != 0 {
		bb = Fn11518(m, c, t)
		a = m.M
		d = bb
		goto p
	}
O:
	bc = Fn11519(m, c, t)
	a = m.M
	d = bc
	goto p
s:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	f = aD
	g = aE
	goto a
K:
	if 1073741823 < u {
		f = 0
		g = K
		goto a
	}
	az = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	aA = 116
	aB = 0
	if az != 0 {
		f = aB
		g = aA
		goto a
	}
	aC = c
	aD = aB
	aE = aA
	goto s
L:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
P:
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
Q:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	j = N
	an = b + 56
	n = L
	ao = 1
	goto M
N:
	bf = m.G5
	if e != bf {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	bg = m.G34
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	o = Fn11362(m, bh, b+60, -2147483647, P)
	a = m.M
	at = 118
	bi = m.G5
	if o == P {
		f = bi
		g = at
		goto a
	}
	Q = 0
	Fn11398(m, o, Q, Q, Q)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	bj = m.G5
	if 1073741823 < au {
		f = bj
		g = at
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	aw = 118
	ax = m.G5
	if av == 0 {
		aC = o
		aD = ax
		aE = aw
		goto s
	}
	f = ax
	g = aw
	goto a
R:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(ay <= 1073741823) {
		k = e
		l = e
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
	k = e
	l = e
	goto m
}
func Fn11548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, aY, b, c, aZ, a0, Q, a1, a2, a3, R, a4, S, z, a5, T int32
	var a6, a7, e, U, V, W, a8, a9, d, X, A, Y, Z, aa, ab, ba int32
	var ac, bb, bc, bd, ad, be, bf, ae, bg, af, ag, ah, ai, i, aj, bh int32
	var bi, B, C, ak, al, bj, s, t, p, D, E, am, an, bk, bl, bm int32
	var ao, ap, aq, ar, as, g, F, G, bn, u, bo, at, au, H, av, bp int32
	var h, bq, br, I, J, aw, ax, ay, az, q, aA, j, aB, K, r, aC int32
	var aD, aE, aF, v, aG, aH, bs, k, bt, aI, bu, aJ, bv, w, aK, aL int32
	var aM, aN, aO, aP, aQ, l, n, aR, aS, L, aT, aU, f, x, aV, aW int32
	var o, N, bw, aX, y, O int32
	_ = bd
	P = 0
	aY = m.G0
	b = aY - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aZ {
	case 0:
		goto v
	case 1:
		goto w
	default:
		O = P
	}
l:
	m.G0 = b + 32
	return O
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11375(m, l0)
	a = m.M
	O = y
	goto l
b:
	N = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bw == N {
		y = N
		goto c
	}
	aX = m.G1
	Fn11541(m)
	a = m.M
	Fn11364(m, aX+18896, o, aX+2380)
	a = m.M
	y = N
	goto c
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x == 0 {
		o = f
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		o = f
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		o = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = f
	goto b
e:
	L = 199
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		f = L
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		f = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = L
	goto a
f:
	if n == 0 {
		f = l
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		f = l
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = l
	goto a
g:
	bn = Fn11531(m, g, F, b+28, 0, b+24, G)
	a = m.M
	switch bn + 1 {
	case 0:
		l = 199
		n = g
		goto f
	case 1:
		goto x
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bo
	if u == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		h = H
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = av + 1
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = bp
y:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = m.G21
	if bq == br {
		goto z
	}
	q = h
	aA = -2147483648
	j = 0
	aB = b + 20
A:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	r = Fn11362(m, q, aB, aA, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if j == K {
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
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if r != 0 {
		goto B
	}
	l = 200
	n = g
	goto f
n:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = ao
	F = ap
	G = aq
	goto g
p:
	ao = i
	ap = 0
	aq = ai
	goto n
w:
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = an
	bk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bk
	if l2 == an {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = am
	F = bm
	G = bl
	goto g
v:
	a0 = m.G5
	if l2 == a0 {
		goto D
	}
	Q = 198
	if l2 == 0 {
		f = Q
		goto a
	}
	a1 = m.G1
	a2 = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.Env.PyErr_SetString(m, a3, a1+27013)
	a = m.M
	f = Q
	goto a
D:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	a4 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[386])))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if T == R {
		goto E
	}
	a6 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, z, S)
	a = m.M
	e = a6
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	U = 199
	if e == 0 {
		o = U
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
G:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	d = m.Env.PyObject_VectorcallMethod(m, a9, b+16, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto j
	}
	A = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		Z = A
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y
H:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	if d == ab {
		o = U
		goto b
	}
	ba = m.G5
	if d != ba {
		goto I
	}
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 18896
	bb = m.G4
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, ac+104538, b)
	a = m.M
	goto e
E:
	a7 = m.Env.PyObject_GetAttr(m, z, S)
	a = m.M
	e = a7
	goto F
I:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = m.G11
	bf = m.G1
	if ad == be {
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[388])))
	bg = m.G33
	if ad != bg {
		goto K
	}
J:
	af = m.Env.PyDict_Size(m, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag <= 1073741823 {
		goto L
	}
	p = d
	D = af
	E = 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto e
	}
	ao = p
	ap = D
	aq = E
	goto n
K:
	if ae == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	ai = 0
	i = m.Env.PyObject_VectorcallMethod(m, ae, b+16, int32(-2147483647), ai)
	a = m.M
	if i != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto e
L:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag + ah
	p = d
	D = af
	E = ah
	goto q
d:
	p = s
	D = t
	E = 0
	goto q
M:
	bj = m.Env.PyObject_GetIter(m, d)
	a = m.M
	s = bj
	t = 0
	goto d
N:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = m.G31
	if aj == bh {
		goto p
	}
	bi = m.G32
	if aj == bi {
		goto p
	}
	B = m.Env.PyObject_GetIter(m, i)
	a = m.M
	C = 0
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		s = B
		t = C
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		s = B
		t = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = B
	t = C
	goto d
C:
	l = 202
	n = am
	goto f
x:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		y = aO
		goto c
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	y = aQ
	goto c
s:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		aJ = k
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aI + 1
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = bu
O:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
	bv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bv
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	O = aJ
	goto l
z:
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aw {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aw + 1
P:
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ax + 1
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	q = I
	aA = 1
	j = J
	aB = b + 16
	goto A
B:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	if v == 0 {
		k = r
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		k = r
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = bs
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bt = m.G5
	if k == bt {
		goto g
	}
	goto s
	goto s
}
func Fn11563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, K, aK, q, L, x, N, y, O, z, aL, aM, A, P, B int32
	var Q, r, aN, aO, aP, C, aQ, aR, R, D, E, S, aS, T, U, F int32
	var g, h, aT, aU, aV, aW, V, aX, W, aY, G, aZ, X, a0, a1, c int32
	var Y, a2, H, a3, k, Z, aa, a4, a5, a6, ab, d, a7, a8, I, J int32
	var ac, ad, ae, af, i, l, ag, ah, ai, e, aj, ak, al, am, an, ao int32
	var ap, aq, a9, ba, bb, bc, j, ar, as, at, au, n, av, aw, ax, ay int32
	var az, f, s, aA, aB, t, aC, aD, o, u, bd, be, bf, v, aE, aF int32
	var w, aG, aH, aI, p int32
	var bg int64
	_, _ = aP, bf
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bg = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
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
	L = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 91154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21920
	aN = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+104287, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aI = m.G1
	Fn11364(m, aI+90720, 325, aI+2380)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 91154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bd = m.G12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+104287, b+32)
	a = m.M
	goto c
z:
	o = g + 2
	goto a
A:
	o = g + 3
	goto a
f:
	aX = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[386])))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if X == 0 {
		goto B
	}
	a0 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, G, W)
	a = m.M
	c = a0
C:
	if c == 0 {
		goto b
	}
	Y = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[389])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[390])))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a2, H, a3)
	a = m.M
	if k == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		d = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	d = k
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G21
	if a7 == a8 {
		goto E
	}
	i = 0
	l = d
	ag = b + 60
	ah = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ai = 0
	e = Fn11362(m, l, ag, ah, ai)
	a = m.M
	if i == ai {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if e == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+56))
	if ap == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq == 0 {
		goto p
	}
	a9 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	j = a9
q:
	if j == 0 {
		n = e
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		f = j
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		f = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		p = f
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		p = f
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = f
	goto e
t:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto G
	}
	D = l2
	E = b + 72 + l2<<2
	S = R
H:
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if aS == 0 {
		o = D
		goto a
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto H
	}
	F = T
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = F
	h = b + 72 + F<<2
I:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if aT == 0 {
		o = g
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aU != 0 {
		goto J
	}
	o = g + 1
	goto a
w:
	C = 0
	aQ = m.G1
	aR = Fn11492(m, l3, L, b+56, C, b+72, l2, q, aQ+91154, C)
	a = m.M
	if aR < C {
		goto c
	}
	goto t
l:
	if l2 != 2 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aL = m.G1
	aM = Fn11492(m, l3, L, b+56, z, b+72, l2, q, aL+91154, z)
	a = m.M
	if aM < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
x:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto m
J:
	aV = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aV == 0 {
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aW == 0 {
		goto A
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto I
	}
	goto f
B:
	a1 = m.Env.PyObject_GetAttr(m, G, W)
	a = m.M
	c = a1
	goto C
b:
	az = m.G1
	Fn11364(m, az+90720, 326, az+2380)
	a = m.M
	f = 0
	goto j
r:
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
	if n == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	n = 0
	goto r
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto O
	}
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, aa, a5)
	a = m.M
	if a6 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ab = Fn11367(m, H)
	a = m.M
	if ab == 0 {
		goto i
	}
	d = ab
	goto n
E:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
P:
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	i = J
	l = I
	ag = b + 56
	ah = 2
	goto F
p:
	if ao == 0 {
		goto R
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if ba != 0 {
		bb = Fn11518(m, c, e)
		a = m.M
		j = bb
		goto q
	}
R:
	bc = Fn11519(m, c, e)
	a = m.M
	j = bc
	goto q
}
func Fn12129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, J, aJ, p, K, x, L, y, N, z, aK, aL, A, O, B int32
	var P, q, aM, aN, aO, C, aP, aQ, Q, D, E, R, aR, S, T, F int32
	var f, g, aS, aT, aU, aV, U, V, aW, aX, aY, G, aZ, j, W, X int32
	var a0, a1, a2, Y, d, a3, Z, a4, aa, a5, a6, c, ab, ac, e, a7 int32
	var ad, a8, ae, a9, ba, h, af, ag, bb, bc, H, I, ah, ai, aj, ak int32
	var k, al, i, am, an, ao, ap, aq, ar, as, at, r, au, av, aw, ax int32
	var ay, l, s, az, aA, t, aB, aC, n, u, bd, be, bf, v, aD, aE int32
	var w, aF, aG, aH, o int32
	var bg int64
	_, _ = aO, bf
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bg = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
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
	K = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 63344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21920
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, q+104287, b)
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
	Fn12032(m, aH+63330, 76, aH+2742)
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 63344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	bd = m.G12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+104287, b+32)
	a = m.M
	goto c
y:
	n = f + 2
	goto b
z:
	n = f + 3
	goto b
f:
	V = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[393])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[394])))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aY, G, aZ)
	a = m.M
	if j == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	d = j
l:
	a3 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[395])))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if aa == 0 {
		goto B
	}
	a5 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	c = a5
C:
	if c == 0 {
		r = d
		goto m
	}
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
	e = m.Env.PySet_New(m, aW)
	a = m.M
	if e == 0 {
		goto o
	}
	a7 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[396])))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ae == 0 {
		goto D
	}
	a9 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	h = a9
E:
	if h == 0 {
		r = e
		goto m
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
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G21
	if bb == bc {
		goto F
	}
	k = c
	al = b + 68
	i = 0
	am = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	an = Fn12026(m, k, al, am)
	a = m.M
	if i == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if an == 0 {
		goto a
	}
	l = an
H:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		o = l
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		o = l
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = l
	goto e
s:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto I
	}
	D = l2
	E = b + 56 + l2<<2
	R = Q
J:
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if aR == 0 {
		n = D
		goto b
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto J
	}
	F = S
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = F
	g = b + 56 + F<<2
K:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if aS == 0 {
		n = f
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aT != 0 {
		goto L
	}
	n = f + 1
	goto b
v:
	C = 0
	aP = m.G1
	aQ = Fn12116(m, l3, K, b+64, C, b+56, l2, p, aP+63344, C)
	a = m.M
	if aQ < C {
		goto c
	}
	goto s
j:
	if l2 != 2 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = 0
	aK = m.G1
	aL = Fn12116(m, l3, K, b+64, z, b+56, l2, p, aK+63344, z)
	a = m.M
	if aL < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto k
L:
	aU = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aU == 0 {
		goto y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aV == 0 {
		goto z
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto K
	}
	goto f
a:
	ay = m.G1
	Fn12032(m, ay+63330, 81, ay+2742)
	a = m.M
	l = 0
	goto H
A:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto Q
	}
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, X, a1)
	a = m.M
	if a2 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	Y = Fn12039(m, G)
	a = m.M
	if Y == 0 {
		goto a
	}
	d = Y
	goto l
B:
	a6 = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	c = a6
	goto C
o:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
m:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if c == 0 {
		goto a
	}
	goto o
D:
	ba = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	h = ba
	goto E
F:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
R:
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ai + 1
S:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	k = H
	al = b + 64
	i = I
	am = 3
	goto G
}
func Fn12160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aH, b, aI, z, A, H, B, aJ, aK, i, s, aL, aM, aN, t int32
	var I, g, J, aO, C, aP, n, K, u, aQ, aR, aS, L, N, O, aT int32
	var aU, aV, P, e, aW, Q, aX, R, aY, aZ, d, S, T, a0, U, a1 int32
	var V, a2, a3, f, a4, W, a5, X, a6, a7, k, Y, Z, a8, a9, o int32
	var p, aa, ab, D, E, ac, ad, h, j, v, w, c, ae, af, ag, ah int32
	var ai, aj, ak, ba, al, bb, am, bc, bd, l, be, bf, an, ao, ap, aq int32
	var ar, as, at, au, F, av, aw, ax, x, ay, az, aA, aB, aC, aD, q int32
	var y, aE, aF, aG, r int32
	var bg int64
	_, _ = aN, aS
	G = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aI = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == G {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 58428
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 104833
	aQ = m.G12
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, u+104287, b)
	a = m.M
b:
	aG = m.G1
	Fn12032(m, aG+58409, 376, aG+2742)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		r = q
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		r = q
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = q
	goto c
a:
	aD = m.G1
	Fn12032(m, aD+58409, 378, aD+2742)
	a = m.M
	q = 0
	goto j
d:
	aW = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[399])))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if R == 0 {
		goto x
	}
	aY = m.T0[R].(func(*base.Module, int32, int32) int32)(m, e, Q)
	a = m.M
	d = aY
y:
	if d == 0 {
		x = e
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[400])))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto z
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, g, U)
	a = m.M
	f = a2
A:
	if f == 0 {
		goto m
	}
	a4 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[401])))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if X == 0 {
		goto B
	}
	a6 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, f, W)
	a = m.M
	k = a6
C:
	if k == 0 {
		x = f
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G21
	if a8 == a9 {
		goto D
	}
	h = 0
	j = d
	v = b + 60
	w = -2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	c = Fn12026(m, j, v, w)
	a = m.M
	if h == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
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
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if c == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
E:
	ba = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[402])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if am == 0 {
		goto F
	}
	bc = m.T0[am].(func(*base.Module, int32, int32) int32)(m, g, al)
	a = m.M
	l = bc
G:
	if l == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.Env.PyObject_VectorcallMethod(m, bf, b+56, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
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
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if an == 0 {
		goto a
	}
	q = an
	goto j
I:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto J
	}
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, O, aU)
	a = m.M
	if aV == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	P = Fn12039(m, C)
	a = m.M
	if P == 0 {
		goto a
	}
	e = P
	goto d
K:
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
	J = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[393])))
	C = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[398])))
	aP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aO, C, aP)
	a = m.M
	if n == 0 {
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		e = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
	e = n
	goto d
h:
	if l2 != 1 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	g = t
	goto g
i:
	B = 0
	aJ = m.G1
	aK = Fn12116(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, aJ+58428, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < B {
		goto K
	}
	if l2 != 0 {
		g = i
		goto g
	}
	if i != 0 {
		g = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 58428
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 104833
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+104287, b+32)
	a = m.M
	goto b
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto i
x:
	aZ = m.Env.PyObject_GetAttr(m, e, Q)
	a = m.M
	d = aZ
	goto y
t:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto a
m:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto a
	}
	aC = d
	goto t
k:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if d == 0 {
		goto a
	}
	goto m
z:
	a3 = m.Env.PyObject_GetAttr(m, g, U)
	a = m.M
	f = a3
	goto A
B:
	a7 = m.Env.PyObject_GetAttr(m, f, W)
	a = m.M
	k = a7
	goto C
D:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
N:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
O:
	D = 2
	E = b + 56
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		h = p
		j = o
		v = E
		w = D
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		h = p
		j = o
		v = E
		w = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = p
	j = o
	v = E
	w = D
	goto e
F:
	bd = m.Env.PyObject_GetAttr(m, g, al)
	a = m.M
	l = bd
	goto G
H:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto a
	}
	F = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		aw = F
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto a
	}
	aw = av
P:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax == 0 {
		aC = c
		goto t
	}
	goto a
	goto a
}
