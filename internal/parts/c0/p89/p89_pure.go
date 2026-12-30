//go:build !arm64 && !amd64

package p89

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p88"
	"unsafe"
)

func Fn262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G10
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+19215)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bs, b, bt, T, U, ac, V, bu, bv, o, N, bw, bx, by, O int32
	var ad, c, ae, bz, W, bA, H, af, P, bB, bC, bD, ag, ah, ai, bE int32
	var bF, bG, aj, ak, e, bH, al, bI, am, bJ, bK, h, X, bL, an, bM int32
	var ao, bN, bO, d, bP, ap, bQ, aq, bR, bS, f, Q, bT, ar, bU, as int32
	var bV, bW, g, Y, bX, at, bY, au, bZ, b0, i, R, av, b1, aw, b2 int32
	var ax, b3, b4, j, b5, ay, b6, az, b7, b8, l, b9, aA, ca, aB, cb int32
	var cc, p, cd, aC, ce, aD, cf, cg, r, ch, ci, Z, aa, aE, aF, aG int32
	var aH, I, aI, s, aJ, k, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, J, K, t, u int32
	var v, w, x, y, a6, z, A, B, C, D, E, F, G, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, q int32
	var bp, n, S, bq, br, L int32
	var cj int64
	_, _ = by, bD
	ab = 0
	bs = m.G0
	b = bs - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bt = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	if l3 == ab {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 555
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 122975
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, P+122397, b)
	a = m.M
b:
	ak = m.G1
	Fn388(m, ak+536, 4089, ak+2351)
	a = m.M
	L = 0
e:
	m.G0 = b + 112
	return L
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		L = n
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bq {
		L = n
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = br
	if br != 0 {
		L = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	L = n
	goto e
a:
	bp = m.G1
	Fn388(m, bp+536, q, bp+2351)
	a = m.M
	n = 0
	goto c
f:
	bH = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[3])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if am == 0 {
		goto I
	}
	bJ = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	h = bJ
J:
	X = 4091
	if h == 0 {
		goto r
	}
	bL = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[4])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ao == 0 {
		goto K
	}
	bN = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	d = bN
L:
	if d == 0 {
		goto r
	}
	bP = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[5])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aq == 0 {
		goto M
	}
	bR = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	f = bR
N:
	if f != 0 {
		goto O
	}
	Q = 0
	t = d
	u = Q
	v = Q
	w = X
	x = Q
	y = Q
d:
	a6 = 0
	z = t
	A = u
	B = v
	C = w
	D = x
	E = y
	F = a6
	G = a6
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto t
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if h == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if z == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	if A == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	if B == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	if D == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	if E == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if F == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if G == 0 {
		q = C
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		q = C
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = C
	goto a
P:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto u
	}
	bE = m.G11
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ai, bF)
	a = m.M
	if bG != 0 {
		goto Q
	}
	q = 4091
	goto a
R:
	if o == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
n:
	ae = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[1])))
	W = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	bA = *(*int32)(unsafe.Add(a, uint32(W)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, bz, W, bA)
	a = m.M
	if H == 0 {
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		e = H
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
	e = H
	goto f
p:
	if l2 != 1 {
		goto H
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	c = O
	goto n
q:
	V = 0
	bu = m.G1
	bv = Fn524(m, l3, l1+l2<<2, b+64, V, b+60, l2, T, bu+555, V)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bv < V {
		goto R
	}
	if l2 != 0 {
		c = o
		goto n
	}
	if o != 0 {
		c = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 555
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 122975
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, N+122397, b+32)
	a = m.M
	goto b
G:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto q
u:
	aj = Fn410(m, W)
	a = m.M
	if aj != 0 {
		e = aj
		goto f
	}
	q = 4091
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
I:
	bK = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	h = bK
	goto J
r:
	K = 0
	t = K
	u = K
	v = K
	w = X
	x = K
	y = K
	goto d
K:
	bO = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	d = bO
	goto L
M:
	bS = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	f = bS
	goto N
O:
	bT = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[6])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if as == 0 {
		goto U
	}
	bV = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	g = bV
V:
	if g != 0 {
		goto W
	}
	Y = 0
	t = d
	u = f
	v = Y
	w = X
	x = Y
	y = Y
	goto d
U:
	bW = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	g = bW
	goto V
W:
	bX = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[7])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if au == 0 {
		goto X
	}
	bZ = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	i = bZ
Y:
	R = 4092
	if i != 0 {
		goto Z
	}
	av = 0
	t = d
	u = f
	v = g
	w = R
	x = av
	y = av
	goto d
X:
	b0 = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	i = b0
	goto Y
Z:
	b1 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[8])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if ax == 0 {
		goto aa
	}
	b3 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	j = b3
ab:
	if j != 0 {
		goto ac
	}
	t = d
	u = f
	v = g
	w = R
	x = i
	y = 0
	goto d
aa:
	b4 = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	j = b4
	goto ab
ac:
	b5 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[9])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if az == 0 {
		goto ad
	}
	b7 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	l = b7
ae:
	if l == 0 {
		t = d
		u = f
		v = g
		w = R
		x = i
		y = j
		goto d
	}
	b9 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[10])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aB == 0 {
		goto af
	}
	cb = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	p = cb
ag:
	if p != 0 {
		goto ah
	}
	z = d
	A = f
	B = g
	C = R
	D = i
	E = j
	F = l
	G = 0
	goto s
ad:
	b8 = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	l = b8
	goto ae
af:
	cc = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	p = cc
	goto ag
ah:
	cd = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[11])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aD == 0 {
		goto ai
	}
	cf = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	r = cf
aj:
	if r != 0 {
		goto ak
	}
	z = d
	A = f
	B = g
	C = 4093
	D = i
	E = j
	F = l
	G = p
	goto s
ai:
	cg = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	r = cg
	goto aj
ak:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G43
	if ch == ci {
		goto al
	}
	I = e
	aI = b + 64 | 4
	s = 0
	aJ = -2147483639
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	k = Fn399(m, I, aI, aJ)
	a = m.M
	if s == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if k != 0 {
		goto an
	}
	q = 4091
	goto a
al:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aE + 1
ao:
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto F
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	I = Z
	aI = b + 64
	s = aa
	aJ = 10
	goto am
an:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= J {
		n = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	if J == 1073741823 {
		n = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = k
	goto c
}
func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bn, b, ae, B, af, L, ag, N, ah, O, ai, P, bo, bp, Q int32
	var aj, R, ak, S, al, C, bq, br, bs, T, bt, bu, am, an, U, V int32
	var bv, W, X, o, p, bw, bx, by, bz, ao, c, ap, D, bA, aq, bB int32
	var Y, bC, t, ar, as, bD, bE, bF, at, e, bG, bH, q, g, au, av int32
	var aw, ax, bI, bJ, ay, bK, Z, bL, az, h, u, v, aA, aB, aC, d int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, bM, i, aM, bN, bO, f, aN int32
	var aO, aP, aQ, bP, bQ, bR, aa, bS, aR, bT, bU, bV, bW, r, bX, bY int32
	var w, aS, aT, aU, aV, aW, aX, bZ, aY, ab, aZ, a0, a1, a2, ac, a3 int32
	var a4, j, k, l, a5, a6, x, y, a7, s, n, a8, a9, E, ba, bb int32
	var F, bc, bd, G, be, bf, z, H, b0, b1, b2, I, bg, bh, J, bi int32
	var bj, K, bk, bl, bm, A int32
	var b3, b4 int64
	_, _ = bs, b2
	ad = 0
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == ad {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto o
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 10658
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30144
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+122397, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bm = m.G1
	Fn388(m, bm+10639, 4478, bm+2351)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 10658
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30144
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+122397, b+32)
	a = m.M
	goto c
I:
	z = p + 2
	goto a
J:
	z = p + 3
	goto a
K:
	z = l2 + V
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
L:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14])))
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bB, Y, bC)
	a = m.M
	if t == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		e = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	e = t
r:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G43
	if bG != bH {
		goto N
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au + 1
O:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
P:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bI = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bJ = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[15])))
	if ay == 0 {
		goto Q
	}
	h = ay
	u = q
	v = g
	aA = b + 64
	aB = 2
R:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
S:
	d = m.Env.PyObject_Vectorcall(m, u, aA, aB, h)
	a = m.M
	if v == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if d != 0 {
		goto T
	}
	x = 4494
	y = c
g:
	a7 = m.G1
	Fn388(m, a7+10639, x, a7+2351)
	a = m.M
	s = y
	n = 0
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		A = n
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		A = n
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		A = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = n
	goto e
w:
	am = 3
	an = l2 & am
	if an == am {
		X = l2
		goto U
	}
	U = b + 80 + l2<<2
	V = 0
V:
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if bv == 0 {
		goto K
	}
	W = V + 1
	if an^W != 3 {
		U = U + 4
		V = W
		goto V
	}
	X = l2 + W
U:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + X<<2
	p = X
W:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if bw == 0 {
		z = p
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bx != 0 {
		goto X
	}
	z = p + 1
	goto a
F:
	T = 0
	bt = m.G1
	bu = Fn524(m, l3, af, b+64, T, b+80, l2, B, bt+10658, T)
	a = m.M
	if bu < T {
		goto c
	}
	goto w
o:
	if l2 != 3 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = 0
	bo = m.G1
	bp = Fn524(m, l3, af, b+64, P, b+80, l2, B, bo+10658, P)
	a = m.M
	if bp < P {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	goto p
G:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto q
X:
	by = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if by == 0 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bz == 0 {
		goto J
	}
	ao = p + 4
	if ao != 3 {
		o = o + 16
		p = ao
		goto W
	}
	goto f
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		x = k
		y = l
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		x = k
		y = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = k
	y = l
	goto g
ae:
	j = e
	k = 4494
	l = c
	goto b
x:
	if 1073741823 < ac {
		goto y
	}
	a4 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	s = d
	n = a3
	goto l
af:
	a2 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	ac = a2
	a3 = f
	goto x
z:
	a1 = m.G1
	Fn388(m, a1+10639, 4494, a1+2351)
	a = m.M
	s = c
	n = 0
	goto l
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ag
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, as, bE)
	a = m.M
	if bF == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	at = Fn410(m, Y)
	a = m.M
	if at == 0 {
		goto z
	}
	e = at
	goto r
ah:
	j = d
	k = 4495
	l = d
	goto b
Q:
	ab = 4494
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aZ <= 1073741823 {
		goto ai
	}
	j = q
	k = ab
	l = c
	goto b
N:
	bK = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	bL = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[15])))
	if az == Z {
		goto ae
	}
	h = az
	u = e
	v = Z
	aA = b + 68
	aB = -2147483647
	goto R
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bM = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[16])))
	if i == 0 {
		goto ah
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
ak:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[17])))
	f = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), i)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if f == 0 {
		x = 4495
		y = d
		goto g
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[18])))
	if f != bQ {
		goto al
	}
	bR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[19])))
	bS = m.G5
	if aa == bS {
		goto am
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	bU = m.G17
	if aR == bU {
		goto D
	}
	if bT&268435456 == 0 {
		goto D
	}
am:
	bV = m.Env.PyNumber_Remainder(m, aa, D)
	a = m.M
	r = bV
an:
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	w = Fn399(m, bY, b+68, -2147483647)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if w == 0 {
		goto h
	}
	aU = 0
	Fn401(m, w, aU, aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aX = m.G1
	Fn388(m, aX+10639, 4497, aX+2351)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = bZ
	a3 = 0
	goto x
al:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY <= 1073741823 {
		goto af
	}
	s = d
	n = f
	goto l
D:
	bW = m.Env.PyUnicode_Format(m, aa, D)
	a = m.M
	r = bW
	goto an
ai:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		j = q
		k = ab
		l = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = q
	k = ab
	l = c
	goto b
}
func Fn832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bn, b, ae, B, af, L, ag, N, ah, O, ai, P, bo, bp, Q int32
	var aj, R, ak, S, al, C, bq, br, bs, T, bt, bu, am, an, U, V int32
	var bv, W, X, o, p, bw, bx, by, bz, ao, c, ap, D, bA, aq, bB int32
	var Y, bC, t, ar, as, bD, bE, bF, at, e, bG, bH, q, g, au, av int32
	var aw, ax, bI, bJ, ay, bK, Z, bL, az, h, u, v, aA, aB, aC, d int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, bM, i, aM, bN, bO, f, aN int32
	var aO, aP, aQ, bP, bQ, bR, aa, bS, aR, bT, bU, bV, bW, r, bX, bY int32
	var w, aS, aT, aU, aV, aW, aX, bZ, aY, ab, aZ, a0, a1, a2, ac, a3 int32
	var a4, j, k, l, a5, a6, x, y, a7, s, n, a8, a9, E, ba, bb int32
	var F, bc, bd, G, be, bf, z, H, b0, b1, b2, I, bg, bh, J, bi int32
	var bj, K, bk, bl, bm, A int32
	var b3, b4 int64
	_, _ = bs, b2
	ad = 0
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == ad {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto o
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 84000
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30144
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+122397, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bm = m.G1
	Fn388(m, bm+83981, 4501, bm+2351)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 84000
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30144
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+122397, b+32)
	a = m.M
	goto c
I:
	z = p + 2
	goto a
J:
	z = p + 3
	goto a
K:
	z = l2 + V
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
L:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14])))
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bB, Y, bC)
	a = m.M
	if t == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		e = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	e = t
r:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G43
	if bG != bH {
		goto N
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au + 1
O:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
P:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bI = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bJ = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[15])))
	if ay == 0 {
		goto Q
	}
	h = ay
	u = q
	v = g
	aA = b + 64
	aB = 2
R:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
S:
	d = m.Env.PyObject_Vectorcall(m, u, aA, aB, h)
	a = m.M
	if v == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if d != 0 {
		goto T
	}
	x = 4515
	y = c
g:
	a7 = m.G1
	Fn388(m, a7+83981, x, a7+2351)
	a = m.M
	s = y
	n = 0
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		A = n
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		A = n
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		A = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = n
	goto e
w:
	am = 3
	an = l2 & am
	if an == am {
		X = l2
		goto U
	}
	U = b + 80 + l2<<2
	V = 0
V:
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if bv == 0 {
		goto K
	}
	W = V + 1
	if an^W != 3 {
		U = U + 4
		V = W
		goto V
	}
	X = l2 + W
U:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + X<<2
	p = X
W:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if bw == 0 {
		z = p
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bx != 0 {
		goto X
	}
	z = p + 1
	goto a
F:
	T = 0
	bt = m.G1
	bu = Fn524(m, l3, af, b+64, T, b+80, l2, B, bt+84000, T)
	a = m.M
	if bu < T {
		goto c
	}
	goto w
o:
	if l2 != 3 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = 0
	bo = m.G1
	bp = Fn524(m, l3, af, b+64, P, b+80, l2, B, bo+84000, P)
	a = m.M
	if bp < P {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	goto p
G:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto q
X:
	by = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if by == 0 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bz == 0 {
		goto J
	}
	ao = p + 4
	if ao != 3 {
		o = o + 16
		p = ao
		goto W
	}
	goto f
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		x = k
		y = l
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		x = k
		y = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = k
	y = l
	goto g
ae:
	j = e
	k = 4515
	l = c
	goto b
x:
	if 1073741823 < ac {
		goto y
	}
	a4 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	s = d
	n = a3
	goto l
af:
	a2 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	ac = a2
	a3 = f
	goto x
z:
	a1 = m.G1
	Fn388(m, a1+83981, 4515, a1+2351)
	a = m.M
	s = c
	n = 0
	goto l
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ag
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, as, bE)
	a = m.M
	if bF == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	at = Fn410(m, Y)
	a = m.M
	if at == 0 {
		goto z
	}
	e = at
	goto r
ah:
	j = d
	k = 4516
	l = d
	goto b
Q:
	ab = 4515
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aZ <= 1073741823 {
		goto ai
	}
	j = q
	k = ab
	l = c
	goto b
N:
	bK = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	bL = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[15])))
	if az == Z {
		goto ae
	}
	h = az
	u = e
	v = Z
	aA = b + 68
	aB = -2147483647
	goto R
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bM = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[16])))
	if i == 0 {
		goto ah
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
ak:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[20])))
	f = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), i)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if f == 0 {
		x = 4516
		y = d
		goto g
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[18])))
	if f != bQ {
		goto al
	}
	bR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[19])))
	bS = m.G5
	if aa == bS {
		goto am
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	bU = m.G17
	if aR == bU {
		goto D
	}
	if bT&268435456 == 0 {
		goto D
	}
am:
	bV = m.Env.PyNumber_Remainder(m, aa, D)
	a = m.M
	r = bV
an:
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	w = Fn399(m, bY, b+68, -2147483647)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if w == 0 {
		goto h
	}
	aU = 0
	Fn401(m, w, aU, aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aX = m.G1
	Fn388(m, aX+83981, 4518, aX+2351)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = bZ
	a3 = 0
	goto x
al:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY <= 1073741823 {
		goto af
	}
	s = d
	n = f
	goto l
D:
	bW = m.Env.PyUnicode_Format(m, aa, D)
	a = m.M
	r = bW
	goto an
ai:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		j = q
		k = ab
		l = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = q
	k = ab
	l = c
	goto b
}
func Fn857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bn, b, ae, B, af, L, ag, N, ah, O, ai, P, bo, bp, Q int32
	var aj, R, ak, S, al, C, bq, br, bs, T, bt, bu, am, an, U, V int32
	var bv, W, X, o, p, bw, bx, by, bz, ao, c, ap, D, bA, aq, bB int32
	var Y, bC, t, ar, as, bD, bE, bF, at, e, bG, bH, q, g, au, av int32
	var aw, ax, bI, bJ, ay, bK, Z, bL, az, h, u, v, aA, aB, aC, d int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, bM, i, aM, bN, bO, f, aN int32
	var aO, aP, aQ, bP, bQ, bR, aa, bS, aR, bT, bU, bV, bW, r, bX, bY int32
	var w, aS, aT, aU, aV, aW, aX, bZ, aY, ab, aZ, a0, a1, a2, ac, a3 int32
	var a4, j, k, l, a5, a6, x, y, a7, s, n, a8, a9, E, ba, bb int32
	var F, bc, bd, G, be, bf, z, H, b0, b1, b2, I, bg, bh, J, bi int32
	var bj, K, bk, bl, bm, A int32
	var b3, b4 int64
	_, _ = bs, b2
	ad = 0
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == ad {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto o
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 3170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30144
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+122397, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bm = m.G1
	Fn388(m, bm+3151, 5026, bm+2351)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 3170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30144
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+122397, b+32)
	a = m.M
	goto c
I:
	z = p + 2
	goto a
J:
	z = p + 3
	goto a
K:
	z = l2 + V
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
L:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14])))
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bB, Y, bC)
	a = m.M
	if t == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		e = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	e = t
r:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G43
	if bG != bH {
		goto N
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au + 1
O:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
P:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bI = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bJ = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[15])))
	if ay == 0 {
		goto Q
	}
	h = ay
	u = q
	v = g
	aA = b + 64
	aB = 2
R:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
S:
	d = m.Env.PyObject_Vectorcall(m, u, aA, aB, h)
	a = m.M
	if v == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if d != 0 {
		goto T
	}
	x = 5051
	y = c
g:
	a7 = m.G1
	Fn388(m, a7+3151, x, a7+2351)
	a = m.M
	s = y
	n = 0
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		A = n
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		A = n
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		A = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = n
	goto e
w:
	am = 3
	an = l2 & am
	if an == am {
		X = l2
		goto U
	}
	U = b + 80 + l2<<2
	V = 0
V:
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if bv == 0 {
		goto K
	}
	W = V + 1
	if an^W != 3 {
		U = U + 4
		V = W
		goto V
	}
	X = l2 + W
U:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + X<<2
	p = X
W:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if bw == 0 {
		z = p
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bx != 0 {
		goto X
	}
	z = p + 1
	goto a
F:
	T = 0
	bt = m.G1
	bu = Fn524(m, l3, af, b+64, T, b+80, l2, B, bt+3170, T)
	a = m.M
	if bu < T {
		goto c
	}
	goto w
o:
	if l2 != 3 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = 0
	bo = m.G1
	bp = Fn524(m, l3, af, b+64, P, b+80, l2, B, bo+3170, P)
	a = m.M
	if bp < P {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	goto p
G:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto q
X:
	by = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if by == 0 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bz == 0 {
		goto J
	}
	ao = p + 4
	if ao != 3 {
		o = o + 16
		p = ao
		goto W
	}
	goto f
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		x = k
		y = l
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		x = k
		y = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = k
	y = l
	goto g
ae:
	j = e
	k = 5051
	l = c
	goto b
x:
	if 1073741823 < ac {
		goto y
	}
	a4 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	s = d
	n = a3
	goto l
af:
	a2 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	ac = a2
	a3 = f
	goto x
z:
	a1 = m.G1
	Fn388(m, a1+3151, 5051, a1+2351)
	a = m.M
	s = c
	n = 0
	goto l
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ag
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, as, bE)
	a = m.M
	if bF == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	at = Fn410(m, Y)
	a = m.M
	if at == 0 {
		goto z
	}
	e = at
	goto r
ah:
	j = d
	k = 5052
	l = d
	goto b
Q:
	ab = 5051
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aZ <= 1073741823 {
		goto ai
	}
	j = q
	k = ab
	l = c
	goto b
N:
	bK = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	bL = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[15])))
	if az == Z {
		goto ae
	}
	h = az
	u = e
	v = Z
	aA = b + 68
	aB = -2147483647
	goto R
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bM = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[16])))
	if i == 0 {
		goto ah
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
ak:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[21])))
	f = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), i)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if f == 0 {
		x = 5052
		y = d
		goto g
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[18])))
	if f != bQ {
		goto al
	}
	bR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[19])))
	bS = m.G5
	if aa == bS {
		goto am
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	bU = m.G17
	if aR == bU {
		goto D
	}
	if bT&268435456 == 0 {
		goto D
	}
am:
	bV = m.Env.PyNumber_Remainder(m, aa, D)
	a = m.M
	r = bV
an:
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	w = Fn399(m, bY, b+68, -2147483647)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if w == 0 {
		goto h
	}
	aU = 0
	Fn401(m, w, aU, aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aX = m.G1
	Fn388(m, aX+3151, 5054, aX+2351)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = bZ
	a3 = 0
	goto x
al:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY <= 1073741823 {
		goto af
	}
	s = d
	n = f
	goto l
D:
	bW = m.Env.PyUnicode_Format(m, aa, D)
	a = m.M
	r = bW
	goto an
ai:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		j = q
		k = ab
		l = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = q
	k = ab
	l = c
	goto b
}
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bn, b, ae, B, af, L, ag, N, ah, O, ai, P, bo, bp, Q int32
	var aj, R, ak, S, al, C, bq, br, bs, T, bt, bu, am, an, U, V int32
	var bv, W, X, o, p, bw, bx, by, bz, ao, c, ap, D, bA, aq, bB int32
	var Y, bC, t, ar, as, bD, bE, bF, at, e, bG, bH, q, g, au, av int32
	var aw, ax, bI, bJ, ay, bK, Z, bL, az, h, u, v, aA, aB, aC, d int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, bM, i, aM, bN, bO, f, aN int32
	var aO, aP, aQ, bP, bQ, bR, aa, bS, aR, bT, bU, bV, bW, r, bX, bY int32
	var w, aS, aT, aU, aV, aW, aX, bZ, aY, ab, aZ, a0, a1, a2, ac, a3 int32
	var a4, j, k, l, a5, a6, x, y, a7, s, n, a8, a9, E, ba, bb int32
	var F, bc, bd, G, be, bf, z, H, b0, b1, b2, I, bg, bh, J, bi int32
	var bj, K, bk, bl, bm, A int32
	var b3, b4 int64
	_, _ = bs, b2
	ad = 0
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == ad {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto o
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 41023
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30144
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+122397, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bm = m.G1
	Fn388(m, bm+41004, 5370, bm+2351)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 41023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30144
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+122397, b+32)
	a = m.M
	goto c
I:
	z = p + 2
	goto a
J:
	z = p + 3
	goto a
K:
	z = l2 + V
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
L:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14])))
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bB, Y, bC)
	a = m.M
	if t == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		e = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	e = t
r:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G43
	if bG != bH {
		goto N
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au + 1
O:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
P:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bI = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bJ = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[15])))
	if ay == 0 {
		goto Q
	}
	h = ay
	u = q
	v = g
	aA = b + 64
	aB = 2
R:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
S:
	d = m.Env.PyObject_Vectorcall(m, u, aA, aB, h)
	a = m.M
	if v == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if d != 0 {
		goto T
	}
	x = 5401
	y = c
g:
	a7 = m.G1
	Fn388(m, a7+41004, x, a7+2351)
	a = m.M
	s = y
	n = 0
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		A = n
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		A = n
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		A = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = n
	goto e
w:
	am = 3
	an = l2 & am
	if an == am {
		X = l2
		goto U
	}
	U = b + 80 + l2<<2
	V = 0
V:
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if bv == 0 {
		goto K
	}
	W = V + 1
	if an^W != 3 {
		U = U + 4
		V = W
		goto V
	}
	X = l2 + W
U:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + X<<2
	p = X
W:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if bw == 0 {
		z = p
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bx != 0 {
		goto X
	}
	z = p + 1
	goto a
F:
	T = 0
	bt = m.G1
	bu = Fn524(m, l3, af, b+64, T, b+80, l2, B, bt+41023, T)
	a = m.M
	if bu < T {
		goto c
	}
	goto w
o:
	if l2 != 3 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = 0
	bo = m.G1
	bp = Fn524(m, l3, af, b+64, P, b+80, l2, B, bo+41023, P)
	a = m.M
	if bp < P {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	goto p
G:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto q
X:
	by = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if by == 0 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bz == 0 {
		goto J
	}
	ao = p + 4
	if ao != 3 {
		o = o + 16
		p = ao
		goto W
	}
	goto f
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		x = k
		y = l
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		x = k
		y = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = k
	y = l
	goto g
ae:
	j = e
	k = 5401
	l = c
	goto b
x:
	if 1073741823 < ac {
		goto y
	}
	a4 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	s = d
	n = a3
	goto l
af:
	a2 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	ac = a2
	a3 = f
	goto x
z:
	a1 = m.G1
	Fn388(m, a1+41004, 5401, a1+2351)
	a = m.M
	s = c
	n = 0
	goto l
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ag
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, as, bE)
	a = m.M
	if bF == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	at = Fn410(m, Y)
	a = m.M
	if at == 0 {
		goto z
	}
	e = at
	goto r
ah:
	j = d
	k = 5402
	l = d
	goto b
Q:
	ab = 5401
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aZ <= 1073741823 {
		goto ai
	}
	j = q
	k = ab
	l = c
	goto b
N:
	bK = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	bL = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[15])))
	if az == Z {
		goto ae
	}
	h = az
	u = e
	v = Z
	aA = b + 68
	aB = -2147483647
	goto R
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bM = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[16])))
	if i == 0 {
		goto ah
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
ak:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[22])))
	f = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), i)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if f == 0 {
		x = 5402
		y = d
		goto g
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[18])))
	if f != bQ {
		goto al
	}
	bR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[19])))
	bS = m.G5
	if aa == bS {
		goto am
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	bU = m.G17
	if aR == bU {
		goto D
	}
	if bT&268435456 == 0 {
		goto D
	}
am:
	bV = m.Env.PyNumber_Remainder(m, aa, D)
	a = m.M
	r = bV
an:
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	w = Fn399(m, bY, b+68, -2147483647)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if w == 0 {
		goto h
	}
	aU = 0
	Fn401(m, w, aU, aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aX = m.G1
	Fn388(m, aX+41004, 5404, aX+2351)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = bZ
	a3 = 0
	goto x
al:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY <= 1073741823 {
		goto af
	}
	s = d
	n = f
	goto l
D:
	bW = m.Env.PyUnicode_Format(m, aa, D)
	a = m.M
	r = bW
	goto an
ai:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		j = q
		k = ab
		l = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = q
	k = ab
	l = c
	goto b
}
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bn, b, ae, B, af, L, ag, N, ah, O, ai, P, bo, bp, Q int32
	var aj, R, ak, S, al, C, bq, br, bs, T, bt, bu, am, an, U, V int32
	var bv, W, X, o, p, bw, bx, by, bz, ao, c, ap, D, bA, aq, bB int32
	var Y, bC, t, ar, as, bD, bE, bF, at, e, bG, bH, q, g, au, av int32
	var aw, ax, bI, bJ, ay, bK, Z, bL, az, h, u, v, aA, aB, aC, d int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, bM, i, aM, bN, bO, f, aN int32
	var aO, aP, aQ, bP, bQ, bR, aa, bS, aR, bT, bU, bV, bW, r, bX, bY int32
	var w, aS, aT, aU, aV, aW, aX, bZ, aY, ab, aZ, a0, a1, a2, ac, a3 int32
	var a4, j, k, l, a5, a6, x, y, a7, s, n, a8, a9, E, ba, bb int32
	var F, bc, bd, G, be, bf, z, H, b0, b1, b2, I, bg, bh, J, bi int32
	var bj, K, bk, bl, bm, A int32
	var b3, b4 int64
	_, _ = bs, b2
	ad = 0
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == ad {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto o
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 19533
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30144
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+122397, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bm = m.G1
	Fn388(m, bm+19514, 5576, bm+2351)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 19533
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30144
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+122397, b+32)
	a = m.M
	goto c
I:
	z = p + 2
	goto a
J:
	z = p + 3
	goto a
K:
	z = l2 + V
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
L:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14])))
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bB, Y, bC)
	a = m.M
	if t == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		e = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	e = t
r:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G43
	if bG != bH {
		goto N
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au + 1
O:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
P:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bI = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bJ = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[15])))
	if ay == 0 {
		goto Q
	}
	h = ay
	u = q
	v = g
	aA = b + 64
	aB = 2
R:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
S:
	d = m.Env.PyObject_Vectorcall(m, u, aA, aB, h)
	a = m.M
	if v == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if d != 0 {
		goto T
	}
	x = 5592
	y = c
g:
	a7 = m.G1
	Fn388(m, a7+19514, x, a7+2351)
	a = m.M
	s = y
	n = 0
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		A = n
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		A = n
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		A = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = n
	goto e
w:
	am = 3
	an = l2 & am
	if an == am {
		X = l2
		goto U
	}
	U = b + 80 + l2<<2
	V = 0
V:
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if bv == 0 {
		goto K
	}
	W = V + 1
	if an^W != 3 {
		U = U + 4
		V = W
		goto V
	}
	X = l2 + W
U:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + X<<2
	p = X
W:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if bw == 0 {
		z = p
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bx != 0 {
		goto X
	}
	z = p + 1
	goto a
F:
	T = 0
	bt = m.G1
	bu = Fn524(m, l3, af, b+64, T, b+80, l2, B, bt+19533, T)
	a = m.M
	if bu < T {
		goto c
	}
	goto w
o:
	if l2 != 3 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = 0
	bo = m.G1
	bp = Fn524(m, l3, af, b+64, P, b+80, l2, B, bo+19533, P)
	a = m.M
	if bp < P {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	goto p
G:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto q
X:
	by = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if by == 0 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bz == 0 {
		goto J
	}
	ao = p + 4
	if ao != 3 {
		o = o + 16
		p = ao
		goto W
	}
	goto f
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		x = k
		y = l
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		x = k
		y = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = k
	y = l
	goto g
ae:
	j = e
	k = 5592
	l = c
	goto b
x:
	if 1073741823 < ac {
		goto y
	}
	a4 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	s = d
	n = a3
	goto l
af:
	a2 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	ac = a2
	a3 = f
	goto x
z:
	a1 = m.G1
	Fn388(m, a1+19514, 5592, a1+2351)
	a = m.M
	s = c
	n = 0
	goto l
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ag
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, as, bE)
	a = m.M
	if bF == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	at = Fn410(m, Y)
	a = m.M
	if at == 0 {
		goto z
	}
	e = at
	goto r
ah:
	j = d
	k = 5593
	l = d
	goto b
Q:
	ab = 5592
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aZ <= 1073741823 {
		goto ai
	}
	j = q
	k = ab
	l = c
	goto b
N:
	bK = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	bL = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[15])))
	if az == Z {
		goto ae
	}
	h = az
	u = e
	v = Z
	aA = b + 68
	aB = -2147483647
	goto R
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bM = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[16])))
	if i == 0 {
		goto ah
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
ak:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[23])))
	f = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), i)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if f == 0 {
		x = 5593
		y = d
		goto g
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[18])))
	if f != bQ {
		goto al
	}
	bR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[19])))
	bS = m.G5
	if aa == bS {
		goto am
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	bU = m.G17
	if aR == bU {
		goto D
	}
	if bT&268435456 == 0 {
		goto D
	}
am:
	bV = m.Env.PyNumber_Remainder(m, aa, D)
	a = m.M
	r = bV
an:
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	w = Fn399(m, bY, b+68, -2147483647)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if w == 0 {
		goto h
	}
	aU = 0
	Fn401(m, w, aU, aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aX = m.G1
	Fn388(m, aX+19514, 5595, aX+2351)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = bZ
	a3 = 0
	goto x
al:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY <= 1073741823 {
		goto af
	}
	s = d
	n = f
	goto l
D:
	bW = m.Env.PyUnicode_Format(m, aa, D)
	a = m.M
	r = bW
	goto an
ai:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		j = q
		k = ab
		l = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = q
	k = ab
	l = c
	goto b
}
func Fn1582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, b, W, bl, w, X, H, Y, I, Z, J, bm, bn, K, aa, L int32
	var ab, x, bo, bp, bq, N, br, bs, ac, O, P, ad, bt, ae, af, Q int32
	var p, q, bu, bv, bw, bx, ag, ah, by, d, bz, R, bA, t, ai, aj int32
	var bB, bC, bD, ak, f, bE, al, bF, am, bG, bH, g, S, bI, an, bJ int32
	var ao, bK, bL, j, bM, ap, bN, aq, bO, bP, k, bQ, bR, T, U, ar int32
	var as, at, au, av, r, h, aw, bS, l, ax, e, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, bT, aK, bU, aL, bV, bW, c, bX, bY int32
	var aM, y, aN, bZ, b0, b1, aO, z, aP, aQ, b2, aR, aS, aT, b3, aU int32
	var aV, A, s, n, o, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, B, V, ba, i, C, bb, bc, D, bd, be, u, E, b4 int32
	var b5, b6, F, bf, bg, G, bh, bi, bj, v int32
	var b7 int64
	_, _ = bq, b6
	bk = m.G0
	b = bk - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	W = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	b7 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto r
	}
	X = l1 + l2<<2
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 112247
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 30144
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, x+122397, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	bj = m.G1
	Fn1370(m, bj+112216, 698, bj+2711)
	a = m.M
	v = 0
f:
	m.G0 = b + 96
	return v
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 112247
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 30144
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, E+122397, b+32)
	a = m.M
	goto d
J:
	u = p + 2
	goto a
K:
	u = p + 3
	goto a
g:
	ah = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[26])))
	R = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[27])))
	bA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bz, R, bA)
	a = m.M
	if t == 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		f = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
	f = t
t:
	bE = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[28])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if am == 0 {
		goto M
	}
	bG = m.T0[am].(func(*base.Module, int32, int32) int32)(m, d, al)
	a = m.M
	g = bG
N:
	S = 0
	if g != 0 {
		goto O
	}
	A = 701
	s = f
	n = 0
	o = S
j:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if g == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	a4 = m.G1
	Fn1370(m, a4+112216, A, a4+2711)
	a = m.M
	i = 0
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		v = i
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		v = i
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		v = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = i
	goto f
v:
	ac = (2 - l2) & 3
	if ac == 0 {
		Q = l2
		goto P
	}
	O = l2
	P = b + 56 + l2<<2
	ad = ac
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(P)))
	if bt == 0 {
		u = O
		goto a
	}
	ae = O + 1
	af = ad + -1
	if af != 0 {
		O = ae
		P = P + 4
		ad = af
		goto Q
	}
	Q = ae
P:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = Q
	q = b + 56 + Q<<2
R:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if bu == 0 {
		u = p
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bv != 0 {
		goto S
	}
	u = p + 1
	goto a
G:
	N = 0
	br = m.G1
	bs = Fn1495(m, l3, X, b+64, N, b+56, l2, w, br+112247, N)
	a = m.M
	if bs < N {
		goto d
	}
	goto v
r:
	if l2 != 2 {
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto g
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = 0
	bm = m.G1
	bn = Fn1495(m, l3, X, b+64, J, b+56, l2, w, bm+112247, J)
	a = m.M
	if bn < J {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
H:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto s
S:
	bw = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bw == 0 {
		goto J
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bx == 0 {
		goto K
	}
	ag = p + 4
	if ag != 2 {
		p = ag
		q = q + 16
		goto R
	}
	goto g
w:
	if 1073741823 < V {
		i = B
		goto b
	}
	ba = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		i = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = B
	goto b
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto x
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a8 <= 1073741823 {
		goto X
	}
	i = e
	goto b
o:
	a5 = m.G1
	Fn1370(m, a5+112216, 699, a5+2711)
	a = m.M
	i = 0
	goto b
L:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto Y
	}
	bB = m.G11
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, aj, bC)
	a = m.M
	if bD == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ak = Fn1373(m, R)
	a = m.M
	if ak == 0 {
		goto o
	}
	f = ak
	goto t
M:
	bH = m.Env.PyObject_GetAttr(m, d, al)
	a = m.M
	g = bH
	goto N
O:
	bI = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[29])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ao == 0 {
		goto Z
	}
	bK = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	j = bK
aa:
	if j != 0 {
		goto ab
	}
	A = 702
	s = f
	n = 0
	o = S
	goto j
Z:
	bL = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	j = bL
	goto aa
ab:
	bM = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[30])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aq == 0 {
		goto ac
	}
	bO = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	k = bO
ad:
	if k != 0 {
		goto ae
	}
	A = 703
	s = f
	n = j
	o = S
	goto j
ac:
	bP = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	k = bP
	goto ad
ae:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G43
	if bQ == bR {
		goto af
	}
	av = b + 64 | 4
	r = f
	h = 0
	aw = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bS = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[31])))
	if l == 0 {
		goto ah
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ax + 1
ai:
	e = m.Env.PyObject_Vectorcall(m, r, av, aw, l)
	a = m.M
	if h == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto y
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if e == 0 {
		goto o
	}
	bT = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[32])))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aL == 0 {
		goto aj
	}
	bV = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, aK)
	a = m.M
	c = bV
ak:
	if c == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G20
	if bX != bY {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aM <= y {
		goto D
	}
	if y <= aM>>1 {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bZ+y<<2))) = e
	goto c
af:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
an:
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < as {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = as + 1
ao:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto E
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	av = b + 64
	r = T
	h = U
	aw = 2
	goto ag
ah:
	if h == 0 {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	A = 699
	s = r
	n = j
	o = k
	goto j
aj:
	bW = m.Env.PyObject_GetAttr(m, d, aK)
	a = m.M
	c = bW
	goto ak
h:
	aT = m.G1
	Fn1370(m, aT+112216, 706, aT+2711)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	B = 0
	V = b3
	goto w
F:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
D:
	b2 = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= b2 {
		goto c
	}
	goto F
al:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = 0
	z = m.Env.PyObject_VectorcallMethod(m, b1, b+64, int32(-2147483646), aO)
	a = m.M
	if z == aO {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
X:
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	B = e
	V = a9
	goto w
}
func Fn1998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, bN, b, d, bO, bP, au, bQ, bR, bS, bT, bU, bV, bW, j, bX int32
	var av, af, aw, ax, bY, bZ, ay, b0, az, ag, b1, aA, b2, b3, k, aB int32
	var aC, b4, v, b5, P, b6, aD, b7, b8, g, b9, aE, ca, aF, cb, cc int32
	var e, ah, aG, aH, aI, ai, cd, aJ, aK, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, Q, cp, aj, R, aL, f, aM, cq, cr, cs, aN, w int32
	var aO, aP, ct, cu, x, aQ, aR, S, aS, aT, aU, cv, aV, cw, cx, ak int32
	var cy, aW, al, cz, aX, cA, cB, aY, aZ, cC, am, cD, y, a0, a1, cE int32
	var cF, cG, a2, T, a3, U, V, a4, a5, W, X, Y, Z, aa, a6, a7 int32
	var z, A, B, C, i, a8, cH, an, cI, D, a9, ba, cJ, cK, cL, bb int32
	var l, n, bc, cM, cN, cO, ao, E, bd, be, bf, bg, bh, bi, cP, bj int32
	var ap, ab, bk, bl, o, h, p, aq, cQ, cR, ar, as, bm, bn, bo, bp int32
	var bq, F, br, q, bs, bt, bu, bv, bw, bx, by, bz, bA, ac, bB, bC int32
	var bD, r, s, t, u, bE, bF, G, H, I, J, K, L, bG, bH, N int32
	var O, ad, ae, bI, bJ, c, cS, bK, cT, bL int32
	var bM, cU int64
	at = 0
	bN = m.G0
	b = bN - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bO {
	case 0:
		goto G
	case 1:
		goto H
	default:
		bL = at
	}
I:
	m.G0 = b + 32
	return bL
m:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bL = cT
	goto I
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1891(m, l0)
	a = m.M
	goto m
a:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cS == 0 {
		goto b
	}
	bK = m.G1
	Fn1994(m)
	a = m.M
	Fn1878(m, bK+97209, c, bK+1152)
	a = m.M
	goto b
n:
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bI {
		c = ad
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bJ
	if bJ != 0 {
		c = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	c = ad
	goto a
c:
	if O == 0 {
		c = N
		goto a
	}
	ad = N
	ae = O
	goto n
g:
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		N = J
		O = L
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		N = J
		O = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	N = J
	O = L
	goto c
d:
	if H == 0 {
		N = G
		O = I
		goto c
	}
	J = G
	K = H
	L = I
	goto g
e:
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		G = s
		H = t
		I = u
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		G = s
		H = t
		I = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	G = s
	H = t
	I = u
	goto d
o:
	bD = 0
	r = i
	s = 184
	t = bD
	u = bD
	goto e
h:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cR = m.G43
	if cQ == cR {
		goto J
	}
	bq = b + 4
	F = h
	br = -2147483646
	q = aq
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	bs = Fn1877(m, F, bq, br)
	a = m.M
	if q == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto p
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto q
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if bs != 0 {
		goto L
	}
	c = 184
	goto a
j:
	a8 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[36])))
	an = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[38])))
	cI = *(*int32)(unsafe.Add(a, uint32(an)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cH, an, cI)
	a = m.M
	if D == 0 {
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		l = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a9 + 1
	l = D
s:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bc + 1
N:
	cU = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cU
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cM
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	ao = 0
	E = m.Env.PyObject_VectorcallMethod(m, cO, b, int32(-2147483644), ao)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto t
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bf = 184
	if E == 0 {
		r = i
		s = bf
		t = l
		u = ao
		goto e
	}
	bg = Fn1993(m, l0, E, b+28)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto u
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if bg == 1 {
		goto O
	}
	if bg != 0 {
		r = i
		s = bf
		t = l
		u = ao
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bj
	o = cP
	h = i
	p = l
	aq = bj
	goto h
f:
	if z == 0 {
		G = A
		H = B
		I = C
		goto d
	}
	r = z
	s = A
	t = B
	u = C
	goto e
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a6 {
		z = W
		A = X
		B = Z
		C = aa
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a7
	if a7 != 0 {
		z = W
		A = X
		B = Z
		C = aa
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	z = W
	A = X
	B = Z
	C = aa
	goto f
H:
	T = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = bM
	U = *(*int32)(unsafe.Add(a, uint32(d)+40))
	V = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = bM
	if l2 == 0 {
		goto P
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a4 {
		o = l2
		h = T
		p = V
		aq = U
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4 + 1
	o = l2
	h = T
	p = V
	aq = U
	goto h
G:
	bP = m.G5
	if l2 == bP {
		goto Q
	}
	au = 167
	if l2 == 0 {
		c = au
		goto a
	}
	bQ = m.G1
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+77816)
	a = m.M
	c = au
	goto a
Q:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[34])))
	if bU == 0 {
		goto w
	}
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[40])))
	j = Fn1870(m, bW)
	a = m.M
	if j != 0 {
		goto R
	}
	c = 174
	goto a
w:
	b0 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[35])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aA == 0 {
		goto S
	}
	b2 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, ag, az)
	a = m.M
	k = b2
T:
	if k != 0 {
		goto U
	}
	c = 175
	goto a
R:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	av = m.Env.PyObject_IsInstance(m, bX, j)
	a = m.M
	if av == -1 {
		af = 0
		W = af
		X = 174
		Y = j
		Z = af
		aa = af
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if av != 0 {
		goto w
	}
	bY = m.G23
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ay = 0
	Fn1912(m, bZ, ay, ay)
	a = m.M
	c = 174
	goto a
S:
	b3 = m.Env.PyObject_GetAttr(m, ag, az)
	a = m.M
	k = b3
	goto T
U:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	b4 = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	P = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if k != b4 {
		goto V
	}
	b6 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[41])))
	if P == 0 {
		goto W
	}
	b7 = m.T0[P].(func(*base.Module, int32, int32) int32)(m, v, aD)
	a = m.M
	g = b7
X:
	if g != 0 {
		goto Y
	}
	c = 177
	goto a
V:
	cv = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[35])))
	if P == 0 {
		goto Z
	}
	cw = m.T0[P].(func(*base.Module, int32, int32) int32)(m, v, aV)
	a = m.M
	ak = cw
aa:
	if ak != 0 {
		goto ab
	}
	c = 181
	goto a
W:
	b8 = m.Env.PyObject_GetAttr(m, v, aD)
	a = m.M
	g = b8
	goto X
Y:
	b9 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[42])))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aF == 0 {
		goto ac
	}
	cb = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, g, aE)
	a = m.M
	e = cb
ad:
	ah = 0
	aG = 177
	if e == ah {
		J = aG
		K = g
		L = ah
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G17
	if ai != cd {
		goto ae
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ <= 1073741823 {
		goto af
	}
	f = e
k:
	aM = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	cs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = Fn1985(m, b, cs+30, aN<<25>>31+int32(uint32(aN)>>2)&7)
	a = m.M
	if w == 0 {
		J = aG
		K = f
		L = ah
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	ct = m.G6
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	x = Fn1877(m, cu, b+24, -2147483647)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	S = 176
	if x == 0 {
		c = S
		goto a
	}
	aS = 0
	Fn1912(m, x, aS, aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		c = S
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = S
	goto a
ac:
	cc = m.Env.PyObject_GetAttr(m, g, aE)
	a = m.M
	e = cc
	goto ad
C:
	if 1073741823 < aj {
		f = R
		goto k
	}
	aL = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		f = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = R
	goto k
ae:
	ce = m.G36
	if ai != ce {
		goto ag
	}
	cf = m.G36
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+44))
	ch = m.T0[cg].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	Q = ch
D:
	if Q != 0 {
		goto ah
	}
	ad = 177
	ae = e
	goto n
af:
	aK = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	aj = aK
	R = e
	goto C
ag:
	ci = m.G35
	if ai == ci {
		cj = m.G35
		ck = *(*int32)(unsafe.Add(a, uint32(cj)+44))
		cl = m.T0[ck].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		Q = cl
		goto D
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[45])))
	co = m.Env.PyObject_Format(m, e, cn)
	a = m.M
	Q = co
	goto D
ah:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = cp
	R = Q
	goto C
Z:
	cx = m.Env.PyObject_GetAttr(m, v, aV)
	a = m.M
	ak = cx
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	cy = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[35])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cz)+76))
	if aX == 0 {
		goto ai
	}
	cA = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, al, aW, 0)
	a = m.M
	aY = cA
aj:
	if 0 <= aY {
		goto ak
	}
	c = 182
	goto a
ai:
	cB = m.Env.PyObject_SetAttr(m, al, aW, int32(0))
	a = m.M
	aY = cB
	goto aj
ak:
	aZ = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[36])))
	am = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[37])))
	cD = *(*int32)(unsafe.Add(a, uint32(am)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cC, am, cD)
	a = m.M
	if y == 0 {
		goto al
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		i = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 1
	i = y
	goto j
al:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto E
	}
	cE = m.G11
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, a1, cF)
	a = m.M
	if cG != 0 {
		goto am
	}
	c = 184
	goto a
E:
	a2 = Fn1881(m, am)
	a = m.M
	if a2 != 0 {
		i = a2
		goto j
	}
	c = 184
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
P:
	a5 = 184
	if a3 == 0 {
		z = T
		A = a5
		B = V
		C = U
		goto f
	}
	W = T
	X = a5
	Y = a3
	Z = V
	aa = U
	goto v
M:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto an
	}
	cJ = m.G11
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, ba, cK)
	a = m.M
	if cL == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	bb = Fn1881(m, an)
	a = m.M
	if bb == 0 {
		goto o
	}
	l = bb
	goto s
O:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ap
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == ap {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
J:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bm {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bm + 1
ao:
	bn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bn {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bn + 1
ap:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bq = b
	F = ar
	br = 3
	q = as
	goto K
L:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bs
	if ac == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bB {
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bC
	if bC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto b
}
func Fn3029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, p, bK, P, Q, aj, R, ak, S, al, T, am, U, an, V int32
	var ao, bL, bM, ap, bN, aq, bO, ar, q, as, bP, at, bQ, au, r, av int32
	var bR, aw, bS, ax, s, ay, bT, az, bU, aA, t, bV, W, bW, d, u int32
	var aB, aC, v, aD, aE, aF, w, aG, aH, aI, aJ, x, aK, X, Y, Z int32
	var aa, ab, aL, ac, aM, bX, aN, bY, aO, ad, bZ, aP, b0, aQ, ae, b1 int32
	var aR, b2, aS, af, b3, aT, b4, aU, k, b5, aV, aW, b6, b7, b8, f int32
	var g, h, i, aX, y, ag, ah, aY, b9, aZ, a0, j, ca, cb, a1, a2 int32
	var a3, a4, c, a5, a6, a7, a8, a9, ba, cc, l, cd, ce, cf, cg, ch int32
	var z, bb, bc, n, bd, be, bf, bg, bh, bi, e, A, bj, bk, B, bl int32
	var bm, C, bn, bo, D, bp, bq, E, br, bs, F, bt, bu, bv, G, ci int32
	var cj, ck, H, bw, bx, I, by, bz, J, bA, bB, K, bC, bD, L, bE int32
	var bF, N, bG, bH, bI, o int32
	var ai, cl, cm, cn, O int64
	_, _, _, _ = b5, b8, ca, ck
	bJ = m.G0
	b = bJ - 128
	m.G0 = b
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	p = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	cl = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	if l3 == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto e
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
		goto w
	case 6:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 51416
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30144
	b5 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aV = k + 6181
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 2 {
		goto I
	}
	aW = 6
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, k+122397, b)
	a = m.M
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if N == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	bI = m.G1
	Fn2373(m, bI+51391, 773, bI+2228)
	a = m.M
	o = 0
c:
	m.G0 = b + 128
	return o
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	if bx != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 51416
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30144
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, G+122397, b+32)
	a = m.M
	goto e
a:
	aX = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[50])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[51])))
	if aY < 1 {
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if b9 != 32 {
		goto y
	}
	aZ = m.G1
	a0 = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[51]))) = a0
	j = *(*int32)(unsafe.Add(a, uint32(aZ+905908+a0<<2)+uint32(_consts[57])))
	O = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(j))) = O
	ca = m.Env.PyObject_Init(m, j, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	c = j
K:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a5 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5 + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a6 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6 + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a7 + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a8 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a9 + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ba + 1
Q:
	cc = m.G2
	l = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	cg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	ch = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	z = Fn2885(m, cd, cc+1418, ce, c, cf, cg, ch)
	a = m.M
	if z == 0 {
		n = c
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		e = z
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc == 0 {
		bh = c
		bi = z
		goto z
	}
	e = z
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if E == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if F == 0 {
		o = e
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		o = e
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		o = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	o = e
	goto c
q:
	d = 0
	switch l2 + -2 {
	case 0:
		X = d
		Y = d
		Z = d
		aa = d
		goto A
	case 1:
		aH = d
		aI = d
		aJ = d
		goto B
	case 2:
		aE = d
		aF = d
		goto C
	case 3:
		aC = d
		goto D
	case 4:
		goto R
	default:
		goto F
	}
r:
	bL = m.G1
	bM = Fn2868(m, l3, l1+l2<<2, b+64, b+96, l2, P, bL+51416)
	a = m.M
	if bM < 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		q = ap
		goto S
	}
	bN = m.G61
	aq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aq {
		goto T
	}
	bO = m.G61
	*(*int32)(unsafe.Add(a, uint32(bO))) = aq + 1
T:
	ar = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	q = ar
S:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as != 0 {
		r = as
		goto U
	}
	bP = m.G61
	at = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < at {
		goto V
	}
	bQ = m.G61
	*(*int32)(unsafe.Add(a, uint32(bQ))) = at + 1
V:
	au = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	r = au
U:
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if av != 0 {
		s = av
		goto W
	}
	bR = m.G61
	aw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aw {
		goto X
	}
	bS = m.G61
	*(*int32)(unsafe.Add(a, uint32(bS))) = aw + 1
X:
	ax = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	s = ax
W:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ay != 0 {
		t = ay
		goto Y
	}
	bT = m.G61
	az = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < az {
		goto Z
	}
	bU = m.G61
	*(*int32)(unsafe.Add(a, uint32(bU))) = az + 1
Z:
	aA = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	t = aA
Y:
	if 1 < uint32(l2) {
		f = r
		g = q
		h = s
		i = t
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bV == 0 {
		bv = l2
		goto x
	}
	W = l2 + 1
	if W == 2 {
		f = r
		g = q
		h = s
		i = t
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b+96+W<<2)))
	if bW == 0 {
		bv = W
		goto x
	}
	f = r
	g = q
	h = s
	i = t
	goto a
s:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	goto r
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	goto s
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	goto t
v:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	goto u
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	goto v
E:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	goto w
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aL + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aM + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	if Y != 0 {
		ad = Y
		goto ai
	}
	bX = m.G61
	aN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aN {
		goto aj
	}
	bY = m.G61
	*(*int32)(unsafe.Add(a, uint32(bY))) = aN + 1
aj:
	aO = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	ad = aO
ai:
	if X != 0 {
		ae = X
		goto ak
	}
	bZ = m.G61
	aP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aP {
		goto al
	}
	b0 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b0))) = aP + 1
al:
	aQ = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	ae = aQ
ak:
	if Z != 0 {
		af = Z
		goto am
	}
	b1 = m.G61
	aR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aR {
		goto an
	}
	b2 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b2))) = aR + 1
an:
	aS = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	af = aS
am:
	if aa != 0 {
		f = ae
		g = ad
		h = af
		i = aa
		goto a
	}
	b3 = m.G61
	aT = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aT {
		goto ao
	}
	b4 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b4))) = aT + 1
ao:
	aU = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	f = ae
	g = ad
	h = af
	i = aU
	goto a
B:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aK + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	X = aJ
	Y = x
	Z = aI
	aa = aH
	goto A
C:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	aH = aE
	aI = aF
	aJ = w
	goto B
D:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	aE = aC
	aF = v
	goto C
R:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aB + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	aC = u
	goto D
G:
	aV = k + 7131
	goto H
I:
	aW = 2
	goto J
z:
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	e = bi
	goto d
k:
	bd = m.G1
	Fn2373(m, bd+51391, 773, bd+2228)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		e = 0
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	bg = 0
	if bf != 0 {
		e = bg
		goto d
	}
	bh = n
	bi = bg
	goto z
y:
	cb = *(*int32)(unsafe.Add(a, uint32(y)+152))
	a1 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if a1 != 0 {
		c = a1
		goto K
	}
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		n = a2
		goto k
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	n = a4
	goto k
}
func Fn3050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, bL, b, f, bM, bN, ag, bO, bP, bQ, ah, bR, Q, bS, z, ai int32
	var aj, bT, bU, bV, ak, n, bW, al, J, am, bX, an, R, bY, ao, bZ int32
	var b0, S, T, ap, aq, ar, b1, U, b2, A, as, at, b3, b4, b5, au int32
	var V, av, j, b6, aw, b7, ax, b8, b9, d, ay, az, ca, aA, W, cb int32
	var aB, cc, cd, k, aC, ce, aD, cf, aE, cg, ch, e, aF, aG, aH, aI int32
	var aJ, aK, ci, aL, X, cj, aM, ck, cl, g, cm, cn, Y, Z, aN, aO int32
	var aP, aQ, l, aR, aS, h, co, cp, p, aT, B, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, aa, a8, a9, ba, ab, bb, bc int32
	var cq, ac, i, cr, bd, be, cs, K, bf, bg, ct, q, cu, cv, ad, ae int32
	var bh, bi, bj, bk, r, y, bl, bm, cw, cx, s, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, L, bx, by, C, N, bz, bA, t, o, u, v int32
	var w, bB, bC, D, E, F, G, bD, bE, H, I, x, bF, bG, O, P int32
	var bH, bI, c, cy, bJ, cz, bK int32
	af = 0
	bL = m.G0
	b = bL - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bM {
	case 0:
		goto H
	case 1:
		goto I
	default:
		bK = af
	}
J:
	m.G0 = b + 32
	return bK
m:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bK = cz
	goto J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto m
a:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cy == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	bJ = m.G1
	Fn2373(m, bJ+78728, c, bJ+2228)
	a = m.M
	goto b
n:
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		c = O
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		c = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = O
	goto a
d:
	if x == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bF {
		goto f
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bG
	if bG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	if I == 0 {
		c = H
		goto a
	}
	O = H
	P = I
	goto n
g:
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bD {
		H = E
		I = F
		x = G
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bE
	if bE != 0 {
		H = E
		I = F
		x = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	H = E
	I = F
	x = G
	goto d
c:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto o
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if t == 0 {
		H = u
		I = v
		x = w
		goto d
	}
	D = t
	E = u
	F = v
	G = w
	goto g
K:
	t = r
	o = q
	u = 883
	v = y
	w = 0
	goto c
L:
	C = 0
	N = 882
	if h == C {
		t = l
		o = g
		u = N
		v = C
		w = e
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		t = l
		o = g
		u = N
		v = C
		w = e
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		t = l
		o = g
		u = N
		v = C
		w = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = l
	o = g
	u = N
	v = C
	w = e
	goto c
p:
	if q != 0 {
		goto M
	}
	O = 883
	P = i
	goto n
N:
	ct = m.Env.PyObject_GetAttr(m, ac, bd)
	a = m.M
	q = ct
	goto p
O:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
q:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		ac = ba
		i = ab
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb + 1
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ac = bc
	i = cq
P:
	cr = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[64])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if be == 0 {
		goto N
	}
	cs = m.T0[be].(func(*base.Module, int32, int32) int32)(m, ac, bd)
	a = m.M
	q = cs
	goto p
i:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = m.Env.PyObject_IsInstance(m, bW, n)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if al == -1 {
		goto Q
	}
	if 1073741823 < J {
		goto r
	}
	am = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if al == 0 {
		goto e
	}
	bX = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[62])))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if ao == 0 {
		goto R
	}
	bZ = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, R, an)
	a = m.M
	S = bZ
S:
	if S != 0 {
		goto T
	}
	c = 880
	goto a
I:
	if l2 != 0 {
		goto q
	}
	c = 882
	goto a
H:
	bN = m.G5
	if l2 == bN {
		goto U
	}
	ag = 878
	if l2 == 0 {
		c = ag
		goto a
	}
	bO = m.G1
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	m.Env.PyErr_SetString(m, bQ, bO+77816)
	a = m.M
	c = ag
	goto a
U:
	ah = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[58])))
	Q = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[59])))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bR, Q, bS)
	a = m.M
	if z == 0 {
		goto V
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		n = z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ai + 1
	n = z
	goto i
V:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto s
	}
	bT = m.G11
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aj, bU)
	a = m.M
	if bV != 0 {
		goto W
	}
	c = 879
	goto a
s:
	ak = Fn2376(m, Q)
	a = m.M
	if ak != 0 {
		n = ak
		goto i
	}
	c = 879
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
j:
	b6 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[61])))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if ax == 0 {
		goto X
	}
	b8 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, j, aw)
	a = m.M
	d = b8
Y:
	if d != 0 {
		goto Z
	}
	aF = 0
	aG = j
	aH = 882
aa:
	aI = 0
	t = aF
	o = aG
	u = aH
	v = aI
	w = aI
	goto c
Q:
	V = 879
	if 1073741823 < J {
		c = V
		goto a
	}
	av = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		c = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = V
	goto a
e:
	ar = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[58])))
	U = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[60])))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b1, U, b2)
	a = m.M
	if A == 0 {
		goto ab
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		j = A
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = as + 1
	j = A
	goto j
R:
	b0 = m.Env.PyObject_GetAttr(m, R, an)
	a = m.M
	S = b0
	goto S
T:
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
ab:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto t
	}
	b3 = m.G11
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, at, b4)
	a = m.M
	if b5 != 0 {
		goto ac
	}
	c = 882
	goto a
t:
	au = Fn2376(m, U)
	a = m.M
	if au != 0 {
		j = au
		goto j
	}
	c = 882
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
X:
	b9 = m.Env.PyObject_GetAttr(m, j, aw)
	a = m.M
	d = b9
	goto Y
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	ci = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[64])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aM == 0 {
		goto ae
	}
	ck = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, X, aL)
	a = m.M
	g = ck
