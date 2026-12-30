//go:build !arm64 && !amd64

package p116

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p115"
	"unsafe"
)

func Fn392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	bh = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 70504
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+99579, b)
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
	Fn265(m, aD+70312, 183, aD+1573)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 70504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+99579, b+32)
	a = m.M
	goto d
z:
	k = g + 2
	goto a
A:
	k = g + 3
	goto a
f:
	aS = m.G14
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < S {
		goto B
	}
	aT = m.G14
	*(*int32)(unsafe.Add(a, uint32(aT))) = S + 1
B:
	aU = m.G5
	if j != aU {
		goto C
	}
	aV = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[2])))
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
	V = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[3])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a0)+64))
	if W == 0 {
		goto F
	}
	a1 = m.G1
	a2 = m.Env.Py_EnterRecursiveCall(m, a1+10430)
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
	m.Env.PyErr_SetString(m, a6, a4+41256)
	a = m.M
i:
	i = f
p:
	bb = m.G14
	ak = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ak {
		goto r
	}
	bc = m.G14
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = al
	if al != 0 {
		goto r
	}
	bd = m.G14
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
	Fn265(m, aq+70312, 185, aq+1573)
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
	aM = Fn393(m, l3, H, b+64, d, b+56, l2, n, aL+70504, 1)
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
	aH = Fn393(m, l3, H, b+64, d, b+56, l2, n, aG+70504, 1)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[4])))
	ae = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	af = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ag {
		goto t
	}
	a9 = m.G14
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ah
	if ah != 0 {
		goto t
	}
	ba = m.G14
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
func Fn754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bu = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[5])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 16400
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 100125
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, E+99579, b)
	a = m.M
a:
	a2 = m.G1
	Fn589(m, a2+16381, 416, a2+2522)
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
	bd = m.G31
	if ah == bd {
		goto A
	}
	be = m.G32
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
	bh = m.G31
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
	bm = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[6])))
	T = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[7])))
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
	bs = m.G23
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
	p = Fn599(m, w, aI, aH)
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
	Fn589(m, aW+16381, z, aW+2522)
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
	Fn589(m, ae+16381, 422, ae+2522)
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
	a6 = Fn729(m, l3, l1+l2<<2, b+56, b+52, l2, L, a5+16400)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 16400
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 100125
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, B+99579, b+32)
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
	bj = m.G27
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = Fn614(m, as, bk)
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
	bo = m.G18
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aB, bp)
	a = m.M
	if bq == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	aC = Fn592(m, T)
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
	H = Fn751(m, c, p)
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
func Fn1447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aQ, b, K, x, y, L, z, N, A, O, aR, aS, P, aT, Q int32
	var aU, R, B, S, aV, T, aW, U, C, aX, l, aY, aZ, a0, n, V int32
	var W, o, X, Y, p, Z, D, E, F, aa, a1, ab, a2, ac, G, a3 int32
	var ad, a4, ae, q, r, af, a5, a6, H, a7, h, ag, g, a8, ah, ai int32
	var aj, a9, ba, bb, s, ak, al, t, am, an, ao, ap, bc, bd, be, aq int32
	var d, bf, bg, I, J, ar, as, at, au, c, e, av, aw, bh, bi, f int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, i, u, aK int32
	var aL, v, aM, aN, w, aO, aP, j int32
	var bj, bk int64
	_, _, _ = a0, a8, bb
	k = 0
	aQ = m.G0
	b = aQ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	if l3 == k {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 12159
	a8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	ah = g + 4790
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 1 {
		goto A
	}
	ai = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	if l2 < 1 {
		goto C
	}
	aj = g + 20997
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, g+99579, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ao = m.G1
	Fn1341(m, ao+12140, 101, ao+2240)
	a = m.M
	j = 0
c:
	m.G0 = b + 112
	return j
q:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		j = i
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		j = i
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = i
	goto c
a:
	aJ = m.G1
	Fn1341(m, aJ+12140, 102, aJ+2240)
	a = m.M
	i = 0
	goto q
j:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = m.G23
	if bf == bg {
		goto E
	}
	c = 0
	e = d
	av = b + 80 | 4
	aw = -2147483645
F:
	bh = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bi = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[12])))
	if f == 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
H:
	ay = m.Env.PyObject_Vectorcall(m, e, av, aw, f)
	a = m.M
	if c == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if ay == 0 {
		goto a
	}
	i = ay
	goto q
I:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto J
	}
	bc = m.G18
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ap, bd)
	a = m.M
	if be == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	aq = Fn1353(m, H)
	a = m.M
	if aq == 0 {
		goto a
	}
	d = aq
	goto j
d:
	af = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[10])))
	H = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[11])))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, a6, H, a7)
	a = m.M
	if h == 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		d = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ag + 1
	d = h
	goto j
m:
	switch l2 + -1 {
	case 0:
		D = 0
		E = k
		goto t
	case 1:
		Y = k
		goto u
	case 2:
		goto K
	default:
		goto x
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
n:
	aR = m.G1
	aS = Fn1439(m, l3, l1+l2<<2, b+80, b+64, l2, x, aR+12159)
	a = m.M
	if aS < 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P != 0 {
		B = P
		goto L
	}
	aT = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Q {
		goto M
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = Q + 1
M:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	B = R
L:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S != 0 {
		C = S
		goto N
	}
	aV = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < T {
		goto O
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = T + 1
O:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	C = U
N:
	if l2 != 0 {
		q = B
		r = C
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aX != 0 {
		q = B
		r = C
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 12159
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 100125
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, l+99579, b+32)
	a = m.M
	goto e
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	goto n
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	goto o
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto p
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	if D != 0 {
		G = D
		goto T
	}
	a1 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ab {
		goto U
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = ab + 1
U:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	G = ac
T:
	if E != 0 {
		q = G
		r = E
		goto d
	}
	a3 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ad {
		goto V
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ad + 1
V:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	q = G
	r = ae
	goto d
u:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	D = p
	E = Y
	goto t
K:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	Y = o
	goto u
y:
	ah = g + 5543
	goto z
A:
	ai = 1
	goto B
C:
	aj = g + 100125
	goto D
E:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
Y:
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
Z:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	c = J
	e = I
	av = b + 80
	aw = 4
	goto F
G:
	if c == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
}
func Fn1501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aR, b, aS, C, D, N, aT, aU, i, u, aV, aW, aX, v, O int32
	var l, aY, P, Q, R, w, aZ, a0, a1, S, T, U, a2, E, a3, n int32
	var V, W, a4, a5, a6, X, e, a7, a8, F, G, Y, Z, aa, ab, j int32
	var o, ac, ad, p, ae, af, ag, ah, H, ai, aj, a9, ak, al, am, an int32
	var ba, I, bb, q, ao, ap, bc, bd, be, aq, f, bf, bg, J, K, ar int32
	var as, at, au, r, av, k, aw, c, ax, ay, az, aA, bh, bi, bj, bk int32
	var aB, aC, aD, s, bl, bm, aE, aF, aG, aH, aI, aJ, aK, g, h, aL int32
	var x, y, z, A, aM, aN, d, B, aO, aP, aQ, t int32
	var bn int64
	_, _ = aX, a1
	L = 0
	aR = m.G0
	b = aR - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	aS = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	if l3 == L {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 13702
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 100125
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, w+99579, b)
	a = m.M
c:
	aQ = m.G1
	Fn1341(m, aQ+13683, 598, aQ+2240)
	a = m.M
	t = 0
d:
	m.G0 = b + 64
	return t
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		t = d
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		t = d
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		t = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = d
	goto d
y:
	U = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[10])))
	E = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a2, E, a3)
	a = m.M
	if n == 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		e = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
	e = n
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = m.G23
	if a7 == a8 {
		goto A
	}
	j = 0
	o = e
	ac = b + 60
	ad = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	p = Fn1347(m, o, ac, ad)
	a = m.M
	if j == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	H = 0
	if p != 0 {
		goto C
	}
	g = H
	h = 606
b:
	aL = m.G1
	Fn1341(m, aL+13683, h, aL+2240)
	a = m.M
	x = g
	y = 0
m:
	if x == 0 {
		d = y
		goto a
	}
	z = x
	A = y
D:
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		d = A
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		d = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = A
	goto a
E:
	if i == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
f:
	aY = m.G8
	if l != aY {
		goto y
	}
	P = m.G9
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		d = P
		goto a
	}
	R = m.G9
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	d = R
	goto a
i:
	if l2 != 1 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	l = v
	goto f
j:
	aT = m.G1
	aU = Fn1439(m, l3, l1+l2<<2, b+56, b+52, l2, C, aT+13702)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU < 0 {
		goto E
	}
	if l2 != 0 {
		l = i
		goto f
	}
	if i != 0 {
		l = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 13702
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 100125
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+99579, b+32)
	a = m.M
	goto c
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto j
n:
	g = 0
	h = 606
	goto b
z:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto H
	}
	a4 = m.G18
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, W, a5)
	a = m.M
	if a6 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	X = Fn1353(m, E)
	a = m.M
	if X == 0 {
		goto n
	}
	e = X
	goto k
A:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
I:
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
J:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	j = G
	o = F
	ac = b + 56
	ad = 2
	goto B
C:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	a9 = m.G5
	if p != a9 {
		goto K
	}
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		d = ak
		goto a
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	d = am
	goto a
K:
	an = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[10])))
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[15])))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, ba, I, bb)
	a = m.M
	if q == 0 {
		goto L
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		f = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	f = q
q:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = m.G23
	if bf == bg {
		goto M
	}
	r = f
	av = b + 60
	k = 0
	aw = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	c = Fn1347(m, r, av, aw)
	a = m.M
	if k == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if c != 0 {
		goto O
	}
	g = 0
	h = 609
	goto b
L:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto s
	}
	bc = m.G18
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ap, bd)
	a = m.M
	if be != 0 {
		goto P
	}
	g = H
	h = 609
	goto b
