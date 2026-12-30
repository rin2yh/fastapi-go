//go:build !arm64 && !amd64

package p107

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p106"
	"unsafe"
)

func Fn247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 4
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 5
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 7
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 6
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bl, b, E, p, Y, F, Z, G, aa, H, ab, I, ac, J, ad int32
	var bm, ae, bn, K, af, L, ag, N, ah, O, ai, P, aj, q, bo, bp int32
	var bq, br, ak, bs, al, Q, am, R, bt, an, ao, S, f, g, bu, bv int32
	var bw, bx, ap, aq, T, by, bz, bA, bB, bC, U, bD, k, ar, as, bE int32
	var bF, bG, at, d, bH, au, bI, av, bJ, bK, c, r, aw, bL, ax, bM int32
	var ay, bN, bO, h, bP, bQ, V, W, az, aA, aB, aC, aD, i, l, aE int32
	var bR, bS, aF, s, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, e, aY, j, t, aZ, a0, u, a1, a2, v int32
	var a3, a4, w, a5, a6, x, a7, a8, n, y, bT, bU, bV, z, a9, ba int32
	var A, bb, bc, B, bd, be, C, bf, bg, D, bh, bi, bj, o int32
	var bk, bW, bX, bY int64
	_, _ = bq, bV
	X = 0
	bl = m.G0
	b = bl - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	E = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	if l3 == X {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto p
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 11667
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, q+122245, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	bj = m.G1
	Fn750(m, bj+11629, 274, bj+3987)
	a = m.M
	o = 0
e:
	m.G0 = b + 128
	return o
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 11667
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27185
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, y+122245, b+32)
	a = m.M
	goto c
H:
	n = g + 2
	goto b
I:
	n = g + 3
	goto b
f:
	aq = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[4])))
	U = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[5])))
	bD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bC, U, bD)
	a = m.M
	if k == 0 {
		goto J
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		d = k
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
	d = k
u:
	bH = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[6])))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if av == 0 {
		goto K
	}
	bJ = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	c = bJ
L:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto M
	}
	if 1073741823 < r {
		goto v
	}
	aw = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bL = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[7])))
	bM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ay == 0 {
		goto N
	}
	bN = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, T, ax)
	a = m.M
	h = bN
O:
	if h == 0 {
		goto P
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G27
	if bP == bQ {
		goto Q
	}
	aD = b + 96 | 4
	i = 0
	l = c
	aE = -2147483642
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bS
	aF = 0
	s = Fn742(m, l, aD, aE, aF)
	a = m.M
	if i == aF {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if s != 0 {
		goto S
	}
	e = 282
a:
	aY = m.G1
	Fn750(m, aY+11629, e, aY+3987)
	a = m.M
	j = 0
y:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto o
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		o = j
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		o = j
		goto e
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		o = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = j
	goto e
z:
	al = (1 - l2) & 3
	if al == 0 {
		S = l2
		goto T
	}
	Q = b + 64 + l2<<2
	am = al
	R = l2
U:
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bt == 0 {
		n = R
		goto b
	}
	an = R + 1
	ao = am + -1
	if ao != 0 {
		Q = Q + 4
		am = ao
		R = an
		goto U
	}
	S = an
T:
	if uint32(l2+-2) < 3 {
		goto f
	}
	f = b + 64 + S<<2
	g = S
V:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if bu == 0 {
		n = g
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bv != 0 {
		goto W
	}
	n = g + 1
	goto b
E:
	br = m.G1
	ak = 0
	bs = Fn799(m, l3, Y, b+96, b+64, l2, p, br+11667, ak)
	a = m.M
	if bs < ak {
		goto c
	}
	goto z
p:
	if l2 != 5 {
		goto G
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	goto f
q:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	bm = m.G1
	ae = 0
	bn = Fn799(m, l3, Y, b+96, b+64, l2, p, bm+11667, ae)
	a = m.M
	if bn < ae {
		goto c
	}
	if 4 < uint32(l2) {
		goto f
	}
	goto z
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	goto q
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto r
t:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto s
F:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	goto t
W:
	bw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bw == 0 {
		goto H
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bx == 0 {
		goto I
	}
	ap = g + 4
	if ap != 5 {
		f = f + 16
		g = ap
		goto V
	}
	goto f
J:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto A
	}
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, as, bF)
	a = m.M
	if bG != 0 {
		goto ah
	}
	e = 282
	goto a
A:
	at = Fn752(m, U)
	a = m.M
	if at != 0 {
		d = at
		goto u
	}
	e = 282
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
K:
	bK = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	c = bK
	goto L
B:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	e = aX
	goto a
P:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT <= 1073741823 {
		goto ai
	}
	e = 290
	goto a
M:
	if r <= 1073741823 {
		goto aj
	}
	e = 282
	goto a
N:
	bO = m.Env.PyObject_GetAttr(m, T, ax)
	a = m.M
	h = bO
	goto O
Q:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < az {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = az + 1
ak:
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aA {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
al:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto C
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aD = b + 96
	i = W
	l = V
	aE = 7
	goto R
S:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto D
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		j = aO
		goto y
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	j = aQ
	goto y
aj:
	aR = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	aS = 282
	if aR == 0 {
		aW = d
		aX = aS
		goto B
	}
	e = aS
	goto a
ai:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	aV = 290
	if aU != 0 {
		e = aV
		goto a
	}
	aW = c
	aX = aV
	goto B
}
func Fn993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bp, b, J, K, L, ae, N, af, O, ag, P, ah, Q, ai, bq int32
	var br, aj, bs, ak, bt, al, p, am, bu, q, an, r, ao, bv, s, ap int32
	var t, bw, R, bx, S, u, aq, ar, v, as, at, au, w, av, T, U int32
	var V, W, aw, X, ax, by, ay, bz, az, Y, bA, x, aA, Z, bB, y int32
	var aB, i, bC, aC, aD, bD, bE, bF, j, k, d, l, n, e, bG, bH int32
	var bI, aE, aF, aG, z, aa, bJ, bK, bL, aH, aI, bM, bN, c, aJ, aK int32
	var ab, aL, ac, bO, f, aM, bP, bQ, A, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, ad, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7 int32
	var B, a8, a9, C, ba, bb, bc, D, bR, bS, bT, E, bd, be, F, bf int32
	var bg, G, bh, bi, H, bj, bk, I, bl, bm, bn, o int32
	var bo, bU, bV, bW int64
	_, _, _ = bC, bF, bT
	h = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	J = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == h {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto r
	case 5:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27185
	bC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aC = i + 6388
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto I
	}
	aD = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, i+122245, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bn = m.G1
	Fn874(m, bn+89094, 356, bn+1234)
	a = m.M
	o = 0
d:
	m.G0 = b + 128
	return o
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27185
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, D+122245, b+32)
	a = m.M
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto K
	}
	bG = m.G1
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+50908)
	a = m.M
a:
	a1 = m.G1
	Fn874(m, a1+89094, 363, a1+1234)
	a = m.M
	g = 0
t:
	if n == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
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
		o = g
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		o = g
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = g
	goto d
m:
	S = 0
	switch l2 + -2 {
	case 0:
		T = S
		U = h
		V = S
		goto v
	case 1:
		at = h
		au = S
		goto w
	case 2:
		ar = h
		goto x
	case 3:
		goto L
	default:
		goto F
	}
n:
	bq = m.G1
	br = Fn959(m, l3, l1+l2<<2, b+64, b+96, l2, K, bq+92332)
	a = m.M
	if br < 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		p = aj
		goto M
	}
	bs = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ak {
		goto N
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak + 1
N:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	p = al
M:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		r = am
		goto O
	}
	bu = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[12])))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
O:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		t = ao
		goto Q
	}
	bv = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	t = s
Q:
	if 1 < uint32(l2) {
		j = r
		k = t
		d = p
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bw == 0 {
		bc = l2
		goto s
	}
	R = l2 + 1
	if R == 2 {
		j = r
		k = t
		d = p
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bx == 0 {
		bc = R
		goto s
	}
	j = r
	k = t
	d = p
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto n
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto q
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto r
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto Z
	}
	by = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ay {
		goto aa
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ay + 1
aa:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	Y = az
Z:
	if T != 0 {
		Z = T
		goto ab
	}
	bA = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[12])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	Z = x
ab:
	if U != 0 {
		j = Z
		k = U
		d = Y
		goto b
	}
	bB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[12])))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	j = Z
	k = y
	d = Y
	goto b
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	T = au
	U = at
	V = w
	goto v
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	at = ar
	au = v
	goto w
L:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	ar = u
	goto x
G:
	aC = i + 6849
	goto H
I:
	aD = 2
	goto J
K:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aF = b + 68
	aG = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[13])))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[14])))
	if aa != bJ {
		goto ai
	}
	aH = 24
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(z+aH)))
	if aI == 0 {
		goto y
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aF, -2147483646, 0)
	a = m.M
	c = bM
ak:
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
	if c == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		ac = ab
		goto al
	}
	aL = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ac = aL
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bO = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[15])))
	if f == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
an:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[16])))
	A = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483645), f)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		g = aV
		goto t
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	g = aX
	goto t
y:
	bN = m.Env.PyObject_VectorcallDict(m, z, aF, int32(-2147483646), int32(0))
	a = m.M
	c = bN
	goto ak
ai:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if bK&8 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aH = bL
	goto aj
am:
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		aZ = ad
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY
ao:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, b, S, bE, an, T, U, ao, V, ap, W, aq, X, ar, bF, bG int32
	var as, bH, at, bI, au, t, av, u, aw, v, bJ, Y, bK, Z, w, ax int32
	var ay, x, az, aa, ab, ac, aA, ad, aB, bL, aC, bM, aD, ae, y, aE int32
	var n, bN, aF, aG, bO, bP, bQ, o, p, bR, aH, bS, af, bT, aI, bU int32
	var bV, c, aJ, bW, bX, aK, aL, aM, q, bY, aN, bZ, z, ag, A, B int32
	var aO, d, C, r, f, g, b0, b1, aP, b2, ah, aQ, ai, aR, aj, aS int32
	var ak, aT, aU, b3, b4, b5, aV, aW, aX, aY, aZ, e, D, a0, a1, a2 int32
	var b6, h, a3, b7, b8, E, a4, a5, a6, a7, a8, a9, ba, bb, bc, F int32
	var j, G, H, i, bd, be, bf, bg, al, am, bh, k, l, bi, bj, I int32
	var bk, bl, J, bm, bn, K, bo, bp, L, bq, br, bs, N, b9, ca, cb int32
	var O, bt, bu, P, bv, bw, Q, bx, by, R, bz, bA, bB, s int32
	var bC, cc, cd int64
	_, _, _ = bN, bQ, cb
	bD = m.G0
	b = bD - 112
	m.G0 = b
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	S = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	cc = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
	}
	if T == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 12441
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	bN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto M
	}
	aF = n + 6388
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 2 {
		goto O
	}
	aG = 4
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, n+122245, b)
	a = m.M
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if P == 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	bB = m.G1
	Fn1178(m, bB+12292, 42, bB+3178)
	a = m.M
	s = 0
c:
	m.G0 = b + 112
	return s
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 12441
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 27185
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, N+122245, b+32)
	a = m.M
	goto e
a:
	bR = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[20])))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bT = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aI == 0 {
		goto Q
	}
	bU = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, af, aH)
	a = m.M
	c = bU
R:
	if c != 0 {
		goto S
	}
	al = 55
	am = 0
x:
	bh = m.G1
	Fn1178(m, bh+12292, al, bh+3178)
	a = m.M
	k = am
	l = 0
y:
	if k == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if J == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L == 0 {
		s = l
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		s = l
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		s = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	s = l
	goto c
r:
	Z = 0
	switch l2 + -2 {
	case 0:
		aa = Z
		ab = Z
		goto z
	case 1:
		ay = Z
		goto A
	case 2:
		goto T
	default:
		goto L
	}
s:
	bF = m.G1
	bG = Fn1224(m, l3, l1+l2<<2, b+64, b+96, l2, T, bF+12441)
	a = m.M
	if bG < 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as != 0 {
		t = as
		goto U
	}
	bH = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < at {
		goto V
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = at + 1
V:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	t = au
U:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av != 0 {
		v = av
		goto W
	}
	u = *(*int32)(unsafe.Add(a, uint32(an)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	v = u
W:
	if 1 < uint32(l2) {
		o = t
		p = v
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bJ == 0 {
		bs = l2
		goto w
	}
	Y = l2 + 1
	if Y == 2 {
		o = t
		p = v
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+96+Y<<2)))
	if bK == 0 {
		bs = Y
		goto w
	}
	o = t
	p = v
	goto a
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	goto s
u:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto t
v:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto u
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto v
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	if aa != 0 {
		ae = aa
		goto ae
	}
	bL = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aC {
		goto af
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = aC + 1
af:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	ae = aD
ae:
	if ab != 0 {
		o = ae
		p = ab
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(an)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	o = ae
	p = y
	goto a
A:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aa = x
	ab = ay
	goto z
T:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	ay = w
	goto A
M:
	aF = n + 6849
	goto N
O:
	aG = 2
	goto P
Q:
	bV = m.Env.PyObject_GetAttr(m, af, aH)
	a = m.M
	c = bV
	goto R
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G28
	if aJ == bW {
		goto aj
	}
	bX = m.G29
	if aJ != bX {
		goto ak
	}
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK <= 1073741823 {
		goto al
	}
	d = c
	C = 0
	r = 0
m:
	f = 0
	g = C
n:
	if r != 0 {
		goto am
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = m.G28
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b0 != b1 {
		goto an
	}
	if aP <= g {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(b2+g<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aQ < 1073741824 {
		aj = ah
		aS = aQ
		goto B
	}
	ak = ah
C:
	e = ak
	D = g + 1
ao:
	if f == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	b6 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[21])))
	if h != 0 {
		goto aq
	}
	j = d
	G = e
	H = 56
	i = e
p:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto D
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if i == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	al = H
	am = G
	goto x
E:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	bc = 55
	F = 0
	if q == F {
		al = bc
		am = F
		goto x
	}
	j = q
	G = F
	H = bc
	i = F
	goto p
G:
	if 1073741823 < ag {
		d = z
		C = A
		r = B
		goto m
	}
	aO = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		d = z
		C = A
		r = B
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = z
	C = A
	r = B
	goto m
ak:
	q = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if q == 0 {
		goto E
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bY)+112))
	if aN == 0 {
		goto E
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	z = q
	ag = bZ
	A = -1
	B = aN
	goto G
al:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aM = 0
	z = c
	ag = aL
	A = aM
	B = aM
	goto G
d:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto H
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY <= 1073741823 {
		goto ar
	}
	k = f
	l = aX
	goto y
am:
	aT = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aT != 0 {
		e = aT
		D = g
		goto ao
	}
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto d
	}
	b3 = m.G18
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = Fn1230(m, aU, b4)
	a = m.M
	if b5 != 0 {
		goto as
	}
	j = d
	G = f
	H = 55
	i = 0
	goto p
B:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
	ak = aj
	goto C
an:
	if aP <= g {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		ak = ai
		goto C
	}
	aj = ai
	aS = aR
	goto B
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
ar:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	k = f
	l = aZ
	goto y
aq:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a3 + 1
at:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[22])))
	E = m.Env.PyObject_VectorcallMethod(m, b8, b+64, int32(-2147483645), h)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto I
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if E == 0 {
		j = d
		G = e
		H = 56
		i = 0
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		f = e
		g = D
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		f = e
		g = D
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	f = e
	g = D
	goto n
}
func Fn3007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, bh, b, g, V, bi, w, W, I, X, J, Y, bj, bk, K, Z int32
	var L, aa, x, bl, bm, bn, bo, bp, ab, N, O, ac, bq, ad, ae, P int32
	var k, l, br, bs, bt, bu, af, h, ag, j, bv, bw, bx, ah, by, bz int32
	var ai, aj, ak, al, am, c, an, bA, Q, bB, p, ao, ap, bC, bD, bE int32
	var aq, i, bF, bG, R, S, ar, as, at, au, n, av, q, aw, ax, y int32
	var ay, az, aA, aB, aC, aD, bH, aE, bI, aF, bJ, bK, d, r, s, bL int32
	var bM, T, U, aG, aH, aI, aJ, o, t, aK, aL, z, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, bN, bO, aW, aX, aY, aZ, a0, e, f, a1 int32
	var A, B, a2, a3, C, a4, a5, D, a6, a7, a8, a9, u, E, bP, bQ int32
	var bR, F, ba, bb, G, bc, bd, be, bf, bg, v int32
	var bS int64
	_, _ = bn, bR
	H = 0
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == H {
		v = H
		goto c
	}
	V = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	bS = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto l
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto m
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1082
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27185
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, x+122245, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bg = m.G1
	Fn2709(m, bg+1069, 1297, bg+4148)
	a = m.M
	v = H
c:
	m.G0 = b + 80
	return v
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 1082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27185
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, E+122245, b+32)
	a = m.M
	goto d
F:
	u = k + 2
	goto b
G:
	u = k + 3
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ag + 1
H:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[25])))
	bx = m.Env.PyObject_HasAttrWithError(m, h, bw)
	a = m.M
	switch bx + 1 {
	case 0:
		e = 1301
		f = h
		goto a
	case 1:
		goto I
	default:
		c = h
	}
J:
	an = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[26])))
	Q = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[27])))
	bB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bA, Q, bB)
	a = m.M
	if p == 0 {
		goto K
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		i = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
	i = p
o:
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bG = m.G27
	if bF == bG {
		goto L
	}
	n = 0
	av = b + 68
	q = i
	aw = -2147483646
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	ax = 0
	y = Fn2720(m, q, av, aw, ax)
	a = m.M
	if n == ax {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if y != 0 {
		goto N
	}
	e = 1303
	f = c
a:
	a1 = m.G1
	Fn2709(m, a1+1069, e, a1+4148)
	a = m.M
	A = f
	B = 0
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= a8 {
		v = B
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		v = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	v = B
	goto c
r:
	ab = (2 - l2) & 3
	if ab == 0 {
		P = l2
		goto P
	}
	N = l2
	O = b + 56 + l2<<2
	ac = ab
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(O)))
	if bq == 0 {
		u = N
		goto b
	}
	ad = N + 1
	ae = ac + -1
	if ae != 0 {
		N = ad
		O = O + 4
		ac = ae
		goto Q
	}
	P = ad
P:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = P
	l = b + 56 + P<<2
R:
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if br == 0 {
		u = k
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bs != 0 {
		goto S
	}
	u = k + 1
	goto b
C:
	bo = m.G1
	bp = Fn2835(m, l3, W, b+64, g, b+56, l2, w, bo+1082, 1)
	a = m.M
	if bp < 0 {
		goto d
	}
	goto r
l:
	if l2 != 2 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto f
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	bj = m.G1
	bk = Fn2835(m, l3, W, b+64, g, b+56, l2, w, bj+1082, 1)
	a = m.M
	if bk < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
D:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto m
S:
	bt = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bt == 0 {
		goto F
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bu == 0 {
		goto G
	}
	af = k + 4
	if af != 2 {
		k = af
		l = l + 16
		goto R
	}
	goto f
I:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ai = m.Env.PyObject_VectorcallMethod(m, bz, b+64, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ai == 0 {
		e = 1302
		f = h
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	c = ai
	goto J
K:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto u
	}
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, ap, bD)
	a = m.M
	if bE != 0 {
		goto Y
	}
	e = 1303
	f = c
	goto a
u:
	aq = Fn2728(m, Q)
	a = m.M
	if aq != 0 {
		i = aq
		goto o
	}
	e = 1303
	f = c
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
L:
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
Z:
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
aa:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	n = S
	av = b + 64
	q = R
	aw = 3
	goto M
N:
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	bH = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[28])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aF == 0 {
		goto ab
	}
	bJ = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	d = bJ
ac:
	r = 1304
	if d == 0 {
		e = r
		f = c
		goto a
	}
	s = m.Env.PyDict_Copy(m, g)
	a = m.M
	if s == 0 {
		goto ad
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = m.G27
	if bL == bM {
		goto ae
	}
	o = 0
	t = d
	aK = b + 68
	aL = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	z = m.Env.PyObject_VectorcallDict(m, t, aK, aL, s)
	a = m.M
	if o == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if z == 0 {
		e = r
		f = c
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
ag:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aW = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483647), aV)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if aW != 0 {
		A = c
		B = aW
		goto O
	}
	e = 1305
	f = c
	goto a
ab:
	bK = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	d = bK
	goto ac
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		e = r
		f = c
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		e = r
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = r
	f = c
	goto a
ae:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aG + 1
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aH + 1
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	o = U
	t = T
	aK = b + 64
	aL = 2
	goto af
}
func Fn3008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, bo, b, h, ab, bp, w, ac, J, ad, K, ae, bq, br, L, af int32
	var N, ag, x, bs, bt, bu, bv, bw, ah, O, P, ai, bx, aj, ak, Q int32
	var k, l, by, bz, bA, bB, al, R, d, am, bC, an, bD, ao, bE, bF int32
	var e, y, bG, bH, bI, bJ, ap, aq, bK, z, ar, bL, bM, bN, as, bO int32
	var bP, bQ, at, au, bR, bS, av, aw, ax, ay, i, bT, az, bU, aA, bV int32
	var bW, g, aB, S, bX, bY, T, U, aC, aD, aE, aF, p, n, aG, aH int32
	var aI, aJ, aK, V, aL, aM, aN, aO, aP, W, X, aQ, aR, aS, Y, bZ int32
	var b0, q, Z, aT, aU, A, b1, b2, r, aV, aW, B, aX, aY, aZ, a0 int32
	var a1, a2, a3, c, f, C, a4, a5, a6, aa, s, t, a7, a8, o, j int32
	var a9, ba, D, bb, bc, E, bd, be, bf, bg, u, F, b3, b4, b5, G int32
	var bh, bi, H, bj, bk, bl, bm, bn, v int32
	var b6 int64
	_, _ = bu, b5
	I = 0
	bo = m.G0
	b = bo - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == I {
		v = I
		goto c
	}
	ab = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	b6 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	if l3 == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto n
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto o
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 45290
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27185
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+122245, b)
	a = m.M
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto g
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bn = m.G1
	Fn2709(m, bn+45277, 1307, bn+4148)
	a = m.M
	v = I