af:
	if g != 0 {
		goto ag
	}
	D = d
	E = 882
	F = 0
	G = e
	goto g
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	ca = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[62])))
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aB == 0 {
		goto ah
	}
	cc = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	k = cc
ai:
	if k != 0 {
		goto aj
	}
	aC = 0
	D = d
	E = 882
	F = aC
	G = aC
	goto g
ah:
	cd = m.Env.PyObject_GetAttr(m, W, aA)
	a = m.M
	k = cd
	goto ai
aj:
	ce = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[63])))
	cf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aE == 0 {
		goto ak
	}
	cg = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, k, aD)
	a = m.M
	e = cg
al:
	if e != 0 {
		goto ad
	}
	aF = d
	aG = k
	aH = 882
	goto aa
ak:
	ch = m.Env.PyObject_GetAttr(m, k, aD)
	a = m.M
	e = ch
	goto al
ae:
	cl = m.Env.PyObject_GetAttr(m, X, aL)
	a = m.M
	g = cl
	goto af
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = m.G43
	if cm == cn {
		goto am
	}
	l = d
	aR = -2147483646
	aS = b | 4
	h = 0
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	co = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	cp = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[65])))
	if p == 0 {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT + 1
ao:
	B = m.Env.PyObject_Vectorcall(m, l, aS, aR, p)
	a = m.M
	if h == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto z
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	a4 = 882
	if B == 0 {
		c = a4
		goto a
	}
	a5 = Fn2879(m, l0, B, b+28)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if a5 == 1 {
		goto O
	}
	if a5 != 0 {
		c = a4
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto q
am:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aN + 1
ap:
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
aq:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	l = Y
	aR = 3
	aS = b
	h = Z
	goto an
M:
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cv = m.G43
	if cu == cv {
		goto ar
	}
	r = 0
	y = i
	bl = b + 4
	bm = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	cw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[65])))
	if s == 0 {
		goto K
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bn + 1
at:
	bo = m.Env.PyObject_Vectorcall(m, y, bl, bm, s)
	a = m.M
	if r == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto D
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto E
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto F
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if bo != 0 {
		goto au
	}
	c = 883
	goto a
ar:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bh {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bh + 1
av:
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bi + 1
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	r = ae
	y = ad
	bl = b
	bm = 2
	goto as
au:
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	if L == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto b
}
func Fn3052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, bL, b, f, bM, bN, ag, bO, bP, bQ, ah, bR, Q, bS, z, ai int32
	var aj, bT, bU, bV, ak, n, bW, al, J, am, bX, an, R, bY, ao, bZ int32
	var b0, S, T, ap, aq, ar, b1, U, b2, A, as, at, b3, b4, b5, au int32
	var V, av, j, b6, aw, b7, ax, b8, b9, d, ay, az, ca, aA, W, cb int32
	var aB, cc, cd, k, aC, ce, aD, cf, aE, cg, ch, e, aF, aG, aH, aI int32
	var aJ, aK, ci, aL, X, cj, aM, ck, cl, g, cm, cn, Y, Z, aN, aO int32
	var aP, aQ, l, aR, aS, h, co, cp, p, aT, B, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, aa, a8, a9, ba, ab, bb, bc int32
	var cq, ac, i, cr, bd, be, cs, K, bf, bg, ct, q, cu, cv, ad, ae int32
	var bh, bi, bj, bk, r, y, bl, bm, cw, cx, s, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, L, bx, by, C, N, bz, bA, t, o, u, v int32
	var w, bB, bC, D, E, F, G, bD, bE, H, I, x, bF, bG, O, P int32
	var bH, bI, c, cy, bJ, cz, bK int32
	af = 0
	bL = m.G0
	b = bL - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bM {
	case 0:
		goto H
	case 1:
		goto I
	default:
		bK = af
	}
J:
	m.G0 = b + 32
	return bK
m:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bK = cz
	goto J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto m
a:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cy == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	bJ = m.G1
	Fn2373(m, bJ+83726, c, bJ+2228)
	a = m.M
	goto b
n:
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		c = O
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		c = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = O
	goto a
d:
	if x == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bF {
		goto f
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bG
	if bG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	if I == 0 {
		c = H
		goto a
	}
	O = H
	P = I
	goto n
g:
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bD {
		H = E
		I = F
		x = G
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bE
	if bE != 0 {
		H = E
		I = F
		x = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	H = E
	I = F
	x = G
	goto d
c:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto o
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if t == 0 {
		H = u
		I = v
		x = w
		goto d
	}
	D = t
	E = u
	F = v
	G = w
	goto g
K:
	t = r
	o = q
	u = 890
	v = y
	w = 0
	goto c
L:
	C = 0
	N = 889
	if h == C {
		t = l
		o = g
		u = N
		v = C
		w = e
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		t = l
		o = g
		u = N
		v = C
		w = e
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		t = l
		o = g
		u = N
		v = C
		w = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = l
	o = g
	u = N
	v = C
	w = e
	goto c
p:
	if q != 0 {
		goto M
	}
	O = 890
	P = i
	goto n
N:
	ct = m.Env.PyObject_GetAttr(m, ac, bd)
	a = m.M
	q = ct
	goto p
O:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
q:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		ac = ba
		i = ab
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb + 1
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ac = bc
	i = cq
P:
	cr = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[64])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if be == 0 {
		goto N
	}
	cs = m.T0[be].(func(*base.Module, int32, int32) int32)(m, ac, bd)
	a = m.M
	q = cs
	goto p
i:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = m.Env.PyObject_IsInstance(m, bW, n)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if al == -1 {
		goto Q
	}
	if 1073741823 < J {
		goto r
	}
	am = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if al == 0 {
		goto e
	}
	bX = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[62])))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if ao == 0 {
		goto R
	}
	bZ = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, R, an)
	a = m.M
	S = bZ
S:
	if S != 0 {
		goto T
	}
	c = 887
	goto a
I:
	if l2 != 0 {
		goto q
	}
	c = 889
	goto a
H:
	bN = m.G5
	if l2 == bN {
		goto U
	}
	ag = 885
	if l2 == 0 {
		c = ag
		goto a
	}
	bO = m.G1
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	m.Env.PyErr_SetString(m, bQ, bO+77816)
	a = m.M
	c = ag
	goto a
U:
	ah = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[58])))
	Q = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[59])))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bR, Q, bS)
	a = m.M
	if z == 0 {
		goto V
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		n = z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ai + 1
	n = z
	goto i
V:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto s
	}
	bT = m.G11
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aj, bU)
	a = m.M
	if bV != 0 {
		goto W
	}
	c = 886
	goto a
s:
	ak = Fn2376(m, Q)
	a = m.M
	if ak != 0 {
		n = ak
		goto i
	}
	c = 886
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
j:
	b6 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[61])))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if ax == 0 {
		goto X
	}
	b8 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, j, aw)
	a = m.M
	d = b8
Y:
	if d != 0 {
		goto Z
	}
	aF = 0
	aG = j
	aH = 889
aa:
	aI = 0
	t = aF
	o = aG
	u = aH
	v = aI
	w = aI
	goto c
Q:
	V = 886
	if 1073741823 < J {
		c = V
		goto a
	}
	av = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		c = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = V
	goto a
e:
	ar = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[58])))
	U = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[60])))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b1, U, b2)
	a = m.M
	if A == 0 {
		goto ab
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		j = A
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = as + 1
	j = A
	goto j
R:
	b0 = m.Env.PyObject_GetAttr(m, R, an)
	a = m.M
	S = b0
	goto S
T:
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
ab:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto t
	}
	b3 = m.G11
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, at, b4)
	a = m.M
	if b5 != 0 {
		goto ac
	}
	c = 889
	goto a
t:
	au = Fn2376(m, U)
	a = m.M
	if au != 0 {
		j = au
		goto j
	}
	c = 889
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
X:
	b9 = m.Env.PyObject_GetAttr(m, j, aw)
	a = m.M
	d = b9
	goto Y
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	ci = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[64])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aM == 0 {
		goto ae
	}
	ck = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, X, aL)
	a = m.M
	g = ck
af:
	if g != 0 {
		goto ag
	}
	D = d
	E = 889
	F = 0
	G = e
	goto g
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	ca = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[62])))
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aB == 0 {
		goto ah
	}
	cc = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	k = cc
ai:
	if k != 0 {
		goto aj
	}
	aC = 0
	D = d
	E = 889
	F = aC
	G = aC
	goto g
ah:
	cd = m.Env.PyObject_GetAttr(m, W, aA)
	a = m.M
	k = cd
	goto ai
aj:
	ce = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[66])))
	cf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aE == 0 {
		goto ak
	}
	cg = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, k, aD)
	a = m.M
	e = cg
al:
	if e != 0 {
		goto ad
	}
	aF = d
	aG = k
	aH = 889
	goto aa
ak:
	ch = m.Env.PyObject_GetAttr(m, k, aD)
	a = m.M
	e = ch
	goto al
ae:
	cl = m.Env.PyObject_GetAttr(m, X, aL)
	a = m.M
	g = cl
	goto af
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = m.G43
	if cm == cn {
		goto am
	}
	l = d
	aR = -2147483646
	aS = b | 4
	h = 0
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	co = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	cp = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[65])))
	if p == 0 {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT + 1
ao:
	B = m.Env.PyObject_Vectorcall(m, l, aS, aR, p)
	a = m.M
	if h == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto z
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	a4 = 889
	if B == 0 {
		c = a4
		goto a
	}
	a5 = Fn2879(m, l0, B, b+28)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if a5 == 1 {
		goto O
	}
	if a5 != 0 {
		c = a4
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto q
am:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aN + 1
ap:
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
aq:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	l = Y
	aR = 3
	aS = b
	h = Z
	goto an
M:
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cv = m.G43
	if cu == cv {
		goto ar
	}
	r = 0
	y = i
	bl = b + 4
	bm = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	cw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[65])))
	if s == 0 {
		goto K
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bn + 1
at:
	bo = m.Env.PyObject_Vectorcall(m, y, bl, bm, s)
	a = m.M
	if r == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto D
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto E
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto F
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if bo != 0 {
		goto au
	}
	c = 890
	goto a
ar:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bh {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bh + 1
av:
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bi + 1
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	r = ae
	y = ad
	bl = b
	bm = 2
	goto as
au:
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	if L == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto b
}
func Fn4699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, bh, e, t, bi, bj, Y, bk, bl, bm, bn, Z, F, bo, aa, bp int32
	var bq, g, p, br, bs, bt, bu, ab, ac, ad, ae, af, bv, ag, G, bw int32
	var ah, bx, by, h, bz, bA, bB, bC, ai, aj, ak, al, am, bD, an, H int32
	var bE, ao, bF, bG, i, ap, aq, bH, bI, c, ar, I, as, at, au, bJ int32
	var av, J, bK, aw, bL, bM, b, u, bN, ax, bO, bP, K, ay, bQ, az int32
	var aA, l, bR, bS, bT, bU, bV, z, aB, aC, bW, A, aD, bX, v, L int32
	var aE, N, aF, aG, aH, aI, w, aJ, O, P, Q, bY, bZ, R, aK, b0 int32
	var S, aL, b1, aM, aN, n, b2, b3, b4, b5, b6, B, aO, aP, b7, b8 int32
	var b9, aQ, ca, cb, aR, cc, cd, ce, cf, cg, aS, ch, ci, cj, ck, o int32
	var cl, cm, cn, co, cp, C, aT, aU, T, U, q, cq, cr, x, aV, D int32
	var d, aW, aX, aY, aZ, a0, a1, cs, E, a2, V, ct, cu, y, a3, a4 int32
	var a5, a6, W, a7, a8, a9, ba, cv, k, j, bb, bc, bd, be, f, cw int32
	var bf, cx, bg int32
	var cy, cz, r, s float64
	X = 0
	bh = m.G0
	e = bh - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bi {
	case 0:
		goto z
	case 1:
		goto A
	default:
		bg = X
	}
B:
	m.G0 = e + 16
	return bg
n:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = cx
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4420(m, l0)
	a = m.M
	goto n
b:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cw == 0 {
		goto f
	}
	bf = m.G1
	Fn4678(m)
	a = m.M
	Fn4407(m, bf+58958, f, bf+2539)
	a = m.M
	goto f
d:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if j == 0 {
		f = p
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		f = p
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		f = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = p
	goto b
C:
	Fn4430(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto n
h:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
		goto f
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = ba + 1
	goto f
D:
	E = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a2 + 1
E:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[67])))
	y = m.Env.PyObject_VectorcallMethod(m, cu, e+4, int32(-2147483647), V)
	a = m.M
	Fn4354(m, E)
	a = m.M
	a3 = 320
	if y == V {
		f = a3
		goto b
	}
	a4 = Fn4677(m, l0, y, e+12)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	if a4 == 1 {
		goto C
	}
	if a4 != 0 {
		f = a3
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto h
j:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		goto f
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = a1 + 1
	goto f
a:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aY {
		goto r
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	if aZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if d == 0 {
		goto D
	}
	goto j
i:
	d = base.B2i32(D < 1)
	goto a
k:
	if x != 0 {
		goto F
	}
	d = 1
	goto a
c:
	d = 0
	goto a
G:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = cq - cr
	goto k
A:
	if l2 != 0 {
		goto h
	}
	f = 320
	goto b
z:
	bj = m.G5
	if l2 == bj {
		goto H
	}
	Y = 316
	if l2 == 0 {
		f = Y
		goto b
	}
	bk = m.G1
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+77816)
	a = m.M
	f = Y
	goto b
H:
	bn = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[68])))
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if aa == 0 {
		goto I
	}
	bp = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, F, Z)
	a = m.M
	g = bp
J:
	p = 317
	if g == 0 {
		f = p
		goto b
	}
	br = m.G31
	if g == br {
		goto s
	}
	bs = m.G30
	if g == bs {
		goto s
	}
	bt = m.G5
	if g != bt {
		goto K
	}
s:
	bu = m.G31
	ad = base.B2i32(g == bu)
L:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if ad != 0 {
		goto j
	}
	bv = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[69])))
	G = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ah == 0 {
		goto M
	}
	bx = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, G, ag)
	a = m.M
	h = bx
N:
	if h == 0 {
		f = p
		goto b
	}
	bz = m.G31
	if h == bz {
		goto u
	}
	bA = m.G30
	if h == bA {
		goto u
	}
	bB = m.G5
	if h != bB {
		goto O
	}
u:
	bC = m.G31
	ak = base.B2i32(h == bC)
P:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto v
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if ak == 0 {
		goto j
	}
	bD = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[70])))
	H = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ao == 0 {
		goto Q
	}
	bF = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, H, an)
	a = m.M
	i = bF
R:
	if i == 0 {
		f = p
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 1
S:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bI, e+4, int32(-2147483647), aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto l
	}
	I = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		at = I
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto l
	}
	at = as
T:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if c == 0 {
		f = p
		goto b
	}
	bJ = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[69])))
	J = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if aw == 0 {
		goto U
	}
	bL = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, J, av)
	a = m.M
	b = bL
V:
	if b != 0 {
		goto W
	}
	k = c
	j = 0
	goto d
I:
	bq = m.Env.PyObject_GetAttr(m, F, Z)
	a = m.M
	g = bq
	goto J
K:
	ab = 0
	ac = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ac < ab {
		k = g
		j = ab
		goto d
	}
	ad = ac
	goto L
M:
	by = m.Env.PyObject_GetAttr(m, G, ag)
	a = m.M
	h = by
	goto N
O:
	ai = 0
	aj = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aj < ai {
		k = h
		j = ai
		goto d
	}
	ak = aj
	goto P
Q:
	bG = m.Env.PyObject_GetAttr(m, H, an)
	a = m.M
	i = bG
	goto R
U:
	bM = m.Env.PyObject_GetAttr(m, J, av)
	a = m.M
	b = bM
	goto V
W:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G35
	if u != bN {
		goto X
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = m.G35
	if ax != bO {
		goto Y
	}
	cy = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_le(cy, cz) == 0 {
		goto c
	}
	d = 1
	goto a
e:
	if q < 0 {
		k = c
		j = b
		goto d
	}
	d = q
	goto a
m:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	q = T
	goto e
g:
	o = m.Env.PyObject_RichCompare(m, c, b, int32(1))
	a = m.M
	if o == 0 {
		k = c
		j = b
		goto d
	}
	cl = m.G31
	if o == cl {
		goto w
	}
	cm = m.G30
	if o == cm {
		goto w
	}
	cn = m.G5
	if o != cn {
		goto Z
	}
w:
	co = m.G31
	C = base.B2i32(o == co)
aa:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		q = C
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		q = C
		goto e
	}
	T = C
	U = o
	goto m