s:
	aq = Fn1353(m, I)
	a = m.M
	if aq != 0 {
		f = aq
		goto q
	}
	g = H
	h = 609
	goto b
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
M:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ar + 1
Q:
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = as + 1
R:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	r = J
	av = b + 56
	k = K
	aw = 2
	goto N
O:
	bh = m.G9
	if c == bh {
		goto u
	}
	bi = m.G10
	if c == bi {
		goto u
	}
	bj = m.G5
	if c != bj {
		goto S
	}
u:
	bk = m.G9
	aC = base.B2i32(c == bk)
T:
	if aC == 0 {
		goto h
	}
	aD = 0
	s = Fn1449(m, c, aD, aD)
	a = m.M
	if s != 0 {
		goto U
	}
	g = c
	h = 610
	goto b
S:
	aB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aB {
		aC = aB
		goto T
	}
	g = c
	h = 610
	goto b
V:
	aJ = 0
	aK = Fn1449(m, c, aJ, aJ)
	a = m.M
	if aK != 0 {
		z = c
		A = aK
		goto D
	}
	g = c
	h = 613
	goto b
h:
	aG = m.G9
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		x = c
		y = aG
		goto m
	}
	aI = m.G9
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	x = c
	y = aI
	goto m
U:
	bl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+84))
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if bm < 0 {
		goto V
	}
	goto h
	goto h
}
func Fn1728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, K, aM, q, L, A, N, B, O, C, aN, aO, D, P, E int32
	var Q, r, aP, aQ, aR, F, aS, aT, R, G, H, S, aU, T, U, I int32
	var i, j, aV, aW, aX, aY, V, e, d, W, X, Y, aZ, a0, c, Z int32
	var aa, ab, s, ac, a1, ad, ae, f, a2, a3, af, ag, ah, ai, g, aj int32
	var a4, k, a5, a6, a7, a8, a9, l, ak, al, am, an, ba, bb, ao, ap int32
	var aq, ar, as, n, at, au, av, aw, ax, ay, az, aA, J, aB, t, u int32
	var aC, aD, h, v, aE, aF, o, w, bc, bd, be, x, aG, aH, y, aI int32
	var aJ, aK, p int32
	var bf, z int64
	_, _, _ = aR, a2, be
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	bf = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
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
	L = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 81352
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 20997
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+99579, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aK = m.G1
	Fn1535(m, aK+81319, 388, aK+1545)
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 81352
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 20997
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+99579, b+32)
	a = m.M
	goto c
x:
	o = i + 2
	goto a
y:
	o = i + 3
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
z:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
A:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if c == 0 {
		goto g
	}
	ab = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[19])))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[20])))
	if ac < 1 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a1 != 32 {
		goto n
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[20]))) = ae
	f = *(*int32)(unsafe.Add(a, uint32(ad+846420+ae<<2)+2760))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f))) = z
	a2 = m.Env.PyObject_Init(m, f, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
B:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
C:
	a4 = m.G2
	k = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	l = Fn1718(m, a5, a4+798, a6, g, a7, a8, a9)
	a = m.M
	if l == 0 {
		n = g
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ao = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if ao == 0 {
		goto b
	}
	t = ao
	u = e
D:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		h = t
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		h = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = h
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		p = h
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		p = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = h
	goto e
s:
	R = (2 - l2) & 3
	if R == 0 {
		I = l2
		goto E
	}
	G = l2
	H = b + 72 + l2<<2
	S = R
F:
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if aU == 0 {
		o = G
		goto a
	}
	T = G + 1
	U = S + -1
	if U != 0 {
		G = T
		H = H + 4
		S = U
		goto F
	}
	I = T
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = I
	j = b + 72 + I<<2
G:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if aV == 0 {
		o = i
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aW != 0 {
		goto H
	}
	o = i + 1
	goto a
u:
	F = 0
	aS = m.G1
	aT = Fn1673(m, l3, L, b+56, F, b+72, l2, q, aS+81352, F)
	a = m.M
	if aT < F {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = 0
	aN = m.G1
	aO = Fn1673(m, l3, L, b+56, C, b+72, l2, q, aN+81352, C)
	a = m.M
	if aO < C {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto l
H:
	aX = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aX == 0 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aY == 0 {
		goto y
	}
	V = i + 4
	if V != 2 {
		i = V
		j = j + 16
		goto G
	}
	goto f
b:
	aA = m.G1
	Fn1535(m, aA+81319, 389, aA+1545)
	a = m.M
	J = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == J {
		h = J
		goto j
	}
	t = J
	u = aB
	goto D
g:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if c == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
i:
	at = m.G1
	Fn1535(m, at+25201, 389, at+1545)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto g
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+152))
	af = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if af != 0 {
		g = af
		goto B
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		n = ag
		goto i
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	n = ai
	goto i
}
func Fn2518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	bg = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i + 68581
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i + 20997
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, i+99579, b+16)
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
	Fn2362(m, ao+68555, 1403, ao+2486)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X + 68581
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, X+91794, b+48)
	a = m.M
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j + 68581
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j + 20997
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, j+99579, b+64)
	a = m.M
	goto a
n:
	if l2 != 2 {
		goto x
	}
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 68581
	aW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, D+91794, b)
	a = m.M
	goto a
o:
	B = 0
	aI = m.G1
	aJ = Fn2467(m, l3, l1+l2<<2, b+96, B, b+144, l2, y, aI+68581, B)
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
func Fn3042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aW, b, aX, A, B, P, aY, aZ, h, s, a0, a1, a2, t, Q int32
	var f, a3, R, a4, S, a5, u, a6, a7, a8, T, U, a9, d, V, W int32
	var ba, C, bb, n, X, Y, bc, bd, be, Z, i, aa, ab, ac, ad, ae int32
	var af, bf, D, ag, bg, bh, o, bi, ah, bj, ai, bk, bl, c, aj, ak int32
	var bm, bn, E, v, al, F, am, an, ao, ap, aq, ar, bo, bp, g, bq int32
	var br, G, H, as, at, au, av, p, I, aw, ax, l, ay, az, aA, aB int32
	var aC, bs, aD, bt, bu, aE, aF, aG, aH, aI, J, aJ, aK, aL, K, L int32
	var aM, N, aN, w, j, k, x, y, aO, aP, aQ, q, aR, aS, e, z int32
	var aT, aU, aV, r int32
	var bv int64
	_, _ = a2, a8
	O = 0
	aW = m.G0
	b = aW - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	aX = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	if l3 == O {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 46123
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 100125
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+99579, b)
	a = m.M
a:
	aV = m.G1
	Fn2794(m, aV+45688, 1792, aV+779)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
k:
	V = 1799
	if d != 0 {
		goto v
	}
	N = 0
l:
	aN = 0
	w = N
	j = aN
	k = aN
	x = V
	y = 0
d:
	Fn2762(m, w)
	a = m.M
	Fn2762(m, y)
	a = m.M
	aO = m.G1
	Fn2794(m, aO+45688, x, aO+779)
	a = m.M
	if j == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	q = 0
	if k == q {
		e = q
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		e = q
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		e = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = q
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		r = e
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		r = e
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		r = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = e
	goto c
w:
	a9 = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	d = a9
	goto k
x:
	if h == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	a3 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[34])))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if S == 0 {
		goto w
	}
	a5 = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	d = a5
	goto k
i:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Q + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	f = t
	goto f
j:
	aY = m.G1
	aZ = Fn2901(m, l3, l1+l2<<2, b+56, b+52, l2, A, aY+46123)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aZ < 0 {
		goto x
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 46123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 100125
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, s+99579, b+32)
	a = m.M
	goto a
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
v:
	W = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[35])))
	C = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[36])))
	bb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, ba, C, bb)
	a = m.M
	if n == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		i = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = X + 1
	i = n
m:
	aa = 0
	ab = Fn2976(m, d, i)
	a = m.M
	if aa <= ab {
		goto B
	}
	w = d
	j = 0
	k = aa
	x = V
	y = i
	goto d
A:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto C
	}
	bc = m.G18
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, Y, bd)
	a = m.M
	if be == 0 {
		N = d
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	Z = Fn2797(m, C)
	a = m.M
	if Z == 0 {
		N = d
		goto l
	}
	i = Z
	goto m
B:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if ab == 0 {
		goto D
	}
	bf = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[37])))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		o = D
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[37])))
	o = bh
E:
	bi = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[38])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ai == 0 {
		goto F
	}
	bk = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	c = bk
G:
	aj = 1801
	if c == 0 {
		aL = aj
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	E = 0
	v = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483646), E)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto g
	}
	F = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		an = F
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto g
	}
	an = am
I:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if v == 0 {
		K = E
		L = aj
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	ar = 1802
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[40])))
	g = Fn2776(m, bp)
	a = m.M
	if g == 0 {
		K = E
		L = ar
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	br = m.G23
	if bq == br {
		goto J
	}
	p = g
	I = 0
	aw = b + 60
	ax = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	l = Fn2784(m, p, aw, ax, 0)
	a = m.M
	Fn2762(m, I)
	a = m.M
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
	if l == 0 {
		aL = ar
		goto p
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[41])))
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[42])))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bs)+76))
	if aD == 0 {
		goto L
	}
	bt = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, l, aC, aB)
	a = m.M
	aE = bt
M:
	aF = 0
	if aF <= aE {
		goto N
	}
	aJ = aF
	aK = 1803
O:
	w = aJ
	j = o
	k = l
	x = aK
	y = 0
	goto d