c:
	m.G0 = b + 80
	return v
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 45290
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27185
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, F+122245, b+32)
	a = m.M
	goto d
G:
	u = k + 2
	goto b
H:
	u = k + 3
	goto b
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	bC = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[32])))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ao == am {
		goto I
	}
	bE = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	e = bE
J:
	y = 0
	if e != 0 {
		goto K
	}
	c = y
	f = 1311
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a6 = m.G1
	Fn2709(m, a6+45277, f, a6+4148)
	a = m.M
	aa = 0
	if e == aa {
		o = aa
		j = c
		goto i
	}
	s = aa
	t = c
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		o = s
		j = t
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		o = s
		j = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = s
	j = t
i:
	if j == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bf {
		v = o
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		v = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = o
	goto c
r:
	ah = (2 - l2) & 3
	if ah == 0 {
		Q = l2
		goto L
	}
	O = l2
	P = b + 56 + l2<<2
	ai = ah
M:
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	if bx == 0 {
		u = O
		goto b
	}
	aj = O + 1
	ak = ai + -1
	if ak != 0 {
		O = aj
		P = P + 4
		ai = ak
		goto M
	}
	Q = aj
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = Q
	l = b + 56 + Q<<2
N:
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if by == 0 {
		u = k
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bz != 0 {
		goto O
	}
	u = k + 1
	goto b
D:
	bv = m.G1
	bw = Fn2835(m, l3, ac, b+64, h, b+56, l2, w, bv+45290, 1)
	a = m.M
	if bw < 0 {
		goto d
	}
	goto r
n:
	if l2 != 2 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto f
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bq = m.G1
	br = Fn2835(m, l3, ac, b+64, h, b+56, l2, w, bq+45290, 1)
	a = m.M
	if br < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
E:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto o
O:
	bA = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bA == 0 {
		goto G
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bB == 0 {
		goto H
	}
	al = k + 4
	if al != 2 {
		k = al
		l = l + 16
		goto N
	}
	goto f
I:
	bF = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	e = bF
	goto J
K:
	bG = m.G22
	if e == bG {
		goto s
	}
	bH = m.G21
	if e == bH {
		goto s
	}
	bI = m.G5
	if e != bI {
		goto T
	}
s:
	bJ = m.G22
	aq = base.B2i32(e == bJ)
U:
	if aq != 0 {
		goto V
	}
	bK = m.G1
	z = m.Env.PyObject_Repr(m, d)
	a = m.M
	if z != 0 {
		goto W
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	W = 1313
	X = ar
t:
	aQ = m.G1
	Fn2709(m, aQ+45277, W, aQ+4148)
	a = m.M
	s = 0
	t = X
	goto q
T:
	ap = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ap {
		aq = ap
		goto U
	}
	c = 0
	f = 1312
	goto a
u:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	c = a2
	f = a3
	goto a
v:
	Y = 1313
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[33])))
	q = Fn2919(m, b+76, b0)
	a = m.M
	if q == 0 {
		c = y
		f = Y
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	b1 = m.G17
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	r = Fn2720(m, b2, b+68, -2147483647, A)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if r == 0 {
		c = A
		f = Y
		goto a
	}
	B = 0
	Fn2757(m, r, B, B, B)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		c = B
		f = Y
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	aZ = 1313
	a0 = 0
	if aY != 0 {
		c = a0
		f = aZ
		goto a
	}
	a1 = r
	a2 = a0
	a3 = aZ
	goto u
X:
	aR = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	aS = 1318
	if aR != 0 {
		c = i
		f = aS
		goto a
	}
	a1 = g
	a2 = i
	a3 = aS
	goto u
V:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[25])))
	bQ = m.Env.PyObject_HasAttrWithError(m, R, bP)
	a = m.M
	switch bQ + 1 {
	case 0:
		c = y
		f = 1314
		goto a
	case 1:
		goto Y
	default:
	}
	at = m.Env.PyNumber_TrueDivide(m, R, e)
	a = m.M
	if at != 0 {
		i = at
		goto y
	}
	c = y
	f = 1315
	goto a
W:
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[34])))
	bM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bN = m.G26
	if bM == bN {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
		goto v
	}
	as = Fn2859(m, z, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	if as != 0 {
		goto v
	}
	W = 1313
	X = 0
	goto t
y:
	bT = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[35])))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aA == 0 {
		goto Z
	}
	bV = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	g = bV
aa:
	aB = 1318
	if g == 0 {
		c = i
		f = aB
		goto a
	}
	S = m.Env.PyDict_Copy(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	if S == 0 {
		goto ab
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = m.G27
	if bX == bY {
		goto ac
	}
	p = g
	n = 0
	aG = b + 68
	aH = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aI = m.Env.PyObject_VectorcallDict(m, p, aG, aH, S)
	a = m.M
	if n == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if aI == 0 {
		c = i
		f = aB
		goto a
	}
	s = aI
	t = i
	goto q
Y:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	av = 0
	aw = m.Env.PyObject_VectorcallMethod(m, bS, b+64, int32(-2147483645), av)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto B
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if aw != 0 {
		i = aw
		goto y
	}
	c = av
	f = 1317
	goto a
Z:
	bW = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	g = bW
	goto aa
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if aP <= 1073741823 {
		goto X
	}
	W = 1318
	X = i
	goto t
ac:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
af:
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	p = T
	n = U
	aG = b + 64
	aH = 2
	goto ad
}
func Fn3138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, ad, bo, C, ae, L, af, N, ag, bp, bq, O, ah, P, ai int32
	var D, br, bs, bt, bu, bv, aj, Q, R, ak, bw, al, am, S, o, p int32
	var bx, by, bz, bA, an, ao, bB, ap, bC, T, bD, w, aq, ar, bE, bF int32
	var bG, as, h, bH, bI, U, V, at, au, av, aw, q, ax, x, ay, f int32
	var az, aA, aB, aC, bJ, W, aD, bK, bL, aE, c, e, aF, bM, X, bN int32
	var y, aG, aH, bO, bP, bQ, aI, g, bR, aJ, bS, aK, bT, bU, i, E int32
	var aL, bV, bW, Y, Z, aM, aN, aO, aP, z, r, aQ, aR, d, aS, aT int32
	var aU, aV, aW, aX, bX, aY, aZ, bY, bZ, b0, b1, a0, aa, a1, ab, F int32
	var a2, a3, a4, a5, a6, ac, j, k, l, n, a7, s, t, u, v, a8 int32
	var a9, ba, bb, bc, bd, G, be, bf, H, bg, bh, A, I, b2, b3, b4 int32
	var J, bi, bj, K, bk, bl, bm, B int32
	var b5 int64
	var b6 float64
	_, _ = bt, b4
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	b5 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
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
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto s
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 64340
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27185
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+122245, b)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	bm = m.G1
	Fn3041(m, bm+64328, 87, bm+1693)
	a = m.M
	B = 0
e:
	m.G0 = b + 96
	return B
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 64340
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 27185
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, I+122245, b+32)
	a = m.M
	goto c
H:
	A = o + 2
	goto b
I:
	A = o + 3
	goto b
f:
	ao = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[38])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[39])))
	bD = *(*int32)(unsafe.Add(a, uint32(T)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bC, T, bD)
	a = m.M
	if w == 0 {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		h = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + 1
	h = w
t:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bI = m.G27
	if bH == bI {
		goto K
	}
	q = 0
	ax = -2147483647
	x = h
	ay = b + 68
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	f = Fn3071(m, x, ay, ax)
	a = m.M
	if q == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if f == 0 {
		goto i
	}
	bJ = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[40])))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		aE = W
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[40])))
	aE = bL
M:
	c = aE
	e = 0
j:
	aF = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[38])))
	X = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[41])))
	bN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bM, X, bN)
	a = m.M
	if y == 0 {
		goto N
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		g = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aG + 1
	g = y
v:
	bR = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[42])))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aK == 0 {
		goto O
	}
	bT = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, g, aJ)
	a = m.M
	i = bT
P:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto Q
	}
	if 1073741823 < E {
		goto w
	}
	aL = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bW = m.G27
	if bV == bW {
		goto R
	}
	z = i
	r = 0
	aQ = -2147483644
	aR = b + 64 | 4
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	d = Fn3071(m, z, aR, aQ)
	a = m.M
	if r == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	if d != 0 {
		goto T
	}
	j = 95
	k = c
	l = e
	n = f
a:
	a7 = m.G1
	Fn3041(m, a7+64328, j, a7+1693)
	a = m.M
	s = 0
	t = k
	u = l
	v = n
y:
	if v == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if t == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	if u == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		B = s
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		B = s
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		B = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	B = s
	goto e
z:
	aj = (2 - l2) & 3
	if aj == 0 {
		S = l2
		goto U
	}
	Q = l2
	R = b + 56 + l2<<2
	ak = aj
V:
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	if bw == 0 {
		A = Q
		goto b
	}
	al = Q + 1
	am = ak + -1
	if am != 0 {
		Q = al
		R = R + 4
		ak = am
		goto V
	}
	S = al
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = S
	p = b + 56 + S<<2
W:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if bx == 0 {
		A = o
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if by != 0 {
		goto X
	}
	A = o + 1
	goto b
E:
	bu = m.G1
	bv = Fn3122(m, l3, ae, b+64, b+56, l2, C, bu+64340)
	a = m.M
	if bv < 0 {
		goto c
	}
	goto z
r:
	if l2 != 2 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto f
s:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	bp = m.G1
	bq = Fn3122(m, l3, ae, b+64, b+56, l2, C, bp+64340)
	a = m.M
	if bq < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
F:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto s
X:
	bz = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bz == 0 {
		goto H
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bA == 0 {
		goto I
	}
	an = o + 4
	if an != 2 {
		o = an
		p = p + 16
		goto W
	}
	goto f
i:
	ac = 0
	j = 92
	k = ac
	l = ac
	n = ac
	goto a
J:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto ac
	}
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ar, bF)
	a = m.M
	if bG == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	as = Fn3053(m, T)
	a = m.M
	if as == 0 {
		goto i
	}
	h = as
	goto t
K:
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ad:
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
ae:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	q = V
	ax = 2
	x = U
	ay = b + 64
	goto L
af:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 <= 1073741823 {
		goto ag
	}
	s = a4
	t = c
	u = d
	v = f
	goto y
N:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto B
	}
	bO = m.G13
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aH, bP)
	a = m.M
	if bQ != 0 {
		goto ah
	}
	j = 95
	k = c
	l = e
	n = f
	goto a
B:
	aI = Fn3053(m, X)
	a = m.M
	if aI != 0 {
		g = aI
		goto v
	}
	j = 95
	k = c
	l = e
	n = f
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
O:
	bU = m.Env.PyObject_GetAttr(m, g, aJ)
	a = m.M
	i = bU
	goto P
C:
	goto af
p:
	if ab != 0 {
		goto C
	}
	F = Fn3137(m, c, d)
	a = m.M
	if F != 0 {
		goto ai
	}
	j = 98
	k = c
	l = d
	n = f
	goto a
Q:
	aa = 95
	if 1073741823 < E {
		j = aa
		k = c
		l = e
		n = f
		goto a
	}
	a1 = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		j = aa
		k = c
		l = e
		n = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = aa
	k = c
	l = e
	n = f
	goto a
R:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM + 1
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	z = Y
	r = Z
	aQ = 5
	aR = b + 64
	goto S
T:
	if e == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[40])))
	if d == aY {
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = m.G24
	if aZ == bY {
		bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
		ab = bZ & 1
		goto p
	}
	b0 = m.G25
	if aZ == b0 {
		b6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
		ab = base.F64_eq(b6, float64(0))
		goto p
	}
	b1 = m.Env.PyObject_RichCompare(m, d, aY, int32(2))
	a = m.M
	a0 = Fn3124(m, b1)
	a = m.M
	if 0 <= a0 {
		ab = a0
		goto p
	}
	j = 96
	k = c
	l = d
	n = f
	goto a
ai:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		c = F
		e = d
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		c = F
		e = d
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = F
	e = d
	goto j
ag:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	s = a6
	t = c
	u = d
	v = f
	goto y
}
func Fn3316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, V, bj, u, W, H, X, I, Y, J, bk, bl, K, Z, L int32
	var aa, v, bm, bn, bo, N, bp, bq, ab, O, P, ac, br, ad, ae, Q int32
	var j, k, bs, bt, bu, bv, af, d, g, ag, bw, ah, bx, ai, by, bz int32
	var e, bA, bB, bC, bD, aj, ak, bE, w, bF, bG, bH, al, bI, bJ, bK int32
	var bL, am, an, ao, ap, bM, bN, f, aq, ar, as, bO, bP, bQ, bR, at int32
	var au, av, aw, bS, ax, x, bT, bU, bV, ay, h, bW, bX, l, y, az int32
	var aA, bY, bZ, n, aB, aC, aD, aE, aF, aG, aH, aI, aJ, o, b0, b1 int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, R, b2, b3, p, S, aU int32
	var aV, T, b4, b5, q, aW, aX, aY, aZ, a0, a1, z, A, c, B, a2 int32
	var a3, a4, U, a5, a6, r, a7, a8, i, C, a9, ba, D, bb, bc, s int32
	var E, b6, b7, b8, F, bd, be, G, bf, bg, bh, t int32
	var b9 int64
	_, _ = bo, b8
	bi = m.G0
	b = bi - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	b9 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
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
		goto F
	case 1:
		goto m
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5047
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27185
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, v+122245, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bh = m.G1
	Fn3186(m, bh+5019, 172, bh+2222)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 5047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27185
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, E+122245, b+32)
	a = m.M
	goto c
I:
	s = j + 2
	goto b
J:
	s = j + 3
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	bw = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[45])))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ai == ag {
		goto K
	}
	by = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, g, ah)
	a = m.M
	e = by
L:
	if e != 0 {
		goto M
	}
	c = 177
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if B == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	a4 = m.G1
	Fn3186(m, a4+5019, c, a4+2222)
	a = m.M
	U = 0
	if e == U {
		i = U
		goto j
	}
	r = U
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		i = r
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		i = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = r
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		t = i
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		t = i
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		t = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = i
	goto e
o:
	ab = (2 - l2) & 3
	if ab == 0 {
		Q = l2
		goto N
	}
	O = l2
	P = b + 80 + l2<<2
	ac = ab
O:
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if br == 0 {
		s = O
		goto b
	}
	ad = O + 1
	ae = ac + -1
	if ae != 0 {
		O = ad
		P = P + 4
		ac = ae
		goto O
	}
	Q = ad
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = Q
	k = b + 80 + Q<<2
P:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if bs == 0 {
		s = j
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bt != 0 {
		goto Q
	}
	s = j + 1
	goto b
F:
	N = 0
	bp = m.G1
	bq = Fn3269(m, l3, W, b+64, N, b+80, l2, u, bp+5047, N)
	a = m.M
	if bq < N {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto f
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = 0
	bk = m.G1
	bl = Fn3269(m, l3, W, b+64, J, b+80, l2, u, bk+5047, J)
	a = m.M
	if bl < J {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
G:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto m
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bu == 0 {
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bv == 0 {
		goto J
	}
	af = j + 4
	if af != 2 {
		j = af
		k = k + 16
		goto P
	}
	goto f
K:
	bz = m.Env.PyObject_GetAttr(m, g, ah)
	a = m.M
	e = bz
	goto L
p:
	a6 = m.G1
	Fn3186(m, a6+5019, a5, a6+2222)
	a = m.M
	r = 0
	goto n
q:
	a5 = 180
	goto p
M:
	bA = m.G22
	if e == bA {
		goto r
	}
	bB = m.G21
	if e == bB {
		goto r
	}
	bC = m.G5
	if e != bC {
		goto V
	}
r:
	bD = m.G22
	ak = base.B2i32(e == bD)
W:
	if ak != 0 {
		goto X
	}
	bE = m.G1
	w = m.Env.PyObject_Repr(m, g)
	a = m.M
	if w != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto q
V:
	aj = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aj {
		ak = aj
		goto W
	}
	c = 178
	goto a
g:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = A
	goto a
s:
	R = 180
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[46])))
	p = Fn3315(m, b+92, b3)
	a = m.M
	if p == 0 {
		c = R
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aU {
		goto t
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aV
	if aV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	b4 = m.G17
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	q = Fn3185(m, b5, b+68, -2147483647, T)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if q == 0 {
		c = R
		goto a
	}
	aY = 0
	Fn3219(m, q, aY, aY)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		c = R
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	a1 = 180
	if a0 != 0 {
		c = a1
		goto a
	}
	z = q
	A = a1
	goto g
X:
	bI = m.G22
	if d == bI {
		goto v
	}
	bJ = m.G21
	if d == bJ {
		goto v
	}
	bK = m.G5
	if d != bK {
		goto Z
	}
v:
	bL = m.G22
	an = base.B2i32(d == bL)
aa:
	if an == 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
ab:
	ap = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483646), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	as = 181
	if f == 0 {
		c = as
		goto a
	}
	bO = m.G22
	if f == bO {
		goto y
	}
	bP = m.G21
	if f == bP {
		goto y
	}
	bQ = m.G5
	if f != bQ {
		goto ac
	}
y:
	bR = m.G22
	au = base.B2i32(f == bR)
ad:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if au != 0 {
		goto w
	}
	bS = m.G1
	ax = 182
	x = m.Env.PyObject_Repr(m, d)
	a = m.M
	if x == 0 {
		c = ax
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[49])))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bV = m.G26
	if bU == bV {
		h = x
		goto ae
	}
	ay = Fn3313(m, x, bT)
	a = m.M
	if ay == 0 {
		c = ax
		goto a
	}
	h = ay