X:
	bW = m.G36
	if u != bW {
		goto ab
	}
	A = 1
	if c == b {
		d = A
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = m.G36
	if aD != bX {
		goto ac
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != L {
		goto ad
	}
	w = int32(uint32(v) >> 3)
ae:
	if w == 0 {
		d = A
		goto a
	}
	if w == 1 {
		goto G
	}
	aJ = w<<2 + 8
	O = c + aJ
	P = w
	Q = b + aJ
af:
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = bY - bZ
	if uint32(P) < 2 {
		x = R
		goto k
	}
	aK = -4
	if R == 0 {
		O = O + aK
		P = P + -1
		Q = Q + aK
		goto af
	}
	x = R
	goto k
Y:
	bP = m.G36
	if ax != bP {
		goto g
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(K) {
		goto ag
	}
	ay = 1
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_le(r, base.F64_convert_i32_s(bQ*(ay-K&3))) == 0 {
		goto c
	}
	d = ay
	goto a
ag:
	if uint64(base.I64_reinterpret_f64(r)<<1) < 18437736874454810624 {
		goto ah
	}
	if base.F64_le(r, float64(0)) == 0 {
		goto c
	}
	d = 1
	goto a
ah:
	az = K & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto ai
	}
	aA = 1
	if uint32(aA) < uint32(az) {
		goto c
	}
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		d = aA
		goto a
	}
aj:
	l = m.Env.PyObject_RichCompare(m, c, b, int32(1))
	a = m.M
	if l == 0 {
		k = c
		j = b
		goto d
	}
	bR = m.G31
	if l == bR {
		goto x
	}
	bS = m.G30
	if l == bS {
		goto x
	}
	bT = m.G5
	if l != bT {
		goto ak
	}
x:
	bU = m.G31
	z = base.B2i32(l == bU)
al:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		q = z
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC == 0 {
		T = z
		U = l
		goto m
	}
	q = z
	goto e
ai:
	if az == 0 {
		d = 1
		goto a
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto aj
ak:
	bV = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	z = bV
	goto al
ab:
	b7 = m.G17
	if u != b7 {
		goto am
	}
	if c != b {
		goto an
	}
	d = 1
	goto a
ac:
	b0 = m.G35
	if aD != b0 {
		goto g
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(S) {
		goto ao
	}
	aL = 1
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ge(s, base.F64_convert_i32_s(b1*(aL-S&3))) != 0 {
		d = aL
		goto a
	}
	goto c
ad:
	aE = 3
	N = v & aE
	aF = L & aE
	if !(uint32(N) <= uint32(aF)) {
		D = -1
		goto i
	}
	if !(uint32(aF) <= uint32(N)) {
		D = 1
		goto i
	}
	aG = 3
	aH = int32(uint32(v) >> (uint(aG) % 32))
	aI = (aH - int32(uint32(L)>>(uint(aG)%32))) * (1 - N)
	if aI != 0 {
		D = aI
		goto i
	}
	w = aH
	goto ae
ao:
	if uint64(base.I64_reinterpret_f64(s)<<1) < 18437736874454810624 {
		goto ap
	}
	if base.F64_ge(s, float64(0)) == 0 {
		goto c
	}
	d = A
	goto a
ap:
	aM = S & 3
	if base.F64_ge(s, float64(0)) == 0 {
		goto aq
	}
	aN = 1
	if uint32(aN) < uint32(aM) {
		d = aN
		goto a
	}
	if base.F64_lt(s, float64(1.073741824e+09)) != 0 {
		goto c
	}
ar:
	n = m.Env.PyObject_RichCompare(m, c, b, int32(1))
	a = m.M
	if n == 0 {
		k = c
		j = b
		goto d
	}
	b2 = m.G31
	if n == b2 {
		goto y
	}
	b3 = m.G30
	if n == b3 {
		goto y
	}
	b4 = m.G5
	if n != b4 {
		goto as
	}
y:
	b5 = m.G31
	B = base.B2i32(n == b5)
at:
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		q = B
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP == 0 {
		T = B
		U = n
		goto m
	}
	q = B
	goto e
aq:
	if aM == 0 {
		goto c
	}
	if base.F64_gt(s, float64(-1.073741824e+09)) != 0 {
		d = A
		goto a
	}
	goto ar
as:
	b6 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	B = b6
	goto at
am:
	cb = m.G37
	if u != cb {
		goto au
	}
	if c != b {
		goto av
	}
	d = 1
	goto a
an:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b9 = m.G17
	if b8 != b9 {
		goto g
	}
	aQ = m.Env.PyUnicode_Compare(m, c, b)
	a = m.M
	if aQ != -1 {
		goto aw
	}
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca != 0 {
		k = c
		j = b
		goto d
	}
aw:
	d = base.B2i32(aQ < 1)
	goto a
au:
	cg = m.G38
	if u != cg {
		goto g
	}
	if c != b {
		goto ax
	}
	d = 1
	goto a
av:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = m.G37
	if aR == cc {
		cd = Fn4700(m, c, b)
		a = m.M
		d = cd
		goto a
	}
	ce = m.G38
	if aR != ce {
		goto g
	}
	cf = Fn4701(m, c, b)
	a = m.M
	d = cf
	goto a
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = m.G38
	if aS == ch {
		ci = Fn4702(m, c, b)
		a = m.M
		d = ci
		goto a
	}
	cj = m.G37
	if aS != cj {
		goto g
	}
	ck = Fn4703(m, c, b)
	a = m.M
	d = ck
	goto a
Z:
	cp = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	C = cp
	goto aa
F:
	if v&2 != 0 {
		goto ay
	}
	aV = x
az:
	D = aV
	goto i
ay:
	aV = 0 - x
	goto az
}
func Fn7696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bx, b, by, R, S, ab, bz, bA, t, H, bB, bC, bD, I, ac int32
	var g, bE, ad, bF, ae, bG, J, bH, bI, bJ, af, ag, bK, d, ah, bL int32
	var bM, bN, bO, ai, aj, ak, al, am, bP, T, bQ, B, an, ao, bR, bS int32
	var bT, ap, aq, ar, as, j, bU, at, bV, au, bW, bX, e, av, aw, bY int32
	var ax, bZ, ay, b0, b1, k, az, b2, aA, b3, aB, b4, b5, c, K, aC int32
	var aD, aE, aF, aG, U, b6, aH, aI, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, L, ci, N, V, aJ, f, cj, ck, W, y, cl, cm, s int32
	var aK, aL, X, cn, co, cp, aM, cq, cr, aN, aO, aP, aQ, aR, l, aS int32
	var aT, aU, aV, cs, ct, Y, Z, aW, aX, aY, aZ, h, n, a0, a1, cu int32
	var cv, a2, cw, u, a3, O, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, P, C, bh, bi, z, D, E, F, bj, bk, o, p, q int32
	var r, bl, bm, v, w, x, bn, bo, bp, bq, br, bs, i, bt, A, Q int32
	var bu, bv, bw, G int32
	var cx int64
	_, _ = bD, bJ
	aa = 0
	bx = m.G0
	b = bx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	by = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cx
	if l3 == aa {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 111673
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 122975
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, J+122397, b)
	a = m.M
b:
	bw = m.G1
	Fn7555(m, bw+111501, 205, bw+695)
	a = m.M
	G = 0
d:
	m.G0 = b + 128
	return G
n:
	ah = 206
	if d == 0 {
		i = ah
		goto a
	}
	bL = m.G31
	if d == bL {
		goto o
	}
	bM = m.G30
	if d == bM {
		goto o
	}
	bN = m.G5
	if d != bN {
		goto H
	}
o:
	bO = m.G31
	aj = base.B2i32(d == bO)
I:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if aj != 0 {
		goto e
	}
	am = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[74])))
	T = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[75])))
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, bP, T, bQ)
	a = m.M
	if B == 0 {
		goto J
	}
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		j = B
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
	j = B
q:
	bU = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[76])))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if au == 0 {
		goto K
	}
	bW = m.T0[au].(func(*base.Module, int32, int32) int32)(m, j, at)
	a = m.M
	e = bW
L:
	if e != 0 {
		goto M
	}
	aC = j
	aD = 207
N:
	aE = 0
	z = aC
	D = aE
	E = aE
	F = aD
f:
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	if e == 0 {
		v = D
		w = E
		x = F
		goto g
	}
	o = D
	p = E
	q = e
	r = F
c:
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		v = o
		w = p
		x = r
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	if bm != 0 {
		v = o
		w = p
		x = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	v = o
	w = p
	x = r
g:
	if w == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	if v == 0 {
		i = x
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		i = x
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		i = x
		goto a
	}
	br = v
	bs = x
O:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	i = bs
a:
	bt = m.G1
	Fn7555(m, bt+111501, i, bt+695)
	a = m.M
	A = 0
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		G = A
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		G = A
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	if bv != 0 {
		G = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = A
	goto d
P:
	bK = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	d = bK
	goto n
Q:
	if t == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
i:
	bE = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[73])))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ae == 0 {
		goto P
	}
	bG = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	d = bG
	goto n
l:
	if l2 != 1 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	g = I
	goto i
m:
	bz = m.G1
	bA = Fn7665(m, l3, l1+l2<<2, b+96, b+60, l2, R, bz+111673)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bA < 0 {
		goto Q
	}
	if l2 != 0 {
		g = t
		goto i
	}
	if t != 0 {
		g = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 111673
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 122975
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, H+122397, b+32)
	a = m.M
	goto b
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto m
T:
	P = 207
	C = 0
	if h == C {
		o = C
		p = l
		q = n
		r = P
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		o = C
		p = l
		q = n
		r = P
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		o = C
		p = l
		q = n
		r = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = C
	p = l
	q = n
	r = P
	goto c
e:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
		A = be
		goto s
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	A = bg
	goto s
U:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		i = ah
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	as = 206
	if ar == 0 {
		br = d
		bs = as
		goto O
	}
	i = as
	goto a
H:
	ai = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ai < 0 {
		goto U
	}
	aj = ai
	goto I
J:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto t
	}
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, ao, bS)
	a = m.M
	if bT != 0 {
		goto V
	}
	i = 207
	goto a
t:
	ap = Fn7558(m, T)
	a = m.M
	if ap != 0 {
		j = ap
		goto q
	}
	i = 207
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
K:
	bX = m.Env.PyObject_GetAttr(m, j, at)
	a = m.M
	e = bX
	goto L
W:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G17
	if U != b6 {
		goto X
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH <= 1073741823 {
		goto Y
	}
	f = c
j:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	y = Fn7548(m, ck, b+100, -2147483647)
	a = m.M
	if y != 0 {
		goto Z
	}
	z = f
	D = W
	E = 0
	F = K
	goto f
M:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bY = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[77])))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if ay == 0 {
		goto aa
	}
	b0 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	k = b0
ab:
	if k != 0 {
		goto ac
	}
	az = 0
	o = az
	p = az
	q = e
	r = 208
	goto c
aa:
	b1 = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	k = b1
	goto ab
ac:
	b2 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[78])))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aB == 0 {
		goto ad
	}
	b4 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, k, aA)
	a = m.M
	c = b4
ae:
	K = 208
	if c != 0 {
		goto W
	}
	aC = k
	aD = K
	goto N
ad:
	b5 = m.Env.PyObject_GetAttr(m, k, aA)
	a = m.M
	c = b5
	goto ae
w:
	if 1073741823 < V {
		f = N
		goto j
	}
	aJ = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		f = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = N
	goto j
X:
	b7 = m.G36
	if U != b7 {
		goto af
	}
	b8 = m.G36
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+44))
	ca = m.T0[b9].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = ca
x:
	if L != 0 {
		goto ag
	}
	o = 0
	p = c
	q = e
	r = 208
	goto c
Y:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	N = c
	V = aI
	goto w
af:
	cb = m.G35
	if U == cb {
		cc = m.G35
		cd = *(*int32)(unsafe.Add(a, uint32(cc)+44))
		ce = m.T0[cd].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		L = ce
		goto x
	}
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[79])))
	ch = m.Env.PyObject_Format(m, c, cg)
	a = m.M
	L = ch
	goto x
ag:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	N = L
	V = ci
	goto w
Z:
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[81])))
	s = m.Env.PyObject_Format(m, y, cm)
	a = m.M
	if s == 0 {
		z = f
		D = W
		E = y
		F = K
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	X = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	cq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aN = 25
	aO = 31
	aP = 2
	aQ = 7
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = Fn7667(m, b+96, 5, cq+cr+15, aM<<(uint(aN)%32)>>(uint(aO)%32)+int32(uint32(aM)>>(uint(aP)%32))&aQ|(aR<<(uint(aN)%32)>>(uint(aO)%32)+int32(uint32(aR)>>(uint(aP)%32))&aQ))
	a = m.M
	if l == 0 {
		z = f
		D = s
		E = 0
		F = K
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ct = m.G43
	if cs == ct {
		goto ah
	}
	h = 0
	n = e
	a0 = b + 64 | 4
	a1 = -2147483646
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	cu = m.G71
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	a2 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cw
	u = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[86])))
	if u == 0 {
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a3 + 1
aj:
	O = m.Env.PyObject_Vectorcall(m, n, a0, a1, u)
	a = m.M
	if h == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if O != 0 {
		goto ak
	}
	i = 207
	goto a
ah:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
am:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	h = Z
	n = Y
	a0 = b + 64
	a1 = 3
	goto ai
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
}
func Fn7709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bx, b, by, R, S, ab, bz, bA, t, H, bB, bC, bD, I, ac int32
	var g, bE, ad, bF, ae, bG, J, bH, bI, bJ, af, ag, bK, d, ah, bL int32
	var bM, bN, bO, ai, aj, ak, al, am, bP, T, bQ, B, an, ao, bR, bS int32
	var bT, ap, aq, ar, as, j, bU, at, bV, au, bW, bX, e, av, aw, bY int32
	var ax, bZ, ay, b0, b1, k, az, b2, aA, b3, aB, b4, b5, c, K, aC int32
	var aD, aE, aF, aG, U, b6, aH, aI, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, L, ci, N, V, aJ, f, cj, ck, W, y, cl, cm, s int32
	var aK, aL, X, cn, co, cp, aM, cq, cr, aN, aO, aP, aQ, aR, l, aS int32
	var aT, aU, aV, cs, ct, Y, Z, aW, aX, aY, aZ, h, n, a0, a1, cu int32
	var cv, a2, cw, u, a3, O, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, P, C, bh, bi, z, D, E, F, bj, bk, o, p, q int32
	var r, bl, bm, v, w, x, bn, bo, bp, bq, br, bs, i, bt, A, Q int32
	var bu, bv, bw, G int32
	var cx int64
	_, _ = bD, bJ
	aa = 0
	bx = m.G0
	b = bx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	by = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cx
	if l3 == aa {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 111673
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 122975
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, J+122397, b)
	a = m.M
b:
	bw = m.G1
	Fn7555(m, bw+111556, 358, bw+695)
	a = m.M
	G = 0
d:
	m.G0 = b + 128
	return G
n:
	ah = 359
	if d == 0 {
		i = ah
		goto a
	}
	bL = m.G31
	if d == bL {
		goto o
	}
	bM = m.G30
	if d == bM {
		goto o
	}
	bN = m.G5
	if d != bN {
		goto H
	}
o:
	bO = m.G31
	aj = base.B2i32(d == bO)
I:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if aj != 0 {
		goto e
	}
	am = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[74])))
	T = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[75])))
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, bP, T, bQ)
	a = m.M
	if B == 0 {
		goto J
	}
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		j = B
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
	j = B
q:
	bU = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[76])))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if au == 0 {
		goto K
	}
	bW = m.T0[au].(func(*base.Module, int32, int32) int32)(m, j, at)
	a = m.M
	e = bW
L:
	if e != 0 {
		goto M
	}
	aC = j
	aD = 360
N:
	aE = 0
	z = aC
	D = aE
	E = aE
	F = aD
f:
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	if e == 0 {
		v = D
		w = E
		x = F
		goto g
	}
	o = D
	p = E
	q = e
	r = F
c:
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		v = o
		w = p
		x = r
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	if bm != 0 {
		v = o
		w = p
		x = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	v = o
	w = p
	x = r
g:
	if w == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	if v == 0 {
		i = x
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		i = x
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		i = x
		goto a
	}
	br = v
	bs = x
O:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	i = bs
a:
	bt = m.G1
	Fn7555(m, bt+111556, i, bt+695)
	a = m.M
	A = 0
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		G = A
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		G = A
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	if bv != 0 {
		G = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = A
	goto d
P:
	bK = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	d = bK
	goto n
Q:
	if t == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
i:
	bE = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[73])))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ae == 0 {
		goto P
	}
	bG = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	d = bG
	goto n
l:
	if l2 != 1 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	g = I
	goto i
m:
	bz = m.G1
	bA = Fn7665(m, l3, l1+l2<<2, b+96, b+60, l2, R, bz+111673)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bA < 0 {
		goto Q
	}
	if l2 != 0 {
		g = t
		goto i
	}
	if t != 0 {
		g = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 111673
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 122975
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, H+122397, b+32)
	a = m.M
	goto b
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto m
T:
	P = 360
	C = 0
	if h == C {
		o = C
		p = l
		q = n
		r = P
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		o = C
		p = l
		q = n
		r = P
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		o = C
		p = l
		q = n
		r = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = C
	p = l
	q = n
	r = P
	goto c
e:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
		A = be
		goto s
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	A = bg
	goto s
U:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		i = ah
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	as = 359
	if ar == 0 {
		br = d
		bs = as
		goto O
	}
	i = as
	goto a
H:
	ai = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ai < 0 {
		goto U
	}
	aj = ai
	goto I
J:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto t
	}
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, ao, bS)
	a = m.M
	if bT != 0 {
		goto V
	}
	i = 360
	goto a
t:
	ap = Fn7558(m, T)
	a = m.M
	if ap != 0 {
		j = ap
		goto q
	}
	i = 360
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
K:
	bX = m.Env.PyObject_GetAttr(m, j, at)
	a = m.M
	e = bX
	goto L
W:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G17
	if U != b6 {
		goto X
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH <= 1073741823 {
		goto Y
	}
	f = c
j:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	y = Fn7548(m, ck, b+100, -2147483647)
	a = m.M
	if y != 0 {
		goto Z
	}
	z = f
	D = W
	E = 0
	F = K
	goto f
M:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bY = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[77])))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if ay == 0 {
		goto aa
	}
	b0 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	k = b0
ab:
	if k != 0 {
		goto ac
	}
	az = 0
	o = az
	p = az
	q = e
	r = 361
	goto c
aa:
	b1 = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	k = b1
	goto ab
ac:
	b2 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[78])))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aB == 0 {
		goto ad
	}
	b4 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, k, aA)
	a = m.M
	c = b4
ae:
	K = 361
	if c != 0 {
		goto W
	}
	aC = k
	aD = K
	goto N
ad:
	b5 = m.Env.PyObject_GetAttr(m, k, aA)
	a = m.M
	c = b5
	goto ae
w:
	if 1073741823 < V {
		f = N
		goto j
	}
	aJ = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		f = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = N
	goto j
X:
	b7 = m.G36
	if U != b7 {
		goto af
	}
	b8 = m.G36
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+44))
	ca = m.T0[b9].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = ca
x:
	if L != 0 {
		goto ag
	}
	o = 0
	p = c
	q = e
	r = 361
	goto c
Y:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	N = c
	V = aI
	goto w
af:
	cb = m.G35
	if U == cb {
		cc = m.G35
		cd = *(*int32)(unsafe.Add(a, uint32(cc)+44))
		ce = m.T0[cd].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		L = ce
		goto x
	}
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[79])))
	ch = m.Env.PyObject_Format(m, c, cg)
	a = m.M
	L = ch
	goto x
ag:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	N = L
	V = ci
	goto w
Z:
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[81])))
	s = m.Env.PyObject_Format(m, y, cm)
	a = m.M
	if s == 0 {
		z = f
		D = W
		E = y
		F = K
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	X = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	cq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aN = 25
	aO = 31
	aP = 2
	aQ = 7
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = Fn7667(m, b+96, 5, cq+cr+15, aM<<(uint(aN)%32)>>(uint(aO)%32)+int32(uint32(aM)>>(uint(aP)%32))&aQ|(aR<<(uint(aN)%32)>>(uint(aO)%32)+int32(uint32(aR)>>(uint(aP)%32))&aQ))
	a = m.M
	if l == 0 {
		z = f
		D = s
		E = 0
		F = K
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ct = m.G43
	if cs == ct {
		goto ah
	}
	h = 0
	n = e
	a0 = b + 64 | 4
	a1 = -2147483646
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	cu = m.G71
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	a2 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cw
	u = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[86])))
	if u == 0 {
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a3 + 1
aj:
	O = m.Env.PyObject_Vectorcall(m, n, a0, a1, u)
	a = m.M
	if h == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if O != 0 {
		goto ak
	}
	i = 360
	goto a
ah:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
am:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	h = Z
	n = Y
	a0 = b + 64
	a1 = 3
	goto ai
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
}
func Fn9320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bh, b, bi, W, X, am, Y, bj, bk, t, C, bl, bm, bn, D int32
	var an, d, bo, ao, bp, ap, bq, E, br, bs, bt, aq, ar, bu, l, x int32
	var y, bv, as, bw, at, bx, by, e, au, av, Z, bz, aw, ax, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, F, G, bL, aa, H, ay, c int32
	var bM, az, bN, aA, bO, bP, u, ab, f, aB, aC, ac, bQ, aD, aE, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, I, ad, b2, J, ae, aF int32
	var g, b3, aG, b4, aH, b5, b6, v, K, h, aI, aJ, af, b7, aK, aL int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, L, aM, aN, aO, aP int32
	var aQ, cj, N, ag, aR, i, ck, aS, cl, aT, cm, cn, w, j, aU, aV int32
	var ah, co, aW, aX, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, O int32
	var ai, aj, cA, P, ak, aY, k, z, cB, cC, cD, cE, cF, aZ, cG, cH int32
	var cI, cJ, a0, Q, R, S, T, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, U, n, o, p, q, r, s, bd, A, V, be, bf, bg int32
	var B int32
	var cK int64
	_, _ = bn, bt
	al = 0
	bh = m.G0
	b = bh - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	bi = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	if l3 == al {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto b
	}
	if W == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 122975
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, E+122397, b)
	a = m.M
b:
	bg = m.G1
	Fn8947(m, bg+105282, 455, bg+918)
	a = m.M
	B = 0
c:
	m.G0 = b + 112
	return B
l:
	x = 457
	if l != 0 {
		goto G
	}
	y = 0
	n = y
	o = y
	p = y
	q = y
	r = y
	s = x
a:
	Fn8899(m, q)
	a = m.M
	Fn8899(m, p)
	a = m.M
	Fn8899(m, n)
	a = m.M
	Fn8899(m, o)
	a = m.M
	Fn8899(m, r)
	a = m.M
	bd = m.G1
	Fn8947(m, bd+105282, s, bd+918)
	a = m.M
	A = 0
H:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		B = A
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < be {
		B = A
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bf
	if bf != 0 {
		B = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	B = A
	goto c
I:
	bu = m.Env.PyObject_GetAttr(m, d, ao)
	a = m.M
	l = bu
	goto l
J:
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
f:
	bo = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[88])))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ap == 0 {
		goto I
	}
	bq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	l = bq
	goto l
j:
	if l2 != 1 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < an {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = an + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	d = D
	goto f
k:
	Y = 0
	bj = m.G1
	bk = Fn9245(m, l3, l1+l2<<2, b+64, Y, b+60, l2, W, bj+106022, Y)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bk < Y {
		goto J
	}
	if l2 != 0 {
		d = t
		goto f
	}
	if t != 0 {
		d = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 122975
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, C+122397, b+32)
	a = m.M
	goto b
E:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = am + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto k
G:
	bv = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[89])))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if at == 0 {
		goto M
	}
	bx = m.T0[at].(func(*base.Module, int32, int32) int32)(m, l, as)
	a = m.M
	e = bx