h:
	aM = 0
	w = K
	j = o
	k = aM
	x = L
	y = aM
	goto d
p:
	K = 0
	L = aL
	goto h
N:
	J = 0
	Fn2831(m, l, J, J)
	a = m.M
	aJ = J
	aK = 1804
	goto O
D:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		e = aG
		goto b
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	e = aI
	goto b
F:
	bl = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	c = bl
	goto G
J:
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = as + 1
P:
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
Q:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	p = G
	I = H
	aw = b + 56
	ax = 2
	goto K
L:
	bu = m.Env.PyObject_SetAttr(m, l, aC, aB)
	a = m.M
	aE = bu
	goto M
}
func Fn3517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aJ, b, L, o, N, x, O, y, P, z, Q, aK, R, aL, A int32
	var S, B, T, C, U, p, aM, aN, aO, aP, V, aQ, W, X, D, E int32
	var aR, F, G, d, e, aS, aT, aU, aV, Y, Z, aW, aX, f, aY, H int32
	var aZ, h, aa, ab, a0, a1, a2, ac, c, ad, a3, a4, i, ae, af, a5 int32
	var a6, I, J, ag, ah, ai, aj, j, ak, g, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, k, q, aw, ax, r, ay, az, s, aA, aB, l int32
	var t, a7, a8, a9, u, aC, aD, v, aE, aF, w, aG, aH, aI, n int32
	var ba, bb int64
	_, _ = aO, a9
	K = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == K {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto l
	}
	N = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 48952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 20997
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+99579, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aI = m.G1
	Fn3334(m, aI+48938, 595, aI+2103)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 48952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 20997
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, t+99579, b+32)
	a = m.M
	goto c
x:
	l = e + 2
	goto b
y:
	l = e + 3
	goto b
z:
	l = l2 + E
	goto b
f:
	Z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[45])))
	H = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[46])))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aY, H, aZ)
	a = m.M
	if h == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		c = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
	c = h
o:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	i = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483645), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if i == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G23
	if a5 == a6 {
		goto D
	}
	j = c
	ak = b + 68
	g = 0
	al = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	am = Fn3320(m, j, ak, al)
	a = m.M
	if g == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if am == 0 {
		goto a
	}
	k = am
F:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		n = k
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		n = k
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = k
	goto e
s:
	W = 3
	X = l2 & W
	if X == W {
		G = l2
		goto G
	}
	D = b + 80 + l2<<2
	E = 0
H:
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if aR == 0 {
		goto z
	}
	F = E + 1
	if X^F != 3 {
		D = D + 4
		E = F
		goto H
	}
	G = l2 + F
G:
	if uint32(l2) < 3 {
		goto f
	}
	d = b + 80 + G<<2
	e = G
I:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS == 0 {
		l = e
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aT != 0 {
		goto J
	}
	l = e + 1
	goto b
u:
	aP = m.G1
	V = 0
	aQ = Fn3419(m, l3, N, b+64, b+80, l2, o, aP+48952, V)
	a = m.M
	if aQ < V {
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
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aK = m.G1
	R = 0
	aL = Fn3419(m, l3, N, b+64, b+80, l2, o, aK+48952, R)
	a = m.M
	if aL < R {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
J:
	aU = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aU == 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aV == 0 {
		goto y
	}
	Y = e + 4
	if Y != 3 {
		d = d + 16
		e = Y
		goto I
	}
	goto f
a:
	av = m.G1
	Fn3334(m, av+48938, 603, av+2103)
	a = m.M
	k = 0
	goto F
A:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto Q
	}
	a0 = m.G18
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, ab, a1)
	a = m.M
	if a2 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ac = Fn3337(m, H)
	a = m.M
	if ac == 0 {
		goto a
	}
	c = ac
	goto o
C:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
D:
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
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = I
	ak = b + 64
	g = J
	al = 2
	goto E
}
func Fn3895(m *base.Module) int32 {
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
	W = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	y = Fn3915(m, b+60, b+64, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53]))) = y
	if y == 0 {
		goto a
	}
	d = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	z = Fn3915(m, b+56, b+64, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64]))) = z
	if z == 0 {
		goto a
	}
	q = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[66])))
	A = Fn3915(m, b+52, b+64, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67]))) = A
	if A == 0 {
		goto a
	}
	j = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	B = Fn3915(m, b+48, b+64, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72]))) = B
	if B == 0 {
		goto a
	}
	k = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	bK = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = base.I64_rotl(bK, int64(32))
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	C = Fn3915(m, b+44, b+64, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77]))) = C
	if C == 0 {
		goto a
	}
	r = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50])))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[79])))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[80])))
	D = Fn3915(m, b+40, b+64, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[81]))) = D
	if D == 0 {
		goto a
	}
	e = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	bL = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	E = Fn3915(m, b+36, b+64, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = E
	if E == 0 {
		goto a
	}
	f = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	F = Fn3915(m, b+32, b+64, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	G = Fn3915(m, b+28, b+64, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	H = Fn3915(m, b+24, b+64, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105]))) = H
	if H == 0 {
		goto a
	}
	s = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[50])))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[107])))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108])))
	I = Fn3915(m, b+20, b+64, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109]))) = I
	if I == 0 {
		goto a
	}
	l = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112])))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	J = Fn3915(m, b+16, b+64, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114]))) = J
	if J == 0 {
		goto a
	}
	g = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	K = Fn3915(m, b+12, b+64, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121]))) = K
	if K == 0 {
		goto a
	}
	n = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	L = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	N = Fn3915(m, b+8, b+64, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126]))) = N
	if N == 0 {
		goto a
	}
	t = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	bA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[50])))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[128])))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[129])))
	O = Fn3915(m, b+4, b+64, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[130]))) = O
	if O == 0 {
		goto a
	}
	o = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	P = Fn3915(m, b, b+64, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136]))) = P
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
func Fn4640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aI, b, aJ, u, v, B, aK, aL, k, o, aM, aN, aO, p, C int32
	var c, aP, D, aQ, E, aR, q, aS, aT, aU, F, G, aV, d, H, aW int32
	var aX, aY, aZ, I, J, K, L, N, O, P, Q, a0, w, a1, l, R int32
	var S, a2, a3, a4, T, U, V, W, h, a5, X, a6, Y, a7, a8, e int32
	var r, Z, aa, a9, ba, s, ab, x, ac, ad, ae, af, ag, bb, ah, bc int32
	var ai, bd, be, f, aj, ak, al, bf, bg, t, am, y, an, ao, ap, aq int32
	var ar, bh, as, bi, at, bj, bk, bl, bm, au, av, aw, ax, ay, az, g int32
	var aA, aB, aC, aD, aE, z, i, j, aF, aG, aH, n int32
	var bn int64
	_, _ = aO, aU
	A = 0
	aI = m.G0
	b = aI - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	aJ = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	if l3 == A {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 51614
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 100125
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+99579, b)
	a = m.M
b:
	aH = m.G1
	Fn4474(m, aH+51598, 801, aH+858)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
k:
	H = 805
	if d == 0 {
		g = H
		goto a
	}
	aW = m.G9
	if d == aW {
		goto l
	}
	aX = m.G10
	if d == aX {
		goto l
	}
	aY = m.G5
	if d != aY {
		goto u
	}
l:
	aZ = m.G9
	J = base.B2i32(d == aZ)
v:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if J == 0 {
		goto w
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		i = c
		j = N
		goto c
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	i = c
	j = P
c:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		n = j
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		n = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = j
	goto d
x:
	aV = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	d = aV
	goto k
y:
	if k == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
e:
	aP = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[138])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if E == 0 {
		goto x
	}
	aR = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	d = aR
	goto k
i:
	if l2 != 1 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	c = p
	goto e
j:
	aK = m.G1
	aL = Fn4553(m, l3, l1+l2<<2, b+56, b+52, l2, u, aK+51614)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL < 0 {
		goto y
	}
	if l2 != 0 {
		c = k
		goto e
	}
	if k != 0 {
		c = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 51614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 100125
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, o+99579, b+32)
	a = m.M
	goto b
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto j
n:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4474(m, aD+51598, aC, aD+858)
	a = m.M
	z = 0
	if aE == z {
		n = z
		goto d
	}
	i = aE
	j = z
	goto c
a:
	aA = m.G1
	Fn4474(m, aA+51598, g, aA+858)
	a = m.M
	i = c
	j = 0
	goto c
f:
	a5 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[141])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if Y == 0 {
		goto B
	}
	a7 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, h, X)
	a = m.M
	e = a7
C:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto D
	}
	if 1073741823 < r {
		goto o
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	s = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto g
	}
	x = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		ad = x
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac
F:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if s != 0 {
		goto G
	}
	g = 807
	goto a
H:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		g = H
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	W = 805
	if V != 0 {
		g = W
		goto a
	}
	aB = d
	aC = W
	goto n
u:
	I = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if I < 0 {
		goto H
	}
	J = I
	goto v
w:
	Q = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[139])))
	w = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[140])))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a0, w, a1)
	a = m.M
	if l == 0 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		h = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	h = l
	goto f
I:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto p
	}
	a2 = m.G18
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, S, a3)
	a = m.M
	if a4 != 0 {
		goto J
	}
	g = 807
	goto a
p:
	T = Fn4498(m, w)
	a = m.M
	if T != 0 {
		h = T
		goto f
	}
	g = 807
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
B:
	a8 = m.Env.PyObject_GetAttr(m, h, X)
	a = m.M
	e = a8
	goto C
D:
	if r <= 1073741823 {
		goto K
	}
	g = 807
	goto a
G:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	bb = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[143])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ai == 0 {
		goto L
	}
	bd = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	f = bd