ae:
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[50])))
	l = m.Env.PyUnicode_Concat(m, bX, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto af
	}
	if 1073741823 < y {
		goto A
	}
	az = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bY = m.G17
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	n = Fn3185(m, bZ, b+68, -2147483647, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto B
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	if n == aD {
		goto C
	}
	aE = 0
	Fn3219(m, n, aE, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if aF <= 1073741823 {
		goto ag
	}
	c = 182
	goto a
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[49])))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bH = m.G26
	if bG == bH {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
		goto s
	}
	al = Fn3313(m, w, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	if al == 0 {
		goto q
	}
	goto s
Z:
	am = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= am {
		an = am
		goto aa
	}
	c = 181
	goto a
C:
	a5 = 182
	goto p
af:
	if 1073741823 < y {
		goto C
	}
	aS = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	aT = 182
	if aS != 0 {
		c = aT
		goto a
	}
	z = h
	A = aT
	goto g
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		c = as
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	aR = 181
	if aQ == 0 {
		z = f
		A = aR
		goto g
	}
	c = aR
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
ai:
	aJ = 184
	o = Fn3296(m, e, d)
	a = m.M
	if o == 0 {
		c = aJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aK = m.Env.PyObject_VectorcallMethod(m, b1, b+64, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto D
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	if aK == 0 {
		c = aJ
		goto a
	}
	r = aK
	goto n
ac:
	at = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if at < 0 {
		goto ah
	}
	au = at
	goto ad
ag:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	aH = 182
	if aG == 0 {
		z = n
		A = aH
		goto g
	}
	c = aH
	goto a
}
func Fn3548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, b, h, by, J, K, ag, L, ah, N, ai, O, aj, P, ak, Q int32
	var al, R, am, bz, bA, an, bB, ao, bC, ap, i, aq, bD, ar, bE, as int32
	var j, at, bF, au, bG, av, k, aw, bH, ax, bI, ay, l, az, bJ, aA int32
	var bK, aB, n, bL, S, bM, T, bN, U, aC, V, aD, W, aE, X, aF int32
	var Y, aG, Z, aH, aa, aI, aJ, bO, aK, bP, aL, ab, aM, bQ, aN, bR int32
	var aO, ac, aP, bS, aQ, bT, aR, ad, aS, bU, aT, bV, aU, ae, aV, bW int32
	var aW, bX, aX, o, bY, aY, aZ, bZ, b0, b1, c, d, e, f, g, b2 int32
	var b3, b4, q, r, a0, a1, s, a2, a3, t, a4, a5, u, a6, a7, v int32
	var a8, a9, w, ba, bb, x, bc, bd, y, be, bf, af, z, b5, b6, b7 int32
	var A, bg, bh, B, bi, bj, C, bk, bl, D, bm, bn, E, bo, bp, F int32
	var bq, br, G, bs, bt, H, bu, bv, bw, p int32
	var I, b8, b9, ca, cb int64
	_, _, _ = bY, b1, b7
	bx = m.G0
	b = bx - 144
	m.G0 = b
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	h = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = by
	b8 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto t
	}
	switch l2 {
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
	case 7:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 66191
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	bY = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto H
	}
	aY = o + 6388
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 3 {
		goto J
	}
	aZ = 7
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, o+122245, b)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if B == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if C == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto f
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if D == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if E == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if F == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if G == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if H == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	bw = m.G1
	Fn3370(m, bw+66175, 652, bw+3301)
	a = m.M
	p = 0
c:
	m.G0 = b + 144
	return p
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 66191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27185
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, z+122245, b+32)
	a = m.M
	goto d
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	q = Fn3549(m, b2, b3, b4, c, e, d, f, g)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if t == 0 {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if u == 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == 0 {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if y == 0 {
		p = q
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		p = q
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf != 0 {
		p = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = q
	goto c
t:
	switch l2 + -3 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto L
	default:
		goto G
	}
u:
	bz = m.G1
	bA = Fn3462(m, l3, l1+l2<<2, b+64, b+112, l2, J, bz+66191)
	a = m.M
	if bA < 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if an != 0 {
		i = an
		goto M
	}
	bB = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ao {
		goto N
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ao + 1
N:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	i = ap
M:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aq != 0 {
		j = aq
		goto O
	}
	bD = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ar {
		goto P
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ar + 1
P:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	j = as
O:
	at = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if at != 0 {
		k = at
		goto Q
	}
	bF = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < au {
		goto R
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = au + 1
R:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	k = av
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aw != 0 {
		l = aw
		goto S
	}
	bH = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ax {
		goto T
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = ax + 1
T:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	l = ay
S:
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if az != 0 {
		n = az
		goto U
	}
	bJ = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aA {
		goto V
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = aA + 1
V:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aB
	n = aB
U:
	if 2 < uint32(l2) {
		c = i
		d = k
		e = j
		f = l
		g = n
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bL != 0 {
		goto W
	}
	af = l2
	goto l
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	goto u
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	goto v
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	goto w
y:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	goto x
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	goto y
A:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	goto z
F:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	goto A
W:
	S = l2 + 1
	if S == 3 {
		c = i
		d = k
		e = j
		f = l
		g = n
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b+112+S<<2)))
	if bM == 0 {
		af = S
		goto l
	}
	T = l2 + 2
	if T == 3 {
		c = i
		d = k
		e = j
		f = l
		g = n
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b+112+T<<2)))
	if bN == 0 {
		af = T
		goto l
	}
	c = i
	d = k
	e = j
	f = l
	g = n
	goto a
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ != 0 {
		ab = aJ
		goto ah
	}
	bO = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aK {
		goto ai
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aK + 1
ai:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	ab = aL
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM != 0 {
		ac = aM
		goto aj
	}
	bQ = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aN {
		goto ak
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aN + 1
ak:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	ac = aO
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP != 0 {
		ad = aP
		goto al
	}
	bS = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aQ {
		goto am
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aQ + 1
am:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	ad = aR
al:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aS != 0 {
		ae = aS
		goto an
	}
	bU = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aT {
		goto ao
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aT + 1
ao:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	ae = aU
an:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aV != 0 {
		c = ab
		d = ad
		e = ac
		f = ae
		g = aV
		goto a
	}
	bW = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aW {
		goto ap
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aW + 1
ap:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	c = ab
	d = ad
	e = ac
	f = ae
	g = aX
	goto a
C:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	goto B
D:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aE + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	goto C
E:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aD + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	goto D
L:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto E
H:
	aY = o + 6849
	goto I
J:
	aZ = 3
	goto K
}
func Fn3559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, b, X, bq, u, Y, J, Z, K, aa, br, bs, L, ab, N, ac int32
	var v, bt, bu, bv, bw, bx, ad, O, P, ae, by, af, ag, Q, n, o int32
	var bz, bA, bB, bC, ah, bD, ai, e, c, bE, aj, bF, bG, f, ak, bH int32
	var bI, al, w, am, bJ, bK, bL, bM, an, ao, bN, bO, x, ap, aq, ar int32
	var as, at, bP, bQ, y, au, av, aw, ax, ay, az, aA, aB, aC, r, aD int32
	var aE, bR, aF, bS, g, aG, bT, bU, z, aH, aI, aJ, aK, aL, aM, aN int32
	var bV, A, h, bW, bX, bY, i, aO, bZ, b0, B, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, R, a5, S, a6, a7 int32
	var T, U, V, C, D, E, a8, a9, j, k, ba, bb, bc, bd, d, be int32
	var W, bf, p, q, bg, bh, l, F, bi, bj, s, G, b1, b2, b3, H int32
	var bk, bl, I, bm, bn, bo, t int32
	var b4 int64
	_, _ = bv, b3
	bp = m.G0
	b = bp - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	X = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	b4 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto l
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto m
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 4682
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27185
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, v+122245, b)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bo = m.G1
	Fn3370(m, bo+4666, 896, bo+3301)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 4682
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27185
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, G+122245, b+32)
	a = m.M
	goto d
J:
	s = n + 2
	goto b
K:
	s = n + 3
	goto b
g:
	bD = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[59])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aj == 0 {
		goto L
	}
	bF = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	f = bF
M:
	ak = 897
	if f == 0 {
		d = ak
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[60])))
	al = Fn3487(m, f, bI)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if al < 0 {
		goto N
	}
	if 1073741823 < w {
		goto n
	}
	am = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if al == 0 {
		goto O
	}
	bJ = m.G22
	if e == bJ {
		goto o
	}
	bK = m.G21
	if e == bK {
		goto o
	}
	bL = m.G5
	if e != bL {
		goto P
	}
o:
	bM = m.G22
	aC = base.B2i32(e == bM)
Q:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC != 0 {
		goto R
	}
	if 1073741823 < r {
		aE = r
		goto S
	}
	aD = r + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	aE = aD
S:
	bR = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	aF = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	g = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[62])))
	if g == 0 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aG + 1
U:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[63])))
	z = m.Env.PyObject_VectorcallMethod(m, bU, b+64, int32(-2147483645), g)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if z != 0 {
		goto V
	}
	d = 899
a:
	be = m.G1
	Fn3370(m, be+4666, d, be+3301)
	a = m.M
	W = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bf == W {
		l = W
		goto j
	}
	p = W
	q = bf
k:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		l = p
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		l = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = p
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		t = l
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		t = l
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		t = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = l
	goto f
r:
	ad = (2 - l2) & 3
	if ad == 0 {
		Q = l2
		goto W
	}
	O = l2
	P = b + 56 + l2<<2
	ae = ad
X:
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if by == 0 {
		s = O
		goto b
	}
	af = O + 1
	ag = ae + -1
	if ag != 0 {
		O = af
		P = P + 4
		ae = ag
		goto X
	}
	Q = af
W:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = Q
	o = b + 56 + Q<<2
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if bz == 0 {
		s = n
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bA != 0 {
		goto Z
	}
	s = n + 1
	goto b
G:
	bw = m.G1
	bx = Fn3462(m, l3, Y, b+64, b+56, l2, u, bw+4682)
	a = m.M
	if bx < 0 {
		goto d
	}
	goto r
l:
	if l2 != 2 {
		goto I
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto g
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	br = m.G1
	bs = Fn3462(m, l3, Y, b+64, b+56, l2, u, br+4682)
	a = m.M
	if bs < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
H:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto m
Z:
	bB = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bB == 0 {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bC == 0 {
		goto K
	}
	ah = n + 4
	if ah != 2 {
		n = ah
		o = o + 16
		goto Y
	}
	goto g
L:
	bG = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	f = bG
	goto M
s:
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	d = bd
	goto a
h:
	if j == 0 {
		d = k
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		d = k
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		d = k
		goto a
	}
	bc = j
	bd = k
	goto s
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		j = C
		k = E
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a9
	if a9 != 0 {
		j = C
		k = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	j = C
	k = E
	goto h
u:
	if U == 0 {
		j = T
		k = V
		goto h
	}
	C = T
	D = U
	E = V
	goto t
v:
	if 1073741823 < R {
		goto w
	}
	a7 = R + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	T = 0
	U = a5
	V = a6
	goto u
T:
	R = aE
	a5 = 0
	S = c
	a6 = 899
	goto v
x:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	p = a4
	q = c
	goto k
N:
	if 1073741823 < w {
		d = ak
		goto a
	}
	aA = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	aB = 897
	if aA == 0 {
		bc = f
		bd = aB
		goto s
	}
	d = aB
	goto a
O:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	x = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto y
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if x != 0 {
		goto af
	}
	d = 903
	goto a
P:
	an = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= an {
		aC = an
		goto Q
	}
	d = 898
	goto a
af:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto z
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if y == 0 {
		d = 904
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto B
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az < 1073741824 {
		a3 = az
		goto x
	}
	p = ay
	q = c
	goto k
c:
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741824 <= a2 {
		p = a1
		q = c
		goto k
	}
	a3 = a2
	goto x
C:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto c
R:
	if 1073741823 < r {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	bV = m.G30
	A = Fn3379(m, bV, b+68, -2147483647)
	a = m.M
	if A != 0 {
		goto ai
	}
	C = aN
	D = c
	E = 901
	goto t
V:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM == 0 {
		a0 = z
		goto C
	}
	goto c
ai:
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == 0 {
		bW = *(*int32)(unsafe.Add(a, uint32(A)))
		R = bW
		a5 = c
		S = A
		a6 = 901
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	bX = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bY = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[62])))
	if i == 0 {
		aW = h
		aX = c
		goto aj
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aO + 1
ak:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[63])))
	B = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483645), i)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto F
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	if B != 0 {
		goto al
	}
	aV = 0
	aW = aV
	aX = aV
aj:
	T = aW
	U = aX
	V = 901
	goto u
al:
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto c
	}
	a0 = B
	goto C
}
func Fn3671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, V, W, ag, bu, bv, p, F, bw, bx, by, G, ah int32
	var g, ai, aj, bz, bA, f, ak, al, am, H, bB, bC, bD, an, ao, bE int32
	var ap, bF, aq, bG, bH, q, X, d, ar, as, at, au, av, aw, ax, z int32
	var Y, bI, bJ, ay, bK, bL, Z, bM, bN, az, bO, aA, bP, bQ, bR, bS int32
	var r, aB, aC, I, e, bT, aa, aD, aE, ab, x, J, aF, bU, bV, bW int32
	var bX, c, aG, aH, aI, bY, bZ, y, ac, aJ, aK, aL, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, aM, aN, b8, s, t, aO, aP, aQ, aR, b9, ca, cb int32
	var cc, l, aS, aT, aU, aV, aW, aX, aY, cd, ce, cf, cg, n, aZ, ch int32
	var a0, a1, a2, a3, ad, K, a4, ci, cj, ck, a5, a6, a7, a8, a9, ae int32
	var A, B, C, D, ba, bb, h, i, j, k, L, bc, bd, N, O, P int32
	var Q, be, bf, R, S, T, bg, u, v, w, bh, bi, bj, bk, bl, bm int32
	var o, U, bn, bo, bp, E int32
	var cl, cm, cn, bq, br int64
	var co float64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	bt = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	if l3 == af {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 19620
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 122704
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, H+122245, b)
	a = m.M
b:
	bp = m.G1
	Fn3370(m, bp+19602, 1836, bp+3301)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U == 0 {
		E = o
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		E = o
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bo
	if bo != 0 {
		E = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	E = o
	goto e
H:
	bE = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[67])))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aq == 0 {
		goto I
	}
	bG = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, g, ap)
	a = m.M
	q = bG
J:
	if q != 0 {
		goto K
	}
	X = 0
	h = X
	i = 1838
	j = X
	k = X
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	if bd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	if j == 0 {
		R = h
		S = i
		T = k
		goto g
	}
	N = h
	O = i
	P = j
	Q = k
L:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < be {
		R = N
		S = O
		T = Q
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bf
	if bf != 0 {
		R = N
		S = O
		T = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	R = N
	S = O
	T = Q
g:
	bg = m.G1
	Fn3370(m, bg+19602, S, bg+3301)
	a = m.M
	u = R
	v = 0
	w = T
h:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if w == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	if u == 0 {
		o = v
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		o = v
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		o = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = v
	goto c
M:
	if p == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
N:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	f = m.Env.PyObject_VectorcallMethod(m, bA, b+64, int32(-2147483647), aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if f != 0 {
		goto H
	}
	am = m.G1
	Fn3370(m, am+19602, 1837, am+3301)
	a = m.M
	o = 0
	goto c
n:
	if l2 != 1 {
		goto G
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	g = G
	goto j
o:
	bu = m.G1
	bv = Fn3462(m, l3, l1+l2<<2, b+64, b+60, l2, V, bu+19620)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bv < 0 {
		goto M
	}
	if l2 != 0 {
		g = p
		goto j
	}
	if p != 0 {
		g = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 19620
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 122704
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, F+122245, b+32)
	a = m.M
	goto b
F:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto o
I:
	bH = m.Env.PyObject_GetAttr(m, g, ap)
	a = m.M
	q = bH
	goto J
K:
	d = Fn3380(m, q, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d != 0 {
		goto Q
	}
	ar = 0
	A = q
	B = ar
	C = 1838
	D = ar
r:
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		h = B
		i = C
		j = D
		k = d
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		h = B
		i = C
		j = D
		k = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	h = B
	i = C
	j = D
	k = d
	goto a
Q:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	av = m.Env.PyObject_Size(m, f)
	a = m.M
	if av == -1 {
		aw = m.G1
		Fn3370(m, aw+19602, 1839, aw+3301)
		a = m.M
		ax = 0
		u = ax
		v = ax
		w = d
		goto h
	}
	z = m.Env.PyLong_FromSsize_t(m, av)
	a = m.M
	if z == 0 {
		ae = au
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	Y = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bJ
	ay = b + 64 | 4
	bK = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[71])))
	bL = m.G50
	Z = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if bK != Z {
		goto R
	}
	az = 24
S:
	bO = m.G50
	aA = *(*int32)(unsafe.Add(a, uint32(bO+az)))
	if aA == 0 {
		goto t
	}
	bP = m.G50
	bQ = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, bP, ay, -2147483645, 0)
	a = m.M
	r = bQ
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	I = 0
	if r == I {
		ae = I
		goto k
	}
	e = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if e == 0 {
		ae = I
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if aa != 0 {
		goto U
	}
	h = I
	i = 1839
	j = e
	k = d
	goto a
k:
	h = ae
	i = 1839
	j = 0
	k = d
	goto a
t:
	bR = m.G50
	bS = m.Env.PyObject_VectorcallDict(m, bR, ay, int32(-2147483645), int32(0))
	a = m.M
	r = bS
	goto T
R:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+85)))
	if bM&8 == 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	az = bN
	goto S
U:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	if ab != 0 {
		goto V
	}
	K = 0
W:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto w
	}
	ci = m.G18
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = Fn3408(m, a4, cj)
	a = m.M
	if ck != 0 {
		goto X
	}
	h = K
	i = 1839
	j = e
	k = d
	goto a
V:
	x = 0
	J = ab
Y:
	aF = m.G5
	if J == aF {
		c = aF
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bV = m.G24
	if bU == bV {
		c = J
		goto l
	}
	bW = Fn3554(m, b+92)
	a = m.M
	if 0 <= bW {
		goto Z
	}
	h = x
	i = 1839
	j = e
	k = d
	goto a
aa:
	K = c
	goto W
l:
	if x == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G24
	bZ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[72])))
	if aI != bY {
		goto ab
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac&1 == 0 {
		goto ac
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	t = y
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+56))
	if aQ == 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if aR == 0 {
		goto x
	}
	b9 = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, f, t)
	a = m.M
	l = b9
y:
	if l != 0 {
		goto af
	}
	h = c
	i = 1840
	j = e
	k = d
	goto a
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = bX
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	if s != 0 {
		t = s
		goto ae
	}
	N = c
	O = 1840
	P = e
	Q = d
	goto L
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aK != 0 {
		goto ah
	}
	aN = aM
ai:
	b8 = m.Env.PyLong_FromLong(m, aN+1)
	a = m.M
	s = b8
	goto d
ab:
	b5 = m.G25
	if aI != b5 {
		goto aj
	}
	co = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b6 = m.Env.PyFloat_FromDouble(m, base.F64_add(co, float64(1)))
	a = m.M
	s = b6
	goto d
ac:
	aK = ac & 2
	aL = int32(uint32(ac) >> 3)
	if aL == 1 {
		goto ag
	}
	if aL != 2 {
		goto ak
	}
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bq = cm<<30 | cn
	if aK != 0 {
		goto al
	}
	br = bq
am:
	b0 = m.Env.PyLong_FromLongLong(m, br+1)
	a = m.M
	s = b0
	goto d
ak:
	b1 = m.G24
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+48))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	s = b4
	goto d
al:
	br = 0 - bq
	goto am
aj:
	b7 = m.Env.PyNumber_Add(m, c, y)
	a = m.M
	s = b7
	goto d
ah:
	aN = 0 - aM
	goto ai