N:
	if e == 0 {
		bc = l
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bz = m.G17
	if Z != bz {
		goto O
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw <= 1073741823 {
		goto P
	}
	c = e
g:
	bM = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[91])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aA == 0 {
		goto Q
	}
	bO = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	u = bO
R:
	if u == 0 {
		bc = c
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ab = 0
	f = Fn8957(m, u, b+64|4, -2147483648, ab)
	a = m.M
	if f != 0 {
		goto S
	}
	aN = ab
	aO = u
	aP = 0
	aQ = x
T:
	n = 0
	o = aN
	p = aO
	q = c
	r = aP
	s = aQ
	goto a
M:
	by = m.Env.PyObject_GetAttr(m, l, as)
	a = m.M
	e = by
	goto N
m:
	U = 0
	n = U
	o = U
	p = U
	q = bc
	r = U
	s = x
	goto a
o:
	if 1073741823 < aa {
		c = H
		goto g
	}
	ay = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		c = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = H
	goto g
O:
	bA = m.G36
	if Z != bA {
		goto U
	}
	bB = m.G36
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+44))
	bD = m.T0[bC].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = bD
p:
	if F != 0 {
		goto V
	}
	G = 0
	n = G
	o = G
	p = e
	q = G
	r = G
	s = x
	goto a
P:
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	aa = ax
	H = e
	goto o
U:
	bE = m.G35
	if Z == bE {
		bF = m.G35
		bG = *(*int32)(unsafe.Add(a, uint32(bF)+44))
		bH = m.T0[bG].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = bH
		goto p
	}
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[90])))
	bK = m.Env.PyObject_Format(m, e, bJ)
	a = m.M
	F = bK
	goto p
V:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = bL
	H = F
	goto o
Q:
	bP = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	u = bP
	goto R
d:
	z = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = 25
	R = 31
	S = 2
	T = 7
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a3 = Fn9300(m, b+64, 9, cG+cH+cI+cJ+26, a0<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(a0)>>(uint(S)%32))&T|(aZ<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(aZ)>>(uint(S)%32))&T)|(a1<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(a1)>>(uint(S)%32))&T)|(a2<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(a2)>>(uint(S)%32))&T))
	a = m.M
	if a3 != 0 {
		goto W
	}
	n = i
	o = k
	p = g
	q = c
	r = 0
	s = x
	goto a
q:
	if 1073741823 < ak {
		k = P
		goto d
	}
	aY = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		k = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = P
	goto d
X:
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	P = O
	ak = cA
	goto q
h:
	n = ai
	o = 0
	p = g
	q = c
	r = aj
	s = 458
	goto a
e:
	ck = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[97])))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aT == 0 {
		goto Y
	}
	cm = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	w = cm
Z:
	if w == 0 {
		ai = i
		aj = K
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	j = Fn8957(m, w, b+64|4, -2147483648, 0)
	a = m.M
	if j != 0 {
		goto aa
	}
	n = i
	o = w
	p = g
	q = c
	r = 0
	s = 458
	goto a
r:
	if 1073741823 < ag {
		i = N
		goto e
	}
	aR = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		i = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = N
	goto e
ab:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	N = L
	ag = cj
	goto r
S:
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bQ = m.G17
	if ac != bQ {
		goto ac
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD <= 1073741823 {
		goto ad
	}
	g = f
i:
	b3 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[98])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aH == 0 {
		goto ae
	}
	b5 = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	v = b5
af:
	if v == 0 {
		aM = ab
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = 0
	h = Fn8957(m, v, b+64|4, -2147483648, K)
	a = m.M
	if h == K {
		ai = v
		aj = K
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b7 = m.G17
	if af != b7 {
		goto ag
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if aK <= 1073741823 {
		goto ah
	}
	i = h
	goto e
v:
	if 1073741823 < ae {
		g = J
		goto i
	}
	aF = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		g = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = J
	goto i
ac:
	bR = m.G36
	if ac != bR {
		goto ai
	}
	bS = m.G36
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+44))
	bU = m.T0[bT].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	I = bU
w:
	if I != 0 {
		goto aj
	}
	ad = 0
	n = f
	o = ad
	p = ad
	q = c
	r = ad
	s = x
	goto a
ad:
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	J = f
	ae = aE
	goto v
ai:
	bV = m.G35
	if ac == bV {
		bW = m.G35
		bX = *(*int32)(unsafe.Add(a, uint32(bW)+44))
		bY = m.T0[bX].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		I = bY
		goto w
	}
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[90])))
	b1 = m.Env.PyObject_Format(m, f, b0)
	a = m.M
	I = b1
	goto w
aj:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	J = I
	ae = b2
	goto v
ae:
	b6 = m.Env.PyObject_GetAttr(m, d, aG)
	a = m.M
	v = b6
	goto af
t:
	aN = aM
	aO = g
	aP = 0
	aQ = 458
	goto T
ag:
	b8 = m.G36
	if af != b8 {
		goto ak
	}
	b9 = m.G36
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	L = cb
x:
	if L != 0 {
		goto ab
	}
	aM = h
	goto t
ah:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	N = h
	ag = aL
	goto r
ak:
	cc = m.G35
	if af == cc {
		cd = m.G35
		ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
		cf = m.T0[ce].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		L = cf
		goto x
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[90])))
	ci = m.Env.PyObject_Format(m, h, ch)
	a = m.M
	L = ci
	goto x
Y:
	cn = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	w = cn
	goto Z
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = m.G17
	if ah != co {
		goto al
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if aW <= 1073741823 {
		goto am
	}
	k = j
	goto d
al:
	cp = m.G36
	if ah != cp {
		goto an
	}
	cq = m.G36
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+44))
	cs = m.T0[cr].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	O = cs
z:
	if O != 0 {
		goto X
	}
	ai = i
	aj = j
	goto h
am:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	P = j
	ak = aX
	goto q
an:
	ct = m.G35
	if ah == ct {
		cu = m.G35
		cv = *(*int32)(unsafe.Add(a, uint32(cu)+44))
		cw = m.T0[cv].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		O = cw
		goto z
	}
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[90])))
	cz = m.Env.PyObject_Format(m, j, cy)
	a = m.M
	O = cz
	goto z
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	A = a3
	goto H
}
func Fn9357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bk, b, bl, D, E, N, F, bm, bn, k, t, bo, bp, bq, u int32
	var O, c, br, P, bs, Q, bt, bu, v, bv, bw, bx, R, S, by, bz int32
	var T, U, bA, V, bB, W, bC, bD, bE, bF, X, Y, bG, G, bH, p int32
	var Z, aa, bI, bJ, bK, ab, h, bL, ac, bM, ad, bN, bO, i, w, ae int32
	var bP, bQ, H, I, af, ag, ah, ai, l, q, aj, ak, bR, al, x, am int32
	var an, ao, ap, aq, ar, as, bS, bT, bU, y, at, au, av, aw, bV, ax int32
	var bW, ay, bX, bY, n, az, aA, bZ, aB, b0, J, b1, r, aC, aD, b2 int32
	var b3, b4, aE, aF, aG, j, b5, aH, b6, aI, b7, b8, e, aJ, aK, b9 int32
	var aL, ca, aM, cb, cc, f, cd, ce, aN, aO, aP, cf, z, K, aQ, g int32
	var cg, aR, ch, ci, aS, cj, ck, cl, cm, aT, aU, A, aV, aW, aX, aY int32
	var aZ, a0, cn, a1, co, a2, cp, cq, cr, cs, a3, a4, a5, a6, B, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, d, bg, o, C, bh, bi, bj, s int32
	var ct int64
	_, _ = bq, bx
	L = 0
	bk = m.G0
	b = bk - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	bl = m.G1
	ct = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	if l3 == L {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 42114
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 122975
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, v+122397, b)
	a = m.M
b:
	bj = m.G1
	Fn8947(m, bj+42080, 661, bj+918)
	a = m.M
	s = 0
d:
	m.G0 = b + 64
	return s
l:
	U = 0
	if U <= T {
		goto J
	}
	d = 668
a:
	bg = m.G1
	Fn8947(m, bg+42080, d, bg+918)
	a = m.M
	o = U
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		s = o
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		s = o
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		s = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = o
	goto d
K:
	by = m.G30
	bz = m.Env.PyObject_SetAttr(m, c, P, by)
	a = m.M
	T = bz
	goto l
L:
	if k == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
f:
	br = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[99])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bs)+76))
	if Q == 0 {
		goto K
	}
	bt = m.G30
	bu = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, bt)
	a = m.M
	T = bu
	goto l
j:
	if l2 != 1 {
		goto I
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	c = u
	goto f
k:
	F = 0
	bm = m.G1
	bn = Fn9245(m, l3, l1+l2<<2, b+56, F, b+52, l2, D, bm+42114, F)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bn < F {
		goto L
	}
	if l2 != 0 {
		c = k
		goto f
	}
	if k != 0 {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 42114
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122975
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, t+122397, b+32)
	a = m.M
	goto b
H:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto k
J:
	bA = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[100])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if W == 0 {
		goto O
	}
	bC = m.G5
	bD = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, bC)
	a = m.M
	X = bD
P:
	if 0 <= X {
		goto Q
	}
	d = 669
	goto a
O:
	bE = m.G5
	bF = m.Env.PyObject_SetAttr(m, c, V, bE)
	a = m.M
	X = bF
	goto P
Q:
	Y = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[101])))
	G = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[102])))
	bH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bG, G, bH)
	a = m.M
	if p == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		h = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
	h = p
n:
	bL = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[103])))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ad == 0 {
		goto S
	}
	bN = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, h, ac)
	a = m.M
	i = bN
T:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto U
	}
	if 1073741823 < w {
		goto o
	}
	ae = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bQ = m.G43
	if bP == bQ {
		goto V
	}
	l = 0
	q = i
	aj = b + 60
	ak = -2147483647
W:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	al = 0
	x = Fn8957(m, q, aj, ak, al)
	a = m.M
	if l == al {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if x != 0 {
		goto X
	}
	d = 670
	goto a
R:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto q
	}
	bI = m.G11
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, aa, bJ)
	a = m.M
	if bK != 0 {
		goto Y
	}
	d = 670
	goto a
q:
	ab = Fn8967(m, G)
	a = m.M
	if ab != 0 {
		h = ab
		goto n
	}
	d = 670
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
S:
	bO = m.Env.PyObject_GetAttr(m, h, ac)
	a = m.M
	i = bO
	goto T
r:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	d = bf
	goto a
c:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if bb <= 1073741823 {
		goto Z
	}
	d = 674
	goto a
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto t
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	if a8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if e != 0 {
		goto c
	}
	d = 674
	goto a
u:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		o = a4
		goto m
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	o = a6
	goto m
h:
	b5 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[107])))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aI == 0 {
		goto aa
	}
	b7 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, j, aH)
	a = m.M
	e = b7
ab:
	if e == 0 {
		B = j
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	b9 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[105])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aM == 0 {
		goto ac
	}
	cb = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	f = cb
ad:
	if f == 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ce = m.G21
	if cd != ce {
		goto ae
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN <= 1073741823 {
		goto af
	}
	g = f
i:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cg)+64))
	if aR == 0 {
		goto ag
	}
	ch = m.G1
	ci = m.Env.Py_EnterRecursiveCall(m, ch+19140)
	a = m.M
	if ci != 0 {
		goto e
	}
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, e, g, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aS != 0 {
		A = aS
		goto w
	}
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj != 0 {
		goto e
	}
	ck = m.G1
	cl = m.G12
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	m.Env.PyErr_SetString(m, cm, ck+55227)
	a = m.M
	goto e
U:
	if w <= 1073741823 {
		goto ah
	}
	d = 670
	goto a
V:
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
ai:
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
aj:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto x
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	l = I
	q = H
	aj = b + 56
	ak = 2
	goto W
X:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto y
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
ak:
	bS = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, bU, b+56, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto z
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if y == 0 {
		d = 671
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	bV = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[105])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ay == 0 {
		goto al
	}
	bX = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	n = bX
am:
	if n != 0 {
		goto an
	}
	d = 673
	goto a
al:
	bY = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	n = bY
	goto am
an:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto B
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	bZ = m.G5
	if n == bZ {
		goto u
	}
	aB = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[101])))
	J = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[106])))
	b1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, b0, J, b1)
	a = m.M
	if r == 0 {
		goto ao
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		j = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aC + 1
	j = r
	goto h
ao:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto C
	}
	b2 = m.G11
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aD, b3)
	a = m.M
	if b4 != 0 {
		goto ap
	}
	d = 674
	goto a
C:
	aE = Fn8967(m, J)
	a = m.M
	if aE != 0 {
		j = aE
		goto h
	}
	d = 674
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ah:
	aF = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	aG = 670
	if aF == 0 {
		be = h
		bf = aG
		goto r
	}
	d = aG
	goto a
aa:
	b8 = m.Env.PyObject_GetAttr(m, j, aH)
	a = m.M
	e = b8
	goto ab
ac:
	cc = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	f = cc
	goto ad
D:
	if 1073741823 < K {
		g = z
		goto i
	}
	aQ = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		g = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = z
	goto i
ae:
	aP = m.Env.PySequence_Tuple(m, f)
	a = m.M
	if aP == 0 {
		B = f
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	z = aP
	K = cf
	goto D
af:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	z = f
	K = aO
	goto D
w:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto G
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	cn = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[105])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(co)+76))
	if a2 == 0 {
		goto aq
	}
	cp = m.G5
	cq = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, a1, cp)
	a = m.M
	a3 = cq
ar:
	if 0 <= a3 {
		goto u
	}
	d = 675
	goto a
ag:
	aT = 0
	aU = m.Env.PyObject_Call(m, e, g, aT)
	a = m.M
	if aU == aT {
		goto e
	}
	A = aU
	goto w
aq:
	cr = m.G5
	cs = m.Env.PyObject_SetAttr(m, c, a1, cr)
	a = m.M
	a3 = cs
	goto ar
Z:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	bd = 674
	if bc != 0 {
		d = bd
		goto a
	}
	be = e
	bf = bd
	goto r
}
func Fn10249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bC, b, bD, L, N, aa, bE, bF, n, B, bG, bH, bI, C, ab int32
	var e, bJ, ac, bK, ad, bL, D, bM, bN, bO, ae, af, bP, i, bQ, bR int32
	var bS, bT, ag, ah, ai, aj, ak, al, am, an, bU, ao, bV, ap, bW, bX int32
	var g, aq, bY, bZ, ar, as, at, au, O, E, b0, av, b1, F, P, G int32
	var H, aw, I, d, u, o, p, b2, b3, ax, b4, Q, ay, R, az, S int32
	var aA, T, aB, aC, b5, b6, b7, aD, aE, aF, aG, aH, aI, aJ, c, aK int32
	var aL, aM, aN, b8, b9, j, aO, aP, aQ, ca, cb, cc, cd, aR, aS, aT int32
	var aU, ce, aV, cf, aW, cg, ch, f, aX, ci, cj, aY, U, ck, aZ, a0 int32
	var cl, cm, cn, co, cp, cq, cr, cs, a1, a2, ct, h, a3, a4, cu, a5 int32
	var cv, a6, cw, cx, a7, a8, a9, ba, cy, cz, cA, bb, J, bc, bd, be int32
	var bf, cB, bg, cC, bh, cD, bi, cE, cF, bj, bk, bl, bm, v, w, r int32
	var x, bn, bo, y, z, q, l, bp, bq, br, bs, bt, V, W, bu, X int32
	var Y, s, t, bv, bw, k, K, bx, by, bz, A int32
	var cG, cH, cI, bA, bB int64
	var cJ float64
	_, _ = bI, bO
	Z = 0
	bC = m.G0
	b = bC - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	bD = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	if l3 == Z {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 5594
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 122975
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, D+122397, b)
	a = m.M
a:
	bz = m.G1
	Fn10022(m, bz+5570, 437, bz+1667)
	a = m.M
	A = 0
e:
	m.G0 = b + 64
	return A
o:
	if i != 0 {
		goto J
	}
	bt = 439
K:
	V = bt
	W = 0
p:
	bu = m.G1
	Fn10022(m, bu+5570, V, bu+1667)
	a = m.M
	X = W
	Y = 0
L:
	if X == 0 {
		k = Y
		goto b
	}
	s = X
	t = Y
h:
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bv {
		k = t
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bw
	if bw != 0 {
		k = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = t
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		A = k
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		A = k
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = by
	if by != 0 {
		A = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	A = k
	goto e
M:
	bP = m.Env.PyObject_GetAttr(m, e, ac)
	a = m.M
	i = bP
	goto o
N:
	if n == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
i:
	bJ = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[109])))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ad == 0 {
		goto M
	}
	bL = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, ac)
	a = m.M
	i = bL
	goto o
m:
	if l2 != 1 {
		goto I
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	e = C
	goto i
n:
	bE = m.G1
	bF = Fn10194(m, l3, l1+l2<<2, b+56, b+52, l2, L, bE+5594)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bF < 0 {
		goto N
	}
	if l2 != 0 {
		e = n
		goto i
	}
	if n != 0 {
		e = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 5594
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 122975
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, B+122397, b+32)
	a = m.M
	goto a
H:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto n
J:
	bQ = m.G31
	if i == bQ {
		goto q
	}
	bR = m.G30
	if i == bR {
		goto q
	}
	bS = m.G5
	if i != bS {
		goto Q
	}
q:
	bT = m.G31
	ai = base.B2i32(i == bT)
R:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if ai != 0 {
		goto S
	}
	al = m.G30
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		k = al
		goto b
	}
	an = m.G30
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	k = an
	goto b
c:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if l == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	V = y
	W = z
	goto p
f:
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if x == 0 {
		V = v
		W = w
		goto p
	}
	y = v
	z = w
	q = x
	l = 0
	goto c
u:
	v = bk
	w = bl
	r = bm
	x = 0
	goto f
Q:
	ag = 0
	ah = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if ag <= ah {
		ai = ah
		goto R
	}
	bk = 439
	bl = ag
	bm = i
	goto u
S:
	bU = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[109])))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if ap == 0 {
		goto T
	}
	bW = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	g = bW
U:
	if g != 0 {
		goto V
	}
	bt = 442
	goto K
T:
	bX = m.Env.PyObject_GetAttr(m, e, ao)
	a = m.M
	g = bX
	goto U
V:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = m.G20
	if aq == bY {
		goto W
	}
	bZ = m.G21
	if aq != bZ {
		goto X
	}
W:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if ar <= 1073741823 {
		goto Y
	}
	I = 0
	d = g
	u = 0
k:
	o = I
	p = 0
Z:
	if u != 0 {
		goto aa
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = m.G20
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b2 != b3 {
		goto ab
	}
	if ax <= o {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b4+o<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ay < 1073741824 {
		S = Q
		aA = ay
		goto v
	}
	T = Q
w:
	aJ = o + 1
	c = T
ac:
	if p == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
ad:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, b9, b+56, int32(-2147483647), aN)
	a = m.M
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
	aQ = 0
	if j != 0 {
		goto ae
	}
	y = 443
	z = c
	q = d
	l = aQ
	goto c
y:
	if 1073741823 < P {
		I = F
		d = G
		u = H
		goto k
	}
	aw = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		I = F
		d = G
		u = H
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	I = F
	d = G
	u = H
	goto k
X:
	au = 442
	O = 0
	E = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if E == O {
		bk = au
		bl = O
		bm = g
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	if av == 0 {
		v = au
		w = O
		r = g
		x = E
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	F = -1
	P = b1
	G = E
	H = av
	goto y
Y:
	as = ar + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	at = 0
	F = at
	P = as
	G = g
	H = at
	goto y
af:
	ce = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[111])))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aW == 0 {
		goto ag
	}
	cg = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, e, aV)
	a = m.M
	f = cg
ah:
	if f == 0 {
		bj = aQ
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = m.G36
	cj = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[112])))
	if aX != ci {
		goto ai
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if U&1 == 0 {
		goto aj
	}
	ck = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	h = ck
d:
	if h != 0 {
		goto ak
	}
	v = 444
	w = c
	r = f
	x = d
	goto f
g:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aF = m.G30
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		aI = aF
		goto al
	}
	aH = m.G30
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	aI = aH
al:
	X = p
	Y = aI
	goto L
aa:
	aB = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aB != 0 {
		aJ = o
		c = aB
		goto ac
	}
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto g
	}
	b5 = m.G22
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = Fn10056(m, aC, b6)
	a = m.M
	if b7 != 0 {
		goto am
	}
	y = 442
	z = p
	q = d
	l = 0
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + 1
	T = S
	goto w