M:
	aj = 808
	if f == 0 {
		g = aj
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
N:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	t = m.Env.PyObject_VectorcallMethod(m, bg, b+56, int32(-2147483647), al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto h
	}
	y = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		ao = y
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto h
	}
	ao = an
O:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if t == 0 {
		g = aj
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	bh = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[143])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bi)+76))
	if at == 0 {
		goto P
	}
	bj = m.G5
	bk = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, as, bj)
	a = m.M
	au = bk
Q:
	if 0 <= au {
		goto R
	}
	g = 809
	goto a
L:
	be = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	f = be
	goto M
P:
	bl = m.G5
	bm = m.Env.PyObject_SetAttr(m, c, as, bl)
	a = m.M
	au = bm
	goto Q
R:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		i = c
		j = av
		goto c
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	i = c
	j = ax
	goto c
K:
	ay = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	az = 807
	if ay == 0 {
		aB = h
		aC = az
		goto n
	}
	g = az
	goto a
}
func Fn6159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, G, b, H, k, l, q, I, J, d, f, K, L, N, g, r int32
	var c, O, P, Q, s, R, t, S, h, T, U, V, u, v, W, e int32
	var w, x, y, X, Y, Z, z, aa, A, ab, B, ac, ad, n, o, C int32
	var i, D, E, F, j int32
	var ae int64
	_, _ = N, V
	p = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	H = m.G1
	ae = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	if l3 == p {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 62088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, h+99579, b)
	a = m.M
a:
	F = m.G1
	Fn6036(m, F+61984, 66, F+816)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
	goto c
d:
	C = m.G1
	Fn6036(m, C+61984, o, C+816)
	a = m.M
	i = 0
	goto g
h:
	aa = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[147])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if B == 0 {
		goto m
	}
	ac = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	n = ac
n:
	if n != 0 {
		i = n
		goto g
	}
	o = 69
	goto d
i:
	w = 68
	if e == 0 {
		o = w
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto j
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	X = m.G5
	if e != X {
		goto h
	}
	Y = m.G37
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	z = 0
	Fn6069(m, Z, z, z)
	a = m.M
	o = w
	goto d
o:
	W = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = W
	goto i
p:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[146])))
	if P == 0 {
		goto h
	}
	Q = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[147])))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if t == 0 {
		goto o
	}
	S = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = S
	goto i
e:
	if l2 != 1 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	c = g
	goto b
f:
	I = m.G1
	J = Fn6142(m, l3, l1+l2<<2, b+64, b+76, l2, k, I+62088)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J < 0 {
		goto p
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 62088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+99579, b+32)
	a = m.M
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto f
m:
	ad = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	n = ad
	goto n
}
func Fn6476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, L, aI, q, N, A, O, B, P, aJ, aK, C, Q, D, R int32
	var r, aL, aM, aN, aO, aP, S, E, F, T, aQ, U, V, G, g, h int32
	var aR, aS, aT, aU, W, X, k, aV, H, aW, l, Y, Z, aX, aY, aZ int32
	var aa, d, a0, ab, a1, ac, a2, a3, c, s, ad, a4, ae, a5, af, a6 int32
	var a7, i, a8, a9, I, J, ag, ah, ai, aj, n, ak, j, al, ba, e int32
	var am, an, ao, ap, aq, ar, bb, bc, t, u, as, at, au, av, aw, K int32
	var ax, f, v, ay, az, w, aA, aB, o, x, bd, be, bf, y, aC, aD int32
	var z, aE, aF, aG, p int32
	var bg int64
	_, _ = aN, bf
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	L = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	bg = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 4352
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 20997
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+99579, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aG = m.G1
	Fn6339(m, aG+4302, 246, aG+1169)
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
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 4352
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 20997
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, x+99579, b+32)
	a = m.M
	goto c
w:
	o = g + 2
	goto b
x:
	o = g + 3
	goto b
f:
	X = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aV = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[150])))
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[151])))
	aW = *(*int32)(unsafe.Add(a, uint32(H)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aV, H, aW)
	a = m.M
	if l == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		d = l
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	d = l
n:
	a0 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[152])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ac == 0 {
		goto z
	}
	a2 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	c = a2
A:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto B
	}
	if 1073741823 < s {
		goto o
	}
	ad = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[153])))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if af == 0 {
		goto C
	}
	a6 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	i = a6
D:
	if i == 0 {
		goto E
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G23
	if a8 == a9 {
		goto F
	}
	n = c
	ak = b + 64 | 4
	j = 0
	al = -2147483645
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	e = Fn6366(m, n, ak, al)
	a = m.M
	if j == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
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
	if e == 0 {
		goto a
	}
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[154])))
	t = m.Env.PyUnicode_Join(m, bc, e)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if t == 0 {
		goto H
	}
	if 1073741823 < u {
		f = t
		goto i
	}
	as = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		f = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = t
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = f
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		p = f
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = f
	goto e
r:
	S = (2 - l2) & 3
	if S == 0 {
		G = l2
		goto I
	}
	E = l2
	F = b + 56 + l2<<2
	T = S
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if aQ == 0 {
		o = E
		goto b
	}
	U = E + 1
	V = T + -1
	if V != 0 {
		E = U
		F = F + 4
		T = V
		goto J
	}
	G = U
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = G
	h = b + 56 + G<<2
K:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if aR == 0 {
		o = g
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aS != 0 {
		goto L
	}
	o = g + 1
	goto b
t:
	aO = m.G1
	aP = Fn6448(m, l3, N, b+64, b+56, l2, q, aO+4352)
	a = m.M
	if aP < 0 {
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
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aJ = m.G1
	aK = Fn6448(m, l3, N, b+64, b+56, l2, q, aJ+4352)
	a = m.M
	if aK < 0 {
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
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
L:
	aT = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aT == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aU == 0 {
		goto x
	}
	W = g + 4
	if W != 2 {
		g = W
		h = h + 16
		goto K
	}
	goto f
a:
	ax = m.G1
	Fn6339(m, ax+4302, 247, ax+1169)
	a = m.M
	f = 0
	goto i
y:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto Q
	}
	aX = m.G18
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Z, aY)
	a = m.M
	if aZ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	aa = Fn6382(m, H)
	a = m.M
	if aa == 0 {
		goto a
	}
	d = aa
	goto n
z:
	a3 = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	c = a3
	goto A
k:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto a
E:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	K = c
	goto k
B:
	if 1073741823 < s {
		goto a
	}
	au = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au == 0 {
		K = d
		goto k
	}
	goto a
C:
	a7 = m.Env.PyObject_GetAttr(m, k, ae)
	a = m.M
	i = a7
	goto D
F:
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
	n = I
	ak = b + 64
	j = J
	al = 4
	goto G
H:
	if 1073741823 < u {
		goto a
	}
	at = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at == 0 {
		K = e
		goto k
	}
	goto a
	goto a
}
func Fn6478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a6 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 51923
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, o+99579, b)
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
	Fn6339(m, aG+51873, 258, aG+1169)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 51923
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 20997
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, s+99579, b+32)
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
	aU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[150])))
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[157])))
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
	a0 = m.G23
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
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	f = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[160])))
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
	aO = Fn6448(m, l3, N, b+64, b+80, l2, n, aN+51923)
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
	aJ = Fn6448(m, l3, N, b+64, b+80, l2, n, aI+51923)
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
	Fn6339(m, at+51873, 259, at+1169)
	a = m.M
	j = 0
	goto F
A:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto Q
	}
	aW = m.G18
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, Z, aX)
	a = m.M
	if aY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	aa = Fn6382(m, G)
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
func Fn7333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, a4, b, g, a5, a6, Y, a7, a8, a9, ba, Z, J, bb, aa, bc int32
	var bd, c, K, ab, o, ac, be, bf, l, ad, ae, af, ag, ah, ai, aj int32
	var bg, bh, ak, al, am, an, e, p, i, L, ao, bi, ap, bj, aq, bk int32
	var bl, f, ar, as, q, N, at, au, bm, O, av, y, aw, ax, n, ay int32
	var az, bn, bo, j, aA, aB, bp, P, bq, Q, aC, aD, z, aE, aF, k int32
	var aG, h, aH, aI, br, bs, bt, bu, bv, bw, bx, by, bz, r, aJ, aK int32
	var aL, aM, aN, aO, R, aP, aQ, aR, S, aS, aT, bA, A, B, C, s int32
	var D, E, F, aU, aV, t, u, v, aW, aX, T, U, V, aY, w, x int32
	var G, H, aZ, a0, d, bB, a1, I, W, bC, a2, a3 int32
	X = 0
	a4 = m.G0
	b = a4 - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a5 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		a2 = b
		a3 = X
	}
z:
	m.G0 = a2 + 16
	return a3
k:
	bC = *(*int32)(unsafe.Add(a, uint32(W)+12))
	a2 = W
	a3 = bC
	goto z
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7114(m, l0)
	a = m.M
	W = I
	goto k
a:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bB == 0 {
		I = b
		goto c
	}
	Fn7306(m, 0)
	a = m.M
	a1 = m.G1
	Fn7086(m, a1+12123, d, a1+964)
	a = m.M
	I = b
	goto c
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		d = G
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		d = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = G
	goto a
d:
	if x == 0 {
		d = w
		goto a
	}
	G = w
	H = x
	goto l
m:
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aY
	if aY != 0 {
		w = U
		x = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	w = U
	x = V
	goto d
e:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		w = u
		x = v
		goto d
	}
	aX = aW
	T = t
	U = u
	V = v
	goto m
g:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if D == 0 {
		w = E
		x = F
		goto d
	}
	t = D
	u = E
	v = F
	goto e
f:
	s = A
	D = 0
	E = B
	F = C
	goto g
b:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		I = b
		goto c
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aT + 1
	I = b
	goto c
A:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		d = K
		goto a
	}
	S = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S == 0 {
		goto B
	}
	aX = S
	T = c
	U = 357
	V = 0
	goto m
y:
	if l2 != 0 {
		goto b
	}
	d = 359
	goto a
x:
	a6 = m.G5
	if l2 == a6 {
		goto C
	}
	Y = 356
	if l2 == 0 {
		d = Y
		goto a
	}
	a7 = m.G1
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+54604)
	a = m.M
	d = Y
	goto a
C:
	ba = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[161])))
	J = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if aa == 0 {
		goto D
	}
	bc = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, J, Z)
	a = m.M
	c = bc
E:
	K = 357
	if c == 0 {
		d = K
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
F:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	ac = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	l = m.Env.PyObject_VectorcallMethod(m, bf, b, int32(-2147483645), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if l == 0 {
		d = K
		goto a
	}
	aj = 0
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[164])))
	ak = m.Env.PySequence_Contains(m, l, bh)
	a = m.M
	if aj <= ak {
		goto G
	}
	A = l
	B = 357
	C = aj
	goto f
D:
	bd = m.Env.PyObject_GetAttr(m, J, Z)
	a = m.M
	c = bd
	goto E
G:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ak != 1 {
		goto b
	}
	an = 0
	e = m.Env.PyList_New(m, an)
	a = m.M
	if e == 0 {
		d = 358
		goto a
	}
	p = 358
	i = m.Env.PyList_New(m, int32(1))
	a = m.M
	if i == 0 {
		A = e
		B = p
		C = an
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		ap = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
	bi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = bi
H:
	bj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ap
	aq = 0
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bl = m.Env.PyList_Extend(m, i, bk)
	a = m.M
	if bl < aq {
		s = e
		D = i
		E = p
		F = aq
		goto g
	}
	f = m.Env.PyList_AsTuple(m, i)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if f == 0 {
		A = e
		B = p
		C = 0
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	if q == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	N = f + 16
	at = -1
I:
	au = at + 1
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bm <= au {
		goto J
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
K:
	y = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = O
	if y == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ay + 1
L:
	az = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	j = m.Env.PyObject_VectorcallMethod(m, bo, b, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if j == 0 {
		A = e
		B = p
		C = f
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bp <= P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P + 1
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bq+P<<2))) = j
	z = 0
j:
	if z != 0 {
		s = e
		D = j
		E = p
		F = f
		goto g
	}
	N = N + 4
	at = au
	goto I
J:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	k = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG + 1
N:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto O
	}
	G = 359
	H = k
	goto l
M:
	Q = m.Env.PyList_Append(m, e, j)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		z = Q
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		z = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	z = Q
	goto j
O:
	aH = 359
	aI = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[167])))
	bs = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[164])))
	bt = m.Env.PyDict_SetItem(m, h, br, bs)
	a = m.M
	if bt < 0 {
		t = h
		u = aH
		v = k
		goto e
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[168])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bx = m.Env.PyDict_SetItem(m, h, bv, bw)
	a = m.M
	if bx < 0 {
		t = h
		u = aH
		v = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	r = m.Env.PyObject_VectorcallMethod(m, bz, b, int32(-2147483646), int32(0))
	a = m.M
	Fn7063(m, k)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aL = 359
	if r == 0 {
		d = aL
		goto a
	}
	aM = Fn7314(m, l0, r, b+12)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if aM == 1 {
		goto P
	}
	if aM != 0 {
		d = aL
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aQ
	if aQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto b
P:
	Fn7125(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	W = b
	goto k
B:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = c
	u = 357
	v = 0
	goto e
}
func Fn7952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7759(m, l0)
	a = m.M
	goto i
a:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bw == 0 {
		goto c
	}
	aJ = m.G1
	Fn7955(m)
	a = m.M
	Fn7746(m, aJ+33438, c, aJ+2212)
	a = m.M
	goto c
w:
	Fn7769(m, l0+16)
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
	aX = m.G23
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
	U = Fn7744(m, l, R, S, T)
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
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+54604)
	a = m.M
	c = H
	goto a
A:
	I = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[170])))
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[171])))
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
	aT = m.G18
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, K, aU)
	a = m.M
	if aV != 0 {
		goto C
	}
	c = 59
	goto a
k:
	L = Fn7753(m, u)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[172])))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[173])))
	a3 = m.Env.PyDict_SetItem(m, d, a1, a2)
	a = m.M
	if a3 < 0 {
		goto b
	}
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[174])))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[175])))
	a6 = m.Env.PyDict_SetItem(m, d, a4, a5)
	a = m.M
	if a6 < 0 {
		goto b
	}
	ab = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[176])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[177])))
	a9 = m.Env.PyDict_SetItem(m, d, a7, a8)
	a = m.M
	if a9 < 0 {
		goto b
	}
	ac = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[178])))
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[179])))
	bc = m.Env.PyDict_SetItem(m, d, ba, bb)
	a = m.M
	if bc < 0 {
		goto b
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	x = Fn7740(m, n+775952, 8, bd, e, be, bf, bg)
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
	bh = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[170])))
	y = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[183])))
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
	bn = m.G23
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
	h = Fn7744(m, q, an, ao, ap)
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
	br = m.G23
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
	s = Fn7744(m, r, ay, az, 0)
	a = m.M
	Fn7707(m, E)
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
	aC = Fn7954(m, l0, s, b+28)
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
	bj = m.G18
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, af, bk)
	a = m.M
	if bl != 0 {
		goto K
	}
	c = 65
	goto a
q:
	ag = Fn7753(m, y)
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
func Fn9090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bg = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[184])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 89989
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 100125
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+99579, b)
	a = m.M
a:
	aE = m.G1
	Fn8917(m, aE+89855, 534, aE+2374)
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[186])))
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
	Fn8917(m, az+89855, h, az+2374)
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
	F = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[185])))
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
	aI = Fn9042(m, l3, l1+l2<<2, b+64, b+60, l2, x, aH+89989)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 89989
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 100125
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+99579, b+32)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[187])))
	z = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[188])))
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
	X = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[189])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[190])))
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
	bd = m.G23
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
	v = Fn8911(m, n, ag, ah)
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
	Fn8917(m, R+89855, 535, R+2374)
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
	a1 = m.G18
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, V, a2)
	a = m.M
	if a3 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn8930(m, z)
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
func Fn9093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[184])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 100125
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+99579, b)
	a = m.M
b:
	aO = m.G1
	Fn8917(m, aO+83011, 560, aO+2374)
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
	Fn8892(m, g)
	a = m.M
	Fn8892(m, i)
	a = m.M
	aJ = m.G1
	Fn8917(m, aJ+83011, h, aJ+2374)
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
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[191])))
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
	aS = Fn9042(m, l3, l1+l2<<2, b+64, b+60, l2, F, aR+84038)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 100125
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+99579, b+32)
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
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[192])))
	if X == a3 {
		goto A
	}
	a5 = m.G33
	if X != a5 {
		goto B
	}
A:
	a6 = Fn9094(m, k, Y)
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
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[193])))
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
	bc = m.G14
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
	bd = m.G12
	if J != bd {
		goto K
	}
	be = m.G12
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
	bh = m.G34
	if J == bh {
		bi = m.G34
		bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
		bk = m.T0[bj].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		z = bk
		goto m
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[194])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[194])))
	br = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bs = m.G14
	if br == bs {
		f = B
		goto n
	}
	ai = Fn9092(m, B, bq)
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
	bt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[197])))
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
	by = *(*int32)(unsafe.Add(a, uint32(C+497696+L<<2)))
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
	bD = m.G24
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+44540)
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
func Fn9141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	bm = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[199])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 50052
	a0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	T = h + 4790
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
	V = h + 20997
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, h+99579, b)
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
	Fn8917(m, Y+50022, 908, Y+2374)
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
	Fn8917(m, aG+50022, f, aG+2374)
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
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[201])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[200])))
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
	ae = Fn9111(m, j, g)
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
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[202])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[203])))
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
	aO = Fn9042(m, l3, l1+l2<<2, b+56, b+72, l2, w, aN+50052)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 50052
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 100125
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, l+99579, b+32)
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
	R = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[203])))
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
	T = h + 5543
	goto x
y:
	U = 1
	goto z
A:
	V = h + 100125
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
	am = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[203])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[201])))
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
func Fn9163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	bb = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[206])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 71290
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 20997
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, l+99579, b)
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
	Fn8917(m, aI+70995, 1049, aI+2374)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 71290
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 20997
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+99579, b+32)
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
	aa = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[207])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[186])))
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
	Fn8917(m, ar+70995, h, ar+2374)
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
	aS = Fn9042(m, l3, J, b+64, b+96, l2, k, aR+71290)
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
	aN = Fn9042(m, l3, J, b+64, b+96, l2, k, aM+71290)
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
func Fn9532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aC, b, aD, w, x, D, y, aE, aF, g, r, aG, aH, aI, s int32
	var E, d, aJ, F, aK, G, aL, aM, c, aN, H, I, aO, aP, aQ, aR int32
	var aS, J, z, aT, K, L, aU, aV, aW, aX, N, aY, j, O, P, aZ int32
	var Q, a0, R, a1, S, T, a2, U, a3, V, a4, a5, f, W, X, Y int32
	var a6, a7, t, Z, A, aa, ab, ac, ad, ae, a8, h, a9, ba, af, ag int32
	var ah, u, bb, bc, k, ai, aj, bd, be, bf, ak, bg, al, bh, bi, i int32
	var bj, bk, am, an, ao, ap, bl, bm, aq, ar, as, l, n, at, au, e int32
	var av, B, aw, o, p, ax, ay, az, aA, v, bn, bo, bp, aB, q int32
	var bq int64
	var br, bs float64
	_, _ = aI, bp
	C = 0
	aC = m.G0
	b = aC - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	aD = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	if l3 == C {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 30432
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, v+99579, b)
	a = m.M