x:
	if aP == 0 {
		goto an
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if ca != 0 {
		cb = Fn3507(m, f, t)
		a = m.M
		l = cb
		goto y
	}
an:
	cc = Fn3508(m, f, t)
	a = m.M
	l = cc
	goto y
af:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+52))
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+56))
	if aX == aU {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if aY == 0 {
		goto A
	}
	cd = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	n = cd
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	aZ = 1840
	if n == 0 {
		A = l
		B = c
		C = aZ
		D = e
		goto r
	}
	ch = m.Env.PyObject_SetItem(m, d, n, l)
	a = m.M
	if ch < 0 {
		A = l
		B = c
		C = aZ
		D = e
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	ad = m.T0[aa].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	if ad != 0 {
		x = c
		J = ad
		goto Y
	}
	goto aa
A:
	if aW == 0 {
		goto ao
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if ce != 0 {
		cf = Fn3507(m, f, c)
		a = m.M
		n = cf
		goto B
	}
ao:
	cg = Fn3508(m, f, c)
	a = m.M
	n = cg
	goto B
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		u = K
		v = a7
		w = d
		goto h
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	u = K
	v = a9
	w = d
	goto h
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
}
func Fn3883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, bh, b, i, bi, bj, V, bk, bl, bm, bn, bo, bp, W, bq, C int32
	var X, Y, br, Z, aa, ab, ac, bs, J, bt, y, ad, ae, bu, bv, bw int32
	var af, l, ag, bx, ah, K, by, ai, L, bz, aj, N, bA, ak, bB, bC int32
	var f, bD, bE, al, bF, am, bG, bH, bI, bJ, u, an, ao, ap, aq, ar int32
	var as, at, O, g, bK, bL, au, bM, av, bN, bO, bP, aw, bQ, z, ax int32
	var ay, az, aA, bR, bS, bT, bU, bV, bW, D, bX, bY, bZ, b0, o, b1 int32
	var b2, aB, p, b3, aC, aD, aE, aF, b4, P, b5, A, aG, aH, b6, b7 int32
	var b8, aI, j, b9, ca, Q, R, aJ, aK, aL, aM, k, aN, h, aO, cb int32
	var cc, cd, q, aP, aQ, aR, aS, aT, aU, aV, aW, S, aX, aY, ce, aZ int32
	var T, cf, a0, cg, ch, e, ci, cj, B, a1, E, a2, ck, cl, cm, cn int32
	var F, a3, a4, a5, a6, co, a7, cp, G, a8, a9, cq, H, ba, bb, r int32
	var s, t, bc, bd, v, w, be, bf, c, d, U, cr, bg, x, I int32
	n = 0
	bh = m.G0
	b = bh - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bi {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		I = n
	}
g:
	m.G0 = b + 48
	return I
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3777(m, l0)
	a = m.M
	I = x
	goto g
a:
	U = 0
	cr = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if cr == U {
		x = U
		goto b
	}
	bg = m.G1
	Fn3879(m)
	a = m.M
	Fn3766(m, bg+53670, d, bg+3044)
	a = m.M
	x = U
	goto b
d:
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		c = l1
		d = w
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		c = l1
		d = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = l1
	d = w
	goto a
c:
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		c = r
		d = t
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	if bd != 0 {
		c = r
		d = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = r
	d = t
	goto a
h:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = m.Env.PyObject_IsInstance(m, b3, p)
	a = m.M
	if aC != -1 {
		goto D
	}
	v = p
	w = 251
	goto d
C:
	if l2 != 0 {
		goto E
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	Fn3884(m, l, b+32, b+28, b+24)
	a = m.M
	Fn3860(m, l, b+44, b+40, b+36)
	a = m.M
	bx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[75])))
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ai == ag {
		goto F
	}
	L = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, K, ah)
	a = m.M
	if L == 0 {
		D = L
		goto i
	}
	g = L
G:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = m.G28
	if bK != bL {
		goto H
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if au <= bM>>1 {
		goto I
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = av
	bN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+av<<2)))
	aw = bO
J:
	z = aw
K:
	if z == 0 {
		D = g
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn3859(m, l, bR, bS, bT)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3789(m, l, bU, bV, bW)
	a = m.M
	c = l
	d = 256
	goto a
L:
	ac = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[73])))
	J = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[74])))
	bt = *(*int32)(unsafe.Add(a, uint32(J)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bs, J, bt)
	a = m.M
	if y == 0 {
		goto M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ad {
		p = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ad + 1
	p = y
	goto h
B:
	if l2 != 0 {
		goto N
	}
	c = l1
	d = 248
	goto a
A:
	bj = m.G5
	if l2 == bj {
		goto O
	}
	V = 245
	if l2 == 0 {
		c = l1
		d = V
		goto a
	}
	bk = m.G1
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+36199)
	a = m.M
	c = l1
	d = V
	goto a
O:
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bo = m.G5
	if bn != bo {
		goto L
	}
	bp = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < W {
		goto P
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = W + 1
P:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	br = m.G5
	I = br
	goto g
N:
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		x = Z
		goto b
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	x = ab
	goto b
M:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto o
	}
	bu = m.G13
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, ae, bv)
	a = m.M
	if bw != 0 {
		goto Q
	}
	c = l1
	d = 251
	goto a
o:
	af = Fn3769(m, J)
	a = m.M
	if af != 0 {
		p = af
		goto h
	}
	c = l1
	d = 251
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
i:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn3859(m, l, bX, bY, bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3749(m, b0)
	a = m.M
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3749(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3749(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	aB = 258
	if D == o {
		c = l
		d = aB
		goto a
	}
	r = l
	s = D
	t = aB
	goto c
F:
	O = m.Env.PyObject_GetAttr(m, K, ah)
	a = m.M
	if O == 0 {
		D = O
		goto i
	}
	g = O
	goto G
E:
	bz = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[75])))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ak == 0 {
		goto R
	}
	bB = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, N, aj)
	a = m.M
	f = bB
S:
	if f != 0 {
		goto T
	}
	c = l1
	d = 258
	goto a
R:
	bC = m.Env.PyObject_GetAttr(m, N, aj)
	a = m.M
	f = bC
	goto S
T:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bE = m.G28
	if bD != bE {
		goto U
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if al <= bF>>1 {
		goto V
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+am<<2)))
	u = bH
p:
	if u != 0 {
		goto W
	}
	v = f
	w = 258
	goto d
U:
	bJ = Fn3886(m, f)
	a = m.M
	u = bJ
	goto p
V:
	bI = Fn3885(m, f)
	a = m.M
	u = bI
	goto p
W:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		x = ar
		goto b
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	x = at
	goto b
H:
	bQ = Fn3886(m, g)
	a = m.M
	z = bQ
	goto K
I:
	bP = Fn3885(m, g)
	a = m.M
	aw = bP
	goto J
D:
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
	if aC != 0 {
		goto e
	}
	aF = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[73])))
	P = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[74])))
	b5 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b4, P, b5)
	a = m.M
	if A == 0 {
		goto X
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		j = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aG + 1
	j = A
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ca = m.G27
	if b9 == ca {
		goto Y
	}
	k = j
	aN = b + 16
	h = 0
	aO = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cc = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cb
	cd = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[77])))
	if q == 0 {
		goto aa
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aP + 1
ab:
	aQ = m.Env.PyObject_Vectorcall(m, k, aN, aO, q)
	a = m.M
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
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if aQ != 0 {
		goto ac
	}
	c = l1
	d = 252
	goto a
aa:
	H = 252
	if h == 0 {
		r = l1
		s = k
		t = H
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		r = l1
		s = k
		t = H
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		r = l1
		s = k
		t = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = l1
	s = k
	t = H
	goto c
e:
	ce = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[75])))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(T)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if a0 == 0 {
		goto ad
	}
	cg = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, T, aZ)
	a = m.M
	e = cg
ae:
	if e != 0 {
		goto af
	}
	c = l1
	d = 254
	goto a
X:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto w
	}
	b6 = m.G13
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aH, b7)
	a = m.M
	if b8 != 0 {
		goto ag
	}
	c = l1
	d = 252
	goto a
w:
	aI = Fn3769(m, P)
	a = m.M
	if aI != 0 {
		j = aI
		goto t
	}
	c = l1
	d = 252
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aJ + 1
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	k = Q
	aN = b + 12
	h = R
	aO = 2
	goto Z
ac:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aQ
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
ad:
	ch = m.Env.PyObject_GetAttr(m, T, aZ)
	a = m.M
	e = ch
	goto ae
af:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = m.G28
	B = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ci != cj {
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a1 <= E {
		goto y
	}
	if E <= a1>>1 {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a2 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E + 1
	ck = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(ck+E<<2))) = B
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	co = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < a7 {
		goto al
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = a7 + 1
al:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	cq = m.G5
	I = cq
	goto g
aj:
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	F = m.Env.PyObject_VectorcallMethod(m, cn, b+12, int32(-2147483646), int32(0))
	a = m.M
	if F != 0 {
		goto am
	}
	v = e
	w = 254
	goto d
y:
	cl = m.Env.PyList_Append(m, e, B)
	a = m.M
	if 0 <= cl {
		goto f
	}
	v = e
	w = 254
	goto d
am:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto f
}
func Fn4220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, bn, b, V, F, G, W, H, X, I, Y, J, bo, bp, Z, bq int32
	var aa, br, ab, v, bs, K, bt, w, ac, L, N, ad, O, ae, bu, af int32
	var bv, ag, n, bw, ah, ai, bx, by, bz, o, aj, bA, p, bB, P, bC int32
	var q, ak, al, bD, bE, bF, am, d, bG, bH, Q, R, an, ao, ap, aq int32
	var k, r, ar, as, s, at, au, av, aw, ax, bI, S, bJ, t, ay, az int32
	var bK, bL, bM, aA, e, bN, bO, T, U, aB, aC, aD, aE, f, c, aF int32
	var aG, bP, h, aH, l, aI, aJ, aK, aL, aM, aN, aO, bQ, aP, bR, aQ int32
	var bS, bT, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var i, j, a5, a6, a7, a8, g, x, a9, ba, y, bb, bc, z, bd, be int32
	var bf, A, bU, bV, bW, B, bg, bh, C, bi, bj, D, bk, bl, bm, u int32
	var bX, bY int64
	_, _, _ = bw, bz, bW
	E = 0
	bn = m.G0
	b = bn - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	V = m.G1
	bX = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	if l3 == E {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto e
	}
	if F == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 25601
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	bw = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	ah = n + 6388
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto J
	}
	ai = 3
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, n+122245, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	bm = m.G1
	Fn4137(m, bm+25569, 65, bm+2021)
	a = m.M
	u = 0
c:
	m.G0 = b + 112
	return u
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 25601
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27185
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, A+122245, b+32)
	a = m.M
	goto e
a:
	aj = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bB = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[80])))
	P = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[81])))
	bC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bB, P, bC)
	a = m.M
	if q == 0 {
		goto L
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		d = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
	d = q
t:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = m.G27
	if bG == bH {
		goto M
	}
	k = 0
	r = d
	ar = b + 84
	as = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	s = Fn4136(m, r, ar, as)
	a = m.M
	if k == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if s == 0 {
		goto i
	}
	ax = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[80])))
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[82])))
	bJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bI, S, bJ)
	a = m.M
	if t == 0 {
		goto O
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		e = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ay + 1
	e = t
v:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bO = m.G27
	if bN == bO {
		goto P
	}
	f = e
	c = 0
	aF = b + 80 | 4
	aG = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bP = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[83])))
	if h == 0 {
		goto R
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aH + 1
S:
	l = m.Env.PyObject_Vectorcall(m, f, aF, aG, h)
	a = m.M
	if c == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if l != 0 {
		goto T
	}
	aO = m.G1
	Fn4137(m, aO+25569, 78, aO+2021)
	a = m.M
U:
	a1 = 0
	i = a1
	j = a1
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if j == 0 {
		g = i
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		g = i
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		g = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = i
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		u = g
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		u = g
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		u = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = g
	goto c
o:
	switch l2 + -2 {
	case 0:
		L = E
		goto z
	case 1:
		goto V
	default:
		goto G
	}
p:
	J = 0
	bo = m.G1
	bp = Fn4214(m, l3, l1+l2<<2, b+80, J, b+64, l2, F, bo+25601, J)
	a = m.M
	if bp < J {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		v = Z
		goto W
	}
	bq = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < aa {
		goto X
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = aa + 1
X:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	v = ab
W:
	if 1 < uint32(l2) {
		o = v
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bs == 0 {
		bf = l2
		goto s
	}
	K = l2 + 1
	if K == 2 {
		o = v
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+64+K<<2)))
	if bt == 0 {
		bf = K
		goto s
	}
	o = v
	goto a
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto p
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	goto q
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto r
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	if L != 0 {
		o = L
		goto a
	}
	bu = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < af {
		goto ad
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = af + 1
ad:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	o = ag
	goto a
V:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	L = w
	goto z
H:
	ah = n + 6849
	goto I
J:
	ai = 2
	goto K
A:
	a4 = m.G1
	Fn4137(m, a4+25569, a2, a4+2021)
	a = m.M
	i = 0
	j = a3
	goto k
B:
	a2 = 78
	a3 = 0
	goto A
i:
	a0 = m.G1
	Fn4137(m, a0+25569, 77, a0+2021)
	a = m.M
	g = 0
	goto d
L:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto af
	}
	bD = m.G13
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, al, bE)
	a = m.M
	if bF == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	am = Fn4139(m, P)
	a = m.M
	if am == 0 {
		goto i
	}
	d = am
	goto t
M:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ag:
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
ah:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto C
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	k = R
	r = Q
	ar = b + 80
	as = 2
	goto N
O:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto ai
	}
	bK = m.G13
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, az, bL)
	a = m.M
	if bM == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aA = Fn4139(m, S)
	a = m.M
	if aA == 0 {
		goto B
	}
	e = aA
	goto v
P:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto D
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	f = T
	c = U
	aF = b + 80
	aG = 2
	goto Q
R:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if c == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aZ = m.G1
	Fn4137(m, aZ+25569, 78, aZ+2021)
	a = m.M
	goto U
T:
	bQ = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[84])))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if aQ == 0 {
		goto al
	}
	bS = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, p, aP, l)
	a = m.M
	aR = bS
am:
	if 0 <= aR {
		goto an
	}
	a2 = 82
	a3 = l
	goto A
al:
	bT = m.Env.PyObject_SetAttr(m, p, aP, l)
	a = m.M
	aR = bT
	goto am
an:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		i = aS
		j = l
		goto k
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	i = aU
	j = l
	goto k
}
func Fn4382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, bi, b, W, x, X, G, Y, H, Z, I, aa, bj, bk, J, ab int32
	var K, ac, L, ad, y, bl, bm, bn, bo, bp, ae, af, N, O, bq, P int32
	var Q, l, n, br, bs, bt, bu, ag, c, ah, bv, bw, bx, ai, by, aj int32
	var bz, bA, d, R, bB, ak, bC, al, bD, bE, e, am, bF, S, bG, r int32
	var an, ao, bH, bI, bJ, ap, f, bK, aq, bL, ar, bM, bN, o, as, bO int32
	var bP, T, U, at, au, av, aw, ax, s, p, ay, q, az, aA, aB, aC int32
	var aD, aE, aF, bQ, k, aG, bR, bS, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, g, h, i, j, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, t, a4, u, z, a5, a6, A, a7, a8, B, a9, ba, v int32
	var C, bT, bU, bV, D, bb, bc, E, bd, be, F, bf, bg, bh, w int32
	var bW, bX int64
	_, _ = bn, bV
	V = 0
	bi = m.G0
	b = bi - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	W = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bX
	if l3 == V {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto p
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 20565
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27185
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, y+122245, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bh = m.G1
	Fn4266(m, bh+20524, 272, bh+1361)
	a = m.M
	w = 0
d:
	m.G0 = b + 112
	return w
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 20565
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27185
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, C+122245, b+32)
	a = m.M
	goto b
H:
	v = n + 2
	goto a
I:
	v = n + 3
	goto a
J:
	v = l2 + O
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
K:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bx = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[87])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aj == 0 {
		goto L
	}
	bz = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	d = bz
M:
	R = 0
	if d != 0 {
		goto N
	}
	aS = 285
O:
	aT = 0
	g = R
	h = aT
	i = aT
	j = aS
f:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto s
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if d == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		t = j
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		t = j
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		t = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = j
g:
	a4 = m.G1
	Fn4266(m, a4+20524, t, a4+1361)
	a = m.M
	u = 0
P:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		w = u
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		w = u
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		w = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto d
t:
	ae = 3
	af = l2 & ae
	if af == ae {
		Q = l2
		goto Q
	}
	N = b + 64 + l2<<2
	O = 0
R:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if bq == 0 {
		goto J
	}
	P = O + 1
	if af^P != 3 {
		N = N + 4
		O = P
		goto R
	}
	Q = l2 + P
Q:
	if uint32(l2) < 3 {
		goto e
	}
	l = b + 64 + Q<<2
	n = Q
S:
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if br == 0 {
		v = n
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bs != 0 {
		goto T
	}
	v = n + 1
	goto a
E:
	bo = m.G1
	bp = Fn4368(m, l3, X, b+80, b+64, l2, x, bo+20565)
	a = m.M
	if bp < 0 {
		goto b
	}
	goto t
p:
	if l2 != 3 {
		goto G
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	goto e
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	bj = m.G1
	bk = Fn4368(m, l3, X, b+80, b+64, l2, x, bj+20565)
	a = m.M
	if bk < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto t
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	goto q
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto r
T:
	bt = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bt == 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bu == 0 {
		goto I
	}
	ag = n + 4
	if ag != 3 {
		l = l + 16
		n = ag
		goto S
	}
	goto e
L:
	bA = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	d = bA
	goto M
N:
	bB = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[88])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if al == 0 {
		goto aa
	}
	bD = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	e = bD
ab:
	if e != 0 {
		goto ac
	}
	aS = 286
	goto O
aa:
	bE = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	e = bE
	goto ab
ac:
	am = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[89])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[90])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if r == 0 {
		goto ad
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		f = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	f = r
u:
	bK = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[91])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if ar == 0 {
		goto ae
	}
	bM = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	o = bM
af:
	as = 287
	if o == 0 {
		g = R
		h = f
		i = e
		j = as
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bP = m.G27
	if bO == bP {
		goto ag
	}
	ax = b + 84
	s = f
	p = 0
	ay = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	q = Fn4260(m, s, ax, ay)
	a = m.M
	if p == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aF = 0
	if q != 0 {
		goto ai
	}
	g = 0
	h = aF
	i = e
	j = as
	goto f
x:
	g = R
	h = 0
	i = e
	j = 287
	goto f
ad:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto aj
	}
	bH = m.G13
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ao, bI)
	a = m.M
	if bJ == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	ap = Fn4269(m, S)
	a = m.M
	if ap == 0 {
		goto x
	}
	f = ap
	goto u
ae:
	bN = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	o = bN
	goto af
ag:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = at + 1
ak:
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
al:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	ax = b + 80
	s = T
	p = U
	ay = 2
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bQ = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[92])))
	if k == 0 {
		goto am
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG + 1
an:
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[93])))
	aH = m.Env.PyObject_VectorcallMethod(m, bS, b+80, int32(-2147483646), k)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if aH != 0 {
		u = aH
		goto P
	}
	t = 282
	goto g
am:
	g = q
	h = aF
	i = e
	j = 282
	goto f
}
func Fn5156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, b, ad, bt, A, ae, K, af, L, ag, bu, bv, N, ah, O, ai int32
	var B, bw, bx, by, bz, bA, aj, P, Q, ak, bB, al, am, R, r, s int32
	var bC, bD, bE, bF, an, bG, t, S, e, ao, bH, bI, ap, aq, ar, C int32
	var as, at, bJ, au, T, d, D, f, i, bK, bL, av, bM, U, aw, V int32
	var ax, ay, W, X, az, aA, bN, bO, bP, aB, aC, aD, aE, Y, c, E int32
	var aF, aG, aH, bQ, Z, bR, w, aI, aJ, bS, bT, bU, aK, g, bV, aL int32
	var bW, aM, bX, bY, u, bZ, b0, aa, ab, aN, aO, aP, aQ, x, aR, v int32
	var aS, h, aT, aU, aV, aW, aX, aY, aZ, b1, b2, b3, b4, a0, a1, a2 int32
	var a3, a4, b5, ac, a5, b6, a6, b7, a7, n, o, p, a8, a9, j, k int32
	var l, ba, bb, bc, bd, be, bf, bg, bh, bi, q, F, bj, bk, G, bl int32
	var bm, y, H, b8, b9, ca, I, bn, bo, J, bp, bq, br, z int32
	var cb int64
	_, _ = by, ca
	bs = m.G0
	b = bs - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	cb = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto d
	}
	if A == 0 {
		goto r
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto s
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 68685
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27185
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, B+122245, b)
	a = m.M
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	br = m.G1
	Fn4944(m, br+68649, 258, br+3579)
	a = m.M
	z = 0
f:
	m.G0 = b + 80
	return z
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bn {
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bo
	if bo != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 68685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 27185
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, H+122245, b+32)
	a = m.M
	goto d
J:
	y = r + 2
	goto a
K:
	y = r + 3
	goto a
g:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = 0
	e = m.Env.PyList_New(m, S)
	a = m.M
	if e == S {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bH = m.G28
	if ao == bH {
		goto L
	}
	bI = m.G29
	if ao != bI {
		goto M
	}
L:
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if ap <= 1073741823 {
		goto N
	}
	T = 0
	d = t
	D = 0
t:
	f = 0
	i = T
l:
	if D != 0 {
		goto O
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = m.G28
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bK != bL {
		goto P
	}
	if av <= i {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bM+i<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if aw < 1073741824 {
		ay = aw
		W = U
		goto u
	}
	X = U
v:
	c = X
	E = i + 1
Q:
	if f == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aH = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[96])))
	Z = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[97])))
	bR = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, Z, bR)
	a = m.M
	if w == 0 {
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		g = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aI + 1
	g = w
w:
	bV = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[98])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aM == 0 {
		goto S
	}
	bX = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	u = bX
T:
	if u != 0 {
		goto U
	}
	n = g
	o = c
	p = 0
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		j = n
		k = p
		l = d
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		j = n
		k = p
		l = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = n
	k = p
	l = d
c:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if l == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if k == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if j == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	bi = m.G1
	Fn4944(m, bi+68649, 261, bi+3579)
	a = m.M
	q = S
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		z = q
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		z = q
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		z = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	z = q
	goto f
y:
	aj = (2 - l2) & 3
	if aj == 0 {
		R = l2
		goto V
	}
	P = l2
	Q = b + 56 + l2<<2
	ak = aj
W:
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bB == 0 {
		y = P
		goto a
	}
	al = P + 1
	am = ak + -1
	if am != 0 {
		P = al
		Q = Q + 4
		ak = am
		goto W
	}
	R = al
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	r = R
	s = b + 56 + R<<2
X:
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if bC == 0 {
		y = r
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bD != 0 {
		goto Y
	}
	y = r + 1
	goto a
G:
	bz = m.G1
	bA = Fn5146(m, l3, ae, b+64, b+56, l2, A, bz+68685)
	a = m.M
	if bA < 0 {
		goto d
	}
	goto y
r:
	if l2 != 2 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto g
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	bu = m.G1
	bv = Fn5146(m, l3, ae, b+64, b+56, l2, A, bu+68685)
	a = m.M
	if bv < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto y
H:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto s
Y:
	bE = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bE == 0 {
		goto J
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bF == 0 {
		goto K
	}
	an = r + 4
	if an != 2 {
		r = an
		s = s + 16
		goto X
	}
	goto g
M:
	ar = 0
	C = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if C != 0 {
		goto ad
	}
	as = 0
	j = ar
	k = as
	l = as
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 1
	aq = 0
	T = aq
	d = t
	D = aq
	goto t
ad:
	at = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bJ)+112))
	if au == at {
		j = ar
		k = at
		l = C
		goto c
	}
	T = -1
	d = C
	D = au
	goto t
ae:
	a7 = 0
	n = a7
	o = c
	p = a7
	goto b
af:
	Y = 0
	if f != 0 {
		n = Y
		o = f
		p = Y
		goto b
	}
	j = 0
	k = Y
	l = d
	goto c
i:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if f != 0 {
		goto ag
	}
	q = e
	goto j
O:
	az = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if az != 0 {
		c = az
		E = i
		goto Q
	}
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto i
	}
	bN = m.G18
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = Fn4968(m, aA, bO)
	a = m.M
	if bP == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
u:
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
	X = W
	goto v
P:
	if av <= i {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		X = V
		goto v
	}
	ay = ax
	W = V
	goto u
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(aD <= 1073741823) {
		q = e
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		q = e
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = e
	goto j
A:
	goto ae
R:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto ah
	}
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, aJ, bT)
	a = m.M
	if bU == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aK = Fn4947(m, Z)
	a = m.M
	if aK == 0 {
		goto A
	}
	g = aK
	goto w
S:
	bY = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	u = bY
	goto T
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = m.G27
	if bZ == b0 {
		goto ai
	}
	x = g
	aR = -2147483646
	v = 0
	aS = b + 68
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	h = Fn4931(m, x, aS, aR)
	a = m.M
	if v == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	aZ = 0
	if h != 0 {
		goto ak
	}
	n = 0
	o = c
	p = aZ
	goto b
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN + 1
al:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO + 1
am:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	x = aa
	aR = 3
	v = ab
	aS = b + 64
	goto aj
ak:
	b1 = m.G22
	if h == b1 {
		goto E
	}
	b2 = m.G21
	if h == b2 {
		goto E
	}
	b3 = m.G5
	if h != b3 {
		goto an
	}
E:
	b4 = m.G22
	a2 = base.B2i32(h == b4)
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if a2 == 0 {
		f = c
		i = E
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b5 <= ac {
		goto ap
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b6+ac<<2))) = c
	f = c
	i = E
	goto l
an:
	a0 = 0
	a1 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if a0 <= a1 {
		a2 = a1
		goto ao
	}
	n = a0
	o = c
	p = h
	goto b
ap:
	a6 = 0
	b7 = m.Env.PyList_Append(m, e, c)
	a = m.M
	if b7 == a6 {
		f = c
		i = E
		goto l
	}
	n = a6
	o = c
	p = aZ
	goto b
}
func Fn8217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, ag, br, A, ah, P, ai, Q, aj, bs, bt, R, ak, S, al int32
	var B, bu, bv, bw, bx, by, am, T, U, an, bz, ao, ap, V, n, o int32
	var bA, bB, bC, bD, aq, bE, d, c, ar, C, as, bF, bG, bH, bI, at int32
	var bJ, au, bK, bL, f, bM, av, bN, aw, bO, bP, e, ax, ay, bQ, q int32
	var bR, bS, W, bT, bU, bV, g, bW, bX, bY, bZ, b0, X, az, aA, aB int32
	var b1, r, aC, aD, aE, Y, aF, aG, Z, aH, aI, aJ, aK, b2, j, aL int32
	var b3, b4, b5, aM, aN, aO, b6, aP, b7, aQ, b8, b9, h, aR, aS, ca int32
	var aT, cb, aU, cc, cd, p, aV, aW, ce, cf, D, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, aa, ab, E, F, G, a6, a7, ac, a8, s, t, u int32
	var v, w, a9, ba, x, k, l, H, bb, bc, bd, be, bf, ad, cg, ae int32
	var I, af, bg, i, J, bh, bi, K, bj, bk, y, L, ch, ci, cj, N int32
	var bl, bm, O, bn, bo, bp, z int32
	var ck int64
	_, _ = bw, cj
	bq = m.G0
	b = bq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ag = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	ck = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	if l3 == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto p
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto q
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 76494
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27185
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, B+122245, b)
	a = m.M
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bp = m.G1
	Fn8000(m, bp+76454, 836, bp+3548)
	a = m.M
	z = 0
e:
	m.G0 = b + 80
	return z
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	if bm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 76494
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27185
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, L+122245, b+32)
	a = m.M
	goto c
K:
	y = n + 2
	goto a
L:
	y = n + 3
	goto a
f:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto M
	}
	ar = m.G1
	Fn8000(m, ar+76454, 845, ar+3548)
	a = m.M
	i = 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		z = i
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bj {
		z = i
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bk
	if bk != 0 {
		z = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = i
	goto e
r:
	am = (2 - l2) & 3
	if am == 0 {
		V = l2
		goto N
	}
	T = l2
	U = b + 56 + l2<<2
	an = am
O:
	bz = *(*int32)(unsafe.Add(a, uint32(U)))
	if bz == 0 {
		y = T
		goto a
	}
	ao = T + 1
	ap = an + -1
	if ap != 0 {
		T = ao
		U = U + 4
		an = ap
		goto O
	}
	V = ao
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = V
	o = b + 56 + V<<2
P:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if bA == 0 {
		y = n
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bB != 0 {
		goto Q
	}
	y = n + 1
	goto a
H:
	bx = m.G1
	by = Fn8137(m, l3, ah, b+64, b+56, l2, A, bx+76494)
	a = m.M
	if by < 0 {
		goto c
	}
	goto r
p:
	if l2 != 2 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto f
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	bs = m.G1
	bt = Fn8137(m, l3, ah, b+64, b+56, l2, A, bs+76494)
	a = m.M
	if bt < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto q
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bC == 0 {
		goto K
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bD == 0 {
		goto L
	}
	aq = n + 4
	if aq != 2 {
		n = aq
		o = o + 16
		goto P
	}
	goto f
M:
	C = 0
	as = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[101])))
	bG = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[102])))
	bH = m.Env.PyDict_SetItem(m, c, bF, bG)
	a = m.M
	if bH < C {
		goto s
	}
	bI = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[103])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if au == 0 {
		goto V
	}
	bK = m.T0[au].(func(*base.Module, int32, int32) int32)(m, d, at)
	a = m.M
	f = bK
W:
	if f == 0 {
		goto s
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[104])))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto X
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	e = bO
Y:
	if e == 0 {
		aa = C
		ab = f
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bQ = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[105])))
	bR = m.G5
	if q != bR {
		goto Z
	}
	bS = m.G5
	if e != bS {
		goto g
	}
	r = 1
h:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if r == 0 {
		goto aa
	}
	aE = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[106])))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= aF {
		j = Y
		goto v
	}
	aI = Y
	aJ = aF
	aK = aE + 976520
ab:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	j = b2
v:
	aL = 0
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[107])))
	b5 = m.Env.PyDict_SetItem(m, c, b4, j)
	a = m.M
	if b5 < aL {
		aa = j
		ab = aL
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
ac:
	b6 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[108])))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aQ == 0 {
		goto ad
	}
	b8 = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, d, aP)
	a = m.M
	h = b8
ae:
	aR = 846
	aS = 0
	if h != 0 {
		goto af
	}
	s = c
	t = d
	u = 0
	v = aS
	w = aR
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		x = s
		k = u
		l = v
		H = w
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		x = s
		k = u
		l = v
		H = w
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	x = s
	k = u
	l = v
	H = w
l:
	if l == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bf = m.G1
	Fn8000(m, bf+76454, H, bf+3548)
	a = m.M
	if x != 0 {
		ad = x
		goto y
	}
	i = 0
	goto b
z:
	if 1073741823 < af {
		i = I
		goto b
	}
	bg = af + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg
	if bg != 0 {
		i = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	i = I
	goto b
y:
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = ad
	I = 0
	af = cg
	goto z
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	ac = 0
	a8 = 845
	if E == ac {
		x = ac
		k = F
		l = G
		H = a8
		goto l
	}
	s = ac
	t = E
	u = F
	v = G
	w = a8
	goto x
k:
	E = aa
	F = 0
	G = ab
	goto o
s:
	aa = C
	ab = 0
	goto k
V:
	bL = m.Env.PyObject_GetAttr(m, d, at)
	a = m.M
	f = bL
	goto W
X:
	bP = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	e = bP
	goto Y
ag:
	b1 = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(b1 != 0)
	goto h
g:
	g = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if g != 0 {
		goto ah
	}
	E = C
	F = e
	G = 0
	goto o
Z:
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bT = m.G25
	if W == bT {
		goto g
	}
	bU = m.G24
	if W != bU {
		goto ai
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
ai:
	bV = m.G26
	if W != bV {
		goto g
	}
	if e != q {
		goto ag
	}
	r = 1
	goto h
ah:
	bW = m.G22
	if g == bW {
		goto B
	}
	bX = m.G21
	if g == bX {
		goto B
	}
	bY = m.G5
	if g != bY {
		goto aj
	}
B:
	bZ = m.G22
	X = base.B2i32(g == bZ)
ak:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto C
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aB = 0
	if aB <= X {
		r = X
		goto h
	}
	E = aB
	F = e
	G = 0
	goto o
aj:
	b0 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	X = b0
	goto ak
aa:
	aG = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[109])))
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aH {
		j = Z
		goto v
	}
	aI = Z
	aJ = aH
	aK = aG + 976524
	goto ab
ad:
	b9 = m.Env.PyObject_GetAttr(m, d, aP)
	a = m.M
	h = b9
	goto ae
af:
	ca = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[110])))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aU == 0 {
		goto al
	}
	cc = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, h, aT)
	a = m.M
	p = cc
am:
	if p != 0 {
		goto an
	}
	s = c
	t = d
	u = h
	v = aS
	w = aR
	goto x
al:
	cd = m.Env.PyObject_GetAttr(m, h, aT)
	a = m.M
	p = cd
	goto am
an:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	D = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483644), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if D == 0 {
		a1 = m.G1
		Fn8000(m, a1+76454, 846, a1+3548)
		a = m.M
		ad = c
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(a4 <= 1073741823) {
		i = c
		goto b
	}
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	ae = c
	I = c
	af = a5
	goto z
}
func Fn8312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, U, bD, z, am, V, an, W, ao, X, ap, Y, aq, bE, bF int32
	var Z, ar, aa, as, ab, at, ac, au, A, bG, bH, bI, bJ, bK, av, aw int32
	var ad, ax, ae, bL, ay, az, af, n, o, bM, bN, bO, bP, aA, aB, s int32
	var bQ, c, B, bR, aC, bS, bT, bU, aD, bV, bW, aE, bX, aF, aG, aH int32
	var aI, h, aJ, aK, bY, bZ, ag, ah, aL, aM, b0, C, D, t, ai, aj int32
	var aN, f, aO, aP, ak, d, e, b1, i, aQ, aR, aS, E, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, b2, b3, b4, b5, g, a1, b6, a2, a3, a4, a5 int32
	var a6, a7, a8, al, F, G, H, a9, ba, j, k, l, I, bb, bc, u int32
	var v, w, J, bd, be, bf, p, q, r, bg, bh, bi, bj, K, bk, bl int32
	var L, bm, bn, N, bo, bp, O, bq, br, x, P, b7, b8, b9, Q, bs int32
	var bt, R, bu, bv, S, bw, bx, T, by, bz, bA, y int32
	var bB, ca, cb int64
	_, _, _ = bI, bU, b9
	bC = m.G0
	b = bC - 144
	m.G0 = b
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	U = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	ca = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	if l3 == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto t
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A + 19366
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 27185
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, A+122245, b+16)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if R == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bx
	if bx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < by {
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bz
	if bz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	bA = m.G1
	Fn8000(m, bA+19326, 2570, bA+3548)
	a = m.M
	y = 0
d:
	m.G0 = b + 144
	return y
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bs {
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	if bt != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 19366
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 27185
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, P+122245, b+48)
	a = m.M
	goto b
L:
	x = o + 2
	goto a
M:
	x = o + 3
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+124))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	bR = m.G5
	if c != bR {
		goto N
	}
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 19817
	bS = m.G4
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, aC+122409, b)
	a = m.M
	j = 0
	k = B
	l = 2581
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if I == 0 {
		u = j
		v = k
		w = l
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		u = j
		v = k
		w = l
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		u = j
		v = k
		w = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	u = j
	v = k
	w = l
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	bf = m.G1
	Fn8000(m, bf+19326, w, bf+3548)
	a = m.M
	p = 0
	q = u
	r = v
x:
	if r == 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if N == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	O = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if O == 0 {
		y = p
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bq {
		y = p
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = br
	if br != 0 {
		y = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	y = p
	goto d
y:
	av = 0
	aw = (av - l2) & 3
	if aw == av {
		af = l2
		goto O
	}
	ad = b + 112 + l2<<2
	ax = aw
	ae = l2
P:
	bL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bL == 0 {
		x = ae
		goto a
	}
	ay = ae + 1
	az = ax + -1
	if az != 0 {
		ad = ad + 4
		ax = az
		ae = ay
		goto P
	}
	af = ay
O:
	if uint32(l2+-1) < 3 {
		goto e
	}
	n = b + 112 + af<<2
	o = af
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if bM == 0 {
		x = o
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bN != 0 {
		goto R
	}
	x = o + 1
	goto a
I:
	bJ = m.G1
	bK = Fn8137(m, l3, am, b+80, b+112, l2, z, bJ+19366)
	a = m.M
	if bK < 0 {
		goto b
	}
	goto y
t:
	if l2 != 4 {
		goto K
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ar + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = as + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = at + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	goto e
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	bE = m.G1
	bF = Fn8137(m, l3, am, b+80, b+112, l2, z, bE+19366)
	a = m.M
	if bF < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto y
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	goto u
w:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	goto v
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	goto w
R:
	bO = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bO == 0 {
		goto L
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bP == 0 {
		goto M
	}
	aA = 4
	aB = o + aA
	if aB != aA {
		n = n + 16
		o = aB
		goto Q
	}
	goto e
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = m.G9
	bW = m.G1
	if aD == bV {
		goto aa
	}
	aE = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[115])))
	bX = m.G33
	if aD != bX {
		goto ab
	}
aa:
	aF = m.Env.PyDict_Size(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		t = c
		ai = 1
		aj = aF
		goto z
	}
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + aH
	t = c
	ai = aH
	aj = aF
z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	if t != 0 {
		f = t
		aO = ai
		aP = aj
		goto A
	}
	aN = 0
ac:
	u = aN
	v = 0
	w = 2581
	goto f
A:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ak
	d = ak
	e = ak
B:
	b1 = Fn8157(m, f, aP, b+140, b+136, b+132, aO)
	a = m.M
	switch b1 + 1 {
	case 0:
		F = d
		G = e
		H = 2581
		goto ad
	case 1:
		goto ae
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if e == 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto r
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	E = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d == aS {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto s
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	aW = m.Env.PySequence_Contains(m, s, i)
	a = m.M
	if aV <= aW {
		goto af
	}
	al = 2582
C:
	F = E
	G = i
	H = al
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		j = F
		k = G
		l = H
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		j = F
		k = G
		l = H
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = F
	k = G
	l = H
	goto k
D:
	f = h
	aO = aI
	aP = 0
	goto A
ab:
	if aE == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aI = 0
	h = m.Env.PyObject_VectorcallMethod(m, aE, b+80, int32(-2147483647), aI)
	a = m.M
	if h != 0 {
		goto ah
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	aN = aJ
	goto ac
g:
	t = C
	ai = 0
	aj = D
	goto z
ag:
	b0 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	C = b0
	D = 0
	goto g
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bY = m.G29
	if aK == bY {
		goto D
	}
	bZ = m.G28
	if aK == bZ {
		goto D
	}
	ag = m.Env.PyObject_GetIter(m, h)
	a = m.M
	ah = 0
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		C = ag
		D = ah
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		C = ag
		D = ah
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	C = ag
	D = ah
	goto g
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		p = a6
		q = d
		r = e
		goto x
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	p = a8
	q = d
	r = e
	goto x
af:
	if aW != 1 {
		d = E
		e = i
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+52))
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)+56))
	if aZ == 0 {
		goto F
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 == 0 {
		goto F
	}
	b2 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, s, i)
	a = m.M
	g = b2
G:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	a1 = 2583
	if g == 0 {
		al = a1
		goto C
	}
	b6 = m.Env.PyObject_SetItem(m, bQ, E, g)
	a = m.M
	if b6 < 0 {
		al = a1
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto H
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d = E
	e = i
	goto B
F:
	if aY == 0 {
		goto ai
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if b3 != 0 {
		b4 = Fn8004(m, s, i)
		a = m.M
		g = b4
		goto G
	}
ai:
	b5 = Fn8005(m, s, i)
	a = m.M
	g = b5
	goto G
}
func Fn8485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, aa, bc, y, ab, J, ac, K, ad, bd, be, L, ae, N, af int32
	var z, bf, bg, bh, bi, bj, ag, O, P, ah, bk, ai, aj, Q, i, j int32
	var bl, bm, bn, bo, ak, bp, al, k, f, bq, am, br, bs, g, R, an int32
	var bt, ao, bu, ap, bv, bw, l, aq, ar, as, at, bx, A, au, by, av int32
	var bz, aw, bA, bB, d, B, bC, ax, bD, ay, bE, bF, c, s, bG, az int32
	var bH, bI, bJ, S, bK, bL, bM, aA, bN, bO, bP, aB, bQ, t, T, bR int32
	var aC, U, aD, aE, aF, aG, u, aH, V, W, X, bS, bT, Y, aI, bU int32
	var Z, bV, bW, bX, aJ, bY, bZ, b0, b1, b2, aK, b3, b4, b5, aL, b6 int32
	var aM, b7, b8, b9, ca, cb, aN, cc, cd, ce, cf, cg, ch, aO, aP, ci int32
	var v, aQ, aR, cj, ck, n, aS, e, aT, aU, aV, aW, aX, aY, aZ, C int32
	var D, E, a0, a1, o, p, a2, a3, h, F, a4, a5, w, G, cl, cm int32
	var cn, H, a6, a7, I, a8, a9, ba, x int32
	var co int64
	var cp, cq, q, r float64
	_, _ = bh, cn
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	co = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = co
	if l3 == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto p
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 85886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27185
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, z+122245, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	ba = m.G1
	Fn8389(m, ba+85835, 277, ba+1881)
	a = m.M
	x = 0
g:
	m.G0 = b + 80
	return x
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 85886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27185
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, G+122245, b+32)
	a = m.M
	goto e
C:
	w = i + 2
	goto d
D:
	w = i + 3
	goto d
h:
	bp = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[118])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if am == 0 {
		goto E
	}
	br = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, al)
	a = m.M
	g = br
F:
	R = 0
	an = 278
	if g == R {
		aX = an
		goto r
	}
	bt = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[118])))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ap == 0 {
		goto G
	}
	bv = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, k, ao)
	a = m.M
	l = bv