ab:
	if ax <= o {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+16+o<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < az {
		T = R
		goto w
	}
	S = R
	aA = az
	goto v
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
ae:
	ca = m.G31
	if j == ca {
		goto B
	}
	cb = m.G30
	if j == cb {
		goto B
	}
	cc = m.G5
	if j != cc {
		goto an
	}
B:
	cd = m.G31
	aS = base.B2i32(j == cd)
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if aS != 0 {
		o = aJ
		p = c
		goto Z
	}
	goto af
an:
	aR = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aR {
		aS = aR
		goto ao
	}
	v = 443
	w = c
	r = j
	x = d
	goto f
ag:
	ch = m.Env.PyObject_GetAttr(m, e, aV)
	a = m.M
	f = ch
	goto ah
z:
	y = 444
	z = c
	q = d
	l = bj
	goto c
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aZ != 0 {
		goto aq
	}
	a2 = a1
ar:
	ct = m.Env.PyLong_FromLong(m, a2+-1)
	a = m.M
	h = ct
	goto d
ai:
	cq = m.G35
	if aX != cq {
		goto as
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cr = m.Env.PyFloat_FromDouble(m, base.F64_add(cJ, float64(-1)))
	a = m.M
	h = cr
	goto d
aj:
	aZ = U & 2
	a0 = int32(uint32(U) >> 3)
	if a0 == 1 {
		goto ap
	}
	if a0 != 2 {
		goto at
	}
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	bA = cH<<30 | cI
	if aZ != 0 {
		goto au
	}
	bB = bA
av:
	cl = m.Env.PyLong_FromLongLong(m, bB+-1)
	a = m.M
	h = cl
	goto d
at:
	cm = m.G36
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+48))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	cp = m.T0[co].(func(*base.Module, int32, int32) int32)(m, f, aY)
	a = m.M
	h = cp
	goto d
au:
	bB = 0 - bA
	goto av
as:
	cs = m.Env.PyNumber_InPlaceSubtract(m, f, aY)
	a = m.M
	h = cs
	goto d
aq:
	a2 = 0 - a1
	goto ar
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	cu = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[111])))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if a6 == 0 {
		goto aw
	}
	cw = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, e, a5, h)
	a = m.M
	a7 = cw
ax:
	if a7 < 0 {
		bj = h
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
ay:
	cy = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cy
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bb = 0
	J = m.Env.PyObject_VectorcallMethod(m, cA, b+56, int32(-2147483646), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if J != 0 {
		goto az
	}
	y = 445
	z = c
	q = d
	l = bb
	goto c
aw:
	cx = m.Env.PyObject_SetAttr(m, e, a5, h)
	a = m.M
	a7 = cx
	goto ax
az:
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	cB = m.G31
	bg = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < bg {
		goto aA
	}
	cC = m.G31
	*(*int32)(unsafe.Add(a, uint32(cC))) = bg + 1
aA:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	cD = m.G31
	if 1073741823 < bh {
		s = c
		t = cD
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	cE = m.G31
	if bi != 0 {
		s = c
		t = cE
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cF = m.G31
	s = c
	t = cF
	goto h
}
func Fn10957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, s, bA, K, L, ah, N, ai, O, aj, P, ak, Q, al, R int32
	var am, bB, bC, an, bD, ao, bE, ap, j, aq, bF, ar, bG, as, k, at int32
	var bH, au, bI, av, l, bJ, S, bK, T, bL, e, t, aw, ax, u, ay int32
	var az, aA, v, aB, U, V, W, X, aC, Y, aD, Z, aE, bM, aF, bN int32
	var aG, aa, bO, aH, bP, aI, ab, bQ, aJ, bR, aK, n, bS, aL, aM, bT int32
	var bU, bV, f, g, h, aN, d, aO, bW, bX, bY, w, aP, aQ, aR, aS int32
	var aT, bZ, ac, b0, o, aU, aV, b1, b2, b3, aW, c, b4, b5, ad, ae int32
	var aX, aY, aZ, a0, p, i, a1, a2, a3, a4, a5, a6, a7, a8, a9, q int32
	var x, ba, bb, y, bc, bd, z, be, bf, A, bg, bh, B, bi, bj, C int32
	var bk, bl, af, D, b6, b7, b8, E, bm, bn, F, bo, bp, G, bq, br int32
	var H, bs, bt, I, bu, bv, J, bw, bx, by, r int32
	var ag, b9, ca, cb int64
	_, _, _ = bS, bV, b8
	bz = m.G0
	b = bz - 128
	m.G0 = b
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	s = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	b9 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	if l3 == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto d
	}
	if K == 0 {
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
		goto w
	case 6:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 8058
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30144
	bS = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto I
	}
	aL = n + 6181
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 3 {
		goto K
	}
	aM = 6
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, n+122397, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	by = m.G1
	Fn10781(m, by+7953, 94, by+884)
	a = m.M
	r = 0
c:
	m.G0 = b + 128
	return r
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if E == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 8058
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30144
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, D+122397, b+32)
	a = m.M
	goto d
a:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
M:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	w = m.Env.PyObject_VectorcallMethod(m, bY, b+96, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if w != 0 {
		goto N
	}
	a8 = 96
O:
	a9 = m.G1
	Fn10781(m, a9+7953, a8, a9+884)
	a = m.M
	q = 0
P:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		r = q
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		r = q
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = q
	goto c
q:
	e = 0
	switch l2 + -3 {
	case 0:
		U = e
		V = e
		W = e
		goto y
	case 1:
		az = e
		aA = e
		goto z
	case 2:
		ax = e
		goto A
	case 3:
		goto Q
	default:
		goto H
	}
r:
	bB = m.G1
	bC = Fn10947(m, l3, l1+l2<<2, b+96, b+64, l2, K, bB+8058)
	a = m.M
	if bC < 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an != 0 {
		j = an
		goto R
	}
	bD = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ao {
		goto S
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ao + 1
S:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	j = ap
R:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq != 0 {
		k = aq
		goto T
	}
	bF = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ar {
		goto U
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = ar + 1
U:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	k = as
T:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if at != 0 {
		l = at
		goto V
	}
	bH = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < au {
		goto W
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = au + 1
W:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	l = av
V:
	if 2 < uint32(l2) {
		f = k
		g = j
		h = l
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bJ != 0 {
		goto X
	}
	af = l2
	goto j
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	goto r
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	goto t
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto u
w:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	goto v
G:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto w
X:
	S = l2 + 1
	if S == 3 {
		f = k
		g = j
		h = l
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+64+S<<2)))
	if bK == 0 {
		af = S
		goto j
	}
	T = l2 + 2
	if T == 3 {
		f = k
		g = j
		h = l
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+64+T<<2)))
	if bL == 0 {
		af = T
		goto j
	}
	f = k
	g = j
	h = l
	goto a
y:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aC + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	if V != 0 {
		aa = V
		goto ah
	}
	bM = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aF {
		goto ai
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = aF + 1
ai:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	aa = aG
ah:
	if U != 0 {
		ab = U
		goto aj
	}
	bO = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aH {
		goto ak
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aH + 1
ak:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	ab = aI
aj:
	if W != 0 {
		f = ab
		g = aa
		h = W
		goto a
	}
	bQ = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aJ {
		goto al
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aJ + 1
al:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	f = ab
	g = aa
	h = aK
	goto a
z:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	U = aA
	V = v
	W = az
	goto y
A:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ay + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	az = ax
	aA = u
	goto z
Q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aw + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	ax = t
	goto A
I:
	aL = n + 7131
	goto J
K:
	aM = 3
	goto L
N:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	aT = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[119])))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[120])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, ac, b0)
	a = m.M
	if o == 0 {
		goto ap
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		c = o
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aU + 1
	c = o
C:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G43
	if b4 == b5 {
		goto aq
	}
	p = c
	i = 0
	a1 = b + 96 | 4
	a2 = -2147483642
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	a3 = Fn10786(m, p, a1, a2)
	a = m.M
	if i == 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if a3 != 0 {
		q = a3
		goto P
	}
E:
	a8 = 97
	goto O
ap:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto as
	}
	b1 = m.G11
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aV, b2)
	a = m.M
	if b3 == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aW = Fn10802(m, ac)
	a = m.M
	if aW == 0 {
		goto E
	}
	c = aW
	goto C
aq:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aX + 1
at:
	aY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aY + 1
au:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	p = ad
	i = ae
	a1 = b + 96
	a2 = 7
	goto ar
}
func Fn11041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, bk, b, bl, C, D, L, bm, bn, n, t, bo, bp, bq, u, N int32
	var c, br, O, bs, P, bt, v, bu, bv, bw, Q, R, bx, e, S, by int32
	var bz, bA, bB, T, U, V, W, bC, X, bD, Y, bE, bF, f, bG, bH int32
	var bI, bJ, Z, aa, ab, ac, bK, ad, bL, ae, bM, bN, bO, bP, af, ag int32
	var bQ, ah, bR, ai, bS, bT, h, bU, aj, bV, ak, bW, bX, o, bY, bZ int32
	var w, al, am, an, ao, ap, aq, ar, as, b0, at, b1, au, b2, b3, g int32
	var av, aw, ax, b4, b5, i, ay, E, az, aA, aB, b6, b7, b8, b9, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, ca, F, cb, q, aN, aO int32
	var cc, cd, ce, aP, j, cf, aQ, cg, aR, ch, ci, k, x, aS, cj, ck int32
	var G, H, aT, aU, aV, aW, r, p, aX, aY, cl, cm, y, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, z, A, bb, bc, I, J, d int32
	var bd, be, bf, bg, l, B, bh, bi, bj, s int32
	var cn int64
	_, _ = bq, bw
	K = 0
	bk = m.G0
	b = bk - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	bl = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	if l3 == K {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 64276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 122975
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, v+122397, b)
	a = m.M
b:
	bj = m.G1
	Fn10781(m, bj+64073, 859, bj+884)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
l:
	S = 860
	if e == 0 {
		d = S
		goto a
	}
	by = m.G31
	if e == by {
		goto m
	}
	bz = m.G30
	if e == bz {
		goto m
	}
	bA = m.G5
	if e != bA {
		goto J
	}
m:
	bB = m.G31
	U = base.B2i32(e == bB)
K:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if U != 0 {
		goto o
	}
	bC = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[123])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if Y == 0 {
		goto L
	}
	bE = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	f = bE
M:
	if f == 0 {
		d = S
		goto a
	}
	bG = m.G31
	if f == bG {
		goto p
	}
	bH = m.G30
	if f == bH {
		goto p
	}
	bI = m.G5
	if f != bI {
		goto N
	}
p:
	bJ = m.G31
	aa = base.B2i32(f == bJ)
O:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if aa == 0 {
		goto o
	}
	bK = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[123])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bL)+76))
	if ae == 0 {
		goto P
	}
	bM = m.G30
	bN = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, bM)
	a = m.M
	af = bN
Q:
	if 0 <= af {
		goto R
	}
	d = 862
a:
	bd = m.G1
	Fn10781(m, bd+64073, d, bd+884)
	a = m.M
	l = 0
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		s = l
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		s = l
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		s = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = l
	goto c
S:
	bx = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	e = bx
	goto l
T:
	if n == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
f:
	br = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[122])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if P == 0 {
		goto S
	}
	bt = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	e = bt
	goto l
j:
	if l2 != 1 {
		goto I
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	c = u
	goto f
k:
	bm = m.G1
	bn = Fn10947(m, l3, l1+l2<<2, b+64, b+60, l2, C, bm+64276)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bn < 0 {
		goto T
	}
	if l2 != 0 {
		c = n
		goto f
	}
	if n != 0 {
		c = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 64276
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122975
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, t+122397, b+32)
	a = m.M
	goto b
H:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < L {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = L + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto k
o:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
		l = be
		goto d
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	l = bg
	goto d
g:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = J
	goto a
r:
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		d = A
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		d = A
		goto a
	}
	I = z
	J = A
	goto g
s:
	z = ba
	A = 860
	goto r
J:
	T = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if T < 0 {
		ba = e
		goto s
	}
	U = T
	goto K
L:
	bF = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	f = bF
	goto M
N:
	Z = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if Z < 0 {
		ba = f
		goto s
	}
	aa = Z
	goto O
P:
	bO = m.G30
	bP = m.Env.PyObject_SetAttr(m, c, ad, bO)
	a = m.M
	af = bP
	goto Q
R:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
W:
	bQ = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[124])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ai == 0 {
		goto X
	}
	bS = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	h = bS
Y:
	if h == 0 {
		goto t
	}
	bU = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[125])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if ak == 0 {
		goto Z
	}
	bW = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	o = bW
aa:
	if o == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483645), int32(0))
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
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if w != 0 {
		goto ab
	}
	d = 863
	goto a
X:
	bT = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	h = bT
	goto Y
x:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if aJ == 0 {
		goto e
	}
	aM = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[119])))
	F = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[127])))
	cb = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, ca, F, cb)
	a = m.M
	if q == 0 {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		j = q
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aN + 1
	j = q
z:
	cf = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[128])))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aR == 0 {
		goto ad
	}
	ch = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, j, aQ)
	a = m.M
	k = ch
ae:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto af
	}
	if 1073741823 < x {
		goto A
	}
	aS = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ck = m.G43
	if cj == ck {
		goto ag
	}
	r = k
	p = 0
	aX = b + 68
	aY = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	y = Fn10786(m, r, aX, aY)
	a = m.M
	if p == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if y != 0 {
		goto ai
	}
	d = 865
	goto a
t:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto C
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aF = 863
	if h == 0 {
		d = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		d = aF
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	aI = 863
	if aH == 0 {
		I = h
		J = aI
		goto g
	}
	d = aI
	goto a
Z:
	bX = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	o = bX
	goto aa
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto D
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	b0 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[130])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if au == 0 {
		goto aj
	}
	b2 = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	g = b2
ak:
	av = 864
	if g == 0 {
		d = av
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
al:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	i = m.Env.PyObject_VectorcallMethod(m, b5, b+64, int32(-2147483647), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto i
	}
	E = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		aA = E
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto i
	}
	aA = az
am:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if i == 0 {
		d = av
		goto a
	}
	b6 = m.G31
	if i == b6 {
		goto E
	}
	b7 = m.G30
	if i == b7 {
		goto E
	}
	b8 = m.G5
	if i != b8 {
		goto an
	}
E:
	b9 = m.G31
	aJ = base.B2i32(i == b9)
	goto x
aj:
	b3 = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	g = b3
	goto ak
an:
	aC = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aC {
		aJ = aC
		goto x
	}
	z = i
	A = 864
	goto r
af:
	if x <= 1073741823 {
		goto ao
	}
	d = 865
	goto a
e:
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		l = a5
		goto d
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	l = a7
	goto d
ac:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto F
	}
	cc = m.G11
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aO, cd)
	a = m.M
	if ce != 0 {
		goto ap
	}
	d = 865
	goto a
F:
	aP = Fn10802(m, F)
	a = m.M
	if aP != 0 {
		j = aP
		goto z
	}
	d = 865
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ad:
	ci = m.Env.PyObject_GetAttr(m, j, aQ)
	a = m.M
	k = ci
	goto ae
ag:
	G = *(*int32)(unsafe.Add(a, uint32(k)+8))
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aT + 1
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aU + 1
ar:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	r = G
	p = H
	aX = b + 64
	aY = 3
	goto ah
ai:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
ao:
	a8 = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	a9 = 865
	if a8 != 0 {
		d = a9
		goto a
	}
	I = j
	J = a9
	goto g
}
func Fn11048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, bF, b, ag, ah, o, ai, R, S, aj, T, ak, U, al, am, an int32
	var bG, bH, ao, ap, V, W, bI, X, Y, u, v, bJ, bK, bL, bM, aq int32
	var Z, ar, aa, as, ab, at, H, bN, bO, bP, d, au, ac, ad, av, bQ int32
	var bR, g, aw, ax, bS, bT, bU, bV, ay, az, aA, aB, aC, aD, aE, bW int32
	var aF, bX, aG, bY, bZ, i, b0, aH, b1, aI, b2, b3, c, aJ, aK, p int32
	var aL, aM, aN, e, aO, aP, aQ, f, b4, aR, b5, aS, b6, b7, q, w int32
	var b8, b9, ca, aT, aU, cb, aV, ae, cc, cd, aW, ce, cf, cg, ch, aX int32
	var I, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, h, j, k, l, n, be, bf, B, C, D, E, bg, bh, r, s int32
	var t, bi, bj, bk, bl, x, bm, af, bn, y, z, bo, bp, A, J, bq int32
	var br, K, bs, bt, bu, bv, F, L, ci, cj, ck, N, bw, bx, O, by int32
	var bz, P, bA, bB, bC, bD, bE, G int32
	var cl, cm int64
	_, _ = bP, ck
	Q = 0
	bF = m.G0
	b = bF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ag = 3
	if ag < l2 {
		goto G
	}
	ah = ag
H:
	o = m.Env.PyTuple_FromArray(m, l1+12, ah+-3)
	a = m.M
	if o == 0 {
		G = Q
		goto c
	}
	ai = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	if l3 == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto q
	}
	if R == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
K:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
I:
	am = 3
	if l2 < am {
		goto O
	}
	an = am
P:
	bG = m.G1
	bH = Fn10947(m, l3, l1+l2<<2, b+64, b+80, an, R, bG+41317)
	a = m.M
	if bH < 0 {
		goto q
	}
	if 2 < l2 {
		goto d
	}
	ao = 3
	ap = l2 & ao
	if ap == ao {
		Y = l2
		goto Q
	}
	V = b + 80 + l2<<2
	W = 0
R:
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	if bI == 0 {
		goto S
	}
	X = W + 1
	if ap^X != 3 {
		V = V + 4
		W = X
		goto R
	}
	Y = l2 + X
Q:
	if uint32(l2) < 3 {
		goto d
	}
	u = Y
	v = b + 80 + Y<<2
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if bJ == 0 {
		F = u
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bK != 0 {
		goto U
	}
	F = u + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 41317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 30144
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, L+122397, b+32)
	a = m.M
q:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bD
	if bD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	bE = m.G1
	Fn10781(m, bE+41161, 928, bE+884)
	a = m.M
	G = Q
c:
	m.G0 = b + 96
	return G
G:
	ah = l2
	goto H
V:
	F = u + 2
	goto e
W:
	F = u + 3
	goto e
S:
	F = l2 + W
	goto e
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = au + 1
X:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	g = m.Env.PyObject_VectorcallMethod(m, bR, b+64, int32(-2147483647), av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if g != 0 {
		goto Y
	}
	x = 929
b:
	bm = m.G1
	Fn10781(m, bm+41161, x, bm+884)
	a = m.M
	af = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bn == af {
		A = af
		goto j
	}
	y = bn
	z = af
k:
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		A = z
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		A = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	A = z
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= bu {
		G = A
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		G = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	G = A
	goto c
p:
	if l2 < 3 {
		goto Z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ar {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ar + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	goto d
O:
	an = l2
	goto P
U:
	bL = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if bL == 0 {
		goto V
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if bM == 0 {
		goto W
	}
	aq = u + 4
	if aq != 3 {
		u = aq
		v = v + 16
		goto T
	}
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 41317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 30144
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, H+122397, b)
	a = m.M
	goto f
Y:
	bS = m.G31
	if g == bS {
		goto t
	}
	bT = m.G30
	if g == bT {
		goto t
	}
	bU = m.G5
	if g != bU {
		goto ad
	}
t:
	bV = m.G31
	aA = base.B2i32(g == bV)
ae:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if aA != 0 {
		goto af
	}
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE < 1073741824 {
		a8 = aE
		goto v
	}
	y = d
	z = aD
	goto k
g:
	if s == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if r == 0 {
		x = t
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		x = t
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		x = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	x = t
	goto b
o:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		r = B
		s = D
		t = E
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		r = B
		s = D
		t = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = B
	s = D
	t = E
	goto g
a:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if k == 0 {
		r = j
		s = l
		t = n
		goto g
	}
	B = j
	C = k
	D = l
	E = n
	goto o
x:
	bd = 0
	h = ba
	j = bb
	k = bd
	l = bd
	n = bc
	goto a
ad:
	ay = 0
	az = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ay <= az {
		aA = az
		goto ae
	}
	ba = g
	bb = ay
	bc = 929
	goto x
v:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	y = d
	z = a9
	goto k
af:
	bW = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[130])))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aG == 0 {
		goto ag
	}
	bY = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	i = bY
ah:
	if i != 0 {
		goto ai
	}
	x = 931
	goto b
ag:
	bZ = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	i = bZ
	goto ah
ai:
	b0 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[126])))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aI == 0 {
		goto aj
	}
	b2 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, i, aH)
	a = m.M
	c = b2
ak:
	if c != 0 {
		goto al
	}
	ba = i
	bb = 0
	bc = 931
	goto x