b:
	aB = m.G1
	Fn9343(m, aB+30414, 744, aB+2269)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
v:
	if g == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
c:
	aJ = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[209])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if G == 0 {
		goto w
	}
	aL = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	c = aL
x:
	if c != 0 {
		goto y
	}
	e = 745
a:
	av = m.G1
	Fn9343(m, av+30414, e, av+2269)
	a = m.M
	B = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw == B {
		q = B
		goto d
	}
	o = aw
	p = B
k:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		q = p
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		q = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = p
	goto d
i:
	if l2 != 1 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	d = s
	goto c
j:
	y = 0
	aE = m.G1
	aF = Fn9435(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, aE+30432, y)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aF < y {
		goto v
	}
	if l2 != 0 {
		d = g
		goto c
	}
	if g != 0 {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 30432
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 100125
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+99579, b+32)
	a = m.M
	goto b
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto j
g:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		e = n
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
l:
	if h != 0 {
		goto B
	}
	e = 749
	goto a
C:
	a8 = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	h = a8
	goto l
w:
	aM = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	c = aM
	goto x
y:
	aN = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[210])))
	if c == H {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = m.G12
	if I != aO {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP&-6 != 10 {
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = base.B2i32(aQ == 1)
n:
	if z != 0 {
		goto m
	}
E:
	aT = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[211])))
	if c != K {
		goto F
	}
	j = 1
e:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if j != 0 {
		goto f
	}
	aZ = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[209])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if R == 0 {
		goto C
	}
	a1 = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	h = a1
	goto l
f:
	a2 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[212])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if V == 0 {
		goto G
	}
	a4 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, d, U)
	a = m.M
	f = a4
H:
	W = 747
	if f == 0 {
		e = W
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
I:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	t = m.Env.PyObject_VectorcallMethod(m, a7, b+56, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto h
	}
	A = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		ab = A
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa
J:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if t == 0 {
		e = W
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
K:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = base.B2i32(aY == 1)
	goto e
p:
	l = c
	n = 745
	goto g
D:
	aR = m.G34
	if I == aR {
		br = *(*float64)(unsafe.Add(a, uint32(c)+8))
		z = base.F64_eq(br, float64(-1))
		goto n
	}
	aS = m.Env.PyObject_RichCompare(m, c, H, int32(2))
	a = m.M
	J = Fn9466(m, aS)
	a = m.M
	if J < 0 {
		goto p
	}
	z = J
	goto n
F:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G12
	if L != aU {
		goto L
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aV&-6 == 8 {
		goto K
	}
	j = 0
	goto e
L:
	aW = m.G34
	if L == aW {
		bs = *(*float64)(unsafe.Add(a, uint32(c)+8))
		j = base.F64_eq(bs, float64(1))
		goto e
	}
	aX = m.Env.PyObject_RichCompare(m, c, K, int32(2))
	a = m.M
	N = Fn9466(m, aX)
	a = m.M
	if 0 <= N {
		j = N
		goto e
	}
	goto p
G:
	a5 = m.Env.PyObject_GetAttr(m, d, U)
	a = m.M
	f = a5
	goto H
B:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[214])))
	af = Fn9507(m, h, ba)
	a = m.M
	if !(0 <= af) {
		l = h
		n = 749
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if af == 0 {
		goto M
	}
	u = 750
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[215])))
	k = Fn9347(m, bc)
	a = m.M
	if k == 0 {
		e = u
		goto a
	}
	Fn9469(m, k, 0)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		e = u
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		e = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = u
	goto a
M:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[216])))
	if be == 0 {
		goto r
	}
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[209])))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if al == 0 {
		goto N
	}
	bh = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, ak)
	a = m.M
	i = bh
O:
	if i != 0 {
		goto P
	}
	e = 751
	goto a
r:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		o = d
		p = aq
		goto k
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	o = d
	p = as
	goto k
N:
	bi = m.Env.PyObject_GetAttr(m, d, ak)
	a = m.M
	i = bi
	goto O
P:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[214])))
	am = 0
	an = Fn9480(m, i, bk, am)
	a = m.M
	if !(am <= an) {
		l = i
		n = 751
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if an != 0 {
		goto r
	}
	bl = m.G37
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	Fn9469(m, bm, 0)
	a = m.M
	e = 751
	goto a
}
func Fn9832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bv, d, c, bw, bx, by, bz, bA, g, ai, bB, bC, bD, x, bE, bF int32
	var aj, ak, y, bG, al, z, A, T, am, an, bH, h, U, f, bI, ao int32
	var bJ, V, ap, W, aq, X, ar, Y, as, o, Z, at, au, bK, bL, bM int32
	var av, aw, ax, p, ay, az, aA, aB, aC, aD, b, q, aE, aF, bN, bO int32
	var aG, aH, B, aI, bP, aJ, aa, aK, aL, r, bQ, bR, bS, bT, ab, aM int32
	var aN, bU, bV, bW, C, aO, ac, aP, aQ, aR, ad, s, t, aS, aT, e int32
	var aU, aV, bX, ae, i, u, aW, bY, bZ, aX, aY, aZ, a0, a1, v, w int32
	var D, a2, a3, E, a4, a5, af, a6, b0, a7, F, a8, a9, ba, bb, bc int32
	var b1, bd, be, b2, b3, b4, bf, bg, bh, bi, G, bj, H, I, J, K int32
	var L, N, O, P, Q, R, bk, bl, j, k, l, n, bm, bn, bo, bp int32
	var bq, br, bs, bt, ag, b5, bu, S, ah int32
	_, _, _, _ = bD, bT, bW, b4
	bv = m.G0
	d = bv - 64
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bw {
	case 0:
		goto E
	case 1:
		goto F
	default:
		ah = 0
	}
o:
	m.G0 = d + 64
	return ah
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9724(m, l0)
	a = m.M
	ah = S
	goto o
a:
	ag = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b5 == ag {
		S = ag
		goto b
	}
	bu = m.G1
	Fn9829(m)
	a = m.M
	Fn9711(m, bu+25400, 229, bu+1923)
	a = m.M
	S = ag
	goto b
c:
	if j == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if k == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if n == 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
p:
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		j = N
		k = P
		l = Q
		n = R
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		j = N
		k = P
		l = Q
		n = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	j = N
	k = P
	l = Q
	n = R
	goto c
j:
	if I == 0 {
		j = H
		k = J
		l = K
		n = L
		goto c
	}
	N = H
	O = I
	P = J
	Q = K
	R = L
	goto p
d:
	bj = 0
	H = b
	I = q
	J = bj
	K = bj
	L = G
	goto j
q:
	H = 0
	I = bf
	J = bg
	K = bh
	L = bi
	goto j
r:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = m.G32
	if aF == bN {
		goto G
	}
	bO = m.G31
	if aF != bO {
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aG != 2 {
		r = aG
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		aJ = aH
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aI + 1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJ = bP
I:
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aK <= 1073741823 {
		aQ = aK
		aR = B
		ad = aa
		goto t
	}
	s = B
	t = aa
u:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		v = s
		w = t
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT == 0 {
		aZ = b
		a0 = s
		a1 = t
		goto v
	}
	v = s
	w = t
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if D == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	if E == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a6 {
		a7 = af
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a6 + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = b0
J:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ah = a7
	goto o
f:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		S = aA
		goto b
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	S = aC
	goto b
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	p = o
	goto f
x:
	ax = 0
	bf = av
	bg = ax
	bh = ax
	bi = aw
	goto q
y:
	at = m.T0[Z].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if at != 0 {
		aD = as
		b = at
		q = o
		aE = Z
		goto r
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		p = o
		goto f
	}
	bK = m.G27
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = Fn9737(m, au, bL)
	a = m.M
	if bM != 0 {
		goto K
	}
	av = o
	aw = 0
	goto x
n:
	bI = m.G31
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if U != bI {
		goto L
	}
	if ao <= h {
		p = f
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(bJ+h<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if ap < 1073741824 {
		X = V
		ar = ap
		goto z
	}
	Y = V
A:
	aD = h + 1
	b = Y
	q = f
	aE = 0
	goto r
F:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	if l2 == T {
		av = A
		aw = T
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if an != 0 {
		as = am
		o = A
		Z = an
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = am
	U = bH
	f = A
	goto n
E:
	bx = m.G5
	if l2 == bx {
		goto M
	}
	if l2 == 0 {
		goto a
	}
	by = m.G1
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+25810)
	a = m.M
	goto a
M:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		ai = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = ai + 93017
		bB = m.G39
		bC = *(*int32)(unsafe.Add(a, uint32(bB)))
		bD = m.Env.PyErr_Format(m, bC, ai+7102, d)
		a = m.M
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = m.G31
	if x == bE {
		goto N
	}
	bF = m.G32
	if x != bF {
		goto O
	}
N:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		h = aj
		U = x
		f = g
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ak + 1
	h = aj
	U = x
	f = g
	goto n
O:
	y = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if y == 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bG)+112))
	if al != 0 {
		as = -1
		o = y
		Z = al
		goto y
	}
	z = 0
	N = z
	O = y
	P = z
	Q = z
	R = z
	goto p
z:
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
	Y = X
	goto A
L:
	if ao <= h {
		p = f
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(f+h<<2+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		Y = W
		goto A
	}
	X = W
	ar = aq
	goto z
B:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto C
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	b1 = Fn9835(m)
	a = m.M
	if b1 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ba
	bd = m.G1
	if i != 0 {
		goto Q
	}
	be = 20997
R:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bd + be
	b2 = m.G26
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, bd+42843, d+48)
	a = m.M
P:
	bf = q
	bg = i
	bh = 0
	bi = 0
	goto q
v:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	v = a0
	w = a1
	goto e
H:
	e = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if e != 0 {
		goto S
	}
	G = 0
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
	s = aR
	t = ad
	goto u
T:
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aO + 1
U:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741824 <= aP {
		s = C
		t = ac
		goto u
	}
	aQ = aP
	aR = C
	ad = ac
	goto t
s:
	if r < 3 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	bQ = m.G1
	bR = m.G26
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, bQ+99663, d+16)
	a = m.M
	G = 0
	goto d
G:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL == 2 {
		goto T
	}
	r = aL
	goto s
V:
	ab = 0
	if r < ab {
		G = ab
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	aM = m.G1
	if r != 0 {
		goto W
	}
	aN = 20997
X:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aM + aN
	bU = m.G26
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, aM+42843, d+32)
	a = m.M
	G = ab
	goto d
W:
	aN = 100125
	goto X
S:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
D:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	i = m.T0[ae].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if i == 0 {
		ba = 0
		goto B
	}
	u = m.T0[ae].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if u == 0 {
		ba = 1
		goto B
	}
	aW = 0
	bY = m.T0[ae].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bZ = Fn9834(m, bY)
	a = m.M
	if bZ < aW {
		H = aW
		I = q
		J = i
		K = u
		L = e
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		v = i
		w = u
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		v = i
		w = u
		goto e
	}
	aZ = e
	a0 = i
	a1 = u
	goto v
Q:
	be = 100125
	goto R
}
func Fn10228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[217])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 18329
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+99579, b)
	a = m.M