H:
	if l != 0 {
		goto I
	}
	C = 0
	D = g
	E = an
k:
	Fn8367(m, D)
	a = m.M
	Fn8367(m, C)
	a = m.M
	a0 = m.G1
	Fn8389(m, a0+85835, E, a0+1881)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a1 == 0 {
		h = R
		goto l
	}
	o = R
	p = a1
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		h = o
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		h = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = o
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		x = h
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		x = h
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		x = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = h
	goto g
s:
	ag = (2 - l2) & 3
	if ag == 0 {
		Q = l2
		goto J
	}
	O = l2
	P = b + 72 + l2<<2
	ah = ag
K:
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if bk == 0 {
		w = O
		goto d
	}
	ai = O + 1
	aj = ah + -1
	if aj != 0 {
		O = ai
		P = P + 4
		ah = aj
		goto K
	}
	Q = ai
J:
	if uint32(l2+1) < 3 {
		goto h
	}
	i = Q
	j = b + 72 + Q<<2
L:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if bl == 0 {
		w = i
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bm != 0 {
		goto M
	}
	w = i + 1
	goto d
z:
	bi = m.G1
	bj = Fn8446(m, l3, ab, b+56, b+72, l2, y, bi+85886)
	a = m.M
	if bj < 0 {
		goto e
	}
	goto s
p:
	if l2 != 2 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto h
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	bd = m.G1
	be = Fn8446(m, l3, ab, b+56, b+72, l2, y, bd+85886)
	a = m.M
	if be < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto s
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto q
M:
	bn = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bn == 0 {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bo == 0 {
		goto D
	}
	ak = i + 4
	if ak != 2 {
		i = ak
		j = j + 16
		goto L
	}
	goto h
E:
	bs = m.Env.PyObject_GetAttr(m, f, al)
	a = m.M
	g = bs
	goto F
t:
	C = aY
	D = 0
	E = aZ
	goto k
r:
	aY = 0
	aZ = aX
	goto t
G:
	bw = m.Env.PyObject_GetAttr(m, k, ao)
	a = m.M
	l = bw
	goto H
I:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if g == l {
		goto R
	}
	bx = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[119])))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		o = A
		p = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
	o = A
	p = f
	goto m
R:
	by = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[120])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if aw == 0 {
		goto S
	}
	bA = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	d = bA
T:
	B = 280
	if d == 0 {
		aX = B
		goto r
	}
	bC = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[120])))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ay == 0 {
		goto U
	}
	bE = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, k, ax)
	a = m.M
	c = bE
V:
	if c == 0 {
		aY = d
		aZ = B
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = m.G25
	if s != bG {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G25
	if az != bH {
		goto X
	}
	cp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bI = m.G22
	if base.F64_lt(cq, cp) == 0 {
		goto b
	}
	e = bI
a:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	o = e
	p = f
	goto m
S:
	bB = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	d = bB
	goto T
U:
	bF = m.Env.PyObject_GetAttr(m, k, ax)
	a = m.M
	c = bF
	goto V
n:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		e = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
	e = n
	goto a
i:
	ck = m.G21
	n = ck
	goto n
y:
	cj = m.G22
	if aR < 0 {
		n = cj
		goto n
	}
	goto i
o:
	if v == 0 {
		goto i
	}
	if t&2 != 0 {
		goto Y
	}
	aQ = v
Z:
	aR = aQ
	goto y
b:
	ci = m.G21
	e = ci
	goto a
c:
	aO = 0
	aP = m.Env.PyObject_RichCompare(m, d, c, aO)
	a = m.M
	if aP == aO {
		C = d
		D = c
		E = B
		goto k
	}
	e = aP
	goto a
W:
	bP = m.G24
	if s != bP {
		goto aa
	}
	if d == c {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G24
	if aB != bQ {
		goto ab
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != T {
		goto ac
	}
	u = int32(uint32(t) >> 3)
ad:
	if u == 0 {
		goto i
	}
	if u == 1 {
		goto ae
	}
	aH = u<<2 + 8
	V = u
	W = d + aH
	X = c + aH
af:
	bS = *(*int32)(unsafe.Add(a, uint32(W)))
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bS - bT
	if uint32(V) < 2 {
		v = Y
		goto o
	}
	aI = -4
	if Y == 0 {
		V = V + -1
		W = W + aI
		X = X + aI
		goto af
	}
	v = Y
	goto o
X:
	bJ = m.G24
	if az != bJ {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(S) {
		goto ag
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bL = m.G22
	if base.F64_lt(q, base.F64_convert_i32_s(bK*(1-S&3))) == 0 {
		goto b
	}
	e = bL
	goto a
ag:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto ah
	}
	bM = m.G22
	if base.F64_lt(q, float64(0)) == 0 {
		goto b
	}
	e = bM
	goto a
ah:
	aA = S & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto ai
	}
	if 1 < uint32(aA) {
		goto b
	}
	bN = m.G22
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = bN
	goto a
ai:
	bO = m.G22
	if aA == 0 {
		e = bO
		goto a
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = cg - ch
	goto o
aa:
	b0 = m.G26
	if s != b0 {
		goto aj
	}
	if d == c {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = m.G26
	if b1 != b2 {
		goto c
	}
	aK = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aK != -1 {
		goto ak
	}
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 != 0 {
		C = d
		D = c
		E = B
		goto k
	}
ak:
	b4 = m.G21
	b5 = m.G22
	if aK < 0 {
		goto al
	}
	aL = b4
am:
	e = aL
	goto a
ab:
	bU = m.G25
	if aB != bU {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Z) {
		goto an
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bW = m.G22
	if base.F64_gt(r, base.F64_convert_i32_s(bV*(1-Z&3))) != 0 {
		e = bW
		goto a
	}
	goto b
ac:
	bR = m.G22
	aC = 3
	U = t & aC
	aD = T & aC
	if uint32(aD) < uint32(U) {
		n = bR
		goto n
	}
	if uint32(U) < uint32(aD) {
		goto i
	}
	aE = 3
	aF = int32(uint32(t) >> (uint(aE) % 32))
	aG = (aF - int32(uint32(T)>>(uint(aE)%32))) * (1 - U)
	if aG != 0 {
		aR = aG
		goto y
	}
	u = aF
	goto ad
an:
	if uint64(base.I64_reinterpret_f64(r)<<1) < 18437736874454810624 {
		goto ao
	}
	bX = m.G22
	if base.F64_gt(r, float64(0)) == 0 {
		goto b
	}
	e = bX
	goto a
ao:
	aJ = Z & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto ap
	}
	bY = m.G22
	if 1 < uint32(aJ) {
		e = bY
		goto a
	}
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ap:
	if aJ == 0 {
		goto b
	}
	bZ = m.G22
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bZ
	goto a
aj:
	b6 = m.G30
	if s != b6 {
		goto aq
	}
	if d == c {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = m.G30
	if aM != b7 {
		goto ar
	}
	b8 = Fn8486(m, d, c)
	a = m.M
	e = b8
	goto a
al:
	aL = b5
	goto am
aq:
	cb = m.G31
	if s != cb {
		goto c
	}
	if d == c {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = m.G31
	if aN != cc {
		goto as
	}
	cd = Fn8488(m, d, c)
	a = m.M
	e = cd
	goto a
ar:
	b9 = m.G31
	if aM != b9 {
		goto c
	}
	ca = Fn8487(m, d, c)
	a = m.M
	e = ca
	goto a
as:
	ce = m.G30
	if aN != ce {
		goto c
	}
	cf = Fn8489(m, d, c)
	a = m.M
	e = cf
	goto a
Y:
	aQ = 0 - v
	goto Z
}
func Fn8490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, aa, bb, y, ab, J, ac, K, ad, bc, bd, L, ae, N, af int32
	var z, be, bf, bg, bh, bi, ag, O, P, ah, bj, ai, aj, Q, i, j int32
	var bk, bl, bm, bn, ak, bo, al, k, f, bp, am, bq, br, g, R, an int32
	var bs, ao, bt, ap, bu, bv, l, aq, ar, as, at, bw, A, au, bx, av int32
	var by, aw, bz, bA, d, B, bB, ax, bC, ay, bD, bE, c, s, bF, az int32
	var bG, bH, bI, S, bJ, bK, bL, aA, bM, bN, bO, aB, bP, t, T, aC int32
	var U, aD, bQ, aE, aF, aG, u, aH, V, W, X, bR, bS, Y, aI, bT int32
	var Z, bU, bV, bW, aJ, bX, bY, bZ, b0, b1, aK, b2, b3, b4, aL, b5 int32
	var aM, b6, b7, b8, b9, ca, aN, cb, cc, cd, ce, cf, cg, ch, aO, v int32
	var aP, aQ, ci, cj, n, aR, e, aS, aT, aU, aV, aW, aX, aY, C, D int32
	var E, aZ, a0, o, p, a1, a2, h, F, a3, a4, w, G, ck, cl, cm int32
	var H, a5, a6, I, a7, a8, a9, x int32
	var cn int64
	var co, cp, q, r float64
	_, _ = bg, cm
	ba = m.G0
	b = ba - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	cn = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	if l3 == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto p
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 92392
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27185
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+122245, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	a9 = m.G1
	Fn8389(m, a9+92341, 282, a9+1881)
	a = m.M
	x = 0
g:
	m.G0 = b + 80
	return x
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 92392
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27185
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, G+122245, b+32)
	a = m.M
	goto e
C:
	w = i + 2
	goto d
D:
	w = i + 3
	goto d
h:
	bo = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[118])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if am == 0 {
		goto E
	}
	bq = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, al)
	a = m.M
	g = bq
F:
	R = 0
	an = 283
	if g == R {
		aW = an
		goto r
	}
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[118])))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ap == 0 {
		goto G
	}
	bu = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, k, ao)
	a = m.M
	l = bu
H:
	if l != 0 {
		goto I
	}
	C = 0
	D = g
	E = an
k:
	Fn8367(m, D)
	a = m.M
	Fn8367(m, C)
	a = m.M
	aZ = m.G1
	Fn8389(m, aZ+92341, E, aZ+1881)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0 == 0 {
		h = R
		goto l
	}
	o = R
	p = a0
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		h = o
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		h = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = o
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		x = h
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		x = h
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		x = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = h
	goto g
s:
	ag = (2 - l2) & 3
	if ag == 0 {
		Q = l2
		goto J
	}
	O = l2
	P = b + 72 + l2<<2
	ah = ag
K:
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if bj == 0 {
		w = O
		goto d
	}
	ai = O + 1
	aj = ah + -1
	if aj != 0 {
		O = ai
		P = P + 4
		ah = aj
		goto K
	}
	Q = ai
J:
	if uint32(l2+1) < 3 {
		goto h
	}
	i = Q
	j = b + 72 + Q<<2
L:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if bk == 0 {
		w = i
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bl != 0 {
		goto M
	}
	w = i + 1
	goto d
z:
	bh = m.G1
	bi = Fn8446(m, l3, ab, b+56, b+72, l2, y, bh+92392)
	a = m.M
	if bi < 0 {
		goto e
	}
	goto s
p:
	if l2 != 2 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto h
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	bc = m.G1
	bd = Fn8446(m, l3, ab, b+56, b+72, l2, y, bc+92392)
	a = m.M
	if bd < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto s
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto q
M:
	bm = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bm == 0 {
		goto C
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bn == 0 {
		goto D
	}
	ak = i + 4
	if ak != 2 {
		i = ak
		j = j + 16
		goto L
	}
	goto h
E:
	br = m.Env.PyObject_GetAttr(m, f, al)
	a = m.M
	g = br
	goto F
t:
	C = aX
	D = 0
	E = aY
	goto k
r:
	aX = 0
	aY = aW
	goto t
G:
	bv = m.Env.PyObject_GetAttr(m, k, ao)
	a = m.M
	l = bv
	goto H
I:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if g == l {
		goto R
	}
	bw = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[119])))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		o = A
		p = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
	o = A
	p = f
	goto m
R:
	bx = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[120])))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aw == 0 {
		goto S
	}
	bz = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	d = bz
T:
	B = 285
	if d == 0 {
		aW = B
		goto r
	}
	bB = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[120])))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ay == 0 {
		goto U
	}
	bD = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, k, ax)
	a = m.M
	c = bD
V:
	if c == 0 {
		aX = d
		aY = B
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G25
	if s != bF {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = m.G25
	if az != bG {
		goto X
	}
	co = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cp = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bH = m.G22
	if base.F64_gt(cp, co) == 0 {
		goto b
	}
	e = bH
a:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	o = e
	p = f
	goto m
S:
	bA = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	d = bA
	goto T
U:
	bE = m.Env.PyObject_GetAttr(m, k, ax)
	a = m.M
	c = bE
	goto V
n:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		e = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
	e = n
	goto a
i:
	cj = m.G21
	n = cj
	goto n
y:
	ci = m.G22
	if 0 < aQ {
		n = ci
		goto n
	}
	goto i
o:
	if v == 0 {
		goto i
	}
	if t&2 != 0 {
		goto Y
	}
	aP = v
Z:
	aQ = aP
	goto y
c:
	aO = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if aO == 0 {
		C = d
		D = c
		E = B
		goto k
	}
	e = aO
	goto a
b:
	ch = m.G21
	e = ch
	goto a
W:
	bO = m.G24
	if s != bO {
		goto aa
	}
	if d == c {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G24
	if aB != bP {
		goto ab
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != T {
		goto ac
	}
	u = int32(uint32(t) >> 3)
ad:
	if u == 0 {
		goto i
	}
	if u == 1 {
		goto ae
	}
	aH = u<<2 + 8
	V = u
	W = d + aH
	X = c + aH
af:
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bR - bS
	if uint32(V) < 2 {
		v = Y
		goto o
	}
	aI = -4
	if Y == 0 {
		V = V + -1
		W = W + aI
		X = X + aI
		goto af
	}
	v = Y
	goto o
X:
	bI = m.G24
	if az != bI {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(S) {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = m.G22
	if base.F64_gt(q, base.F64_convert_i32_s(bJ*(1-S&3))) == 0 {
		goto b
	}
	e = bK
	goto a
ag:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto ah
	}
	bL = m.G22
	if base.F64_gt(q, float64(0)) == 0 {
		goto b
	}
	e = bL
	goto a
ah:
	aA = S & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto ai
	}
	bM = m.G22
	if 1 < uint32(aA) {
		e = bM
		goto a
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
ai:
	if aA == 0 {
		goto b
	}
	bN = m.G22
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bN
	goto a
ae:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = cf - cg
	goto o
aa:
	bZ = m.G26
	if s != bZ {
		goto aj
	}
	if d == c {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G26
	if b0 != b1 {
		goto c
	}
	aK = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aK != -1 {
		goto ak
	}
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 != 0 {
		C = d
		D = c
		E = B
		goto k
	}
ak:
	b3 = m.G21
	b4 = m.G22
	if 0 < aK {
		goto al
	}
	aL = b3
am:
	e = aL
	goto a
ab:
	bT = m.G25
	if aB != bT {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Z) {
		goto an
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bV = m.G22
	if base.F64_lt(r, base.F64_convert_i32_s(bU*(1-Z&3))) == 0 {
		goto b
	}
	e = bV
	goto a
ac:
	aC = 3
	U = t & aC
	aD = T & aC
	if uint32(aD) < uint32(U) {
		goto i
	}
	bQ = m.G22
	if uint32(U) < uint32(aD) {
		n = bQ
		goto n
	}
	aE = 3
	aF = int32(uint32(t) >> (uint(aE) % 32))
	aG = (aF - int32(uint32(T)>>(uint(aE)%32))) * (1 - U)
	if aG != 0 {
		aQ = aG
		goto y
	}
	u = aF
	goto ad
an:
	if uint64(base.I64_reinterpret_f64(r)<<1) < 18437736874454810624 {
		goto ao
	}
	bW = m.G22
	if base.F64_lt(r, float64(0)) == 0 {
		goto b
	}
	e = bW
	goto a
ao:
	aJ = Z & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto ap
	}
	if 1 < uint32(aJ) {
		goto b
	}
	bX = m.G22
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		e = bX
		goto a
	}
	goto c
ap:
	bY = m.G22
	if aJ == 0 {
		e = bY
		goto a
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aj:
	b5 = m.G30
	if s != b5 {
		goto aq
	}
	if d == c {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G30
	if aM != b6 {
		goto ar
	}
	b7 = Fn8491(m, d, c)
	a = m.M
	e = b7
	goto a
al:
	aL = b4
	goto am
aq:
	ca = m.G31
	if s != ca {
		goto c
	}
	if d == c {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G31
	if aN != cb {
		goto as
	}
	cc = Fn8493(m, d, c)
	a = m.M
	e = cc
	goto a
ar:
	b8 = m.G31
	if aM != b8 {
		goto c
	}
	b9 = Fn8492(m, d, c)
	a = m.M
	e = b9
	goto a
as:
	cd = m.G30
	if aN != cd {
		goto c
	}
	ce = Fn8494(m, d, c)
	a = m.M
	e = ce
	goto a
Y:
	aP = 0 - v
	goto Z
}
func Fn8529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, b, h, bp, y, z, J, bq, br, K, bs, L, bt, N, O, P int32
	var bu, Q, bv, R, S, T, bw, U, bx, V, W, X, by, Y, bz, Z int32
	var aa, ab, bA, ac, bB, ad, ae, af, bC, ag, bD, ah, ai, aj, bE, ak int32
	var bF, al, am, an, bG, ao, bH, ap, aq, bI, ar, as, bJ, bK, bL, bM int32
	var bN, A, bO, bP, bQ, bR, t, bS, bT, bU, c, at, au, bV, B, bW int32
	var o, av, aw, bX, bY, bZ, ax, d, b0, ay, b1, az, b2, b3, e, aA int32
	var aB, aC, b4, b5, C, D, aD, aE, aF, aG, f, i, aH, aI, b6, g int32
	var aJ, p, aK, aL, aM, aN, aO, aP, aQ, aR, aS, b7, b8, E, F, aT int32
	var aU, aV, aW, aX, aY, q, j, aZ, a0, a1, a2, a3, a4, a5, u, b9 int32
	var ca, cb, G, k, l, n, a6, a7, a8, a9, ba, bb, v, bc, bd, r int32
	var be, bf, H, w, bg, bh, bi, I, x, bj, bk, bl, bm, bn int32
	var s, cc, cd, ce, cf, cg int64
	_, _, _, _ = bN, bR, bU, cb
	bo = m.G0
	b = bo - 192
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	h = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bp
	cc = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	if l3 == 0 {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 68643
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 122704
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, t+122245, b+16)
	a = m.M
a:
	I = 0
y:
	x = *(*int32)(unsafe.Add(a, uint32(b+144+I)))
	if x == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
c:
	bl = I + 4
	if bl != 40 {
		I = bl
		goto y
	}
	bm = m.G1
	Fn8389(m, bm+68574, 515, bm+1881)
	a = m.M
	bn = 0
z:
	m.G0 = b + 192
	return bn
l:
	H = 0
A:
	w = *(*int32)(unsafe.Add(a, uint32(b+144+H)))
	if w == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
d:
	bi = H + 4
	if bi != 40 {
		H = bi
		goto A
	}
	bn = bf
	goto z
b:
	be = m.G1
	Fn8389(m, be+68574, r, be+1881)
	a = m.M
	bf = 0
	goto l
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if k == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	v = 549
	if l == 0 {
		r = v
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		r = v
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		r = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	r = v
	goto b
n:
	G = 0
	k = G
	l = G
	n = G
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 68643
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 122704
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, u+122245, b+48)
	a = m.M
	goto a
C:
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
D:
	au = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[128])))
	B = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[129])))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bV, B, bW)
	a = m.M
	if o == 0 {
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
	d = o
o:
	b0 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[130])))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if az == 0 {
		goto F
	}
	b2 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	e = b2