aj:
	b3 = m.Env.PyObject_GetAttr(m, i, aH)
	a = m.M
	c = b3
	goto ak
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p == 0 {
		aL = 0
		B = aL
		C = c
		D = aL
		E = 931
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM + 1
am:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ad
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ac
	e = m.Env.PyNumber_Add(m, p, o)
	a = m.M
	if e == 0 {
		aO = 0
		h = p
		j = aO
		k = c
		l = aO
		n = 931
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		B = 0
		C = c
		D = e
		E = 931
		goto o
	}
	b4 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[135])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aS == 0 {
		goto ao
	}
	b6 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, d, aR)
	a = m.M
	q = b6
ap:
	w = 931
	if q != 0 {
		goto aq
	}
	h = f
	j = 0
	k = c
	l = e
	n = w
	goto a
ao:
	b7 = m.Env.PyObject_GetAttr(m, d, aR)
	a = m.M
	q = b7
	goto ap
aq:
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[136])))
	ca = m.Env.PyDict_SetItem(m, f, b9, q)
	a = m.M
	if ca < 0 {
		h = f
		j = q
		k = c
		l = e
		n = w
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cb)+64))
	if aV == 0 {
		goto ar
	}
	ae = 0
	cc = m.G1
	cd = m.Env.Py_EnterRecursiveCall(m, cc+19140)
	a = m.M
	if cd != 0 {
		h = f
		j = ae
		k = c
		l = e
		n = w
		goto a
	}
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, e, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aW != 0 {
		I = aW
		goto B
	}
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce != 0 {
		h = f
		j = ae
		k = c
		l = e
		n = w
		goto a
	}
	cf = m.G1
	cg = m.G12
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.Env.PyErr_SetString(m, ch, cf+55227)
	a = m.M
	h = f
	j = ae
	k = c
	l = e
	n = w
	goto a
B:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741824 <= a7 {
		y = d
		z = a6
		goto k
	}
	a8 = a7
	goto v
ar:
	aX = m.Env.PyObject_Call(m, c, e, f)
	a = m.M
	if aX != 0 {
		I = aX
		goto B
	}
	h = f
	j = 0
	k = c
	l = e
	n = w
	goto a
}
func Fn11311(m *base.Module) int32 {
	a := m.M
	var ak, b, E, c, r, al, am, an, ao, ap, F, j, aq, ar, as, at int32
	var au, av, aw, ax, G, s, ay, az, aA, aB, aC, H, f, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, I, g, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, J, e, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, K, L, A, ba, bb, bc, bd, N, d, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, O, P, B, bt, bu, bv int32
	var bw, Q, n, bx, by, bz, bA, bB, bC, bD, R, o, bE, bF, bG, bH int32
	var bI, bJ, S, h, bK, bL, bM, bN, bO, bP, bQ, bR, bS, T, k, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, U, i, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, V, t, ca, cb, cc, cd, ce, W, u, cf, cg, ch, ci, cj int32
	var X, p, ck, cl, cm, cn, co, cp, Y, l, cq, cr, cs, ct, cu, cv int32
	var cw, cx, Z, v, cy, cz, cA, cB, cC, aa, w, cD, cE, cF, cG, cH int32
	var ab, q, cI, cJ, cK, cL, cM, cN, ac, x, cO, cP, cQ, cR, cS, ad int32
	var y, cT, cU, cV, cW, cX, ae, af, ag, C, ah, D, ai, aj, z int32
	ak = m.G0
	b = ak - 144
	m.G0 = b
	E = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		z = E
		goto b
	}
	r = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	an = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[139])))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[140])))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[141])))
	F = Fn11334(m, b+92, b+96, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[142]))) = F
	if F == 0 {
		goto a
	}
	j = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	G = Fn11334(m, b+88, b+96, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148]))) = G
	if G == 0 {
		goto a
	}
	s = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[139])))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	H = Fn11334(m, b+84, b+96, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151]))) = H
	if H == 0 {
		goto a
	}
	f = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	I = Fn11334(m, b+80, b+96, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159]))) = I
	if I == 0 {
		goto a
	}
	g = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	J = Fn11334(m, b+76, b+96, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166]))) = J
	if J == 0 {
		goto a
	}
	e = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	K = Fn11334(m, b+72, b+96, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176]))) = K
	if K == 0 {
		goto a
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	A = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[139])))
	bc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[178])))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[179])))
	N = Fn11334(m, b+68, b+96, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[180]))) = N
	if N == L {
		goto a
	}
	d = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	O = Fn11334(m, b+64, b+96, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186]))) = O
	if O == 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	B = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[139])))
	bv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[178])))
	bw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[179])))
	Q = Fn11334(m, b+60, b+96, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[188]))) = Q
	if Q == P {
		goto a
	}
	n = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139])))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[190])))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[191])))
	R = Fn11334(m, b+56, b+96, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[192]))) = R
	if R == 0 {
		goto a
	}
	o = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195])))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[196])))
	S = Fn11334(m, b+52, b+96, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197]))) = S
	if S == 0 {
		goto a
	}
	h = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	T = Fn11334(m, b+48, b+96, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204]))) = T
	if T == 0 {
		goto a
	}
	k = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	U = Fn11334(m, b+44, b+96, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[210]))) = U
	if U == 0 {
		goto a
	}
	i = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214])))
	V = Fn11334(m, b+40, b+96, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215]))) = V
	if V == 0 {
		goto a
	}
	t = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[139])))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[217])))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[218])))
	W = Fn11334(m, b+36, b+96, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[219]))) = W
	if W == 0 {
		goto a
	}
	u = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139])))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[221])))
	cj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[222])))
	X = Fn11334(m, b+32, b+96, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[223]))) = X
	if X == 0 {
		goto a
	}
	p = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	co = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[225])))
	cp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[226])))
	Y = Fn11334(m, b+28, b+96, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[227]))) = Y
	if Y == 0 {
		goto a
	}
	l = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139])))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[190])))
	cx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[229])))
	Z = Fn11334(m, b+24, b+96, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[230]))) = Z
	if Z == 0 {
		goto a
	}
	v = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139])))
	cB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[195])))
	cC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[232])))
	aa = Fn11334(m, b+20, b+96, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[233]))) = aa
	if aa == 0 {
		goto a
	}
	w = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[139])))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[235])))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[236])))
	ab = Fn11334(m, b+16, b+96, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[237]))) = ab
	if ab == 0 {
		goto a
	}
	q = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[139])))
	cM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[240])))
	cN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[241])))
	ac = Fn11334(m, b+12, b+96, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[242]))) = ac
	if ac == 0 {
		goto a
	}
	x = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[139])))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[244])))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[245])))
	ad = Fn11334(m, b+8, b+96, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[246]))) = ad
	if ad == 0 {
		goto a
	}
	y = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[139])))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[248])))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[249])))
	ae = Fn11334(m, b+4, b+96, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[250]))) = ae
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		z = 0
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	C = 0
	if ag == C {
		aj = C
		goto c
	}
	z = C
b:
	m.G0 = b + 144
	return z
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = aj
	goto b
a:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		z = E
		goto b
	}
	D = -1
	ai = ah + D
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		z = D
		goto b
	}
	aj = D
	goto c
}
func Fn11477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, E, bo, u, U, F, V, G, W, H, X, I, Y, J, bp int32
	var bq, K, Z, L, aa, N, ab, O, ac, v, br, bs, bt, P, bu, bv int32
	var ad, ae, Q, af, R, bw, ag, ah, S, l, n, bx, by, bz, bA, ai int32
	var aj, bB, ak, al, d, f, c, bC, am, bD, bE, an, T, bF, ao, bG int32
	var ap, bH, bI, aq, bJ, ar, bK, as, bL, bM, at, bN, au, bO, av, bP int32
	var bQ, g, bR, aw, bS, ax, bT, bU, ay, az, aA, bV, aB, bW, aC, bX int32
	var bY, h, bZ, aD, b0, aE, b1, b2, aF, aG, aH, b3, aI, b4, aJ, b5 int32
	var b6, i, b7, aK, b8, aL, b9, ca, aM, aN, aO, aP, aQ, cb, cc, j int32
	var aR, aS, cd, aT, ce, aU, cf, cg, aV, aW, aX, aY, aZ, a0, o, p int32
	var a1, a2, e, a3, a4, q, r, a5, a6, k, w, a7, a8, x, a9, ba int32
	var y, bb, bc, s, z, ch, ci, cj, A, bd, be, B, bf, bg, C, bh int32
	var bi, D, bj, bk, bl, t int32
	var bm, ck, cl int64
	_, _ = bt, cj
	bn = m.G0
	b = bn - 112
	m.G0 = b
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	E = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
	ck = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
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
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30144
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, v+122397, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	bl = m.G1
	Fn11333(m, bl+99192, 119, bl+1070)
	a = m.M
	t = 0
e:
	m.G0 = b + 112
	return t
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30144
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, z+122397, b+32)
	a = m.M
	goto c
B:
	s = n + 2
	goto b
C:
	s = n + 3
	goto b
f:
	bB = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[254])))
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	if am == 0 {
		goto D
	}
	bD = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, ak, f)
	a = m.M
	an = bD
E:
	T = 0
	if T <= an {
		goto F
	}
	e = 120
a:
	a3 = m.G1
	Fn11333(m, a3+99192, e, a3+1070)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a4 == 0 {
		k = T
		goto j
	}
	q = a4
	r = T
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		k = r
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = r
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		t = k
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		t = k
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		t = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = k
	goto e
s:
	ad = 0
	ae = (ad - l2) & 3
	if ae == ad {
		S = l2
		goto G
	}
	Q = b + 96 + l2<<2
	af = ae
	R = l2
H:
	bw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bw == 0 {
		s = R
		goto b
	}
	ag = R + 1
	ah = af + -1
	if ah != 0 {
		Q = Q + 4
		af = ah
		R = ag
		goto H
	}
	S = ag
G:
	if uint32(l2+-1) < 3 {
		goto f
	}
	l = b + 96 + S<<2
	n = S
I:
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if bx == 0 {
		s = n
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if by != 0 {
		goto J
	}
	s = n + 1
	goto b
y:
	P = 0
	bu = m.G1
	bv = Fn11460(m, l3, U, b+64, P, b+96, l2, u, bu+102489, P)
	a = m.M
	if bv < P {
		goto c
	}
	goto s
n:
	if l2 != 4 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto f
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = 0
	bp = m.G1
	bq = Fn11460(m, l3, U, b+64, J, b+96, l2, u, bp+102489, J)
	a = m.M
	if bq < J {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto s
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto p
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto q
J:
	bz = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bz == 0 {
		goto B
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bA == 0 {
		goto C
	}
	ai = 4
	aj = n + ai
	if aj != ai {
		l = l + 16
		n = aj
		goto I
	}
	goto f
D:
	bE = m.Env.PyObject_SetAttr(m, c, ak, f)
	a = m.M
	an = bE
	goto E
F:
	bF = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[255])))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bG)+76))
	if ap == 0 {
		goto S
	}
	bH = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, d)
	a = m.M
	aq = bH
T:
	if 0 <= aq {
		goto U
	}
	e = 121
	goto a
S:
	bI = m.Env.PyObject_SetAttr(m, c, ao, d)
	a = m.M
	aq = bI
	goto T
U:
	bJ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[256])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bK)+76))
	if as == 0 {
		goto V
	}
	bL = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, al)
	a = m.M
	at = bL
W:
	if 0 <= at {
		goto X
	}
	e = 122
	goto a
V:
	bM = m.Env.PyObject_SetAttr(m, c, ar, al)
	a = m.M
	at = bM
	goto W
X:
	bN = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[160])))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if av == 0 {
		goto Y
	}
	bP = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	g = bP
Z:
	if g != 0 {
		goto aa
	}
	e = 123
	goto a
Y:
	bQ = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	g = bQ
	goto Z
aa:
	bR = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[160])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bS)+76))
	if ax == 0 {
		goto ab
	}
	bT = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, aw, g)
	a = m.M
	ay = bT
ac:
	if 0 <= ay {
		goto ad
	}
	o = 123
	p = g
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		e = o
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		e = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = o
	goto a
ab:
	bU = m.Env.PyObject_SetAttr(m, c, aw, g)
	a = m.M
	ay = bU
	goto ac
ad:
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
	bV = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[161])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aC == 0 {
		goto ae
	}
	bX = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, aB)
	a = m.M
	h = bX
af:
	if h != 0 {
		goto ag
	}
	e = 124
	goto a
ae:
	bY = m.Env.PyObject_GetAttr(m, d, aB)
	a = m.M
	h = bY
	goto af
ag:
	bZ = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[161])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if aE == 0 {
		goto ah
	}
	b1 = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, h)
	a = m.M
	aF = b1
ai:
	if 0 <= aF {
		goto aj
	}
	o = 124
	p = h
	goto m
ah:
	b2 = m.Env.PyObject_SetAttr(m, c, aD, h)
	a = m.M
	aF = b2
	goto ai
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	b3 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[162])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aJ == 0 {
		goto ak
	}
	b5 = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, d, aI)
	a = m.M
	i = b5
al:
	if i != 0 {
		goto am
	}
	e = 125
	goto a
ak:
	b6 = m.Env.PyObject_GetAttr(m, d, aI)
	a = m.M
	i = b6
	goto al
am:
	b7 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[162])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b8)+76))
	if aL == 0 {
		goto an
	}
	b9 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, i)
	a = m.M
	aM = b9
ao:
	if 0 <= aM {
		goto ap
	}
	o = 125
	p = i
	goto m
an:
	ca = m.Env.PyObject_SetAttr(m, c, aK, i)
	a = m.M
	aM = ca
	goto ao
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aP + 1
aq:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	j = m.Env.PyObject_VectorcallMethod(m, cc, b+64, int32(-2147483647), aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if j == 0 {
		e = 126
		goto a
	}
	cd = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[258])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ce)+76))
	if aU == 0 {
		goto ar
	}
	cf = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, j)
	a = m.M
	aV = cf
as:
	if 0 <= aV {
		goto at
	}
	o = 126
	p = j
	goto m
ar:
	cg = m.Env.PyObject_SetAttr(m, c, aT, j)
	a = m.M
	aV = cg
	goto as
at:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		q = c
		r = aY
		goto r
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	q = c
	r = a0
	goto r
}
func Fn13341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bp, b, Y, s, Z, G, aa, H, ab, I, ac, bq, ad, br, J int32
	var ae, K, af, L, ag, t, bs, bt, bu, bv, ah, bw, ai, aj, N, O int32
	var bx, P, Q, j, k, by, bz, bA, bB, ak, bC, al, am, an, e, bD int32
	var ao, bE, bF, ap, aq, bG, ar, bH, as, bI, bJ, at, au, bK, R, bL int32
	var o, av, aw, bM, bN, bO, ax, f, bP, ay, bQ, az, bR, bS, g, u int32
	var aA, bT, bU, S, T, aB, aC, aD, aE, l, p, aF, aG, aH, h, aI int32
	var aJ, aK, aL, v, bV, aM, bW, aN, bX, bY, aO, w, aP, i, bZ, b0 int32
	var b1, aQ, aR, aS, x, U, b2, b3, b4, aT, aU, b5, b6, d, aV, aW int32
	var aX, aY, aZ, b7, b8, y, a0, V, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, W, ba, c, bb, n, z, bc, bd, A, be, bf, B, bg, bh, q int32
	var C, b9, ca, cb, D, bi, bj, E, bk, bl, F, bm, bn, bo, r int32
	var cc, cd int64
	_, _ = bu, cb
	X = 0
	bp = m.G0
	b = bp - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	if l3 == X {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30144
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, t+122397, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	bo = m.G1
	Fn13203(m, bo+99931, 108, bo+2479)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30144
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, C+122397, b+32)
	a = m.M
	goto c
D:
	q = k + 2
	goto b
E:
	q = k + 3
	goto b
F:
	q = l2 + O
	goto b
f:
	bC = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[261])))
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+76))
	if ao == 0 {
		goto G
	}
	bE = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, e, al, an)
	a = m.M
	ap = bE
H:
	aq = 0
	if aq <= ap {
		goto I
	}
	c = 109
a:
	bb = m.G1
	Fn13203(m, bb+99931, c, bb+2479)
	a = m.M
	n = aq
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		r = n
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		r = n
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		r = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	r = n
	goto e
q:
	ai = 3
	aj = l2 & ai
	if aj == ai {
		Q = l2
		goto J
	}
	N = b + 80 + l2<<2
	O = 0
K:
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if bx == 0 {
		goto F
	}
	P = O + 1
	if aj^P != 3 {
		N = N + 4
		O = P
		goto K
	}
	Q = l2 + P
J:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + Q<<2
	k = Q
L:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if by == 0 {
		q = k
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bz != 0 {
		goto M
	}
	q = k + 1
	goto b
A:
	bv = m.G1
	ah = 0
	bw = Fn13324(m, l3, Z, b+64, b+80, l2, s, bv+102489, ah)
	a = m.M
	if bw < ah {
		goto c
	}
	goto q
m:
	if l2 != 3 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto f
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	bq = m.G1
	ad = 0
	br = Fn13324(m, l3, Z, b+64, b+80, l2, s, bq+102489, ad)
	a = m.M
	if br < ad {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto q
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto n
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto o
M:
	bA = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bA == 0 {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bB == 0 {
		goto E
	}
	ak = k + 4
	if ak != 3 {
		j = j + 16
		k = ak
		goto L
	}
	goto f
G:
	bF = m.Env.PyObject_SetAttr(m, e, al, an)
	a = m.M
	ap = bF
	goto H
I:
	bG = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[262])))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bH)+76))
	if as == 0 {
		goto T
	}
	bI = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, e, ar, am)
	a = m.M
	at = bI
U:
	if 0 <= at {
		goto V
	}
	c = 110
	goto a
T:
	bJ = m.Env.PyObject_SetAttr(m, e, ar, am)
	a = m.M
	at = bJ
	goto U
V:
	au = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[263])))
	R = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[264])))
	bL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bK, R, bL)
	a = m.M
	if o == 0 {
		goto W
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		f = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
	f = o
r:
	bP = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[265])))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if az == 0 {
		goto X
	}
	bR = m.T0[az].(func(*base.Module, int32, int32) int32)(m, f, ay)
	a = m.M
	g = bR
Y:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto Z
	}
	if 1073741823 < u {
		goto s
	}
	aA = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bU = m.G43
	if bT == bU {
		goto aa
	}
	l = 0
	p = g
	aF = b + 68
	aG = -2147483648
ab:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	h = Fn13193(m, p, aF, aG)
	a = m.M
	if l == aH {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	v = 111
	if h == 0 {
		c = v
		goto a
	}
	bV = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[266])))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if aN == 0 {
		goto ac
	}
	bX = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, e, aM, h)
	a = m.M
	aO = bX
ad:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO < 0 {
		goto ae
	}
	if 1073741823 < w {
		goto u
	}
	aP = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto af
	}
	bZ = m.G1
	b0 = m.G6
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+54429)
	a = m.M
	c = 112
	goto a
W:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto v
	}
	bM = m.G11
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, aw, bN)
	a = m.M
	if bO != 0 {
		goto ag
	}
	c = 111
	goto a
v:
	ax = Fn13206(m, R)
	a = m.M
	if ax != 0 {
		f = ax
		goto r
	}
	c = 111
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
X:
	bS = m.Env.PyObject_GetAttr(m, f, ay)
	a = m.M
	g = bS
	goto Y
Z:
	W = 111
	if 1073741823 < u {
		c = W
		goto a
	}
	ba = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		c = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = W
	goto a
aa:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aB + 1
ah:
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
ai:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	l = T
	p = S
	aF = b + 64
	aG = 1
	goto ab
ac:
	bY = m.Env.PyObject_SetAttr(m, e, aM, h)
	a = m.M
	aO = bY
	goto ad
ae:
	if 1073741823 < w {
		c = v
		goto a
	}
	a9 = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		c = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = v
	goto a
af:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aR = b + 68
	aS = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[267])))
	U = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[268])))
	if U != b2 {
		goto ak
	}
	aT = 24
al:
	aU = *(*int32)(unsafe.Add(a, uint32(x+aT)))
	if aU == 0 {
		goto x
	}
	b5 = m.T0[aU].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, aR, -2147483646, 0)
	a = m.M
	d = b5
am:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aX = 112
	if d == 0 {
		c = aX
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aY + 1
an:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	y = m.Env.PyObject_VectorcallMethod(m, b8, b+64, int32(-2147483647), aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto l
	}
	V = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		a2 = V
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1
ao:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if y == 0 {
		c = aX
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		n = a6
		goto p
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	n = a8
	goto p
x:
	b6 = m.Env.PyObject_VectorcallDict(m, x, aR, int32(-2147483646), int32(0))
	a = m.M
	d = b6
	goto am
ak:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+85)))
	if b3&8 == 0 {
		goto x
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)+28))
	aT = b4
	goto al
}