b:
	aM = m.G1
	Fn9973(m, aM+18316, 1203, aM+2323)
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
	Fn9973(m, aJ+18316, h, aJ+2323)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G23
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
	aE = Fn9963(m, q, aC, aD)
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
	h = 1206
	goto a
d:
	h = 1204
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[220])))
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
	a7 = m.G23
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G48
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[218])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[224])))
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
	aZ = m.G18
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn9980(m, F)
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
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[218])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[219])))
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
	aQ = Fn10103(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+18329, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 18329
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+99579, b+32)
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
	av = 1204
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
	as = 1204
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
	be = m.G18
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1206
	goto a
u:
	ap = Fn9980(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1206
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
func Fn10231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[217])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 53106
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+99579, b)
	a = m.M
b:
	aM = m.G1
	Fn9973(m, aM+53093, 1236, aM+2323)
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
	Fn9973(m, aJ+53093, h, aJ+2323)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G23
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
	aE = Fn9963(m, q, aC, aD)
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
	h = 1240
	goto a
d:
	h = 1237
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[220])))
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
	a7 = m.G23
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G48
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[218])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[226])))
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
	aZ = m.G18
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn9980(m, F)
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
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[218])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[219])))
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
	aQ = Fn10103(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+53106, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 53106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+99579, b+32)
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
	av = 1237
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
	as = 1237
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
	be = m.G18
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1240
	goto a
u:
	ap = Fn9980(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1240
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
func Fn10233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[217])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 4835
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+99579, b)
	a = m.M
b:
	aM = m.G1
	Fn9973(m, aM+4822, 1257, aM+2323)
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
	Fn9973(m, aJ+4822, h, aJ+2323)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G23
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
	aE = Fn9963(m, q, aC, aD)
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
	h = 1261
	goto a
d:
	h = 1258
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[220])))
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
	a7 = m.G23
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G48
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[218])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[228])))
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
	aZ = m.G18
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn9980(m, F)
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
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[218])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[219])))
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
	aQ = Fn10103(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+4835, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 4835
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+99579, b+32)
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
	av = 1258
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
	as = 1258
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
	be = m.G18
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1261
	goto a
u:
	ap = Fn9980(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1261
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
func Fn10235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[229])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 30631
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+99579, b)
	a = m.M
b:
	aM = m.G1
	Fn9973(m, aM+30618, 1280, aM+2323)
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
	Fn9973(m, aJ+30618, h, aJ+2323)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G23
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
	aE = Fn9963(m, q, aC, aD)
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
	h = 1284
	goto a
d:
	h = 1281
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[220])))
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
	a7 = m.G23
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G48
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[218])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[231])))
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
	aZ = m.G18
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn9980(m, F)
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
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[218])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[219])))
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
	aQ = Fn10103(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+30631, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 30631
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+99579, b+32)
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
	av = 1281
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
	as = 1281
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
	be = m.G18
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1284
	goto a
u:
	ap = Fn9980(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1284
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
func Fn10237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[232])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 60729
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+99579, b)
	a = m.M
b:
	aM = m.G1
	Fn9973(m, aM+60716, 1293, aM+2323)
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
	Fn9973(m, aJ+60716, h, aJ+2323)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G23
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
	aE = Fn9963(m, q, aC, aD)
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
	h = 1297
	goto a
d:
	h = 1294
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[220])))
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
	a7 = m.G23
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G48
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[218])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[234])))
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
	aZ = m.G18
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn9980(m, F)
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
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[218])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[219])))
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
	aQ = Fn10103(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+60729, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 60729
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+99579, b+32)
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
	av = 1294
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
	as = 1294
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
	be = m.G18
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1297
	goto a
u:
	ap = Fn9980(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1297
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
func Fn10239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[229])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5589
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+99579, b)
	a = m.M
b:
	aM = m.G1
	Fn9973(m, aM+5576, 1306, aM+2323)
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
	Fn9973(m, aJ+5576, h, aJ+2323)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G23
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
	aE = Fn9963(m, q, aC, aD)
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
	h = 1310
	goto a
d:
	h = 1307
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[220])))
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
	a7 = m.G23
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G48
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[218])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[236])))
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
	aZ = m.G18
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn9980(m, F)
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
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[218])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[219])))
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
	aQ = Fn10103(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+5589, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 5589
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+99579, b+32)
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
	av = 1307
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
	as = 1307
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
	be = m.G18
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1310
	goto a
u:
	ap = Fn9980(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1310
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
func Fn10243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[217])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 452
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+99579, b)
	a = m.M
b:
	aM = m.G1
	Fn9973(m, aM+439, 1353, aM+2323)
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
	Fn9973(m, aJ+439, h, aJ+2323)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G23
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
	aE = Fn9963(m, q, aC, aD)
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
	h = 1357
	goto a
d:
	h = 1354
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[220])))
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
	a7 = m.G23
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G48
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[218])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[238])))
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
	aZ = m.G18
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn9980(m, F)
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
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[218])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[219])))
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
	aQ = Fn10103(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+452, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 452
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+99579, b+32)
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
	av = 1354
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
	as = 1354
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
	be = m.G18
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1357
	goto a
u:
	ap = Fn9980(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1357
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
func Fn10245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[217])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 45152
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+99579, b)
	a = m.M
b:
	aM = m.G1
	Fn9973(m, aM+45139, 1368, aM+2323)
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
	Fn9973(m, aJ+45139, h, aJ+2323)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G23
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
	aE = Fn9963(m, q, aC, aD)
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
	h = 1372
	goto a
d:
	h = 1369
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[220])))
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
	a7 = m.G23
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G48
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[218])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[240])))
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
	aZ = m.G18
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn9980(m, F)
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
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[218])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[219])))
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
	aQ = Fn10103(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+45152, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 45152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+99579, b+32)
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
	av = 1369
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
	as = 1369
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
	be = m.G18
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1372
	goto a
u:
	ap = Fn9980(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1372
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
func Fn10247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[217])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 21062
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+99579, b)
	a = m.M
b:
	aM = m.G1
	Fn9973(m, aM+21049, 1383, aM+2323)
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
	Fn9973(m, aJ+21049, h, aJ+2323)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G23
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
	aE = Fn9963(m, q, aC, aD)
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
	h = 1387
	goto a
d:
	h = 1384
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[220])))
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
	a7 = m.G23
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G48
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[218])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[242])))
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
	aZ = m.G18
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn9980(m, F)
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
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[218])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[219])))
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
	aQ = Fn10103(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+21062, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 21062
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+99579, b+32)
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
	av = 1384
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
	as = 1384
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
	be = m.G18
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1387
	goto a
u:
	ap = Fn9980(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1387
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
func Fn10249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[243])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 46821
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+99579, b)
	a = m.M
b:
	aM = m.G1
	Fn9973(m, aM+46808, 1397, aM+2323)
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
	Fn9973(m, aJ+46808, h, aJ+2323)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G23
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
	aE = Fn9963(m, q, aC, aD)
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
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[220])))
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
	a7 = m.G23
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G48
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[218])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[245])))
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
	aZ = m.G18
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn9980(m, F)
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
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[218])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[219])))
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
	aQ = Fn10103(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+46821, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 46821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+99579, b+32)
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
	be = m.G18
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1401
	goto a
u:
	ap = Fn9980(m, J)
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
func Fn10776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	bn = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[247])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 87259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 20997
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+99579, b)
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
	Fn10624(m, aQ+86863, 115, aQ+2289)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 87259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 20997
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, x+99579, b+32)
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
	ac = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[248])))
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
	Fn10624(m, aF+86863, g, aF+2289)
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
	aZ = Fn10751(m, l3, S, b+56, F, b+72, l2, r, aY+87259, F)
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
	aU = Fn10751(m, l3, S, b+56, C, b+72, l2, r, aT+87259, C)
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
	be = m.G23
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
	e = Fn10622(m, n, an, ao, O)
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
		bb = Fn10777(m, c, t)
		a = m.M
		d = bb
		goto p
	}