G:
	if e != 0 {
		goto H
	}
	aA = 0
	k = aA
	l = aA
	n = d
	goto e
j:
	if l2 != 1 {
		goto x
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 68643
	bO = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, A+107563, b)
	a = m.M
	goto a
k:
	bq = m.G1
	br = Fn8446(m, l3, l1+l2<<2, b+96, b+144, l2, y, bq+68643)
	a = m.M
	if br < 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if K != 0 {
		O = K
		goto I
	}
	bs = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < L {
		goto J
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = L + 1
J:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
	O = N
I:
	P = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if P != 0 {
		S = P
		goto K
	}
	bu = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < Q {
		goto L
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = Q + 1
L:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	S = R
K:
	T = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if T != 0 {
		W = T
		goto M
	}
	bw = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < U {
		goto N
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = U + 1
N:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = V
	W = V
M:
	X = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if X != 0 {
		aa = X
		goto O
	}
	by = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Y {
		goto P
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = Y + 1
P:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Z
	aa = Z
O:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ab != 0 {
		ae = ab
		goto Q
	}
	bA = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ac {
		goto R
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ac + 1
R:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	ae = ad
Q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if af != 0 {
		ai = af
		goto S
	}
	bC = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ag {
		goto T
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ag + 1
T:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ah
	ai = ah
S:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aj != 0 {
		am = aj
		goto U
	}
	bE = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ak {
		goto V
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = ak + 1
V:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = al
	am = al
U:
	an = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if an != 0 {
		aq = an
		goto W
	}
	bG = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ao {
		goto X
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ao + 1
X:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ap
	aq = ap
W:
	if l2 != 0 {
		goto Y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bI == 0 {
		goto B
	}
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ar != 0 {
		goto C
	}
	as = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as + 68643
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, as+107563, b+80)
	a = m.M
	goto a
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = z
	goto k
E:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto aa
	}
	bX = m.G13
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aw, bY)
	a = m.M
	if bZ == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ax = Fn8392(m, B)
	a = m.M
	if ax == 0 {
		goto n
	}
	d = ax
	goto o
F:
	b3 = m.Env.PyObject_GetAttr(m, d, ay)
	a = m.M
	e = b3
	goto G
H:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = m.G27
	if b4 == b5 {
		goto ab
	}
	f = 0
	i = e
	aH = b + 96 | 4
	aI = -2147483648
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	b6 = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[131])))
	if g == 0 {
		aR = f
		aS = i
		goto ad
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
ae:
	p = m.Env.PyObject_Vectorcall(m, i, aH, aI, g)
	a = m.M
	if f == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if p != 0 {
		goto af
	}
	aQ = 0
	aR = aQ
	aS = aQ
ad:
	k = aR
	l = aS
	n = 0
	goto e
ab:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	f = D
	i = C
	aH = b + 96
	aI = 1
	goto ac
af:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = m.G27
	if b7 == b8 {
		goto ai
	}
	aX = -2147483647
	aY = b + 100
	q = c
	j = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	aZ = Fn8382(m, q, aY, aX)
	a = m.M
	if j == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if aZ != 0 {
		bf = aZ
		goto l
	}
	r = 548
	goto b
ai:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aT + 1
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aU + 1
al:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aX = 2
	aY = b + 96
	q = E
	j = F
	goto aj
}
func Fn9024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bo, b, Z, u, aa, G, ab, H, ac, I, ad, bp, bq, J, ae int32
	var K, af, L, ag, v, br, bs, bt, bu, bv, ah, ai, N, O, bw, P int32
	var Q, n, o, bx, by, bz, bA, aj, e, ak, bB, R, bC, bD, S, T int32
	var al, am, an, ao, q, p, ap, aq, c, ar, as, at, au, av, aw, d int32
	var ax, ay, bE, bF, bG, az, bH, bI, bJ, aA, bK, aB, bL, aC, bM, bN int32
	var f, r, bO, bP, aD, bQ, g, aE, aF, aG, aH, bR, l, aI, bS, bT int32
	var w, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, U, aV, aW int32
	var aX, h, aY, aZ, a0, a1, a2, a3, a4, a5, a6, i, j, a7, bU, V int32
	var W, X, a8, x, y, a9, ba, k, z, bb, bc, A, bd, be, B, bf int32
	var bg, s, C, bV, bW, bX, D, bh, bi, E, bj, bk, F, bl, bm, bn int32
	var t int32
	var bY, bZ int64
	_, _ = bt, bX
	Y = 0
	bo = m.G0
	b = bo - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Z = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	if l3 == Y {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto n
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27185
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, v+122245, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	bn = m.G1
	Fn8890(m, bn+104812, 1296, bn+2197)
	a = m.M
	t = 0
f:
	m.G0 = b + 96
	return t
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27185
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, C+122245, b+32)
	a = m.M
	goto d
F:
	s = o + 2
	goto b
G:
	s = o + 3
	goto b
H:
	s = l2 + O
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
I:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = m.G27
	if bC == bD {
		goto J
	}
	q = e
	p = 0
	ap = b + 68
	aq = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	c = Fn8876(m, q, ap, aq)
	a = m.M
	if p == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if c != 0 {
		goto L
	}
	av = m.G1
	Fn8890(m, av+104812, 1299, av+2197)
	a = m.M
	k = 0
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		t = k
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		t = k
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		t = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = k
	goto f
r:
	ah = 3
	ai = l2 & ah
	if ai == ah {
		Q = l2
		goto M
	}
	N = b + 80 + l2<<2
	O = 0
N:
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if bw == 0 {
		goto H
	}
	P = O + 1
	if ai^P != 3 {
		N = N + 4
		O = P
		goto N
	}
	Q = l2 + P
M:
	if uint32(l2) < 3 {
		goto g
	}
	n = b + 80 + Q<<2
	o = Q
O:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if bx == 0 {
		s = o
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if by != 0 {
		goto P
	}
	s = o + 1
	goto b
C:
	bu = m.G1
	bv = Fn8994(m, l3, aa, b+64, b+80, l2, u, bu+105029)
	a = m.M
	if bv < 0 {
		goto d
	}
	goto r
n:
	if l2 != 3 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto g
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	bp = m.G1
	bq = Fn8994(m, l3, aa, b+64, b+80, l2, u, bp+105029)
	a = m.M
	if bq < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto r
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto o
D:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto p
P:
	bz = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bz == 0 {
		goto F
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bA == 0 {
		goto G
	}
	aj = o + 4
	if aj != 3 {
		n = n + 16
		o = aj
		goto O
	}
	goto g
J:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
W:
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
X:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	q = S
	p = T
	ap = b + 64
	aq = 2
	goto K
L:
	aw = 1300
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto Y
	}
	i = 0
	j = aw
a:
	a7 = m.G1
	Fn8890(m, a7+104812, j, a7+2197)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	V = 0
	W = i
	X = bU
Z:
	if 1073741823 < X {
		goto t
	}
	a8 = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if W == 0 {
		k = V
		goto h
	}
	x = V
	y = W
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		k = x
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		k = x
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = x
	goto h
Y:
	ax = 0
	ay = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[134])))
	bF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[135])))
	bG = m.Env.PyDict_SetItem(m, d, bE, bF)
	a = m.M
	if bG < ax {
		goto u
	}
	az = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[136])))
	bI = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[137])))
	bJ = m.Env.PyDict_SetItem(m, d, bH, bI)
	a = m.M
	if bJ < 0 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
ab:
	bK = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[138])))
	bL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aC == 0 {
		goto ac
	}
	bM = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, R, aB)
	a = m.M
	f = bM
ad:
	r = 0
	if f == r {
		h = r
		goto c
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[139])))
	aD = m.Env.PyDict_GetItemWithError(m, d, f)
	a = m.M
	if aD != 0 {
		g = aD
		goto ae
	}
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ != 0 {
		goto af
	}
	g = bP
ae:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aE + 1
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aH = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	l = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[141])))
	if l == 0 {
		goto ah
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
ai:
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[142])))
	w = m.Env.PyObject_VectorcallMethod(m, bT, b+64, int32(-2147483647), l)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if w != 0 {
		goto aj
	}
	i = d
	j = 1301
	goto a
z:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	i = a4
	j = a6
	goto a
c:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	a0 = 1301
	if h != 0 {
		goto ak
	}
	i = d
	j = a0
	goto a
ah:
	h = g
	goto c
af:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		h = r
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		h = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = r
	goto c
u:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		i = ax
		j = aw
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	U = 0
	aV = 1300
	if aU == U {
		a4 = U
		a5 = d
		a6 = aV
		goto z
	}
	i = U
	j = aV
	goto a
ac:
	bN = m.Env.PyObject_GetAttr(m, R, aB)
	a = m.M
	f = bN
	goto ad
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aR <= 1073741823) {
		x = c
		y = d
		goto aa
	}
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	V = c
	W = d
	X = aS
	goto Z
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(a1 <= 1073741823) {
		i = d
		j = a0
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	a3 = 1301
	if a2 != 0 {
		i = d
		j = a3
		goto a
	}
	a4 = d
	a5 = h
	a6 = a3
	goto z
}
func Fn9038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, V, a3, w, W, E, X, F, Y, a4, a5, G, Z, H, aa int32
	var x, a6, a7, a8, a9, ba, ab, I, J, ac, bb, ad, ae, K, j, k int32
	var bc, bd, be, bf, af, bg, ag, h, g, bh, ah, bi, bj, i, ai, aj int32
	var ak, al, am, an, ao, ap, bk, bl, d, aq, ar, as, L, bm, bn, c int32
	var at, au, o, bo, av, bp, bq, br, N, bs, bt, aw, bu, bv, ax, bw int32
	var y, O, ay, az, aA, aB, p, bx, aC, P, Q, R, by, bz, S, aD int32
	var bA, T, bB, bC, aE, bD, bE, bF, bG, bH, bI, bJ, bK, aF, bL, bM int32
	var aG, bN, bO, bP, bQ, bR, bS, aH, bT, bU, bV, bW, bX, bY, aI, U int32
	var bZ, b0, l, aJ, e, aK, aL, aM, aN, q, r, n, aO, aP, aQ, aR int32
	var aS, f, z, aT, aU, A, aV, aW, s, B, b1, b2, b3, C, aX, aY int32
	var D, aZ, a0, a1, t int32
	var b4 int64
	var b5, b6, u, v float64
	_, _ = a8, b3
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	b4 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	if l3 == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto g
	}
	if w == 0 {
		goto p
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27185
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, x+122245, b)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	a1 = m.G1
	Fn8890(m, a1+99105, 1561, a1+2197)
	a = m.M
	t = 0
i:
	m.G0 = b + 80
	return t
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto h
	}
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
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27185
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, B+122245, b+32)
	a = m.M
	goto g
C:
	s = j + 2
	goto e
D:
	s = j + 3
	goto e
j:
	bg = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[145])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ah == 0 {
		goto E
	}
	bi = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, ag)
	a = m.M
	i = bi
F:
	if i == 0 {
		goto f
	}
	ai = m.Env.PyObject_IsInstance(m, h, i)
	a = m.M
	if ai != -1 {
		goto G
	}
	r = i
	n = 0
r:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto s
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if n == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	aS = m.G1
	Fn8890(m, aS+99105, 1562, aS+2197)
	a = m.M
	f = 0
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = f
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		t = f
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		t = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = f
	goto i
t:
	ab = (2 - l2) & 3
	if ab == 0 {
		K = l2
		goto H
	}
	I = l2
	J = b + 72 + l2<<2
	ac = ab
I:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if bb == 0 {
		s = I
		goto e
	}
	ad = I + 1
	ae = ac + -1
	if ae != 0 {
		I = ad
		J = J + 4
		ac = ae
		goto I
	}
	K = ad
H:
	if uint32(l2+1) < 3 {
		goto j
	}
	j = K
	k = b + 72 + K<<2
J:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if bc == 0 {
		s = j
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bd != 0 {
		goto K
	}
	s = j + 1
	goto e
z:
	a9 = m.G1
	ba = Fn8994(m, l3, W, b+56, b+72, l2, w, a9+99132)
	a = m.M
	if ba < 0 {
		goto g
	}
	goto t
p:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto j
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a4 = m.G1
	a5 = Fn8994(m, l3, W, b+56, b+72, l2, w, a4+99132)
	a = m.M
	if a5 < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto t
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto q
K:
	be = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if be == 0 {
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bf == 0 {
		goto D
	}
	af = j + 4
	if af != 2 {
		j = af
		k = k + 16
		goto J
	}
	goto j
E:
	bj = m.Env.PyObject_GetAttr(m, g, ag)
	a = m.M
	i = bj
	goto F
G:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if ai != 0 {
		goto P
	}
	al = m.G21
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		f = al
		goto d
	}
	an = m.G21
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	f = an
	goto d
P:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
Q:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, bl, b+56, int32(-2147483647), ap)
	a = m.M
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
	if d == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
R:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	c = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483647), L)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if c == 0 {
		r = d
		n = L
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G25
	if o != bo {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G25
	if av != bp {
		goto T
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bq = m.G22
	if base.F64_ne(b6, b5) != 0 {
		goto b
	}
	e = bq
a:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		f = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	goto d
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		e = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ + 1
	e = l
	goto a
n:
	b0 = m.G21
	l = b0
	goto m
o:
	bZ = m.G22
	if U == 0 {
		l = bZ
		goto m
	}
	goto n
c:
	aI = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aI != 0 {
		e = aI
		goto a
	}
	r = d
	n = c
	goto r
U:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = bX - bY
	goto o
V:
	bE = m.G26
	if o != bE {
		goto W
	}
	bF = m.G22
	if d == c {
		e = bF
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G26
	if bG != bH {
		goto c
	}
	bI = m.G21
	bJ = m.G22
	bK = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bK != 0 {
		goto X
	}
	aF = bI
Y:
	e = aF
	goto a
b:
	bD = m.G21
	e = bD
	goto a
S:
	bu = m.G24
	if o != bu {
		goto V
	}
	bv = m.G22
	if d == c {
		e = bv
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G24
	if ax != bw {
		goto Z
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != O {
		goto aa
	}
	p = int32(uint32(y) >> 3)
ab:
	bx = m.G22
	if p == 0 {
		l = bx
		goto m
	}
	if p == 1 {
		goto U
	}
	aC = p<<2 + 8
	P = d + aC
	Q = p
	R = c + aC
ac:
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	S = by - bz
	if uint32(Q) < 2 {
		U = S
		goto o
	}
	aD = -4
	if S == 0 {
		P = P + aD
		Q = Q + -1
		R = R + aD
		goto ac
	}
	U = S
	goto o
T:
	br = m.G24
	if av != br {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(N) {
		goto ad
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bt = m.G22
	if base.F64_ne(u, base.F64_convert_i32_s(bs*(1-N&3))) != 0 {
		goto b
	}
	e = bt
	goto a
ad:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(u)<<1) {
		goto b
	}
	aw = N & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto ae
	}
	if 1 < uint32(aw) {
		goto b
	}
	if base.F64_lt(u, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
ae:
	if aw == 0 {
		goto b
	}
	if base.F64_gt(u, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Z:
	bA = m.G25
	if ax != bA {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(T) {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = m.G22
	if base.F64_ne(v, base.F64_convert_i32_s(bB*(1-T&3))) != 0 {
		goto b
	}
	e = bC
	goto a
aa:
	ay = 3
	az = y & ay
	if az != O&ay {
		goto n
	}
	aA = 3
	aB = int32(uint32(y) >> (uint(aA) % 32))
	if base.B2i32(aB-int32(uint32(O)>>(uint(aA)%32)) != 0)&base.B2i32(az != 1) != 0 {
		goto n
	}
	p = aB
	goto ab
af:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(v)<<1) {
		goto b
	}
	aE = T & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto ag
	}
	if 1 < uint32(aE) {
		goto b
	}
	if base.F64_lt(v, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ag:
	if aE == 0 {
		goto b
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
W:
	bL = m.G30
	if o != bL {
		goto ah
	}
	bM = m.G22
	if d == c {
		e = bM
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G30
	if aG != bN {
		goto ai
	}
	bO = Fn9039(m, d, c)
	a = m.M
	e = bO
	goto a
X:
	aF = bJ
	goto Y
ah:
	bR = m.G31
	if o != bR {
		goto c
	}
	bS = m.G22
	if d == c {
		e = bS
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = m.G31
	if aH != bT {
		goto aj
	}
	bU = Fn9041(m, d, c)
	a = m.M
	e = bU
	goto a
ai:
	bP = m.G31
	if aG != bP {
		goto c
	}
	bQ = Fn9040(m, d, c)
	a = m.M
	e = bQ
	goto a
aj:
	bV = m.G30
	if aH != bV {
		goto c
	}
	bW = Fn9042(m, d, c)
	a = m.M
	e = bW
	goto a
}
func Fn9058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, b, X, bg, t, Y, F, Z, G, aa, bh, bi, H, ab, I, ac int32
	var u, bj, bk, bl, bm, bn, ad, J, K, ae, bo, af, ag, L, k, l int32
	var bp, bq, br, bs, ah, bt, c, ai, v, aj, bu, bv, bw, bx, ak, by int32
	var al, bz, bA, n, bB, bC, N, O, am, an, ao, ap, aq, o, p, ar int32
	var e, as, at, au, av, aw, ax, ay, az, bD, P, bE, q, aA, aB, bF int32
	var bG, bH, aC, d, bI, aD, bJ, aE, bK, bL, f, w, aF, bM, bN, Q int32
	var R, aG, aH, aI, aJ, aK, h, i, aL, bO, S, bP, bQ, j, aM, x int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, y, T, a0 int32
	var a1, a2, a3, a4, U, bR, V, z, W, a5, g, A, a6, a7, B, a8 int32
	var a9, r, C, bS, bT, bU, D, ba, bb, E, bc, bd, be, s int32
	var bV int64
	_, _, _ = bl, bw, bU
	bf = m.G0
	b = bf - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	bV = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto l
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto m
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 78082
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 27185
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, u+122245, b+16)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	be = m.G1
	Fn8890(m, be+78025, 1770, be+2197)
	a = m.M
	s = 0
f:
	m.G0 = b + 112
	return s
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 78082
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 27185
	bS = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, C+122245, b+48)
	a = m.M
	goto d
E:
	r = k + 2
	goto b
F:
	r = k + 3
	goto b
g:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
G:
	v = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if v != 0 {
		goto H
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 20686
	bu = m.G11
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, aj+61685, b)
	a = m.M
I:
	aZ = 1771
	y = c
	T = 0
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto n
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	a2 = m.G1
	Fn8890(m, a2+78025, aZ, a2+2197)
	a = m.M
	if T != 0 {
		U = T
		goto o
	}
	g = 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		s = g
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		s = g
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		s = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = g
	goto f
p:
	ad = (2 - l2) & 3
	if ad == 0 {
		L = l2
		goto K
	}
	J = l2
	K = b + 72 + l2<<2
	ae = ad
L:
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if bo == 0 {
		r = J
		goto b
	}
	af = J + 1
	ag = ae + -1
	if ag != 0 {
		J = af
		K = K + 4
		ae = ag
		goto L
	}
	L = af
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = L
	l = b + 72 + L<<2
M:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if bp == 0 {
		r = k
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bq != 0 {
		goto N
	}
	r = k + 1
	goto b
B:
	bm = m.G1
	bn = Fn8994(m, l3, Y, b+80, b+72, l2, t, bm+78082)
	a = m.M
	if bn < 0 {
		goto d
	}
	goto p
l:
	if l2 != 2 {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto g
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	bh = m.G1
	bi = Fn8994(m, l3, Y, b+80, b+72, l2, t, bh+78082)
	a = m.M
	if bi < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto m
N:
	br = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if br == 0 {
		goto E
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bs == 0 {
		goto F
	}
	ah = k + 4
	if ah != 2 {
		k = ah
		l = l + 16
		goto M
	}
	goto g
q:
	if 1073741823 < V {
		g = z
		goto c
	}
	a5 = V + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a5
	if a5 != 0 {
		g = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	g = z
	goto c
o:
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bR
	z = 0
	W = U
	goto q
a:
	a4 = m.G1
	Fn8890(m, a4+78025, 1772, a4+2197)
	a = m.M
	U = e
	goto o
S:
	if 1073741823 < w {
		goto a
	}
	a3 = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
T:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G27
	if bB == bC {
		goto U
	}
	aq = -2147483647
	o = 0
	p = c
	ar = b + 84
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	e = Fn8876(m, p, ar, aq)
	a = m.M
	if o == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if e != 0 {
		goto W
	}
	ay = m.G1
	Fn8890(m, ay+78025, 1771, ay+2197)
	a = m.M
	g = 0
	goto c
H:
	bx = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[149])))
	by = *(*int32)(unsafe.Add(a, uint32(v)+4))
	al = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if al == 0 {
		goto X
	}
	bz = m.T0[al].(func(*base.Module, int32, int32) int32)(m, v, ak)
	a = m.M
	n = bz
Y:
	if n != 0 {
		goto T
	}
	goto I
X:
	bA = m.Env.PyObject_GetAttr(m, v, ak)
	a = m.M
	n = bA
	goto Y
U:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
Z:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
aa:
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
	aq = 2
	o = O
	p = N
	ar = b + 80
	goto V
W:
	az = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[150])))
	P = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[151])))
	bE = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bD, P, bE)
	a = m.M
	if q == 0 {
		goto ab
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		d = q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aA + 1
	d = q
u:
	bI = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[152])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aE == 0 {
		goto ac
	}
	bK = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, d, aD)
	a = m.M
	f = bK
ad:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto S
	}
	if 1073741823 < w {
		goto v
	}
	aF = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bN = m.G27
	if bM == bN {
		goto ae
	}
	aK = b + 80 | 4
	h = f
	i = 0
	aL = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bO = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	S = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	j = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[154])))
	if j == 0 {
		goto ag
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aM + 1
ah:
	x = m.Env.PyObject_Vectorcall(m, h, aK, aL, j)
	a = m.M
	if i == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if x == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV <= 1073741823 {
		goto ai
	}
	g = e
	goto c
ab:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto aj
	}
	bF = m.G13
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, aB, bG)
	a = m.M
	if bH == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aC = Fn8893(m, P)
	a = m.M
	if aC == 0 {
		goto a
	}
	d = aC
	goto u