O:
	bc = Fn10778(m, c, t)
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
	bg = m.G38
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	o = Fn10622(m, bh, b+60, -2147483647, P)
	a = m.M
	at = 118
	bi = m.G5
	if o == P {
		f = bi
		g = at
		goto a
	}
	Q = 0
	Fn10658(m, o, Q, Q, Q)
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
func Fn10802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, a1, b, c, a2, a3, Q, a4, a5, a6, R, a7, S, B, a8, T int32
	var a9, ba, e, o, U, V, bb, bc, d, W, C, X, Y, Z, aa, bd int32
	var ab, be, bf, bg, ac, bh, bi, ad, bj, ae, af, ag, ah, i, ai, bk int32
	var bl, D, E, aj, ak, bm, r, s, p, F, G, al, am, bn, bo, bp int32
	var an, ao, ap, aq, ar, as, g, H, I, bq, t, br, at, au, u, bs int32
	var av, aw, ax, J, ay, bt, h, bu, bv, v, K, az, aA, aB, aC, j int32
	var q, aD, aE, L, k, aF, aG, aH, aI, aJ, aK, bw, N, aL, bx, aM int32
	var by, w, aN, aO, aP, aQ, aR, aS, aT, l, n, aU, aV, f, x, aW int32
	var aX, y, aY, aZ, O, bz, a0, z, P int32
	_ = bg
	A = 0
	a1 = m.G0
	b = a1 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a2 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		P = A
	}
m:
	m.G0 = b + 32
	return P
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10635(m, l0)
	a = m.M
	P = z
	goto m
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	O = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bz == O {
		z = O
		goto b
	}
	a0 = m.G1
	Fn10800(m)
	a = m.M
	Fn10624(m, a0+11397, f, a0+2289)
	a = m.M
	z = O
	goto b
f:
	if n == 0 {
		f = l
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		f = l
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = l
	goto a
g:
	bq = Fn10790(m, g, I, b+28, b+20, b+24, H)
	a = m.M
	switch bq + 1 {
	case 0:
		l = 180
		n = g
		goto f
	case 1:
		goto y
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = br
	if t == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bs
	if u == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		h = J
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = bt
z:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = m.G23
	if bu == bv {
		goto A
	}
	j = 0
	q = h
	aD = -2147483648
	aE = b + 16
B:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = Fn10622(m, q, aE, aD, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if j == L {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if k != 0 {
		goto C
	}
	l = 181
	n = g
	goto f
o:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	g = an
	H = ao
	I = ap
	goto g
q:
	an = i
	ao = ah
	ap = 0
	goto o
x:
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	if l2 == am {
		goto D
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = al
	H = bo
	I = bp
	goto g
w:
	a3 = m.G5
	if l2 == a3 {
		goto E
	}
	Q = 179
	if l2 == 0 {
		f = Q
		goto a
	}
	a4 = m.G1
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetString(m, a6, a4+25810)
	a = m.M
	f = Q
	goto a
E:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	a7 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[248])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if T == R {
		goto F
	}
	a9 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, B, S)
	a = m.M
	e = a9
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	o = 180
	if e == 0 {
		f = o
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
H:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = m.Env.PyObject_VectorcallMethod(m, bc, b+12, int32(-2147483647), V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto k
	}
	C = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		Y = C
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto k
	}
	Y = X
I:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	if d == aa {
		f = o
		goto a
	}
	bd = m.G5
	if d != bd {
		goto J
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 15672
	be = m.G4
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, ab+99830, b)
	a = m.M
	f = o
	goto a
F:
	ba = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	e = ba
	goto G
J:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = m.G11
	bi = m.G1
	if ac == bh {
		goto K
	}
	ad = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[250])))
	bj = m.G33
	if ac != bj {
		goto L
	}
K:
	ae = m.Env.PyDict_Size(m, d)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af <= 1073741823 {
		goto M
	}
	p = d
	F = 1
	G = ae
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if p == 0 {
		f = o
		goto a
	}
	an = p
	ao = F
	ap = G
	goto o
L:
	if ad == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	ah = 0
	i = m.Env.PyObject_VectorcallMethod(m, ad, b+12, int32(-2147483647), ah)
	a = m.M
	if i != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = o
	goto a
M:
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = af + ag
	p = d
	F = ag
	G = ae
	goto r
c:
	p = r
	F = 0
	G = s
	goto r
N:
	bm = m.Env.PyObject_GetIter(m, d)
	a = m.M
	r = bm
	s = 0
	goto c
O:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = m.G32
	if ai == bk {
		goto q
	}
	bl = m.G31
	if ai == bl {
		goto q
	}
	D = m.Env.PyObject_GetIter(m, i)
	a = m.M
	E = 0
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		r = D
		s = E
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		r = D
		s = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = D
	s = E
	goto c
D:
	l = 182
	n = al
	goto f
y:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		z = aR
		goto b
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	z = aT
	goto b
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aL {
		aM = N
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL + 1
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = bx
P:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = by
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = aM
	goto m
A:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aA + 1
R:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	j = v
	q = K
	aD = 1
	aE = b + 12
	goto B
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bw = m.G5
	if k == bw {
		goto g
	}
	goto t
	goto t
}
func Fn10835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, a1, b, c, a2, a3, Q, a4, a5, a6, R, a7, S, B, a8, T int32
	var a9, ba, e, o, U, V, bb, bc, d, W, C, X, Y, Z, aa, bd int32
	var ab, be, bf, bg, ac, bh, bi, ad, bj, ae, af, ag, ah, i, ai, bk int32
	var bl, D, E, aj, ak, bm, r, s, p, F, G, al, am, bn, bo, bp int32
	var an, ao, ap, aq, ar, as, g, H, I, bq, t, br, at, au, u, bs int32
	var av, aw, ax, J, ay, bt, h, bu, bv, v, K, az, aA, aB, aC, j int32
	var q, aD, aE, L, k, aF, aG, aH, aI, aJ, aK, bw, N, aL, bx, aM int32
	var by, w, aN, aO, aP, aQ, aR, aS, aT, l, n, aU, aV, f, x, aW int32
	var aX, y, aY, aZ, O, bz, a0, z, P int32
	_ = bg
	A = 0
	a1 = m.G0
	b = a1 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a2 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		P = A
	}
m:
	m.G0 = b + 32
	return P
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10635(m, l0)
	a = m.M
	P = z
	goto m
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	O = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bz == O {
		z = O
		goto b
	}
	a0 = m.G1
	Fn10800(m)
	a = m.M
	Fn10624(m, a0+18047, f, a0+2289)
	a = m.M
	z = O
	goto b
f:
	if n == 0 {
		f = l
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		f = l
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = l
	goto a
g:
	bq = Fn10790(m, g, I, b+28, b+20, b+24, H)
	a = m.M
	switch bq + 1 {
	case 0:
		l = 381
		n = g
		goto f
	case 1:
		goto y
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br
	if t == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	if u == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		h = J
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = bt
z:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = m.G23
	if bu == bv {
		goto A
	}
	j = 0
	q = h
	aD = -2147483648
	aE = b + 16
B:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = Fn10622(m, q, aE, aD, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if j == L {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if k != 0 {
		goto C
	}
	l = 382
	n = g
	goto f
o:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	g = an
	H = ao
	I = ap
	goto g
q:
	an = i
	ao = ah
	ap = 0
	goto o
x:
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	if l2 == am {
		goto D
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = al
	H = bo
	I = bp
	goto g
w:
	a3 = m.G5
	if l2 == a3 {
		goto E
	}
	Q = 380
	if l2 == 0 {
		f = Q
		goto a
	}
	a4 = m.G1
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetString(m, a6, a4+25810)
	a = m.M
	f = Q
	goto a
E:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	a7 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[248])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if T == R {
		goto F
	}
	a9 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, B, S)
	a = m.M
	e = a9
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	o = 381
	if e == 0 {
		f = o
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
H:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = m.Env.PyObject_VectorcallMethod(m, bc, b+12, int32(-2147483647), V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto k
	}
	C = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		Y = C
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto k
	}
	Y = X
I:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	if d == aa {
		f = o
		goto a
	}
	bd = m.G5
	if d != bd {
		goto J
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 15672
	be = m.G4
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, ab+99830, b)
	a = m.M
	f = o
	goto a
F:
	ba = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	e = ba
	goto G
J:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = m.G11
	bi = m.G1
	if ac == bh {
		goto K
	}
	ad = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[250])))
	bj = m.G33
	if ac != bj {
		goto L
	}
K:
	ae = m.Env.PyDict_Size(m, d)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af <= 1073741823 {
		goto M
	}
	p = d
	F = 1
	G = ae
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if p == 0 {
		f = o
		goto a
	}
	an = p
	ao = F
	ap = G
	goto o
L:
	if ad == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	ah = 0
	i = m.Env.PyObject_VectorcallMethod(m, ad, b+12, int32(-2147483647), ah)
	a = m.M
	if i != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = o
	goto a
M:
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = af + ag
	p = d
	F = ag
	G = ae
	goto r
c:
	p = r
	F = 0
	G = s
	goto r
N:
	bm = m.Env.PyObject_GetIter(m, d)
	a = m.M
	r = bm
	s = 0
	goto c
O:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = m.G32
	if ai == bk {
		goto q
	}
	bl = m.G31
	if ai == bl {
		goto q
	}
	D = m.Env.PyObject_GetIter(m, i)
	a = m.M
	E = 0
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		r = D
		s = E
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		r = D
		s = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = D
	s = E
	goto c
D:
	l = 383
	n = al
	goto f
y:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		z = aR
		goto b
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	z = aT
	goto b
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aL {
		aM = N
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL + 1
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = bx
P:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = by
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = aM
	goto m
A:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aA + 1
R:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	j = v
	q = K
	aD = 1
	aE = b + 12
	goto B
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bw = m.G5
	if k == bw {
		goto g
	}
	goto t
	goto t
}