ac:
	bL = m.Env.PyObject_GetAttr(m, d, aD)
	a = m.M
	f = bL
	goto ad
ae:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aG + 1
ak:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aH + 1
al:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aK = b + 80
	h = Q
	i = R
	aL = 2
	goto af
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if i == 0 {
		goto a
	}
	aZ = 1772
	y = i
	T = e
	goto J
ai:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	V = aW
	z = e
	W = e
	goto q
}
func Fn9428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bw, b, bx, S, T, ai, by, bz, j, D, bA, bB, bC, E, aj int32
	var U, ak, w, bD, V, bE, x, al, F, bF, bG, bH, am, an, ao, bI int32
	var bJ, bK, ap, e, bL, aq, bM, bN, bO, W, bP, bQ, X, Y, ar, as int32
	var at, au, p, y, av, aw, bR, c, ax, ay, az, aA, aB, bS, Z, bT int32
	var z, aC, aD, bU, bV, bW, aE, f, aF, bX, aa, bY, A, aG, aH, bZ int32
	var b0, b1, aI, d, b2, aJ, b3, aK, b4, b5, g, G, H, b6, aL, b7 int32
	var b8, b9, ca, aM, cb, cc, cd, ce, cf, ab, ac, aN, aO, aP, aQ, q int32
	var aR, k, aS, cg, l, aT, r, aU, aV, aW, aX, aY, aZ, a0, a1, ad int32
	var a2, a3, a4, ch, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var I, s, t, u, i, v, bh, bi, bj, bk, J, K, L, N, O, bl int32
	var bm, n, B, o, P, bn, bo, bp, bq, br, ae, ci, af, ag, Q, bs int32
	var h, R, bt, bu, bv, C int32
	var cj, ck int64
	_, _, _, _, _ = bC, bH, bO, b9, cd
	ah = 0
	bw = m.G0
	b = bw - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	bx = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	if l3 == ah {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto a
	}
	if S == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 72664
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 122704
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, F+122245, b+48)
	a = m.M
a:
	bv = m.G1
	Fn9291(m, bv+72440, 133, bv+1402)
	a = m.M
	C = 0
d:
	m.G0 = b + 128
	return C
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		C = h
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bt {
		C = h
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bu
	if bu != 0 {
		C = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	C = h
	goto d
p:
	if 1073741823 < ag {
		h = Q
		goto b
	}
	bs = ag + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bs
	if bs != 0 {
		h = Q
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	h = Q
	goto b
q:
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = ae
	ag = ci
	Q = 0
	goto p
e:
	if n == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	br = m.G1
	Fn9291(m, br+72440, P, br+1402)
	a = m.M
	if B != 0 {
		ae = B
		goto q
	}
	h = 0
	goto b
r:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		n = J
		B = K
		o = N
		P = O
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bm
	if bm != 0 {
		n = J
		B = K
		o = N
		P = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = J
	B = K
	o = N
	P = O
	goto e
c:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if i == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if t == 0 {
		n = s
		B = c
		o = u
		P = v
		goto e
	}
	J = s
	K = c
	L = t
	N = u
	O = v
	goto r
t:
	I = 0
	s = I
	t = I
	u = I
	i = I
	v = 136
	goto c
u:
	bg = 0
	s = bd
	t = be
	u = bg
	i = bg
	v = bf
	goto c
v:
	bc = m.G1
	Fn9291(m, bc+72440, 136, bc+1402)
	a = m.M
	ae = c
	goto q
i:
	bb = m.G1
	Fn9291(m, bb+72440, 134, bb+1402)
	a = m.M
	h = 0
	goto b
j:
	bL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bL != 0 {
		goto I
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 60124
	bM = m.G11
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, aq+61685, b)
	a = m.M
	W = 0
	J = W
	K = W
	L = e
	N = W
	O = 134
	goto r
J:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto K
	}
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ao, bJ)
	a = m.M
	if bK == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ap = Fn9294(m, V)
	a = m.M
	if ap == 0 {
		goto i
	}
	e = ap
	goto j
L:
	if j == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
k:
	ak = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[156])))
	V = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[157])))
	bE = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bD, V, bE)
	a = m.M
	if x == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		e = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
	e = x
	goto j
n:
	if l2 != 1 {
		goto H
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aj + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	U = E
	goto k
o:
	by = m.G1
	bz = Fn9411(m, l3, l1+l2<<2, b+112, b+108, l2, S, by+72664)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bz < 0 {
		goto L
	}
	if l2 != 0 {
		U = j
		goto k
	}
	if j != 0 {
		U = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D + 72664
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D + 122704
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, D+122245, b+80)
	a = m.M
	goto a
G:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	goto o
I:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = m.G27
	if bP == bQ {
		goto O
	}
	p = 0
	y = e
	av = b + 116
	aw = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	bR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bR
	c = Fn9290(m, y, av, aw)
	a = m.M
	if p == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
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
	if c == 0 {
		goto i
	}
	aB = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[156])))
	Z = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[158])))
	bT = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bS, Z, bT)
	a = m.M
	if z == 0 {
		goto Q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		f = z
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aC + 1
	f = z
x:
	aF = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[156])))
	aa = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[159])))
	bY = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bX, aa, bY)
	a = m.M
	if A == 0 {
		goto R
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		d = A
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aG + 1
	d = A
y:
	b2 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[160])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aK == 0 {
		goto S
	}
	b4 = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	g = b4
T:
	G = 136
	H = 0
	if g == H {
		bd = d
		be = H
		bf = G
		goto u
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if b6 != 0 {
		goto U
	}
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 60587
	b7 = m.G11
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, aL+61685, b+16)
	a = m.M
	s = d
	t = H
	u = g
	i = 0
	v = G
	goto c
O:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
V:
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
W:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto z
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	p = Y
	y = X
	av = b + 112
	aw = 3
	goto P
Q:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto X
	}
	bU = m.G13
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aD, bV)
	a = m.M
	if bW == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aE = Fn9294(m, Z)
	a = m.M
	if aE == 0 {
		goto v
	}
	f = aE
	goto x
R:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto Y
	}
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aH, b0)
	a = m.M
	if b1 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aI = Fn9294(m, aa)
	a = m.M
	if aI == 0 {
		goto t
	}
	d = aI
	goto y
S:
	b5 = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	g = b5
	goto T
U:
	ca = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if ca == 0 {
		aM = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM + 60571
		cb = m.G11
		cc = *(*int32)(unsafe.Add(a, uint32(cb)))
		cd = m.Env.PyErr_Format(m, cc, aM+61685, b+32)
		a = m.M
		s = d
		t = H
		u = g
		i = 0
		v = G
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = m.G27
	if ce == cf {
		goto Z
	}
	q = d
	aR = b + 112 | 4
	k = 0
	aS = -2147483648
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	ck = *(*int64)(unsafe.Add(a, uint32(w)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ck
	cg = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[161])))
	if l == 0 {
		a2 = q
		a3 = g
		a4 = k
		goto ab
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aT + 1
ac:
	r = m.Env.PyObject_Vectorcall(m, q, aR, aS, l)
	a = m.M
	if k == 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if r != 0 {
		goto ad
	}
	ad = 0
	a2 = ad
	a3 = ad
	a4 = ad
ab:
	s = a2
	t = 0
	u = a3
	i = a4
	v = G
	goto c
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aO {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aO + 1
af:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	q = ab
	aR = b + 112
	k = ac
	aS = 1
	goto aa
ad:
	ch = m.Env.PyObject_SetAttr(m, c, f, r)
	a = m.M
	if ch == -1 {
		bd = 0
		be = r
		bf = 135
		goto u
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(a9 <= 1073741823) {
		h = c
		goto b
	}
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	af = c
	ag = ba
	Q = c
	goto p
}
func Fn10597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bx, b, by, S, T, au, bz, bA, p, C, bB, bC, bD, D, av int32
	var c, q, bE, bF, bG, E, bH, bI, bJ, aw, ax, bK, U, ay, bL, bM int32
	var v, bN, bO, bP, az, V, aA, aB, W, aC, aD, aE, aF, bQ, d, aG int32
	var aH, bR, bS, i, bT, bU, bV, bW, bX, X, aI, aJ, Y, bY, bZ, j int32
	var b0, b1, b2, b3, b4, Z, aK, aL, aM, aN, aO, b5, b6, b7, b8, aP int32
	var b9, ca, aQ, aR, aS, aT, aU, f, aV, aW, aa, cb, cc, aX, aY, e int32
	var w, r, aZ, cd, a0, ce, a1, cf, cg, k, ab, ac, ch, a2, ci, a3 int32
	var cj, ck, l, a4, a5, a6, cl, a7, cm, a8, cn, co, ad, a9, cp, cq int32
	var cr, cs, ae, ba, g, bb, bc, bd, af, ct, cu, o, be, ag, bf, bg int32
	var bh, x, ah, n, cv, cw, ai, cx, cy, cz, s, bi, bj, bk, bl, bm int32
	var F, bn, bo, aj, y, z, A, bp, ak, al, am, an, ao, G, H, I int32
	var J, K, L, N, bq, ap, O, aq, cA, P, ar, as, Q, br, t, u int32
	var bs, bt, h, R, bu, bv, bw, B int32
	var cB int64
	_, _ = bD, bJ
	at = 0
	bx = m.G0
	b = bx - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	by = m.G1
	cB = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	if l3 == at {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 61142
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 122704
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, E+122245, b)
	a = m.M
c:
	bw = m.G1
	Fn10462(m, bw+61115, 149, bw+1578)
	a = m.M
	B = 0
d:
	m.G0 = b + 64
	return B
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		B = h
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		B = h
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	if bv != 0 {
		B = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = h
	goto d
e:
	if t == 0 {
		h = u
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		h = u
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		h = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto a
p:
	if 1073741823 < as {
		t = P
		u = Q
		goto e
	}
	br = as + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = br
	if br != 0 {
		t = P
		u = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	t = P
	u = Q
	goto e
q:
	if O == 0 {
		t = ap
		u = aq
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	P = ap
	ar = O
	as = cA
	Q = aq
	goto p
f:
	Fn10442(m, K)
	a = m.M
	Fn10442(m, I)
	a = m.M
	Fn10442(m, L)
	a = m.M
	Fn10442(m, N)
	a = m.M
	bq = m.G1
	Fn10462(m, bq+61115, J, bq+1578)
	a = m.M
	ap = G
	O = H
	aq = q
	goto q
G:
	v = 0
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyObject_IsSubclass(m, c, bO)
	a = m.M
	switch bP + 1 {
	case 0:
		G = v
		H = v
		I = v
		J = 153
		K = v
		L = v
		N = v
		goto f
	case 1:
		goto H
	default:
	}
	az = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[163])))
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741824 <= aA {
		d = V
		goto r
	}
	aD = aA
	aE = V
	aF = az + 1001736
I:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	d = bQ
r:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
J:
	aH = 154
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	i = m.Env.PyObject_RichCompare(m, c, bS, int32(2))
	a = m.M
	if i != 0 {
		goto K
	}
	y = 0
	z = aH
	A = c
g:
	bp = 0
	ak = y
	al = z
	am = A
	an = bp
	ao = bp
s:
	G = 0
	H = d
	I = ak
	J = al
	K = am
	L = an
	N = ao
	goto f
L:
	bK = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[164])))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		h = U
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[164])))
	h = bM
	goto a
M:
	if p == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
k:
	q = 0
	bE = m.G55
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyObject_IsSubclass(m, c, bF)
	a = m.M
	switch bG + 1 {
	case 0:
		G = q
		H = q
		I = q
		J = 150
		K = q
		L = q
		N = q
		goto f
	case 1:
		goto G
	default:
		goto L
	}
n:
	if l2 != 1 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < av {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = av + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	c = D
	goto k
o:
	bz = m.G1
	bA = Fn10563(m, l3, l1+l2<<2, b+56, b+52, l2, S, bz+61142)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bA < 0 {
		goto M
	}
	if l2 != 0 {
		c = p
		goto k
	}
	if p != 0 {
		c = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 61142
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 122704
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, C+122245, b+32)
	a = m.M
	goto c
E:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto o
H:
	aB = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[165])))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		d = W
		goto r
	}
	aD = aC
	aE = W
	aF = aB + 1001756
	goto I
K:
	bT = m.G22
	if i == bT {
		goto t
	}
	bU = m.G21
	if i == bU {
		goto t
	}
	bV = m.G5
	if i != bV {
		goto P
	}
t:
	bW = m.G22
	X = base.B2i32(i == bW)
Q:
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
	Y = 0
	if X < Y {
		aj = Y
		goto l
	}
	if X != 0 {
		goto R
	}
	bY = m.G17
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	j = m.Env.PyObject_RichCompare(m, c, bZ, int32(2))
	a = m.M
	if j == 0 {
		aj = Y
		goto l
	}
	b0 = m.G22
	if j == b0 {
		goto v
	}
	b1 = m.G21
	if j == b1 {
		goto v
	}
	b2 = m.G5
	if j != b2 {
		goto S
	}
v:
	b3 = m.G22
	Z = base.B2i32(j == b3)
T:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aM = 0
	if Z < aM {
		aj = aM
		goto l
	}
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
	if Z != 0 {
		goto h
	}
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[166])))
	b7 = m.Env.PyObject_GetOptionalAttr(m, c, b6, b+56)
	a = m.M
	if b7 != 0 {
		goto U
	}
	b8 = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aP {
		goto V
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = aP + 1
V:
	ca = m.G5
	e = ca
	w = 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if w != 0 {
		goto W
	}
	if 1073741823 < r {
		goto y
	}
	aZ = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	cd = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[167])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if a1 == 0 {
		goto X
	}
	cf = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, a0)
	a = m.M
	k = cf
Y:
	ab = 160
	ac = 0
	if k != 0 {
		goto Z
	}
	bo = ac
aa:
	y = 0
	z = ab
	A = bo
	goto g
P:
	bX = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	X = bX
	goto Q
l:
	y = aj
	z = aH
	A = c
	goto g
U:
	aU = 160
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if f != 0 {
		goto ab
	}
	aV = 0
	y = aV
	z = aU
	A = aV
	goto g
h:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS <= 1073741823 {
		goto ac
	}
	h = d
	goto a
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
S:
	b4 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	Z = b4
	goto T
ac:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	P = 0
	ar = d
	as = aT
	Q = d
	goto p
ab:
	aW = m.G22
	aa = base.B2i32(f == aW)
	if f == aW {
		e = f
		w = aa
		goto i
	}
	cb = m.G21
	if f == cb {
		e = f
		w = aa
		goto i
	}
	cc = m.G5
	if f == cc {
		e = f
		w = aa
		goto i
	}
	aX = 0
	aY = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aX <= aY {
		e = f
		w = aY
		goto i
	}
	y = f
	z = aU
	A = aX
	goto g
j:
	bn = 0
	ak = bn
	al = ab
	am = F
	an = bn
	ao = l
	goto s
b:
	cv = m.G5
	cw = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[168])))
	if d == cv {
		goto ad
	}
	cx = m.G5
	if ai != cx {
		goto ae
	}
ad:
	cy = m.Env.PyNumber_Add(m, d, ai)
	a = m.M
	s = cy
af:
	if s != 0 {
		goto ag
	}
	bj = 0
ah:
	bk = 0
	G = n
	H = d
	I = 0
	J = 161
	K = bj
	L = bk
	N = bk
	goto f
z:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	n = ah
	goto b
Z:
	ch = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[169])))
	ci = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if a3 == 0 {
		goto ai
	}
	cj = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, k, a2)
	a = m.M
	l = cj
aj:
	if l != 0 {
		goto ak
	}
	a4 = 0
	ak = a4
	al = ab
	am = ac
	an = k
	ao = a4
	goto s
W:
	if 1073741823 < r {
		n = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	if r == 1073741823 {
		n = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r == 0 {
		ah = e
		goto z
	}
	n = e
	goto b
X:
	cg = m.Env.PyObject_GetAttr(m, c, a0)
	a = m.M
	k = cg
	goto Y
ai:
	ck = m.Env.PyObject_GetAttr(m, k, a2)
	a = m.M
	l = ck
	goto aj
ak:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cl = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[170])))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cm)+64))
	if a8 == 0 {
		goto al
	}
	cn = m.G1
	co = m.Env.Py_EnterRecursiveCall(m, cn+12537)
	a = m.M
	if co != 0 {
		F = ac
		goto j
	}
	ad = 0
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, l, a7, ad)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a9 != 0 {
		g = a9
		goto B
	}
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp != 0 {
		F = ad
		goto j
	}
	cq = m.G1
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	m.Env.PyErr_SetString(m, cs, cq+50997)
	a = m.M
	F = ad
	goto j
B:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto C
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bd + 1
am:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	o = m.Env.PyObject_VectorcallMethod(m, cu, b+56, int32(-2147483647), af)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto m
	}
	ag = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		bg = ag
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf
an:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if o == 0 {
		bo = af
		goto aa
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		n = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	if x == 1073741823 {
		n = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	if x != 0 {
		n = o
		goto b
	}
	ah = o
	goto z
al:
	ae = 0
	ba = m.Env.PyObject_Call(m, l, a7, ae)
	a = m.M
	if ba == ae {
		F = ae
		goto j
	}
	g = ba
	goto B
ae:
	cz = m.Env.PyUnicode_Concat(m, d, ai)
	a = m.M
	s = cz
	goto af
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	ap = n
	O = d
	aq = bi
	goto q
ag:
	bi = m.Env.PyNumber_Add(m, s, n)
	a = m.M
	if bi != 0 {
		goto ao
	}
	bj = s
	goto ah
}
